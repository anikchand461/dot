package i18n

import "testing"

func TestTForUsesRequestedLanguage(t *testing.T) {
	Init("hi")
	if got := TFor(French, "Settings"); got != "Paramètres" {
		t.Fatalf("French TFor Settings = %q", got)
	}
	if got := T("Settings"); got != "सेटिंग्स" {
		t.Fatalf("current language changed: %q", got)
	}
}

func TestLanguageTranslationAndFallback(t *testing.T) {
	Init("hi")
	if got := T("Settings"); got != "सेटिंग्स" {
		t.Fatalf("Hindi Settings = %q", got)
	}
	if got := T("A string without a translation"); got != "A string without a translation" {
		t.Fatalf("fallback changed: %q", got)
	}
	Init("fr")
	if got := T("Settings"); got != "Paramètres" {
		t.Fatalf("French Settings = %q", got)
	}
	Init("")
	if Current() != English || T("Settings") != "Settings" {
		t.Fatal("empty preference did not restore English")
	}
}
