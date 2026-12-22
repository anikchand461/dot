package ui

import (
	"dot/internal/i18n"
	"dot/internal/menubar"
	"dot/internal/settings"
)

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

// setLanguage changes the language for the whole app and saves the choice.
func (a *App) setLanguage(lang i18n.Language) {
	if !i18n.Valid(lang) {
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
