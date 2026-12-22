package ui

import (
	"image"
	"image/color"
	"math"
	"time"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"dot/internal/canvas"
)

func welcomeArtColors(kind string) (color.NRGBA, color.NRGBA) {
	switch kind {
	case "write":
		return color.NRGBA{0x6b, 0x2c, 0x12, 0xff}, color.NRGBA{0xb0, 0x4c, 0x2a, 0xff}
	case "shapes":
		return color.NRGBA{0x07, 0x3b, 0x5c, 0xff}, color.NRGBA{0x08, 0x7f, 0x8c, 0xff}
	case "organize":
		return color.NRGBA{0x5a, 0x17, 0x48, 0xff}, color.NRGBA{0xa8, 0x3b, 0x62, 0xff}
	case "collaborate":
		return color.NRGBA{0x06, 0x3f, 0x46, 0xff}, color.NRGBA{0x08, 0x7b, 0x6c, 0xff}
	case "account":
		return color.NRGBA{0x20, 0x2c, 0x78, 0xff}, color.NRGBA{0x4b, 0x3c, 0xa8, 0xff}
	default:
		return color.NRGBA{0x07, 0x5b, 0x4a, 0xff}, color.NRGBA{0x15, 0x9b, 0x78, 0xff}
	}
}

func welcomeSceneAccent(kind string) color.NRGBA {
	switch kind {
	case "write":
		return welcomeOrange
	case "shapes", "platform":
		return welcomeBlue
	case "organize":
		return welcomePink
	case "collaborate":
		return welcomeTeal
	case "account":
		return welcomeIndigo
	case "finish":
		return welcomeGreen
	default:
		return welcomeViolet
	}
}

func welcomeSceneSecondary(kind string) color.NRGBA {
	switch kind {
	case "write":
		return welcomeYellow
	case "shapes":
		return welcomeTeal
	case "organize":
		return welcomeOrange
	case "collaborate":
		return welcomeBlue
	case "account":
		return welcomeBlue
	case "finish":
		return welcomeTeal
	case "platform":
		return welcomeTeal
	default:
		return welcomeBlue
	}
}

func welcomeDp(gtx C, v int) int { return gtx.Dp(unit.Dp(v)) }

func welcomeRectCenter(r image.Rectangle) image.Point {
	return image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2)
}

// welcomeShowcase lays out cinematic full-screen pages. The artwork is a
// minimal animated scene, leaving the large title and body as the focus.
func (a *App) welcomeShowcase(gtx C, full image.Rectangle, st tourStep, since time.Duration) {
	in := easeOut(float32(since.Seconds()) / 0.45)
	if motionOff {
		in = 1
	}
	defer paint.PushOpacity(gtx.Ops, in).Pop()
	defer op.Offset(image.Pt(0, int((1-in)*float32(gtx.Dp(12))))).Push(gtx.Ops).Pop()
	center := image.Pt(full.Max.X/2, full.Max.Y/2)
	artW := min(gtx.Dp(640), full.Dx()-gtx.Dp(64))
	artH := min(gtx.Dp(320), max(gtx.Dp(170), full.Dy()-gtx.Dp(360)))
	artY := max(gtx.Dp(56), center.Y-artH/2-gtx.Dp(40))
	art := image.Rect(center.X-artW/2, artY, center.X+artW/2, artY+artH)
	a.welcomeCinematicScene(gtx, art, welcomeSceneAccent(st.art), st.art, since)
	titleY := art.Max.Y + gtx.Dp(24)
	a.welcomePlaceRise(gtx, full, center.X, titleY, since, 0.15, func(gtx C) D {
		return a.welcomeTitle(gtx, trText(st.title))
	})
	bodyY := titleY + gtx.Dp(52)
	a.welcomePlaceRise(gtx, full, center.X, bodyY, since, 0.30, func(gtx C) D {
		return a.welcomeBody(gtx, trText(st.body))
	})
	a.welcomeButtons(gtx, full, true)
}

func welcomeSceneName(kind string) string {
	switch kind {
	case "write":
		return "Write"
	case "shapes":
		return "Shapes"
	case "organize":
		return "Organize"
	case "collaborate":
		return "Live"
	case "account":
		return "Account"
	case "finish":
		return "Home"
	default:
		return "Workspace"
	}
}

// welcomeCinematicScene draws a dark glass stage with a soft aura and one
// animated gradient ribbon. Each page adds only a few minimal motifs.
func (a *App) welcomeCinematicScene(gtx C, r image.Rectangle, accent color.NRGBA, kind string, since time.Duration) {
	softShadow(gtx, r, gtx.Dp(18))
	secondary := welcomeSceneSecondary(kind)
	gradient(gtx, r, blend(color.NRGBA{0x0b, 0x0d, 0x18, 0xff}, accent, 0.20), blend(color.NRGBA{0x16, 0x12, 0x28, 0xff}, secondary, 0.24), clip.UniformRRect(r, gtx.Dp(16)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, withAlpha(accent, 0x80), clip.Stroke{Path: clip.UniformRRect(r, gtx.Dp(16)).Path(gtx.Ops), Width: float32(gtx.Dp(1))}.Op())
	a.welcomeTextAt(gtx, r.Min.X+gtx.Dp(20), r.Min.Y+gtx.Dp(14), "dot!  /  "+welcomeSceneName(kind), unit.Sp(10), color.NRGBA{0xc5, 0xd2, 0xe8, 0xff})
	content := image.Rect(r.Min.X+gtx.Dp(20), r.Min.Y+gtx.Dp(44), r.Max.X-gtx.Dp(20), r.Max.Y-gtx.Dp(20))
	if content.Empty() {
		return
	}
	welcomeAura(gtx, content, accent)
	welcomeRibbon(gtx, content, accent, kind, since)
	switch kind {
	case "write":
		a.welcomeWriteScene(gtx, content, since)
	case "shapes":
		a.welcomeShapesSceneDetailed(gtx, content, since)
	case "organize":
		a.welcomeOrganizeSceneDetailed(gtx, content, since)
	case "collaborate":
		a.welcomeCollaborateSceneDetailed(gtx, content, since)
	case "account":
		a.welcomeAccountScene(gtx, content)
	case "finish":
		a.welcomeFinishSceneDetailed(gtx, content, since)
	default:
		a.welcomePlatformScene(gtx, content, since)
	}
}

// welcomeAura is a soft pool of colour, not a visible ring or orb outline.
func welcomeAura(gtx C, r image.Rectangle, accent color.NRGBA) {
	center := welcomeRectCenter(r)
	for i := 32; i >= 1; i-- {
		radius := min(r.Dx(), r.Dy()) * i / 64
		if radius <= 0 {
			continue
		}
		glow := image.Rectangle{Min: center.Sub(image.Pt(radius, radius)), Max: center.Add(image.Pt(radius, radius))}
		paint.FillShape(gtx.Ops, faded(accent, 0.026), clip.Ellipse(glow).Op(gtx.Ops))
	}
}

// welcomeRibbon gives each page its own cinematic motion: different speed,
// amplitude, frequency, direction, and gradient colours.
func welcomeRibbon(gtx C, r image.Rectangle, accent color.NRGBA, kind string, since time.Duration) {
	progress := easeOut(float32(since.Seconds()) / 1.2)
	if motionOff {
		progress = 1
	}
	if progress <= 0.01 {
		return
	}
	center := welcomeRectCenter(r)
	t := float32(since.Seconds())
	if motionOff {
		t = 0
	}
	amplitude, frequency, speed := float32(0.18), float32(2.0), float32(0.35)
	switch kind {
	case "write":
		amplitude, frequency, speed = 0.12, 1.0, 0.25
	case "shapes":
		amplitude, frequency, speed = 0.08, 3.0, 0.55
	case "organize":
		amplitude, frequency, speed = 0.22, 1.5, 0.20
	case "collaborate":
		amplitude, frequency, speed = 0.25, 2.5, 0.75
	case "account":
		amplitude, frequency, speed = 0.10, 1.0, 0.15
	case "finish":
		amplitude, frequency, speed = 0.16, 2.0, 0.30
	}
	second := welcomeSceneSecondary(kind)
	var path clip.Path
	path.Begin(gtx.Ops)
	const n = 36
	for i := 0; i <= n; i++ {
		u := progress * float32(i) / n
		x := float32(r.Min.X) + float32(r.Dx())*u
		if kind == "organize" {
			x = float32(r.Max.X) - float32(r.Dx())*u
		}
		y := float32(center.Y) + float32(r.Dy())*amplitude*float32(math.Sin(float64(u*math.Pi*frequency+t*speed)))
		if i == 0 {
			path.MoveTo(f32.Pt(x, y))
		} else {
			path.LineTo(f32.Pt(x, y))
		}
	}
	fillGradient(gtx, clip.Stroke{Path: path.End(), Width: float32(gtx.Dp(2))}.Op(),
		f32.Pt(float32(r.Min.X), float32(center.Y)), f32.Pt(float32(r.Max.X), float32(center.Y)), accent, second)
}

func (a *App) welcomeWriteScene(gtx C, r image.Rectangle, since time.Duration) {
	progress := easeOut(float32(since.Seconds()) / 2.2)
	if motionOff {
		progress = 1
	}
	page := r.Inset(gtx.Dp(28))
	if page.Empty() {
		return
	}
	accent := welcomeSceneAccent("write")
	secondary := welcomeSceneSecondary("write")
	gradient(gtx, page, blend(color.NRGBA{0x17, 0x1d, 0x2b, 0xf0}, accent, 0.20), blend(color.NRGBA{0x1d, 0x22, 0x35, 0xf0}, secondary, 0.24), clip.UniformRRect(page, gtx.Dp(8)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, withAlpha(accent, 0x50), clip.Stroke{Path: clip.UniformRRect(page, gtx.Dp(8)).Path(gtx.Ops), Width: 1}.Op())

	// Caveat is a real handwriting font already embedded in dot!. Reveal the
	// glyphs from left to right while the pen follows the writing edge.
	l := material.Body1(a.th, "Hello, ideas!")
	l.Font = canvas.GioFont("Caveat", false, false)
	l.Color, l.TextSize, l.MaxLines = color.NRGBA{0xff, 0xff, 0xff, 0xff}, unit.Sp(34), 1
	cg := gtx
	cg.Constraints.Min = image.Point{}
	cg.Constraints.Max = image.Pt(page.Dx()-gtx.Dp(48), gtx.Dp(90))
	m := recordWidget(cg, l.Layout)
	textX := page.Min.X + gtx.Dp(24)
	textY := page.Min.Y + gtx.Dp(48)
	revealW := int(float32(m.dims.Size.X) * progress)
	if revealW > 0 {
		offset := op.Offset(image.Pt(textX, textY)).Push(gtx.Ops)
		reveal := clip.Rect(image.Rect(0, 0, revealW, m.dims.Size.Y)).Push(gtx.Ops)
		m.call.Add(gtx.Ops)
		reveal.Pop()
		offset.Pop()
	}
	penX := textX + revealW
	penY := textY + int(float32(m.dims.Size.Y)*0.72)
	var pen clip.Path
	pen.Begin(gtx.Ops)
	pen.MoveTo(f32.Pt(float32(penX), float32(penY)))
	pen.LineTo(f32.Pt(float32(penX+14), float32(penY-20)))
	paint.FillShape(gtx.Ops, accent, clip.Stroke{Path: pen.End(), Width: float32(gtx.Dp(4))}.Op())
	paint.FillShape(gtx.Ops, cWhite, clip.Ellipse(image.Rect(penX-3, penY-3, penX+3, penY+3)).Op(gtx.Ops))
}

func (a *App) welcomeShapesScene(gtx C, r image.Rectangle) {
	nodeW := min(gtx.Dp(100), r.Dx()/3)
	nodeH := gtx.Dp(44)
	left := image.Rect(r.Min.X+gtx.Dp(28), r.Min.Y+gtx.Dp(48), r.Min.X+gtx.Dp(28)+nodeW, r.Min.Y+gtx.Dp(48)+nodeH)
	right := image.Rect(r.Max.X-gtx.Dp(28)-nodeW, r.Min.Y+gtx.Dp(48), r.Max.X-gtx.Dp(28), r.Min.Y+gtx.Dp(48)+nodeH)
	for i, node := range []image.Rectangle{left, right} {
		gradient(gtx, node, color.NRGBA{0x14, 0x18, 0x2b, 0xe0}, color.NRGBA{0x1d, 0x18, 0x35, 0xe0}, clip.UniformRRect(node, gtx.Dp(8)).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, withAlpha([]color.NRGBA{welcomeViolet, welcomeTeal}[i], 0x70), clip.Stroke{Path: clip.UniformRRect(node, gtx.Dp(8)).Path(gtx.Ops), Width: 1}.Op())
		a.welcomeTextAt(gtx, node.Min.X+gtx.Dp(10), node.Min.Y+gtx.Dp(13), []string{"Idea", "Next step"}[i], unit.Sp(10), color.NRGBA{0xd8, 0xe0, 0xf0, 0xff})
	}
	if right.Min.X > left.Max.X {
		y := left.Min.Y + left.Dy()/2
		var path clip.Path
		path.Begin(gtx.Ops)
		path.MoveTo(f32.Pt(float32(left.Max.X+gtx.Dp(8)), float32(y)))
		path.LineTo(f32.Pt(float32(right.Min.X-gtx.Dp(8)), float32(y)))
		fillGradient(gtx, clip.Stroke{Path: path.End(), Width: float32(gtx.Dp(2))}.Op(), f32.Pt(float32(left.Max.X), float32(y)), f32.Pt(float32(right.Min.X), float32(y)), welcomeViolet, welcomeTeal)
	}
}

func (a *App) welcomeOrganizeScene(gtx C, r image.Rectangle, since time.Duration) {
	labels := []string{"Notes", "Research", "Draft"}
	cardW := min(gtx.Dp(100), (r.Dx()-gtx.Dp(48))/3)
	cardH := gtx.Dp(64)
	for i, label := range labels {
		p := easeOut((float32(since.Seconds()) - float32(i)*0.12) / 0.55)
		if motionOff {
			p = 1
		}
		x := r.Min.X + gtx.Dp(24) + i*(cardW+gtx.Dp(10))
		y := r.Min.Y + gtx.Dp(48) + int((1-p)*float32(gtx.Dp(8)))
		card := image.Rect(x, y, x+cardW, y+cardH)
		gradient(gtx, card, color.NRGBA{0x15, 0x16, 0x2a, 0xe0}, color.NRGBA{0x20, 0x16, 0x35, 0xe0}, clip.UniformRRect(card, gtx.Dp(8)).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, faded([]color.NRGBA{welcomeViolet, welcomeBlue, welcomeTeal}[i], 0.35*p), clip.Stroke{Path: clip.UniformRRect(card, gtx.Dp(8)).Path(gtx.Ops), Width: 1}.Op())
		a.welcomeTextAt(gtx, card.Min.X+gtx.Dp(10), card.Min.Y+gtx.Dp(10), label, unit.Sp(10), color.NRGBA{0xd8, 0xe0, 0xf0, 0xff})
		paint.FillShape(gtx.Ops, faded(cMuted, 0.25*p), clip.Rect(image.Rect(card.Min.X+gtx.Dp(10), card.Min.Y+gtx.Dp(36), card.Max.X-gtx.Dp(12), card.Min.Y+gtx.Dp(39))).Op())
	}
}

func (a *App) welcomeCollaborateScene(gtx C, r image.Rectangle, since time.Duration) {
	colours := []color.NRGBA{welcomeViolet, welcomeTeal}
	names := []string{"Alex", "Maya"}
	for i := range colours {
		t := float32(since.Seconds())
		if motionOff {
			t = 0
		}
		x := r.Min.X + r.Dx()/(3+i) + int(18*float32(math.Sin(float64(t*0.7+float32(i)*2))))
		y := r.Min.Y + r.Dy()/2 + int(14*float32(math.Cos(float64(t*0.6+float32(i)))))
		x = max(r.Min.X+gtx.Dp(8), min(x, r.Max.X-gtx.Dp(58)))
		y = max(r.Min.Y+gtx.Dp(30), min(y, r.Max.Y-gtx.Dp(42)))
		a.welcomeCursor(gtx, x, y, names[i], colours[i])
	}
}

func (a *App) welcomeCursor(gtx C, x, y int, name string, col color.NRGBA) {
	var path clip.Path
	path.Begin(gtx.Ops)
	path.MoveTo(f32.Pt(float32(x), float32(y)))
	path.LineTo(f32.Pt(float32(x+11), float32(y+15)))
	path.LineTo(f32.Pt(float32(x+5), float32(y+14)))
	path.LineTo(f32.Pt(float32(x+2), float32(y+21)))
	path.LineTo(f32.Pt(float32(x-2), float32(y+19)))
	path.LineTo(f32.Pt(float32(x+1), float32(y+12)))
	path.LineTo(f32.Pt(float32(x-5), float32(y+10)))
	path.LineTo(f32.Pt(float32(x), float32(y)))
	paint.FillShape(gtx.Ops, col, clip.Outline{Path: path.End()}.Op())
	label := image.Rect(x+12, y+18, x+12+len(name)*6+14, y+34)
	paint.FillShape(gtx.Ops, color.NRGBA{0x0b, 0x10, 0x1b, 0xe8}, clip.UniformRRect(label, gtx.Dp(4)).Op(gtx.Ops))
	a.welcomeTextAt(gtx, label.Min.X+gtx.Dp(6), label.Min.Y+gtx.Dp(4), name, unit.Sp(9), col)
}

func (a *App) welcomeAccountScene(gtx C, r image.Rectangle) {
	center := welcomeRectCenter(r)
	d := gtx.Dp(72)
	badge := image.Rectangle{Min: center.Sub(image.Pt(d/2, d/2)), Max: center.Add(image.Pt(d/2, d/2))}
	paint.FillShape(gtx.Ops, color.NRGBA{0xf4, 0xf6, 0xfb, 0xff}, clip.Ellipse(badge).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, withAlpha(cWhite, 0x60), clip.Stroke{Path: clip.Ellipse(badge).Path(gtx.Ops), Width: 1}.Op())
	logoSize := gtx.Dp(48)
	t := op.Offset(image.Pt(center.X-logoSize/2, center.Y-logoSize/2)).Push(gtx.Ops)
	googleGLogo(gtx, logoSize)
	t.Pop()
}

func (a *App) welcomeFinishScene(gtx C, r image.Rectangle, since time.Duration) {
	labels := []string{"Today", "Notes", "Ideas"}
	cardW := min(gtx.Dp(96), (r.Dx()-gtx.Dp(48))/3)
	cardH := gtx.Dp(58)
	for i, label := range labels {
		p := easeOut((float32(since.Seconds()) - float32(i)*0.12) / 0.5)
		if motionOff {
			p = 1
		}
		x := r.Min.X + gtx.Dp(24) + i*(cardW+gtx.Dp(10))
		y := r.Min.Y + gtx.Dp(44) + int((1-p)*float32(gtx.Dp(8)))
		card := image.Rect(x, y, x+cardW, y+cardH)
		gradient(gtx, card, color.NRGBA{0x12, 0x18, 0x28, 0xe0}, color.NRGBA{0x18, 0x20, 0x30, 0xe0}, clip.UniformRRect(card, gtx.Dp(8)).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, faded([]color.NRGBA{welcomeViolet, welcomeBlue, welcomeTeal}[i], 0.35*p), clip.Stroke{Path: clip.UniformRRect(card, gtx.Dp(8)).Path(gtx.Ops), Width: 1}.Op())
		a.welcomeTextAt(gtx, card.Min.X+gtx.Dp(10), card.Min.Y+gtx.Dp(10), label, unit.Sp(10), color.NRGBA{0xd8, 0xe0, 0xf0, 0xff})
	}
	line := image.Rect(r.Min.X+gtx.Dp(24), r.Max.Y-gtx.Dp(22), r.Max.X-gtx.Dp(24), r.Max.Y-gtx.Dp(20))
	gradient(gtx, line, welcomeViolet, welcomeTeal, clip.Rect(line).Op())
}

func (a *App) welcomePlatformScene(gtx C, r image.Rectangle, since time.Duration) {
	screen := r.Inset(gtx.Dp(20))
	gradient(gtx, screen, color.NRGBA{0x10, 0x14, 0x26, 0xe0}, color.NRGBA{0x1b, 0x16, 0x35, 0xe0}, clip.UniformRRect(screen, gtx.Dp(10)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, withAlpha(welcomeBlue, 0x50), clip.Stroke{Path: clip.UniformRRect(screen, gtx.Dp(10)).Path(gtx.Ops), Width: 1}.Op())
	progress := easeOut(float32(since.Seconds()) / 0.8)
	if motionOff {
		progress = 1
	}
	for i := 0; i < 3; i++ {
		y := screen.Min.Y + welcomeDp(gtx, 34+i*22)
		x1 := screen.Min.X + gtx.Dp(20)
		x2 := x1 + int(float32(screen.Dx()-gtx.Dp(40))*clamp01(progress*1.2-float32(i)*0.15))
		line := image.Rect(x1, y, x2, y+gtx.Dp(3))
		if i == 0 {
			gradient(gtx, line, welcomeViolet, welcomeBlue, clip.Rect(line).Op())
		} else {
			paint.FillShape(gtx.Ops, faded(cMuted, 0.30), clip.Rect(line).Op())
		}
	}
}
