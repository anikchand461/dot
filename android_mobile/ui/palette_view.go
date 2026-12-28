package ui

import (
	"image"
	"image/color"
	"strings"
	"time"

	"gioui.org/font"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget/material"
)

// How the search palette looks. As it opens, it forms as a small centred
// circle around the search icon, stretches smoothly into the full search
// pill, and then drops the divider and results below it.

const (
	paletteIn     = 260 * time.Millisecond // circle stretching into the pill
	paletteClose  = 240 * time.Millisecond // pill collapsing back into the dot
	paletteUnfold = 0.78                   // when the divider and results drop down
)

// palette draws the box near the top of the window, over everything.
func (a *App) palette(gtx C) {
	a.paletteClicks(gtx)
	p := &a.paletteUI
	if !p.on {
		if p.closing {
			a.paletteClosing(gtx)
		}
		return
	}
	if p.focus {
		p.focus = false
		gtx.Execute(key.FocusCmd{Tag: &p.field})
	}
	if p.blur.justReady {
		p.blur.justReady = false
		p.opened = time.Time{}
		delete(a.slides, &p.view)
		gtx.Execute(op.InvalidateCmd{})
	} else if p.opened.IsZero() {
		p.opened = gtx.Now
		delete(a.slides, &p.view) // the results unfold from nothing
		if !motionOff {
			if a.slides == nil {
				a.slides = map[any]slide{}
			}
			a.slides[&p.view] = slide{at: gtx.Now}
		}
	}
	in := float32(1)
	if !motionOff {
		if p.opened.IsZero() {
			in = 0
		} else {
			in = clamp01(float32(gtx.Now.Sub(p.opened)) / float32(paletteIn))
		}
		if in < 1 {
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	e := easeOut(in)

	full := gtx.Constraints.Max
	p.dimmer.Layout(gtx, func(gtx C) D {
		paint.FillShape(gtx.Ops, faded(color.NRGBA{A: 0x60}, e), clip.Rect{Max: full}.Op())
		return D{Size: full}
	})
	w := min(full.X-gtx.Dp(32), gtx.Dp(600))
	if w <= 0 {
		return
	}
	top := max(gtx.Dp(16), full.Y/8)
	listMax := min(gtx.Dp(420), full.Y-top-gtx.Dp(140))
	unfolded := in >= paletteUnfold || motionOff
	stretch := float32(1)
	if !motionOff && in < paletteUnfold {
		stretch = easeOut(clamp01(in / paletteUnfold))
	}
	defer offset(gtx, (full.X-w)/2, top).Pop()

	gtx.Constraints = layout.Constraints{Min: image.Pt(w, 0), Max: image.Pt(w, full.Y-top)}
	var barH int
	body := recordWidget(gtx, func(gtx C) D {
		var d D
		d, barH = a.palettePanel(gtx, w, listMax, stretch, unfolded)
		return d
	})

	p.lastW, p.lastH, p.lastBarH, p.lastListMax, p.lastMetric = w, body.dims.Size.Y, barH, listMax, gtx.Metric

	circleW := min(w, max(1, barH))
	curW := w
	if stretch < 1 {
		curW = clampInt(int(float32(circleW)+float32(w-circleW)*stretch+0.5), circleW, w)
	}
	x0 := (w - curW) / 2
	r := image.Rectangle{Min: image.Pt(x0, 0), Max: image.Pt(x0+curW, body.dims.Size.Y)}

	pillRad := max(gtx.Dp(14), barH/2)
	targetRad := gtx.Dp(14)
	extraH := max(0, body.dims.Size.Y-barH)
	dropT := clamp01(float32(extraH) / float32(max(1, gtx.Dp(48))))
	rad := clampInt(int(float32(pillRad)+float32(targetRad-pillRad)*dropT+0.5), 1, min(curW, body.dims.Size.Y)/2)

	block(gtx, r, rad)
	softShadow(gtx, r, rad)
	paint.FillShape(gtx.Ops, cSurface, clip.UniformRRect(r, rad).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, cBorder, clip.Stroke{Path: clip.UniformRRect(r, rad).Path(gtx.Ops), Width: float32(gtx.Dp(1))}.Op())
	defer clip.UniformRRect(r, rad).Push(gtx.Ops).Pop()
	body.call.Add(gtx.Ops)

	// While the circle stretches into a pill, glide the magnifying glass
	// cleanly from the circle's centre to its resting position on the left.
	if stretch < 1 && barH > 0 {
		sz := gtx.Dp(20)
		startX := (w - sz) / 2
		endX := gtx.Dp(18)
		gx := int(float32(startX) + float32(endX-startX)*stretch + 0.5)
		gy := (barH - sz) / 2
		defer offset(gtx, gx, gy).Pop()
		gSearch(gtx, sz, blend(cText, cMuted, stretch))
	}
}

// palettePanel lays out the search box, optional results list and footer.
func (a *App) palettePanel(gtx C, w, listMax int, stretch float32, unfolded bool) (D, int) {
	p := &a.paletteUI
	rule := func(gtx C) D {
		h := max(1, gtx.Dp(1))
		paint.FillShape(gtx.Ops, cBorder, clip.Rect{Max: image.Pt(w, h)}.Op())
		return D{Size: image.Pt(w, h)}
	}
	var barH int
	d := layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx C) D {
			d := a.paletteField(gtx, stretch)
			barH = d.Size.Y
			return d
		}),
		layout.Rigid(func(gtx C) D {
			if !unfolded && !motionOff && a.slides[&p.view].w < 1 {
				return D{}
			}
			return rule(gtx)
		}),
		layout.Rigid(func(gtx C) D { return a.paletteList(gtx, w, listMax, unfolded) }),
		layout.Rigid(func(gtx C) D {
			if !unfolded && !motionOff {
				return D{}
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, layout.Rigid(rule), layout.Rigid(a.paletteFooter))
		}),
	)
	return d, barH
}

// capturePaletteClose snapshots the open panel contents just before closePalette
// clears the result list, so closing folds real content back into the pill.
func (a *App) capturePaletteClose(gtx C) {
	p := &a.paletteUI
	p.closeOps.Reset()
	p.closeCall = op.CallOp{}
	m := p.lastMetric
	if m.PxPerDp <= 0 {
		m = gtx.Metric
	}
	if m.PxPerDp <= 0 {
		m = unit.Metric{PxPerDp: 1, PxPerSp: 1}
	}
	w := p.lastW
	if w <= 0 {
		return
	}
	cg := gtx
	cg.Ops = &p.closeOps
	cg.Source = input.Source{}
	cg.Metric = m
	cg.Constraints = layout.Constraints{Min: image.Pt(w, 0), Max: image.Pt(w, max(p.lastH, p.lastBarH))}
	rec := op.Record(cg.Ops)
	a.palettePanel(cg, w, p.lastListMax, 0.999, p.lastH > p.lastBarH)
	p.closeCall = rec.Stop()
}

// paletteClosing smoothly folds the results back into the pill, then shrinks
// the pill into the centred search dot before fading away.
func (a *App) paletteClosing(gtx C) {
	p := &a.paletteUI
	k := float32(1)
	if !motionOff {
		k = clamp01(float32(gtx.Now.Sub(p.closeAt)) / float32(paletteClose))
	}
	if k >= 1 || motionOff || p.lastW <= 0 || p.lastBarH <= 0 {
		p.closing = false
		p.closeOps.Reset()
		p.closeCall = op.CallOp{}
		p.blur.reset()
		return
	}
	gtx.Execute(op.InvalidateCmd{})

	full := gtx.Constraints.Max
	paint.FillShape(gtx.Ops, faded(color.NRGBA{A: 0x60}, 1-easeOut(k)), clip.Rect{Max: full}.Op())

	w := min(full.X-gtx.Dp(32), gtx.Dp(600))
	if w <= 0 {
		return
	}
	top := max(gtx.Dp(16), full.Y/8)
	defer offset(gtx, (full.X-w)/2, top).Pop()

	barH := p.lastBarH
	fold := 1 - easeOut(clamp01(k/0.42))
	curH := max(barH, barH+int(float32(max(0, p.lastH-barH))*fold+0.5))

	shrink := easeOut(clamp01((k - 0.18) / 0.68))
	circleW := min(w, barH)
	curW := clampInt(w-int(float32(w-circleW)*shrink+0.5), circleW, w)
	x0 := (w - curW) / 2
	r := image.Rectangle{Min: image.Pt(x0, 0), Max: image.Pt(x0+curW, curH)}

	pillRad := max(gtx.Dp(14), barH/2)
	targetRad := gtx.Dp(14)
	dropT := clamp01(float32(curH-barH) / float32(max(1, gtx.Dp(48))))
	rad := clampInt(int(float32(pillRad)+float32(targetRad-pillRad)*dropT+0.5), 1, max(1, min(curW, curH)/2))

	vis := 1 - easeOut(clamp01((k-0.80)/0.20))
	shadowAlpha := uint8(0x16)
	if lightTheme {
		shadowAlpha = 0x0a
	}
	for i := 5; i > 0; i-- {
		d := gtx.Dp(2) * i
		paint.FillShape(gtx.Ops, faded(color.NRGBA{A: shadowAlpha}, vis), clip.UniformRRect(r.Add(image.Pt(0, gtx.Dp(4))).Inset(-d), rad+d).Op(gtx.Ops))
	}

	paint.FillShape(gtx.Ops, faded(cSurface, vis), clip.UniformRRect(r, rad).Op(gtx.Ops))
	veil := clamp01((k - 0.08) / 0.30)
	if veil < 1 {
		s := clip.UniformRRect(r, rad).Push(gtx.Ops)
		p.closeCall.Add(gtx.Ops)
		if veil > 0 {
			paint.FillShape(gtx.Ops, faded(cSurface, veil), clip.UniformRRect(r, rad).Op(gtx.Ops))
		}
		s.Pop()
	}
	paint.FillShape(gtx.Ops, faded(cBorder, vis), clip.Stroke{Path: clip.UniformRRect(r, rad).Path(gtx.Ops), Width: float32(gtx.Dp(1))}.Op())

	defer clip.UniformRRect(r, rad).Push(gtx.Ops).Pop()
	sz := gtx.Dp(20)
	startX := gtx.Dp(18)
	endX := (w - sz) / 2
	gx := int(float32(startX) + float32(endX-startX)*shrink + 0.5)
	gy := (barH - sz) / 2
	defer offset(gtx, gx, gy).Pop()
	gSearch(gtx, sz, faded(blend(cMuted, cText, shrink), vis))
}

// paletteField is the search box.
func (a *App) paletteField(gtx C, stretch float32) D {
	p := &a.paletteUI
	reveal := clamp01((stretch - 0.35) / 0.55)
	return layout.Inset{Top: 14, Bottom: 14, Left: 18, Right: 16}.Layout(gtx, func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				sz := gtx.Dp(20)
				if stretch >= 1 {
					gSearch(gtx, sz, cMuted)
				}
				return D{Size: image.Pt(sz, sz)}
			}),
			layout.Rigid(layout.Spacer{Width: 12}.Layout),
			layout.Flexed(1, func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				ed := material.Editor(a.th, &p.field, "Search notebooks, pages, settings, actions…")
				ed.Color = faded(cText, reveal)
				ed.HintColor = faded(cMuted, reveal)
				ed.TextSize = unit.Sp(17)
				return ed.Layout(gtx)
			}),
			layout.Rigid(func(gtx C) D {
				if reveal <= 0.05 {
					return D{}
				}
				return layout.Inset{Left: 12}.Layout(gtx, func(gtx C) D { return a.paletteCap(gtx, "esc") })
			}),
		)
	})
}

// paletteList is the results, its height easing to what they need (from
// nothing, as the palette opens).
func (a *App) paletteList(gtx C, w, most int, unfolded bool) D {
	p := &a.paletteUI
	if most <= 0 {
		return D{}
	}
	gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = 0, most
	m := recordWidget(gtx, func(gtx C) D {
		if len(p.found) == 0 {
			return layout.Inset{Top: 24, Bottom: 24}.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min.X = w
				return layout.Center.Layout(gtx, func(gtx C) D {
					return a.text(gtx, "Nothing called “"+strings.TrimSpace(p.field.Text())+"”", cMuted, 14)
				})
			})
		}
		p.list.Axis = layout.Vertical
		return layout.Inset{Top: 6, Bottom: 6}.Layout(gtx, func(gtx C) D {
			return a.scroll(&p.list).Layout(gtx, len(p.view), func(gtx C, i int) D {
				if l := p.view[i]; l.head != "" {
					return a.paletteHead(gtx, l.head)
				}
				return a.paletteRow(gtx, p.view[i].item, w)
			})
		})
	})
	target := m.dims.Size.Y
	if !unfolded && !motionOff {
		target = 0
	}
	_, h := a.slideTo(gtx, &p.view, 0, target)
	defer clip.Rect{Max: image.Pt(w, h)}.Push(gtx.Ops).Pop()
	m.call.Add(gtx.Ops)
	return D{Size: image.Pt(w, h)}
}

func (a *App) paletteHead(gtx C, head string) D {
	return layout.Inset{Top: 10, Bottom: 4, Left: 20}.Layout(gtx, func(gtx C) D {
		l := material.Body2(a.th, head)
		l.Color, l.TextSize, l.Font.Weight = cMuted, unit.Sp(11.5), font.SemiBold
		return l.Layout(gtx)
	})
}

// paletteRow is one result: its icon, its name with what was typed in
// bold, where it is, and its key.
func (a *App) paletteRow(gtx C, i, w int) D {
	p := &a.paletteUI
	it := p.found[i]
	hover, _, on := a.motion(gtx, &p.rows[i], i == p.sel)
	return p.rows[i].Layout(gtx, func(gtx C) D {
		m := recordWidget(gtx, func(gtx C) D {
			return layout.Inset{Top: 9, Bottom: 9, Left: 20, Right: 20}.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						bs := gtx.Dp(28)
						br := image.Rectangle{Max: image.Pt(bs, bs)}
						ac := paletteBadgeColor(it.label)
						paint.FillShape(gtx.Ops, faded(ac, 0.22), clip.UniformRRect(br, gtx.Dp(8)).Op(gtx.Ops))
						sz := gtx.Dp(16)
						ti := offset(gtx, (bs-sz)/2, (bs-sz)/2)
						it.icon(gtx, sz, ac)
						ti.Pop()
						return D{Size: br.Max}
					}),
					layout.Rigid(layout.Spacer{Width: 12}.Layout),
					layout.Flexed(1, func(gtx C) D {
						return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
							layout.Rigid(func(gtx C) D { return a.paletteLabel(gtx, it.label) }),
							layout.Flexed(1, func(gtx C) D {
								if it.where == "" {
									return D{Size: image.Pt(gtx.Constraints.Min.X, 0)}
								}
								return layout.Inset{Left: 10}.Layout(gtx, func(gtx C) D {
									l := material.Body2(a.th, it.where)
									l.Color, l.TextSize, l.MaxLines = cMuted, unit.Sp(12), 1
									return l.Layout(gtx)
								})
							}),
						)
					}),
					layout.Rigid(func(gtx C) D {
						if it.key == "" {
							return D{}
						}
						return layout.Inset{Left: 10}.Layout(gtx, func(gtx C) D { return a.paletteCap(gtx, it.key) })
					}),
				)
			})
		})
		h := m.dims.Size.Y
		row := image.Rectangle{Min: image.Pt(gtx.Dp(8), 0), Max: image.Pt(w-gtx.Dp(8), h)}
		if t := max(on, hover*0.5); t > 0 {
			fill := faded(color.NRGBA{0xFF, 0x5C, 0x1A, 0x29}, t) // rgba(255, 92, 26, 0.16)
			stroke := faded(color.NRGBA{0xFF, 0x5C, 0x1A, 0x80}, t)
			paint.FillShape(gtx.Ops, fill, clip.UniformRRect(row, gtx.Dp(8)).Op(gtx.Ops))
			paint.FillShape(gtx.Ops, stroke, clip.Stroke{Path: clip.UniformRRect(row, gtx.Dp(8)).Path(gtx.Ops), Width: 1}.Op())
		}
		m.call.Add(gtx.Ops)
		return D{Size: image.Pt(w, h)}
	})
}

func paletteBadgeColor(label string) color.NRGBA {
	l := strings.ToLower(label)
	switch {
	case strings.Contains(l, "template"):
		return mobViolet
	case strings.Contains(l, "analytics") || strings.Contains(l, "stat"):
		return mobCyan
	case strings.Contains(l, "leader") || strings.Contains(l, "board"):
		return mobAmber
	case strings.Contains(l, "setting"):
		return mobRose
	case strings.Contains(l, "shortcut") || strings.Contains(l, "key"):
		return mobEmerald
	case strings.Contains(l, "pdf"):
		return mobCyan
	default:
		return mobOrange
	}
}

// paletteLabel is a result's name, the part matching the first word typed
// in bold.
func (a *App) paletteLabel(gtx C, label string) D {
	q := strings.Fields(strings.ToLower(a.paletteUI.field.Text()))
	part := func(s string, hit bool) layout.FlexChild {
		return layout.Rigid(func(gtx C) D {
			if s == "" {
				return D{}
			}
			l := material.Body2(a.th, s)
			l.Color, l.TextSize, l.MaxLines = cText, unit.Sp(14.5), 1
			if hit {
				l.Font.Weight = font.Bold
			}
			return l.Layout(gtx)
		})
	}
	lower := strings.ToLower(label)
	if len(q) > 0 && len(lower) == len(label) {
		if at := strings.Index(lower, q[0]); at >= 0 {
			end := at + len(q[0])
			return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
				part(label[:at], false), part(label[at:end], true), part(label[end:], false))
		}
	}
	return layout.Flex{}.Layout(gtx, part(label, false))
}

// paletteCap is a small key cap.
func (a *App) paletteCap(gtx C, s string) D {
	gtx.Constraints.Min = image.Point{}
	m := recordWidget(gtx, func(gtx C) D {
		return layout.Inset{Top: 2, Bottom: 2, Left: 7, Right: 7}.Layout(gtx, func(gtx C) D {
			if s == "↵" { // not in the font at this weight: the icon
				sz := gtx.Dp(13)
				defer offset(gtx, 0, gtx.Dp(2)).Pop()
				gReturn(gtx, sz, cMuted)
				return D{Size: image.Pt(sz, sz+gtx.Dp(4))}
			}
			l := material.Body2(a.th, s)
			l.Color, l.TextSize = cMuted, unit.Sp(11.5)
			return l.Layout(gtx)
		})
	})
	r := image.Rectangle{Max: image.Pt(max(m.dims.Size.X, m.dims.Size.Y), m.dims.Size.Y)}
	paint.FillShape(gtx.Ops, cSurface2, clip.UniformRRect(r, gtx.Dp(5)).Op(gtx.Ops))
	defer offset(gtx, (r.Dx()-m.dims.Size.X)/2, 0).Pop()
	m.call.Add(gtx.Ops)
	return D{Size: r.Max}
}

// paletteFooter says how to use it.
func (a *App) paletteFooter(gtx C) D {
	hint := func(caps []string, what string) layout.FlexChild {
		return layout.Rigid(func(gtx C) D {
			var ch []layout.FlexChild
			for _, c := range caps {
				ch = append(ch, layout.Rigid(func(gtx C) D {
					return layout.Inset{Right: 4}.Layout(gtx, func(gtx C) D { return a.paletteCap(gtx, c) })
				}))
			}
			ch = append(ch, layout.Rigid(func(gtx C) D {
				return layout.Inset{Left: 2, Right: 16}.Layout(gtx, func(gtx C) D { return a.text(gtx, what, cMuted, 12) })
			}))
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx, ch...)
		})
	}
	return layout.Inset{Top: 9, Bottom: 9, Left: 18, Right: 18}.Layout(gtx, func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			hint([]string{"↑", "↓"}, "move"),
			hint([]string{"↵"}, "open"),
			hint([]string{"esc"}, "close"),
		)
	})
}
