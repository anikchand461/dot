package ui

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/png"
	"sync"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/paint"
)

// The official four-color Google G, embedded so sign-in never depends on a
// network request or a substituted letter.
//
//go:embed assets/google-g.png
var googlePNG []byte

var googleLogo struct {
	once sync.Once
	op   paint.ImageOp
	size image.Point
}

// googleGLogo draws the Google mark at size pixels and returns its dimensions.
func googleGLogo(gtx C, size int) D {
	googleLogo.once.Do(func() {
		if img, err := png.Decode(bytes.NewReader(googlePNG)); err == nil {
			googleLogo.op = paint.NewImageOp(img)
			googleLogo.size = img.Bounds().Size()
		}
	})
	if size <= 0 || googleLogo.size.X == 0 || googleLogo.size.Y == 0 {
		return D{}
	}
	scale := float32(size) / float32(googleLogo.size.X)
	w := int(float32(googleLogo.size.X) * scale)
	h := int(float32(googleLogo.size.Y) * scale)
	t := op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(scale, scale))).Push(gtx.Ops)
	img := googleLogo.op
	img.Filter = paint.FilterLinear
	img.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	t.Pop()
	return D{Size: image.Pt(w, h)}
}

// googleGIcon adapts the logo to the app's glyph button convention.
func googleGIcon(gtx C, size int, _ color.NRGBA) {
	googleGLogo(gtx, size)
}
