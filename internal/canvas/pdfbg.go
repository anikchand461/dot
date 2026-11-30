package canvas

import (
	"image"
	"image/color"
	"path/filepath"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/paint"
	xdraw "golang.org/x/image/draw"

	"dot/internal/document"
	"dot/internal/pdf"
)

// PDF page backgrounds are rasterised by PDFium off the UI goroutine.
// The resolution follows the zoom in steps, so text stays crisp when you
// zoom in, and only recently visible pages stay sharp in memory; older
// ones keep a small stand-in so they show at once when you come back.

type pdfKey struct {
	path string
	page int
}

type pdfEntry struct {
	img       paint.ImageOp
	pix       *image.RGBA // img's pixels, for shrinking it
	low       bool        // img is the small stand-in (pdfLowDPI)
	shrinking bool        // a stand-in is being made from img
	dpi       int         // resolution of img; 0 = none yet
	pending   int         // resolution being rendered; 0 = idle
	failed    bool
	gen       int // bumps on every finished render
	lastUsed  uint64
}

// pdfs is shared by all windows; each canvas compares generations to know
// which of its pages to refresh.
var pdfs = struct {
	sync.Mutex
	m map[pdfKey]*pdfEntry
}{m: map[pdfKey]*pdfEntry{}}

var dpiSteps = []int{72, 108, 144, 216, 288}

// pdfBudget caps the memory held by rendered pages. A page at 288 dpi is
// about 30 MB, so a page count alone let a zoomed-in notebook hold
// hundreds of MB (plus a GPU copy of each). Pages on screen are always
// kept; the least recently seen ones go first.
var pdfBudget = 128 << 20 // a var so tests can shrink it

// Pages pushed out of pdfBudget keep a copy at pdfLowDPI (about 2 MB for
// an A4 page): soft, but there at once when you scroll back, while the
// sharp render catches up. These stand-ins have their own budget, about
// 30 pages: the ones you're likely to flip back to.
const pdfLowDPI = 72

var pdfLowBudget = 64 << 20 // a var so tests can shrink it

// pdfStale is how many frames after leaving the screen a page counts as
// scrolled past: its pending render is skipped, and it may be evicted.
const pdfStale = 30

// pdfRender runs one page render at a time, so the newest visible page
// isn't stuck behind renders of pages already scrolled past.
var pdfRender sync.Mutex

// wantPDF asks for page key at a resolution suiting px-per-pt scale.
func (c *Canvas) wantPDF(key pdfKey, scale float32) {
	want := dpiSteps[len(dpiSteps)-1]
	for _, d := range dpiSteps {
		if float32(d) >= scale*72*0.9 {
			want = d
			break
		}
	}
	pdfs.Lock()
	e := pdfs.m[key]
	if e == nil {
		e = &pdfEntry{}
		pdfs.m[key] = e
	}
	e.lastUsed = c.shared
	start := !e.failed && e.dpi < want && e.pending < want
	if start {
		e.pending = want
	}
	pdfs.Unlock()
	if start {
		go renderPDF(key, want, c.Wake, false)
	}
}

// renderPDF renders key at dpi. Unless force is set, it gives up if the
// page has left the screen while the render waited its turn.
func renderPDF(key pdfKey, dpi int, wake func(), force bool) {
	pdfRender.Lock()
	defer pdfRender.Unlock()
	if !force {
		pdfs.Lock()
		e := pdfs.m[key]
		stale := e == nil || framesSince(sharedFrame.Load(), e.lastUsed) > pdfStale
		if stale && e != nil && e.pending == dpi {
			e.pending = 0 // asked for again when it's back on screen
		}
		pdfs.Unlock()
		if stale {
			return
		}
	}
	img, err := pdf.Render(key.path, key.page, dpi)
	pdfs.Lock()
	if e := pdfs.m[key]; e != nil {
		if err != nil {
			e.failed = true
		} else if dpi >= e.dpi || e.low {
			e.img, e.pix, e.dpi = paint.NewImageOp(img), img, dpi
			e.low, e.shrinking = false, false
		}
		if e.pending == dpi {
			e.pending = 0
		}
		e.gen++
	}
	pdfs.Unlock()
	if wake != nil {
		wake()
	}
}

// RenderPDFNow renders synchronously (for PNG export).
func RenderPDFNow(path string, page, dpi int) {
	key := pdfKey{path, page}
	pdfs.Lock()
	e := pdfs.m[key]
	if e == nil {
		e = &pdfEntry{}
		pdfs.m[key] = e
	}
	have := e.dpi
	pdfs.Unlock()
	if have < dpi {
		renderPDF(key, dpi, nil, true)
	}
}

// syncPDFs runs each frame: it requests renders for visible PDF pages,
// refreshes pages whose render finished, and evicts old ones.
func (c *Canvas) syncPDFs(visible []*document.Page) {
	for _, p := range visible {
		if b := p.Background; b.Type == "pdf" && b.PDFPath != "" {
			c.wantPDF(pdfKey{b.PDFPath, b.PDFPage}, c.scale)
		}
	}
	if c.pdfSeen == nil {
		c.pdfSeen = map[pdfKey]int{}
	}
	pdfs.Lock()
	finished := map[pdfKey]bool{}
	for k, e := range pdfs.m {
		if e.gen != c.pdfSeen[k] {
			c.pdfSeen[k] = e.gen
			finished[k] = true
		}
	}
	jobs, dropped := evictPDFs(c.shared)
	pdfs.Unlock()
	if len(jobs) > 0 {
		go shrinkPDFs(jobs, c.Wake)
	} else if dropped {
		releaseMemory()
	}
	if len(finished) == 0 {
		return
	}
	for _, p := range c.Doc.Pages {
		if b := p.Background; b.Type == "pdf" && finished[pdfKey{b.PDFPath, b.PDFPage}] {
			p.Touch() // re-record with the new image
		}
	}
}

// drawPDFBackground paints the page's PDF (white until it's rendered).
func drawPDFBackground(ops *op.Ops, p *document.Page) {
	b := p.Background
	pdfs.Lock()
	e := pdfs.m[pdfKey{b.PDFPath, b.PDFPage}]
	var img paint.ImageOp
	var failed bool
	if e != nil {
		img, failed = e.img, e.failed
	}
	pdfs.Unlock()
	if failed {
		msg := &document.RawElement{Name: "text"}
		msg.SetAttr("size", "11")
		msg.SetAttr("x", "24")
		msg.SetAttr("y", "24")
		msg.SetAttr("color", document.ColorString(color.NRGBA{0xc0, 0x30, 0x30, 0xff}))
		msg.SetText("PDF not found: " + filepath.Base(b.PDFPath))
		DrawText(ops, msg)
		return
	}
	sz := img.Size()
	if sz.X == 0 {
		return // still rendering
	}
	defer op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(p.Width/float32(sz.X), p.Height/float32(sz.Y)))).Push(ops).Pop()
	img.Filter = paint.FilterLinear
	img.Add(ops)
	paint.PaintOp{}.Add(ops)
}

// shrinkJob makes the stand-in for a page pushed out of pdfBudget.
type shrinkJob struct {
	key pdfKey
	src *image.RGBA
	dpi int
	gen int // the entry's gen when queued: a newer render wins
}

// evictPDFs keeps sharp pages within pdfBudget, least recently seen first,
// never touching ones on screen or being rendered. Each pushed-out page
// is queued to shrink to a stand-in, and stand-ins beyond pdfLowBudget are
// dropped. pdfs must be locked. dropped reports whether any memory went.
func evictPDFs(now uint64) (jobs []shrinkJob, dropped bool) {
	bytes := func(e *pdfEntry) int { sz := e.img.Size(); return sz.X * sz.Y * 4 }
	stale := func(e *pdfEntry) bool {
		return e.pending == 0 && !e.shrinking && framesSince(now, e.lastUsed) > pdfStale
	}
	// Sharp pages: shrink the oldest until they fit.
	total := 0
	for _, e := range pdfs.m {
		if !e.low && !e.shrinking {
			total += bytes(e)
		}
	}
	for total > pdfBudget {
		var old *pdfEntry
		var oldK pdfKey
		for k, e := range pdfs.m {
			if !e.low && e.img.Size().X > 0 && stale(e) && (old == nil || e.lastUsed < old.lastUsed) {
				oldK, old = k, e
			}
		}
		if old == nil {
			break
		}
		total -= bytes(old)
		if old.dpi <= pdfLowDPI || old.pix == nil {
			old.low = true // already small enough to be its own stand-in
			continue
		}
		old.shrinking = true
		jobs = append(jobs, shrinkJob{oldK, old.pix, old.dpi, old.gen})
	}
	// Stand-ins: drop the oldest beyond their budget.
	low := 0
	for _, e := range pdfs.m {
		if e.low {
			low += bytes(e)
		}
	}
	for low > pdfLowBudget {
		var old *pdfEntry
		var oldK pdfKey
		for k, e := range pdfs.m {
			if e.low && stale(e) && (old == nil || e.lastUsed < old.lastUsed) {
				oldK, old = k, e
			}
		}
		if old == nil {
			break
		}
		low -= bytes(old)
		delete(pdfs.m, oldK)
		dropped = true
	}
	// Entries that never rendered (failed, or skipped as stale) hold no
	// pixels; drop the old ones so the map doesn't grow with every page.
	for k, e := range pdfs.m {
		if e.img.Size().X == 0 && !e.failed && stale(e) {
			delete(pdfs.m, k)
		}
	}
	return jobs, dropped
}

// shrinkPDFs turns pushed-out pages into stand-ins, off the UI goroutine,
// then lets the sharp pictures go.
func shrinkPDFs(jobs []shrinkJob, wake func()) {
	for _, j := range jobs {
		b := j.src.Bounds()
		k := float64(pdfLowDPI) / float64(j.dpi)
		dst := image.NewRGBA(image.Rect(0, 0, max(1, int(float64(b.Dx())*k+0.5)), max(1, int(float64(b.Dy())*k+0.5))))
		xdraw.BiLinear.Scale(dst, dst.Bounds(), j.src, b, xdraw.Src, nil) // widens to a tent filter when shrinking
		pdfs.Lock()
		if e := pdfs.m[j.key]; e != nil && e.shrinking && e.gen == j.gen {
			e.img, e.pix, e.dpi = paint.NewImageOp(dst), dst, pdfLowDPI
			e.low, e.shrinking = true, false
			e.gen++ // canvases re-record the page with the stand-in
		}
		pdfs.Unlock()
	}
	releaseMemory()
	if wake != nil {
		wake()
	}
}

// pdfEvicted reports whether p has a PDF background whose sharp picture
// is no longer cached (gone, or down to its stand-in).
func pdfEvicted(p *document.Page) bool {
	b := p.Background
	if b.Type != "pdf" || b.PDFPath == "" {
		return false
	}
	pdfs.Lock()
	defer pdfs.Unlock()
	e := pdfs.m[pdfKey{b.PDFPath, b.PDFPage}]
	return e == nil || e.img.Size().X == 0 || e.low
}

// releaseMemory hands freed page pictures back to the system soon, at
// most every few seconds. Without it Go keeps the freed memory around,
// and macOS counts it against dot!.
func releaseMemory() {
	if !releasing.CompareAndSwap(false, true) {
		return
	}
	go func() {
		time.Sleep(2 * time.Second)
		debug.FreeOSMemory()
		releasing.Store(false)
	}()
}

var releasing atomic.Bool
