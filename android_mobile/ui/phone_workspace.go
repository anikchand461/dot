package ui

import (
	"fmt"
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"dot/internal/canvas"
	"dot/internal/ink"
)

// phoneBottomSheet is the phone's shared bottom sheet: a dimmed backdrop, a
// rounded surface that rises from the bottom edge, a drag handle, a title
// with a close button, and a body. A positive frac sizes the sheet to that
// share of the screen; otherwise the sheet hugs its measured content, up to
// the screen height. When list is not nil the body scrolls vertically.
// Tapping the backdrop (away) closes the sheet. alpha eases the sheet in
// and out; the sheet slides up as it fades in.
func (a *App) phoneBottomSheet(gtx C, title string, close, away *widget.Clickable, list *widget.List, frac int, alpha float32, body layout.Widget) {
	if alpha <= 0.001 {
		return
	}
	alpha = min(alpha, 1)
	size := gtx.Constraints.Max
	e := gtx.Dp(8)
	padX, padTop := unit.Dp(12), unit.Dp(8)
	padXPx, padTopPx := gtx.Dp(padX), gtx.Dp(padTop)
	padBotPx := a.phoneBottomSafe(gtx)
	w := size.X - 2*e
	maxH := min(size.Y-a.phoneTopSafe(gtx)-e, size.Y*65/100)

	// Dim the canvas (0% -> 45% alpha) and catch taps outside the sheet.
	paint.FillShape(gtx.Ops, faded(color.NRGBA{0, 0, 0, 0x73}, alpha), clip.Rect{Max: size}.Op())
	away.Layout(gtx, func(gtx C) D { return D{Size: size} })

	innerW := w - 2*padXPx
	headerWidget := func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				return layout.Center.Layout(gtx, func(gtx C) D {
					sz := image.Pt(gtx.Dp(36), gtx.Dp(4))
					paint.FillShape(gtx.Ops, mobHairline(), clip.UniformRRect(image.Rectangle{Max: sz}, sz.Y/2).Op(gtx.Ops))
					return D{Size: sz}
				})
			}),
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Top: 4, Bottom: 4}.Layout(gtx, func(gtx C) D {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, func(gtx C) D {
							l := material.H6(a.th, title)
							l.Color, l.TextSize, l.Font.Weight = mobText1(), 16, font.Bold
							return l.Layout(gtx)
						}),
						layout.Rigid(func(gtx C) D { return a.iconBtn(gtx, close, gClose, false, "") }),
					)
				})
			}),
		)
	}
	hg := gtx
	hg.Constraints = layout.Constraints{Max: image.Pt(innerW, maxH)}
	headH := recordWidget(hg, headerWidget).dims.Size.Y

	var sheetH int
	if frac > 0 {
		sheetH = min(size.Y-2*e, size.Y*frac/100)
	} else {
		lim := max(gtx.Dp(120), maxH-headH-padTopPx-padBotPx)
		mg := gtx
		mg.Constraints = layout.Constraints{Max: image.Pt(innerW, lim)}
		nat := recordWidget(mg, body).dims.Size.Y
		sheetH = headH + min(nat, lim) + padTopPx + padBotPx
	}
	bodyH := max(0, sheetH-headH-padTopPx-padBotPx)

	dy := int((1 - alpha) * float32(gtx.Dp(48)))
	r := image.Rectangle{Min: image.Pt(e, size.Y-e-sheetH+dy), Max: image.Pt(e+w, size.Y-e+dy)}
	o := paint.PushOpacity(gtx.Ops, alpha)
	defer o.Pop()
	paint.FillShape(gtx.Ops, mobCardBG(), clip.UniformRRect(r, gtx.Dp(14)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, mobHairline(), clip.Stroke{Path: clip.UniformRRect(r, gtx.Dp(14)).Path(gtx.Ops), Width: 1}.Op())

	cl := clip.UniformRRect(r, gtx.Dp(14)).Push(gtx.Ops)
	defer cl.Pop()
	t := op.Offset(r.Min).Push(gtx.Ops)
	defer t.Pop()
	g := gtx
	g.Constraints = layout.Exact(r.Size())
	layout.Inset{Top: padTop, Bottom: unit.Dp(float32(padBotPx) / gtx.Metric.PxPerDp), Left: padX, Right: padX}.Layout(g, func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(headerWidget),
			layout.Rigid(func(gtx C) D {
				gtx.Constraints.Min.Y = 0
				gtx.Constraints.Max.Y = bodyH
				if list != nil {
					list.Axis = layout.Vertical
					return material.List(a.th, list).Layout(gtx, 1, func(gtx C, _ int) D { return body(gtx) })
				}
				return body(gtx)
			}),
		)
	})
}

// phoneWorkspaceDrawer is the Tools sheet: every tool as a compact grid of
// labelled buttons. Choosing one closes the sheet.
func (a *App) phoneWorkspaceDrawer(gtx C, alpha float32) {
	p := &a.phone
	body := func(gtx C) D { return flowGap(gtx, 4, a.phoneToolSheetWidgets()...) }
	a.phoneBottomSheet(gtx, "Tools", &p.workspaceClose, &p.workspaceAway, nil, 0, alpha, body)
}

func (a *App) phoneToolSheetWidgets() []layout.Widget {
	glyphs := []glyph{gSelect, gPen, gHighlight, gEraser, gShape, gFill, gText, gLaser, gHand}
	labels := []string{"Select", "Pen", "Highlight", "Erase", "Shapes", "Fill", "Text", "Laser", "Pan"}
	ws := make([]layout.Widget, 0, len(toolOrder)+1)
	for i := range toolOrder {
		i := i
		ws = append(ws, func(gtx C) D {
			return a.phoneToolButton(gtx, &a.tools[i], glyphs[i], labels[i], a.toolActive(toolOrder[i]))
		})
		if i == 0 {
			ws = append(ws, func(gtx C) D {
				return a.phoneToolButton(gtx, &a.arrowBtn, gArrow, "Arrow", a.arrowSel)
			})
		}
	}
	return ws
}

// phoneMoreSheet is the More sheet: pages, zoom and notebook controls.
func (a *App) phoneMoreSheet(gtx C, alpha float32) {
	p := &a.phone
	a.phoneBottomSheet(gtx, "More", &p.moreClose, &p.moreAway, &p.moreList, 0, alpha, a.phoneMoreSheetBody)
}

func (a *App) phoneMoreSheetBody(gtx C) D {
	section := func(title string, ws ...layout.Widget) layout.FlexChild {
		return layout.Rigid(func(gtx C) D {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx C) D { return a.title(gtx, title) }),
				layout.Rigid(func(gtx C) D {
					if len(ws) == 1 {
						return ws[0](gtx)
					}
					return flow(gtx, ws...)
				}),
			)
		})
	}
	pageLabel := func(gtx C) D {
		return layout.Center.Layout(gtx, func(gtx C) D {
			return a.text(gtx, fmt.Sprintf("%d / %d", a.cv.Current()+1, len(a.doc.Pages)), cText, 13)
		})
	}
	percentLabel := func(gtx C) D {
		return layout.Center.Layout(gtx, func(gtx C) D {
			return a.text(gtx, fmt.Sprintf("%d%%", int(a.cv.Zoom*100+0.5)), cText, 13)
		})
	}
	pages := func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx C) D { return a.iconBtn(gtx, &a.pagePrev, gUp, false, "Previous page") }),
			layout.Flexed(1, pageLabel),
			layout.Rigid(func(gtx C) D { return a.iconBtn(gtx, &a.pageNext, gDown, false, "Next page") }),
			layout.Rigid(func(gtx C) D { return a.iconBtn(gtx, &a.addPage, gAdd, false, "Add page") }),
		)
	}
	zoom := func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx C) D { return a.iconBtn(gtx, &a.zoomOut, gZoomOut, false, "Zoom out") }),
			layout.Flexed(1, percentLabel),
			layout.Rigid(func(gtx C) D { return a.iconBtn(gtx, &a.zoomIn, gZoomIn, false, "Zoom in") }),
			layout.Rigid(func(gtx C) D { return a.iconBtn(gtx, &a.fit, gFit, false, "Fit width") }),
		)
	}
	visibility := iconGlyph(icons.ActionVisibility)
	if a.cfg.KeepButtons {
		visibility = iconGlyph(icons.ActionVisibilityOff)
	}
	p := &a.phone
	notebook := []layout.Widget{
		func(gtx C) D { return a.phoneToolButton(gtx, &p.workspacePages, gPages, "Pages", a.showPages) },
		func(gtx C) D { return a.phoneToolButton(gtx, &p.workspaceSetup, gSetup, "Paper", a.showSetup) },
		func(gtx C) D {
			return a.phoneToolButton(gtx, &p.workspaceActions, visibility, "Buttons", a.cfg.KeepButtons)
		},
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		section("PAGES", pages),
		section("ZOOM", zoom),
		section("PAGE & PAPER", notebook...),
	)
}

// phoneStyleSheet shows the CompactStyleSheet (wrap-content up to 65% of
// screen height, with fallback scroll safety) and [Stroke | Fill | Arrange].
func (a *App) phoneStyleSheet(gtx C, alpha float32) {
	p := &a.phone
	a.phoneBottomSheet(gtx, "Style", &p.styleClose, &a.backdrop, &p.styleSheetList, 0, alpha, a.phoneStyleSheetBody)
}

func (a *App) phoneStyleSheetBody(gtx C) D {
	p := &a.phone
	for i := range 3 {
		if p.styleTabBtns[i].Clicked(gtx) {
			p.styleTab = i
		}
	}
	tabs := segmented(gtx, a, []segment{
		{&p.styleTabBtns[0], "Stroke", p.styleTab == 0},
		{&p.styleTabBtns[1], "Fill", p.styleTab == 1},
		{&p.styleTabBtns[2], "Arrange", p.styleTab == 2},
	})

	cv := a.cv
	swatchGrid := func(items []layout.Widget) layout.Widget {
		return func(gtx C) D {
			const cols = 6
			var rows []layout.FlexChild
			for r := 0; r < len(items); r += cols {
				if r > 0 {
					rows = append(rows, layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout))
				}
				var rowKids []layout.FlexChild
				for c := 0; c < cols && r+c < len(items); c++ {
					if c > 0 {
						rowKids = append(rowKids, layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout))
					}
					rowKids = append(rowKids, layout.Rigid(items[r+c]))
				}
				rows = append(rows, layout.Rigid(func(gtx C) D {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx, rowKids...)
				}))
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
		}
	}

	var body layout.Widget
	switch p.styleTab {
	case 0: // Stroke
		cur := cv.PenColor
		cur.A = 0xff
		var sw []layout.Widget
		for i, c := range penPalette {
			i, c := i, c
			cc := c
			cc.A = 0xff
			sw = append(sw, func(gtx C) D { return a.phoneSwatch(gtx, &a.colors[i], c, cc == cur) })
		}
		sw = append(sw, func(gtx C) D { return a.wheelButton(gtx, &a.customPen, a.showPenPicker) })
		sw = append(sw, func(gtx C) D {
			return a.dropper.Layout(gtx, func(gtx C) D {
				hit, d := gtx.Dp(36), gtx.Dp(24)
				paint.FillShape(gtx.Ops, mobPillBG(), clip.Ellipse(image.Rectangle{
					Min: image.Pt((hit-d)/2, (hit-d)/2), Max: image.Pt((hit+d)/2, (hit+d)/2),
				}).Op(gtx.Ops))
				isz := gtx.Dp(14)
				ti := offset(gtx, (hit-isz)/2, (hit-isz)/2)
				gDropper(gtx, isz, mobText1())
				ti.Pop()
				return D{Size: image.Pt(hit, hit)}
			})
		})
		body = func(gtx C) D {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(swatchGrid(sw)),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 8}.Layout(gtx, func(gtx C) D {
						return a.phoneBarSlider(gtx, &a.penW, "Width", fmt.Sprintf("%.1f pt", cv.PenWidth))
					})
				}),
				layout.Rigid(func(gtx C) D { return layout.Inset{Top: 8}.Layout(gtx, a.lineStyleRow) }),
			)
		}
	case 1: // Fill
		cur := cv.FillColor
		sel := cv.Tool == canvas.Select
		known := !sel
		if sel {
			st, _ := cv.SelectionStyle()
			cur, known = st.Fill, st.Fills
		}
		solid := cur
		solid.A = 0xff
		sw := []layout.Widget{func(gtx C) D {
			return a.phoneNoFillSwatch(gtx, &a.fillNone, known && cur.A == 0)
		}}
		for i, c := range penPalette {
			i, c := i, c
			sw = append(sw, func(gtx C) D { return a.phoneSwatch(gtx, &a.fillColors[i], c, known && cur.A > 0 && c == solid) })
		}
		sw = append(sw, func(gtx C) D { return a.wheelButton(gtx, &a.customFill, a.showFillPicker) })
		body = func(gtx C) D {
			ch := []layout.FlexChild{
				layout.Rigid(swatchGrid(sw)),
			}
			if known && cur.A > 0 {
				ch = append(ch, layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 8}.Layout(gtx, func(gtx C) D {
						if sel {
							return a.phoneBarSlider(gtx, &a.boxUI.barFillOp, "Fill opacity", fmt.Sprintf("%.0f%%", a.boxUI.barFillOp.Value*100))
						}
						return a.phoneBarSlider(gtx, &a.fillOpacity, "Fill opacity", fmt.Sprintf("%.0f%%", float32(cur.A)/2.55))
					})
				}))
			}
			if cv.Tool == canvas.Shape && cv.ShapeKind.Polygonal() {
				ch = append(ch, layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 6}.Layout(gtx, func(gtx C) D {
						return a.phoneBarSlider(gtx, &a.shapeRound, "Corners", fmt.Sprintf("%.0f%%", a.shapeRound.Value*100))
					})
				}))
			}
			if cv.Tool == canvas.Shape {
				ch = append(ch, layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 4}.Layout(gtx, func(gtx C) D { return a.toggle(gtx, &a.sketchB, "Hand-drawn look") })
				}))
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, ch...)
		}
	case 2: // Arrange / Shapes
		body = func(gtx C) D {
			var ch []layout.FlexChild
			if cv.Tool == canvas.Shape {
				var cs []layout.Widget
				for i, k := range ink.Gallery {
					i, k := i, k
					cs = append(cs, func(gtx C) D { return a.shapeTile(gtx, &a.shapeKinds[i], k, cv.ShapeKind == k) })
				}
				ch = append(ch, layout.Rigid(func(gtx C) D { return flow(gtx, cs...) }))
			}
			if cv.HasSelection() {
				ch = append(ch, layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 6}.Layout(gtx, func(gtx C) D {
						return flowGap(gtx, 6,
							func(gtx C) D { return a.phonePopAction(gtx, &a.selFront, gFront, false) },
							func(gtx C) D { return a.phonePopAction(gtx, &a.selBack, gBack, false) },
							func(gtx C) D { return a.phonePopAction(gtx, &a.selDup, gCopy, false) },
							func(gtx C) D { return a.phonePopAction(gtx, &a.selLock, gLock, false) },
							func(gtx C) D { return a.phonePopAction(gtx, &a.selDelete, gDelete, false) },
						)
					})
				}))
			} else if cv.Tool != canvas.Shape {
				ch = append(ch, layout.Rigid(func(gtx C) D {
					return a.text(gtx, "Select a shape or stroke to arrange.", mobText2(), 12.5)
				}))
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, ch...)
		}
	}

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx C) D { return layout.Inset{Bottom: 10}.Layout(gtx, func(gtx C) D { return tabs }) }),
		layout.Rigid(body),
	)
}
