package ui

import (
	"image"
	"image/color"
	"runtime"
	"time"

	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"
)

// welcomeSplashFor is the duration of the opening animation. The first page
// stays visible until the user chooses Next, Right Arrow, Enter, or a click.
const welcomeSplashFor = 1800 * time.Millisecond

type welcomePlatformInfo struct {
	name, title, body string
	c1, c2            color.NRGBA
	windows           bool
}

// platformWelcome returns the platform-specific welcome page. These are
// dot! welcome pages, not a reproduction of the operating system setup.
func platformWelcome() welcomePlatformInfo {
	switch runtime.GOOS {
	case "darwin":
		return welcomePlatformInfo{
			name:  "macOS",
			title: "Welcome to dot! on macOS",
			body:  "Your notebooks, writing tools, and live rooms—ready on your Mac.",
			c1:    color.NRGBA{0x07, 0x3b, 0x5c, 0xff}, c2: color.NRGBA{0x4b, 0x3c, 0xa8, 0xff},
		}
	case "windows":
		return welcomePlatformInfo{
			name:  "Windows",
			title: "Welcome to dot! on Windows",
			body:  "Your notebooks, writing tools, and live rooms—ready on your PC.",
			c1:    color.NRGBA{0x07, 0x3b, 0x5c, 0xff}, c2: color.NRGBA{0x08, 0x7f, 0x8c, 0xff}, windows: true,
		}
	case "linux":
		return welcomePlatformInfo{
			name:  "Linux",
			title: "Welcome to dot! on Linux",
			body:  "Your notebooks, writing tools, and live rooms—ready on Linux.",
			c1:    color.NRGBA{0x07, 0x5b, 0x4a, 0xff}, c2: color.NRGBA{0x15, 0x9b, 0x78, 0xff},
		}
	default:
		return welcomePlatformInfo{
			name:  "dot!",
			title: "Welcome to dot!",
			body:  "Your notebooks, writing tools, and live rooms—ready to go.",
			c1:    color.NRGBA{0x07, 0x3b, 0x5c, 0xff}, c2: color.NRGBA{0x4b, 0x3c, 0xa8, 0xff},
		}
	}
}

// welcomeActive reports whether the current onboarding step is a full-screen
// welcome page rather than one of the usual tour cards.
func (a *App) welcomeActive() bool {
	t := &a.tourUI
	if !t.on || !t.onboarding || t.step < 0 || t.step >= len(t.steps) {
		return false
	}
	return t.steps[t.step].welcome || t.steps[t.step].platform || t.steps[t.step].art != ""
}

// welcomeKeys handles the keyboard while the normal window layout is paused
// for a full-screen welcome page. Left/Right move between pages; Enter also
// continues, and Escape skips the intro.
func (a *App) welcomeKeys(gtx C) {
	if a.tourUI.outro {
		return
	}
	for _, filter := range []key.Filter{{Name: key.NameEscape}, {Name: key.NameReturn}, {Name: key.NameEnter}, {Name: key.NameLeftArrow}, {Name: key.NameRightArrow}} {
		for {
			ev, ok := gtx.Event(filter)
			if !ok {
				break
			}
			e, ok := ev.(key.Event)
			if !ok || e.State != key.Press {
				continue
			}
			switch e.Name {
			case key.NameEscape:
				a.endTour()
			case key.NameReturn, key.NameEnter, key.NameRightArrow:
				a.tourNext()
			case key.NameLeftArrow:
				a.tourPrevious()
			}
			// Handle only one navigation action per frame. A single key press
			// must never advance twice and skip the final page.
			return
		}
	}
}

// welcomePage draws a full-screen opening. The normal Home or notebook layout
// is deliberately not drawn underneath it.
func (a *App) welcomePage(gtx C, st tourStep, since time.Duration) {
	full := image.Rectangle{Max: gtx.Constraints.Max}
	if full.Dx() <= 0 || full.Dy() <= 0 {
		return
	}
	info := platformWelcome()
	c1, c2 := info.c1, info.c2
	if st.welcome {
		c1, c2 = color.NRGBA{0x3b, 0x14, 0x68, 0xff}, color.NRGBA{0x8a, 0x23, 0x88, 0xff}
	} else if st.art != "" {
		c1, c2 = welcomeArtColors(st.art)
	}
	welcomeIntroBackground(gtx, full, since, c1, c2)
	if st.welcome {
		welcomeEarthGradient(gtx, full, since)
	}
	a.welcomePlace(gtx, full, full.Max.X/2, gtx.Dp(24), a.tourDots)
	switch {
	case st.welcome:
		a.welcomeSplash(gtx, full, since)
	case st.platform:
		a.welcomePlatform(gtx, full, info, since)
	default:
		a.welcomeShowcase(gtx, full, st, since)
	}
}

// welcomePlace centres a widget at x and puts its top at y, keeping it inside
// the window where possible.
func (a *App) welcomePlace(gtx C, full image.Rectangle, x, y int, w layout.Widget) {
	cg := gtx
	cg.Constraints.Min = image.Point{}
	cg.Constraints.Max.X = max(1, full.Max.X-gtx.Dp(48))
	m := recordWidget(cg, w)
	x = max(m.dims.Size.X/2+gtx.Dp(12), min(x, full.Max.X-m.dims.Size.X/2-gtx.Dp(12)))
	y = max(gtx.Dp(12), min(y, full.Max.Y-m.dims.Size.Y-gtx.Dp(12)))
	t := op.Offset(image.Pt(x-m.dims.Size.X/2, y)).Push(gtx.Ops)
	m.call.Add(gtx.Ops)
	t.Pop()
}

func (a *App) welcomeTitle(gtx C, value string) D {
	l := material.H2(a.th, value)
	l.Color, l.TextSize, l.Font.Weight, l.Alignment = color.NRGBA{0xff, 0xff, 0xff, 0xff}, unit.Sp(36), font.Bold, text.Middle
	return l.Layout(gtx)
}

func (a *App) welcomeBody(gtx C, value string) D {
	l := material.Body1(a.th, value)
	l.Color, l.TextSize, l.Alignment, l.MaxLines = color.NRGBA{0xd5, 0xdf, 0xf2, 0xff}, unit.Sp(16), text.Middle, 3
	return l.Layout(gtx)
}

// welcomeButtons shares the tour's clickables, so Return, Escape, Back, Skip,
// and Continue all behave like they do on the regular onboarding cards.
func (a *App) welcomeButtons(gtx C, full image.Rectangle, back bool) {
	t := &a.tourUI
	if t.step < 0 || t.step >= len(t.steps) {
		return
	}
	st := t.steps[t.step]
	account := t.onboarding && st.account
	last := t.onboarding && t.step == len(t.steps)-1
	var children []layout.FlexChild
	if back && t.step > 0 {
		children = append(children, layout.Rigid(func(gtx C) D {
			return a.chip(gtx, &t.back, "Back", false)
		}))
	}
	if !account && !last {
		children = append(children, layout.Rigid(func(gtx C) D { return a.chip(gtx, &t.skip, "Skip", false) }))
	}
	if account {
		children = append(children, layout.Rigid(func(gtx C) D {
			return a.gradientButton(gtx, &t.accountSignIn, googleGIcon, "Sign in with Google", welcomeBlue, welcomeTeal)
		}))
	}
	label := "Continue"
	if account {
		label = "Skip for now"
	} else if last {
		label = "Get started"
	}
	nextColor, nextSecondary := welcomeIndigo, welcomeBlue
	switch {
	case st.welcome:
		nextColor, nextSecondary = welcomeViolet, welcomePink
	case st.platform:
		nextColor, nextSecondary = welcomeBlue, welcomeTeal
	case st.art != "":
		nextColor, nextSecondary = welcomeSceneAccent(st.art), welcomeSceneSecondary(st.art)
	}
	children = append(children, layout.Rigid(func(gtx C) D {
		return a.gradientButton(gtx, &t.next, gRight, label, nextColor, nextSecondary)
	}))
	spaced := make([]layout.FlexChild, 0, len(children)*2)
	for i, child := range children {
		if i > 0 {
			spaced = append(spaced, layout.Rigid(func(gtx C) D {
				return D{Size: image.Pt(gtx.Dp(12), 0)}
			}))
		}
		spaced = append(spaced, child)
	}
	a.welcomePlace(gtx, full, full.Max.X/2, full.Max.Y-gtx.Dp(84), func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, spaced...)
	})
}

// welcomeSplash opens with the dot! logo over a rising circular gradient,
// followed by the title and a fine gradient rule.
func (a *App) welcomeSplash(gtx C, full image.Rectangle, since time.Duration) {
	center := image.Pt(full.Max.X/2, full.Max.Y/2)
	logoSize := gtx.Dp(96)
	a.welcomePlace(gtx, full, center.X, center.Y-gtx.Dp(125), func(gtx C) D {
		return logoMark(gtx, logoSize)
	})
	titleY := center.Y + gtx.Dp(10)
	a.welcomePlaceRise(gtx, full, center.X, titleY, since, 0.15, func(gtx C) D {
		return a.welcomeTitle(gtx, trText("Welcome to dot!"))
	})
	a.welcomePlaceRise(gtx, full, center.X, titleY+gtx.Dp(62), since, 0.30, func(gtx C) D {
		return a.welcomeBody(gtx, trText("A fresh space for your ideas."))
	})
	progress := easeOut(float32(since) / float32(welcomeSplashFor))
	if motionOff {
		progress = 1
	}
	lineW := gtx.Dp(180)
	line := image.Rect(center.X-lineW/2, titleY+gtx.Dp(112), center.X-lineW/2+int(float32(lineW)*progress), titleY+gtx.Dp(114))
	if !line.Empty() {
		gradient(gtx, line, welcomeViolet, welcomePink, clip.Rect(line).Op())
	}
	a.welcomeButtons(gtx, full, false)
}

// welcomePlatform is the second cinematic full-screen page, with
// platform-specific colour and a minimal gradient scene.
func (a *App) welcomePlatform(gtx C, full image.Rectangle, info welcomePlatformInfo, since time.Duration) {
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
	a.welcomePlatformArt(gtx, art, info, since)
	titleY := art.Max.Y + gtx.Dp(24)
	a.welcomePlaceRise(gtx, full, center.X, titleY, since, 0.15, func(gtx C) D {
		return a.welcomeTitle(gtx, trText(info.title))
	})
	bodyY := titleY + gtx.Dp(56)
	a.welcomePlaceRise(gtx, full, center.X, bodyY, since, 0.30, func(gtx C) D {
		return a.welcomeBody(gtx, trText(info.body))
	})
	if bodyY+gtx.Dp(118) < full.Max.Y-gtx.Dp(110) {
		a.welcomeFeatureCards(gtx, full, center.X, bodyY+gtx.Dp(72), since)
	}
	a.welcomeButtons(gtx, full, true)
}

// welcomePlatformArt is the welcome-hand page. Two crisp halves approach
// from opposite sides and then gently rock together.
func (a *App) welcomePlatformArt(gtx C, r image.Rectangle, info welcomePlatformInfo, since time.Duration) {
	welcomeAura(gtx, r, blend(welcomeBlue, info.c2, 0.35))
	namasteGesture(gtx, welcomeRectCenter(r), gtx.Dp(170), since)
	a.welcomeTextAt(gtx, r.Min.X+gtx.Dp(20), r.Min.Y+gtx.Dp(14), "dot!  /  Welcome", unit.Sp(10), color.NRGBA{0xc5, 0xd2, 0xe8, 0xff})
	a.welcomeTextAt(gtx, r.Max.X-gtx.Dp(82), r.Min.Y+gtx.Dp(14), info.name, unit.Sp(10), color.NRGBA{0xc5, 0xd2, 0xe8, 0xff})
}
