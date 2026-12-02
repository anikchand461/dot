package ui

import (
	"fmt"
	"image"
	"path/filepath"
	"runtime"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
)

// Home's lower part: the folders in the open one on the left, in a
// narrow column, and its notebooks and PDFs on the right. Clicking a
// folder opens it; Back, or a step of the path, goes up again.

var gFolder = iconGlyph(icons.FileFolder)

// crumb is one step of the path from the notebook folder to the open one.
type crumb struct{ name, path string }

func (a *App) homeCrumbs() []crumb {
	root := filepath.Clean(a.cfg.Dir())
	cur := a.homeDir()
	out := []crumb{{filepath.Base(root), root}}
	if rel, err := filepath.Rel(root, cur); err == nil && rel != "." {
		p := root
		for _, part := range strings.Split(rel, string(filepath.Separator)) {
			p = filepath.Join(p, part)
			out = append(out, crumb{part, p})
		}
	}
	return out
}

// folderClicks opens folders, goes back, and follows the path.
func (a *App) folderClicks(gtx C) {
	h := &a.homeUI
	for _, f := range h.folders {
		if f.click.Clicked(gtx) {
			a.openFolder(f.path)
			return
		}
	}
	if h.upBtn.Clicked(gtx) {
		a.openFolder(filepath.Dir(a.homeDir()))
		return
	}
	crumbs := a.homeCrumbs()
	for i := range h.crumbs {
		if h.crumbs[i].Clicked(gtx) && i < len(crumbs)-1 {
			a.openFolder(crumbs[i].path)
			return
		}
	}
}

// homeBrowse lays out the files and the folders.
func (a *App) homeBrowse(gtx C, shown []*noteInfo, query string) D {
	gap := gtx.Dp(28)
	if gtx.Constraints.Max.X < gtx.Dp(900) { // narrow: folders above the files
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Bottom: 22}.Layout(gtx, func(gtx C) D { return a.homeFolders(gtx) })
			}),
			layout.Rigid(func(gtx C) D { return a.homeFiles(gtx, shown, query) }),
		)
	}
	side := max(gtx.Dp(170), min(gtx.Dp(210), gtx.Constraints.Max.X/6)) // the folders: a narrow column
	files := gtx.Constraints.Max.X - gap - side
	return layout.Flex{}.Layout(gtx,
		layout.Rigid(func(gtx C) D {
			gtx.Constraints.Min.X, gtx.Constraints.Max.X = side, side
			return a.homeFolders(gtx)
		}),
		layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gap, 0)} }),
		layout.Rigid(func(gtx C) D {
			gtx.Constraints.Min.X, gtx.Constraints.Max.X = files, files
			return a.homeFiles(gtx, shown, query)
		}),
	)
}

// homeFiles: where we are (Back and the path), then the notebooks and
// PDFs as cards.
func (a *App) homeFiles(gtx C, shown []*noteInfo, query string) D {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Bottom: 16}.Layout(gtx, func(gtx C) D {
				if query != "" {
					return a.sectionTitle(gtx, fmt.Sprintf("Results for “%s” in all folders", query), hueViolet, huePink)
				}
				return a.homePath(gtx)
			})
		}),
		layout.Rigid(func(gtx C) D {
			if len(shown) == 0 {
				return a.homeEmpty(gtx, query)
			}
			minW, gap := gtx.Dp(180), gtx.Dp(18)
			avail := gtx.Constraints.Max.X
			cols := max(1, (avail+gap)/(minW+gap))
			cardW := min((avail-(cols-1)*gap)/cols, gtx.Dp(250))
			var rows []layout.FlexChild
			for r := 0; r*cols < len(shown); r++ {
				var ch []layout.FlexChild
				for c := 0; c < cols && r*cols+c < len(shown); c++ {
					n := shown[r*cols+c]
					if c > 0 {
						ch = append(ch, layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gap, 0)} }))
					}
					ch = append(ch, layout.Rigid(func(gtx C) D { return a.noteCard(gtx, n, cardW) }))
				}
				rows = append(rows, layout.Rigid(func(gtx C) D {
					return layout.Inset{Bottom: 20}.Layout(gtx, func(gtx C) D { return layout.Flex{}.Layout(gtx, ch...) })
				}))
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
		}),
	)
}

// homePath: Back (inside a folder), then the path, each step clickable.
func (a *App) homePath(gtx C) D {
	h := &a.homeUI
	crumbs := a.homeCrumbs()
	if len(h.crumbs) < len(crumbs) {
		h.crumbs = make([]widget.Clickable, len(crumbs)+4)
	}
	ch := []layout.FlexChild{}
	if len(crumbs) > 1 {
		ch = append(ch, layout.Rigid(func(gtx C) D {
			return layout.Inset{Right: 12}.Layout(gtx, func(gtx C) D { return a.flatButton(gtx, &h.upBtn, gLeft, "Back", false) })
		}))
	}
	ch = append(ch, layout.Rigid(func(gtx C) D {
		r := image.Rectangle{Max: image.Pt(gtx.Dp(4), gtx.Dp(16))}
		gradient(gtx, r, hueViolet, huePink, clip.UniformRRect(r, gtx.Dp(2)).Op(gtx.Ops))
		return layout.Inset{Right: 9}.Layout(gtx, func(gtx C) D { return D{Size: r.Max} })
	}))
	for i, c := range crumbs {
		last := i == len(crumbs)-1
		if i > 0 {
			ch = append(ch, layout.Rigid(func(gtx C) D {
				return layout.Inset{Left: 6, Right: 6}.Layout(gtx, func(gtx C) D { return a.text(gtx, "›", cMuted, 15) })
			}))
		}
		ch = append(ch, layout.Rigid(func(gtx C) D {
			label := func(gtx C) D {
				l := material.Body2(a.th, c.name)
				l.TextSize, l.Font.Weight, l.MaxLines = unit.Sp(14), font.SemiBold, 1
				l.Color = cText
				if !last {
					l.Color, l.Font.Weight = cMuted, font.Normal
					if h.crumbs[i].Hovered() {
						l.Color = cAccent
					}
				}
				return l.Layout(gtx)
			}
			if last {
				return label(gtx)
			}
			return h.crumbs[i].Layout(gtx, label)
		}))
	}
	ch = append(ch, layout.Rigid(func(gtx C) D {
		n := len(h.notes)
		return layout.Inset{Left: 12}.Layout(gtx, func(gtx C) D {
			return a.text(gtx, fmt.Sprintf("%d %s", n, plural2(n, "file", "files")), cMuted, 12.5)
		})
	}))
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, ch...)
}

// homeFolders: the folders in the open one, as a list of rows.
func (a *App) homeFolders(gtx C) D {
	h := &a.homeUI
	rows := []layout.FlexChild{layout.Rigid(func(gtx C) D {
		return layout.Inset{Bottom: 16}.Layout(gtx, func(gtx C) D {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx C) D { return a.sectionTitle(gtx, "Folders", hueOrange, hueYellow) }),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Left: 10}.Layout(gtx, func(gtx C) D {
						return a.text(gtx, fmt.Sprint(len(h.folders)), cMuted, 12.5)
					})
				}),
			)
		})
	})}
	if len(h.folders) == 0 {
		rows = append(rows, layout.Rigid(func(gtx C) D {
			return panel(gtx, gtx.Constraints.Max.X, func(gtx C) D {
				return a.text(gtx, "No folders here. Make folders in "+a.fileManagerName()+" to group notebooks; they show up here.", cMuted, 12)
			})
		}))
	}
	for _, f := range h.folders {
		rows = append(rows, layout.Rigid(func(gtx C) D {
			return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx C) D { return a.folderRow(gtx, f) })
		}))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
}

func (a *App) folderRow(gtx C, f *folderInfo) D {
	return f.click.Layout(gtx, func(gtx C) D {
		w := gtx.Constraints.Max.X
		m := recordWidget(gtx, func(gtx C) D {
			return layout.UniformInset(9).Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min.X = w - gtx.Dp(18)
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						sz := gtx.Dp(32)
						r := image.Rectangle{Max: image.Pt(sz, sz)}
						gradient(gtx, r, withAlpha(hueOrange, 0xd0), withAlpha(hueYellow, 0xd0), clip.UniformRRect(r, gtx.Dp(9)).Op(gtx.Ops))
						isz := gtx.Dp(17)
						t := offset(gtx, (sz-isz)/2, (sz-isz)/2)
						gFolder(gtx, isz, cWhite)
						t.Pop()
						return D{Size: r.Max}
					}),
					layout.Flexed(1, func(gtx C) D {
						return layout.Inset{Left: 12}.Layout(gtx, func(gtx C) D {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(func(gtx C) D {
									l := material.Body2(a.th, f.name)
									l.Font.Weight, l.Color, l.TextSize, l.MaxLines = font.SemiBold, cText, unit.Sp(14), 1
									return l.Layout(gtx)
								}),
								layout.Rigid(func(gtx C) D { return a.text(gtx, folderMeta(f), cMuted, 12) }),
							)
						})
					}),
					layout.Rigid(func(gtx C) D {
						sz := gtx.Dp(18)
						gRight(gtx, sz, cMuted)
						return D{Size: image.Pt(sz, sz)}
					}),
				)
			})
		})
		r := image.Rectangle{Max: image.Pt(w, m.dims.Size.Y)}
		rad := gtx.Dp(12)
		bg, line := cardBG, cardLine
		if f.click.Hovered() {
			bg, line = cardHover, withAlpha(hueOrange, 0xa0)
		}
		paint.FillShape(gtx.Ops, bg, clip.UniformRRect(r, rad).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, line, clip.Stroke{Path: clip.UniformRRect(r, rad).Path(gtx.Ops), Width: 1}.Op())
		m.call.Add(gtx.Ops)
		return D{Size: r.Max}
	})
}

// folderMeta is "3 notebooks · 1 folder", or "Empty".
func folderMeta(f *folderInfo) string {
	var parts []string
	if f.notes > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", f.notes, plural2(f.notes, "file", "files")))
	}
	if f.subs > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", f.subs, plural2(f.subs, "folder", "folders")))
	}
	if len(parts) == 0 {
		return "Empty"
	}
	return strings.Join(parts, " · ")
}

// fileManagerName is what the system's file manager is called.
func (a *App) fileManagerName() string {
	switch runtime.GOOS {
	case "darwin":
		return "Finder"
	case "windows":
		return "File Explorer"
	}
	return "your file manager"
}
