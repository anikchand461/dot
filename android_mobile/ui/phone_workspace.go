package ui

import (
	"fmt"
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
)

// phoneWorkspaceDrawer is the phone's Notion-style notebook sidebar. It is
// modal, scrolls vertically, and uses wrapping rows instead of horizontal
// toolbars so every workspace control remains reachable on a small screen.
func (a *App) phoneWorkspaceDrawer(gtx C) {
	p := &a.phone
	size := gtx.Constraints.Max

	// Dim the canvas and provide an outside-click target.
	paint.FillShape(gtx.Ops, color.NRGBA{0, 0, 0, 0x70}, clip.Rect{Max: size}.Op())
	p.workspaceAway.Layout(gtx, func(gtx C) D { return D{Size: size} })

	dw := min(gtx.Dp(320), size.X*85/100)
	dg := gtx
	dg.Constraints = layout.Exact(image.Pt(dw, size.Y))
	surface(dg, image.Rectangle{Max: image.Pt(dw, size.Y)}, gtx.Dp(m3RadiusLarge))

	p.workspaceList.Axis = layout.Vertical
	material.List(a.th, &p.workspaceList).Layout(dg, 1, func(gtx C, _ int) D {
		return layout.Inset{Top: 12, Bottom: 12, Left: 12, Right: 12}.Layout(gtx, func(gtx C) D {
			header := func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx C) D {
						l := material.H6(a.th, "Workspace")
						l.Color, l.TextSize = cText, 20
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx C) D { return a.iconBtn(gtx, &p.workspaceClose, gClose, false, "Close workspace") }),
				)
			}
			section := func(title string, widgets ...layout.Widget) layout.FlexChild {
				return layout.Rigid(func(gtx C) D {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx C) D { return layout.Inset{Top: 12}.Layout(gtx, func(gtx C) D { return a.title(gtx, title) }) }),
						layout.Rigid(func(gtx C) D {
							if len(widgets) == 1 {
								return widgets[0](gtx)
							}
							return flow(gtx, widgets...)
						}),
					)
				})
			}

			glyphs := []glyph{gSelect, gPen, gHighlight, gEraser, gShape, gFill, gText, gLaser, gHand}
			labels := []string{"Select", "Pen", "Highlight", "Erase", "Shapes", "Fill", "Text", "Laser", "Pan"}
			tools := make([]layout.Widget, 0, len(toolOrder)+1)
			for i := range toolOrder {
				i := i
				tools = append(tools, func(gtx C) D {
					return a.phoneToolButton(gtx, &a.tools[i], glyphs[i], labels[i], a.toolActive(toolOrder[i]))
				})
				if i == 0 {
					tools = append(tools, func(gtx C) D {
						return a.phoneToolButton(gtx, &a.arrowBtn, gArrow, "Arrow", a.arrowSel)
					})
				}
			}

			pageLabel := func(gtx C) D {
				return layout.Inset{Left: 4, Right: 4}.Layout(gtx, func(gtx C) D {
					return a.text(gtx, fmt.Sprintf("%d / %d", a.cv.Current()+1, len(a.doc.Pages)), cText, 12)
				})
			}
			pages := func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D { return a.iconBtn(gtx, &a.pagePrev, gUp, false, "Previous page") }),
					layout.Flexed(1, func(gtx C) D { return layout.Center.Layout(gtx, pageLabel) }),
					layout.Rigid(func(gtx C) D { return a.iconBtn(gtx, &a.pageNext, gDown, false, "Next page") }),
					layout.Rigid(func(gtx C) D { return a.iconBtn(gtx, &a.addPage, gAdd, false, "Add page") }),
				)
			}
			zoom := func(gtx C) D {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx C) D { return a.iconBtn(gtx, &a.zoomOut, gZoomOut, false, "Zoom out") }),
							layout.Flexed(1, func(gtx C) D { return layout.Center.Layout(gtx, a.zoomPercentBtn) }),
							layout.Rigid(func(gtx C) D { return a.iconBtn(gtx, &a.zoomIn, gZoomIn, false, "Zoom in") }),
						)
					}),
					layout.Rigid(func(gtx C) D {
						return layout.Inset{Top: 4}.Layout(gtx, func(gtx C) D {
							return a.phoneToolButton(gtx, &a.fit, gFit, "Fit width", false)
						})
					}),
				)
			}
			visibility := iconGlyph(icons.ActionVisibility)
			if a.cfg.KeepButtons {
				visibility = iconGlyph(icons.ActionVisibilityOff)
			}
			notebook := []layout.Widget{
				func(gtx C) D { return a.phoneToolButton(gtx, &a.homeLogo, gHome, "Home", false) },
				func(gtx C) D { return a.phoneToolButton(gtx, &p.workspacePages, gPages, "Pages", a.showPages) },
				func(gtx C) D { return a.phoneToolButton(gtx, &p.workspaceSetup, gSetup, "Setup", a.showSetup) },
				func(gtx C) D { return a.phoneToolButton(gtx, &p.workspaceStyle, gDropper, "Style", a.showStyle) },
				func(gtx C) D {
					return a.phoneToolButton(gtx, &p.workspaceActions, visibility, "Actions", a.cfg.KeepButtons)
				},
			}

			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(header),
				section("TOOLS", tools...),
				section("PAGES", pages),
				section("ZOOM", zoom),
				section("NOTEBOOK", notebook...),
			)
		})
	})
}
