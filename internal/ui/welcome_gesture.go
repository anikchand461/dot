package ui

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
	"math"
	"sync"
	"time"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/paint"
)

// Folded hands are the welcome gesture. The high-resolution artwork is split
// into two halves so each hand can approach from its own side.
//
//go:embed assets/namaste.png
var namastePNG []byte

var namasteArt struct {
	once           sync.Once
	left, right    paint.ImageOp
	full, leftSize image.Point
	rightSize      image.Point
}

func namasteGesture(gtx C, center image.Point, size int, since time.Duration) {
	namasteArt.once.Do(func() {
		img, err := png.Decode(bytes.NewReader(namastePNG))
		if err != nil {
			return
		}
		b := img.Bounds()
		leftW := b.Dx() / 2
		rightW := b.Dx() - leftW
		left := image.NewNRGBA(image.Rect(0, 0, leftW, b.Dy()))
		right := image.NewNRGBA(image.Rect(0, 0, rightW, b.Dy()))
		for y := 0; y < b.Dy(); y++ {
			for x := 0; x < leftW; x++ {
				left.Set(x, y, img.At(b.Min.X+x, b.Min.Y+y))
			}
			for x := 0; x < rightW; x++ {
				right.Set(x, y, img.At(b.Min.X+leftW+x, b.Min.Y+y))
			}
		}
		namasteArt.left = paint.NewImageOp(left)
		namasteArt.right = paint.NewImageOp(right)
		namasteArt.full = b.Size()
		namasteArt.leftSize = left.Bounds().Size()
		namasteArt.rightSize = right.Bounds().Size()
	})
	if size <= 0 || namasteArt.full.X == 0 || namasteArt.full.Y == 0 {
		return
	}
	approach := easeOut(float32(since.Seconds()) / 0.9)
	if motionOff {
		approach = 1
	}
	t := float32(since.Seconds())
	if motionOff {
		t = 0
	}
	greet := float32(math.Sin(float64(max(0, t-0.75)*2.4))) * approach
	scale := float32(size) / float32(namasteArt.full.X)
	leftW := int(float32(namasteArt.leftSize.X) * scale)
	h := int(float32(namasteArt.full.Y) * scale)
	spread := int(float32(size) * 0.75 * (1 - approach))
	bob := int(float32(size) * 0.035 * greet)
	angle := 0.08 * greet
	opacity := easeOut(float32(since.Seconds()) / 0.4)
	if motionOff {
		opacity = 1
	}
	defer paint.PushOpacity(gtx.Ops, opacity).Pop()
	y := center.Y - h/2 + bob
	drawNamasteHalf(gtx, namasteArt.left, namasteArt.leftSize, center.X-leftW-spread, y, scale, -angle)
	drawNamasteHalf(gtx, namasteArt.right, namasteArt.rightSize, center.X+spread, y, scale, angle)
}

func drawNamasteHalf(gtx C, img paint.ImageOp, source image.Point, x, y int, scale, angle float32) {
	w := int(float32(source.X) * scale)
	h := int(float32(source.Y) * scale)
	offset := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
	defer offset.Pop()
	transform := op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(scale, scale)).Rotate(f32.Pt(float32(w)/2, float32(h)/2), angle)).Push(gtx.Ops)
	defer transform.Pop()
	img.Filter = paint.FilterLinear
	img.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}
