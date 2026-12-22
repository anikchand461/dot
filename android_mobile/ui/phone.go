package ui

import (
	"fmt"
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"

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
	workspaceDrawer          bool             // Notion-style notebook workspace drawer
	workspaceBtn             widget.Clickable // opens the workspace drawer from the compact tool bar
	workspaceClose           widget.Clickable
	workspaceAway            widget.Clickable // outside-click shield
	workspacePages           widget.Clickable
	workspaceSetup           widget.Clickable
	workspaceStyle           widget.Clickable
	workspaceActions         widget.Clickable
	workspaceList            widget.List
	drawer                   bool // Home's sidebar is open over the page
	drawerAway               widget.Clickable
	drawerPage               string // the page it opened on: going elsewhere closes it
	drawerMotion, menuMotion widget.Clickable
	drawerBlock, menuBlock   widget.Clickable // transparent shields while closing
	drawerAlpha, menuAlpha   float32
}

// phoneCanvasArea is a notebook on a phone. The canvas keeps its own size;
// the new top bar and tool tray float above it without taking drawing space.
func (a *App) phoneCanvasArea(gtx C) D {
	size := gtx.Constraints.Max
	p := &a.phone
	if p.workspaceBtn.Clicked(gtx) {
		p.workspaceDrawer = !p.workspaceDrawer
	}
	if p.workspaceDrawer {
		if p.workspaceAway.Clicked(gtx) || p.workspaceClose.Clicked(gtx) {
			p.workspaceDrawer = false
		}
		if p.workspacePages.Clicked(gtx) {
			a.showPages, p.workspaceDrawer = true, false
		}
		if p.workspaceSetup.Clicked(gtx) {
			a.showSetup, p.workspaceDrawer = true, false
		}
		if p.workspaceStyle.Clicked(gtx) {
			a.showStyle, p.workspaceDrawer = true, false
		}
		if p.workspaceActions.Clicked(gtx) {
			a.cfg.KeepButtons = !a.cfg.KeepButtons
			settings.Save(a.collectSettings())
		}
	}
	if p.focusBtn.Clicked(gtx) {
		a.runAction(gtx, actFocus)
		if a.focus {
			// Focus is a clean page, not a page with another panel over it.
			p.workspaceDrawer = false
			a.cv.FinishText()
			a.showMenu, a.showStyle, a.showPages = false, false, false
			a.showSetup, a.showHelp, a.findUI.on = false, false, false
			a.stickerUI.on = false
		}
	}
	_, _, p.menuAlpha = a.motion(gtx, &p.menuMotion, a.showMenu)
	editing := a.cv.Editing()
	const edge = 8
	e := gtx.Dp(edge)
	if a.showStyle && !a.quickFor() { // the quick bar leaves the page to write on
		a.backdrop.Layout(gtx, func(gtx C) D { return D{Size: gtx.Constraints.Max} })
	}

	// Large, labelled tools in a horizontal tray. Each tool is a separate
	// list item so the tray can actually swipe instead of clipping a wide row.
	dg := gtx
	dg.Constraints = layout.Constraints{Max: image.Pt(size.X-2*e, size.Y)}
	rec := recordWidget(dg, a.phoneToolTray)
	dh, dw := rec.dims.Size.Y, rec.dims.Size.X
	x := (size.X - dw) / 2
	dock := image.Rectangle{Min: image.Pt(x, size.Y-e-dh), Max: image.Pt(x+dw, size.Y-e)}
	if !a.focus && !p.workspaceDrawer {
		t := offset(gtx, dock.Min.X, dock.Min.Y)
		cl := clip.UniformRRect(image.Rectangle{Max: rec.dims.Size}, dh/2).Push(gtx.Ops)
		rec.call.Add(gtx.Ops)
		cl.Pop()
		t.Pop()
	}
	a.tourUI.dock, a.lastDock = dock, dock
	a.tourUI.style, a.tourUI.favs = dock, dock
	above := unit.Dp(float32(size.Y-dock.Min.Y)/gtx.Metric.PxPerDp) + 8

	var top unit.Dp = 76
	shown := !editing && !p.workspaceDrawer && (a.cfg.KeepButtons || a.showPages || a.showSetup || a.showHelp || a.tourUI.on || a.stickerUI.on)
	if !a.focus && !p.workspaceDrawer {
		// A clear top bar: Home, notebook name, undo/redo, menu, and the
		// show/hide actions switch. Every target is at least 48 dp.
		a.tourUI.menu = atRect(gtx, layout.NW, layout.UniformInset(edge), a.phoneTopBar)
		if shown {
			axis := layout.Vertical
			if size.X > size.Y {
				axis = layout.Horizontal
			}
			a.tourUI.actions = atRect(gtx, layout.NE, layout.Inset{Top: top, Right: edge}, func(gtx C) D {
				return pill(gtx, func(gtx C) D { return a.pageButtonsOn(gtx, axis) })
			})
			a.tourUI.zoom = atRect(gtx, layout.S, layout.Inset{Bottom: above, Left: edge, Right: edge}, a.phonePageZoom)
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
	}
	if a.focus && !p.workspaceDrawer {
		// Keep one obvious way back instead of trapping the user in a blank page.
		a.tourUI.actions, a.tourUI.zoom = image.Rectangle{}, image.Rectangle{}
		a.tourUI.menu = atRect(gtx, layout.NE, layout.UniformInset(edge), func(gtx C) D {
			return pill(gtx, func(gtx C) D {
				return a.phoneToolButton(gtx, &p.focusBtn, iconGlyph(icons.NavigationFullscreenExit), "Controls", true)
			})
		})
	}
	if !p.workspaceDrawer && a.showStyle && a.quickFor() { // the floating bar, just above the tools
		at(gtx, layout.S, layout.Inset{Bottom: above}, a.quickBar)
	} else if !p.workspaceDrawer && a.showStyle { // the full panel (More)
		at(gtx, layout.S, layout.Inset{Bottom: above}, a.stylePanel)
	}
	a.findClicks(gtx)
	if a.findUI.on && !p.workspaceDrawer {
		at(gtx, layout.N, layout.Inset{Top: top}, a.findBar)
	}
	if p.workspaceDrawer {
		// The drawer is modal; don't leave duplicate controls underneath it.
	} else if editing {
		// Keep the text and its formatting controls clear of one another.
		at(gtx, layout.S, layout.Inset{Bottom: above, Left: edge, Right: edge}, func(gtx C) D {
			return pill(gtx, a.phoneFormatBar)
		})
	} else {
		a.selectionBar(gtx)
	}
	if !p.workspaceDrawer {
		a.zoomBar(gtx)
	} else {
		a.phoneWorkspaceDrawer(gtx)
	}
	return D{Size: size}
}

// phoneTopBar is the notebook's compact app bar. homeLogo is an existing
// clickable whose action already returns to Home.
func (a *App) phoneTopBar(gtx C) D {
	gtx.Constraints.Min = image.Point{}
	rec := recordWidget(gtx, func(gtx C) D {
		return layout.Inset{Top: 5, Bottom: 5, Left: 5, Right: 5}.Layout(gtx, func(gtx C) D {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx C) D { return a.phoneTopButton(gtx, &a.homeLogo, gHome, false) }),
				layout.Flexed(1, func(gtx C) D {
					l := material.Body2(a.th, a.baseName())
					l.Color, l.TextSize, l.MaxLines = cText, unit.Sp(14), 1
					return layout.Inset{Left: 4, Right: 4}.Layout(gtx, l.Layout)
				}),
				layout.Rigid(func(gtx C) D { return a.phoneTopButton(gtx, &a.undoBtn, gUndo, false) }),
				layout.Rigid(func(gtx C) D { return a.phoneTopButton(gtx, &a.redoBtn, gRedo, false) }),
				layout.Rigid(func(gtx C) D {
					return a.phoneTopButton(gtx, &a.phone.focusBtn, iconGlyph(icons.NavigationFullscreen), a.focus)
				}),
				layout.Rigid(func(gtx C) D { return a.phoneTopButton(gtx, &a.menuBtn, gMenu, a.showMenu) }),
			)
		})
	})
	surface(gtx, image.Rectangle{Max: rec.dims.Size}, gtx.Dp(m3RadiusLarge))
	rec.call.Add(gtx.Ops)
	return rec.dims
}

func (a *App) phoneTopButton(gtx C, c *widget.Clickable, g glyph, active bool) D {
	size := image.Pt(gtx.Dp(m3TouchTarget), gtx.Dp(m3TouchTarget))
	return c.Layout(gtx, func(gtx C) D {
		hover, press, on := a.motion(gtx, c, active)
		defer pressed(gtx, size, press).Pop()
		if hover > 0 || press > 0 || on > 0 {
			bg := m3StateLayer(blend(cSurface2, m3PrimaryContainer(), on), hover, press)
			paint.FillShape(gtx.Ops, bg, clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(m3RadiusExtraLarge)).Op(gtx.Ops))
		}
		col := blend(cMuted, cText, on)
		isz := gtx.Dp(22)
		t := offset(gtx, (size.X-isz)/2, (size.Y-isz)/2)
		g(gtx, isz, col)
		t.Pop()
		return D{Size: size}
	})
}

// phoneToolTray is the GoodNotes-style minimal bar: the current tool, a
// Tools drawer, and Style. Every other tool lives in the drawer instead of
// making the canvas crowded or requiring a long horizontal swipe.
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
	return pill(gtx, func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx C) D { return a.phoneToolButton(gtx, c, g, label, active) }),
			layout.Rigid(vsep),
			layout.Rigid(func(gtx C) D {
				return a.phoneToolButton(gtx, &a.phone.workspaceBtn, gPages, "Tools", a.phone.workspaceDrawer)
			}),
			layout.Rigid(func(gtx C) D {
				return a.phoneToolButton(gtx, &a.styleBtn, gDropper, "Style", a.showStyle)
			}),
		)
	})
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
		if active || hover > 0 || press > 0 {
			bg := m3StateLayer(blend(cSurface2, m3PrimaryContainer(), on), hover, press)
			paint.FillShape(gtx.Ops, bg, clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(m3RadiusLarge)).Op(gtx.Ops))
		}
		col := blend(cMuted, cText, on)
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

// phonePageZoom is the page and zoom controls above the tool tray. Every
// control is a separate swipe item, so none is clipped on a narrow phone.
func (a *App) phonePageZoom(gtx C) D {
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
		a.zoomPercentBtn,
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

// phoneHome is Home on a phone: a short four-tab bar, a large new-note
// button, and More for the complete sidebar. Leaderboard and Settings live
// in More instead of crowding the primary navigation.
func (a *App) phoneHome(gtx C, shown []*noteInfo, query string) {
	h := &a.homeUI
	p := &a.phone
	size := gtx.Constraints.Max
	page := a.homePage()
	if p.drawer && (page != p.drawerPage || !a.home) {
		p.drawer = false
	}
	// Check the outside clickable before Layout: Layout consumes its clicks.
	// Do this before advancing the motion so closing starts on this frame.
	if p.drawer && p.drawerAway.Clicked(gtx) {
		p.drawer = false
	}
	_, _, p.drawerAlpha = a.motion(gtx, &p.drawerMotion, p.drawer)

	navs := []struct {
		g     glyph
		label string
		page  string
		go_   *widget.Clickable
	}{
		{gSetup, "Notes", "notebooks", &h.navNotes},
		{iconGlyph(icons.ActionDashboard), "Templates", "templates", &h.navTemplates},
		{gAnalytics, "Stats", "analytics", &h.statsBtn},
		{gMenu, "More", "", nil},
	}
	for i, n := range navs {
		if p.nav[i].Clicked(gtx) {
			if n.go_ == nil {
				p.drawer, p.drawerPage = true, page
			} else {
				n.go_.Click()
			}
			a.redraw()
		}
	}
	fabClicked := p.fab.Clicked(gtx)

	barH := gtx.Dp(64)
	mg := gtx
	mg.Constraints = layout.Exact(image.Pt(size.X, size.Y-barH))
	a.homeShow(mg, shown, query, true)

	// Bottom navigation.
	t := offset(gtx, 0, size.Y-barH)
	paint.FillShape(gtx.Ops, m3SurfaceContainerHigh(), clip.Rect{Max: image.Pt(size.X, barH)}.Op())
	paint.FillShape(gtx.Ops, cBorder, clip.Rect{Max: image.Pt(size.X, gtx.Dp(1))}.Op())
	w := size.X / len(navs)
	for i, n := range navs {
		on := n.page != "" && n.page == page || n.go_ == nil && (p.drawer || page == "leaderboard" || page == "settings")
		_, _, navOn := a.motion(gtx, &p.nav[i], on)
		ti := offset(gtx, i*w, 0)
		ng := gtx
		ng.Constraints = layout.Exact(image.Pt(w, barH))
		p.nav[i].Layout(ng, func(gtx C) D {
			return layout.Center.Layout(gtx, func(gtx C) D {
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						r := image.Rectangle{Max: image.Pt(gtx.Dp(64), gtx.Dp(32))}
						if navOn > 0 {
							paint.FillShape(gtx.Ops, faded(m3PrimaryContainer(), navOn), clip.UniformRRect(r, r.Dy()/2).Op(gtx.Ops))
						}
						col := blend(cMuted, cText, navOn)
						sz := gtx.Dp(24)
						tg := offset(gtx, (r.Dx()-sz)/2, (r.Dy()-sz)/2)
						n.g(gtx, sz, col)
						tg.Pop()
						return D{Size: r.Max}
					}),
					layout.Rigid(func(gtx C) D {
						col := blend(cMuted, cText, navOn)
						return layout.Inset{Top: 3}.Layout(gtx, func(gtx C) D { return a.text(gtx, n.label, col, 12) })
					}),
				)
			})
		})
		ti.Pop()
	}
	t.Pop()

	// A large, unmistakable new-note action.
	if page == "notebooks" && !p.drawer {
		fs := gtx.Dp(56)
		tf := offset(gtx, size.X-fs-gtx.Dp(16), size.Y-barH-fs-gtx.Dp(16))
		fg := gtx
		fg.Constraints = layout.Exact(image.Pt(fs, fs))
		p.fab.Layout(fg, func(gtx C) D {
			hover, press, _ := a.motion(gtx, &p.fab, false)
			defer pressed(gtx, image.Pt(fs, fs), press).Pop()
			r := image.Rectangle{Max: image.Pt(fs, fs)}
			paint.FillShape(gtx.Ops, color.NRGBA{0, 0, 0, 0x50}, clip.UniformRRect(r.Add(image.Pt(0, gtx.Dp(3))), gtx.Dp(m3RadiusLarge)).Op(gtx.Ops))
			bg := blend(cAccent, m3OnPrimary(cAccent), 0.08*hover+0.12*press)
			paint.FillShape(gtx.Ops, bg, clip.UniformRRect(r, gtx.Dp(m3RadiusLarge)).Op(gtx.Ops))
			is := gtx.Dp(26)
			ti := offset(gtx, (fs-is)/2, (fs-is)/2)
			gAdd(gtx, is, m3OnPrimary(cAccent))
			ti.Pop()
			return D{Size: r.Max}
		})
		tf.Pop()
	}

	// More opens the complete sidebar as a drawer. Keep laying out the
	// outside clickable while it fades out, so a closing drawer cannot be
	// clicked through. The sidebar slides in from the left with the fade.
	if p.drawer || p.drawerAlpha > 0.001 {
		p.drawerAway.Layout(gtx, func(gtx C) D {
			paint.FillShape(gtx.Ops, faded(color.NRGBA{0, 0, 0, 0x90}, p.drawerAlpha), clip.Rect{Max: size}.Op())
			return D{Size: size}
		})
		dw := min(gtx.Dp(sideW)+gtx.Dp(40), size.X*85/100)
		sg := gtx
		sg.Constraints = layout.Exact(image.Pt(dw, size.Y))
		t := offset(gtx, -int((1-p.drawerAlpha)*float32(dw)), 0)
		o := paint.PushOpacity(gtx.Ops, p.drawerAlpha)
		a.homeSidebar(sg, false)
		o.Pop()
		t.Pop()
		if !p.drawer {
			// The sidebar is still visible, but its buttons must not act
			// while it is closing. This transparent layer sits above it.
			blocker := gtx
			blocker.Constraints = layout.Exact(size)
			p.drawerBlock.Layout(blocker, func(gtx C) D { return D{Size: size} })
		}
	}
	if fabClicked {
		// Forward after every layout has finished. Clicking h.newBtn earlier
		// would let the New tile consume the synthetic click before Home's
		// click handler gets a chance to act on it.
		h.newBtn.Click()
		a.redraw()
	}
}

// phoneHomeMain is the quieter phone dashboard. It deliberately leaves out
// the desktop stats chips and folder tree; those remain available in More.
func (a *App) phoneHomeMain(gtx C, shown []*noteInfo, query string) D {
	h := &a.homeUI
	page := a.homePage()
	gallery := page == "templates" && h.gallery && query == ""
	title := "My notebooks"
	if page == "templates" {
		title = "Templates"
	}
	if query != "" {
		title = "Search results"
	}
	compactHeader := gtx.Constraints.Max.Y < gtx.Dp(500)
	header := func(gtx C) D {
		children := []layout.FlexChild{}
		children = append(children, layout.Rigid(func(gtx C) D {
			l := material.H5(a.th, title)
			titleSize := unit.Sp(22)
			if compactHeader {
				titleSize = 20
			}
			l.Color, l.TextSize, l.Font.Weight = cText, titleSize, font.Bold
			lines := []layout.FlexChild{layout.Rigid(l.Layout)}
			if !compactHeader {
				sub := fmt.Sprintf("%d %s · tap to open", len(shown), plural2(len(shown), "file", "files"))
				lines = append(lines, layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 3}.Layout(gtx, func(gtx C) D { return a.text(gtx, sub, cMuted, 12) })
				}))
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, lines...)
		}))
		searchPad := unit.Dp(10)
		if compactHeader {
			searchPad = 6
		}
		children = append(children, layout.Rigid(func(gtx C) D {
			return layout.Inset{Top: searchPad, Bottom: searchPad}.Layout(gtx, a.searchBox)
		}))
		if query == "" {
			action := func(c *widget.Clickable, g glyph, label string, primary bool) layout.FlexChild {
				return layout.Flexed(1, func(gtx C) D { return a.phoneActionTile(gtx, c, g, label, primary) })
			}
			children = append(children, layout.Rigid(func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					action(&h.newBtn, gAdd, "New", true),
					layout.Rigid(layout.Spacer{Width: 8}.Layout),
					action(&h.openBtn, iconGlyph(iconsFolder), "Open", false),
					layout.Rigid(layout.Spacer{Width: 8}.Layout),
					action(&h.pdfBtn, gPDF, "Annotate", false),
				)
			}))
			if !compactHeader && len(h.folders) > 0 {
				widgets := make([]layout.Widget, 0, len(h.folders))
				for _, f := range h.folders {
					f := f
					widgets = append(widgets, func(gtx C) D { return a.phoneFolderButton(gtx, f) })
				}
				children = append(children, layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 12}.Layout(gtx, func(gtx C) D { return flowGap(gtx, 8, widgets...) })
				}))
			}
		}
		children = append(children, layout.Rigid(func(gtx C) D {
			heading := "Your notes"
			if gallery {
				heading = "Choose a template"
			}
			title := func(gtx C) D { return a.sectionTitle(gtx, heading, hueViolet, huePink) }
			sort := func(gtx C) D {
				return segmented(gtx, a, []segment{{&h.sortRecent, "Recent", !h.byName}, {&h.sortName, "A–Z", h.byName}})
			}
			return layout.Inset{Top: 12, Bottom: 8}.Layout(gtx, func(gtx C) D {
				if gallery {
					return title(gtx)
				}
				if fitsInRow(gtx, gtx.Dp(16), title, sort) {
					row := gtx
					row.Constraints.Min.X = row.Constraints.Max.X
					return layout.Flex{Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(row,
						layout.Rigid(title),
						layout.Rigid(sort),
					)
				}
				// Very narrow screens get a second row instead of squeezed labels.
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(title),
					layout.Rigid(func(gtx C) D {
						return layout.Inset{Top: 8}.Layout(gtx, sort)
					}),
				)
			})
		}))
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	}
	files := func(gtx C) D {
		if gallery {
			return a.homeGallery(gtx)
		}
		return a.homeFiles(gtx, shown, query, 0)
	}
	return a.pageList(gtx, &h.list, []layout.Widget{header, files})
}

// phoneActionTile is a large Home action with an icon and a short label.
func (a *App) phoneActionTile(gtx C, c *widget.Clickable, g glyph, label string, primary bool) D {
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(64))
	return c.Layout(gtx, func(gtx C) D {
		hover, press, _ := a.motion(gtx, c, false)
		defer pressed(gtx, size, press).Pop()
		bg, col := m3SecondaryContainer(), cText
		if primary {
			bg, col = cAccent, m3OnPrimary(cAccent)
		}
		if hover > 0 {
			bg = blend(bg, m3OnPrimary(bg), 0.08*hover)
		}
		paint.FillShape(gtx.Ops, bg, clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(m3RadiusLarge)).Op(gtx.Ops))

		// Lay the icon and label out as one vertical group. Fixed y positions
		// let large font metrics overlap when the phone uses a bigger scale.
		content := recordWidget(gtx, func(gtx C) D {
			cg := gtx
			cg.Constraints.Min.X, cg.Constraints.Max.X = size.X, size.X
			cg.Constraints.Max.Y = size.Y
			return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(cg,
				layout.Rigid(func(gtx C) D {
					isz := gtx.Dp(22)
					g(gtx, isz, col)
					return D{Size: image.Pt(isz, isz)}
				}),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 4}.Layout(gtx, func(gtx C) D {
						l := material.Body2(a.th, label)
						l.Color, l.TextSize, l.MaxLines, l.Alignment = col, unit.Sp(12), 1, text.Middle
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
