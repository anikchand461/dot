// Package i18n provides the app's small, self-contained localization layer
// with on-demand downloadable language packs so extra fonts and dictionaries
// do not bloat the app binary.
package i18n

import "sync"

// Language is a supported app language.
type Language string

const (
	English  Language = "en"
	Spanish  Language = "es"
	French   Language = "fr"
	German   Language = "de"
	Bengali  Language = "bn"
	Hindi    Language = "hi"
	Chinese  Language = "zh"
	Japanese Language = "ja"
	Korean   Language = "ko"
)

var (
	current = struct {
		sync.RWMutex
		lang Language
	}{lang: English}

	dictMu       sync.RWMutex
	dictionaries = map[Language]map[string]string{}
)

// Supported returns the languages offered by the app, in display order.
func Supported() []Language {
	return []Language{English, Spanish, French, German, Bengali, Hindi, Chinese, Japanese, Korean}
}

// Valid reports whether lang is a known language.
func Valid(lang Language) bool {
	for _, supported := range Supported() {
		if lang == supported {
			return true
		}
	}
	return false
}

// Parse converts a saved language value, defaulting to English.
func Parse(value string) Language {
	lang := Language(value)
	if !Valid(lang) {
		return English
	}
	return lang
}

// Init loads any installed language packs from disk and sets the process-wide
// language from a saved preference (defaulting to English if not installed).
func Init(value string) {
	LoadInstalled()
	Set(Parse(value))
}

// Set changes the process-wide language if its pack is installed (English is
// always installed); otherwise it falls back to English.
func Set(lang Language) {
	if !Valid(lang) || !Installed(lang) {
		lang = English
	}
	current.Lock()
	current.lang = lang
	current.Unlock()
}

// Current returns the active language.
func Current() Language {
	current.RLock()
	defer current.RUnlock()
	return current.lang
}

// Name returns the language's native name with its English name for selectors.
func Name(lang Language) string {
	switch lang {
	case Spanish:
		return "Español (Spanish)"
	case French:
		return "Français (French)"
	case German:
		return "Deutsch (German)"
	case Bengali:
		return "বাংলা (Bengali)"
	case Hindi:
		return "हिन्दी (Hindi)"
	case Chinese:
		return "中文 (Chinese)"
	case Japanese:
		return "日本語 (Japanese)"
	case Korean:
		return "한국어 (Korean)"
	default:
		return "English"
	}
}

// T translates a UI string. English is the fallback for missing translations.
func T(s string) string { return TFor(Current(), s) }

// TFor translates a UI string for a specific language.
func TFor(lang Language, s string) string {
	if !Valid(lang) || lang == English || s == "" {
		return s
	}
	dictMu.RLock()
	translated := dictionaries[lang][s]
	dictMu.RUnlock()
	if translated != "" {
		return translated
	}
	return s
}
