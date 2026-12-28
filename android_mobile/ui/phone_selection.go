package ui

import (
	"fmt"
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"dot/internal/canvas"
)

// phoneSelectionBar is the phone's bounded FloatingShapeToolbar: constrained
// to min(340dp, screenWidth-24dp) with compact 32dp action pills, 52dp
// aligned Outline/Fill rows (22dp swatches, 8dp gap), and a single-row
// Corners + Width slider strip.
func (a *App) phoneSelectionBar(gtx C, st canvas.SelStyle) D {
	maxW := min(gtx.Dp(340), gtx.Constraints.Max.X-gtx.Dp(24))
	if maxW > 0 {
		gtx.Constraints.Max.X = maxW
		gtx.Constraints.Min.X = maxW
	}
	rows := []layout.FlexChild{
		layout.Rigid(func(gtx C) D {
			return phoneHorizontalList(gtx, &a.phone.selActions, a.phoneSelectionActions(st))
		}),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Top: 4, Bottom: 4}.Layout(gtx, func(gtx C) D {
				paint.FillShape(gtx.Ops, mobHairline(), clip.Rect{Max: image.Pt(gtx.Constraints.Max.X, max(1, gtx.Dp(1)))}.Op())
				return D{Size: image.Pt(gtx.Constraints.Max.X, max(1, gtx.Dp(1)))}
			})
		}),
	}
	gap := func(w layout.Widget) layout.FlexChild {
		return layout.Rigid(func(gtx C) D { return layout.Inset{Top: 4}.Layout(gtx, w) })
	}
	if !st.Strokes {
		rows = append(rows, gap(func(gtx C) D {
			return a.phoneColorRow(gtx, "Colour", &a.phone.selColors, a.phonePlainSelectionWidgets())
		}))
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
	}

	rows = append(rows, gap(func(gtx C) D {
		return a.phoneColorRow(gtx, "Outline", &a.phone.selColors, a.phoneOutlineWidgets(st))
	}))
	if st.Fills {
		rows = append(rows, gap(func(gtx C) D {
			return a.phoneColorRow(gtx, "Fill", &a.phone.selFillColors, a.phoneFillWidgets(st))
		}))
	}
	rows = append(rows, gap(func(gtx C) D { return a.phoneSelectionSliders(gtx, st) }))
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
}

func (a *App) phonePopAction(gtx C, c *widget.Clickable, g glyph, active bool) D {
	hit := gtx.Dp(36)
	vis := gtx.Dp(32)
	return c.Layout(gtx, func(gtx C) D {
		hover, press, on := a.motion(gtx, c, active)
		defer pressed(gtx, image.Pt(hit, hit), press).Pop()
		vr := image.Rectangle{Min: image.Pt((hit-vis)/2, (hit-vis)/2), Max: image.Pt((hit+vis)/2, (hit+vis)/2)}
		if active || hover > 0 || press > 0 {
			bg := blend(mobPillBG(), mobOrange, on)
			if hover > 0 || press > 0 {
				bg = blend(bg, cWhite, 0.08*hover+0.14*press)
			}
			paint.FillShape(gtx.Ops, bg, clip.UniformRRect(vr, gtx.Dp(10)).Op(gtx.Ops))
		}
		col := blend(mobText2(), mobText1(), max(on, hover))
		isz := gtx.Dp(18)
		ti := offset(gtx, (hit-isz)/2, (hit-isz)/2)
		g(gtx, isz, col)
		ti.Pop()
		return D{Size: image.Pt(hit, hit)}
	})
}

func (a *App) phoneSelectionActions(st canvas.SelStyle) []layout.Widget {
	items := []layout.Widget{
		func(gtx C) D { return a.phonePopAction(gtx, &a.selDelete, gDelete, false) },
		func(gtx C) D { return a.phonePopAction(gtx, &a.selDup, gCopy, false) },
	}
	if a.cv.CanCrop() {
		items = append(items, func(gtx C) D { return a.phonePopAction(gtx, &a.selCrop, gCrop, false) })
	}
	items = append(items,
		func(gtx C) D { return a.phonePopAction(gtx, &a.selFront, gFront, false) },
		func(gtx C) D { return a.phonePopAction(gtx, &a.selBack, gBack, false) },
		func(gtx C) D { return a.phonePopAction(gtx, &a.selLock, gLock, false) },
		func(gtx C) D { return a.phonePopAction(gtx, &a.selLink, gLink, a.cv.SelectionLink() != "") },
		func(gtx C) D { return a.phonePopAction(gtx, &a.selSticker, gStar, false) },
		func(gtx C) D { return a.phonePopAction(gtx, &a.selExport, gExport, false) },
	)
	if st.Strokes {
		items = append(items, func(gtx C) D {
			return a.phonePopAction(gtx, &a.boxUI.barMore, gSetup, false)
		})
	}
	return items
}

func (a *App) phoneColorRow(gtx C, label string, list *widget.List, items []layout.Widget) D {
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Dp(52)
			gtx.Constraints.Max.X = gtx.Dp(52)
			return layout.Inset{Left: 4}.Layout(gtx, func(gtx C) D { return a.text(gtx, label, mobText2(), 11.5) })
		}),
		layout.Flexed(1, func(gtx C) D { return phoneHorizontalList(gtx, list, items) }),
	)
}

func (a *App) phoneOutlineWidgets(st canvas.SelStyle) []layout.Widget {
	outline := st.Color
	outline.A = 0xff
	var items []layout.Widget
	for i, c := range a.selPalette() {
		i, c := i, c
		items = append(items, func(gtx C) D {
			return a.phoneSwatch(gtx, &a.selColors[i], c, c == outline)
		})
	}
	items = append(items, vsep, func(gtx C) D {
		return a.phoneFixedSlider(gtx, &a.boxUI.barOutOp, "Opacity", fmt.Sprintf("%.0f%%", a.boxUI.barOutOp.Value*100))
	})
	return items
}

func (a *App) phoneFillWidgets(st canvas.SelStyle) []layout.Widget {
	fill := st.Fill
	fill.A = 0xff
	items := []layout.Widget{func(gtx C) D {
		return a.phoneNoFillSwatch(gtx, &a.boxUI.barNoFill, st.Fill.A == 0)
	}}
	for i, c := range a.selPalette() {
		i, c := i, c
		items = append(items, func(gtx C) D {
			return a.phoneSwatch(gtx, &a.boxUI.barFill[i], c, st.Fill.A > 0 && c == fill)
		})
	}
	if st.Fill.A > 0 {
		items = append(items, vsep, func(gtx C) D {
			return a.phoneFixedSlider(gtx, &a.boxUI.barFillOp, "Opacity", fmt.Sprintf("%.0f%%", a.boxUI.barFillOp.Value*100))
		})
	}
	return items
}

func (a *App) phonePlainSelectionWidgets() []layout.Widget {
	var items []layout.Widget
	for i, c := range a.selPalette() {
		i, c := i, c
		items = append(items, func(gtx C) D { return a.phoneSwatch(gtx, &a.selColors[i], c, false) })
	}
	items = append(items, vsep, func(gtx C) D {
		return a.phoneFixedSlider(gtx, &a.barOpacity, "Opacity", fmt.Sprintf("%.0f%%", (0.1+a.barOpacity.Value*0.9)*100))
	})
	return items
}

func (a *App) phoneSelectionSliders(gtx C, st canvas.SelStyle) D {
	var sliders []layout.Widget
	if st.Rects {
		sliders = append(sliders, func(gtx C) D {
			return a.phoneBarSlider(gtx, &a.boxUI.barRound, "Corners", fmt.Sprintf("%.0f%%", a.boxUI.barRound.Value*100))
		})
	}
	sliders = append(sliders, func(gtx C) D {
		return a.phoneBarSlider(gtx, &a.boxUI.barW, "Width", fmt.Sprintf("%.1f pt", logMap(a.boxUI.barW.Value, 0.2, 12)))
	})
	children := make([]layout.FlexChild, 0, len(sliders)*2-1)
	for i, slider := range sliders {
		if i > 0 {
			children = append(children, layout.Rigid(vsep))
		}
		children = append(children, layout.Flexed(1, slider))
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, children...)
}

// phoneFixedSlider gives an opacity slider a stable width inside a swipe row.
func (a *App) phoneFixedSlider(gtx C, f *widget.Float, label, value string) D {
	gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(190), gtx.Dp(190)
	return a.phoneBarSlider(gtx, f, label, value)
}

// phoneBarSlider keeps a labelled slider within half of a phone sheet.
func (a *App) phoneBarSlider(gtx C, f *widget.Float, label, value string) D {
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Dp(44)
			return a.text(gtx, label, cMuted, 11)
		}),
		layout.Flexed(1, func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Dp(48)
			s := material.Slider(a.th, f)
			s.Color = cAccent
			return s.Layout(gtx)
		}),
		layout.Rigid(func(gtx C) D {
			gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(52), gtx.Dp(52)
			l := material.Body2(a.th, value)
			l.Color, l.TextSize, l.MaxLines = cText, unit.Sp(11), 1
			return l.Layout(gtx)
		}),
	)
}

// phoneSwatch is a 36dp hit target with a compact 20dp visual circle and
// crisp white outer selection ring so 6 swatches fit cleanly without clipping.
func (a *App) phoneSwatch(gtx C, c *widget.Clickable, col color.NRGBA, active bool) D {
	return c.Layout(gtx, func(gtx C) D {
		target, d := gtx.Dp(36), gtx.Dp(20)
		r := image.Rectangle{Max: image.Pt(target, target)}
		dot := image.Rectangle{Max: image.Pt(d, d)}.Add(image.Pt((target-d)/2, (target-d)/2))
		if active {
			paint.FillShape(gtx.Ops, cWhite, clip.Ellipse(dot).Op(gtx.Ops))
			paint.FillShape(gtx.Ops, mobCardBG(), clip.Ellipse(dot.Inset(gtx.Dp(2))).Op(gtx.Ops))
		}
		fill := col
		fill.A = 0xff
		paint.FillShape(gtx.Ops, mobHairline(), clip.Ellipse(dot.Inset(gtx.Dp(3)-1)).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, fill, clip.Ellipse(dot.Inset(gtx.Dp(3))).Op(gtx.Ops))
		return D{Size: r.Max}
	})
}

// phoneNoFillSwatch is the 36dp touch-sized counterpart of phoneSwatch.
func (a *App) phoneNoFillSwatch(gtx C, c *widget.Clickable, active bool) D {
	return c.Layout(gtx, func(gtx C) D {
		target, d := gtx.Dp(36), gtx.Dp(22)
		r := image.Rectangle{Max: image.Pt(target, target)}
		dot := image.Rectangle{Max: image.Pt(d, d)}.Add(image.Pt((target-d)/2, (target-d)/2))
		if active {
			paint.FillShape(gtx.Ops, cWhite, clip.Ellipse(dot).Op(gtx.Ops))
			paint.FillShape(gtx.Ops, mobCardBG(), clip.Ellipse(dot.Inset(gtx.Dp(2))).Op(gtx.Ops))
		}
		in := dot.Inset(gtx.Dp(3))
		paint.FillShape(gtx.Ops, mobHairline(), clip.Ellipse(in).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, mobCardBG(), clip.Ellipse(in.Inset(max(1, gtx.Dp(1.5)))).Op(gtx.Ops))
		var p clip.Path
		p.Begin(gtx.Ops)
		p.MoveTo(f32.Pt(float32(in.Max.X-gtx.Dp(3)), float32(in.Min.Y+gtx.Dp(3))))
		p.LineTo(f32.Pt(float32(in.Min.X+gtx.Dp(3)), float32(in.Max.Y-gtx.Dp(3))))
		paint.FillShape(gtx.Ops, cDanger, clip.Stroke{Path: p.End(), Width: float32(max(1, gtx.Dp(1.5)))}.Op())
		return D{Size: r.Max}
	})
}
