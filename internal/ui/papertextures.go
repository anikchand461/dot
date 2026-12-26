package ui

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	_ "image/png"
	"os"
	"path/filepath"
	"sync"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"

	"dot/internal/document"
)

//go:embed assets/papers/*.png
var paperTextureFS embed.FS

type paperTexture struct {
	name string
	file string
}

// paperTextures are transparent-grain paper overlays that tint to any paper colour.
var paperTextures = []paperTexture{
	{name: "Cotton", file: "cotton.png"},
	{name: "Kraft", file: "kraft.png"},
	{name: "Speckled", file: "speckled.png"},
	{name: "Torn edge", file: "torn.png"},
}

var paperTexCache = struct {
	sync.Mutex
	paths map[string]string
	ops   map[string]cachedTexOp
}{
	paths: map[string]string{},
	ops:   map[string]cachedTexOp{},
}

type cachedTexOp struct {
	op   paint.ImageOp
	size image.Point
}

// paperTexturePath extracts the embedded texture PNG to the local cache directory
// and returns its file path so it works with pixmap backgrounds, .dott archives,
// PDF export and live sync.
func paperTexturePath(file string) string {
	paperTexCache.Lock()
	defer paperTexCache.Unlock()
	if p, ok := paperTexCache.paths[file]; ok {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	data, err := paperTextureFS.ReadFile("assets/papers/" + file)
	if err != nil {
		return ""
	}
	base, err := os.UserCacheDir()
	if err != nil || base == "" {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "dot", "papers")
	_ = os.MkdirAll(dir, 0o755)
	dst := filepath.Join(dir, file)
	if info, err := os.Stat(dst); err != nil || info.Size() != int64(len(data)) {
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return ""
		}
	}
	paperTexCache.paths[file] = dst
	return dst
}

func paperTextureOp(file string) (paint.ImageOp, image.Point, bool) {
	paperTexCache.Lock()
	if c, ok := paperTexCache.ops[file]; ok {
		paperTexCache.Unlock()
		return c.op, c.size, c.size.X > 0
	}
	paperTexCache.Unlock()

	data, err := paperTextureFS.ReadFile("assets/papers/" + file)
	if err != nil {
		return paint.ImageOp{}, image.Point{}, false
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return paint.ImageOp{}, image.Point{}, false
	}
	iop := paint.NewImageOp(img)
	sz := img.Bounds().Size()
	paperTexCache.Lock()
	paperTexCache.ops[file] = cachedTexOp{op: iop, size: sz}
	paperTexCache.Unlock()
	return iop, sz, sz.X > 0
}

// applyPaperTexture applies a bundled paper texture to the pages in scope
// while preserving each page's current paper colour.
func (a *App) applyPaperTexture(file string) {
	path := paperTexturePath(file)
	if path == "" {
		return
	}
	var b document.Batch
	for _, p := range a.scopePages() {
		if p.Infinite || p.Background.Type == "pdf" {
			continue
		}
		old := p.Format()
		f := old
		f.Background.Type = "pixmap"
		f.Background.ImagePath = path
		if old.Background.Type != "pixmap" {
			f.Background.Soften = 0
		}
		if p.Preset() != "" {
			b = append(b, &document.SetLayers{Page: p, Old: p.Layers, New: p.LayersOn(nil)})
		}
		b = append(b, &document.SetFormat{Pages: []*document.Page{p}, Old: []document.PageFormat{old}, New: []document.PageFormat{f}})
	}
	if len(b) == 0 {
		return
	}
	a.cv.ClearSelection()
	a.hist.Do(a.doc, b)
}

func (a *App) paperTextureTiles(gtx C) D {
	cur := a.doc.Pages[a.cv.Current()]
	var tiles []layout.Widget
	for i, pt := range paperTextures {
		i, pt := i, pt
		tiles = append(tiles, func(gtx C) D {
			return a.paperTextureTile(gtx, &a.paperTextureBtns[i], pt, cur)
		})
	}
	return layout.Inset{Top: 6}.Layout(gtx, func(gtx C) D { return flow(gtx, tiles...) })
}

func (a *App) paperTextureTile(gtx C, c *widget.Clickable, pt paperTexture, cur *document.Page) D {
	active := cur.Background.Type == "pixmap" && cur.Background.ImagePath == paperTexturePath(pt.file)
	return layout.Inset{Right: 8, Bottom: 8}.Layout(gtx, func(gtx C) D {
		return c.Layout(gtx, func(gtx C) D {
			return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					tw, th := gtx.Dp(44), gtx.Dp(58)
					r := image.Rectangle{Max: image.Pt(tw, th)}
					ring := cBorder
					if active {
						ring = cAccent
					} else if c.Hovered() {
						ring = cMuted
					}
					paint.FillShape(gtx.Ops, ring, clip.UniformRRect(r, gtx.Dp(6)).Op(gtx.Ops))
					in := r.Inset(gtx.Dp(2))
					paper := cur.Background.Color
					paint.FillShape(gtx.Ops, paper, clip.UniformRRect(in, gtx.Dp(4)).Op(gtx.Ops))
					if iop, sz, ok := paperTextureOp(pt.file); ok {
						cl := clip.UniformRRect(in, gtx.Dp(4)).Push(gtx.Ops)
						sx := float32(in.Dx()) / float32(sz.X)
						sy := float32(in.Dy()) / float32(sz.Y)
						tr := f32.AffineId().Scale(f32.Point{}, f32.Pt(sx, sy)).Offset(f32.Pt(float32(in.Min.X), float32(in.Min.Y)))
						at := op.Affine(tr).Push(gtx.Ops)
						iop.Filter = paint.FilterLinear
						iop.Add(gtx.Ops)
						paint.PaintOp{}.Add(gtx.Ops)
						at.Pop()
						cl.Pop()
					}
					return D{Size: r.Max}
				}),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 3}.Layout(gtx, func(gtx C) D { return a.rawText(gtx, pt.name, cMuted, 11) })
				}),
			)
		})
	})
}

func texturedDoc(col color.NRGBA, file string) func() *document.Document {
	return func() *document.Document {
		p := newTpl(document.PaperSizes[0].W, document.PaperSizes[0].H, document.StylePlain)
		p.Background.Color = col
		if path := paperTexturePath(file); path != "" {
			p.Background.Type = "pixmap"
			p.Background.ImagePath = path
		}
		return doc(p)
	}
}
