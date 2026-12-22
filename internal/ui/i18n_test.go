package ui

import (
	"testing"

	"dot/internal/i18n"
)

func TestRawDisplayTextPreservesUserContent(t *testing.T) {
	old := i18n.Current()
	t.Cleanup(func() { i18n.Set(old) })

	for _, lang := range []i18n.Language{i18n.Hindi, i18n.French} {
		i18n.Set(lang)
		for _, value := range []string{"Home", "Notebooks", "Settings"} {
			if got := textForDisplay(value, true); got != value {
				t.Errorf("%s raw value %q became %q", lang, value, got)
			}
		}
	}

	i18n.Set(i18n.Hindi)
	if got := textForDisplay("Settings", false); got != "सेटिंग्स" {
		t.Fatalf("Hindi UI label = %q", got)
	}
	i18n.Set(i18n.French)
	if got := textForDisplay("Settings", false); got != "Paramètres" {
		t.Fatalf("French UI label = %q", got)
	}
}
