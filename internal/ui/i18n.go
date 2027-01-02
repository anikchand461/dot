package ui

import (
	"context"
	"sync"

	"gioui.org/op"

	"dot/internal/canvas"
	"dot/internal/i18n"
	"dot/internal/menubar"
	"dot/internal/settings"
)

var langDL struct {
	sync.Mutex
	active          bool
	progress, shown float32
}

// langDownloadProgress returns the eased [0, 1] fill fraction while a
// language pack is downloading, matching updateProgress.
func langDownloadProgress(gtx C) (float32, bool) {
	langDL.Lock()
	defer langDL.Unlock()
	if !langDL.active {
		return 0, false
	}
	if d := langDL.progress - langDL.shown; d < 0.002 && d > -0.002 {
		langDL.shown = langDL.progress
	} else {
		langDL.shown += d * 0.2
		gtx.Execute(op.InvalidateCmd{})
	}
	return langDL.shown, true
}

// trText is used at UI render boundaries. Notebook content and user-entered
// text are not passed through it; only interface strings are localized.
func trText(s string) string { return i18n.T(s) }

// textForDisplay keeps runtime values verbatim when raw is true. UI callers
// pass false; dynamic callers use the raw rendering helpers or pass true.
func textForDisplay(s string, raw bool) string {
	if raw {
		return s
	}
	return trText(s)
}

func (a *App) refreshLanguageFonts() {
	canvas.SetExtraFontFiles(i18n.InstalledFontPaths())
	a.th.Shaper = canvas.NewShaper()
	if a.pane != nil {
		a.pane.th.Shaper = a.th.Shaper
	}
}

// setLanguage changes the language for the whole app and saves the choice.
// Only installed language packs (or English) can be activated.
func (a *App) setLanguage(lang i18n.Language) {
	if !i18n.Valid(lang) || !i18n.Installed(lang) {
		return
	}
	a.cfg.Language = string(lang)
	i18n.Set(lang)
	menubar.Refresh()
	settings.Save(a.collectSettings())
	if a.pane != nil {
		a.pane.cfg.Language = a.cfg.Language
	}
}

// downloadLanguage downloads a language pack in the background, refreshes the
// UI shaper with its font, and activates the language when ready.
func (a *App) downloadLanguage(lang i18n.Language) {
	s := &a.settingsUI
	if lang == i18n.English || s.langBusy != "" {
		return
	}
	if i18n.Installed(lang) {
		a.setLanguage(lang)
		return
	}
	s.langBusy = lang
	langDL.Lock()
	langDL.active, langDL.progress, langDL.shown = true, 0.04, 0
	langDL.Unlock()
	a.notify("Downloading " + i18n.Name(lang) + " (" + i18n.Pack(lang).SizeLabel + ")…")
	go func() {
		err := i18n.DownloadPackProgress(context.Background(), lang, func(p float32) {
			langDL.Lock()
			langDL.progress = p
			langDL.Unlock()
			a.redraw()
		})
		a.results <- func() {
			s.langBusy = ""
			langDL.Lock()
			langDL.active = false
			langDL.Unlock()
			if err != nil {
				a.notify("Couldn't download " + i18n.Name(lang) + ": " + err.Error())
				return
			}
			a.refreshLanguageFonts()
			a.setLanguage(lang)
			a.notify(i18n.Name(lang) + " ready")
		}
		a.redraw()
	}()
}

// deleteLanguage removes a downloaded language pack from disk and switches
// back to English if it was active.
func (a *App) deleteLanguage(lang i18n.Language) {
	if lang == i18n.English {
		return
	}
	if err := i18n.DeletePack(lang); err != nil {
		a.notify("Couldn't remove " + i18n.Name(lang) + ": " + err.Error())
		return
	}
	a.refreshLanguageFonts()
	if a.cfg.Language == string(lang) || !i18n.Installed(i18n.Current()) {
		a.setLanguage(i18n.English)
	}
	menubar.Refresh()
	a.notify(i18n.Name(lang) + " deleted")
}
