package ui

import (
	"image"
	"image/color"
	"math"
	"time"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget/material"
)

var (
	welcomeViolet = color.NRGBA{0x78, 0x62, 0xff, 0xff}
	welcomeBlue   = color.NRGBA{0x39, 0x8c, 0xff, 0xff}
	welcomeTeal   = color.NRGBA{0x20, 0xc7, 0xb8, 0xff}
	welcomePink   = color.NRGBA{0xd8, 0x4f, 0xb8, 0xff}
	welcomeIndigo = color.NRGBA{0x6c, 0x7c, 0xff, 0xff}
	welcomeOrange = color.NRGBA{0xff, 0x9f, 0x43, 0xff}
	welcomeYellow = color.NRGBA{0xff, 0xd6, 0x5c, 0xff}
	welcomeGreen  = color.NRGBA{0x55, 0xe6, 0x8a, 0xff}
	welcomeInk    = color.NRGBA{0x05, 0x06, 0x0b, 0xff}
)

// welcomeBackground paints a cinematic charcoal scene. Large, slowly moving
// colour washes supply the motion; there are no particles, grids, or cartoon
// decorations competing with the page text.
func welcomeBackground(gtx C, full image.Rectangle, since time.Duration, c1, c2 color.NRGBA) {
	if full.Dx() <= 0 || full.Dy() <= 0 {
		return
	}
	t := float32(since.Seconds())
	if motionOff {
		t = 0
	}
	w, h := float32(full.Max.X), float32(full.Max.Y)
	pulse := 0.5 + 0.5*float32(math.Sin(float64(t*0.35)))
	base1 := blend(welcomeInk, blend(c1, c2, 0.25*pulse), 0.45)
	base2 := blend(welcomeInk, blend(c2, c1, 0.25*(1-pulse)), 0.45)
	gradient(gtx, full, base1, base2, clip.Rect(full).Op())
	wash1 := blend(c1, welcomeViolet, 0.18+0.12*pulse)
	wash2 := blend(c2, welcomeTeal, 0.18+0.12*(1-pulse))
	wash3 := blend(c1, welcomePink, 0.12+0.10*(1-pulse))
	drift := float32(math.Sin(float64(t*0.16))) * w * 0.16
	fillGradient(gtx, clip.Rect(full).Op(),
		f32.Pt(-w*0.20+drift, -h*0.15), f32.Pt(w*0.95+drift, h*1.05),
		withAlpha(wash1, 0x35), withAlpha(wash1, 0))
	fillGradient(gtx, clip.Rect(full).Op(),
		f32.Pt(w*1.10-drift*0.7, h*0.05), f32.Pt(w*0.10-drift*0.7, h*1.10),
		withAlpha(wash2, 0x28), withAlpha(wash2, 0))
	sweep := w * (0.5 + 0.38*float32(math.Sin(float64(t*0.12))))
	fillGradient(gtx, clip.Rect(full).Op(),
		f32.Pt(sweep-w*0.40, 0), f32.Pt(sweep+w*0.40, h),
		withAlpha(welcomeBlue, 0x18), withAlpha(welcomeBlue, 0))
	// A second violet band gives the scene depth without a visible shape edge.
	fillGradient(gtx, clip.Rect(full).Op(),
		f32.Pt(w*0.15, h*1.05), f32.Pt(w*0.85+drift*0.4, -h*0.10),
		withAlpha(wash3, 0x12), withAlpha(wash3, 0))
	fillGradient(gtx, clip.Rect(full).Op(), f32.Pt(0, 0), f32.Pt(0, h*0.30),
		color.NRGBA{0, 0, 0, 0x80}, color.NRGBA{0, 0, 0, 0})
	fillGradient(gtx, clip.Rect(full).Op(), f32.Pt(0, h), f32.Pt(0, h*0.70),
		color.NRGBA{0, 0, 0, 0x90}, color.NRGBA{0, 0, 0, 0})
}

// welcomeIntroBackground keeps the intro backgrounds saturated and colorful
// while retaining dark areas for readable white text. The Home outro uses
// welcomeBackground directly so its transition remains unchanged.
func welcomeIntroBackground(gtx C, full image.Rectangle, since time.Duration, c1, c2 color.NRGBA) {
	welcomeBackground(gtx, full, since, c1, c2)
	if full.Dx() <= 0 || full.Dy() <= 0 {
		return
	}
	w, h := float32(full.Max.X), float32(full.Max.Y)
	fillGradient(gtx, clip.Rect(full).Op(),
		f32.Pt(-w*0.15, -h*0.10), f32.Pt(w*0.90, h*1.05),
		withAlpha(c1, 0x38), withAlpha(c1, 0))
	fillGradient(gtx, clip.Rect(full).Op(),
		f32.Pt(w*1.05, h*0.05), f32.Pt(w*0.10, h*1.05),
		withAlpha(c2, 0x30), withAlpha(c2, 0))
}

// welcomeEarthGradient rises from below the window like a colourful planet
// horizon. Many low-opacity circles make a smooth radial gradient without a
// visible outline or a cartoon ring.
func welcomeEarthGradient(gtx C, full image.Rectangle, since time.Duration) {
	if full.Dx() <= 0 || full.Dy() <= 0 {
		return
	}
	rise := easeOut(float32(since) / float32(welcomeSplashFor))
	if motionOff {
		rise = 1
	}
	radius := max(full.Dx(), full.Dy()) * 4 / 5
	center := image.Pt(full.Max.X/2, full.Max.Y+gtx.Dp(150)-int(rise*float32(gtx.Dp(90))))
	const steps = 48
	deepViolet := color.NRGBA{0x24, 0x16, 0x50, 0xff}
	deepBlue := color.NRGBA{0x12, 0x35, 0x70, 0xff}
	deepTeal := color.NRGBA{0x0e, 0x55, 0x60, 0xff}
	for i := steps; i >= 1; i-- {
		t := float32(i) / steps
		r := int(float32(radius) * t)
		col := blend(deepViolet, deepBlue, 1-t)
		if t < 0.55 {
			col = blend(col, deepTeal, (0.55-t)*0.65)
		}
		if t < 0.22 {
			col = blend(col, welcomeBlue, (0.22-t)*0.35)
		}
		glow := image.Rectangle{Min: center.Sub(image.Pt(r, r)), Max: center.Add(image.Pt(r, r))}
		paint.FillShape(gtx.Ops, faded(col, 0.035), clip.Ellipse(glow).Op(gtx.Ops))
	}
}

// welcomeTextAt draws a small, single-line label at an absolute position in
// the current operation space.
func (a *App) welcomeTextAt(gtx C, x, y int, value string, size unit.Sp, col color.NRGBA) {
	l := material.Body2(a.th, value)
	l.Color, l.TextSize, l.MaxLines = col, size, 1
	cg := gtx
	cg.Constraints.Min = image.Point{}
	cg.Constraints.Max = image.Pt(gtx.Dp(600), gtx.Dp(100))
	m := recordWidget(cg, l.Layout)
	t := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
	m.call.Add(gtx.Ops)
	t.Pop()
}

// welcomePlaceRise gives each line a restrained, staggered entrance.
func (a *App) welcomePlaceRise(gtx C, full image.Rectangle, x, y int, since time.Duration, delay float32, w layout.Widget) {
	p := easeOut((float32(since.Seconds()) - delay) / 0.45)
	if motionOff {
		p = 1
	}
	defer paint.PushOpacity(gtx.Ops, p).Pop()
	defer op.Offset(image.Pt(0, int((1-p)*float32(gtx.Dp(10))))).Push(gtx.Ops).Pop()
	a.welcomePlace(gtx, full, x, y, w)
}

// welcomeFeatureCards are quiet capability chips on the platform page.
func (a *App) welcomeFeatureCards(gtx C, full image.Rectangle, x, y int, since time.Duration) {
	labels := []string{"Write", "Organize", "Collaborate"}
	colours := []color.NRGBA{welcomeViolet, welcomeBlue, welcomeTeal}
	row := func(gtx C) D {
		children := make([]layout.Widget, 0, len(labels))
		for i, label := range labels {
			i, label := i, label
			p := easeOut((float32(since.Seconds()) - float32(i)*0.12) / 0.45)
			if motionOff {
				p = 1
			}
			children = append(children, func(gtx C) D {
				defer paint.PushOpacity(gtx.Ops, p).Pop()
				defer op.Offset(image.Pt(0, int((1-p)*float32(gtx.Dp(8))))).Push(gtx.Ops).Pop()
				return a.welcomeFeatureCard(gtx, label, colours[i])
			})
		}
		return flowGap(gtx, 10, children...)
	}
	a.welcomePlace(gtx, full, x, y, row)
}

func (a *App) welcomeFeatureCard(gtx C, label string, col color.NRGBA) D {
	w, h := gtx.Dp(132), gtx.Dp(46)
	r := image.Rectangle{Max: image.Pt(w, h)}
	gradient(gtx, r, color.NRGBA{0x0e, 0x11, 0x1d, 0xd0}, color.NRGBA{0x17, 0x14, 0x2b, 0xd0}, clip.UniformRRect(r, gtx.Dp(9)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, withAlpha(col, 0x45), clip.Stroke{Path: clip.UniformRRect(r, gtx.Dp(9)).Path(gtx.Ops), Width: float32(gtx.Dp(1))}.Op())
	bar := image.Rect(gtx.Dp(1), gtx.Dp(10), gtx.Dp(3), h-gtx.Dp(10))
	gradient(gtx, bar, col, withAlpha(col, 0x20), clip.Rect(bar).Op())
	a.welcomeTextAt(gtx, gtx.Dp(15), gtx.Dp(14), trText(label), unit.Sp(12), color.NRGBA{0xd8, 0xde, 0xee, 0xff})
	return D{Size: r.Max}
}
