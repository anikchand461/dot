package ui

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"dot/internal/account"
	"dot/internal/stats"
)

// Small touches of colour for Home: a soft glow at the top, a greeting
// with today's numbers, section titles with a coloured mark.

// homeGlow washes the top of Home with a faint violet-to-pink light.
func homeGlow(gtx C) {
	w, h := gtx.Constraints.Max.X, min(gtx.Constraints.Max.Y, gtx.Dp(460))
	a1, a2 := uint8(0x1c), uint8(0x12)
	if lightTheme {
		a1, a2 = 0x1e, 0x14
	}
	// Violet from the top, fading to nothing.
	r := clip.Rect{Max: image.Pt(w, h)}.Push(gtx.Ops)
	paint.LinearGradientOp{Stop1: f32.Pt(0, 0), Color1: withAlpha(hueViolet, a1), Stop2: f32.Pt(0, float32(h)), Color2: withAlpha(hueViolet, 0)}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	r.Pop()
	// A hint of pink towards the right, fading down too: drawn as thin
	// bands, each fainter, since one gradient can only fade one way.
	const bands = 24
	for i := range bands {
		y0, y1 := h*i/bands, h*(i+1)/bands
		k := 1 - float32(i)/bands
		b := clip.Rect{Min: image.Pt(0, y0), Max: image.Pt(w, y1)}.Push(gtx.Ops)
		paint.LinearGradientOp{Stop1: f32.Pt(float32(w)*0.45, 0), Color1: withAlpha(huePink, 0),
			Stop2: f32.Pt(float32(w), 0), Color2: withAlpha(huePink, uint8(float32(a2)*k*k))}.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		b.Pop()
	}
}

// onCard is a badge colour as text on a card: lighter on the dark theme,
// darker on the light one, so it reads on both.
func onCard(c color.NRGBA) color.NRGBA {
	if !lightTheme {
		return lighten(c)
	}
	d := func(v uint8) uint8 { return uint8(int(v) * 62 / 100) }
	return color.NRGBA{d(c.R), d(c.G), d(c.B), c.A}
}

// homeGreeting: "Good evening", then today's minutes, the streak and the
// badges as small chips that open Analytics.
func (a *App) homeGreeting(gtx C) D {
	h := &a.homeUI
	now := time.Now()
	chip := func(c *widget.Clickable, g glyph, hue color.NRGBA, label string) layout.Widget {
		return func(gtx C) D {
			return c.Layout(gtx, func(gtx C) D {
				m := recordWidget(gtx, func(gtx C) D {
					return layout.Inset{Top: 5, Bottom: 5, Left: 6, Right: 12}.Layout(gtx, func(gtx C) D {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx C) D {
								sz := gtx.Dp(22)
								r := image.Rectangle{Max: image.Pt(sz, sz)}
								paint.FillShape(gtx.Ops, withAlpha(hue, 0x30), clip.Ellipse(r).Op(gtx.Ops))
								isz := gtx.Dp(14)
								t := offset(gtx, (sz-isz)/2, (sz-isz)/2)
								g(gtx, isz, hue)
								t.Pop()
								return D{Size: r.Max}
							}),
							layout.Rigid(func(gtx C) D {
								return layout.Inset{Left: 8}.Layout(gtx, func(gtx C) D { return a.text(gtx, label, cText, 13) })
							}),
						)
					})
				})
				r := image.Rectangle{Max: m.dims.Size}
				bg, line := cardBG, cardLine
				if c.Hovered() {
					bg, line = cardHover, withAlpha(hue, 0x90)
				}
				paint.FillShape(gtx.Ops, bg, clip.UniformRRect(r, r.Dy()/2).Op(gtx.Ops))
				paint.FillShape(gtx.Ops, line, clip.Stroke{Path: clip.UniformRRect(r, r.Dy()/2).Path(gtx.Ops), Width: 1}.Op())
				m.call.Add(gtx.Ops)
				return m.dims
			})
		}
	}
	s := h.sum
	streak := fmt.Sprintf("%d-day streak", s.Streak)
	if s.Streak == 0 {
		streak = "Start a streak"
	}
	lv := a.currentLevel(now)
	person := func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx C) D { return a.homeAvatar(gtx, lv) }),
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Left: 14, Right: 8}.Layout(gtx, func(gtx C) D {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx C) D {
							l := material.Body1(a.th, greeting()+".")
							l.Font.Weight, l.Color, l.TextSize = font.SemiBold, cText, unit.Sp(17)
							return l.Layout(gtx)
						}),
						layout.Rigid(func(gtx C) D {
							msg := fmt.Sprintf("Level %d · %s · %s XP to Level %d", lv.level, stats.LevelName(lv.level), stats.Commas(lv.span-lv.into), lv.level+1)
							return a.text(gtx, msg, cMuted, 12.5)
						}),
					)
				})
			}),
		)
	}
	chips := []layout.Widget{
		chip(&h.chipToday, iconGlyph(icons.DeviceAccessTime), hueViolet, fmtDur(s.Today)+" today"),
		chip(&h.chipStreak, iconGlyph(icons.ImageFlashOn), hueOrange, streak),
		chip(&h.chipBadges, iconGlyph(icons.ActionStars), huePink, fmt.Sprintf("%d %s", h.badges, plural2(h.badges, "badge", "badges"))),
	}
	if h.news.Any() {
		chips = append(chips, a.newsChip)
	}
	return layout.Inset{Top: 22}.Layout(gtx, func(gtx C) D {
		// One row if it all fits; else the chips wrap below the greeting.
		if fitsInRow(gtx, gtx.Dp(8), append([]layout.Widget{person}, chips...)...) {
			ch := []layout.FlexChild{layout.Rigid(person)}
			for _, c := range chips {
				c := c
				ch = append(ch, layout.Rigid(func(gtx C) D { return layout.Inset{Left: 8}.Layout(gtx, c) }))
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx, ch...)
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(person),
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Top: 14}.Layout(gtx, func(gtx C) D { return flowGap(gtx, 8, chips...) })
			}),
		)
	})
}

// sectionTitle is a small heading with a coloured mark before it.
func (a *App) sectionTitle(gtx C, s string, c1, c2 color.NRGBA) D {
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx C) D {
			r := image.Rectangle{Max: image.Pt(gtx.Dp(4), gtx.Dp(16))}
			gradient(gtx, r, c1, c2, clip.UniformRRect(r, gtx.Dp(2)).Op(gtx.Ops))
			return D{Size: r.Max}
		}),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 9}.Layout(gtx, func(gtx C) D {
				l := material.Body2(a.th, s)
				l.Font.Weight, l.Color, l.TextSize = font.SemiBold, cText, unit.Sp(14)
				return l.Layout(gtx)
			})
		}),
	)
}

// themeButton switches light and dark.
func (a *App) themeButton(gtx C, c *widget.Clickable) D {
	g, label := gSun, "Light"
	if lightTheme {
		g, label = gMoon, "Dark"
	}
	return a.flatButton(gtx, c, g, label, false)
}

// homeAvatar is the profile picture with its level ring; clicking it
// opens a small menu.
func (a *App) homeAvatar(gtx C, lv levelState) D {
	h := &a.homeUI
	sz := gtx.Dp(60)
	d := h.avatarBtn.Layout(gtx, func(gtx C) D { return a.avatarRing(gtx, sz, lv, h.avatarBtn.Hovered()) })
	if h.avatarBtn.Hovered() && !h.avatarMenu {
		a.tooltip(gtx, "Your picture · level ring", image.Pt(d.Size.X/2, d.Size.Y+gtx.Dp(6)))
	}
	if !h.avatarMenu {
		return d
	}
	_, _, has := avatarImage()
	macro := op.Record(gtx.Ops)
	big := image.Rect(-gtx.Dp(4000), -gtx.Dp(4000), gtx.Dp(4000), gtx.Dp(4000))
	area := clip.Rect(big).Push(gtx.Ops)
	h.avatarAway.Layout(gtx, func(gtx C) D { return D{Size: big.Max} })
	area.Pop()
	lg := gtx
	lg.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(280), gtx.Dp(420))}
	list := recordWidget(lg, func(gtx C) D {
		return layout.UniformInset(4).Layout(gtx, func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Dp(200)
			item := func(c *widget.Clickable, g glyph, label string) layout.FlexChild {
				return layout.Rigid(func(gtx C) D { return a.menuRow(gtx, c, g, label, "") })
			}
			ch := []layout.FlexChild{item(&h.avChange, iconGlyph(icons.ImageCameraAlt), "Change picture…")}
			switch _, in := account.Current(); {
			case in && customPicture():
				ch = append(ch, item(&h.avRemove, iconGlyph(icons.ActionAccountCircle), "Use Google picture"))
			case has && !in:
				ch = append(ch, item(&h.avRemove, gDelete, "Remove picture"))
			}
			if who := a.accountItems(); len(who) > 0 {
				ch = append(ch, layout.Rigid(func(gtx C) D { // a line between picture and account
					return layout.Inset{Top: 4, Bottom: 4}.Layout(gtx, func(gtx C) D {
						sz := image.Pt(gtx.Constraints.Min.X, max(1, gtx.Dp(1)))
						paint.FillShape(gtx.Ops, cBorder, clip.Rect{Max: sz}.Op())
						return D{Size: sz}
					})
				}))
				ch = append(ch, who...)
			}
			ch = append(ch, a.profileItems()...)
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, ch...)
		})
	})
	t := offset(gtx, 0, d.Size.Y+gtx.Dp(8))
	r := image.Rectangle{Max: list.dims.Size}
	paint.FillShape(gtx.Ops, cShadow, clip.UniformRRect(r.Add(image.Pt(0, gtx.Dp(3))), gtx.Dp(10)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, cSurface, clip.UniformRRect(r, gtx.Dp(10)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, cBorder, clip.Stroke{Path: clip.UniformRRect(r, gtx.Dp(10)).Path(gtx.Ops), Width: 1}.Op())
	list.call.Add(gtx.Ops)
	t.Pop()
	op.Defer(gtx.Ops, macro.Stop())
	return d
}

// newsText says what's waiting: "2 new badges · a new level · 1 new recap".
func newsText(n stats.News) string {
	var parts []string
	if n.Badges > 0 {
		parts = append(parts, fmt.Sprintf("%d new %s", n.Badges, plural2(n.Badges, "badge", "badges")))
	}
	if n.Levels == 1 {
		parts = append(parts, "a new level")
	} else if n.Levels > 1 {
		parts = append(parts, fmt.Sprintf("%d new levels", n.Levels))
	}
	if n.Recaps > 0 {
		parts = append(parts, fmt.Sprintf("%d new %s", n.Recaps, plural2(n.Recaps, "recap", "recaps")))
	}
	return strings.Join(parts, " · ")
}

// newsChip is a bright chip in the greeting: what's new in Analytics.
func (a *App) newsChip(gtx C) D {
	h := &a.homeUI
	return h.chipNews.Layout(gtx, func(gtx C) D {
		m := recordWidget(gtx, func(gtx C) D {
			return layout.Inset{Top: 6, Bottom: 6, Left: 12, Right: 14}.Layout(gtx, func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						sz := gtx.Dp(8)
						paint.FillShape(gtx.Ops, cWhite, clip.Ellipse(image.Rectangle{Max: image.Pt(sz, sz)}).Op(gtx.Ops))
						return D{Size: image.Pt(sz, sz)}
					}),
					layout.Rigid(func(gtx C) D {
						return layout.Inset{Left: 8}.Layout(gtx, func(gtx C) D {
							l := material.Body2(a.th, newsText(h.news)+" · see them")
							l.Color, l.TextSize, l.Font.Weight = cWhite, unit.Sp(13), font.SemiBold
							return l.Layout(gtx)
						})
					}),
				)
			})
		})
		r := image.Rectangle{Max: m.dims.Size}
		c1, c2 := hueViolet, huePink
		if h.chipNews.Hovered() {
			c1, c2 = lighten(c1), lighten(c2)
		}
		paint.FillShape(gtx.Ops, withAlpha(c2, 0x38), clip.UniformRRect(r.Inset(-gtx.Dp(3)), r.Dy()/2+gtx.Dp(3)).Op(gtx.Ops))
		gradient(gtx, r, c1, c2, clip.UniformRRect(r, r.Dy()/2).Op(gtx.Ops))
		m.call.Add(gtx.Ops)
		return m.dims
	})
}

// withBubble draws w with a small count in its top-right corner.
func (a *App) withBubble(gtx C, n int, w layout.Widget) D {
	d := w(gtx)
	if n <= 0 {
		return d
	}
	label := fmt.Sprint(n)
	if n > 9 {
		label = "9+"
	}
	lg := gtx
	lg.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(60), gtx.Dp(30))}
	m := recordWidget(lg, func(gtx C) D {
		return layout.Inset{Left: 5, Right: 5}.Layout(gtx, func(gtx C) D {
			l := material.Body2(a.th, label)
			l.Color, l.TextSize, l.Font.Weight = cWhite, unit.Sp(11), font.Bold
			return l.Layout(gtx)
		})
	})
	bw := max(m.dims.Size.X, m.dims.Size.Y)
	r := image.Rect(d.Size.X-bw+gtx.Dp(6), -gtx.Dp(6), d.Size.X+gtx.Dp(6), m.dims.Size.Y-gtx.Dp(6))
	paint.FillShape(gtx.Ops, homeBG, clip.UniformRRect(r.Inset(-gtx.Dp(2)), r.Dy()/2+gtx.Dp(2)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, hueRed, clip.UniformRRect(r, r.Dy()/2).Op(gtx.Ops))
	t := offset(gtx, r.Min.X+(bw-m.dims.Size.X)/2, r.Min.Y)
	m.call.Add(gtx.Ops)
	t.Pop()
	return d
}

// refreshHomeStats reads the numbers Home shows (the greeting, what's new
// in Analytics) every few seconds, before anything on Home is drawn.
func (a *App) refreshHomeStats(now time.Time) {
	h := &a.homeUI
	if now.Sub(h.sumAt) > 5*time.Second {
		d := stats.Snapshot()
		h.sum, h.badges, h.sumAt = stats.Summarise(d, now), len(d.Badges), now
		h.news = stats.Unseen(d, now)
	}
}
