package ui

import (
	"fmt"
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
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
	padX, padY := unit.Dp(14), unit.Dp(10)
	padXPx, padYPx := gtx.Dp(padX), gtx.Dp(padY)
	w := size.X - 2*e
	maxH := size.Y - 2*e

	// Dim the canvas and catch taps outside the sheet.
	paint.FillShape(gtx.Ops, faded(color.NRGBA{0, 0, 0, 0x70}, alpha), clip.Rect{Max: size}.Op())
	away.Layout(gtx, func(gtx C) D { return D{Size: size} })

	innerW := w - 2*padXPx
	headH := gtx.Dp(58) // drag handle and title row
	var sheetH int
	if frac > 0 {
		sheetH = min(maxH, size.Y*frac/100)
	} else {
		lim := maxH - headH - 2*padYPx
		mg := gtx
		mg.Constraints = layout.Constraints{Max: image.Pt(innerW, lim)}
		nat := recordWidget(mg, body).dims.Size.Y
		sheetH = headH + min(nat, lim) + 2*padYPx
	}
	bodyH := max(0, sheetH-headH-2*padYPx)

	dy := int((1 - alpha) * float32(gtx.Dp(48)))
	r := image.Rectangle{Min: image.Pt(e, size.Y-e-sheetH+dy), Max: image.Pt(e+w, size.Y-e+dy)}
	o := paint.PushOpacity(gtx.Ops, alpha)
	defer o.Pop()
	surface(gtx, r, gtx.Dp(22))

	cl := clip.UniformRRect(r, gtx.Dp(22)).Push(gtx.Ops)
	defer cl.Pop()
	t := op.Offset(r.Min).Push(gtx.Ops)
	defer t.Pop()
	g := gtx
	g.Constraints = layout.Exact(r.Size())
	layout.Inset{Top: padY, Bottom: padY, Left: padX, Right: padX}.Layout(g, func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				return layout.Center.Layout(gtx, func(gtx C) D {
					sz := image.Pt(gtx.Dp(36), gtx.Dp(4))
					paint.FillShape(gtx.Ops, cBorder, clip.UniformRRect(image.Rectangle{Max: sz}, sz.Y/2).Op(gtx.Ops))
					return D{Size: sz}
				})
			}),
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Top: 6}.Layout(gtx, func(gtx C) D {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, func(gtx C) D {
							l := material.H6(a.th, title)
							l.Color, l.TextSize = cText, 17
							return l.Layout(gtx)
						}),
						layout.Rigid(func(gtx C) D { return a.iconBtn(gtx, close, gClose, false, "Close") }),
					)
				})
			}),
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
		func(gtx C) D { return a.phoneToolButton(gtx, &p.workspaceSetup, gSetup, "Setup", a.showSetup) },
		func(gtx C) D { return a.phoneToolButton(gtx, &p.workspaceStyle, gDropper, "Style", a.showStyle) },
		func(gtx C) D {
			return a.phoneToolButton(gtx, &p.workspaceActions, visibility, "Actions", a.cfg.KeepButtons)
		},
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		section("PAGES", pages),
		section("ZOOM", zoom),
		section("NOTEBOOK", notebook...),
	)
}

// phoneStyleSheet shows the full Style panel as a bottom sheet with a drag
// handle, about three quarters of the screen tall.
func (a *App) phoneStyleSheet(gtx C, alpha float32) {
	p := &a.phone
	a.phoneBottomSheet(gtx, "Style", &p.styleClose, &a.backdrop, nil, 72, alpha, a.stylePanelContent)
}
