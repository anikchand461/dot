package ui

import (
	"image"
	"image/color"
	"time"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

const welcomeOutroFor = 1100 * time.Millisecond

// welcomeOutro reveals Home through a glowing rounded portal. The portal
// starts at the centre and expands until the normal app layout takes over.
func (a *App) welcomeOutro(gtx C) {
	full := image.Rectangle{Max: gtx.Constraints.Max}
	if full.Dx() <= 0 || full.Dy() <= 0 {
		return
	}
	now := gtx.Now
	if now.IsZero() {
		now = time.Now()
	}
	if a.tourUI.outroAt.IsZero() {
		a.tourUI.outroAt = now
	}
	p := clamp01(float32(now.Sub(a.tourUI.outroAt)) / float32(welcomeOutroFor))
	if motionOff || p >= 1 {
		a.finishTour()
		return
	}

	elapsed := now.Sub(a.tourUI.outroAt)
	if elapsed < 0 {
		elapsed = 0
	}
	welcomeBackground(gtx, full, elapsed,
		color.NRGBA{R: 0x17, G: 0x12, B: 0x38, A: 0xff},
		color.NRGBA{R: 0x32, G: 0x1a, B: 0x55, A: 0xff})

	eased := easeOut(p)
	centre := image.Pt(full.Max.X/2, full.Max.Y/2)
	scale := 0.14 + 0.86*eased
	portalW := max(1, int(float32(full.Dx())*scale))
	portalH := max(1, int(float32(full.Dy())*scale))
	portal := image.Rectangle{Min: centre.Sub(image.Pt(portalW/2, portalH/2))}
	portal.Max = portal.Min.Add(image.Pt(portalW, portalH))
	radius := min(gtx.Dp(28), min(portalW, portalH)/4)
	radius = int(float32(radius) * (1 - eased))
	glowFade := 1 - smooth(clamp01((p-0.62)/0.38))
	welcomePortalGlow(gtx, portal, radius, glowFade)

	// Clip a miniature Home preview to the expanding rounded window. The
	// preview uses the same scale as the portal, so the whole window grows
	// together instead of merely cropping a static screen.
	portalClip := clip.UniformRRect(portal, radius).Push(gtx.Ops)
	paint.FillShape(gtx.Ops, color.NRGBA{R: 0x10, G: 0x16, B: 0x2b, A: 0xff}, clip.UniformRRect(portal, radius).Op(gtx.Ops))
	transform := op.Affine(f32.AffineId().Scale(f32.Pt(float32(centre.X), float32(centre.Y)), f32.Pt(scale, scale))).Push(gtx.Ops)
	opacity := paint.PushOpacity(gtx.Ops, clamp01(0.22+0.78*eased))
	a.welcomeOutroPreview(gtx, full, p)
	opacity.Pop()
	transform.Pop()
	portalClip.Pop()

	// A crisp gradient edge sits over the soft aura, then dissolves as Home
	// becomes the real full-window interface.
	if glowFade > 0.01 {
		border := clip.Stroke{Path: clip.UniformRRect(portal, radius).Path(gtx.Ops), Width: float32(gtx.Dp(2))}.Op()
		fillGradient(gtx, border,
			f32.Pt(float32(portal.Min.X), float32(portal.Min.Y)),
			f32.Pt(float32(portal.Max.X), float32(portal.Max.Y)),
			faded(welcomeViolet, glowFade), faded(welcomeTeal, glowFade))
	}

	// The brand mark dissolves as the portal opens into Home.
	if p < 0.5 {
		markOpacity := paint.PushOpacity(gtx.Ops, clamp01(1-p/0.5))
		a.welcomePlace(gtx, full, centre.X, centre.Y-gtx.Dp(32), func(gtx C) D {
			return logoMark(gtx, gtx.Dp(64))
		})
		markOpacity.Pop()
	}
	gtx.Execute(op.InvalidateCmd{})
}

// welcomePortalGlow draws a layered aura and a soft coloured edge around the
// expanding portal. strength fades the effect away before the Home handoff.
func welcomePortalGlow(gtx C, portal image.Rectangle, radius int, strength float32) {
	if strength <= 0 {
		return
	}
	for i := 6; i >= 1; i-- {
		spread := i * gtx.Dp(3)
		glow := portal.Inset(-spread)
		glowRadius := min(radius+spread, min(glow.Dx(), glow.Dy())/2)
		col := blend(welcomeViolet, welcomeTeal, float32(i)/6)
		paint.FillShape(gtx.Ops, faded(col, 0.045*strength), clip.UniformRRect(glow, glowRadius).Op(gtx.Ops))
	}
	for i := 3; i >= 1; i-- {
		col := blend(welcomeBlue, welcomeViolet, float32(i)/3)
		paint.FillShape(gtx.Ops, faded(col, 0.10*strength), clip.Stroke{
			Path:  clip.UniformRRect(portal, radius).Path(gtx.Ops),
			Width: float32(i * gtx.Dp(2)),
		}.Op())
	}
}

// welcomeOutroPreview is a lightweight, animated Home-like scene. It avoids
// loading folders or starting Home's interactions during the intro. Sidebar
// rows and notebook cards enter in a small stagger behind the portal bloom.
func (a *App) welcomeOutroPreview(gtx C, full image.Rectangle, progress float32) {
	progress = clamp01(progress)
	gradient(gtx, full, color.NRGBA{16, 18, 24, 255}, color.NRGBA{23, 20, 39, 255}, clip.Rect(full).Op())
	sideW := full.Dx() / 4
	sidebar := image.Rect(0, 0, sideW, full.Max.Y)
	paint.FillShape(gtx.Ops, color.NRGBA{13, 16, 24, 255}, clip.Rect(sidebar).Op())
	paint.FillShape(gtx.Ops, color.NRGBA{43, 53, 82, 255}, clip.Rect(image.Rect(sideW-1, 0, sideW, full.Max.Y)).Op())

	brandP := clamp01(progress / 0.35)
	if motionOff {
		brandP = 1
	}
	if brandP > 0 {
		brandOpacity := paint.PushOpacity(gtx.Ops, brandP)
		brandOffset := op.Offset(image.Pt(gtx.Dp(24), gtx.Dp(22))).Push(gtx.Ops)
		logoMark(gtx, gtx.Dp(28))
		brandOffset.Pop()
		brandOpacity.Pop()
	}

	for i := 0; i < 6; i++ {
		lineP := clamp01((progress - float32(i)*0.045) / 0.58)
		if motionOff {
			lineP = 1
		}
		if lineP <= 0 {
			continue
		}
		y := gtx.Dp(70) + i*gtx.Dp(42) + int((1-smooth(lineP))*float32(gtx.Dp(10)))
		line := image.Rect(gtx.Dp(24), y, sideW-gtx.Dp(24), y+gtx.Dp(4))
		lineOpacity := paint.PushOpacity(gtx.Ops, lineP)
		paint.FillShape(gtx.Ops, faded(cMuted, 0.22), clip.Rect(line).Op())
		lineOpacity.Pop()
	}

	contentX := sideW + gtx.Dp(28)
	// A quiet header and search well make the preview read as Home rather
	// than as an unrelated loading screen.
	header := image.Rect(contentX, gtx.Dp(30), full.Max.X-gtx.Dp(28), gtx.Dp(38))
	headerOpacity := paint.PushOpacity(gtx.Ops, clamp01(progress/0.45))
	paint.FillShape(gtx.Ops, faded(cMuted, 0.28), clip.Rect(header).Op())
	search := image.Rect(contentX, gtx.Dp(50), full.Max.X-gtx.Dp(28), gtx.Dp(66))
	gradient(gtx, search, color.NRGBA{28, 29, 42, 180}, color.NRGBA{34, 28, 53, 180}, clip.UniformRRect(search, gtx.Dp(8)).Op(gtx.Ops))
	headerOpacity.Pop()

	for row := 0; row < 2; row++ {
		for col := 0; col < 3; col++ {
			index := row*3 + col
			cardP := clamp01((progress - float32(index)*0.045) / 0.62)
			if motionOff {
				cardP = 1
			}
			if cardP <= 0 {
				continue
			}
			x := contentX + col*gtx.Dp(150)
			y := gtx.Dp(84) + row*gtx.Dp(150) + int((1-smooth(cardP))*float32(gtx.Dp(18)))
			if x+gtx.Dp(126) > full.Max.X-gtx.Dp(20) {
				continue
			}
			card := image.Rect(x, y, x+gtx.Dp(126), y+gtx.Dp(116))
			cardOpacity := paint.PushOpacity(gtx.Ops, cardP)
			gradient(gtx, card, color.NRGBA{28, 29, 42, 255}, color.NRGBA{34, 28, 53, 255}, clip.UniformRRect(card, gtx.Dp(10)).Op(gtx.Ops))
			paint.FillShape(gtx.Ops, faded([]color.NRGBA{welcomeViolet, welcomeBlue, welcomeTeal}[col], 0.35), clip.Rect(image.Rect(card.Min.X+gtx.Dp(12), card.Min.Y+gtx.Dp(14), card.Max.X-gtx.Dp(12), card.Min.Y+gtx.Dp(17))).Op())
			for line := 0; line < 3; line++ {
				lineY := card.Min.Y + gtx.Dp(42) + line*gtx.Dp(18)
				paint.FillShape(gtx.Ops, faded(cMuted, 0.20), clip.Rect(image.Rect(card.Min.X+gtx.Dp(12), lineY, card.Max.X-gtx.Dp(18)+line*gtx.Dp(8), lineY+gtx.Dp(3))).Op())
			}
			cardOpacity.Pop()
		}
	}
}
