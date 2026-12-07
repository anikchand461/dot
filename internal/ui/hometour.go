package ui

import (
	"image"
	"strings"

	"dot/internal/settings"
)

// Home's first-run tour: what Home is for, and where notebooks are kept.
// It asks for the notebook folder (Choose folder… opens Finder /
// Explorer; Skip keeps the default). The notebook tour still comes the
// first time a notebook opens.

var homeTour = []tourStep{
	{title: "Welcome to dot!", body: "This is Home: every notebook you make shows up here. A quick look around, and then pick where your notebooks live."},
	{title: "Where should your notebooks live?", folder: true,
		body:   "dot! saves each notebook as a file in one folder. Pick a folder in iCloud Drive or Dropbox to have them on all your computers, or skip to keep this one. You can change it any time here.",
		target: func(a *App) image.Rectangle { return a.homeRect("folder") }},
	{title: "Start a notebook", body: "New notebook opens a fresh page. .dott keeps everything in one file; .xopp also opens in Xournal++.",
		target: func(a *App) image.Rectangle { return a.homeRect("new") }},
	{title: "Annotate a PDF", body: "Write on lecture slides or papers, then press {find} to find text in them. Open… brings in any .dott or .xopp file.",
		target: func(a *App) image.Rectangle { return a.homeRect("pdf") }},
	{title: "Templates", body: "Colourful papers, Cornell notes, daily and weekly planners, to-do lists, meeting notes, or an unlimited whiteboard. One click starts a notebook.",
		target: func(a *App) image.Rectangle { return a.homeRect("templates") }},
	{title: "Find your notebooks", body: "Search them by name ({find}). Hover a notebook to rename it or move it to the Trash.",
		target: func(a *App) image.Rectangle { return a.homeRect("search") }},
	{title: "Keyboard shortcuts", body: "Every shortcut in one place, and you can change any of them. From a notebook, {home} brings you back here.",
		target: func(a *App) image.Rectangle { return a.homeRect("keys") }},
	{title: "You're set", body: "Pick a template or New notebook to begin. Your first notebook comes with a short tour of the writing tools."},
}

// tourText fills in the current keys: {find}, {home}.
func tourText(s string) string {
	return strings.NewReplacer("{find}", keyLabel(actFind), "{home}", keyLabel(actHome)).Replace(s)
}

// startHomeTour shows Home's tour on the first launch. People who already
// use dot! (they finished the notebook tour) aren't shown it.
func (a *App) startHomeTour() {
	if a.cfg.HomeTourDone || a.cfg.TourDone || a.tourUI.on || a.isPane || a.homeUI.geo.wrapped {
		return
	}
	if s := settings.Load(); s.HomeTourDone || s.TourDone { // another window got there first
		a.cfg.HomeTourDone, a.cfg.TourDone = s.HomeTourDone, s.TourDone
		return
	}
	a.tourUI = tourState{on: true, home: true, steps: homeTour}
	a.showMenu, a.showHelp = false, false
}

// homeGeo is where Home's controls were drawn, for the tour's spotlight.
// Home is a scrolling list; during the tour it stays at the top, so each
// part sits below the ones before it.
type homeGeo struct {
	pad, itemW                                                      int
	itemH                                                           [4]int // header, toolbar, templates, search
	narrow                                                          bool
	wrapped                                                         bool // the toolbar wrapped into rows
	barW, barH                                                      int
	newSz, fmtSz, pdfSz, openSz, folderSz, sortSz, keysSz, searchSz image.Point
}

// homeRect is where a Home control is on screen.
func (a *App) homeRect(which string) image.Rectangle {
	g := &a.homeUI.geo
	itemY := func(i int) int {
		y := 0
		for _, h := range g.itemH[:i] {
			y += h
		}
		return y
	}
	box := func(x, y int, sz image.Point) image.Rectangle {
		return image.Rectangle{Min: image.Pt(x, y), Max: image.Pt(x, y).Add(sz)}
	}
	ox, oy := g.pad, itemY(1) // the toolbar
	mid := func(sz image.Point) int { return oy + (g.barH-sz.Y)/2 }
	dp := func(v int) int { return v * g.pad / 40 } // the pad is 40 dp
	switch which {
	case "folder":
		x := ox + g.barW - g.sortSz.X - dp(14) - g.folderSz.X
		return box(x, mid(g.folderSz), g.folderSz)
	case "new":
		r := box(ox, mid(g.newSz), g.newSz)
		if !g.narrow { // with the .dott / .xopp switch
			r = r.Union(box(ox+g.newSz.X+dp(8), mid(g.fmtSz), g.fmtSz))
		}
		return r
	case "pdf":
		x := ox + g.newSz.X + dp(16)
		if !g.narrow {
			x += dp(8) + g.fmtSz.X
		}
		r := box(x, mid(g.pdfSz), g.pdfSz)
		return r.Union(box(x+g.pdfSz.X+dp(8), mid(g.openSz), g.openSz))
	case "keys":
		return box(ox+g.barW-g.keysSz.X, oy+g.barH+dp(8), g.keysSz)
	case "templates":
		return box(ox, itemY(2), image.Pt(g.itemW, g.itemH[2]))
	case "search":
		return box(ox+(g.itemW-g.searchSz.X)/2, itemY(3), g.searchSz)
	}
	return image.Rectangle{}
}
