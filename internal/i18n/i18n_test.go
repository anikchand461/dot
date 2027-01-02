package i18n

import (
	"os"
	"path/filepath"
	"testing"
)

func installTestPack(t *testing.T, lang Language, dictJSON string) {
	t.Helper()
	pdir := filepath.Join(Dir(), string(lang))
	if err := os.MkdirAll(pdir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pdir, "dict.json"), []byte(dictJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	if Pack(lang).FontURL != "" {
		if err := os.WriteFile(filepath.Join(pdir, "font.ttf"), []byte("ttf"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	LoadInstalled()
}

func TestLanguagePackInstallUseAndDelete(t *testing.T) {
	SetDir(t.TempDir())
	t.Cleanup(func() {
		SetDir("")
		Set(English)
	})

	// Before downloading, only English is installed; setting Hindi falls back to English.
	Set(Hindi)
	if Current() != English {
		t.Fatalf("expected English before install, got %q", Current())
	}

	installTestPack(t, Hindi, `{"Settings":"सेटिंग्स"}`)
	installTestPack(t, French, `{"Settings":"Paramètres"}`)
	installTestPack(t, Bengali, `{"Settings":"সেটিংস"}`)
	installTestPack(t, Chinese, `{"Settings":"设置"}`)

	Init("hi")
	if got := T("Settings"); got != "सेटिंग्स" {
		t.Fatalf("Hindi Settings = %q", got)
	}
	if got := TFor(French, "Settings"); got != "Paramètres" {
		t.Fatalf("French TFor Settings = %q", got)
	}
	if got := TFor(Bengali, "Settings"); got != "সেটিংস" {
		t.Fatalf("Bengali TFor Settings = %q", got)
	}
	if got := TFor(Chinese, "Settings"); got != "设置" {
		t.Fatalf("Chinese TFor Settings = %q", got)
	}
	if got := T("A string without a translation"); got != "A string without a translation" {
		t.Fatalf("fallback changed: %q", got)
	}

	// Deleting the active language resets back to English and prevents reuse.
	if err := DeletePack(Hindi); err != nil {
		t.Fatal(err)
	}
	if Installed(Hindi) {
		t.Fatal("Hindi still installed after DeletePack")
	}
	if Current() != English || T("Settings") != "Settings" {
		t.Fatalf("expected reset to English after deleting active pack, got %q / %q", Current(), T("Settings"))
	}
	Set(Hindi)
	if Current() != English {
		t.Fatal("deleted language should not be selectable")
	}
}
