package ui

import (
	"fmt"
	"image"
	"image/color"
	"io"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"gioui.org/io/clipboard"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"dot/internal/account"
	"dot/internal/canvas"
	"dot/internal/document"
	"dot/internal/ink"
	"dot/internal/marks"
	"dot/internal/plot"
	"dot/internal/profile"
	"dot/internal/settings"
	"dot/internal/stats"
)

var (
	gPalPalette  = iconGlyph(icons.ImagePalette)
	gPalBrush    = iconGlyph(icons.ImageBrush)
	gPalTemplate = iconGlyph(icons.ActionDashboard)
	gPalFolder   = iconGlyph(icons.FileFolder)
	gPalTag      = iconGlyph(icons.ActionLabel)
	gPalLive     = iconGlyph(icons.SocialGroupAdd)
	gPalChat     = iconGlyph(icons.SocialPeople)
	gPalCalc     = iconGlyph(icons.ActionSearch)
)

// swatchGlyph draws a small circular colour dot inside a palette row.
func swatchGlyph(bg, dot, border color.NRGBA) glyph {
	return func(gtx C, sz int, _ color.NRGBA) {
		r := image.Rectangle{Max: image.Pt(sz, sz)}
		paint.FillShape(gtx.Ops, bg, clip.Ellipse{Max: r.Max}.Op(gtx.Ops))
		if dot.A > 0 {
			m := sz / 3
			paint.FillShape(gtx.Ops, dot, clip.Ellipse{Min: image.Pt(m, m), Max: image.Pt(sz-m+1, sz-m+1)}.Op(gtx.Ops))
		}
		if border.A > 0 {
			paint.FillShape(gtx.Ops, border, clip.Stroke{Path: clip.Ellipse{Max: r.Max}.Path(gtx.Ops), Width: 1}.Op())
		}
	}
}

func nrgbaOf(a [4]uint8) color.NRGBA { return color.NRGBA{a[0], a[1], a[2], a[3]} }

// paletteExtras exposes themes, accents, tools, pen styles, shapes, paper
// styles/sizes/presets, templates, folders and #tags to Cmd/Ctrl+P search.
func (a *App) paletteExtras() []paletteItem {
	var items []paletteItem

	// 1. Themes & Appearance.
	curID := currentThemeName()
	for _, t := range themes {
		t := t
		kindLabel := "Theme · Dark"
		words := "theme appearance palette colour color look dark " + t.id
		if t.light {
			kindLabel = "Theme · Light"
			words = "theme appearance palette colour color look light " + t.id
		}
		if t.id == curID {
			kindLabel += " (Active)"
		}
		items = append(items, paletteItem{
			kind:  palTheme,
			label: t.name,
			where: kindLabel,
			words: words,
			icon:  swatchGlyph(t.p.surface, t.p.accent, t.p.border),
			run: func(a *App, _ C) {
				a.setTheme(t.id)
				a.notifyRaw("Theme: " + t.name)
			},
		})
	}
	for _, c := range accents {
		c := c
		name := "Theme default"
		col := currentTheme().p.accent
		if c.name != "" {
			name = strings.ToUpper(c.name[:1]) + c.name[1:]
			col = c.c
		}
		where := "Accent colour"
		if c.name == accentName {
			where += " (Active)"
		}
		items = append(items, paletteItem{
			kind:  palTheme,
			label: "Accent: " + name,
			where: where,
			words: "accent colour color tint highlight " + c.name,
			icon:  swatchGlyph(col, color.NRGBA{}, cBorder),
			run: func(a *App, _ C) {
				accentName = c.name
				applyThemeNamed(currentThemeName(), a.th)
				settings.Save(a.collectSettings())
				a.notifyRaw("Accent: " + name)
			},
		})
	}
	scaleLabels := []string{"Small", "Normal", "Large"}
	for i, pct := range uiSizes {
		i, pct := i, pct
		lbl := fmt.Sprintf("Interface size: %s (%d%%)", scaleLabels[i], pct)
		items = append(items, paletteItem{
			kind:  palTheme,
			label: lbl,
			where: "Appearance · Scale",
			words: "interface ui scale zoom text size percent",
			icon:  gPalPalette,
			run: func(a *App, _ C) {
				setUIScale(pct)
				settings.Save(a.collectSettings())
				a.notifyRaw(fmt.Sprintf("Interface size: %d%%", pct))
			},
		})
	}

	// Extra app & data commands without dedicated shortcuts.
	items = append(items,
		paletteItem{
			kind: palAction, label: "Back up all notebooks (.zip)", where: "Your data",
			words: "backup zip export archive save all", icon: gExport,
			run: func(a *App, _ C) { a.backUp() },
		},
		paletteItem{
			kind: palAction, label: "Check for updates", where: "dot!",
			words: "update version release upgrade github", icon: gSetup,
			run: func(a *App, _ C) {
				a.notify("Checking for updates…")
				a.checkUpdate(true)
			},
		},
		paletteItem{
			kind: palAction, label: "Take the tour", where: "Help",
			words: "tour guide tutorial intro walk through", icon: gRight,
			run: func(a *App, _ C) { a.startTour() },
		},
		paletteItem{
			kind: palAction, label: "Tool bar: Liquid", where: "Workspace",
			words: "toolbar dock liquid morph melt circle", icon: gSetup,
			run: func(a *App, _ C) {
				a.setDockStyle("liquid")
				a.notify("Tool bar: Liquid")
			},
		},
		paletteItem{
			kind: palAction, label: "Tool bar: Simple", where: "Workspace",
			words: "toolbar dock simple plain normal always open", icon: gSetup,
			run: func(a *App, _ C) {
				a.setDockStyle("simple")
				a.notify("Tool bar: Simple")
			},
		},
		paletteItem{
			kind: palAction, label: "Tool bar: Radial wheel", where: "Workspace",
			words: "toolbar dock radial wheel pie circle cursor", icon: gSetup,
			run: func(a *App, _ C) {
				a.setDockStyle("radial")
				a.notify("Tool bar: Radial wheel (right-click or T)")
			},
		},
		paletteItem{
			kind: palAction, label: "Edit bar buttons", where: "Tools",
			words: "customise customize order buttons edit pen tools", icon: gSetup,
			run: func(a *App, _ C) { a.openBarPanel() },
		},
		paletteItem{
			kind: palAction, label: "Toggle animations", where: "Appearance",
			words: "motion reduce animations transitions", icon: gPalPalette,
			run: func(a *App, _ C) {
				motionOff = !motionOff
				settings.Save(a.collectSettings())
				state := "On"
				if motionOff {
					state = "Off"
				}
				a.notifyRaw("Animations: " + state)
			},
		},
	)
	if !touchUI {
		items = append(items,
			paletteItem{
				kind: palAction, label: "Choose notebook folder…", where: "Library",
				words: "save directory folder path location", icon: gPalFolder,
				run: func(a *App, _ C) { a.chooseSaveFolder() },
			},
			paletteItem{
				kind: palAction, label: "Open save folder", where: "Library",
				words: "reveal finder explorer directory folder", icon: gPalFolder,
				run: func(a *App, _ C) { a.revealSaveFolder() },
			},
		)
	}
	if a.home {
		items = append(items,
			paletteItem{
				kind: palAction, label: "Keyboard shortcuts", where: "Help",
				words: "keys keybindings hotkeys help", icon: gRight,
				run: func(a *App, _ C) { a.openShortcuts() },
			},
			paletteItem{
				kind: palAction, label: "Join a live room", where: "Collaboration",
				words: "live room collaborate share code join", icon: gPalLive,
				run: func(a *App, gtx C) {
					a.leavePages()
					s := &a.liveUI
					if a.liveOn() {
						a.leaveHome()
						s.on = true
						return
					}
					s.dialog, s.err = true, ""
					s.code.SingleLine, s.code.Submit = true, true
					gtx.Execute(key.FocusCmd{Tag: &s.code})
				},
			},
			paletteItem{
				kind: palAction, label: "Sort notebooks by recent", where: "Home",
				words: "sort order newest recent modified", icon: gRight,
				run: func(a *App, _ C) { a.sortNotes(false) },
			},
			paletteItem{
				kind: palAction, label: "Sort notebooks A–Z", where: "Home",
				words: "sort order alphabetical name", icon: gRight,
				run: func(a *App, _ C) { a.sortNotes(true) },
			},
		)
	} else {
		items = append(items,
			paletteItem{
				kind: palAction, label: "Go to Home", where: "Navigation",
				words: "home library notebooks close back", icon: gHome,
				run: func(a *App, _ C) { a.goHome() },
			},
			paletteItem{
				kind: palAction, label: "Live room: Start or manage", where: "Collaboration",
				words: "live room share collaborate host guests", icon: gPalLive,
				run: func(a *App, gtx C) { a.toggleLive(gtx) },
			},
		)
		if a.liveOn() {
			items = append(items, paletteItem{
				kind: palAction, label: "Open live chat", where: "Collaboration",
				words: "live room chat messages talk", icon: gPalChat,
				run: func(a *App, gtx C) {
					if !a.liveUI.on {
						a.toggleLive(gtx)
					}
				},
			})
		}
	}

	// 2. Writing tools, pen styles, shapes, paper setup (notebook mode).
	if !a.home {
		for _, st := range ink.StyleOrder {
			st, name := st, ink.StyleNames[st]
			items = append(items, paletteItem{
				kind:  palTool,
				label: name + " pen",
				where: "Pen style",
				words: "pen nib ink write draw style " + strings.ToLower(name),
				icon:  gPalBrush,
				run: func(a *App, _ C) {
					a.arrowSel, a.cv.SelectBox = false, false
					a.cv.SetTool(canvas.Pen)
					a.cv.PenStyle = st
					a.notifyRaw(name + " pen")
				},
			})
		}
		for i, f := range a.cfg.PenFavs {
			i, f := i, f
			desc := "Highlighter"
			if !f.Highlighter {
				desc = ink.StyleNames[min(f.Style, len(ink.StyleNames)-1)]
			}
			col := nrgbaOf(f.Color)
			items = append(items, paletteItem{
				kind:  palTool,
				label: fmt.Sprintf("Favourite pen %d: %s", i+1, desc),
				where: fmt.Sprintf("%.1f pt", f.Width),
				words: "favorite favourite saved pen preset slot " + strings.ToLower(desc),
				key:   strconv.Itoa(i + 1),
				icon:  swatchGlyph(col, color.NRGBA{}, cBorder),
				run:   func(a *App, _ C) { a.useFav(i) },
			})
		}
		for _, k := range ink.Gallery {
			k := k
			name := ink.ShapeNames[k]
			items = append(items, paletteItem{
				kind:  palTool,
				label: "Shape: " + name,
				where: "Shapes",
				words: "shape draw geometry diagram " + strings.ToLower(name),
				icon:  gSetup,
				run: func(a *App, _ C) {
					a.arrowSel, a.cv.SelectBox = false, false
					a.cv.SetTool(canvas.Shape)
					a.cv.ShapeKind = k
					a.notifyRaw("Shape: " + name)
				},
			})
		}
		for _, ls := range lineStyles {
			ls := ls
			items = append(items, paletteItem{
				kind:  palTool,
				label: "Line style: " + ls.name,
				where: "Shape & line stroke",
				words: "stroke dash dot solid line border",
				icon:  gSetup,
				run: func(a *App, _ C) {
					if a.cv.Tool == canvas.Select && a.cv.HasSelection() {
						a.cv.SetSelectionLineStyle(ls.style)
					} else {
						a.cv.LineStyle = ls.style
						if a.shapeSel() {
							a.cv.SetSelectionLineStyle(ls.style)
						}
					}
					a.notifyRaw("Line style: " + ls.name)
				},
			})
		}
		items = append(items,
			paletteItem{
				kind: palTool, label: "Whole-stroke eraser", where: "Eraser mode",
				words: "eraser erase stroke whole mode", icon: gRight,
				run: func(a *App, _ C) {
					a.cv.EraserMode = canvas.EraseStroke
					a.cv.SetTool(canvas.Eraser)
					a.notify("Eraser: Whole strokes")
				},
			},
			paletteItem{
				kind: palTool, label: "Precise partial eraser", where: "Eraser mode",
				words: "eraser erase partial pixel touches mode", icon: gRight,
				run: func(a *App, _ C) {
					a.cv.EraserMode = canvas.ErasePartial
					a.cv.SetTool(canvas.Eraser)
					a.notify("Eraser: Only what it touches")
				},
			},
			paletteItem{
				kind: palTool, label: "Hand-drawn shapes", where: "Toggle sketch look",
				words: "sketch hand drawn wobble shape", icon: gPalBrush,
				run: func(a *App, _ C) {
					a.cv.Sketch = !a.cv.Sketch
					settings.Save(a.collectSettings())
					if a.cv.Sketch {
						a.notify("Hand-drawn shapes: On")
					} else {
						a.notify("Hand-drawn shapes: Off")
					}
				},
			},
			paletteItem{
				kind: palTool, label: "Unlimited whiteboard page", where: "Page setup",
				words: "infinite canvas endless whiteboard paper size", icon: gSetup,
				run: func(a *App, _ C) { a.makeUnlimited() },
			},
			paletteItem{
				kind: palTool, label: "Page orientation: Portrait", where: "Page setup",
				words: "vertical orientation rotate paper", icon: gSetup,
				run: func(a *App, _ C) {
					a.applyFormat(func(f *document.PageFormat) {
						if f.W > f.H && !f.Infinite {
							f.W, f.H = f.H, f.W
						}
					})
				},
			},
			paletteItem{
				kind: palTool, label: "Page orientation: Landscape", where: "Page setup",
				words: "horizontal wide orientation rotate paper", icon: gSetup,
				run: func(a *App, _ C) {
					a.applyFormat(func(f *document.PageFormat) {
						if f.W < f.H && !f.Infinite {
							f.W, f.H = f.H, f.W
						}
					})
				},
			},
		)
		for _, s := range document.Styles {
			s := s
			label := paperStyleTitle(s)
			items = append(items, paletteItem{
				kind:  palTool,
				label: "Paper: " + label,
				where: "Page ruling",
				words: "paper ruling background lines grid dots blank",
				icon:  gSetup,
				run: func(a *App, _ C) {
					a.setPaperStyle(s)
					a.notifyRaw("Paper: " + label)
				},
			})
		}
		for _, ps := range document.PaperSizes {
			ps := ps
			items = append(items, paletteItem{
				kind:  palTool,
				label: "Page size: " + ps.Name,
				where: "Page setup",
				words: "paper size format dimensions " + strings.ToLower(ps.Name),
				icon:  gSetup,
				run: func(a *App, _ C) {
					a.setSize(ps.W, ps.H)
					a.notifyRaw("Page size: " + ps.Name)
				},
			})
		}
		for _, pc := range paperPresets {
			pc := pc
			items = append(items, paletteItem{
				kind:  palTool,
				label: "Paper colour: " + pc.name,
				where: "Page setup",
				words: "paper background tint colour color",
				icon:  swatchGlyph(pc.c, color.NRGBA{}, cBorder),
				run: func(a *App, _ C) {
					a.setPaperColor(pc.c, true)
					a.notifyRaw("Paper colour: " + pc.name)
				},
			})
		}
		for _, ps := range presets {
			ps := ps
			items = append(items, paletteItem{
				kind:  palTool,
				label: "Page style: " + ps.name,
				where: "Apply paper preset",
				words: "preset colorful dark paper style design",
				icon:  swatchGlyph(ps.paper, color.NRGBA{}, cBorder),
				run:   func(a *App, _ C) { a.applyPreset(ps) },
			})
		}
	}

	// 3. New notebook from any template (Home or Notebook).
	for _, t := range newTemplates() {
		t := t
		items = append(items, paletteItem{
			kind:  palTemplate,
			label: "New: " + t.name,
			where: "Template · " + t.kind,
			words: "template create notebook page " + strings.ToLower(t.kind),
			icon:  gPalTemplate,
			run: func(a *App, _ C) {
				if a.doc.Dirty && !isEmpty(a.doc) {
					a.saveNow(a.savePath())
				}
				a.setDocument(t.build(), "")
				stats.Count("notebook.new")
				a.home = false
				a.notifyRaw("New " + t.name + " notebook")
			},
		})
	}

	// 4. Folders & #Tags across the library.
	root := filepath.Clean(a.cfg.Dir())
	seenDirs := map[string]bool{root: true}
	addDir := func(dir string) {
		dir = filepath.Clean(dir)
		if seenDirs[dir] || dir == "." || dir == "" {
			return
		}
		seenDirs[dir] = true
		rel, err := filepath.Rel(root, dir)
		if err != nil || strings.HasPrefix(rel, "..") {
			return
		}
		items = append(items, paletteItem{
			kind:  palLibrary,
			label: filepath.Base(dir),
			where: "Folder · " + rel,
			words: "folder directory collection open",
			icon:  gPalFolder,
			run: func(a *App, _ C) {
				if !a.home {
					a.goHome()
				}
				a.leavePages()
				a.openFolder(dir)
			},
		})
	}
	for _, f := range a.homeUI.folders {
		addDir(f.path)
	}
	for _, n := range a.paletteUI.notes {
		addDir(filepath.Dir(n.path))
	}

	tags := a.paletteTags()
	for _, tc := range tags {
		tc := tc
		sub := fmt.Sprintf("Tag · %d notebook", tc.n)
		if tc.n != 1 {
			sub += "s"
		}
		items = append(items, paletteItem{
			kind:  palLibrary,
			label: "#" + tc.tag,
			where: sub,
			words: "tag label filter " + strings.ToLower(tc.tag),
			icon:  swatchGlyph(tagHue(tc.tag), color.NRGBA{}, color.NRGBA{}),
			run: func(a *App, _ C) {
				if !a.home {
					a.goHome()
				}
				a.leavePages()
				a.homeUI.gallery = false
				a.homeUI.search.SetText("#" + tc.tag)
				a.homeUI.list.Position = layout.Position{}
			},
		})
	}

	// 5. Stickers & sticker packs (notebook mode).
	if !a.home {
		if !a.stickerUI.loaded {
			a.loadStickers()
		}
		for _, group := range [3][]*sticker{a.stickerUI.list, a.stickerUI.uml, a.stickerUI.sys} {
			for _, st := range group {
				st := st
				where := "Sticker"
				if st.section != "" {
					where = "Sticker · " + st.section
				} else if st.pack != "" {
					where = "Sticker · " + st.pack
				}
				items = append(items, paletteItem{
					kind:  palTool,
					label: "Insert sticker: " + st.name,
					where: where,
					words: "sticker insert stamp " + st.search,
					icon:  gPalTemplate,
					run: func(a *App, _ C) {
						a.cv.InsertItems(st.items)
						a.notifyRaw("Inserted " + st.name)
					},
				})
			}
		}
		if !touchUI {
			items = append(items, paletteItem{
				kind:  palAction,
				label: "Browse sticker packs…",
				where: "Stickers",
				words: "stickers packs download install library",
				icon:  gPalTemplate,
				run:   func(a *App, _ C) { a.openPackDialog() },
			})
		}
	}

	// 6. Current notebook actions (notebook mode).
	if !a.home && a.path != "" {
		pinLabel := "Pin current notebook"
		if marks.Of(a.path).Pinned {
			pinLabel = "Unpin current notebook"
		}
		items = append(items, paletteItem{
			kind:  palAction,
			label: pinLabel,
			where: "Current notebook",
			words: "pin unpin star favourite favorite notebook",
			icon:  gStar,
			run: func(a *App, _ C) {
				on := !marks.Of(a.path).Pinned
				a.marked(marks.Pin(a.path, on))
				if on {
					a.notify("Pinned notebook")
				} else {
					a.notify("Unpinned notebook")
				}
			},
		})
		if !touchUI {
			items = append(items, paletteItem{
				kind:  palAction,
				label: "Show current notebook in " + a.fileManagerName(),
				where: "Current notebook",
				words: "reveal finder explorer folder file path",
				icon:  gPalFolder,
				run:   func(a *App, _ C) { revealFile(a.path) },
			})
		}
	}

	// 7. Account & multi-account windows.
	if account.Available() {
		if s, ok := account.Current(); ok {
			items = append(items, paletteItem{
				kind:  palAction,
				label: "Sign out (" + displayName(s.User) + ")",
				where: "Account",
				words: "google account sign out log out logout",
				icon:  gRight,
				run:   func(a *App, _ C) { a.signOut() },
			})
		} else {
			items = append(items, paletteItem{
				kind:  palAction,
				label: "Sign in with Google",
				where: "Account",
				words: "google account sign in log in login sync",
				icon:  gRight,
				run:   func(a *App, _ C) { a.startSignIn() },
			})
		}
	}
	if !touchUI {
		me := profile.Name()
		for _, name := range profile.All() {
			if name == me {
				continue
			}
			name := name
			items = append(items, paletteItem{
				kind:  palAction,
				label: "Switch account window: " + profileLabel(name),
				where: "Accounts",
				words: "profile account window switch open",
				icon:  gWindow,
				run:   func(a *App, _ C) { a.openProfile(name, false) },
			})
		}
		items = append(items, paletteItem{
			kind:  palAction,
			label: "New window for another account",
			where: "Accounts",
			words: "profile account window new multi",
			icon:  gWindow,
			run:   func(a *App, _ C) { a.openProfile("", true) },
		})
	}

	return items
}

func paperStyleTitle(s document.Style) string {
	switch s {
	case document.StylePlain:
		return "Plain"
	case document.StyleRuled, document.StyleLined:
		return "Lined"
	case document.StyleGraph:
		return "Grid"
	case document.StyleDotted:
		return "Dots"
	default:
		name := string(s)
		if name == "" {
			return "Plain"
		}
		return strings.ToUpper(name[:1]) + name[1:]
	}
}

// paletteTags gathers library tags, falling back to paletteUI.notes when Home
// hasn't scanned yet (for example when launched straight into a notebook).
func (a *App) paletteTags() []tagCount {
	if len(a.homeUI.all) > 0 {
		return a.libraryTags()
	}
	counts := map[string]int{}
	for _, n := range a.paletteUI.notes {
		for _, t := range marks.Of(n.path).Tags {
			counts[t]++
		}
	}
	var out []tagCount
	for t, n := range counts {
		out = append(out, tagCount{t, n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].n != out[j].n {
			return out[i].n > out[j].n
		}
		return out[i].tag < out[j].tag
	})
	return out
}

// paletteDynamic generates live query-specific commands such as page jumps
// ("page 5", "5") and instant math/unit calculation ("2*sin(pi/6)", "10 km to mi").
func (a *App) paletteDynamic(q string) []paletteItem {
	var dyn []paletteItem
	if !a.home && len(a.doc.Pages) > 1 {
		if n, ok := parsePageJump(q, len(a.doc.Pages)); ok {
			total := len(a.doc.Pages)
			dyn = append(dyn, paletteItem{
				kind:  palDynamic,
				label: fmt.Sprintf("Go to page %d", n),
				where: fmt.Sprintf("Page %d of %d", n, total),
				icon:  gRight,
				run: func(a *App, _ C) {
					a.cv.ScrollToPage(n - 1)
				},
			})
		}
	}
	if expr, explicit := looksLikeCalc(q); expr != "" {
		if res, ok := plot.EvalLine(expr, nil); ok && (explicit || res.NonTrivial) {
			ans := res.Formatted
			dyn = append(dyn, paletteItem{
				kind:  palDynamic,
				label: "= " + ans,
				where: "Calculator · Copy result",
				icon:  gPalCalc,
				run: func(a *App, gtx C) {
					gtx.Execute(clipboard.WriteCmd{Type: "text/plain", Data: io.NopCloser(strings.NewReader(ans))})
					a.notifyRaw("Copied " + ans)
				},
			})
		}
	}
	return dyn
}

func parsePageJump(q string, total int) (int, bool) {
	s := strings.ToLower(strings.TrimSpace(q))
	for _, pre := range []string{"goto ", "go to ", "page ", "pg ", "p "} {
		if strings.HasPrefix(s, pre) {
			s = strings.TrimSpace(strings.TrimPrefix(s, pre))
			break
		}
	}
	if strings.HasPrefix(s, "p") && len(s) > 1 {
		rest := strings.TrimSpace(s[1:])
		if rest != "" && rest[0] >= '0' && rest[0] <= '9' {
			s = rest
		}
	}
	if s == "" {
		return 0, false
	}
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return 0, false
		}
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > total {
		return 0, false
	}
	return n, true
}

func looksLikeCalc(q string) (expr string, explicit bool) {
	s := strings.TrimSpace(q)
	if s == "" {
		return "", false
	}
	if strings.HasPrefix(s, "=") {
		s = strings.TrimSpace(s[1:])
		return s, s != ""
	}
	low := strings.ToLower(s)
	if strings.ContainsAny(s, "+*/^()") || strings.Contains(low, " to ") || strings.Contains(low, " in ") {
		return s, false
	}
	// Trigger on "-" only when there is a digit or math char next to it (not hyphenated words).
	if strings.Contains(s, "-") && strings.IndexFunc(s, unicode.IsDigit) >= 0 {
		return s, false
	}
	return "", false
}
