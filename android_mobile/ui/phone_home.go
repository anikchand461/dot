package ui

import (
	"fmt"
	"image"
	"image/color"
	"path/filepath"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
)

// Design system palette for dot! mobile.
var (
	mobOrange   = color.NRGBA{0xFF, 0x5C, 0x1A, 0xFF} // Sunset Orange (#FF5C1A)
	mobViolet   = color.NRGBA{0xA8, 0x55, 0xF7, 0xFF} // Electric Violet (#A855F7)
	mobLavender = color.NRGBA{0xE8, 0xC6, 0xFF, 0xFF} // Soft Lavender (#E8C6FF)
	mobCyan     = color.NRGBA{0x06, 0xB6, 0xD4, 0xFF} // Cyan / Sky Blue (#06B6D4)
	mobEmerald  = color.NRGBA{0x10, 0xB9, 0x81, 0xFF} // Emerald Mint (#10B981)
	mobRose     = color.NRGBA{0xF4, 0x3F, 0x5E, 0xFF} // Hot Coral / Rose (#F43F5E)
	mobPink     = color.NRGBA{0xEC, 0x48, 0x99, 0xFF} // Vivid Pink (#EC4899)
	mobAmber    = color.NRGBA{0xF5, 0x9E, 0x0B, 0xFF} // Solar Amber (#F59E0B)
	mobTeal     = mobCyan
	mobCoral    = mobRose
	mobDarkText = color.NRGBA{0x11, 0x12, 0x1A, 0xFF}

	gSparkle = iconGlyph(icons.ActionStars)
	gBell    = iconGlyph(icons.SocialNotifications)
	gSend    = iconGlyph(icons.ContentSend)
	gList    = iconGlyph(icons.ActionAssignment)
	gDots    = iconGlyph(icons.NavigationMoreHoriz)
)

func mobIsDark() bool { return cText.R > 128 }

func mobBaseBG() color.NRGBA {
	if mobIsDark() {
		return color.NRGBA{0x11, 0x12, 0x1A, 0xFF}
	}
	return color.NRGBA{0xFA, 0xFA, 0xFC, 0xFF}
}

func mobCardBG() color.NRGBA {
	if mobIsDark() {
		return color.NRGBA{0x1A, 0x1C, 0x28, 0xFF}
	}
	return cWhite
}

func mobPillBG() color.NRGBA {
	if mobIsDark() {
		return color.NRGBA{0x22, 0x22, 0x2B, 0xFF}
	}
	return color.NRGBA{0xF0, 0xF0, 0xF4, 0xFF}
}

func mobHairline() color.NRGBA {
	if mobIsDark() {
		return color.NRGBA{0x2A, 0x2A, 0x35, 0xFF}
	}
	return color.NRGBA{0xE2, 0xE2, 0xE8, 0xFF}
}

func mobText1() color.NRGBA {
	if mobIsDark() {
		return color.NRGBA{0xF5, 0xF5, 0xF7, 0xFF}
	}
	return color.NRGBA{0x14, 0x14, 0x18, 0xFF}
}

func mobText2() color.NRGBA {
	if mobIsDark() {
		return color.NRGBA{0x9A, 0x9A, 0xA6, 0xFF}
	}
	return color.NRGBA{0x64, 0x64, 0x70, 0xFF}
}

// easeOutCubic computes 1 - (1-t)^3 for smooth frame-rate-independent motion.
func easeOutCubic(t float32) float32 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	u := 1 - t
	return 1 - u*u*u
}

// phoneHome renders the phone Home shell: compact page area, unified bottom
// navigation pill (with centered + action), and the slide-in More drawer.
func (a *App) phoneHome(gtx C, shown []*noteInfo, query string) {
	h := &a.homeUI
	p := &a.phone
	size := gtx.Constraints.Max
	page := a.homePage()
	if p.homeEnterAt.IsZero() || !p.lastHome {
		p.homeEnterAt = gtx.Now
	}
	p.lastHome = true

	if p.drawer && (page != p.drawerPage || !a.home) {
		p.drawer = false
	}
	if p.drawer && p.drawerAway.Clicked(gtx) {
		p.drawer = false
	}
	_, _, p.drawerAlpha = a.motion(gtx, &p.drawerMotion, p.drawer)

	if p.topAvatarBtn.Clicked(gtx) {
		h.avatarMenu = !h.avatarMenu
	}
	if p.topBellBtn.Clicked(gtx) {
		p.drawer, p.drawerPage = true, page
	}
	if p.inlineSearch {
		a.handleInlineSearchClicks(gtx)
	}
	if p.allNotesBtn.Clicked(gtx) {
		p.notesView = true
		if page != "notebooks" {
			h.navNotes.Click()
		}
		a.redraw()
	}
	for i := range p.dayBtns {
		if p.dayBtns[i].Clicked(gtx) {
			if p.selectedDay == i+1 {
				p.selectedDay = 0
			} else {
				p.selectedDay = i + 1
			}
			a.redraw()
		}
	}

	// Unified 5-slot bottom bar: Home | Notes | + | Templates | More.
	fabClicked := false
	for i := range 5 {
		if p.nav[i].Clicked(gtx) {
			switch i {
			case 0:
				p.notesView = false
				if page != "notebooks" {
					h.navNotes.Click()
				}
			case 1:
				p.notesView = true
				if page != "notebooks" {
					h.navNotes.Click()
				}
			case 2:
				fabClicked = true
			case 3:
				h.navTemplates.Click()
			case 4:
				p.drawer, p.drawerPage = true, page
			}
			a.redraw()
		}
	}
	if p.fab.Clicked(gtx) {
		fabClicked = true
	}

	// Main page area (with top safe-area padding).
	topSafe := a.phoneTopSafe(gtx)
	bottomInset := gtx.Dp(76)
	paint.FillShape(gtx.Ops, mobBaseBG(), clip.Rect{Max: size}.Op())
	mt := offset(gtx, 0, topSafe)
	mg := gtx
	mg.Constraints = layout.Exact(image.Pt(size.X, max(0, size.Y-topSafe-bottomInset)))
	a.homeShow(mg, shown, query, true)
	mt.Pop()

	// Unified floating bottom navigation pill.
	a.phoneFloatingBar(gtx, size, page)

	// Anchored inline search dropdown (dimmed backdrop + glassmorphic results).
	if p.inlineSearch {
		a.phoneInlineSearchOverlay(gtx, size)
	}

	// Slide-in More drawer.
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
			blocker := gtx
			blocker.Constraints = layout.Exact(size)
			p.drawerBlock.Layout(blocker, func(gtx C) D { return D{Size: size} })
		}
	}

	if fabClicked {
		h.newBtn.Click()
		a.redraw()
	}
}

func (a *App) phoneFloatingBar(gtx C, size image.Point, page string) {
	p := &a.phone
	padX := gtx.Dp(16)
	bot := gtx.Dp(12)
	pillH := gtx.Dp(54)
	pillW := max(gtx.Dp(240), size.X-2*padX)

	// Soft bottom fade behind the floating bar.
	fadeH := pillH + bot + gtx.Dp(10)
	paint.FillShape(gtx.Ops, faded(mobBaseBG(), 0.90), clip.Rect{Min: image.Pt(0, size.Y-fadeH), Max: size}.Op())

	tp := offset(gtx, padX, size.Y-bot-pillH)
	pr := image.Rectangle{Max: image.Pt(pillW, pillH)}
	paint.FillShape(gtx.Ops, color.NRGBA{0, 0, 0, 0x24}, clip.UniformRRect(pr.Add(image.Pt(0, gtx.Dp(3))), pillH/2).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, mobCardBG(), clip.UniformRRect(pr, pillH/2).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, mobHairline(), clip.Stroke{Path: clip.UniformRRect(pr, pillH/2).Path(gtx.Ops), Width: 1}.Op())

	icons5 := []glyph{gHome, gSetup, gAdd, iconGlyph(icons.ActionDashboard), gMenu}
	tabAccents := []color.NRGBA{mobOrange, mobViolet, mobOrange, mobCyan, mobAmber}
	tabW := pillW / 5
	for i, g := range icons5 {
		on := false
		switch i {
		case 0:
			on = page == "notebooks" && !p.notesView && !p.drawer
		case 1:
			on = page == "notebooks" && p.notesView && !p.drawer
		case 3:
			on = page == "templates" && !p.drawer
		case 4:
			on = p.drawer || page == "analytics" || page == "leaderboard" || page == "settings"
		}
		_, press, navOn := a.motion(gtx, &p.nav[i], on)
		ti := offset(gtx, i*tabW, 0)
		ng := gtx
		ng.Constraints = layout.Exact(image.Pt(tabW, pillH))
		p.nav[i].Layout(ng, func(gtx C) D {
			if i == 2 {
				// Centered + orb: Sunset Orange-to-Pink gradient (#FF5C1A -> #EC4899).
				return layout.Center.Layout(gtx, func(gtx C) D {
					pw, ph := gtx.Dp(46), gtx.Dp(36)
					defer pressed(gtx, image.Pt(pw, ph), press).Pop()
					cr := image.Rectangle{Max: image.Pt(pw, ph)}
					cl := clip.UniformRRect(cr, ph/2).Push(gtx.Ops)
					paint.FillShape(gtx.Ops, blend(mobOrange, cWhite, 0.12*press), clip.Rect{Max: cr.Max}.Op())
					paint.FillShape(gtx.Ops, faded(mobPink, 0.72), clip.UniformRRect(image.Rectangle{Min: image.Pt(pw/3, 0), Max: image.Pt(pw+ph/2, ph+ph/2)}, ph/2).Op(gtx.Ops))
					cl.Pop()
					isz := gtx.Dp(22)
					ig := offset(gtx, (pw-isz)/2, (ph-isz)/2)
					g(gtx, isz, cWhite)
					ig.Pop()
					return D{Size: cr.Max}
				})
			}
			ac := tabAccents[i]
			return layout.Center.Layout(gtx, func(gtx C) D {
				cs := gtx.Dp(40)
				cr := image.Rectangle{Max: image.Pt(cs, cs)}
				if navOn > 0 {
					paint.FillShape(gtx.Ops, faded(ac, 0.22*navOn), clip.UniformRRect(cr, cs/2).Op(gtx.Ops))
				}
				col := blend(mobText2(), ac, navOn)
				isz := gtx.Dp(20)
				ig := offset(gtx, (cs-isz)/2, (cs-isz)/2)
				g(gtx, isz, col)
				ig.Pop()
				return D{Size: cr.Max}
			})
		})
		ti.Pop()
	}
	tp.Pop()
}

// phoneHomeMain renders the compact Dashboard, the "X Notes" view, or Templates.
func (a *App) phoneHomeMain(gtx C, shown []*noteInfo, query string) D {
	h := &a.homeUI
	p := &a.phone
	page := a.homePage()
	gallery := page == "templates" && h.gallery && query == ""

	paint.FillShape(gtx.Ops, mobBaseBG(), clip.Rect{Max: gtx.Constraints.Max}.Op())
	topBar := func(gtx C) D { return a.phoneHomeTopBar(gtx) }

	if gallery {
		header := func(gtx C) D {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(topBar),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 6, Bottom: 8}.Layout(gtx, func(gtx C) D {
						l := material.H5(a.th, "Templates")
						l.Color, l.TextSize, l.Font.Weight = mobText1(), unit.Sp(26), font.Bold
						return l.Layout(gtx)
					})
				}),
			)
		}
		return a.pageList(gtx, &h.list, []layout.Widget{header, a.homeGallery})
	}

	if p.notesView || query != "" {
		return a.phoneNotesPage(gtx, shown, query, topBar)
	}
	return a.phoneDashboardPage(gtx, shown, topBar)
}

func (a *App) phoneHomeTopBar(gtx C) D {
	h := &a.homeUI
	p := &a.phone
	row := gtx
	row.Constraints.Min.X = row.Constraints.Max.X
	return layout.Inset{Bottom: 6}.Layout(row, func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				sz := gtx.Dp(38)
				lv := a.currentLevel(gtx.Now)
				return p.topAvatarBtn.Layout(gtx, func(gtx C) D {
					hover, _, _ := a.motion(gtx, &p.topAvatarBtn, h.avatarMenu)
					return a.avatarRing(gtx, sz, lv, hover > 0)
				})
			}),
			layout.Rigid(func(gtx C) D {
				return a.phoneCircleBtn(gtx, &p.topBellBtn, gBell, h.news.Any())
			}),
		)
	})
}

func (a *App) phoneCircleBtn(gtx C, c *widget.Clickable, g glyph, badge bool) D {
	sz := gtx.Dp(38)
	return c.Layout(gtx, func(gtx C) D {
		hover, press, _ := a.motion(gtx, c, false)
		defer pressed(gtx, image.Pt(sz, sz), press).Pop()
		r := image.Rectangle{Max: image.Pt(sz, sz)}
		bg := mobPillBG()
		if hover > 0 || press > 0 {
			bg = blend(bg, mobText1(), 0.06*hover+0.12*press)
		}
		paint.FillShape(gtx.Ops, bg, clip.UniformRRect(r, sz/2).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, mobHairline(), clip.Stroke{Path: clip.UniformRRect(r, sz/2).Path(gtx.Ops), Width: 1}.Op())
		isz := gtx.Dp(19)
		ti := offset(gtx, (sz-isz)/2, (sz-isz)/2)
		g(gtx, isz, mobText1())
		ti.Pop()
		if badge {
			dot := image.Rectangle{Min: image.Pt(sz-gtx.Dp(10), gtx.Dp(6)), Max: image.Pt(sz-gtx.Dp(4), gtx.Dp(12))}
			paint.FillShape(gtx.Ops, mobOrange, clip.UniformRRect(dot, dot.Dx()/2).Op(gtx.Ops))
		}
		return D{Size: r.Max}
	})
}

func (a *App) phoneDashboardPage(gtx C, shown []*noteInfo, topBar layout.Widget) D {
	h := &a.homeUI
	p := &a.phone
	now := time.Now()
	compactHeader := gtx.Constraints.Max.Y < gtx.Dp(520)

	header := func(gtx C) D {
		children := []layout.FlexChild{
			layout.Rigid(topBar),
			layout.Rigid(func(gtx C) D {
				return layout.Flex{Alignment: layout.Baseline, Spacing: layout.SpaceBetween}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						l := material.H4(a.th, "My dot!")
						l.Color, l.TextSize, l.Font.Weight = mobText1(), unit.Sp(26), font.Bold
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx C) D {
						return a.text(gtx, now.Format("Mon, 2 Jan"), mobText2(), 13)
					}),
				)
			}),
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Top: 10, Bottom: 10}.Layout(gtx, func(gtx C) D {
					if p.inlineSearch {
						// Reserve the exact height so the layout doesn't jump while
						// the single active search bar renders in the top-level overlay.
						return D{Size: image.Pt(gtx.Constraints.Max.X, gtx.Dp(46))}
					}
					return a.phoneAskPill(gtx)
				})
			}),
			layout.Rigid(func(gtx C) D {
				return a.phoneBentoGrid(gtx)
			}),
		}

		if !compactHeader {
			children = append(children, layout.Rigid(func(gtx C) D {
				return layout.Inset{Top: 10, Bottom: 4}.Layout(gtx, func(gtx C) D {
					pills := []layout.Widget{
						func(gtx C) D { return a.phoneQuickChip(gtx, &h.openBtn, iconGlyph(iconsFolder), "Open", mobEmerald) },
						func(gtx C) D { return layout.Spacer{Width: unit.Dp(8)}.Layout(gtx) },
						func(gtx C) D { return a.phoneQuickChip(gtx, &h.pdfBtn, gPDF, "PDF", mobCyan) },
						func(gtx C) D { return layout.Spacer{Width: unit.Dp(8)}.Layout(gtx) },
						func(gtx C) D { return a.phoneQuickChip(gtx, &h.statsBtn, gAnalytics, "Stats", mobViolet) },
						func(gtx C) D { return layout.Spacer{Width: unit.Dp(8)}.Layout(gtx) },
						func(gtx C) D { return a.phoneQuickChip(gtx, &h.boardBtn, gTrophy, "Ranks", mobAmber) },
						func(gtx C) D { return layout.Spacer{Width: unit.Dp(8)}.Layout(gtx) },
						func(gtx C) D {
							return a.phoneQuickChip(gtx, &p.allNotesBtn, gList, fmt.Sprintf("%d Notes", len(shown)), mobOrange)
						},
						func(gtx C) D { return layout.Spacer{Width: unit.Dp(16)}.Layout(gtx) },
					}
					return phoneHorizontalList(gtx, &p.quickList, pills)
				})
			}))
		}

		children = append(children, layout.Rigid(func(gtx C) D {
			return layout.Inset{Top: 12, Bottom: 8}.Layout(gtx, func(gtx C) D {
				row := gtx
				row.Constraints.Min.X = row.Constraints.Max.X
				return layout.Flex{Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(row,
					layout.Rigid(func(gtx C) D {
						l := material.Body1(a.th, "Recent notes")
						l.Color, l.TextSize, l.Font.Weight = mobText1(), unit.Sp(15), font.Bold
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx C) D {
						return segmented(gtx, a, []segment{{&h.sortRecent, "Recent", !h.byName}, {&h.sortName, "A–Z", h.byName}})
					}),
				)
			})
		}))
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	}

	files := func(gtx C) D {
		return a.phoneNoteGrid(gtx, shown)
	}
	return a.pageList(gtx, &h.list, []layout.Widget{header, files})
}

func (a *App) openInlineSearch(gtx C) {
	p := &a.phone
	pal := &a.paletteUI
	if p.inlineSearch {
		p.inlineFocus = true
		return
	}
	p.inlineSearch, p.inlineFocus, p.inlineSearchAt = true, true, gtx.Now
	a.homeUI.list.Position = layout.Position{}
	pal.sel = 0
	pal.field.SingleLine, pal.field.Submit = true, true
	pal.gen++
	gen, root := pal.gen, filepath.Clean(a.cfg.Dir())
	a.async(func() func() {
		notes := listNotebooks(root)
		return func() {
			if p.inlineSearch && pal.gen == gen {
				pal.notes = notes
				a.refilterPalette()
			}
		}
	})
	a.refilterPalette()
}

func (a *App) closeInlineSearch(gtx C) {
	p := &a.phone
	pal := &a.paletteUI
	p.inlineSearch, p.inlineFocus = false, false
	if gtx.Source.Focused(&pal.field) {
		gtx.Execute(key.FocusCmd{})
	}
}

func (a *App) phoneAskPill(gtx C) D {
	p := &a.phone
	pal := &a.paletteUI
	h := gtx.Dp(46)
	w := gtx.Constraints.Max.X

	pal.field.SingleLine, pal.field.Submit = true, true
	if p.askBtn.Clicked(gtx) {
		a.openInlineSearch(gtx)
	}
	focused := gtx.Source.Focused(&pal.field)
	if focused && !p.inlineSearch {
		a.openInlineSearch(gtx)
	}
	if p.inlineFocus {
		p.inlineFocus = false
		gtx.Execute(key.FocusCmd{Tag: &pal.field})
	}
	for {
		ev, ok := pal.field.Update(gtx)
		if !ok {
			break
		}
		switch ev.(type) {
		case widget.ChangeEvent:
			if !p.inlineSearch {
				a.openInlineSearch(gtx)
			}
			a.refilterPalette()
		case widget.SubmitEvent:
			if len(pal.found) > 0 {
				idx := clampInt(pal.sel, 0, len(pal.found)-1)
				a.closeInlineSearch(gtx)
				a.runPalette(gtx, idx)
			}
		}
	}
	active := p.inlineSearch || focused

	r := image.Rectangle{Max: image.Pt(w, h)}
	barBG := color.NRGBA{0x1C, 0x1D, 0x29, 0xFF}
	// Single solid focus border (#FF5C1A) around the search bar.
	borderCol := color.NRGBA{0x32, 0x34, 0x4A, 0xFF}
	if !mobIsDark() {
		barBG = color.NRGBA{0xF4, 0xF4, 0xFA, 0xFF}
		borderCol = color.NRGBA{0xDC, 0xDC, 0xE6, 0xFF}
	}
	if active {
		borderCol = mobOrange
	}
	paint.FillShape(gtx.Ops, barBG, clip.UniformRRect(r, gtx.Dp(14)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, borderCol, clip.Stroke{Path: clip.UniformRRect(r, gtx.Dp(14)).Path(gtx.Ops), Width: float32(gtx.Dp(1))}.Op())

	iconCol := color.NRGBA{0xA7, 0x8B, 0xFA, 0xFF}
	if active {
		iconCol = mobOrange
	}

	cg := gtx
	cg.Constraints = layout.Exact(image.Pt(w, h))
	layout.Stack{}.Layout(cg,
		layout.Expanded(func(gtx C) D {
			return p.askBtn.Layout(gtx, func(gtx C) D { return D{Size: gtx.Constraints.Max} })
		}),
		layout.Stacked(func(gtx C) D {
			return layout.Inset{Left: 14, Right: 8}.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min.Y = h
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						sz := gtx.Dp(18)
						gSearch(gtx, sz, iconCol)
						return D{Size: image.Pt(sz, sz)}
					}),
					layout.Flexed(1, func(gtx C) D {
						return layout.Inset{Left: 10, Right: 8}.Layout(gtx, func(gtx C) D {
							gtx.Constraints.Min.Y = 0
							ed := material.Editor(a.th, &pal.field, "Search notes, templates, actions…")
							ed.Color, ed.HintColor, ed.TextSize = mobText1(), mobText2(), unit.Sp(13.5)
							return ed.Layout(gtx)
						})
					}),
					layout.Rigid(func(gtx C) D {
						hasText := strings.TrimSpace(pal.field.Text()) != ""
						if !hasText && !active {
							return a.paletteCap(gtx, "⌘K")
						}
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx C) D {
								sz := gtx.Dp(32)
								return p.inlineClearBtn.Layout(gtx, func(gtx C) D {
									isz := gtx.Dp(16)
									ti := offset(gtx, (sz-isz)/2, (sz-isz)/2)
									gClose(gtx, isz, mobText2())
									ti.Pop()
									return D{Size: image.Pt(sz, sz)}
								})
							}),
							layout.Rigid(func(gtx C) D {
								bs := gtx.Dp(32)
								return p.inlineGoBtn.Layout(gtx, func(gtx C) D {
									br := image.Rectangle{Max: image.Pt(bs, bs)}
									paint.FillShape(gtx.Ops, mobOrange, clip.UniformRRect(br, gtx.Dp(10)).Op(gtx.Ops))
									isz := gtx.Dp(15)
									ti := offset(gtx, (bs-isz)/2, (bs-isz)/2)
									gSend(gtx, isz, mobDarkText)
									ti.Pop()
									return D{Size: br.Max}
								})
							}),
						)
					}),
				)
			})
		}),
	)
	p.inlineAnchor = image.Rectangle{Min: image.Pt(gtx.Dp(16), gtx.Dp(146)), Max: image.Pt(gtx.Dp(16)+w, gtx.Dp(146)+h)}
	return D{Size: image.Pt(w, h)}
}

func (a *App) handleInlineSearchClicks(gtx C) {
	p := &a.phone
	pal := &a.paletteUI

	for {
		ev, ok := gtx.Event(
			key.Filter{Name: key.NameEscape},
			key.Filter{Name: key.NameUpArrow},
			key.Filter{Name: key.NameDownArrow},
			key.Filter{Name: key.NameReturn},
		)
		if !ok {
			break
		}
		if ke, ok := ev.(key.Event); ok && ke.State == key.Press {
			switch ke.Name {
			case key.NameEscape:
				a.closeInlineSearch(gtx)
				return
			case key.NameUpArrow:
				a.movePalette(-1)
			case key.NameDownArrow:
				a.movePalette(1)
			case key.NameReturn:
				if len(pal.found) > 0 {
					idx := clampInt(pal.sel, 0, len(pal.found)-1)
					a.closeInlineSearch(gtx)
					a.runPalette(gtx, idx)
					return
				}
			}
		}
	}

	if p.inlineClearBtn.Clicked(gtx) {
		if strings.TrimSpace(pal.field.Text()) != "" {
			pal.field.SetText("")
			a.refilterPalette()
			p.inlineFocus = true
		} else {
			a.closeInlineSearch(gtx)
		}
		return
	}
	if p.inlineGoBtn.Clicked(gtx) && len(pal.found) > 0 {
		idx := clampInt(pal.sel, 0, len(pal.found)-1)
		a.closeInlineSearch(gtx)
		a.runPalette(gtx, idx)
		return
	}
	for i := range pal.rows {
		if i < len(pal.found) && pal.rows[i].Clicked(gtx) {
			it := pal.found[i]
			a.closeInlineSearch(gtx)
			a.runPalette(gtx, i)
			if it.label == "Notebooks" {
				p.notesView = true
			}
			a.redraw()
			return
		}
	}
	if p.inlineAway.Clicked(gtx) {
		a.closeInlineSearch(gtx)
	}
}

func (a *App) phoneInlineSearchOverlay(gtx C, size image.Point) {
	p := &a.phone

	t := float32(1)
	if !motionOff {
		el := gtx.Now.Sub(p.inlineSearchAt)
		const dur = 200 * time.Millisecond
		if el < dur {
			gtx.Execute(op.InvalidateCmd{})
			t = easeOutCubic(float32(max(0, el)) / float32(dur))
		}
	}

	// Layer 1: Full-screen clickable dim backdrop (rgba(8, 8, 14, 0.75)).
	p.inlineAway.Layout(gtx, func(gtx C) D {
		paint.FillShape(gtx.Ops, faded(color.NRGBA{0x08, 0x08, 0x0E, 0xBE}, t), clip.Rect{Max: size}.Op())
		return D{Size: size}
	})

	// Layer 2: Only the active search bar + opaque dropdown card on top of backdrop.
	padX := gtx.Dp(16)
	barW := size.X - 2*padX
	barY := a.phoneTopSafe(gtx) + gtx.Dp(86)
	bt := offset(gtx, padX, barY)
	bg := gtx
	bg.Constraints = layout.Constraints{Min: image.Pt(barW, 0), Max: image.Pt(barW, gtx.Dp(60))}
	barDims := a.phoneAskPill(bg)
	bt.Pop()

	topY := barY + barDims.Size.Y + gtx.Dp(6)
	maxH := min(gtx.Dp(380), size.Y-topY-gtx.Dp(24))
	if maxH < gtx.Dp(100) {
		return
	}

	defer offset(gtx, padX, topY).Pop()
	defer paint.PushOpacity(gtx.Ops, t).Pop()
	dg := gtx
	dg.Constraints = layout.Constraints{Min: image.Pt(barW, 0), Max: image.Pt(barW, maxH)}
	body := recordWidget(dg, func(gtx C) D {
		return a.paletteList(gtx, barW, maxH, true)
	})
	curH := max(1, int(float32(body.dims.Size.Y)*t))
	r := image.Rectangle{Max: image.Pt(barW, curH)}
	rad := gtx.Dp(16)
	// 100% opaque card (#191A24, alpha 255) with 1.5dp #2E3148 border + shadow.
	dropBG := color.NRGBA{0x19, 0x1A, 0x24, 0xFF}
	dropBorder := color.NRGBA{0x2E, 0x31, 0x48, 0xFF}
	if !mobIsDark() {
		dropBG = cWhite
		dropBorder = mobHairline()
	}
	softShadow(gtx, r, rad)
	paint.FillShape(gtx.Ops, dropBG, clip.UniformRRect(r, rad).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, dropBorder, clip.Stroke{Path: clip.UniformRRect(r, rad).Path(gtx.Ops), Width: float32(gtx.Dp(1.5))}.Op())
	cl := clip.UniformRRect(r, rad).Push(gtx.Ops)
	body.call.Add(gtx.Ops)
	cl.Pop()
}

func (a *App) phoneQuickChip(gtx C, c *widget.Clickable, g glyph, label string, accent color.NRGBA) D {
	return c.Layout(gtx, func(gtx C) D {
		m := recordWidget(gtx, func(gtx C) D {
			return layout.Inset{Top: 8, Bottom: 8, Left: 11, Right: 12}.Layout(gtx, func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						sz := gtx.Dp(15)
						g(gtx, sz, accent)
						return D{Size: image.Pt(sz, sz)}
					}),
					layout.Rigid(func(gtx C) D {
						return layout.Inset{Left: 6}.Layout(gtx, func(gtx C) D {
							return a.text(gtx, label, mobText1(), 12.5)
						})
					}),
				)
			})
		})
		sz := m.dims.Size
		sz.Y = max(sz.Y, gtx.Dp(36))
		r := image.Rectangle{Max: sz}
		bg := blend(mobCardBG(), accent, 0.10)
		paint.FillShape(gtx.Ops, bg, clip.UniformRRect(r, gtx.Dp(10)).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, faded(accent, 0.35), clip.Stroke{Path: clip.UniformRRect(r, gtx.Dp(10)).Path(gtx.Ops), Width: 1}.Op())
		m.call.Add(gtx.Ops)
		return D{Size: sz}
	})
}

// phoneBentoGrid is the compact 84dp 2-column primary action row:
// Blank Notebook (sunset gradient) | Templates (lilac-lavender gradient).
func (a *App) phoneBentoGrid(gtx C) D {
	h := &a.homeUI
	cardH := gtx.Dp(84)
	rad := gtx.Dp(14)

	tile := func(c *widget.Clickable, bgTop, bgBot, fg, subCol color.NRGBA, g glyph, title, sub string) layout.FlexChild {
		return layout.Flexed(1, func(gtx C) D {
			sz := image.Pt(gtx.Constraints.Max.X, cardH)
			return c.Layout(gtx, func(gtx C) D {
				hover, press, _ := a.motion(gtx, c, false)
				defer pressed(gtx, sz, press).Pop()
				r := image.Rectangle{Max: sz}
				cl := clip.UniformRRect(r, rad).Push(gtx.Ops)
				paint.FillShape(gtx.Ops, blend(bgTop, cWhite, 0.08*hover+0.12*press), clip.Rect{Max: sz}.Op())
				paint.FillShape(gtx.Ops, faded(bgBot, 0.72), clip.UniformRRect(image.Rectangle{Min: image.Pt(sz.X/4, sz.Y/3), Max: image.Pt(sz.X+rad, sz.Y+rad)}, rad).Op(gtx.Ops))
				wmSz := gtx.Dp(44)
				wi := offset(gtx, sz.X-wmSz+gtx.Dp(4), sz.Y-wmSz+gtx.Dp(6))
				g(gtx, wmSz, faded(fg, 0.14))
				wi.Pop()
				cl.Pop()

				cg := gtx
				cg.Constraints = layout.Exact(sz)
				return layout.Inset{Top: 10, Bottom: 10, Left: 12, Right: 12}.Layout(cg, func(gtx C) D {
					return layout.Flex{Axis: layout.Vertical, Spacing: layout.SpaceBetween}.Layout(gtx,
						layout.Rigid(func(gtx C) D {
							isz := gtx.Dp(22)
							g(gtx, isz, fg)
							return D{Size: image.Pt(isz, isz)}
						}),
						layout.Rigid(func(gtx C) D {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(func(gtx C) D {
									l := material.Body1(a.th, title)
									l.Color, l.TextSize, l.Font.Weight, l.MaxLines = fg, unit.Sp(14), font.Bold, 1
									return l.Layout(gtx)
								}),
								layout.Rigid(func(gtx C) D {
									return a.text(gtx, sub, subCol, 11.5)
								}),
							)
						}),
					)
				})
			})
		})
	}

	return layout.Flex{Alignment: layout.Start}.Layout(gtx,
		tile(&h.newBtn, color.NRGBA{0xFF, 0x6B, 0x2B, 0xFF}, color.NRGBA{0xE8, 0x48, 0x0C, 0xFF}, cWhite, color.NRGBA{0xFF, 0xEC, 0xE2, 0xFF}, gSetup, "Blank Notebook", "Start writing"),
		layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
		tile(&h.navTemplates, color.NRGBA{0xED, 0xD5, 0xFF, 0xFF}, color.NRGBA{0xD8, 0xB4, 0xFE, 0xFF}, color.NRGBA{0x1A, 0x10, 0x25, 0xFF}, color.NRGBA{0x4A, 0x2E, 0x5E, 0xFF}, gList, "Templates", "Planners & grids"),
	)
}

func (a *App) phoneNotesPage(gtx C, shown []*noteInfo, query string, topBar layout.Widget) D {
	h := &a.homeUI
	p := &a.phone

	filtered := shown
	if p.selectedDay > 0 && query == "" {
		now := time.Now()
		weekStart := now.AddDate(0, 0, -int(now.Weekday()))
		target := weekStart.AddDate(0, 0, p.selectedDay-1)
		var dayNotes []*noteInfo
		for _, n := range shown {
			if n.mod.Year() == target.Year() && n.mod.YearDay() == target.YearDay() {
				dayNotes = append(dayNotes, n)
			}
		}
		filtered = dayNotes
	}

	titleText := fmt.Sprintf("%d %s", len(filtered), plural2(len(filtered), "Note", "Notes"))
	if query != "" {
		titleText = "Search results"
	}

	header := func(gtx C) D {
		children := []layout.FlexChild{
			layout.Rigid(topBar),
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Top: 4, Bottom: 10}.Layout(gtx, func(gtx C) D {
					row := gtx
					row.Constraints.Min.X = row.Constraints.Max.X
					return layout.Flex{Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(row,
						layout.Rigid(func(gtx C) D {
							l := material.H4(a.th, titleText)
							l.Color, l.TextSize, l.Font.Weight = mobText1(), unit.Sp(26), font.Bold
							return l.Layout(gtx)
						}),
						layout.Rigid(func(gtx C) D {
							return segmented(gtx, a, []segment{{&h.sortRecent, "Recent", !h.byName}, {&h.sortName, "A–Z", h.byName}})
						}),
					)
				})
			}),
		}
		if query != "" {
			children = append(children, layout.Rigid(func(gtx C) D {
				return layout.Inset{Bottom: 10}.Layout(gtx, a.searchBox)
			}))
		} else {
			children = append(children, layout.Rigid(a.phoneWeekStrip))
		}
		if len(h.folders) > 0 && query == "" {
			widgets := make([]layout.Widget, 0, len(h.folders))
			for _, f := range h.folders {
				f := f
				widgets = append(widgets, func(gtx C) D { return a.phoneFolderButton(gtx, f) })
			}
			children = append(children, layout.Rigid(func(gtx C) D {
				return layout.Inset{Top: 6, Bottom: 8}.Layout(gtx, func(gtx C) D { return flowGap(gtx, 8, widgets...) })
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	}

	files := func(gtx C) D {
		if len(filtered) == 0 {
			return a.homeEmpty(gtx, query)
		}
		return a.phoneNoteGrid(gtx, filtered)
	}
	return a.pageList(gtx, &h.list, []layout.Widget{header, files})
}

func (a *App) phoneWeekStrip(gtx C) D {
	p := &a.phone
	now := time.Now()
	weekStart := now.AddDate(0, 0, -int(now.Weekday()))
	w := gtx.Constraints.Max.X / 7

	return layout.Inset{Bottom: 12}.Layout(gtx, func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				cols := make([]layout.FlexChild, 7)
				for i := range 7 {
					i := i
					d := weekStart.AddDate(0, 0, i)
					isToday := d.YearDay() == now.YearDay() && d.Year() == now.Year()
					isSel := p.selectedDay == i+1
					cols[i] = layout.Rigid(func(gtx C) D {
						cg := gtx
						cg.Constraints = layout.Exact(image.Pt(w, gtx.Dp(46)))
						return p.dayBtns[i].Layout(cg, func(gtx C) D {
							return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx C) D {
									l := material.Body2(a.th, d.Format("2"))
									l.TextSize = unit.Sp(13.5)
									l.Color = mobText2()
									if isToday || isSel {
										l.Color, l.Font.Weight = mobText1(), font.Bold
									}
									return l.Layout(gtx)
								}),
								layout.Rigid(func(gtx C) D {
									l := material.Caption(a.th, d.Format("Mon"))
									l.TextSize = unit.Sp(11.5)
									l.Color = mobText2()
									if isToday || isSel {
										l.Color, l.Font.Weight = mobText1(), font.Bold
									}
									return l.Layout(gtx)
								}),
								layout.Rigid(func(gtx C) D {
									if !isToday && !isSel {
										return D{Size: image.Pt(gtx.Dp(24), gtx.Dp(4))}
									}
									barCol := mobText1()
									if isSel {
										barCol = mobOrange
									}
									return layout.Inset{Top: 2}.Layout(gtx, func(gtx C) D {
										r := image.Rectangle{Max: image.Pt(gtx.Dp(24), gtx.Dp(2))}
										paint.FillShape(gtx.Ops, barCol, clip.UniformRRect(r, 1).Op(gtx.Ops))
										return D{Size: r.Max}
									})
								}),
							)
						})
					})
				}
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx, cols...)
			}),
			layout.Rigid(func(gtx C) D {
				paint.FillShape(gtx.Ops, mobHairline(), clip.Rect{Max: image.Pt(gtx.Constraints.Max.X, gtx.Dp(1))}.Op())
				return D{Size: image.Pt(gtx.Constraints.Max.X, gtx.Dp(1))}
			}),
		)
	})
}

func formatRelTime(mod, now time.Time) string {
	if mod.Year() == now.Year() && mod.YearDay() == now.YearDay() {
		return "Today · " + mod.Format("3:04 PM")
	}
	y := now.AddDate(0, 0, -1)
	if mod.Year() == y.Year() && mod.YearDay() == y.YearDay() {
		return "Yesterday · " + mod.Format("3:04 PM")
	}
	return mod.Format("Jan 2 · 3:04 PM")
}

// phoneNoteGrid renders notebooks as a responsive 2-column rectangular card
// grid (~4:5 aspect ratio) with staggered 220ms entry animation and press scale.
func (a *App) phoneNoteGrid(gtx C, shown []*noteInfo) D {
	if len(shown) == 0 {
		return a.homeEmpty(gtx, "")
	}
	p := &a.phone
	if len(p.cardMenuBtns) < len(shown) {
		p.cardMenuBtns = make([]widget.Clickable, len(shown))
	}
	for i, n := range shown {
		if p.cardMenuBtns[i].Clicked(gtx) {
			a.homeUI.noteMenu = noteMenu{path: n.path, at: a.homeUI.pressAt}
			a.redraw()
		}
		if n.click.Clicked(gtx) {
			p.canvasOpenAt = gtx.Now
			a.openAsync(n.path, nil)
			a.redraw()
		}
	}

	accents := []color.NRGBA{mobOrange, mobLavender, mobTeal, mobCoral}
	gap := gtx.Dp(10)
	totalW := gtx.Constraints.Max.X
	cardW := max(gtx.Dp(120), (totalW-gap)/2)
	cardH := cardW * 5 / 4 // ~4:5 aspect ratio

	var rows []layout.FlexChild
	for rowStart := 0; rowStart < len(shown); rowStart += 2 {
		if rowStart > 0 {
			rows = append(rows, layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout))
		}
		leftIdx := rowStart
		rightIdx := rowStart + 1
		rows = append(rows, layout.Rigid(func(gtx C) D {
			cols := []layout.FlexChild{
				layout.Rigid(func(gtx C) D {
					cg := gtx
					cg.Constraints = layout.Exact(image.Pt(cardW, cardH))
					return a.notebookGridCard(cg, leftIdx, shown[leftIdx], accents[leftIdx%len(accents)])
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
			}
			if rightIdx < len(shown) {
				cols = append(cols, layout.Rigid(func(gtx C) D {
					cg := gtx
					cg.Constraints = layout.Exact(image.Pt(cardW, cardH))
					return a.notebookGridCard(cg, rightIdx, shown[rightIdx], accents[rightIdx%len(accents)])
				}))
			} else {
				cols = append(cols, layout.Rigid(func(gtx C) D { return D{Size: image.Pt(cardW, cardH)} }))
			}
			return layout.Flex{Alignment: layout.Start}.Layout(gtx, cols...)
		}))
	}
	return layout.Inset{Bottom: 12}.Layout(gtx, func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
	})
}

// notebookGridCard is one 4:5 rectangular card: top 68% live thumbnail with a
// 4dp colored spine pill and overflow (•••) button; bottom 32% title & timestamp.
func (a *App) notebookGridCard(gtx C, idx int, n *noteInfo, accent color.NRGBA) D {
	p := &a.phone
	size := gtx.Constraints.Max
	rad := gtx.Dp(14)

	// Staggered fade-in + upward slide (+12dp -> 0dp, 220ms ease-out).
	if !motionOff && !p.homeEnterAt.IsZero() {
		delay := time.Duration(min(idx, 8)*28) * time.Millisecond
		el := gtx.Now.Sub(p.homeEnterAt) - delay
		const dur = 220 * time.Millisecond
		if el < dur {
			gtx.Execute(op.InvalidateCmd{})
			t := easeOutCubic(float32(max(0, el)) / float32(dur))
			dy := int((1 - t) * float32(gtx.Dp(12)))
			defer offset(gtx, 0, dy).Pop()
			defer paint.PushOpacity(gtx.Ops, t).Pop()
		}
	}

	return n.click.Layout(gtx, func(gtx C) D {
		hover, press, _ := a.motion(gtx, &n.click, false)
		// Tactile scale-down (1.0 -> 0.96) on press.
		if press > 0 {
			s := 1 - 0.04*press
			cx, cy := float32(size.X)/2, float32(size.Y)/2
			defer op.Affine(f32.Affine2D{}.Offset(f32.Pt(cx, cy)).Scale(f32.Pt(0, 0), f32.Pt(s, s)).Offset(f32.Pt(-cx, -cy))).Push(gtx.Ops).Pop()
		}

		r := image.Rectangle{Max: size}
		frameBG := blend(mobCardBG(), accent, 0.08)
		frameBorder := faded(accent, 0.28)
		if !mobIsDark() {
			frameBG = cWhite
			frameBorder = mobHairline()
		}
		fill := blend(frameBG, mobText1(), 0.04*hover+0.08*press)
		paint.FillShape(gtx.Ops, fill, clip.UniformRRect(r, rad).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, frameBorder, clip.Stroke{Path: clip.UniformRRect(r, rad).Path(gtx.Ops), Width: 1}.Op())

		thumbH := size.Y*68/100 - gtx.Dp(12)
		return layout.Inset{Top: 8, Bottom: 8, Left: 8, Right: 8}.Layout(gtx, func(gtx C) D {
			return layout.Flex{Axis: layout.Vertical, Spacing: layout.SpaceBetween}.Layout(gtx,
				// Top 68%: live page thumbnail + spine pill + overflow menu.
				layout.Rigid(func(gtx C) D {
					tr := image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, max(gtx.Dp(60), thumbH))}
					return layout.Stack{}.Layout(gtx,
						layout.Stacked(func(gtx C) D {
							tcl := clip.UniformRRect(tr, gtx.Dp(10)).Push(gtx.Ops)
							paint.FillShape(gtx.Ops, mobPillBG(), clip.Rect{Max: tr.Max}.Op())
							if n.thumb.Size() != (image.Point{}) {
								cg := gtx
								cg.Constraints = layout.Exact(tr.Max)
								widget.Image{Src: n.thumb, Fit: widget.Cover}.Layout(cg)
							} else {
								isz := gtx.Dp(26)
								ti := offset(gtx, (tr.Dx()-isz)/2, (tr.Dy()-isz)/2)
								gSetup(gtx, isz, mobText2())
								ti.Pop()
							}
							tcl.Pop()
							paint.FillShape(gtx.Ops, mobHairline(), clip.Stroke{Path: clip.UniformRRect(tr, gtx.Dp(10)).Path(gtx.Ops), Width: 1}.Op())
							return D{Size: tr.Max}
						}),
						// Top-left 5dp colored notebook spine pill.
						layout.Expanded(func(gtx C) D {
							sp := image.Rectangle{Min: image.Pt(gtx.Dp(6), gtx.Dp(6)), Max: image.Pt(gtx.Dp(11), gtx.Dp(26))}
							paint.FillShape(gtx.Ops, accent, clip.UniformRRect(sp, gtx.Dp(2.5)).Op(gtx.Ops))
							return D{}
						}),
						// Top-right overflow (•••) button with 36x36dp hit area.
						layout.Expanded(func(gtx C) D {
							hit := gtx.Dp(36)
							ti := offset(gtx, tr.Dx()-hit, 0)
							defer ti.Pop()
							cg := gtx
							cg.Constraints = layout.Exact(image.Pt(hit, hit))
							return p.cardMenuBtns[idx].Layout(cg, func(gtx C) D {
								vis := gtx.Dp(26)
								vr := image.Rectangle{
									Min: image.Pt((hit-vis)/2, (hit-vis)/2),
									Max: image.Pt((hit+vis)/2, (hit+vis)/2),
								}
								paint.FillShape(gtx.Ops, faded(mobBaseBG(), 0.72), clip.UniformRRect(vr, gtx.Dp(8)).Op(gtx.Ops))
								isz := gtx.Dp(16)
								ii := offset(gtx, (hit-isz)/2, (hit-isz)/2)
								gDots(gtx, isz, mobText1())
								ii.Pop()
								return D{Size: image.Pt(hit, hit)}
							})
						}),
					)
				}),
				// Bottom 32%: compact 1-line title + 1-line relative timestamp.
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 6, Left: 2, Right: 2}.Layout(gtx, func(gtx C) D {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx C) D {
								l := material.Body2(a.th, n.name)
								l.Color, l.TextSize, l.Font.Weight, l.MaxLines = mobText1(), unit.Sp(13), font.Medium, 1
								return l.Layout(gtx)
							}),
							layout.Rigid(func(gtx C) D {
								now := time.Now()
								rel := formatRelTime(n.mod, now)
								col := mobText2()
								if n.mod.Year() == now.Year() && n.mod.YearDay() == now.YearDay() {
									col = mobOrange
								}
								return layout.Inset{Top: 2}.Layout(gtx, func(gtx C) D {
									return a.text(gtx, rel, col, 11)
								})
							}),
						)
					})
				}),
			)
		})
	})
}
