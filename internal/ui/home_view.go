package ui

import (
	"fmt"
	"image"
	"image/color"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"dot/internal/document"
)

// A calm, flat palette for Home.
var (
	homeBG      = color.NRGBA{0x14, 0x15, 0x19, 0xff}
	cardBG      = color.NRGBA{0x1c, 0x1d, 0x23, 0xff}
	cardHover   = color.NRGBA{0x21, 0x22, 0x29, 0xff}
	cardLine    = color.NRGBA{0x2a, 0x2b, 0x33, 0xff}
	cardLineHi  = color.NRGBA{0x4a, 0x4b, 0x58, 0xff}
	previewWell = color.NRGBA{0x17, 0x18, 0x1d, 0xff}
	danger      = color.NRGBA{0xe5, 0x48, 0x4d, 0xff}
)

func (a *App) homeView(gtx C) D {
	h := &a.homeUI
	h.list.Axis = layout.Vertical
	h.search.SingleLine = true
	h.renameEd.SingleLine, h.renameEd.Submit = true, true
	paint.Fill(gtx.Ops, homeBG)
	homeGlow(gtx)
	a.refreshHomeStats(time.Now())
	a.watchFolder(gtx)

	// The open folder's files; while searching, matches from every folder.
	query := strings.ToLower(strings.TrimSpace(h.search.Text()))
	shown := h.notes
	if query != "" {
		shown = nil
		for _, n := range h.all {
			if strings.Contains(strings.ToLower(n.name), query) {
				shown = append(shown, n)
			}
		}
	}
	if h.byName {
		sort.SliceStable(shown, func(i, j int) bool { return strings.ToLower(shown[i].name) < strings.ToLower(shown[j].name) })
	}

	padDp := unit.Dp(40)
	pad := gtx.Dp(padDp)

	head := []layout.Widget{a.homeHeader, a.homeToolbar, a.homeTemplates, a.homeSearch}
	total := len(head) + 2 // the files and folders, then room at the bottom
	if a.tourUI.on && a.tourUI.home {
		h.list.Position = layout.Position{} // the tour points at the top part
	}
	h.geo.pad = pad
	d := material.List(a.th, &h.list).Layout(gtx, total, func(gtx C, i int) D {
		in := layout.Inset{Left: padDp, Right: padDp}
		if i < len(head) {
			h.geo.itemW = gtx.Constraints.Max.X - 2*pad
			d := in.Layout(gtx, head[i])
			h.geo.itemH[i] = d.Size.Y
			return d
		}
		if i == len(head) {
			return in.Layout(gtx, func(gtx C) D { return a.homeBrowse(gtx, shown, query) })
		}
		return D{Size: image.Pt(0, gtx.Dp(48))}
	})
	if h.confirmDelete != nil {
		a.deleteDialog(gtx)
	}
	if a.showAccountIntro() {
		a.accountIntro(gtx)
	}
	return d
}

func (a *App) homeHeader(gtx C) D {
	return layout.Inset{Top: 30, Bottom: 26}.Layout(gtx, func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(a.homeBrandRow),
			layout.Rigid(a.homeGreeting),
		)
	})
}

func (a *App) homeBrandRow(gtx C) D {
	h := &a.homeUI
	brand := func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Right: 10}.Layout(gtx, func(gtx C) D { return logoMark(gtx, gtx.Dp(38)) })
			}),
			layout.Rigid(func(gtx C) D {
				return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						l := material.H5(a.th, "dot")
						l.Font.Weight, l.Color = font.Bold, cText
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx C) D {
						l := material.H5(a.th, "!")
						l.Font.Weight, l.Color = font.Bold, cAccent
						return l.Layout(gtx)
					}),
				)
			}),
		)
	}
	// The buttons, in order; the ones that don't apply are left out.
	var btns []layout.Widget
	if a.path != "" || !isEmpty(a.doc) {
		btns = append(btns, func(gtx C) D { return a.flatButton(gtx, &h.backBtn, gUndo, "Back to "+a.baseName(), false) })
	}
	if a.inSplit {
		btns = append(btns, func(gtx C) D { return a.flatButton(gtx, &a.closeSide, gClose, "Close this side", false) })
	}
	if rel, ok := newerRelease(); ok {
		btns = append(btns, func(gtx C) D {
			return a.gradientButton(gtx, &h.updateBtn, gExport, "Update to "+rel.Version, hueTeal, hueGreen)
		})
	}
	btns = append(btns,
		func(gtx C) D { return a.themeButton(gtx, &h.themeBtn) },
		func(gtx C) D {
			news := h.news.Badges + h.news.Levels + h.news.Recaps
			return a.withBubble(gtx, news, func(gtx C) D {
				return a.gradientButton(gtx, &h.statsBtn, gAnalytics, "Analytics", hueViolet, huePink)
			})
		},
		func(gtx C) D { return a.flatButton(gtx, &h.boardBtn, gTrophy, "Leaderboard", false) },
		func(gtx C) D { return a.flatButton(gtx, &h.githubBtn, githubGlyph, "GitHub", false) },
		a.accountButton,
	)
	// One row if everything fits, else the brand on its own line and the
	// buttons wrapping below it (never squeezed).
	if fitsInRow(gtx, gtx.Dp(10), append([]layout.Widget{brand, func(gtx C) D { return D{Size: image.Pt(gtx.Dp(14), 0)} }}, btns...)...) {
		ch := []layout.FlexChild{
			layout.Rigid(brand),
			layout.Flexed(1, func(gtx C) D { return D{Size: image.Pt(gtx.Constraints.Min.X, 0)} }),
		}
		for i, b := range btns {
			left := unit.Dp(10)
			if i == 0 {
				left = 0
			}
			b := b
			ch = append(ch, layout.Rigid(func(gtx C) D { return layout.Inset{Left: left}.Layout(gtx, b) }))
		}
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, ch...)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(brand),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Top: 14}.Layout(gtx, func(gtx C) D { return flowGap(gtx, 10, btns...) })
		}),
	)
}

// homeToolbar: create/open actions on the left, folder and sorting on the right.
func (a *App) homeToolbar(gtx C) D {
	h := &a.homeUI
	space := func(dp unit.Dp) layout.FlexChild {
		return layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(dp), 0)} })
	}
	// Narrow (a split view's side): keep the main actions, drop the extras.
	narrow := gtx.Constraints.Max.X < gtx.Dp(860)
	g := &h.geo
	g.narrow, g.barW = narrow, gtx.Constraints.Max.X
	// size records how big w was drawn (the tour points at it).
	size := func(p *image.Point, w layout.Widget) layout.Widget {
		return func(gtx C) D { d := w(gtx); *p = d.Size; return d }
	}
	only := func(show bool, c layout.FlexChild) layout.FlexChild {
		if show {
			return c
		}
		return layout.Rigid(func(gtx C) D { return D{} })
	}
	bar := func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(size(&g.newSz, func(gtx C) D { return a.flatButton(gtx, &h.newBtn, gAdd, "New notebook", true) })),
			only(!narrow, space(8)),
			only(!narrow, layout.Rigid(size(&g.fmtSz, a.formatSwitch))),
			space(16),
			layout.Rigid(size(&g.pdfSz, func(gtx C) D { return a.flatButton(gtx, &h.pdfBtn, gPDF, "Annotate PDF", false) })),
			space(8),
			layout.Rigid(size(&g.openSz, func(gtx C) D {
				return a.flatButton(gtx, &h.openBtn, iconGlyph(iconsFolder), "Open…", false)
			})),
			layout.Flexed(1, func(gtx C) D { return D{Size: image.Pt(gtx.Constraints.Min.X, 0)} }),
			only(!narrow, layout.Rigid(func(gtx C) D {
				n := "notebooks"
				if len(h.notes) == 1 {
					n = "notebook"
				}
				return layout.Inset{Right: 8}.Layout(gtx, func(gtx C) D {
					return a.text(gtx, fmt.Sprintf("%d %s in", len(h.notes), n), cMuted, 13)
				})
			})),
			layout.Rigid(size(&g.folderSz, a.folderButton)),
			space(14),
			layout.Rigid(size(&g.sortSz, func(gtx C) D {
				return segmented(gtx, a, []segment{{&h.sortRecent, "Recent", !h.byName}, {&h.sortName, "A–Z", h.byName}})
			})),
		)
	}
	// Keyboard shortcuts, under the sort switch.
	keys := func(gtx C) D {
		return layout.Flex{}.Layout(gtx,
			layout.Flexed(1, func(gtx C) D { return D{Size: image.Pt(gtx.Constraints.Min.X, 0)} }),
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Top: 8}.Layout(gtx, size(&g.keysSz, func(gtx C) D {
					return a.flatButton(gtx, &h.keysBtn, gKeyboard, "Keyboard shortcuts", false)
				}))
			}),
		)
	}
	// Too narrow even for that: wrap into rows instead of squeezing (the
	// tour, which points at the one-row layout, waits for a wider window).
	count := func(gtx C) D {
		n := "notebooks"
		if len(h.notes) == 1 {
			n = "notebook"
		}
		return layout.Inset{Top: 8}.Layout(gtx, func(gtx C) D {
			return a.text(gtx, fmt.Sprintf("%d %s in", len(h.notes), n), cMuted, 13)
		})
	}
	sort := func(gtx C) D {
		return segmented(gtx, a, []segment{{&h.sortRecent, "Recent", !h.byName}, {&h.sortName, "A–Z", h.byName}})
	}
	newBtn := func(gtx C) D { return a.flatButton(gtx, &h.newBtn, gAdd, "New notebook", true) }
	pdfBtn := func(gtx C) D { return a.flatButton(gtx, &h.pdfBtn, gPDF, "Annotate PDF", false) }
	openBtn := func(gtx C) D { return a.flatButton(gtx, &h.openBtn, iconGlyph(iconsFolder), "Open…", false) }
	keysBtn := func(gtx C) D { return a.flatButton(gtx, &h.keysBtn, gKeyboard, "Keyboard shortcuts", false) }
	row := []layout.Widget{newBtn, pdfBtn, openBtn, a.folderButton, sort}
	if !narrow {
		row = append(row, a.formatSwitch, count)
	}
	g.wrapped = !fitsInRow(gtx, gtx.Dp(14), row...)
	if g.wrapped {
		return layout.Inset{Bottom: 20}.Layout(gtx, func(gtx C) D {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx C) D { return flowGap(gtx, 10, newBtn, pdfBtn, openBtn) }),
				layout.Rigid(func(gtx C) D { return flowGap(gtx, 10, a.folderButton, sort, keysBtn) }),
			)
		})
	}
	return layout.Inset{Bottom: 20}.Layout(gtx, func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, layout.Rigid(func(gtx C) D {
			d := bar(gtx)
			g.barH = d.Size.Y
			return d
		}), layout.Rigid(keys))
	})
}

// folderButton shows the notebook folder Home lists (and new notebooks
// save to); clicking it picks another.
func (a *App) folderButton(gtx C) D {
	h := &a.homeUI
	dir := filepath.Clean(a.cfg.Dir())
	label := shortPath(dir)
	if len([]rune(label)) > 28 { // long: the folder's name, full path in the tooltip
		label = "…/" + filepath.Base(dir)
	}
	dims := a.flatButton(gtx, &h.folderBtn, iconGlyph(iconsFolder), label, false)
	if h.folderBtn.Hovered() {
		a.tooltip(gtx, shortPath(dir)+" · click to choose another folder", image.Pt(dims.Size.X/2, dims.Size.Y+gtx.Dp(4)))
	}
	return dims
}

type segment struct {
	c     *widget.Clickable
	label string
	on    bool
}

// segmented is a small two-or-more-way switch.
func segmented(gtx C, a *App, segs []segment) D {
	m := op.Record(gtx.Ops)
	dims := layout.UniformInset(3).Layout(gtx, func(gtx C) D {
		var ch []layout.FlexChild
		for _, s := range segs {
			s := s
			ch = append(ch, layout.Rigid(func(gtx C) D {
				return s.c.Layout(gtx, func(gtx C) D {
					m := op.Record(gtx.Ops)
					dims := layout.Inset{Top: 5, Bottom: 5, Left: 11, Right: 11}.Layout(gtx, func(gtx C) D {
						col := cMuted
						if s.on {
							col = cText
						}
						return a.text(gtx, s.label, col, 13)
					})
					call := m.Stop()
					if s.on {
						paint.FillShape(gtx.Ops, cBorder, clip.UniformRRect(image.Rectangle{Max: dims.Size}, gtx.Dp(6)).Op(gtx.Ops))
					}
					call.Add(gtx.Ops)
					return dims
				})
			}))
		}
		return layout.Flex{}.Layout(gtx, ch...)
	})
	call := m.Stop()
	paint.FillShape(gtx.Ops, cardBG, clip.UniformRRect(image.Rectangle{Max: dims.Size}, gtx.Dp(8)).Op(gtx.Ops))
	call.Add(gtx.Ops)
	return dims
}

// formatSwitch picks the file type for new notebooks.
func (a *App) formatSwitch(gtx C) D {
	h := &a.homeUI
	dott := a.cfg.NewFormat != "xopp"
	return segmented(gtx, a, []segment{{&h.fmtInk, ".dott", dott}, {&h.fmtXopp, ".xopp", !dott}})
}

func (a *App) homeEmpty(gtx C, query string) D {
	msg, sub := "No notebooks yet", "Click New notebook, or pick a template above, to start writing."
	if query != "" {
		msg, sub = "Nothing matches “"+query+"”", "Try a different name."
	}
	return layout.Inset{Top: 40}.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				// A soft, coloured notebook mark.
				sz := gtx.Dp(72)
				r := image.Rectangle{Max: image.Pt(sz, sz)}
				paint.FillShape(gtx.Ops, withAlpha(hueViolet, 0x22), clip.Ellipse(r.Inset(-gtx.Dp(8))).Op(gtx.Ops))
				gradient(gtx, r, hueViolet, huePink, clip.Ellipse(r).Op(gtx.Ops))
				isz := gtx.Dp(34)
				t := offset(gtx, (sz-isz)/2, (sz-isz)/2)
				g := gSetup
				if query != "" {
					g = gSearch
				}
				g(gtx, isz, cWhite)
				t.Pop()
				return layout.Inset{Bottom: 18}.Layout(gtx, func(gtx C) D { return D{Size: r.Max} })
			}),
			layout.Rigid(func(gtx C) D {
				l := material.Body1(a.th, msg)
				l.Font.Weight, l.Color, l.TextSize, l.Alignment = font.SemiBold, cText, unit.Sp(17), text.Middle
				return l.Layout(gtx)
			}),
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Top: 6}.Layout(gtx, func(gtx C) D {
					l := material.Body2(a.th, sub)
					l.Color, l.TextSize, l.Alignment = cMuted, unit.Sp(13), text.Middle
					return l.Layout(gtx)
				})
			}),
		)
	})
}

func greeting() string {
	switch h := time.Now().Hour(); {
	case h < 5:
		return "Working late"
	case h < 12:
		return "Good morning"
	case h < 17:
		return "Good afternoon"
	}
	return "Good evening"
}

// homeSearch centres the search box above the notebook grid.
func (a *App) homeSearch(gtx C) D {
	return layout.Inset{Bottom: 28}.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Center.Layout(gtx, func(gtx C) D {
			d := a.searchBox(gtx)
			a.homeUI.geo.searchSz = d.Size
			return d
		})
	})
}

func (a *App) searchBox(gtx C) D {
	w := min(gtx.Dp(420), gtx.Constraints.Max.X)
	gtx.Constraints.Min.X, gtx.Constraints.Max.X = w, w
	m := op.Record(gtx.Ops)
	dims := layout.Inset{Top: 9, Bottom: 9, Left: 14, Right: 14}.Layout(gtx, func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				sz := gtx.Dp(16)
				gSearch(gtx, sz, cMuted)
				return D{Size: image.Pt(sz, sz)}
			}),
			layout.Flexed(1, func(gtx C) D {
				return layout.Inset{Left: 10}.Layout(gtx, func(gtx C) D {
					ed := material.Editor(a.th, &a.homeUI.search, "Search")
					ed.Color, ed.HintColor, ed.TextSize = cText, cMuted, unit.Sp(14)
					return ed.Layout(gtx)
				})
			}),
		)
	})
	call := m.Stop()
	r := image.Rectangle{Max: dims.Size}
	paint.FillShape(gtx.Ops, cardBG, clip.UniformRRect(r, gtx.Dp(8)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, cardLine, clip.Stroke{Path: clip.UniformRRect(r, gtx.Dp(8)).Path(gtx.Ops), Width: 1}.Op())
	call.Add(gtx.Ops)
	if h := &a.homeUI; h.searchFocus {
		gtx.Execute(key.FocusCmd{Tag: &h.search})
		h.search.SetCaret(h.search.Len(), 0) // select the old query so typing replaces it
		h.searchFocus = false
	}
	return dims
}

// flatButton: solid accent for the main action, quiet outline otherwise.
func (a *App) flatButton(gtx C, c *widget.Clickable, g glyph, label string, primary bool) D {
	return c.Layout(gtx, func(gtx C) D {
		m := op.Record(gtx.Ops)
		dims := layout.Inset{Top: 8, Bottom: 8, Left: 12, Right: 14}.Layout(gtx, func(gtx C) D {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					sz := gtx.Dp(16)
					col := cMuted
					if primary {
						col = cWhite
					}
					g(gtx, sz, col)
					return D{Size: image.Pt(sz, sz)}
				}),
				layout.Rigid(func(gtx C) D {
					col := cText
					if primary {
						col = cWhite
					}
					return layout.Inset{Left: 8}.Layout(gtx, func(gtx C) D { return a.text(gtx, label, col, 13.5) })
				}),
			)
		})
		call := m.Stop()
		r := image.Rectangle{Max: dims.Size}
		rad := gtx.Dp(8)
		if primary {
			bg := cAccent
			if c.Hovered() {
				bg = color.NRGBA{0x9b, 0x80, 0xff, 0xff}
			}
			paint.FillShape(gtx.Ops, bg, clip.UniformRRect(r, rad).Op(gtx.Ops))
		} else {
			bg := cardBG
			if c.Hovered() {
				bg = cardHover
			}
			paint.FillShape(gtx.Ops, bg, clip.UniformRRect(r, rad).Op(gtx.Ops))
			paint.FillShape(gtx.Ops, cardLine, clip.Stroke{Path: clip.UniformRRect(r, rad).Path(gtx.Ops), Width: 1}.Op())
		}
		call.Add(gtx.Ops)
		return dims
	})
}

// homeButton is kept for other callers; same look as flatButton.
func (a *App) homeButton(gtx C, c *widget.Clickable, g glyph, label string, accent bool) D {
	return a.flatButton(gtx, c, g, label, accent)
}

// thumbHeight keeps cards roughly page-shaped.
func thumbHeight(w int) int { return w * 5 / 4 }

func (a *App) noteCard(gtx C, n *noteInfo, w int) D {
	h := &a.homeUI
	th := thumbHeight(w)
	total := th + gtx.Dp(58)
	renaming := h.renaming == n
	hover := n.click.Hovered() || n.renameBtn.Hovered() || n.deleteBtn.Hovered()

	body := func(gtx C) D {
		r := image.Rect(0, 0, w, total)
		rad := gtx.Dp(12)
		bg, line := cardBG, cardLine
		if hover || renaming {
			bg, line = cardHover, cardLineHi
		}
		if n.path == a.path {
			line = cAccent
		}
		paint.FillShape(gtx.Ops, bg, clip.UniformRRect(r, rad).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, line, clip.Stroke{Path: clip.UniformRRect(r, rad).Path(gtx.Ops), Width: 1}.Op())

		well := image.Rect(gtx.Dp(8), gtx.Dp(8), w-gtx.Dp(8), th)
		paint.FillShape(gtx.Ops, previewWell, clip.UniformRRect(well, gtx.Dp(8)).Op(gtx.Ops))
		inner := well.Inset(gtx.Dp(12))
		if n.thumbSize.X > 0 {
			s := min(float32(inner.Dx())/float32(n.thumbSize.X), float32(inner.Dy())/float32(n.thumbSize.Y))
			pw, ph := int(float32(n.thumbSize.X)*s), int(float32(n.thumbSize.Y)*s)
			pos := image.Pt(inner.Min.X+(inner.Dx()-pw)/2, inner.Min.Y+(inner.Dy()-ph)/2)
			pr := image.Rectangle{Min: pos, Max: pos.Add(image.Pt(pw, ph))}
			paint.FillShape(gtx.Ops, color.NRGBA{0, 0, 0, 0x50}, clip.UniformRRect(pr.Add(image.Pt(0, gtx.Dp(2))), gtx.Dp(2)).Op(gtx.Ops))
			cl := clip.UniformRRect(pr, gtx.Dp(2)).Push(gtx.Ops)
			t := op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(s, s)).Offset(f32.Pt(float32(pos.X), float32(pos.Y)))).Push(gtx.Ops)
			n.thumb.Filter = paint.FilterLinear
			n.thumb.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			t.Pop()
			cl.Pop()
		} else {
			pw := inner.Dx() * 3 / 4
			ph := min(pw*141/100, inner.Dy())
			pos := image.Pt(inner.Min.X+(inner.Dx()-pw)/2, inner.Min.Y+(inner.Dy()-ph)/2)
			paint.FillShape(gtx.Ops, cardLine, clip.UniformRRect(image.Rectangle{Min: pos, Max: pos.Add(image.Pt(pw, ph))}, gtx.Dp(2)).Op(gtx.Ops))
		}
		if renaming {
			return D{Size: r.Max} // the name field is laid out on top
		}
		t := op.Offset(image.Pt(gtx.Dp(12), th+gtx.Dp(10))).Push(gtx.Ops)
		tg := gtx
		tg.Constraints.Min = image.Point{}
		tg.Constraints.Max.X = w - gtx.Dp(24)
		layout.Flex{Axis: layout.Vertical}.Layout(tg,
			layout.Rigid(func(gtx C) D {
				l := material.Body2(a.th, n.name)
				l.Font.Weight, l.Color, l.MaxLines, l.TextSize = font.SemiBold, cText, 1, unit.Sp(14)
				return l.Layout(gtx)
			}),
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Top: 3}.Layout(gtx, func(gtx C) D {
					l := material.Body2(a.th, noteMeta(n))
					l.Color, l.TextSize, l.MaxLines = cMuted, unit.Sp(12), 1
					return l.Layout(gtx)
				})
			}),
		)
		t.Pop()
		return D{Size: r.Max}
	}

	var dims D
	if renaming {
		dims = body(gtx)
		a.renameField(gtx, w, th)
	} else {
		dims = n.click.Layout(gtx, body)
	}
	// Rename / delete appear on hover, laid out as siblings above the card
	// so their clicks don't open the notebook.
	if hover && !renaming {
		x := w - gtx.Dp(8) - 2*gtx.Dp(30) - gtx.Dp(6)
		t := op.Offset(image.Pt(x, gtx.Dp(14))).Push(gtx.Ops)
		a.cardAction(gtx, &n.renameBtn, gRename, "Rename", false)
		t.Pop()
		t = op.Offset(image.Pt(x+gtx.Dp(36), gtx.Dp(14))).Push(gtx.Ops)
		a.cardAction(gtx, &n.deleteBtn, gDelete, "Move to Trash", true)
		t.Pop()
	}
	return dims
}

func noteMeta(n *noteInfo) string {
	kind := "Xournal++"
	switch {
	case strings.EqualFold(filepath.Ext(n.path), ".pdf"):
		kind = "PDF"
	case n.pdf:
		kind = "PDF notes"
	case document.IsDott(n.path):
		kind = "dot!"
	}
	meta := kind + " · " + ago(n.mod)
	if n.pages > 1 {
		meta += fmt.Sprintf(" · %d pages", n.pages)
	}
	return meta
}

// cardAction is a small round icon button shown over a card.
func (a *App) cardAction(gtx C, c *widget.Clickable, g glyph, tip string, destructive bool) D {
	return c.Layout(gtx, func(gtx C) D {
		sz := gtx.Dp(30)
		r := image.Rectangle{Max: image.Pt(sz, sz)}
		bg := color.NRGBA{0x0d, 0x0e, 0x12, 0xd8}
		col := darkPalette.text // over the preview, dark in both themes
		if c.Hovered() {
			bg = cBorder
			if destructive {
				bg, col = danger, cWhite
			}
		}
		paint.FillShape(gtx.Ops, bg, clip.Ellipse(r).Op(gtx.Ops))
		isz := gtx.Dp(16)
		t := op.Offset(image.Pt((sz-isz)/2, (sz-isz)/2)).Push(gtx.Ops)
		g(gtx, isz, col)
		t.Pop()
		if c.Hovered() {
			a.tooltip(gtx, tip, image.Pt(sz/2, sz+gtx.Dp(4)))
		}
		return D{Size: r.Max}
	})
}

// renameField edits a card's name in place. Enter saves, Esc cancels.
func (a *App) renameField(gtx C, w, th int) {
	h := &a.homeUI
	t := op.Offset(image.Pt(gtx.Dp(8), th+gtx.Dp(8))).Push(gtx.Ops)
	defer t.Pop()
	gtx.Constraints.Min = image.Point{}
	gtx.Constraints.Max.X = w - gtx.Dp(16)
	m := op.Record(gtx.Ops)
	dims := layout.Inset{Top: 7, Bottom: 7, Left: 8, Right: 8}.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		ed := material.Editor(a.th, &h.renameEd, "Name")
		ed.Color, ed.HintColor, ed.TextSize = cText, cMuted, unit.Sp(14)
		ed.SelectionColor = color.NRGBA{cAccent.R, cAccent.G, cAccent.B, 0x70}
		return ed.Layout(gtx)
	})
	call := m.Stop()
	r := image.Rectangle{Max: dims.Size}
	paint.FillShape(gtx.Ops, previewWell, clip.UniformRRect(r, gtx.Dp(6)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, cAccent, clip.Stroke{Path: clip.UniformRRect(r, gtx.Dp(6)).Path(gtx.Ops), Width: 1.5}.Op())
	call.Add(gtx.Ops)
	if h.renameFocus {
		gtx.Execute(key.FocusCmd{Tag: &h.renameEd})
		h.renameFocus = false
	}
}

// deleteDialog asks before moving a notebook to the Trash.
func (a *App) deleteDialog(gtx C) {
	h := &a.homeUI
	n := h.confirmDelete
	h.dimmer.Layout(gtx, func(gtx C) D {
		paint.FillShape(gtx.Ops, color.NRGBA{0, 0, 0, 0x90}, clip.Rect{Max: gtx.Constraints.Max}.Op())
		return D{Size: gtx.Constraints.Max}
	})
	at(gtx, layout.Center, layout.Inset{}, func(gtx C) D {
		gtx.Constraints.Max.X = gtx.Dp(400)
		return card(gtx, func(gtx C) D {
			return layout.Inset{Top: 4, Bottom: 2, Left: 6, Right: 6}.Layout(gtx, func(gtx C) D {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						l := material.Body1(a.th, "Move “"+n.name+"” to the Trash?")
						l.Font.Weight, l.Color = font.SemiBold, cText
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx C) D {
						return layout.Inset{Top: 6, Bottom: 18}.Layout(gtx, func(gtx C) D {
							return a.text(gtx, "You can put it back from the Trash later.", cMuted, 13)
						})
					}),
					layout.Rigid(func(gtx C) D {
						return layout.Flex{}.Layout(gtx,
							layout.Flexed(1, func(gtx C) D { return D{Size: image.Pt(gtx.Constraints.Min.X, 0)} }),
							layout.Rigid(func(gtx C) D { return a.flatButton(gtx, &h.confirmNo, gClose, "Cancel", false) }),
							layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(8), 0)} }),
							layout.Rigid(func(gtx C) D { return a.dangerButton(gtx, &h.confirmYes, "Move to Trash") }),
						)
					}),
				)
			})
		})
	})
}

func (a *App) dangerButton(gtx C, c *widget.Clickable, label string) D {
	return c.Layout(gtx, func(gtx C) D {
		m := op.Record(gtx.Ops)
		dims := layout.Inset{Top: 8, Bottom: 8, Left: 14, Right: 14}.Layout(gtx, func(gtx C) D {
			return a.text(gtx, label, cWhite, 13.5)
		})
		call := m.Stop()
		bg := danger
		if c.Hovered() {
			bg = color.NRGBA{0xf0, 0x5a, 0x5f, 0xff}
		}
		paint.FillShape(gtx.Ops, bg, clip.UniformRRect(image.Rectangle{Max: dims.Size}, gtx.Dp(8)).Op(gtx.Ops))
		call.Add(gtx.Ops)
		return dims
	})
}
