package ui

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"time"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"dot/internal/account"
	"dot/internal/canvas"
	"dot/internal/i18n"
	"dot/internal/settings"
	"dot/internal/update"
)

// The Settings page, beside Home's sidebar (or in a panel over the notebook
// it was opened from, see settingsOver). Everything takes effect at
// once and is kept.

var gSettings = iconGlyph(icons.ActionSettings)

type settingsState struct {
	on   bool // the page on Home
	over bool // the panel over a notebook
	list widget.List

	dimmer, close widget.Clickable // the panel's

	dark, light, recent, byName, dott, xopp widget.Clickable
	themes                                  []widget.Clickable
	themeDrop                               widget.Clickable
	themeOpen                               bool
	themeList                               widget.List
	languages                               [9]widget.Clickable
	langDelete                              [9]widget.Clickable
	langDrop                                widget.Clickable
	langOpen                                bool
	langList                                widget.List
	langBusy                                i18n.Language
	saves                                   [len(autosaves)]widget.Clickable
	typingDelay                             [len(typingHideDelays)]widget.Clickable
	motion, badges, hint, updates           widget.Bool
	folder, reveal, page                    widget.Clickable
	account, picture                        widget.Clickable
	keys, guide, tour, intro, check, github, reset widget.Clickable
	accents                                 []widget.Clickable
	sizes, cards                            [3]widget.Clickable
	startHome, startLast                    widget.Clickable
	homeGrid, homeList                      widget.Clickable
	styleFonts                              []widget.Clickable
	styleFontDrop                           fontDrop
	styleSizes                              [6]widget.Clickable
	stylePresets                            [3]widget.Clickable
	styleBold, styleItalic                  widget.Clickable
	eraseWhole, erasePrecise                widget.Clickable
	eraseAnim                               widget.Bool
	penDot, penCross                        widget.Clickable
	art, labels, askTrash, keepButtons      widget.Bool
	typingHide                              widget.Bool
	dockLiquid, dockSimple, dockRadial      widget.Clickable
	layoutTop, layoutBottom                 widget.Clickable
	backup, clearRecent                     widget.Clickable
	backing                                 bool      // a backup is being made
	library                                 string    // "15 files, 120 MB. "
	resetBy                                 time.Time // until then, a second click resets
	saved                                   penPrefs  // what's on disk

	// A row the search palette asked for: scrolled to and lit up for a moment.
	find   string
	findAt time.Time
	findY  int  // where the row is in the page, from the last frame
	jump   bool // scroll to it once it has been measured
}

// findGlow is how long a row found with the palette stays lit.
const findGlow = 2500 * time.Millisecond

// penPrefs are the writing settings, which the pen panel changes too.
type penPrefs struct {
	sens, smooth        float32
	taper, snap, hlSnap bool
	sketch              bool
	erase               canvas.EraserMode
}

func (a *App) penPrefs() penPrefs {
	return penPrefs{a.cv.Ink.Sensitivity, a.cv.Ink.Smoothing, a.cv.Ink.Taper, a.cv.SnapShapes, a.cv.HighlightSnap, a.cv.Sketch, a.cv.EraserMode}
}

// autosaves are the choices of how often a notebook is saved, in seconds.
var autosaves = [...]int{10, 20, 60}

// typingHideDelays are the choices of how long after typing stops the
// text box's format bar stays away, in seconds.
var typingHideDelays = [...]float32{0.5, 1, 2, 3}

// autosaveEvery is how often an open notebook saves itself.
func (a *App) autosaveEvery() time.Duration {
	if a.cfg.AutosaveSecs > 0 {
		return time.Duration(a.cfg.AutosaveSecs) * time.Second
	}
	return 20 * time.Second
}

func (a *App) openSettings() {
	s := &a.settingsUI
	if a.home {
		a.leavePages()
		s.on = true
	} else { // the notebook stays; nothing under the panel keeps the keyboard
		a.cv.FinishText()
		a.dropFind()
		a.showMenu, a.showStyle, a.showHelp = false, false, false
		s.over = true
	}
	s.resetBy, s.saved, s.themeOpen, s.langOpen = time.Time{}, a.penPrefs(), false, false
	s.list.Position = layout.Position{}
	a.measureLibrary()
}

// uiSizes are the sizes the interface can be, in % (bigger on a tablet).
var uiSizes = interfaceSizes

// tabletSkips are settings a tablet doesn't have: no folder to show or
// pick, no hover for buttons to hide behind, no pointer, no keyboard.
var tabletSkips = map[string]bool{"Notebook folder": true, "Keep buttons in view": true, "Pen pointer": true,
	"Focus mode reminder": true, "Keyboard shortcuts": true}

func (a *App) settingsClicks(gtx C) {
	s := &a.settingsUI
	keep := func() { settings.Save(a.collectSettings()) }
	if s.close.Clicked(gtx) || s.dimmer.Clicked(gtx) {
		s.over, s.themeOpen, s.langOpen = false, false, false
	}
	if s.langDrop.Clicked(gtx) {
		s.langOpen = !s.langOpen
		s.themeOpen = false
	}
	if s.themeDrop.Clicked(gtx) {
		s.themeOpen = !s.themeOpen
		s.langOpen = false
	}
	for i, t := range themes {
		if s.themeBtn(i).Clicked(gtx) {
			a.setTheme(t.id)
			s.themeOpen = false
		}
	}
	for i, lang := range i18n.Supported() {
		if s.languages[i].Clicked(gtx) {
			if i18n.Installed(lang) {
				a.setLanguage(lang)
				s.langOpen = false
			} else {
				a.downloadLanguage(lang)
			}
		}
		if lang != i18n.English && s.langDelete[i].Clicked(gtx) {
			a.deleteLanguage(lang)
		}
	}
	if s.recent.Clicked(gtx) {
		a.sortNotes(false)
	}
	if s.byName.Clicked(gtx) {
		a.sortNotes(true)
	}
	if s.dott.Clicked(gtx) {
		a.cfg.NewFormat = "dott"
		keep()
	}
	if s.xopp.Clicked(gtx) {
		a.cfg.NewFormat = "xopp"
		keep()
	}
	for i := range s.saves {
		if s.saves[i].Clicked(gtx) {
			a.cfg.AutosaveSecs = autosaves[i]
			keep()
		}
	}
	for i := range s.typingDelay {
		if s.typingDelay[i].Clicked(gtx) {
			a.cfg.TypingHideDelay = typingHideDelays[i]
			keep()
			a.applySettings()
		}
	}
	for i := range s.accents {
		if s.accents[i].Clicked(gtx) {
			accentName = accents[i].name
			applyThemeNamed(currentThemeName(), a.th)
			keep()
		}
	}
	for i := range s.sizes {
		if s.sizes[i].Clicked(gtx) {
			setUIScale(uiSizes[i])
			keep()
		}
		if s.cards[i].Clicked(gtx) {
			a.cfg.CardSize = i - 1
			keep()
		}
	}
	if s.startHome.Clicked(gtx) {
		a.cfg.OpenLast = false
		keep()
	}
	if s.startLast.Clicked(gtx) {
		a.cfg.OpenLast = true
		keep()
	}
	if s.homeGrid.Clicked(gtx) {
		a.cfg.HomeList = false
		keep()
	}
	if s.homeList.Clicked(gtx) {
		a.cfg.HomeList = true
		keep()
	}
	fam, bold, italic, size := a.cv.TextFont, a.cv.TextBold, a.cv.TextItalic, a.cv.TextSize
	styleChanged := false
	for i := range s.styleFonts {
		if i < len(canvas.FontFamilies) && s.styleFonts[i].Clicked(gtx) {
			fam, styleChanged = canvas.FontFamilies[i], true
		}
	}
	if s.styleFontDrop.btn.Clicked(gtx) {
		s.styleFontDrop.open = !s.styleFontDrop.open
		if s.styleFontDrop.open {
			s.styleFontDrop.search.SetText("")
			s.styleFontDrop.focusSearch = true
		}
	}
	for i, f := range canvas.FontFamilies {
		if s.styleFontDrop.items[i].Clicked(gtx) {
			fam, s.styleFontDrop.open, styleChanged = f, false, true
		}
	}
	for i := range s.stylePresets {
		if s.stylePresets[i].Clicked(gtx) && i < len(canvas.TextPresets) {
			p := canvas.TextPresets[i]
			bold, italic, size, styleChanged = p.Bold, p.Italic, p.Size, true
		}
	}
	for i := range s.styleSizes {
		if s.styleSizes[i].Clicked(gtx) {
			size, styleChanged = textSizes[i], true
		}
	}
	if s.styleBold.Clicked(gtx) {
		bold, styleChanged = !bold, true
	}
	if s.styleItalic.Clicked(gtx) {
		italic, styleChanged = !italic, true
	}
	if styleChanged { // defaults for new text, not the text in progress
		a.cv.TextFont, a.cv.TextBold, a.cv.TextItalic, a.cv.TextSize = fam, bold, italic, size
		keep()
	}
	if s.eraseWhole.Clicked(gtx) {
		a.cv.EraserMode = canvas.EraseStroke
	}
	if s.erasePrecise.Clicked(gtx) {
		a.cv.EraserMode = canvas.ErasePartial
	}
	if s.penDot.Clicked(gtx) {
		a.cv.PenCrosshair = false
		keep()
	}
	if s.penCross.Clicked(gtx) {
		a.cv.PenCrosshair = true
		keep()
	}
	if s.keepButtons.Update(gtx) {
		a.cfg.KeepButtons = s.keepButtons.Value
		keep()
	} else {
		s.keepButtons.Value = a.cfg.KeepButtons
	}
	for _, lo := range []struct {
		w   *widget.Clickable
		val string
	}{{&s.layoutTop, ""}, {&s.layoutBottom, "bottom"}} {
		if lo.w.Clicked(gtx) {
			a.cfg.WorkspaceLayout = lo.val
			keep()
		}
	}
	if s.backup.Clicked(gtx) {
		a.backUp()
	}
	if a.barUI.edit.Clicked(gtx) {
		a.openBarPanel()
	}
	if s.clearRecent.Clicked(gtx) {
		a.cfg.Recent = nil
		keep()
		a.notify("Recent list cleared")
	}
	if s.dockLiquid.Clicked(gtx) {
		a.setDockStyle("liquid")
	}
	if s.dockSimple.Clicked(gtx) {
		a.setDockStyle("simple")
	}
	if s.dockRadial.Clicked(gtx) {
		a.setDockStyle("radial")
	}
	// A switch that's on means the setting isn't turned off.
	for _, b := range []struct {
		w   *widget.Bool
		off *bool
	}{{&s.motion, &motionOff}, {&s.badges, &a.cfg.NoBadgePops}, {&s.hint, &a.cfg.NoFocusHint}, {&s.updates, &a.cfg.NoUpdateCheck},
		{&s.art, &a.cfg.NoPenArt}, {&s.labels, &a.cfg.NoFileLabels}, {&s.askTrash, &a.cfg.NoTrashAsk},
		{&s.typingHide, &a.cfg.NoTypingHide}, {&s.eraseAnim, &a.cfg.NoEraserAnim}} {
		if b.w.Update(gtx) {
			*b.off = !b.w.Value
			a.cv.NoEraserAnim = a.cfg.NoEraserAnim
			keep()
		} else {
			b.w.Value = !*b.off
		}
	}
	if now := a.penPrefs(); now != s.saved && !a.sensF.Dragging() && !a.smoothF.Dragging() {
		s.saved = now
		keep()
	}
	if s.folder.Clicked(gtx) {
		a.chooseSaveFolder()
	}
	if s.reveal.Clicked(gtx) {
		a.revealSaveFolder()
	}
	if s.page.Clicked(gtx) {
		a.cfg.DefaultPage = settings.PageTemplate{}
		keep()
		a.notify("New notebooks: back to A4 lined white")
	}
	if s.account.Clicked(gtx) {
		switch _, in := account.Current(); {
		case a.signCancel != nil:
			a.cancelSignIn()
		case in:
			a.signOut()
		default:
			a.startSignIn()
		}
	}
	if s.picture.Clicked(gtx) {
		a.chooseAvatar()
	}
	if s.keys.Clicked(gtx) {
		a.openShortcuts()
	}
	if s.guide.Clicked(gtx) {
		a.openGuide()
	}
	if s.tour.Clicked(gtx) {
		if !a.home {
			a.goHome()
		}
		a.leavePages()
		a.tourUI = tourState{on: true, home: true, steps: homeTour}
	}
	if s.intro.Clicked(gtx) {
		a.replayOnboarding()
	}
	if s.check.Clicked(gtx) {
		if rel, ok := newerRelease(); ok {
			a.getUpdate(rel)
		} else {
			a.notify("Checking for updates…")
			a.checkUpdate(true)
		}
	}
	if s.github.Clicked(gtx) {
		openExternal(RepoURL)
	}
	if s.reset.Clicked(gtx) {
		if gtx.Now.Before(s.resetBy) {
			s.resetBy = time.Time{}
			a.resetSettings()
		} else {
			s.resetBy = gtx.Now.Add(4 * time.Second)
		}
	}
}

// resetSettings puts the preferences back as they came. The notebooks,
// where they're kept, saved pens, shortcuts and the account stay.
func (a *App) resetSettings() {
	old, d := a.cfg, settings.Default()
	d.SaveDir, d.Recent, d.RecentColors, d.PenFavs, d.Keys = old.SaveDir, old.Recent, old.RecentColors, old.PenFavs, old.Keys
	d.TourDone, d.HomeTourDone, d.AccountIntroDone = old.TourDone, old.HomeTourDone, old.AccountIntroDone
	d.SearchIntroDone, d.NotesSeen = old.SearchIntroDone, old.NotesSeen
	d.OnboardingVersion, d.Language = old.OnboardingVersion, old.Language
	a.cfg = d
	i18n.Init(d.Language)
	a.applySettings()
	a.matchInk(a.doc.Pages[0])
	a.homeUI.byName, motionOff = false, false
	accentName = ""
	lastDarkTheme, lastLightTheme = "dark", "light"
	a.settingsUI.themeOpen = false
	setUIScale(0)
	applyThemeNamed("dark", a.th)
	settings.Save(a.collectSettings())
	a.settingsUI.saved = a.penPrefs()
	a.notify("Saved: settings are back to their defaults")
}

// sortNotes orders Home's notebooks by name or by when they changed.
func (a *App) sortNotes(byName bool) {
	a.homeUI.byName, a.cfg.SortByName = byName, byName
	settings.Save(a.collectSettings())
}

// setting is one row: what it is, a line about it, and its control.
type setting struct {
	name, about string
	control     layout.Widget
}

func (a *App) settingsView(gtx C) D {
	s := &a.settingsUI
	s.list.Axis = layout.Vertical
	on := func(b *widget.Bool, label string) layout.Widget {
		return func(gtx C) D { return a.onOff(gtx, b, label) }
	}
	pick := func(segs ...segment) layout.Widget { return func(gtx C) D { return segmented(gtx, a, segs) } }
	button := func(c *widget.Clickable, g glyph, label string) layout.Widget {
		return func(gtx C) D { return a.flatButton(gtx, c, g, label, false) }
	}
	slider := func(f *widget.Float, value string) layout.Widget {
		return func(gtx C) D {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					w := min(gtx.Dp(170), gtx.Constraints.Max.X/2)
					gtx.Constraints.Min.X, gtx.Constraints.Max.X = w, w
					sl := material.Slider(a.th, f)
					sl.Color, sl.FingerSize = cAccent, 22
					return sl.Layout(gtx)
				}),
				layout.Rigid(func(gtx C) D {
					gtx.Constraints.Min.X = gtx.Dp(64) // the values line up at the right
					l := material.Body2(a.th, value)
					l.Color, l.TextSize, l.Alignment = cMuted, unit.Sp(12.5), text.End
					return l.Layout(gtx)
				}),
			)
		}
	}
	xopp := a.cfg.NewFormat == "xopp"
	var saves []segment
	for i, sec := range autosaves {
		label := fmt.Sprintf("%d s", sec)
		if sec == 60 {
			label = "1 min"
		}
		saves = append(saves, segment{&s.saves[i], label, a.autosaveEvery() == time.Duration(sec)*time.Second})
	}
	var delays []segment
	for i, d := range typingHideDelays {
		delays = append(delays, segment{&s.typingDelay[i], fmt.Sprintf("%g s", d), a.typingHideDelay() == time.Duration(d*float32(time.Second))})
	}
	who, whoLabel, whoGlyph := "Sign in to join the leaderboard and keep your progress.", "Sign in", gAccount
	if u, in := account.Current(); in {
		who, whoLabel, whoGlyph = "Signed in as "+displayName(u.User)+".", "Sign out", gSignOut
	}
	if a.signCancel != nil {
		who, whoLabel, whoGlyph = "Waiting for the browser…", "Cancel", gClose
	}
	check, checkGlyph := "Check now", gExport
	if rel, ok := newerRelease(); ok {
		check, checkGlyph = updateLabel(rel, "Get "+rel.Version+updateSize(rel)), updateGlyph(rel)
	}
	reset := "Reset"
	if gtx.Now.Before(s.resetBy) {
		reset = "Click again to reset"
		gtx.Execute(op.InvalidateCmd{At: s.resetBy})
	}
	page := func(gtx C) D { return D{} }
	if a.cfg.DefaultPage.W != 0 {
		page = button(&s.page, gUndo, "Reset")
	}

	size := func(c *[3]widget.Clickable, now int) layout.Widget {
		return pick(segment{&c[0], "Small", now == 0}, segment{&c[1], "Normal", now == 1}, segment{&c[2], "Large", now == 2})
	}
	uiSize := max(0, slices.Index(uiSizes[:], uiScale))
	if len(s.accents) == 0 {
		s.accents = make([]widget.Clickable, len(accents))
	}
	if len(s.styleFonts) != len(canvas.FontFamilies) {
		s.styleFonts = make([]widget.Clickable, len(canvas.FontFamilies))
	}
	defaultText := func(gtx C) D {
		fam := a.cv.TextFont
		if fam == "" {
			fam = "Sans"
		}
		var fonts []layout.Widget
		for i, f := range canvas.FontFamilies {
			i, f := i, f
			fonts = append(fonts, func(gtx C) D {
				return a.fontChip(gtx, &s.styleFonts[i], f, canvas.GioFont(f, false, false), f == fam)
			})
		}
		var presets []layout.Widget
		for i, p := range canvas.TextPresets {
			i, p := i, p
			presets = append(presets, func(gtx C) D {
				return a.rawChip(gtx, &s.stylePresets[i], p.Name,
					a.cv.TextBold == p.Bold && a.cv.TextItalic == p.Italic && a.cv.TextSize == p.Size)
			})
		}
		styles := []layout.Widget{
			func(gtx C) D {
				return a.fontChip(gtx, &s.styleBold, "B", canvas.GioFont(fam, true, false), a.cv.TextBold)
			},
			func(gtx C) D {
				return a.fontChip(gtx, &s.styleItalic, "I", canvas.GioFont(fam, false, true), a.cv.TextItalic)
			},
		}
		for i, sz := range textSizes {
			i, sz := i, sz
			styles = append(styles, func(gtx C) D {
				return a.rawChip(gtx, &s.styleSizes[i], fmt.Sprintf("%d", int(sz)), a.cv.TextSize == sz)
			})
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx C) D { return flow(gtx, presets...) }),
			layout.Rigid(func(gtx C) D { return a.fontDropdown(gtx, &s.styleFontDrop, fam) }),
			layout.Rigid(func(gtx C) D { return flow(gtx, styles...) }),
		)
	}
	curTheme := currentTheme()
	languagePicks := func(gtx C) D { return a.langDropdown(gtx) }
	themePicks := func(gtx C) D { return a.themeDropdown(gtx, curTheme) }
	colours := func(gtx C) D {
		var ws []layout.Widget
		for i, c := range accents {
			col := c.c
			if c.name == "" { // the theme's own
				col = curTheme.p.accent
			}
			ws = append(ws, func(gtx C) D { return a.swatch(gtx, &s.accents[i], col, c.name == accentName) })
		}
		return layout.Inset{Top: 6}.Layout(gtx, func(gtx C) D { return flow(gtx, ws...) }) // a swatch leaves room below
	}
	backup, recents := "Back up…", func(gtx C) D { return D{} }
	if s.backing {
		backup = "Backing up…"
	}
	if len(a.cfg.Recent) > 0 {
		recents = button(&s.clearRecent, gClose, "Clear")
	}

	appearance := group{iconGlyph(icons.ImagePalette), "Appearance", []setting{
		{"Language", "English is built in. Download other languages on demand, or delete them anytime.", languagePicks},
		{"Theme", "", themePicks},
		{"Accent colour", "For buttons and what's chosen.", colours},
		{"Interface size", "Your pages stay the size they are.", size(&s.sizes, uiSize)},
		{"Animations", "Smooth buttons, pages and notifications.", on(&s.motion, "Animations")},
		{"Background drawing", "The pen behind Home's pages.", on(&s.art, "Background drawing")},
	}}
	notebooks := group{gSetup, "Notebooks", []setting{
		{"Notebook folder", shortPath(a.cfg.Dir()), func(gtx C) D {
			return layout.Flex{}.Layout(gtx,
				layout.Rigid(button(&s.reveal, gWindow, "Show")),
				layout.Rigid(layout.Spacer{Width: 8}.Layout),
				layout.Rigid(button(&s.folder, iconGlyph(iconsFolder), "Change…")))
		}},
		{"New notebooks are", ".dott keeps everything in one file; .xopp also opens in Xournal++.", pick(segment{&s.dott, ".dott", !xopp}, segment{&s.xopp, ".xopp", xopp})},
		{"First page", a.defaultSummary() + ". Change it in a notebook, in Page setup.", page},
		{"Save every", "An open notebook saves itself while you write.", pick(saves...)},
		{"Ask before the Trash", "When you delete a notebook.", on(&s.askTrash, "Ask before the Trash")},
	}}
	home := group{gHome, "Home", []setting{
		{"Start with", "When dot! opens.", pick(segment{&s.startHome, "Home", !a.cfg.OpenLast}, segment{&s.startLast, "Last notebook", a.cfg.OpenLast})},
		{"Home layout", "Notebooks as a grid of covers or a compact list.", pick(segment{&s.homeGrid, "Grid", !a.cfg.HomeList}, segment{&s.homeList, "List", a.cfg.HomeList})},
		{"Notebook size", "", size(&s.cards, a.cfg.CardSize+1)},
		{"Sort by", "", pick(segment{&s.recent, "Recent", !a.homeUI.byName}, segment{&s.byName, "A–Z", a.homeUI.byName})},
		{"File type labels", "PDF and Xournal++, on the notebooks.", on(&s.labels, "File type labels")},
	}}
	data := group{iconGlyph(iconsSave), "Your data", []setting{
		{"Back up notebooks", s.library + "Saves them all in one .zip file.", button(&s.backup, gExport, backup)},
		{"Recent list", "In a notebook's menu. The notebooks stay.", recents},
	}}
	writing := group{gPen, "Writing", []setting{
		{"Pressure sensitivity", "How much pressing harder thickens the ink.", slider(&a.sensF, sensLabel(a.cv.Ink.Sensitivity))},
		{"Stabiliser", "Steadies shaky lines.", slider(&a.smoothF, fmt.Sprintf("%.0f%%", a.cv.Ink.Smoothing*100))},
		{"Tapered ends", "Strokes start and finish thin.", on(&a.taperB, "Tapered ends")},
		{"Draw and hold for shapes", "Hold the pen still and a rough shape becomes a clean one.", on(&a.snapB, "Draw and hold for shapes")},
		{"Straight highlights", "The highlighter follows the line of words.", on(&a.hlSnapB, "Straight highlights")},
		{"Hand-drawn shapes", "New shapes look sketched.", on(&a.sketchB, "Hand-drawn shapes")},
		{"Default text style", "Font, size, bold and italic for new text.", defaultText},
		{"Hide controls while typing", "A text box's format bar steps aside while you type, and comes back after you stop.", on(&s.typingHide, "Hide controls while typing")},
		{"Format bar delay", "How long after you stop typing the format bar comes back. ⌘. brings it back at once.", pick(delays...)},
		{"Eraser removes", "", pick(segment{&s.eraseWhole, "Whole strokes", a.cv.EraserMode == canvas.EraseStroke}, segment{&s.erasePrecise, "Only what it touches", a.cv.EraserMode == canvas.ErasePartial})},
		{"Eraser animation", "Play a sprinkle puff when ink is erased.", on(&s.eraseAnim, "Eraser animation")},
		{"Pen pointer", "What the pen and highlighter show.", pick(segment{&s.penDot, "Dot", !a.cv.PenCrosshair}, segment{&s.penCross, "System cursor", a.cv.PenCrosshair})},
		{"Keep buttons in view", "Undo, pages and the rest don't hide in the corners.", on(&s.keepButtons, "Keep buttons in view")},
		{"Workspace layout", "Where the tool bar sits in a notebook.", pick(
			segment{&s.layoutTop, "Top", a.cfg.WorkspaceLayout != "bottom"},
			segment{&s.layoutBottom, "Bottom", a.cfg.WorkspaceLayout == "bottom"},
		)},
		{"Tool bar style", "Liquid melts into a circle; Simple stays open; Radial shows an orb and opens a tool wheel (click orb, right-click, or R).", pick(
			segment{&s.dockLiquid, "Liquid", a.dockStyle() == "liquid"},
			segment{&s.dockSimple, "Simple", a.dockStyle() == "simple"},
			segment{&s.dockRadial, "Radial", a.dockStyle() == "radial"},
		)},
		{"Customise tool bar", "Put the tools in your order, and hide the ones you don't use.", button(&a.barUI.edit, gSetup, "Customise…")},
	}}
	notify := group{iconGlyph(icons.SocialNotifications), "Notifications", []setting{
		{"Badges and levels", "A card when you earn one. Focus mode always hides them.", on(&s.badges, "Badges and levels")},
		{"Focus mode reminder", "Shown when a notebook opens.", on(&s.hint, "Focus mode reminder")},
	}}
	you := group{gAccount, "Account", []setting{
		{"Google account", who, button(&s.account, whoGlyph, whoLabel)},
		{"Profile picture", "", button(&s.picture, iconGlyph(icons.ImageCameraAlt), "Change…")},
	}}
	about := group{gInfo, "About", []setting{
		{"dot! " + update.Version, "", button(&s.check, checkGlyph, check)},
		{"Check for updates daily", "Nothing is downloaded by itself.", on(&s.updates, "Check for updates daily")},
		{"User guide", "Every pen, tool, gesture and feature.", button(&s.guide, gBook, "Open")},
		{"Keyboard shortcuts", "See and change every key.", button(&s.keys, gKeyboard, "Open")},
		{"Replay intro", "Watch the animated writing tour again.", button(&s.intro, gHelp, "Play")},
		{"Tour of Home", "", button(&s.tour, gHelp, "Take it")},
		{"dot! on GitHub", "", button(&s.github, githubGlyph, "Open")},
		{"Reset settings", "Your notebooks, saved pens and shortcuts stay.", button(&s.reset, gUndo, reset)},
	}}

	// Two columns about as long as each other, or one if it's narrow.
	column := func(groups ...group) layout.Widget {
		return func(gtx C) D {
			var ch []layout.FlexChild
			y := 0 // how far down the column each group starts
			for _, g := range groups {
				if touchUI {
					g.rows = slices.DeleteFunc(slices.Clone(g.rows), func(r setting) bool { return tabletSkips[r.name] })
				}
				ch = append(ch, layout.Rigid(func(gtx C) D {
					d := a.settingsGroup(gtx, g, y)
					y += d.Size.Y
					return d
				}))
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, ch...)
		}
	}
	all := func(gtx C) D {
		w, gap := gtx.Constraints.Max.X, gtx.Dp(24)
		if w < gtx.Dp(860) {
			return column(appearance, home, notebooks, writing, notify, data, you, about)(gtx)
		}
		gtx.Constraints.Min.X, gtx.Constraints.Max.X = 0, (w-gap)/2
		left := column(appearance, home, notebooks, you)(gtx)
		defer offset(gtx, (w+gap)/2, 0).Pop()
		right := column(writing, notify, data, about)(gtx)
		return D{Size: image.Pt(w, max(left.Size.Y, right.Size.Y))}
	}
	if s.jump { // after this frame has measured where the row is
		first := 1 // under the title
		if s.over && !a.home {
			first = 0
		}
		defer func() {
			s.jump = false
			s.list.Position = layout.Position{First: first, Offset: max(0, s.findY-gtx.Dp(60))}
			gtx.Execute(op.InvalidateCmd{})
		}()
	}
	if s.over && !a.home { // the title stays, with the ✕
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				gtx.Constraints.Min.Y = 0
				return layout.Inset{Left: pagePad(gtx), Right: 16}.Layout(gtx, func(gtx C) D {
					return a.pageTitle(gtx, "Settings", "Changes are saved as you make them", func(gtx C) D {
						return a.iconBtn(gtx, &s.close, gClose, false, "Close  Esc")
					})
				})
			}),
			layout.Flexed(1, func(gtx C) D { return a.pageList(gtx, &s.list, []layout.Widget{all}) }),
		)
	}
	return a.pageList(gtx, &s.list, []layout.Widget{
		func(gtx C) D { return a.pageTitle(gtx, "Settings", "Changes are saved as you make them", nil) },
		all,
	})
}

// group is some settings under a heading.
type group struct {
	icon glyph
	name string
	rows []setting
}

// top is how far down its column the group starts, to find a row by.
func (a *App) settingsGroup(gtx C, g group, top int) D {
	w := gtx.Constraints.Max.X
	ss := &a.settingsUI
	glow := ss.find != "" && gtx.Now.Before(ss.findAt.Add(findGlow))
	if glow {
		gtx.Execute(op.InvalidateCmd{At: ss.findAt.Add(findGlow)})
	}
	y := top // the rows' top, once the heading is laid out
	ch := []layout.FlexChild{layout.Rigid(func(gtx C) D {
		d := layout.Inset{Left: 2, Bottom: 10}.Layout(gtx, func(gtx C) D {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					sz := gtx.Dp(16)
					g.icon(gtx, sz, cAccent)
					return D{Size: image.Pt(sz, sz)}
				}),
				layout.Rigid(layout.Spacer{Width: 8}.Layout),
				layout.Rigid(func(gtx C) D {
					l := material.Body2(a.th, trText(g.name))
					l.Color, l.TextSize, l.Font.Weight = cText, unit.Sp(14), font.SemiBold
					return l.Layout(gtx)
				}),
			)
		})
		y += d.Size.Y
		return d
	})}
	ch = append(ch, layout.Rigid(func(gtx C) D {
		m := recordWidget(gtx, func(gtx C) D {
			gtx.Constraints.Min.X = w
			var list []layout.FlexChild
			ry := 0 // how far down the card
			for i, r := range g.rows {
				if i > 0 {
					list = append(list, layout.Rigid(func(gtx C) D {
						in := gtx.Dp(16)
						paint.FillShape(gtx.Ops, cardLine, clip.Rect{Min: image.Pt(in, 0), Max: image.Pt(w-in, max(1, gtx.Dp(1)))}.Op())
						ry += max(1, gtx.Dp(1))
						return D{Size: image.Pt(w, max(1, gtx.Dp(1)))}
					}))
				}
				list = append(list, layout.Rigid(func(gtx C) D {
					if r.name != ss.find {
						d := a.settingRow(gtx, r, w)
						ry += d.Size.Y
						return d
					}
					ss.findY = y + ry
					row := recordWidget(gtx, func(gtx C) D { return a.settingRow(gtx, r, w) })
					if glow { // the row the palette found
						rr := image.Rectangle{Min: image.Pt(gtx.Dp(4), gtx.Dp(3)), Max: image.Pt(w-gtx.Dp(4), row.dims.Size.Y-gtx.Dp(3))}
						paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x2c), clip.UniformRRect(rr, gtx.Dp(9)).Op(gtx.Ops))
					}
					row.call.Add(gtx.Ops)
					ry += row.dims.Size.Y
					return row.dims
				}))
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, list...)
		})
		r := image.Rectangle{Max: image.Pt(w, m.dims.Size.Y)}
		rad := gtx.Dp(12)
		paint.FillShape(gtx.Ops, cardBG, clip.UniformRRect(r, rad).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, cardLine, clip.Stroke{Path: clip.UniformRRect(r, rad).Path(gtx.Ops), Width: 1}.Op())
		m.call.Add(gtx.Ops)
		return D{Size: r.Max}
	}))
	return layout.Inset{Bottom: 24}.Layout(gtx, func(gtx C) D { return layout.Flex{Axis: layout.Vertical}.Layout(gtx, ch...) })
}

// settingRow: the words on the left, the control on the right (or under
// them, if there isn't room for both).
func (a *App) settingRow(gtx C, s setting, w int) D {
	pad := gtx.Dp(16)
	words := func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				l := material.Body2(a.th, trText(s.name))
				l.Color, l.TextSize, l.Font.Weight = cText, unit.Sp(13.5), font.Medium
				return l.Layout(gtx)
			}),
			layout.Rigid(func(gtx C) D {
				if s.about == "" {
					return D{}
				}
				return layout.Inset{Top: 1}.Layout(gtx, func(gtx C) D { return a.rawText(gtx, s.about, cMuted, 12) })
			}),
		)
	}
	free := gtx
	free.Constraints = layout.Constraints{Max: image.Pt(w-2*pad, gtx.Constraints.Max.Y)}
	ctl := recordWidget(free, s.control)
	wg := free
	beside := w - 2*pad - ctl.dims.Size.X - gtx.Dp(16)
	stacked := beside < gtx.Dp(150)
	if !stacked {
		wg.Constraints.Max.X = beside
	}
	txt := recordWidget(wg, words)
	vpad := gtx.Dp(11)
	t := offset(gtx, pad, vpad)
	defer t.Pop()
	if stacked {
		txt.call.Add(gtx.Ops)
		defer offset(gtx, 0, txt.dims.Size.Y+gtx.Dp(8)).Pop()
		ctl.call.Add(gtx.Ops)
		return D{Size: image.Pt(w, 2*vpad+txt.dims.Size.Y+gtx.Dp(8)+ctl.dims.Size.Y)}
	}
	h := max(txt.dims.Size.Y, ctl.dims.Size.Y, gtx.Dp(34)) // every row as tall
	o := offset(gtx, 0, (h-txt.dims.Size.Y)/2)
	txt.call.Add(gtx.Ops)
	o.Pop()
	o = offset(gtx, w-2*pad-ctl.dims.Size.X, (h-ctl.dims.Size.Y)/2)
	ctl.call.Add(gtx.Ops)
	o.Pop()
	return D{Size: image.Pt(w, h+2*vpad)}
}

// ---- shared by the pages beside the sidebar ----

// leavePages goes back to the notebooks from any other page of Home.
func (a *App) leavePages() {
	a.statsUI.on, a.boardUI.on, a.settingsUI.on, a.guideUI.on, a.homeUI.gallery = false, false, false, false, false
}

// homePage is which page of Home is showing.
func (a *App) homePage() string {
	switch {
	case a.boardUI.on:
		return "leaderboard"
	case a.statsUI.on:
		return "analytics"
	case a.settingsUI.on:
		return "settings"
	case a.guideUI.on:
		return "guide"
	case a.homeUI.gallery:
		return "templates"
	}
	return "notebooks"
}

// pagePad is the space at a page's sides.
func pagePad(gtx C) unit.Dp {
	if gtx.Constraints.Max.X < gtx.Dp(640) {
		return 16
	}
	return 28
}

// scroll is a page's list, with a slim scrollbar over its edge.
func (a *App) scroll(l *widget.List) material.ListStyle {
	s := material.List(a.th, l)
	s.AnchorStrategy = material.Overlay
	s.Indicator.Color, s.Indicator.HoverColor = withAlpha(cText, 0x30), withAlpha(cText, 0x70)
	s.Indicator.MinorWidth, s.Indicator.CornerRadius = 5, 2.5
	return s
}

// pageList scrolls parts down a page.
func (a *App) pageList(gtx C, l *widget.List, parts []layout.Widget) D {
	pad := pagePad(gtx)
	return a.scroll(l).Layout(gtx, len(parts)+1, func(gtx C, i int) D {
		if i == len(parts) {
			return D{Size: image.Pt(0, gtx.Dp(24))}
		}
		return layout.Inset{Left: pad, Right: pad}.Layout(gtx, parts[i])
	})
}

// pageTitle heads a page: its name, a quiet line, and (right may be nil)
// what it can do, on the right or below.
func (a *App) pageTitle(gtx C, name, sub string, right layout.Widget) D {
	return layout.Inset{Top: 16, Bottom: 14}.Layout(gtx, func(gtx C) D {
		words := func(gtx C) D {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					l := material.Body1(a.th, trText(name))
					l.Font.Weight, l.Color, l.TextSize, l.MaxLines = font.SemiBold, cText, unit.Sp(20), 1
					return l.Layout(gtx)
				}),
				layout.Rigid(func(gtx C) D {
					if sub == "" {
						return D{}
					}
					return a.rawText(gtx, sub, cMuted, 12.5)
				}),
			)
		}
		if right == nil {
			return words(gtx)
		}
		if fitsInRow(gtx, gtx.Dp(16), words, right) {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx, layout.Flexed(1, words), layout.Rigid(right))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(words),
			layout.Rigid(func(gtx C) D { return layout.Inset{Top: 10}.Layout(gtx, right) }),
		)
	})
}

// themeBtn returns the clickable for theme i, reusing s.dark and s.light for 0 and 1.
func (s *settingsState) themeBtn(i int) *widget.Clickable {
	switch i {
	case 0:
		return &s.dark
	case 1:
		return &s.light
	}
	if len(s.themes) != len(themes) {
		s.themes = make([]widget.Clickable, len(themes))
	}
	return &s.themes[i]
}

// themeDropdown shows the active theme button and opens a floating menu of
// all dark and light themes below it.
func (a *App) themeDropdown(gtx C, cur themeDef) D {
	s := &a.settingsUI
	d := s.themeDrop.Layout(gtx, func(gtx C) D {
		m := recordWidget(gtx, func(gtx C) D {
			return layout.Inset{Top: 6, Bottom: 6, Left: 10, Right: 8}.Layout(gtx, func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D { return a.themeDots(gtx, cur, false) }),
					layout.Rigid(layout.Spacer{Width: 9}.Layout),
					layout.Rigid(func(gtx C) D {
						gtx.Constraints.Min.X = gtx.Dp(160)
						gtx.Constraints.Max.X = gtx.Dp(190)
						l := material.Body2(a.th, trText(cur.name))
						l.TextSize, l.Font.Weight, l.Color, l.MaxLines = unit.Sp(13), font.Medium, cText, 1
						return l.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: 6}.Layout),
					layout.Rigid(func(gtx C) D {
						sz := gtx.Dp(18)
						gChevron(gtx, sz, cMuted)
						return D{Size: image.Pt(sz, sz)}
					}),
				)
			})
		})
		r := image.Rectangle{Max: m.dims.Size}
		bg := buttonBG
		if s.themeOpen || s.themeDrop.Hovered() {
			bg = cSurface2
		}
		ring := buttonLine
		if s.themeOpen {
			ring = cAccent
		}
		rad := gtx.Dp(9)
		paint.FillShape(gtx.Ops, bg, clip.UniformRRect(r, rad).Op(gtx.Ops))
		if fill, ok := langDownloadProgress(gtx); ok && s.langBusy != "" {
			cl := clip.UniformRRect(r, rad).Push(gtx.Ops)
			fw := int(float32(r.Max.X) * clamp(fill, 0, 1))
			paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x45), clip.Rect{Max: image.Pt(fw, r.Max.Y)}.Op())
			cl.Pop()
		}
		paint.FillShape(gtx.Ops, ring, clip.Stroke{Path: clip.UniformRRect(r, rad).Path(gtx.Ops), Width: 1}.Op())
		m.call.Add(gtx.Ops)
		return m.dims
	})
	if s.themeOpen {
		menuW := max(d.Size.X, gtx.Dp(232))
		dx := d.Size.X - menuW
		m := op.Record(gtx.Ops)
		t := offset(gtx, dx, d.Size.Y+gtx.Dp(4))
		a.themeMenu(gtx, cur, menuW)
		t.Pop()
		op.Defer(gtx.Ops, m.Stop())
	}
	return d
}

// themeDots draws a small 2- or 3-swatch palette preview for a theme.
func (a *App) themeDots(gtx C, t themeDef, triad bool) D {
	sz := gtx.Dp(14)
	if !triad {
		r := image.Rectangle{Max: image.Pt(sz, sz)}
		paint.FillShape(gtx.Ops, t.p.homeBG, clip.Ellipse{Max: r.Max}.Op(gtx.Ops))
		paint.FillShape(gtx.Ops, t.p.accent, clip.Ellipse{Min: image.Pt(sz/3, sz/3), Max: image.Pt(sz-sz/3+1, sz-sz/3+1)}.Op(gtx.Ops))
		paint.FillShape(gtx.Ops, t.p.border, clip.Stroke{Path: clip.Ellipse{Max: r.Max}.Path(gtx.Ops), Width: 1}.Op())
		return D{Size: r.Max}
	}
	cols := []color.NRGBA{t.p.homeBG, t.p.surface, t.p.accent}
	x := 0
	for _, col := range cols {
		r := image.Rectangle{Min: image.Pt(x, 0), Max: image.Pt(x+sz, sz)}
		paint.FillShape(gtx.Ops, col, clip.Ellipse{Min: r.Min, Max: r.Max}.Op(gtx.Ops))
		paint.FillShape(gtx.Ops, t.p.border, clip.Stroke{Path: clip.Ellipse{Min: r.Min, Max: r.Max}.Path(gtx.Ops), Width: 1}.Op())
		x += sz - gtx.Dp(4)
	}
	return D{Size: image.Pt(x+gtx.Dp(4), sz)}
}

func (a *App) themeMenu(gtx C, cur themeDef, w int) D {
	s := &a.settingsUI
	type entry struct {
		head string
		idx  int
	}
	var entries []entry
	entries = append(entries, entry{head: "DARK"})
	for i, t := range themes {
		if !t.light {
			entries = append(entries, entry{idx: i})
		}
	}
	entries = append(entries, entry{head: "LIGHT"})
	for i, t := range themes {
		if t.light {
			entries = append(entries, entry{idx: i})
		}
	}

	mg := gtx
	mg.Constraints = layout.Constraints{Min: image.Pt(w, 0), Max: image.Pt(w, gtx.Dp(320))}
	m := recordWidget(mg, func(gtx C) D {
		s.themeList.Axis = layout.Vertical
		return layout.Inset{Top: 6, Bottom: 6, Left: 6, Right: 6}.Layout(gtx, func(gtx C) D {
			return a.scroll(&s.themeList).Layout(gtx, len(entries), func(gtx C, k int) D {
				e := entries[k]
				if e.head != "" {
					top := 4
					if k > 0 {
						top = 8
					}
					return layout.Inset{Top: unit.Dp(top), Bottom: 4, Left: 8}.Layout(gtx, func(gtx C) D {
						l := material.Body2(a.th, trText(e.head))
						l.Color, l.TextSize, l.Font.Weight = cMuted, unit.Sp(10.5), font.SemiBold
						return l.Layout(gtx)
					})
				}
				t := themes[e.idx]
				btn := s.themeBtn(e.idx)
				active := t.id == cur.id
				return btn.Layout(gtx, func(gtx C) D {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					row := recordWidget(gtx, func(gtx C) D {
						return layout.Inset{Top: 7, Bottom: 7, Left: 8, Right: 8}.Layout(gtx, func(gtx C) D {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx C) D { return a.themeDots(gtx, t, true) }),
								layout.Rigid(layout.Spacer{Width: 10}.Layout),
								layout.Flexed(1, func(gtx C) D {
									l := material.Body2(a.th, trText(t.name))
									l.Color, l.TextSize, l.MaxLines = cText, unit.Sp(13), 1
									if active {
										l.Font.Weight = font.SemiBold
									}
									return l.Layout(gtx)
								}),
								layout.Rigid(func(gtx C) D {
									if !active {
										return D{}
									}
									sz := gtx.Dp(16)
									gCheck(gtx, sz, cAccent)
									return D{Size: image.Pt(sz, sz)}
								}),
							)
						})
					})
					r := image.Rectangle{Max: row.dims.Size}
					switch {
					case active:
						paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x26), clip.UniformRRect(r, gtx.Dp(8)).Op(gtx.Ops))
					case btn.Hovered():
						paint.FillShape(gtx.Ops, cSurface2, clip.UniformRRect(r, gtx.Dp(8)).Op(gtx.Ops))
					}
					row.call.Add(gtx.Ops)
					return row.dims
				})
			})
		})
	})
	r := image.Rectangle{Max: m.dims.Size}
	rad := gtx.Dp(12)
	block(gtx, r, rad)
	surface(gtx, r, rad)
	m.call.Add(gtx.Ops)
	return m.dims
}

// langDropdown renders a compact Language dropdown matching themeDropdown,
// letting the user switch installed languages, download new packs (with size),
// or delete downloaded packs.
func (a *App) langDropdown(gtx C) D {
	s := &a.settingsUI
	cur := i18n.Current()
	label := i18n.Name(cur)
	if s.langBusy != "" {
		label = i18n.Name(s.langBusy) + "…"
	}
	d := s.langDrop.Layout(gtx, func(gtx C) D {
		m := recordWidget(gtx, func(gtx C) D {
			return layout.Inset{Top: 6, Bottom: 6, Left: 10, Right: 8}.Layout(gtx, func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						gtx.Constraints.Min.X = gtx.Dp(160)
						gtx.Constraints.Max.X = gtx.Dp(190)
						l := material.Body2(a.th, label)
						l.TextSize, l.Font.Weight, l.Color, l.MaxLines = unit.Sp(13), font.Medium, cText, 1
						return l.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: 6}.Layout),
					layout.Rigid(func(gtx C) D {
						sz := gtx.Dp(18)
						gChevron(gtx, sz, cMuted)
						return D{Size: image.Pt(sz, sz)}
					}),
				)
			})
		})
		r := image.Rectangle{Max: m.dims.Size}
		bg := buttonBG
		if s.langOpen || s.langDrop.Hovered() {
			bg = cSurface2
		}
		ring := buttonLine
		if s.langOpen {
			ring = cAccent
		}
		rad := gtx.Dp(9)
		paint.FillShape(gtx.Ops, bg, clip.UniformRRect(r, rad).Op(gtx.Ops))
		if fill, ok := langDownloadProgress(gtx); ok && s.langBusy != "" {
			cl := clip.UniformRRect(r, rad).Push(gtx.Ops)
			fw := int(float32(r.Max.X) * clamp(fill, 0, 1))
			paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x45), clip.Rect{Max: image.Pt(fw, r.Max.Y)}.Op())
			cl.Pop()
		}
		paint.FillShape(gtx.Ops, ring, clip.Stroke{Path: clip.UniformRRect(r, rad).Path(gtx.Ops), Width: 1}.Op())
		m.call.Add(gtx.Ops)
		return m.dims
	})
	if s.langOpen {
		menuW := max(d.Size.X, gtx.Dp(310))
		dx := d.Size.X - menuW
		m := op.Record(gtx.Ops)
		t := offset(gtx, dx, d.Size.Y+gtx.Dp(4))
		a.langMenu(gtx, menuW)
		t.Pop()
		op.Defer(gtx.Ops, m.Stop())
	}
	return d
}

func (a *App) langMenu(gtx C, w int) D {
	s := &a.settingsUI
	langs := i18n.Supported()
	mg := gtx
	mg.Constraints = layout.Constraints{Min: image.Pt(w, 0), Max: image.Pt(w, gtx.Dp(340))}
	m := recordWidget(mg, func(gtx C) D {
		s.langList.Axis = layout.Vertical
		return layout.Inset{Top: 6, Bottom: 6, Left: 6, Right: 6}.Layout(gtx, func(gtx C) D {
			return a.scroll(&s.langList).Layout(gtx, len(langs), func(gtx C, i int) D {
				lang := langs[i]
				installed := i18n.Installed(lang)
				active := i18n.Current() == lang
				btn := &s.languages[i]
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx C) D {
						return btn.Layout(gtx, func(gtx C) D {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							row := recordWidget(gtx, func(gtx C) D {
								return layout.Inset{Top: 7, Bottom: 7, Left: 8, Right: 8}.Layout(gtx, func(gtx C) D {
									return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
										layout.Flexed(1, func(gtx C) D {
											l := material.Body2(a.th, i18n.Name(lang))
											l.Color, l.TextSize, l.MaxLines = cText, unit.Sp(13), 1
											if active {
												l.Font.Weight = font.SemiBold
											}
											return l.Layout(gtx)
										}),
										layout.Rigid(func(gtx C) D {
											if installed {
												if !active {
													return D{}
												}
												sz := gtx.Dp(16)
												gCheck(gtx, sz, cAccent)
												return D{Size: image.Pt(sz, sz)}
											}
											sub := i18n.Pack(lang).SizeLabel
											downloading := s.langBusy == lang
											if downloading {
												if fill, ok := langDownloadProgress(gtx); ok {
													sub = fmt.Sprintf("Downloading %.0f%%", clamp(fill, 0, 1)*100)
												} else {
													sub = "Downloading…"
												}
											}
											return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
												layout.Rigid(func(gtx C) D {
													l := material.Caption(a.th, sub)
													l.Color, l.TextSize = cMuted, unit.Sp(11.5)
													return l.Layout(gtx)
												}),
												layout.Rigid(layout.Spacer{Width: 6}.Layout),
												layout.Rigid(func(gtx C) D {
													sz := gtx.Dp(15)
													gDownload(gtx, sz, cAccent)
													return D{Size: image.Pt(sz, sz)}
												}),
											)
										}),
									)
								})
							})
							r := image.Rectangle{Max: row.dims.Size}
							rad := gtx.Dp(8)
							switch {
							case s.langBusy == lang:
								paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x16), clip.UniformRRect(r, rad).Op(gtx.Ops))
								if fill, ok := langDownloadProgress(gtx); ok {
									cl := clip.UniformRRect(r, rad).Push(gtx.Ops)
									fw := int(float32(r.Max.X) * clamp(fill, 0, 1))
									paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x48), clip.Rect{Max: image.Pt(fw, r.Max.Y)}.Op())
									cl.Pop()
								}
							case active:
								paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x26), clip.UniformRRect(r, rad).Op(gtx.Ops))
							case btn.Hovered():
								paint.FillShape(gtx.Ops, cSurface2, clip.UniformRRect(r, rad).Op(gtx.Ops))
							}
							row.call.Add(gtx.Ops)
							return row.dims
						})
					}),
					layout.Rigid(func(gtx C) D {
						if !installed || lang == i18n.English {
							return D{}
						}
						return a.iconBtn(gtx, &s.langDelete[i], gDelete, false, "Delete "+i18n.Name(lang))
					}),
				)
			})
		})
	})
	r := image.Rectangle{Max: m.dims.Size}
	rad := gtx.Dp(12)
	block(gtx, r, rad)
	surface(gtx, r, rad)
	m.call.Add(gtx.Ops)
	return m.dims
}

// groupTitle is a quiet heading over a group of things.
func (a *App) groupTitle(gtx C, s string) D {
	return layout.Inset{Top: 4, Bottom: 10}.Layout(gtx, func(gtx C) D {
		l := material.Body2(a.th, trText(s))
		l.Color, l.TextSize, l.Font.Weight = cMuted, unit.Sp(12.5), font.SemiBold
		return l.Layout(gtx)
	})
}
