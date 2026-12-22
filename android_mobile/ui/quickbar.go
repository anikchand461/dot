package ui

import (
	"fmt"
	"image"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"dot/internal/canvas"
	"dot/internal/ink"
)

// The quick bar: on a tablet (touchUI), tapping the pen or the shapes tool
// opens a slim floating bar under the tools instead of the big panel: the
// pen types (or the shapes), the colours and the thickness, with More for
// the full panel and everything else in it. It doesn't dim the page, so you
// can write with it open; tapping the tool again closes it. The desktop
// keeps its panel.

// quickColours is how many of the palette's colours the bar shows.
const quickColours = 8

// quickFor reports whether the current tool has a quick bar (and it isn't
// showing the full panel).
func (a *App) quickFor() bool {
	if !touchUI || a.styleFull {
		return false
	}
	return a.cv.Tool == canvas.Pen || a.cv.Tool == canvas.Shape
}

// quickBar lays the bar out, swiping sideways when it's wider than the
// screen.
func (a *App) quickBar(gtx C) D {
	if a.quickMore.Clicked(gtx) {
		a.styleFull = true
		a.redraw()
	}
	gtx.Constraints.Max.X -= gtx.Dp(20)
	gtx.Constraints.Min = image.Point{}
	if compactWidth(gtx) && a.cv.Tool == canvas.Pen {
		if a.quickState.penStage == 0 {
			return pill(gtx, a.phonePenChoices)
		}
		return pill(gtx, a.phonePenStyle)
	}
	if compactWidth(gtx) {
		return pill(gtx, func(gtx C) D {
			return phoneHorizontalList(gtx, &a.quickList, a.quickItemWidgets())
		})
	}
	a.quickList.Axis = layout.Horizontal
	rec := recordWidget(gtx, func(gtx C) D {
		return a.quickList.Layout(gtx, 1, func(gtx C, _ int) D { return pill(gtx, a.quickItems) })
	})
	defer clip.UniformRRect(image.Rectangle{Max: rec.dims.Size}, rec.dims.Size.Y/2).Push(gtx.Ops).Pop()
	rec.call.Add(gtx.Ops)
	return rec.dims
}

// phonePenChoiceWidgets are the pen types as grid tiles: they wrap into a
// compact grid instead of requiring a horizontal swipe.
func (a *App) phonePenChoiceWidgets() []layout.Widget {
	items := make([]layout.Widget, 0, len(ink.StyleOrder))
	for _, st := range ink.StyleOrder {
		st := st
		items = append(items, func(gtx C) D { return a.quickPenType(gtx, st) })
	}
	return items
}

// phonePenChoices is the first phone pen panel: all pen types wrap into a
// compact grid instead of requiring a horizontal swipe.
func (a *App) phonePenChoices(gtx C) D {
	return flow(gtx, a.phonePenChoiceWidgets()...)
}

// phonePenStyle is the second phone pen panel: colors wrap if necessary and
// the width slider gets the whole row, so nothing is hidden off the right edge.
func (a *App) phonePenStyle(gtx C) D {
	cur := a.cv.PenColor
	cur.A = 0xff
	colors := make([]layout.Widget, 0, quickColours)
	for i, c := range penPalette[:min(quickColours, len(penPalette))] {
		i, c := i, c
		cc := c
		cc.A = 0xff
		colors = append(colors, func(gtx C) D {
			return a.phoneSwatch(gtx, &a.colors[i], c, cc == cur)
		})
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx C) D { return flow(gtx, colors...) }),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Top: 4}.Layout(gtx, func(gtx C) D {
				return a.phoneBarSlider(gtx, &a.penW, "Width", fmt.Sprintf("%.1f pt", a.cv.PenWidth))
			})
		}),
	)
}

func (a *App) quickItems(gtx C) D {
	cv := a.cv
	var ch []layout.FlexChild
	gap := layout.Rigid(layout.Spacer{Width: 4}.Layout)
	if cv.Tool == canvas.Pen {
		for _, st := range ink.StyleOrder {
			st := st
			ch = append(ch, layout.Rigid(func(gtx C) D { return a.quickPenType(gtx, st) }))
		}
	} else {
		for i, k := range ink.Gallery {
			i, k := i, k
			ch = append(ch, layout.Rigid(func(gtx C) D {
				return layout.Inset{Top: 6}.Layout(gtx, func(gtx C) D { return a.shapeTile(gtx, &a.shapeKinds[i], k, cv.ShapeKind == k) })
			}))
		}
	}
	ch = append(ch, layout.Rigid(vsep), gap)
	cur := cv.PenColor
	cur.A = 0xff
	for i, c := range penPalette[:min(quickColours, len(penPalette))] {
		i, c := i, c
		cc := c
		cc.A = 0xff
		ch = append(ch, layout.Rigid(func(gtx C) D {
			return layout.Inset{Top: 6}.Layout(gtx, func(gtx C) D { return a.swatch(gtx, &a.colors[i], c, cc == cur) })
		}))
	}
	if cv.Tool == canvas.Pen {
		ch = append(ch, layout.Rigid(vsep), layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 6, Right: 4}.Layout(gtx, func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(130), gtx.Dp(130)
						return material.Slider(a.th, &a.penW).Layout(gtx)
					}),
					layout.Rigid(func(gtx C) D {
						return layout.Inset{Left: 6}.Layout(gtx, func(gtx C) D {
							return a.text(gtx, fmt.Sprintf("%.1f", cv.PenWidth), cMuted, 12)
						})
					}),
				)
			})
		}))
	}
	ch = append(ch, layout.Rigid(vsep), layout.Rigid(func(gtx C) D {
		return a.iconBtn(gtx, &a.quickMore, iconGlyph(icons.NavigationMoreHoriz), false, "More: colours, line, feel and the rest")
	}))
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, ch...)
}

// quickItemWidgets is the quick bar's contents as independent swipe items.
// It mirrors quickItems for phones without changing the tablet layout.
func (a *App) quickItemWidgets() []layout.Widget {
	cv := a.cv
	var items []layout.Widget
	if cv.Tool == canvas.Pen {
		for _, st := range ink.StyleOrder {
			st := st
			items = append(items, func(gtx C) D { return a.quickPenType(gtx, st) })
		}
	} else {
		for i, k := range ink.Gallery {
			i, k := i, k
			items = append(items, func(gtx C) D {
				return layout.Inset{Top: 6}.Layout(gtx, func(gtx C) D {
					return a.shapeTile(gtx, &a.shapeKinds[i], k, cv.ShapeKind == k)
				})
			})
		}
	}
	items = append(items, vsep, layout.Spacer{Width: 4}.Layout)
	cur := cv.PenColor
	cur.A = 0xff
	for i, c := range penPalette[:min(quickColours, len(penPalette))] {
		i, c := i, c
		cc := c
		cc.A = 0xff
		items = append(items, func(gtx C) D {
			return layout.Inset{Top: 6}.Layout(gtx, func(gtx C) D {
				return a.swatch(gtx, &a.colors[i], c, cc == cur)
			})
		})
	}
	if cv.Tool == canvas.Pen {
		items = append(items, vsep, func(gtx C) D {
			return layout.Inset{Left: 6, Right: 4}.Layout(gtx, func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(130), gtx.Dp(130)
						return material.Slider(a.th, &a.penW).Layout(gtx)
					}),
					layout.Rigid(func(gtx C) D {
						return layout.Inset{Left: 6}.Layout(gtx, func(gtx C) D {
							return a.text(gtx, fmt.Sprintf("%.1f", cv.PenWidth), cMuted, 12)
						})
					}),
				)
			})
		})
	}
	items = append(items, vsep, func(gtx C) D {
		return a.iconBtn(gtx, &a.quickMore, iconGlyph(icons.NavigationMoreHoriz), false, "More: colours, line, feel and the rest")
	})
	return items
}

// quickPenType is a pen type as its nib, ringed when it's the one in use.
func (a *App) quickPenType(gtx C, st ink.Style) D {
	c := &a.penStyles[st]
	return layout.Inset{Left: 2, Right: 2}.Layout(gtx, func(gtx C) D {
		return c.Layout(gtx, func(gtx C) D {
			sz := gtx.Dp(40)
			if compactWidth(gtx) {
				sz = gtx.Dp(m3TouchTarget)
			}
			r := image.Rectangle{Max: image.Pt(sz, sz)}
			_, _, on := a.motion(gtx, c, a.cv.PenStyle == st)
			if on > 0.001 {
				paint.FillShape(gtx.Ops, withAlpha(cAccent, uint8(float32(0x50)*on+0.5)), clip.UniformRRect(r, gtx.Dp(10)).Op(gtx.Ops))
			}
			t := offset(gtx, gtx.Dp(4), gtx.Dp(4))
			drawTip(gtx, st, sz-gtx.Dp(8), cText)
			t.Pop()
			return D{Size: r.Max}
		})
	})
}

// quickState is the bar's own state, kept on App.
type quickState struct {
	quickMore widget.Clickable
	quickList widget.List
	styleFull bool // More was tapped: the full panel shows
	penStage  int  // phone: 0 choose a pen, 1 choose color and width
}
