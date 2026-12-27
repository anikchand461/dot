package canvas

import (
	"image/color"
	"strings"
	"sync"
	"unicode"

	"gioui.org/f32"
	"gioui.org/layout"

	"dot/internal/document"
	"dot/internal/pdf"
)

// Find in PDF and document text. PDF page text is pulled from PDFium on a
// background goroutine the first time, kept while the find bar is open (so
// each keystroke searches memory), and dropped when it closes. Document text
// elements (plain text, rich text, tables, imported .docx) are searched
// directly in memory; handwritten strokes are ignored.

// findMax caps the matches kept; past it the count shows as "1000+".
const findMax = 1000

// FindHit is one match: the page it is on and the boxes (page pt) it
// covers, one per line it runs over. Finding the text is quick (it is in
// memory); where it sits on the page means asking PDFium to lay the page
// out again, so boxes are worked out only for pages on screen and the
// match being jumped to.
type FindHit struct {
	Page     *document.Page
	Boxes    []document.Rect
	boxed    bool                 // Boxes worked out (empty if PDFium couldn't place it)
	key      pdfKey               // the PDF page
	span     [2]int               // first PDFium character, count
	w, h     float32
	textEl   *document.RawElement // non-nil for a document text element hit
	textSpan [2]int               // [start, end) rune offsets in textEl.Text()
}

// pageText is a page's text prepared for matching: lower case, runs of
// white space as one space. at maps each rune back to the PDFium
// character index.
type pageText struct {
	text []rune
	at   []int32
}

// findText keeps page text while the find bar is open. It is shared by all
// windows (the same PDF often sits in both halves of a split view).
var findText = struct {
	sync.Mutex
	m     map[pdfKey]*pageText
	users int
}{}

type finder struct {
	mu      sync.Mutex
	open    bool
	query   string
	gen     int // bumps on every new query; older searches stop
	hits    []FindHit
	byPage  map[*document.Page][]int
	done    bool
	more    bool // stopped at findMax
	noText  bool // the PDF pages searched have no text (scans)
	cur     int  // -1: not chosen yet
	jumped  int  // the hit last scrolled to
	fromTop int  // the page the search started from
	loading map[*document.Page]bool
}

// FindOpen starts a find session (the bar opened).
func (c *Canvas) FindOpen() {
	f := &c.find
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.open {
		return
	}
	f.open, f.cur, f.jumped = true, -1, -1
	findText.Lock()
	if findText.users == 0 {
		findText.m = map[pdfKey]*pageText{}
	}
	findText.users++
	findText.Unlock()
}

// FindClose ends the session: highlights go, and so does the page text
// once no window is searching.
func (c *Canvas) FindClose() {
	f := &c.find
	f.mu.Lock()
	if !f.open {
		f.mu.Unlock()
		return
	}
	f.open = false
	f.gen++
	f.query, f.hits, f.byPage, f.cur, f.done, f.more, f.noText = "", nil, nil, -1, false, false, false
	f.loading = nil
	f.mu.Unlock()
	findText.Lock()
	if findText.users--; findText.users == 0 {
		findText.m = nil
	}
	findText.Unlock()
	releaseMemory()
}

// HasPDFText reports whether any page has a PDF behind it (search has
// something to look in).
func (c *Canvas) HasPDFText() bool {
	if c.Doc == nil {
		return false
	}
	for _, p := range c.Doc.Pages {
		if b := p.Background; b.Type == "pdf" && b.PDFPath != "" {
			return true
		}
	}
	return false
}

// HasSearchableText reports whether any page has a PDF background or any
// visible non-handwritten text element with searchable content.
func (c *Canvas) HasSearchableText() bool {
	if c.Doc == nil {
		return false
	}
	for _, p := range c.Doc.Pages {
		if b := p.Background; b.Type == "pdf" && b.PDFPath != "" {
			return true
		}
		for _, l := range p.Layers {
			if l.Hidden {
				continue
			}
			for _, it := range l.Items {
				if el, ok := it.(*document.RawElement); ok && el.Name == "text" && elemHasText(el) {
					return true
				}
			}
		}
	}
	return false
}

// Find searches for q (case and spacing ignored), from the current page on.
func (c *Canvas) Find(q string) {
	f := &c.find
	nq := normQuery(q)
	f.mu.Lock()
	if !f.open || string(nq) == f.query {
		f.mu.Unlock()
		return
	}
	f.gen++
	gen := f.gen
	f.query = string(nq)
	f.hits, f.byPage, f.cur, f.jumped, f.more, f.noText = nil, map[*document.Page][]int{}, -1, -1, false, false
	f.loading = map[*document.Page]bool{}
	f.done = len(nq) == 0
	f.fromTop = c.Current()
	f.mu.Unlock()
	if len(nq) == 0 {
		return
	}
	type job struct {
		p     *document.Page
		key   pdfKey
		w, h  float32 // the page's size now: the search mustn't read p
		texts []*document.RawElement
	}
	var jobs []job
	for _, p := range c.Doc.Pages {
		var j job
		j.p, j.w, j.h = p, p.Width, p.Height
		hasPDF := false
		if b := p.Background; b.Type == "pdf" && b.PDFPath != "" {
			j.key = pdfKey{b.PDFPath, b.PDFPage}
			hasPDF = true
		}
		for _, l := range p.Layers {
			if l.Hidden {
				continue
			}
			for _, it := range l.Items {
				if el, ok := it.(*document.RawElement); ok && el.Name == "text" {
					j.texts = append(j.texts, el)
				}
			}
		}
		if hasPDF || len(j.texts) > 0 {
			jobs = append(jobs, j)
		}
	}
	wake := c.Wake
	go func() {
		stale := func() bool { f.mu.Lock(); defer f.mu.Unlock(); return f.gen != gen }
		anyText := false
		addHits := func(p *document.Page, makeHit func(i int) FindHit, count int) bool {
			f.mu.Lock()
			if f.gen != gen {
				f.mu.Unlock()
				return true
			}
			for i := 0; i < count; i++ {
				if len(f.hits) >= findMax {
					f.more = true
					break
				}
				f.byPage[p] = append(f.byPage[p], len(f.hits))
				f.hits = append(f.hits, makeHit(i))
			}
			full := f.more
			f.mu.Unlock()
			if wake != nil {
				wake()
			}
			return full
		}
		for _, j := range jobs {
			if stale() {
				return
			}
			if j.key.path != "" {
				if pt := cachedText(j.key); pt != nil {
					anyText = anyText || len(pt.text) > 0
					var spans [][2]int
					for i := 0; i+len(nq) <= len(pt.text); {
						k := indexRunes(pt.text[i:], nq)
						if k < 0 {
							break
						}
						s, e := int(pt.at[i+k]), int(pt.at[i+k+len(nq)-1])
						spans = append(spans, [2]int{s, e - s + 1})
						i += k + len(nq)
					}
					if len(spans) > 0 {
						if addHits(j.p, func(i int) FindHit {
							return FindHit{Page: j.p, key: j.key, span: spans[i], w: j.w, h: j.h}
						}, len(spans)) {
							break
						}
					}
				}
			}
			full := false
			for _, el := range j.texts {
				if stale() {
					return
				}
				raw, at := elemRawText(el)
				pt := prepTextWithAt(raw, at)
				anyText = anyText || len(pt.text) > 0
				var spans [][2]int
				for i := 0; i+len(nq) <= len(pt.text); {
					k := indexRunes(pt.text[i:], nq)
					if k < 0 {
						break
					}
					s, e := int(pt.at[i+k]), int(pt.at[i+k+len(nq)-1])
					spans = append(spans, [2]int{s, e + 1})
					i += k + len(nq)
				}
				if len(spans) > 0 {
					if addHits(j.p, func(i int) FindHit {
						return FindHit{Page: j.p, textEl: el, textSpan: spans[i]}
					}, len(spans)) {
						full = true
						break
					}
				}
			}
			if full {
				break
			}
		}
		f.mu.Lock()
		if f.gen == gen {
			f.done, f.noText = true, !anyText
		}
		f.mu.Unlock()
		if wake != nil {
			wake()
		}
	}()
}

// wantBoxes works out, in the background, where page p's matches sit.
func (c *Canvas) wantBoxes(p *document.Page) {
	f := &c.find
	f.mu.Lock()
	idx := f.byPage[p]
	if len(idx) == 0 || f.loading[p] {
		f.mu.Unlock()
		return
	}
	need := false
	for _, k := range idx {
		if !f.hits[k].boxed {
			need = true
			break
		}
	}
	if !need {
		f.mu.Unlock()
		return
	}
	f.loading[p] = true
	gen := f.gen
	idx = append([]int(nil), idx...)
	type work struct {
		hitIdx int
		hit    FindHit
	}
	works := make([]work, len(idx))
	var pdfIdx []int
	var pdfSpans [][2]int
	var pdfKey0 pdfKey
	var pdfW, pdfH float32
	for i, k := range idx {
		h := f.hits[k]
		works[i] = work{hitIdx: k, hit: h}
		if !h.boxed && h.textEl == nil && h.key.path != "" {
			pdfIdx = append(pdfIdx, k)
			pdfSpans = append(pdfSpans, h.span)
			pdfKey0, pdfW, pdfH = h.key, h.w, h.h
		}
	}
	f.mu.Unlock()
	wake := c.Wake
	go func() {
		var pdfBoxes [][]pdf.Box
		var pdfSize [2]float32
		var pdfErr error
		if len(pdfSpans) > 0 {
			pdfBoxes, pdfSize, pdfErr = pdf.TextRects(pdfKey0.path, pdfKey0.page, pdfSpans)
		}
		textBoxes := make(map[int][]document.Rect)
		for _, w := range works {
			if !w.hit.boxed && w.hit.textEl != nil {
				textBoxes[w.hitIdx] = textElemRects(w.hit.textEl, w.hit.textSpan[0], w.hit.textSpan[1])
			}
		}
		// The page may be shown at another size than the PDF's own.
		kx, ky := float32(1), float32(1)
		if pdfSize[0] > 0 && pdfSize[1] > 0 {
			kx, ky = pdfW/pdfSize[0], pdfH/pdfSize[1]
		}
		f.mu.Lock()
		if f.gen == gen {
			for i, k := range pdfIdx {
				h := &f.hits[k]
				h.boxed = true
				if pdfErr == nil {
					for _, b := range pdfBoxes[i] {
						h.Boxes = append(h.Boxes, document.Rect{Min: f32.Pt(b[0]*kx, b[1]*ky), Max: f32.Pt(b[2]*kx, b[3]*ky)})
					}
				}
			}
			for k, boxes := range textBoxes {
				h := &f.hits[k]
				h.boxed = true
				h.Boxes = boxes
			}
			delete(f.loading, p)
		}
		f.mu.Unlock()
		if wake != nil {
			wake()
		}
	}()
}

// cachedText returns key's prepared text, reading it from the PDF the
// first time. nil when the page can't be read.
func cachedText(key pdfKey) *pageText {
	findText.Lock()
	pt := findText.m[key]
	findText.Unlock()
	if pt != nil {
		return pt
	}
	raw, err := pdf.PageText(key.path, key.page)
	if err != nil {
		return nil
	}
	pt = prepText(raw)
	findText.Lock()
	if findText.m != nil { // nil: the bar closed meanwhile; don't keep it
		findText.m[key] = pt
	}
	findText.Unlock()
	return pt
}

// fold is how text is compared: lower case, any space or line break
// (or a PDF's 0 padding) as one space.
func fold(r rune) rune {
	if r == 0 || unicode.IsSpace(r) {
		return ' '
	}
	return unicode.ToLower(r)
}

func prepText(raw []rune) *pageText {
	return prepTextWithAt(raw, nil)
}

func prepTextWithAt(raw []rune, at []int32) *pageText {
	pt := &pageText{text: make([]rune, 0, len(raw)), at: make([]int32, 0, len(raw))}
	for i, r := range raw {
		r = fold(r)
		if r == ' ' && (len(pt.text) == 0 || pt.text[len(pt.text)-1] == ' ') {
			continue
		}
		pt.text = append(pt.text, r)
		if at != nil {
			pt.at = append(pt.at, at[i])
		} else {
			pt.at = append(pt.at, int32(i))
		}
	}
	return pt
}

func normQuery(q string) []rune {
	var out []rune
	for _, r := range q {
		r = fold(r)
		if r == ' ' && (len(out) == 0 || out[len(out)-1] == ' ') {
			continue
		}
		out = append(out, r)
	}
	for len(out) > 0 && out[len(out)-1] == ' ' {
		out = out[:len(out)-1]
	}
	return out
}

func indexRunes(s, sub []rune) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i] != sub[0] {
			continue
		}
		j := 1
		for j < len(sub) && s[i+j] == sub[j] {
			j++
		}
		if j == len(sub) {
			return i
		}
	}
	return -1
}

// FindStatus is what the find bar shows: the match being shown (1-based,
// 0 for none yet), how many, whether more than findMax, whether still
// searching, and whether the PDF had no text at all.
func (c *Canvas) FindStatus() (cur, total int, more, searching, noText bool) {
	f := &c.find
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.cur + 1, len(f.hits), f.more, !f.done, f.noText
}

// FindNext moves to the next match (dir 1) or the previous one (dir -1).
func (c *Canvas) FindNext(dir int) {
	f := &c.find
	f.mu.Lock()
	defer f.mu.Unlock()
	n := len(f.hits)
	if n == 0 {
		return
	}
	if f.cur < 0 {
		f.cur = 0
		if dir < 0 {
			f.cur = n - 1
		}
	} else {
		f.cur = ((f.cur+dir)%n + n) % n
	}
}

// syncFind runs each frame while searching: it picks the first match at
// or after the page the search started from, and scrolls to the chosen
// match when it changes. It reports whether it started a scroll.
func (c *Canvas) syncFind() bool {
	f := &c.find
	f.mu.Lock()
	if !f.open {
		f.mu.Unlock()
		return false
	}
	if f.cur < 0 && len(f.hits) > 0 {
		for i, h := range f.hits {
			if c.pageIndex(h.Page) >= f.fromTop {
				f.cur = i
				break
			}
		}
		if f.cur < 0 && f.done {
			f.cur = 0 // all matches are above where we started: wrap
		}
	}
	var h FindHit
	if f.cur < 0 || f.cur == f.jumped {
		f.mu.Unlock()
		return false
	}
	h = f.hits[f.cur]
	if h.boxed {
		f.jumped = f.cur
	}
	f.mu.Unlock()
	switch {
	case !h.boxed:
		c.wantBoxes(h.Page) // scroll once we know where it is
		return false
	case len(h.Boxes) == 0:
		c.ScrollToPage(c.pageIndex(h.Page))
	default:
		c.scrollToBox(h.Page, h.Boxes[0])
	}
	return true
}

// scrollToBox glides so box (on page p) sits a third of the way down the
// view, and pans sideways if it is off screen when zoomed in.
func (c *Canvas) scrollToBox(p *document.Page, box document.Rect) {
	i := c.pageIndex(p)
	if i < 0 || i >= len(c.tops) || c.Zoom <= 0 {
		return
	}
	pxPerDp := c.scale / c.Zoom
	margin := marginDp * pxPerDp
	o := c.pageOrigin(i)
	y := (o.Y + box.Min.Y) * c.scale
	c.panTarget, c.scrolling = c.clampPanY(margin*2+y-float32(c.view.Y)/3, margin, float32(c.view.Y)), true
	vw := float32(c.view.X)
	if sx := c.off.X + (o.X+(box.Min.X+box.Max.X)/2)*c.scale; sx < vw*0.1 || sx > vw*0.9 {
		c.pan.X = (vw-c.contentW*c.scale)/2 + (o.X+(box.Min.X+box.Max.X)/2)*c.scale - vw/2
	}
}

var (
	findColor    = color.NRGBA{0xff, 0xd5, 0x00, 0x66}
	findCurColor = color.NRGBA{0xff, 0x8a, 0x00, 0x99}
)

// drawFound marks the matches on page p (page pt, inside its transform).
func (c *Canvas) drawFound(gtx layout.Context, p *document.Page) {
	f := &c.find
	f.mu.Lock()
	idx := f.byPage[p]
	if len(idx) > 0 && !f.hits[idx[0]].boxed {
		f.mu.Unlock()
		c.wantBoxes(p) // drawn when they arrive
		return
	}
	pad := float32(1.5)
	for _, i := range idx {
		col := findColor
		if i == f.cur {
			col = findCurColor
		}
		for _, b := range f.hits[i].Boxes {
			fillBox(gtx.Ops, col, b.Min.X-pad, b.Min.Y-pad, b.Max.X+pad, b.Max.Y+pad)
		}
	}
	f.mu.Unlock()
}

func isRichTextBox(el *document.RawElement) bool {
	return document.IsRich(el) && el.Attr("inkBg") == "" && el.Float("inkWidth") == 0
}

func elemHasText(el *document.RawElement) bool {
	raw, _ := elemRawText(el)
	for _, r := range raw {
		if r != 0 && !unicode.IsSpace(r) {
			return true
		}
	}
	return false
}

// elemRawText returns the visible searchable runes of el and a parallel
// slice mapping each rune back to its rune index in el.Text().
func elemRawText(el *document.RawElement) ([]rune, []int32) {
	txt := el.Text()
	if !isRichTextBox(el) {
		raw := []rune(txt)
		at := make([]int32, len(raw))
		for i := range raw {
			at[i] = int32(i)
		}
		return raw, at
	}
	lines := document.ParseRichPos(txt)
	var raw []rune
	var at []int32
	for li, rl := range lines {
		if li > 0 {
			raw = append(raw, '\n')
			at = append(at, int32(lines[li-1].End))
		}
		for _, sp := range rl.Spans {
			sr := []rune(sp.Text)
			for ri, r := range sr {
				idx := sp.Start + ri
				if sp.End > sp.Start && idx >= sp.End {
					idx = sp.End - 1
				}
				raw = append(raw, r)
				at = append(at, int32(idx))
			}
		}
	}
	return raw, at
}

// textElemRects returns the highlight rectangles in page pt for source
// rune range [startRune, endRune) inside el.
func textElemRects(el *document.RawElement, startRune, endRune int) []document.Rect {
	if startRune >= endRune {
		return nil
	}
	x, y := el.Float("x"), el.Float("y")
	size := el.Float("size")
	if size <= 0 {
		size = 12
	}
	fontAttr := el.Attr("font")
	var out []document.Rect
	if isRichTextBox(el) {
		st := RichStyle{
			Underline:  el.Attr(document.UnderlineAttr) == "1",
			Align:      el.Attr(document.AlignAttr),
			LineHeight: el.Float(document.LineHeightAttr),
		}
		ed := LayoutRichEditStyled(el.Text(), fontAttr, size, el.Float(document.WrapAttr), MeasureLine, st)
		for _, r := range ed.selectionRects(startRune, endRune) {
			out = append(out, document.Rect{Min: f32.Pt(x+r.MinX, y+r.MinY), Max: f32.Pt(x+r.MaxX, y+r.MaxY)})
		}
	} else {
		out = plainTextRects(el.Text(), fontAttr, size, x, y, el.Float("inkWidth"), startRune, endRune)
	}
	if rot := document.Rotation(el); rot != 0 {
		rb := document.RawBox(el)
		center := rb.Min.Add(rb.Max).Mul(0.5)
		m := f32.AffineId().Rotate(center, rot)
		for i, b := range out {
			ps := [4]f32.Point{
				m.Transform(b.Min),
				m.Transform(b.Max),
				m.Transform(f32.Pt(b.Min.X, b.Max.Y)),
				m.Transform(f32.Pt(b.Max.X, b.Min.Y)),
			}
			r := document.Rect{Min: ps[0], Max: ps[0]}
			for _, p := range ps[1:] {
				r.Min = f32.Pt(min(r.Min.X, p.X), min(r.Min.Y, p.Y))
				r.Max = f32.Pt(max(r.Max.X, p.X), max(r.Max.Y, p.Y))
			}
			out[i] = r
		}
	}
	return out
}

func plainTextRects(txt, fontAttr string, size, x, y, wrapW float32, startRune, endRune int) []document.Rect {
	rawLines := strings.Split(txt, "\n")
	type vline struct {
		runes []rune
		start int
		end   int
		xOff  float32
	}
	var vlines []vline
	base := 0
	for _, line := range rawLines {
		lr := []rune(line)
		if wrapW > 0 {
			for _, wl := range wrapPlainLine(lr, base, fontAttr, size, wrapW) {
				lw := MeasureLine(fontAttr, size, string(wl.runes))
				vlines = append(vlines, vline{runes: wl.runes, start: wl.start, end: wl.end, xOff: (wrapW - lw) / 2})
			}
		} else {
			vlines = append(vlines, vline{runes: lr, start: base, end: base + len(lr)})
		}
		base += len(lr) + 1
	}
	var totalH float32
	if wrapW > 0 {
		_, totalH = measureWrapped(fontAttr, size, txt, wrapW)
	} else {
		_, totalH = measureText(fontAttr, size, txt)
	}
	lineH := totalH / float32(max(len(vlines), 1))
	if lineH <= 0 {
		lineH = size * 1.15
	}
	var out []document.Rect
	for li, vl := range vlines {
		a := max(startRune, vl.start)
		b := min(endRune, vl.end)
		if a >= b {
			continue
		}
		x0 := MeasureLine(fontAttr, size, string(vl.runes[:a-vl.start]))
		x1 := MeasureLine(fontAttr, size, string(vl.runes[:b-vl.start]))
		y0 := y + float32(li)*lineH + lineH*0.08
		y1 := y + float32(li)*lineH + lineH*0.92
		out = append(out, document.Rect{Min: f32.Pt(x+vl.xOff+x0, y0), Max: f32.Pt(x+vl.xOff+x1, y1)})
	}
	return out
}

type wrappedPlainLine struct {
	runes []rune
	start int
	end   int
}

func wrapPlainLine(lr []rune, base int, fontAttr string, size, maxW float32) []wrappedPlainLine {
	if len(lr) == 0 {
		return []wrappedPlainLine{{start: base, end: base}}
	}
	var out []wrappedPlainLine
	start := 0
	for start < len(lr) {
		end := start
		lastSpace := -1
		for end < len(lr) {
			if unicode.IsSpace(lr[end]) {
				lastSpace = end
			}
			if end > start && MeasureLine(fontAttr, size, string(lr[start:end+1])) > maxW {
				if lastSpace > start {
					end = lastSpace
				}
				break
			}
			end++
		}
		out = append(out, wrappedPlainLine{runes: lr[start:end], start: base + start, end: base + end})
		start = end
		for start < len(lr) && unicode.IsSpace(lr[start]) {
			start++
		}
	}
	return out
}
