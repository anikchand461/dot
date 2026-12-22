package ui

import (
	"image"
	"image/color"
	"math"
	"time"

	"gioui.org/f32"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// welcomeOrganizeSceneDetailed presents a folder sidebar and notebook cards
// that settle into a two-column library.
func (a *App) welcomeOrganizeSceneDetailed(gtx C, r image.Rectangle, since time.Duration) {
	folderW := r.Dx() / 4
	panel := image.Rect(r.Min.X+gtx.Dp(16), r.Min.Y+gtx.Dp(16), r.Min.X+folderW, r.Max.Y-gtx.Dp(16))
	gradient(gtx, panel, color.NRGBA{18, 20, 36, 240}, color.NRGBA{28, 20, 44, 240}, clip.UniformRRect(panel, gtx.Dp(8)).Op(gtx.Ops))
	a.welcomeTextAt(gtx, panel.Min.X+gtx.Dp(12), panel.Min.Y+gtx.Dp(12), "Library", 10, color.NRGBA{220, 226, 240, 255})
	folders := []string{"Work", "Personal", "Ideas"}
	for i, name := range folders {
		y := panel.Min.Y + welcomeDp(gtx, 42+i*34)
		row := image.Rect(panel.Min.X+gtx.Dp(8), y, panel.Max.X-gtx.Dp(8), y+gtx.Dp(26))
		if i == 0 {
			paint.FillShape(gtx.Ops, withAlpha(welcomePink, 0x30), clip.UniformRRect(row, gtx.Dp(5)).Op(gtx.Ops))
		}
		icon := image.Rect(row.Min.X+gtx.Dp(8), row.Min.Y+gtx.Dp(7), row.Min.X+gtx.Dp(20), row.Min.Y+gtx.Dp(18))
		paint.FillShape(gtx.Ops, withAlpha(welcomePink, 0x70), clip.UniformRRect(icon, 2).Op(gtx.Ops))
		a.welcomeTextAt(gtx, row.Min.X+gtx.Dp(28), row.Min.Y+gtx.Dp(6), name, 9, color.NRGBA{180, 192, 214, 255})
	}
	gridX := panel.Max.X + gtx.Dp(18)
	gap := gtx.Dp(10)
	cardW := (r.Max.X - gridX - gtx.Dp(18) - gap) / 2
	cardH := gtx.Dp(70)
	if cardW < gtx.Dp(40) {
		return
	}
	labels := []string{"Notes", "Research", "Draft", "Plan"}
	accents := []color.NRGBA{welcomeViolet, welcomeBlue, welcomePink, welcomeTeal}
	for i, label := range labels {
		p := easeOut((float32(since.Seconds()) - float32(i)*0.10) / 0.60)
		if motionOff {
			p = 1
		}
		col, row := i%2, i/2
		finalX := gridX + col*(cardW+gap)
		finalY := r.Min.Y + gtx.Dp(24) + row*(cardH+gap)
		x := finalX + int((1-p)*float32((i-1)*18))
		y := finalY + int((1-p)*float32(24))
		card := image.Rect(x, y, x+cardW, y+cardH)
		gradient(gtx, card, color.NRGBA{24, 25, 43, 245}, color.NRGBA{34, 27, 52, 245}, clip.UniformRRect(card, gtx.Dp(8)).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, faded(accents[i], 0.55*p), clip.Stroke{Path: clip.UniformRRect(card, gtx.Dp(8)).Path(gtx.Ops), Width: 1}.Op())
		paint.FillShape(gtx.Ops, faded(accents[i], 0.70*p), clip.Rect(image.Rect(card.Min.X+gtx.Dp(10), card.Min.Y+gtx.Dp(10), card.Max.X-gtx.Dp(10), card.Min.Y+gtx.Dp(13))).Op())
		a.welcomeTextAt(gtx, card.Min.X+gtx.Dp(10), card.Min.Y+gtx.Dp(20), label, 10, color.NRGBA{220, 226, 240, 255})
		for line := 0; line < 2; line++ {
			y := card.Min.Y + welcomeDp(gtx, 44+line*14)
			paint.FillShape(gtx.Ops, faded(cMuted, 0.25*p), clip.Rect(image.Rect(card.Min.X+gtx.Dp(10), y, card.Max.X-welcomeDp(gtx, 14+line*10), y+gtx.Dp(3))).Op())
		}
	}
}

// welcomeCollaborateSceneDetailed shows three actual dot! computer windows
// joining a live room, with animated connections and sync pulses.
func (a *App) welcomeCollaborateSceneDetailed(gtx C, r image.Rectangle, since time.Duration) {
	w := min(gtx.Dp(132), r.Dx()/4)
	h := gtx.Dp(82)
	y := r.Min.Y + gtx.Dp(42)
	xs := []int{r.Min.X + gtx.Dp(20), r.Min.X + (r.Dx()-w)/2, r.Max.X - gtx.Dp(20) - w}
	labels := []string{"You", "Alex", "Maya"}
	accents := []color.NRGBA{welcomeViolet, welcomeBlue, welcomeTeal}
	t := float32(since.Seconds())
	if motionOff {
		t = 0
	}
	for i := 0; i < 2; i++ {
		from := image.Pt(xs[i]+w, y+h/2)
		to := image.Pt(xs[i+1], y+h/2)
		progress := easeOut((t - 0.35 - float32(i)*0.18) / 0.70)
		welcomeArrow(gtx, from, to, progress, accents[i+1])
		welcomeConnectionPulse(gtx, from, to, t, accents[i+1])
	}
	for i := range xs {
		p := easeOut((t - float32(i)*0.14) / 0.60)
		if motionOff {
			p = 1
		}
		x := xs[i] + int((1-p)*float32((i-1)*28))
		a.welcomeComputer(gtx, image.Rect(x, y, x+w, y+h), accents[i], labels[i], p)
	}
}

func welcomeConnectionPulse(gtx C, from, to image.Point, t float32, col color.NRGBA) {
	u := float32(math.Mod(float64(t*0.55), 1))
	x := from.X + int(float32(to.X-from.X)*u)
	y := from.Y + int(float32(to.Y-from.Y)*u)
	d := gtx.Dp(6)
	paint.FillShape(gtx.Ops, col, clip.Ellipse(image.Rect(x-d/2, y-d/2, x+d/2, y+d/2)).Op(gtx.Ops))
}

func (a *App) welcomeComputer(gtx C, r image.Rectangle, accent color.NRGBA, label string, alpha float32) {
	defer paint.PushOpacity(gtx.Ops, alpha).Pop()
	center := welcomeRectCenter(r)
	standW := r.Dx() / 5
	stand := image.Rect(center.X-standW/2, r.Max.Y, center.X+standW/2, r.Max.Y+gtx.Dp(14))
	paint.FillShape(gtx.Ops, color.NRGBA{40, 46, 62, 255}, clip.Rect(stand).Op())
	base := image.Rect(center.X-standW, r.Max.Y+gtx.Dp(14), center.X+standW, r.Max.Y+gtx.Dp(18))
	paint.FillShape(gtx.Ops, color.NRGBA{52, 58, 76, 255}, clip.UniformRRect(base, 2).Op(gtx.Ops))
	gradient(gtx, r, color.NRGBA{15, 19, 32, 255}, color.NRGBA{25, 22, 43, 255}, clip.UniformRRect(r, gtx.Dp(8)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, faded(accent, 0.65), clip.Stroke{Path: clip.UniformRRect(r, gtx.Dp(8)).Path(gtx.Ops), Width: 1}.Op())
	bar := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+gtx.Dp(16))
	paint.FillShape(gtx.Ops, color.NRGBA{10, 14, 25, 255}, clip.Rect(bar).Op())
	for i := 0; i < 3; i++ {
		d := gtx.Dp(4)
		x := r.Min.X + welcomeDp(gtx, 7+i*8)
		paint.FillShape(gtx.Ops, color.NRGBA{75, 84, 105, 255}, clip.Ellipse(image.Rect(x, r.Min.Y+gtx.Dp(6), x+d, r.Min.Y+gtx.Dp(6)+d)).Op(gtx.Ops))
	}
	a.welcomeTextAt(gtx, r.Min.X+gtx.Dp(38), r.Min.Y+gtx.Dp(3), "dot!", 8, color.NRGBA{180, 192, 214, 255})
	for i := 0; i < 3; i++ {
		y := r.Min.Y + welcomeDp(gtx, 28+i*15)
		paint.FillShape(gtx.Ops, faded(cMuted, 0.28), clip.Rect(image.Rect(r.Min.X+gtx.Dp(10), y, r.Max.X-welcomeDp(gtx, 12+i*9), y+gtx.Dp(3))).Op())
	}
	a.welcomeTextAt(gtx, r.Min.X+gtx.Dp(10), r.Max.Y+gtx.Dp(22), label, 9, accent)
}

// welcomeFinishSceneDetailed reveals a Home grid and draws a gradient check
// mark, giving the last page a deliberate completion animation.
func (a *App) welcomeFinishSceneDetailed(gtx C, r image.Rectangle, since time.Duration) {
	center := welcomeRectCenter(r)
	center.Y -= gtx.Dp(24)
	progress := easeOut(float32(since.Seconds()) / 1.0)
	if motionOff {
		progress = 1
	}
	radius := gtx.Dp(32)
	steps := 48
	drawSteps := int(float32(steps) * progress)
	if drawSteps > 0 {
		var arc clip.Path
		arc.Begin(gtx.Ops)
		for i := 0; i <= drawSteps; i++ {
			angle := -math.Pi/2 + 2*math.Pi*float64(i)/float64(steps)
			p := f32.Pt(float32(center.X)+float32(radius)*float32(math.Cos(angle)), float32(center.Y)+float32(radius)*float32(math.Sin(angle)))
			if i == 0 {
				arc.MoveTo(p)
			} else {
				arc.LineTo(p)
			}
		}
		fillGradient(gtx, clip.Stroke{Path: arc.End(), Width: float32(gtx.Dp(3))}.Op(), f32.Pt(float32(center.X-radius), float32(center.Y)), f32.Pt(float32(center.X+radius), float32(center.Y)), welcomeViolet, welcomeTeal)
	}
	checkP := clamp01((progress - 0.45) / 0.55)
	if checkP > 0 {
		var check clip.Path
		check.Begin(gtx.Ops)
		check.MoveTo(f32.Pt(float32(center.X-14), float32(center.Y)))
		check.LineTo(f32.Pt(float32(center.X-4), float32(center.Y+10)))
		check.LineTo(f32.Pt(float32(center.X+17), float32(center.Y-12)))
		paint.FillShape(gtx.Ops, faded(welcomeTeal, checkP), clip.Stroke{Path: check.End(), Width: float32(gtx.Dp(4))}.Op())
	}
	labels := []string{"Today", "Notes", "Ideas"}
	cardW := min(gtx.Dp(100), (r.Dx()-gtx.Dp(48))/3)
	cardH := gtx.Dp(48)
	for i, label := range labels {
		p := easeOut((float32(since.Seconds()) - 0.20 - float32(i)*0.10) / 0.55)
		if motionOff {
			p = 1
		}
		x := r.Min.X + gtx.Dp(24) + i*(cardW+gtx.Dp(10))
		y := r.Max.Y - gtx.Dp(62) + int((1-p)*float32(12))
		card := image.Rect(x, y, x+cardW, y+cardH)
		gradient(gtx, card, color.NRGBA{22, 28, 42, 245}, color.NRGBA{28, 32, 48, 245}, clip.UniformRRect(card, gtx.Dp(7)).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, faded([]color.NRGBA{welcomeViolet, welcomeBlue, welcomeTeal}[i], 0.45*p), clip.Stroke{Path: clip.UniformRRect(card, gtx.Dp(7)).Path(gtx.Ops), Width: 1}.Op())
		a.welcomeTextAt(gtx, card.Min.X+gtx.Dp(9), card.Min.Y+gtx.Dp(9), label, 9, color.NRGBA{220, 226, 240, 255})
	}
}
