package ui

import (
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
)

func fadeCol(c color.NRGBA, alpha uint8) color.NRGBA {
	if alpha == 0xff {
		return c
	}
	c.A = uint8(uint16(c.A) * uint16(alpha) / 255)
	return c
}

func emojiCircle(gtx C, col color.NRGBA, s, cx, cy, r float32) {
	x0, y0 := int(cx*s-r*s), int(cy*s-r*s)
	x1, y1 := int(cx*s+r*s), int(cy*s+r*s)
	if x1 <= x0 {
		x1 = x0 + 1
	}
	if y1 <= y0 {
		y1 = y0 + 1
	}
	paint.FillShape(gtx.Ops, col, clip.Ellipse(image.Rect(x0, y0, x1, y1)).Op(gtx.Ops))
}

func emojiPoly(gtx C, col color.NRGBA, s float32, pts ...[2]float32) {
	if len(pts) < 3 {
		return
	}
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(pts[0][0]*s, pts[0][1]*s))
	for _, pt := range pts[1:] {
		p.LineTo(f32.Pt(pt[0]*s, pt[1]*s))
	}
	p.Close()
	paint.FillShape(gtx.Ops, col, clip.Outline{Path: p.End()}.Op())
}

func emojiStroke(gtx C, col color.NRGBA, s, w float32, pts ...[2]float32) {
	if len(pts) < 2 {
		return
	}
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(pts[0][0]*s, pts[0][1]*s))
	for _, pt := range pts[1:] {
		p.LineTo(f32.Pt(pt[0]*s, pt[1]*s))
	}
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: p.End(), Width: w * s}.Op())
}

// drawReactionEmoji renders a crisp, colorful vector emoji that works
// identically on Windows, macOS, Linux, and Android without relying on
// system emoji fonts.
func (a *App) drawReactionEmoji(gtx C, size int, emoji string, alpha uint8) D {
	s := float32(size)
	col := func(r, g, b, al uint8) color.NRGBA {
		return fadeCol(color.NRGBA{R: r, G: g, B: b, A: al}, alpha)
	}
	switch emoji {
	case "👍":
		// Cuff
		cuff := image.Rect(int(0.10*s), int(0.46*s), int(0.30*s), int(0.86*s))
		paint.FillShape(gtx.Ops, col(0x3b, 0x82, 0xf6, 0xff), clip.UniformRRect(cuff, int(0.05*s)).Op(gtx.Ops))
		// Hand & thumb
		gold := col(0xfb, 0xbf, 0x24, 0xff)
		shade := col(0xd9, 0x77, 0x06, 0xff)
		emojiPoly(gtx, gold, s,
			[2]float32{0.32, 0.46},
			[2]float32{0.44, 0.34},
			[2]float32{0.46, 0.14},
			[2]float32{0.56, 0.12},
			[2]float32{0.59, 0.20},
			[2]float32{0.56, 0.40},
			[2]float32{0.84, 0.40},
			[2]float32{0.88, 0.47},
			[2]float32{0.85, 0.80},
			[2]float32{0.78, 0.86},
			[2]float32{0.32, 0.86},
		)
		// Finger creases
		emojiStroke(gtx, shade, s, 0.045, [2]float32{0.68, 0.54}, [2]float32{0.85, 0.54})
		emojiStroke(gtx, shade, s, 0.045, [2]float32{0.68, 0.66}, [2]float32{0.84, 0.66})
		emojiStroke(gtx, shade, s, 0.045, [2]float32{0.68, 0.77}, [2]float32{0.81, 0.77})

	case "❤️":
		var p clip.Path
		p.Begin(gtx.Ops)
		p.MoveTo(f32.Pt(0.50*s, 0.86*s))
		p.CubeTo(f32.Pt(0.18*s, 0.66*s), f32.Pt(0.08*s, 0.44*s), f32.Pt(0.14*s, 0.26*s))
		p.CubeTo(f32.Pt(0.20*s, 0.12*s), f32.Pt(0.42*s, 0.12*s), f32.Pt(0.50*s, 0.28*s))
		p.CubeTo(f32.Pt(0.58*s, 0.12*s), f32.Pt(0.80*s, 0.12*s), f32.Pt(0.86*s, 0.26*s))
		p.CubeTo(f32.Pt(0.92*s, 0.44*s), f32.Pt(0.82*s, 0.66*s), f32.Pt(0.50*s, 0.86*s))
		p.Close()
		paint.FillShape(gtx.Ops, col(0xef, 0x44, 0x44, 0xff), clip.Outline{Path: p.End()}.Op())
		emojiCircle(gtx, col(0xfc, 0xa5, 0xa5, 0xbb), s, 0.30, 0.30, 0.07)

	case "🎉":
		// Cone
		emojiPoly(gtx, col(0xf5, 0x9e, 0x0b, 0xff), s,
			[2]float32{0.12, 0.88},
			[2]float32{0.34, 0.38},
			[2]float32{0.62, 0.66},
		)
		emojiStroke(gtx, col(0xfd, 0xe0, 0x47, 0xff), s, 0.06, [2]float32{0.25, 0.72}, [2]float32{0.46, 0.52})
		// Confetti burst
		emojiStroke(gtx, col(0xef, 0x44, 0x44, 0xff), s, 0.07, [2]float32{0.52, 0.38}, [2]float32{0.66, 0.18})
		emojiStroke(gtx, col(0x3b, 0x82, 0xf6, 0xff), s, 0.07, [2]float32{0.60, 0.48}, [2]float32{0.86, 0.36})
		emojiStroke(gtx, col(0x22, 0xc5, 0x5e, 0xff), s, 0.07, [2]float32{0.42, 0.28}, [2]float32{0.46, 0.10})
		emojiCircle(gtx, col(0xa8, 0x55, 0xf7, 0xff), s, 0.78, 0.20, 0.065)
		emojiCircle(gtx, col(0xef, 0x44, 0x44, 0xff), s, 0.84, 0.56, 0.06)
		emojiCircle(gtx, col(0x38, 0xbd, 0xf8, 0xff), s, 0.28, 0.20, 0.055)

	case "😂":
		// Face
		emojiCircle(gtx, col(0xfa, 0xcc, 0x15, 0xff), s, 0.50, 0.50, 0.43)
		// Laughing eyes (^ ^)
		dark := col(0x42, 0x20, 0x06, 0xff)
		emojiStroke(gtx, dark, s, 0.06, [2]float32{0.26, 0.40}, [2]float32{0.34, 0.33}, [2]float32{0.42, 0.40})
		emojiStroke(gtx, dark, s, 0.06, [2]float32{0.58, 0.40}, [2]float32{0.66, 0.33}, [2]float32{0.74, 0.40})
		// Open mouth
		var m clip.Path
		m.Begin(gtx.Ops)
		m.MoveTo(f32.Pt(0.26*s, 0.54*s))
		m.LineTo(f32.Pt(0.74*s, 0.54*s))
		m.CubeTo(f32.Pt(0.72*s, 0.80*s), f32.Pt(0.28*s, 0.80*s), f32.Pt(0.26*s, 0.54*s))
		m.Close()
		paint.FillShape(gtx.Ops, dark, clip.Outline{Path: m.End()}.Op())
		// Teeth
		teeth := image.Rect(int(0.30*s), int(0.54*s), int(0.70*s), int(0.61*s))
		paint.FillShape(gtx.Ops, col(0xff, 0xff, 0xff, 0xff), clip.Rect(teeth).Op())
		// Tears
		tear := col(0x38, 0xbd, 0xf8, 0xff)
		emojiPoly(gtx, tear, s, [2]float32{0.22, 0.44}, [2]float32{0.10, 0.56}, [2]float32{0.18, 0.62})
		emojiPoly(gtx, tear, s, [2]float32{0.78, 0.44}, [2]float32{0.90, 0.56}, [2]float32{0.82, 0.62})

	case "👏":
		// Back hand
		emojiPoly(gtx, col(0xf5, 0x9e, 0x0b, 0xff), s,
			[2]float32{0.26, 0.84},
			[2]float32{0.16, 0.54},
			[2]float32{0.34, 0.24},
			[2]float32{0.46, 0.28},
			[2]float32{0.42, 0.52},
			[2]float32{0.58, 0.30},
			[2]float32{0.68, 0.36},
			[2]float32{0.50, 0.84},
		)
		// Front hand
		emojiPoly(gtx, col(0xfb, 0xbf, 0x24, 0xff), s,
			[2]float32{0.38, 0.88},
			[2]float32{0.28, 0.58},
			[2]float32{0.48, 0.30},
			[2]float32{0.58, 0.35},
			[2]float32{0.52, 0.56},
			[2]float32{0.70, 0.38},
			[2]float32{0.80, 0.44},
			[2]float32{0.64, 0.88},
		)
		// Clap rays
		ray := col(0xfd, 0xe0, 0x47, 0xff)
		emojiStroke(gtx, ray, s, 0.055, [2]float32{0.50, 0.10}, [2]float32{0.50, 0.22})
		emojiStroke(gtx, ray, s, 0.055, [2]float32{0.30, 0.14}, [2]float32{0.36, 0.24})
		emojiStroke(gtx, ray, s, 0.055, [2]float32{0.70, 0.14}, [2]float32{0.64, 0.24})

	case "🔥":
		// Outer flame
		var p clip.Path
		p.Begin(gtx.Ops)
		p.MoveTo(f32.Pt(0.50*s, 0.88*s))
		p.CubeTo(f32.Pt(0.18*s, 0.86*s), f32.Pt(0.16*s, 0.52*s), f32.Pt(0.32*s, 0.36*s))
		p.CubeTo(f32.Pt(0.38*s, 0.24*s), f32.Pt(0.46*s, 0.16*s), f32.Pt(0.52*s, 0.08*s))
		p.CubeTo(f32.Pt(0.66*s, 0.24*s), f32.Pt(0.84*s, 0.46*s), f32.Pt(0.80*s, 0.68*s))
		p.CubeTo(f32.Pt(0.76*s, 0.84*s), f32.Pt(0.64*s, 0.88*s), f32.Pt(0.50*s, 0.88*s))
		p.Close()
		paint.FillShape(gtx.Ops, col(0xf9, 0x73, 0x16, 0xff), clip.Outline{Path: p.End()}.Op())
		// Inner flame core
		var inner clip.Path
		inner.Begin(gtx.Ops)
		inner.MoveTo(f32.Pt(0.50*s, 0.86*s))
		inner.CubeTo(f32.Pt(0.34*s, 0.84*s), f32.Pt(0.36*s, 0.58*s), f32.Pt(0.52*s, 0.42*s))
		inner.CubeTo(f32.Pt(0.66*s, 0.58*s), f32.Pt(0.66*s, 0.84*s), f32.Pt(0.50*s, 0.86*s))
		inner.Close()
		paint.FillShape(gtx.Ops, col(0xfd, 0xe0, 0x47, 0xff), clip.Outline{Path: inner.End()}.Op())

	default:
		colTxt := fadeCol(cText, alpha)
		return a.rawText(gtx, emoji, colTxt, 16)
	}
	return D{Size: image.Pt(size, size)}
}

func (a *App) reactionChip(gtx C, c *widget.Clickable, emoji string) D {
	return layout.Inset{Right: 6, Bottom: 6}.Layout(gtx, func(gtx C) D {
		return c.Layout(gtx, func(gtx C) D {
			semantic.Button.Add(gtx.Ops)
			semantic.DescriptionOp(emoji).Add(gtx.Ops)
			hover, press, _ := a.motion(gtx, c, false)
			bg := blend(cSurface2, cBorder, hover)
			m := op.Record(gtx.Ops)
			gtx.Constraints.Min = image.Point{}
			dims := layout.Inset{Top: 5, Bottom: 5, Left: 9, Right: 9}.Layout(gtx, func(gtx C) D {
				return a.drawReactionEmoji(gtx, gtx.Dp(18), emoji, 0xff)
			})
			call := m.Stop()
			defer pressed(gtx, dims.Size, press).Pop()
			paint.FillShape(gtx.Ops, bg, clip.UniformRRect(image.Rectangle{Max: dims.Size}, dims.Size.Y/2).Op(gtx.Ops))
			call.Add(gtx.Ops)
			return dims
		})
	})
}
