package ui

import (
	"fmt"
	"image"
	"image/color"
	"time"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/gesture"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"dot/internal/canvas"
	"dot/internal/ink"
	"dot/internal/settings"
)

// This package is a copy of internal/ui for dot! on Android phones
// (android_mobile); the desktop and tablet apps use internal/ui and never
// see this file.
//
// Phones use a deliberately simpler interface than the desktop: Home is a
// notebook dashboard with large actions, a short bottom navigation bar, and
// a drawer for everything else. A notebook has a clear top bar and a
// scrollable, labelled tool tray within thumb reach.

// compactWidth reports whether gtx (drawn at the interface size) is a
// phone's: under 600 dp wide, or under 480 dp tall, on the device itself.
// (Where gtx is part of a scrolling list its height is unbounded, and only
// the width counts.)
func compactWidth(gtx C) bool {
	if !touchUI || gtx.Metric.PxPerDp == 0 {
		return false
	}
	k := float32(uiScale) / 100 / gtx.Metric.PxPerDp
	w, h := float32(gtx.Constraints.Max.X)*k, float32(gtx.Constraints.Max.Y)*k
	return w < 600 || h < 480
}

// phoneUI is a phone's own state.
type phoneUI struct {
	dockList                 widget.List // the tools, swiping sideways
	pageZoomList             widget.List // page and zoom controls, swiping sideways
	selActions, selColors    widget.List // selection actions and colours
	selFillColors            widget.List
	nav                      [5]widget.Clickable
	fab                      widget.Clickable
	focusBtn                 widget.Clickable // phone focus mode and its restore button
	focusMenuBtn             widget.Clickable // Focus mode, in the ☰ menu on a phone
	workspaceDrawer          bool             // the Tools bottom sheet
	workspaceBtn             widget.Clickable // opens the Tools sheet from the dock
	workspaceClose           widget.Clickable
	workspaceAway            widget.Clickable // outside-click shield
	workspacePages           widget.Clickable
	workspaceSetup           widget.Clickable
	workspaceStyle           widget.Clickable
	workspaceActions         widget.Clickable
	workspaceList            widget.List
	moreBtn                  widget.Clickable // opens the More sheet (pages, zoom, notebook)
	moreSheet                bool
	moreClose, moreAway      widget.Clickable
	moreList                 widget.List
	zoomChip                 widget.Clickable // the page / zoom chip at the top-right
	zoomChipOpen             bool
	styleClose               widget.Clickable // the Style sheet's close button
	topHidden                bool             // the top controls are tucked away
	topBtn                   widget.Clickable // hides the top controls
	topRestore               widget.Clickable // shows the top controls again
	topMotion                widget.Clickable
	workspaceMotion          widget.Clickable // sheet fade / slide
	moreMotion               widget.Clickable
	styleMotion              widget.Clickable
	chipMotion               widget.Clickable
	quickFold                int  // the dock's quick row's eased height
	quickWidth               int  // the dock's eased width
	drawer                   bool // Home's sidebar is open over the page
	drawerAway               widget.Clickable
	drawerPage               string // the page it opened on: going elsewhere closes it
	drawerMotion, menuMotion widget.Clickable
	drawerBlock, menuBlock   widget.Clickable // transparent shields while closing
	drawerAlpha, menuAlpha   float32
	notesView                bool // switches between Bento Dashboard and Stacked Notes view
	topAvatarBtn             widget.Clickable
	topSearchBtn, topBellBtn widget.Clickable
	askBtn, startWritingBtn  widget.Clickable
	allNotesBtn              widget.Clickable
	quickList                widget.List
	dayBtns                  [7]widget.Clickable
	selectedDay              int    // 0 = all days, 1..7 = Sun..Sat
	expandedPath             string // path of the stacked card pulled out
	cardOpenBtns             []widget.Clickable
	cardMenuBtns             []widget.Clickable
	cardDrags                []gesture.Drag
	cardDragY                float32
	cardDragIdx              int
	penSizeBtns              [3]widget.Clickable
	styleTab                 int // 0: Stroke, 1: Fill, 2: Arrange
	styleTabBtns             [3]widget.Clickable
	dockSlide                struct{} // sliding orange pill key in bottom dock
	homeEnterAt              time.Time
	canvasOpenAt             time.Time
	lastHome                 bool
	inlineSearch             bool
	inlineSearchAt           time.Time
	inlineFocus              bool
	inlineClearBtn           widget.Clickable
	inlineGoBtn              widget.Clickable
	inlineAway               widget.Clickable
	inlineAnchor             image.Rectangle
	topSafeDp                unit.Dp
	bottomSafeDp             unit.Dp
	styleSheetList           widget.List
	widthPresetBtns          [4]widget.Clickable
}

func (a *App) phoneTopSafe(gtx C) int {
	if a.phone.topSafeDp > 0 {
		return gtx.Dp(a.phone.topSafeDp) + gtx.Dp(4)
	}
	return gtx.Dp(10) + gtx.Dp(4)
}

func (a *App) phoneBottomSafe(gtx C) int {
	return max(gtx.Dp(a.phone.bottomSafeDp), gtx.Dp(16))
}

// phoneCanvasArea is a notebook on a phone. The canvas keeps its own size;
// the new top bar and tool tray float above it without taking drawing space.
func (a *App) phoneCanvasArea(gtx C) D {
	size := gtx.Constraints.Max
	p := &a.phone
	p.lastHome = false
	if !motionOff && !p.canvasOpenAt.IsZero() {
		el := gtx.Now.Sub(p.canvasOpenAt)
		const dur = 240 * time.Millisecond
		if el < dur {
			gtx.Execute(op.InvalidateCmd{})
			t := easeOutCubic(float32(max(0, el)) / float32(dur))
			s := 0.94 + 0.06*t
			cx, cy := float32(size.X)/2, float32(size.Y)/2
			defer op.Affine(f32.Affine2D{}.Offset(f32.Pt(cx, cy)).Scale(f32.Pt(0, 0), f32.Pt(s, s)).Offset(f32.Pt(-cx, -cy))).Push(gtx.Ops).Pop()
			defer paint.PushOpacity(gtx.Ops, t).Pop()
		}
	}
	sheet := p.workspaceDrawer || p.moreSheet
	if p.workspaceBtn.Clicked(gtx) {
		p.workspaceDrawer, p.moreSheet, p.zoomChipOpen = !p.workspaceDrawer, false, false
	}
	if p.moreBtn.Clicked(gtx) {
		p.moreSheet, p.workspaceDrawer, p.zoomChipOpen = !p.moreSheet, false, false
	}
	if p.zoomChip.Clicked(gtx) {
		p.zoomChipOpen = !p.zoomChipOpen
	}
	if p.topBtn.Clicked(gtx) {
		p.topHidden, p.zoomChipOpen = true, false
	}
	if p.topRestore.Clicked(gtx) {
		p.topHidden = false
	}
	if p.styleClose.Clicked(gtx) {
		a.showStyle = false
	}
	if p.workspaceDrawer && (p.workspaceAway.Clicked(gtx) || p.workspaceClose.Clicked(gtx)) {
		p.workspaceDrawer = false
	}
	if p.moreSheet {
		if p.moreAway.Clicked(gtx) || p.moreClose.Clicked(gtx) {
			p.moreSheet = false
		}
		if p.workspacePages.Clicked(gtx) {
			a.showPages, p.moreSheet, p.zoomChipOpen = true, false, false
		}
		if p.workspaceSetup.Clicked(gtx) {
			a.showSetup, p.moreSheet, p.zoomChipOpen = true, false, false
		}
		if p.workspaceStyle.Clicked(gtx) {
			a.showStyle, p.moreSheet, p.zoomChipOpen = true, false, false
		}
		if p.workspaceActions.Clicked(gtx) {
			a.cfg.KeepButtons = !a.cfg.KeepButtons
			settings.Save(a.collectSettings())
		}
	}
	enterFocus := func() {
		a.runAction(gtx, actFocus)
		if a.focus {
			// Focus is a clean page, not a page with another panel over it.
			p.workspaceDrawer, p.moreSheet, p.zoomChipOpen = false, false, false
			p.topHidden = false
			a.showMenu = false
			a.cv.FinishText()
			a.showStyle, a.showPages = false, false
			a.showSetup, a.showHelp, a.findUI.on = false, false, false
			a.stickerUI.on = false
		}
	}
	if p.focusBtn.Clicked(gtx) || p.focusMenuBtn.Clicked(gtx) {
		enterFocus()
	}
	_, _, p.menuAlpha = a.motion(gtx, &p.menuMotion, a.showMenu)
	// Eased fades and slides for the top controls, the chip popover and
	// the bottom sheets. They keep drawing while fading out.
	_, _, hiddenA := a.motion(gtx, &p.topMotion, p.topHidden)
	topA := 1 - hiddenA // shown at 1, tucked away at 0
	_, _, chipA := a.motion(gtx, &p.chipMotion, p.zoomChipOpen)
	styleOpen := a.showStyle && !a.quickFor() && !sheet
	_, _, toolsA := a.motion(gtx, &p.workspaceMotion, p.workspaceDrawer)
	_, _, moreA := a.motion(gtx, &p.moreMotion, p.moreSheet)
	_, _, styleA := a.motion(gtx, &p.styleMotion, styleOpen)
	editing := a.cv.Editing()
	const edge = 12
	e := gtx.Dp(edge)
	botGap := max(gtx.Dp(p.bottomSafeDp), gtx.Dp(12))
	// One bottom dock: a row of buttons, and under it the vertically stacked
	// sub-options for the current tool when its options are open.
	dg := gtx
	dg.Constraints = layout.Constraints{Max: image.Pt(size.X-2*e, size.Y)}
	rec := recordWidget(dg, a.phoneDock)
	dh, dw := rec.dims.Size.Y, rec.dims.Size.X
	x := (size.X - dw) / 2
	dock := image.Rectangle{Min: image.Pt(x, size.Y-botGap-dh), Max: image.Pt(x+dw, size.Y-botGap)}
	if !a.focus && !sheet {
		t := offset(gtx, dock.Min.X, dock.Min.Y)
		cl := clip.UniformRRect(image.Rectangle{Max: rec.dims.Size}, min(gtx.Dp(20), dh/2)).Push(gtx.Ops)
		rec.call.Add(gtx.Ops)
		cl.Pop()
		t.Pop()
	}
	a.tourUI.dock, a.lastDock = dock, dock
	a.tourUI.style, a.tourUI.favs = dock, dock
	above := unit.Dp(float32(size.Y-dock.Min.Y)/gtx.Metric.PxPerDp) + 8

	// The page / zoom chip sits at the top-right below the top bar.
	topSafePx := a.phoneTopSafe(gtx)
	topSafeDp := unit.Dp(float32(topSafePx) / gtx.Metric.PxPerDp)
	chipTop, top := topSafeDp+58, topSafeDp+98
	shown := !editing && !sheet && (a.cfg.KeepButtons || a.showPages || a.showSetup || a.showHelp || a.tourUI.on || a.stickerUI.on)
	if !a.focus && !sheet {
		// The upper controls fade and slide up as they tuck away, and back
		// down when the restore button is tapped.
		if topA > 0.001 {
			dy := -int((1 - topA) * float32(gtx.Dp(18)))
			o := paint.PushOpacity(gtx.Ops, topA)
			t := op.Offset(image.Pt(0, dy)).Push(gtx.Ops)
			// A clean top bar: Home, notebook name, undo/redo and menu.
			a.tourUI.menu = atRect(gtx, layout.NW, layout.Inset{Top: topSafeDp, Left: edge, Right: edge}, a.phoneTopBar)
			a.tourUI.zoom = atRect(gtx, layout.NE, layout.Inset{Top: chipTop, Right: edge}, a.phonePageChip)
			if chipA > 0.001 {
				at(gtx, layout.NE, layout.Inset{Top: top, Right: edge}, func(gtx C) D {
					if gtx.Constraints.Max.X > gtx.Dp(340) {
						gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(340), gtx.Dp(340)
					}
					o := paint.PushOpacity(gtx.Ops, chipA)
					defer o.Pop()
					t := op.Offset(image.Pt(0, -int((1-chipA)*float32(gtx.Dp(10))))).Push(gtx.Ops)
					defer t.Pop()
					return a.phonePageZoom(gtx)
				})
			}
			if shown {
				axis := layout.Vertical
				if size.X > size.Y {
					axis = layout.Horizontal
				}
				a.tourUI.actions = atRect(gtx, layout.NE, layout.Inset{Top: top, Right: edge}, func(gtx C) D {
					return pill(gtx, func(gtx C) D { return a.pageButtonsOn(gtx, axis) })
				})
			}
			right := unit.Dp(edge)
			if shown && size.X <= size.Y {
				right += unit.Dp(float32(a.tourUI.actions.Dx())/gtx.Metric.PxPerDp) + 6
			}
			if a.showPages {
				at(gtx, layout.W, layout.Inset{Left: edge, Top: top, Bottom: above + 56}, a.pagesPanel)
			}
			if a.showSetup {
				at(gtx, layout.E, layout.Inset{Right: right, Top: top, Bottom: above + 56}, a.setupPanel)
			} else if a.stickerUI.on {
				at(gtx, layout.E, layout.Inset{Right: right, Top: top, Bottom: above + 56}, a.stickerPanel)
			}
			t.Pop()
			o.Pop()
		}
		if topA < 0.999 {
			// One small button brings the upper controls back.
			at(gtx, layout.NE, layout.Inset{Top: edge, Right: edge}, func(gtx C) D {
				o := paint.PushOpacity(gtx.Ops, 1-topA)
				defer o.Pop()
				t := op.Offset(image.Pt(0, -int(topA*float32(gtx.Dp(12))))).Push(gtx.Ops)
				defer t.Pop()
				return pill(gtx, func(gtx C) D {
					return a.phoneToolButton(gtx, &p.topRestore, iconGlyph(icons.NavigationExpandMore), "Show", false)
				})
			})
		}
	}
	if a.focus && !sheet {
		// Keep one obvious way back instead of trapping the user in a blank page.
		a.tourUI.actions, a.tourUI.zoom = image.Rectangle{}, image.Rectangle{}
		a.tourUI.menu = atRect(gtx, layout.NE, layout.UniformInset(edge), func(gtx C) D {
			return pill(gtx, func(gtx C) D {
				return a.phoneToolButton(gtx, &p.focusBtn, iconGlyph(icons.NavigationFullscreenExit), "Controls", true)
			})
		})
	}
	a.findClicks(gtx)
	if a.findUI.on && !sheet {
		at(gtx, layout.N, layout.Inset{Top: top}, a.findBar)
	}
	if sheet {
		// The sheets are modal; don't leave duplicate controls underneath them.
	} else if editing {
		// Keep the text and its formatting controls clear of one another.
		at(gtx, layout.S, layout.Inset{Bottom: above, Left: edge, Right: edge}, func(gtx C) D {
			return pill(gtx, a.phoneFormatBar)
		})
	} else {
		a.selectionBar(gtx)
	}
	if !sheet {
		a.zoomBar(gtx)
	}
	if styleA > 0.001 && !sheet {
		a.phoneStyleSheet(gtx, styleA)
	}
	if p.workspaceDrawer || toolsA > 0.001 {
		a.phoneWorkspaceDrawer(gtx, toolsA)
	} else if p.moreSheet || moreA > 0.001 {
		a.phoneMoreSheet(gtx, moreA)
	}
	return D{Size: size}
}

// phoneTopBar is the notebook's compact app bar. homeLogo is an existing
// clickable whose action already returns to Home.
func (a *App) phoneTopBar(gtx C) D {
	gtx.Constraints.Min = image.Point{}
	rec := recordWidget(gtx, func(gtx C) D {
		return layout.Inset{Top: 6, Bottom: 6, Left: 8, Right: 8}.Layout(gtx, func(gtx C) D {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx C) D { return a.phoneTopButton(gtx, &a.homeLogo, gHome, false) }),
				layout.Flexed(1, func(gtx C) D {
					return layout.Inset{Left: 8, Right: 6}.Layout(gtx, func(gtx C) D {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx C) D {
								ds := gtx.Dp(7)
								paint.FillShape(gtx.Ops, mobOrange, clip.Ellipse(image.Rectangle{Max: image.Pt(ds, ds)}).Op(gtx.Ops))
								return D{Size: image.Pt(ds, ds)}
							}),
							layout.Rigid(layout.Spacer{Width: 6}.Layout),
							layout.Flexed(1, func(gtx C) D {
								l := material.Body2(a.th, a.baseName())
								l.Color, l.TextSize, l.Font.Weight, l.MaxLines = cText, unit.Sp(14), font.Bold, 1
								return l.Layout(gtx)
							}),
						)
					})
				}),
				layout.Rigid(func(gtx C) D { return a.phoneTopButton(gtx, &a.undoBtn, gUndo, false) }),
				layout.Rigid(layout.Spacer{Width: 4}.Layout),
				layout.Rigid(func(gtx C) D { return a.phoneTopButton(gtx, &a.redoBtn, gRedo, false) }),
				layout.Rigid(layout.Spacer{Width: 4}.Layout),
				layout.Rigid(func(gtx C) D {
					return a.phoneTopButton(gtx, &a.phone.topBtn, iconGlyph(icons.NavigationExpandLess), false)
				}),
				layout.Rigid(layout.Spacer{Width: 4}.Layout),
				layout.Rigid(func(gtx C) D { return a.phoneTopButton(gtx, &a.menuBtn, gMenu, a.showMenu) }),
			)
		})
	})
	r := image.Rectangle{Max: rec.dims.Size}
	rad := r.Dy() / 2
	paint.FillShape(gtx.Ops, color.NRGBA{0, 0, 0, 0x18}, clip.UniformRRect(r.Add(image.Pt(0, gtx.Dp(2))), rad).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, mobCardBG(), clip.UniformRRect(r, rad).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, cBorder, clip.Stroke{Path: clip.UniformRRect(r, rad).Path(gtx.Ops), Width: 1}.Op())
	rec.call.Add(gtx.Ops)
	return rec.dims
}

func (a *App) phoneTopButton(gtx C, c *widget.Clickable, g glyph, active bool) D {
	size := image.Pt(gtx.Dp(40), gtx.Dp(40))
	return c.Layout(gtx, func(gtx C) D {
		hover, press, on := a.motion(gtx, c, active)
		defer pressed(gtx, size, press).Pop()
		r := image.Rectangle{Max: size}
		bg := mobPillBG()
		if active {
			bg = mobOrange
		} else if hover > 0 || press > 0 {
			bg = blend(bg, cText, 0.08*hover+0.14*press)
		}
		paint.FillShape(gtx.Ops, bg, clip.UniformRRect(r, size.Y/2).Op(gtx.Ops))
		col := blend(cText, cWhite, on)
		isz := gtx.Dp(20)
		t := offset(gtx, (size.X-isz)/2, (size.Y-isz)/2)
		g(gtx, isz, col)
		t.Pop()
		return D{Size: size}
	})
}

// phoneDock is the phone's floating bottom dock (#191A24, radius 20dp, 10dp
// padding) with the primary row on top and vertically stacked sub-options below.
func (a *App) phoneDock(gtx C) D {
	maxW := gtx.Constraints.Max.X
	open := a.showStyle && a.quickFor()
	g0 := gtx
	g0.Constraints.Min = image.Point{}
	rowW := recordWidget(g0, a.phoneToolTray).dims.Size.X
	target := rowW
	if open {
		target = maxW
	}
	target = min(target, maxW)

	rec := recordWidget(gtx, func(gtx C) D {
		return layout.Inset{Top: 8, Bottom: 8, Left: 10, Right: 10}.Layout(gtx, func(gtx C) D {
			innerW := max(0, target-gtx.Dp(20))
			return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(a.phoneToolTray),
				layout.Rigid(func(gtx C) D { return a.phoneQuickPanel(gtx, innerW, open) }),
			)
		})
	})
	r := image.Rectangle{Max: rec.dims.Size}
	rad := min(gtx.Dp(20), r.Dy()/2)
	dockBG := color.NRGBA{0x19, 0x1A, 0x24, 0xF5}
	if !mobIsDark() {
		dockBG = cWhite
	}
	softShadow(gtx, r, rad)
	paint.FillShape(gtx.Ops, dockBG, clip.UniformRRect(r, rad).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, color.NRGBA{0x29, 0x2B, 0x3A, 0xFF}, clip.Stroke{Path: clip.UniformRRect(r, rad).Path(gtx.Ops), Width: 1}.Op())
	rec.call.Add(gtx.Ops)
	return rec.dims
}

// phoneQuickPanel is the dock's second row. It eases open and shut: the
// dock widens to fit it and the row slides up into view while clipped.
func (a *App) phoneQuickPanel(gtx C, width int, open bool) D {
	gtx.Constraints.Min = image.Point{}
	gtx.Constraints.Min.X, gtx.Constraints.Max.X = width, width
	rec := recordWidget(gtx, func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Top: 4, Bottom: 4}.Layout(gtx, func(gtx C) D {
					sz := image.Pt(width, gtx.Dp(1))
					paint.FillShape(gtx.Ops, cBorder, clip.Rect{Max: sz}.Op())
					return D{Size: sz}
				})
			}),
			layout.Rigid(a.phoneQuickRow),
		)
	})
	th := rec.dims.Size.Y
	targetH := 0
	if open {
		targetH = th
	}
	h := min(a.growTo(gtx, &a.phone.quickFold, targetH, 180*time.Millisecond), th)
	w := a.growTo(gtx, &a.phone.quickWidth, width, 180*time.Millisecond)
	if h <= 0 {
		return D{Size: image.Pt(w, 0)}
	}
	cw := min(width, max(w, 1))
	cl := clip.Rect{Max: image.Pt(cw, h)}.Push(gtx.Ops)
	t := op.Offset(image.Pt(0, h-th)).Push(gtx.Ops)
	rec.call.Add(gtx.Ops)
	t.Pop()
	cl.Pop()
	return D{Size: image.Pt(w, h)}
}

// phoneQuickRow stacks all sub-options vertically line by line inside the
// floating dock with zero horizontal scrolling.
func (a *App) phoneQuickRow(gtx C) D {
	w := gtx.Constraints.Max.X
	gtx.Constraints.Min.X = w

	// Row 1 of sub-options: active tool / shape variants.
	var variantRow layout.Widget
	switch a.cv.Tool {
	case canvas.Pen:
		variantRow = func(gtx C) D {
			items := make([]layout.Widget, 0, len(ink.StyleOrder)+3)
			for _, st := range ink.StyleOrder {
				st := st
				items = append(items, func(gtx C) D { return a.quickPenType(gtx, st) })
			}
			return flowGap(gtx, 4, items...)
		}
	case canvas.Shape:
		variantRow = func(gtx C) D {
			items := make([]layout.Widget, 0, len(ink.Gallery))
			for i, k := range ink.Gallery {
				i, k := i, k
				items = append(items, func(gtx C) D {
					return a.shapeTile(gtx, &a.shapeKinds[i], k, a.cv.ShapeKind == k)
				})
			}
			return flowGap(gtx, 4, items...)
		}
	}

	// Row 2 of sub-options: all quick color swatches evenly spaced + wheel.
	colorRow := func(gtx C) D {
		cur := a.cv.PenColor
		cur.A = 0xff
		var kids []layout.FlexChild
		count := min(8, len(penPalette))
		for i, c := range penPalette[:count] {
			i, c := i, c
			cc := c
			cc.A = 0xff
			kids = append(kids, layout.Rigid(func(gtx C) D {
				return a.phoneSwatch(gtx, &a.colors[i], c, cc == cur)
			}))
		}
		kids = append(kids, layout.Rigid(func(gtx C) D {
			return a.wheelButton(gtx, &a.customPen, a.showPenPicker)
		}))
		row := gtx
		row.Constraints.Min.X = w
		return layout.Flex{Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(row, kids...)
	}

	// Row 3 of sub-options: stroke width presets (1 · 2 · 4 · 8 pt) + Style…
	widthRow := func(gtx C) D {
		presets := []struct {
			label string
			pt    float32
		}{{"1pt", 1.0}, {"2pt", 2.0}, {"4pt", 4.0}, {"8pt", 8.0}}
		var kids []layout.FlexChild
		for i, pr := range presets {
			i, pr := i, pr
			if a.phone.widthPresetBtns[i].Clicked(gtx) {
				a.cv.PenWidth = pr.pt
				a.penW.Value = (pr.pt - 0.8) / 15.2
			}
			on := (i == 0 && a.cv.PenWidth < 1.5) ||
				(i == 1 && a.cv.PenWidth >= 1.5 && a.cv.PenWidth < 3.0) ||
				(i == 2 && a.cv.PenWidth >= 3.0 && a.cv.PenWidth < 6.0) ||
				(i == 3 && a.cv.PenWidth >= 6.0)
			kids = append(kids, layout.Rigid(func(gtx C) D {
				return a.phone.widthPresetBtns[i].Layout(gtx, func(gtx C) D {
					m := recordWidget(gtx, func(gtx C) D {
						return layout.Inset{Top: 6, Bottom: 6, Left: 10, Right: 10}.Layout(gtx, func(gtx C) D {
							col := mobText2()
							if on {
								col = cWhite
							}
							return a.text(gtx, pr.label, col, 12)
						})
					})
					sz := m.dims.Size
					sz.Y = max(sz.Y, gtx.Dp(36))
					r := image.Rectangle{Max: sz}
					bg := mobPillBG()
					if on {
						bg = mobOrange
					}
					paint.FillShape(gtx.Ops, bg, clip.UniformRRect(r, gtx.Dp(10)).Op(gtx.Ops))
					m.call.Add(gtx.Ops)
					return D{Size: sz}
				})
			}))
		}
		kids = append(kids, layout.Rigid(func(gtx C) D {
			return a.phonePopAction(gtx, &a.quickMore, gDropper, false)
		}))
		row := gtx
		row.Constraints.Min.X = w
		return layout.Flex{Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(row, kids...)
	}

	var rows []layout.FlexChild
	if variantRow != nil {
		rows = append(rows, layout.Rigid(variantRow))
	}
	rows = append(rows,
		layout.Rigid(func(gtx C) D { return layout.Inset{Top: 8}.Layout(gtx, colorRow) }),
		layout.Rigid(func(gtx C) D { return layout.Inset{Top: 8}.Layout(gtx, widthRow) }),
	)
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
}

// phoneToolTray is the dock's first row: the current tool, Tools (the tool
// sheet), Style and More (pages, zoom and notebook controls).
func (a *App) phoneToolTray(gtx C) D {
	glyphs := []glyph{gSelect, gPen, gHighlight, gEraser, gShape, gFill, gText, gLaser, gHand}
	labels := []string{"Select", "Pen", "Highlight", "Erase", "Shapes", "Fill", "Text", "Laser", "Pan"}
	current := a.cv.Tool
	c, g, label := &a.tools[0], glyphs[0], labels[0]
	active := a.toolActive(current)
	for i, tool := range toolOrder {
		if tool == current {
			c, g, label = &a.tools[i], glyphs[i], labels[i]
			break
		}
	}
	if a.arrowSel {
		c, g, label, active = &a.arrowBtn, gArrow, "Arrow", true
	}
	buttons := []struct {
		c      *widget.Clickable
		g      glyph
		label  string
		active bool
	}{
		{c, g, label, active},
		{&a.phone.workspaceBtn, iconGlyph(icons.ActionBuild), "Tools", a.phone.workspaceDrawer},
		{&a.styleBtn, gDropper, "Style", a.showStyle},
		{&a.phone.moreBtn, iconGlyph(icons.NavigationMoreHoriz), "More", a.phone.moreSheet},
	}
	var rects [4]image.Rectangle
	var calls [4]op.CallOp
	curX := 0
	activeIdx := 0
	for i, b := range buttons {
		if b.active {
			activeIdx = i
		}
		rec := recordWidget(gtx, func(gtx C) D { return a.phoneToolButton(gtx, b.c, b.g, b.label, b.active) })
		rects[i] = image.Rectangle{Min: image.Pt(curX, 0), Max: image.Pt(curX+rec.dims.Size.X, rec.dims.Size.Y)}
		calls[i] = rec.call
		curX += rec.dims.Size.X
		if i == 0 || i == 2 {
			curX += gtx.Dp(2)
		}
	}
	// Sliding colorful active-pill indicator behind the active dock button.
	dockColor := mobOrange
	switch activeIdx {
	case 0:
		if a.cv.Tool == canvas.Shape {
			dockColor = mobViolet
		}
	case 1:
		dockColor = mobCyan
	case 2:
		dockColor = mobRose
	case 3:
		dockColor = mobAmber
	}
	ar := rects[activeIdx]
	sx, sw := a.slideTo(gtx, &a.phone.dockSlide, ar.Min.X, ar.Dx())
	sr := image.Rectangle{Min: image.Pt(sx, ar.Min.Y), Max: image.Pt(sx+sw, ar.Max.Y)}
	paint.FillShape(gtx.Ops, dockColor, clip.UniformRRect(sr, gtx.Dp(18)).Op(gtx.Ops))

	maxH := 0
	for i := range buttons {
		t := offset(gtx, rects[i].Min.X, 0)
		calls[i].Add(gtx.Ops)
		t.Pop()
		maxH = max(maxH, rects[i].Dy())
	}
	return D{Size: image.Pt(curX, maxH)}
}

// phoneHorizontalList lays out independently scrollable phone controls.
func phoneHorizontalList(gtx C, list *widget.List, items []layout.Widget) D {
	list.Axis = layout.Horizontal
	return list.Layout(gtx, len(items), func(gtx C, i int) D {
		return items[i](gtx)
	})
}

func (a *App) phoneToolButton(gtx C, c *widget.Clickable, g glyph, label string, active bool) D {
	labelGtx := gtx
	labelGtx.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(80), gtx.Dp(24))}
	labelStyle := material.Body2(a.th, label)
	labelStyle.TextSize, labelStyle.MaxLines, labelStyle.Alignment = unit.Sp(10), 1, text.Middle
	labelWidth := recordWidget(labelGtx, labelStyle.Layout).dims.Size.X
	size := image.Pt(max(gtx.Dp(m3TouchTarget), labelWidth+gtx.Dp(12)), gtx.Dp(52))
	return c.Layout(gtx, func(gtx C) D {
		hover, press, on := a.motion(gtx, c, active)
		defer pressed(gtx, size, press).Pop()
		r := image.Rectangle{Max: size}
		rad := gtx.Dp(16)
		if active {
			paint.FillShape(gtx.Ops, mobOrange, clip.UniformRRect(r, rad).Op(gtx.Ops))
			ds := gtx.Dp(5)
			paint.FillShape(gtx.Ops, cWhite, clip.Ellipse(image.Rectangle{
				Min: image.Pt(size.X-ds-gtx.Dp(6), gtx.Dp(6)),
				Max: image.Pt(size.X-gtx.Dp(6), ds+gtx.Dp(6)),
			}).Op(gtx.Ops))
		} else {
			inactiveBG := color.NRGBA{0x23, 0x25, 0x34, 0xFF}
			if !mobIsDark() {
				inactiveBG = mobPillBG()
			}
			if hover > 0 || press > 0 {
				inactiveBG = blend(inactiveBG, cWhite, 0.08*hover+0.14*press)
			}
			paint.FillShape(gtx.Ops, inactiveBG, clip.UniformRRect(r, rad).Op(gtx.Ops))
		}
		inactiveFG := color.NRGBA{0xE2, 0xE4, 0xEC, 0xFF}
		if !mobIsDark() {
			inactiveFG = mobText1()
		}
		col := blend(inactiveFG, cWhite, on)
		content := recordWidget(gtx, func(gtx C) D {
			cg := gtx
			cg.Constraints.Min.X, cg.Constraints.Max.X = size.X, size.X
			cg.Constraints.Max.Y = size.Y
			return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(cg,
				layout.Rigid(func(gtx C) D {
					isz := gtx.Dp(20)
					g(gtx, isz, col)
					return D{Size: image.Pt(isz, isz)}
				}),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 2}.Layout(gtx, func(gtx C) D {
						l := material.Body2(a.th, label)
						l.Color, l.TextSize, l.MaxLines, l.Alignment = col, unit.Sp(10), 1, text.Middle
						return l.Layout(gtx)
					})
				}),
			)
		})
		t := offset(gtx, (size.X-content.dims.Size.X)/2, (size.Y-content.dims.Size.Y)/2)
		content.call.Add(gtx.Ops)
		t.Pop()
		return D{Size: size}
	})
}

// phonePageZoom is the page and zoom popover under the page chip. Every
// control is a separate swipe item, so none is clipped on a narrow phone.
func (a *App) phonePageZoom(gtx C) D {
	percent := func(gtx C) D {
		return layout.Inset{Left: 6, Right: 6}.Layout(gtx, func(gtx C) D {
			return a.text(gtx, fmt.Sprintf("%d%%", int(a.cv.Zoom*100+0.5)), cText, 13)
		})
	}
	pageLabel := func(gtx C) D {
		return layout.Inset{Left: 4, Right: 4}.Layout(gtx, func(gtx C) D {
			return a.text(gtx, fmt.Sprintf("%d / %d", a.cv.Current()+1, len(a.doc.Pages)), cText, 12)
		})
	}
	items := []layout.Widget{
		func(gtx C) D { return a.iconBtn(gtx, &a.pagePrev, gUp, false, "Previous page  PgUp") },
		pageLabel,
		func(gtx C) D { return a.iconBtn(gtx, &a.pageNext, gDown, false, "Next page  PgDn") },
		vsep,
		func(gtx C) D { return a.iconBtn(gtx, &a.addPage, gAdd, false, "Add page") },
		vsep,
		func(gtx C) D { return a.iconBtn(gtx, &a.zoomOut, gZoomOut, false, "Zoom out  "+kb(kSC, "-").label()) },
		percent,
		func(gtx C) D { return a.iconBtn(gtx, &a.zoomIn, gZoomIn, false, "Zoom in  "+kb(kSC, "+").label()) },
		func(gtx C) D {
			return a.iconBtn(gtx, &a.fit, gFit, false, tip("Fit width", actFitWidth)+" · "+kb(kSC, "0").label())
		},
	}
	return pill(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return phoneHorizontalList(gtx, &a.phone.pageZoomList, items)
	})
}

// phonePageChip is the small top-right chip that shows the page and zoom,
// e.g. "2 / 5 · 100%". Tapping it opens the page and zoom popover.
func (a *App) phonePageChip(gtx C) D {
	return pill(gtx, func(gtx C) D {
		return a.phone.zoomChip.Layout(gtx, func(gtx C) D {
			m := recordWidget(gtx, func(gtx C) D {
				return layout.Inset{Top: 6, Bottom: 6, Left: 10, Right: 10}.Layout(gtx, func(gtx C) D {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx C) D {
							l := material.Body2(a.th, fmt.Sprintf("%d / %d", a.cv.Current()+1, len(a.doc.Pages)))
							l.Color, l.TextSize, l.Font.Weight = cText, unit.Sp(12), font.SemiBold
							return l.Layout(gtx)
						}),
						layout.Rigid(func(gtx C) D {
							return layout.Inset{Left: 6}.Layout(gtx, func(gtx C) D {
								return a.text(gtx, fmt.Sprintf("%d%%", int(a.cv.Zoom*100+0.5)), cMuted, 12)
							})
						}),
					)
				})
			})
			if a.phone.zoomChip.Hovered() || a.phone.zoomChipOpen {
				paint.FillShape(gtx.Ops, cSurface2, clip.UniformRRect(image.Rectangle{Max: m.dims.Size}, gtx.Dp(10)).Op(gtx.Ops))
			}
			m.call.Add(gtx.Ops)
			return m.dims
		})
	})
}

// phoneHome is Home on a phone: a short four-tab bar, a large new-note
// phoneFolderButton is a touch-sized folder chip for the dashboard.
func (a *App) phoneFolderButton(gtx C, f *folderInfo) D {
	return f.click.Layout(gtx, func(gtx C) D {
		m := recordWidget(gtx, func(gtx C) D {
			return layout.Inset{Top: 8, Bottom: 8, Left: 12, Right: 12}.Layout(gtx, func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						sz := gtx.Dp(20)
						gFolder(gtx, sz, cMuted)
						return D{Size: image.Pt(sz, sz)}
					}),
					layout.Rigid(func(gtx C) D {
						return layout.Inset{Left: 8}.Layout(gtx, func(gtx C) D { return a.text(gtx, f.name, cText, 14) })
					}),
				)
			})
		})
		size := m.dims.Size
		size.Y = max(size.Y, gtx.Dp(m3TouchTarget))
		paint.FillShape(gtx.Ops, m3SecondaryContainer(), clip.UniformRRect(image.Rectangle{Max: size}, size.Y/2).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, cBorder, clip.Stroke{Path: clip.UniformRRect(image.Rectangle{Max: size}, size.Y/2).Path(gtx.Ops), Width: 1}.Op())
		m.call.Add(gtx.Ops)
		return D{Size: size}
	})
}

// phoneMenu is a full-width, scrollable action sheet instead of a narrow
// desktop-style floating menu.
func (a *App) phoneMenu(gtx C) {
	alpha := a.phone.menuAlpha
	if !a.showMenu && alpha <= 0.001 {
		return
	}
	// The action sheet rises slightly as it appears and fades away on close.
	a.backdrop.Layout(gtx, func(gtx C) D {
		paint.FillShape(gtx.Ops, faded(color.NRGBA{0, 0, 0, 0x70}, alpha), clip.Rect{Max: gtx.Constraints.Max}.Op())
		return D{Size: gtx.Constraints.Max}
	})
	full := gtx.Constraints.Max
	gtx.Constraints.Min = image.Point{}
	gtx.Constraints.Max.X = full.X - gtx.Dp(16)
	gtx.Constraints.Max.Y = full.Y - gtx.Dp(96)
	rec := recordWidget(gtx, a.menuCard)
	x := (full.X - rec.dims.Size.X) / 2
	y := max(gtx.Dp(8), full.Y-rec.dims.Size.Y-gtx.Dp(8))
	y += int((1 - alpha) * float32(gtx.Dp(12)))
	t := offset(gtx, x, y)
	o := paint.PushOpacity(gtx.Ops, alpha)
	rec.call.Add(gtx.Ops)
	o.Pop()
	t.Pop()
	if !a.showMenu {
		// Keep the fading sheet from accepting menu actions on its way out.
		blocker := gtx
		blocker.Constraints = layout.Exact(full)
		a.phone.menuBlock.Layout(blocker, func(gtx C) D { return D{Size: full} })
	}
}
