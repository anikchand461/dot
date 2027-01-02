package ui

import (
	"os"
	"path/filepath"
	"testing"

	"dot/internal/i18n"
)

func installUIPack(t *testing.T, lang i18n.Language, dictJSON string) {
	t.Helper()
	pdir := filepath.Join(i18n.Dir(), string(lang))
	if err := os.MkdirAll(pdir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pdir, "dict.json"), []byte(dictJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	if i18n.Pack(lang).FontURL != "" {
		if err := os.WriteFile(filepath.Join(pdir, "font.ttf"), []byte("ttf"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	i18n.LoadInstalled()
}

func TestRawDisplayTextPreservesUserContent(t *testing.T) {
	old := i18n.Current()
	i18n.SetDir(t.TempDir())
	t.Cleanup(func() {
		i18n.SetDir("")
		i18n.Set(old)
	})

	installUIPack(t, i18n.Bengali, `{"Settings":"সেটিংস"}`)
	installUIPack(t, i18n.Hindi, `{"Settings":"सेटिंग्स"}`)
	installUIPack(t, i18n.French, `{"Settings":"Paramètres"}`)
	installUIPack(t, i18n.Chinese, `{"Settings":"设置"}`)

	for _, lang := range []i18n.Language{i18n.Bengali, i18n.Hindi, i18n.French, i18n.Chinese} {
		i18n.Set(lang)
		for _, value := range []string{"Home", "Notebooks", "Settings"} {
			if got := textForDisplay(value, true); got != value {
				t.Errorf("%s raw value %q became %q", lang, value, got)
			}
		}
	}

	i18n.Set(i18n.Bengali)
	if got := textForDisplay("Settings", false); got != "সেটিংস" {
		t.Fatalf("Bengali UI label = %q", got)
	}
	i18n.Set(i18n.Hindi)
	if got := textForDisplay("Settings", false); got != "सेटिंग्स" {
		t.Fatalf("Hindi UI label = %q", got)
	}
	i18n.Set(i18n.French)
	if got := textForDisplay("Settings", false); got != "Paramètres" {
		t.Fatalf("French UI label = %q", got)
	}
	i18n.Set(i18n.Chinese)
	if got := textForDisplay("Settings", false); got != "设置" {
		t.Fatalf("Chinese UI label = %q", got)
	}
}
