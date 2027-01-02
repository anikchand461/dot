package ui

import (
	"image"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	gioinput "gioui.org/io/input"
	giokey "gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"dot/internal/i18n"
	"dot/internal/settings"
	"dot/internal/update"
)

func useOnboardingVersion(t *testing.T) {
	t.Helper()
	old := update.Version
	update.Version = onboardingVersion
	t.Cleanup(func() {
		update.Version = old
		i18n.Init("")
	})
}

func TestOnboardingStartsForNewInstallAndUpgrade(t *testing.T) {
	useOnboardingVersion(t)
	t.Setenv("HOME", t.TempDir())
	for _, upgrade := range []bool{false, true} {
		a := shapeApp(t)
		a.home = true
		if upgrade {
			a.cfg.TourDone, a.cfg.HomeTourDone = true, true
		}
		a.startOnboarding()
		if !a.tourUI.on || !a.tourUI.onboarding {
			t.Fatalf("onboarding did not start (upgrade=%v)", upgrade)
		}
		if !a.tourUI.steps[0].welcome || !a.tourUI.steps[1].platform {
			t.Fatal("animated and platform welcome pages are missing")
		}
		if a.tourUI.steps[2].art != "write" {
			t.Fatal("writing page is missing after the platform welcome")
		}
		for _, step := range a.tourUI.steps {
			if step.language {
				t.Fatal("intro must not contain a language selection step")
			}
		}
	}
}

func TestOnboardingDoesNotOpenOnLaterUpdate(t *testing.T) {
	useOnboardingVersion(t)
	t.Setenv("HOME", t.TempDir())
	a := shapeApp(t)
	a.cfg.OnboardingVersion = onboardingVersion
	update.Version = "0.31.0"
	a.startOnboarding()
	if a.tourUI.on {
		t.Fatal("intro opened again on a later app update")
	}
}

func TestOnboardingLanguageIsSavedAndTranslated(t *testing.T) {
	useOnboardingVersion(t)
	t.Setenv("HOME", t.TempDir())
	i18n.SetDir(t.TempDir())
	t.Cleanup(func() {
		i18n.SetDir("")
		i18n.Set(i18n.English)
	})
	installUIPack(t, i18n.Hindi, `{"Settings":"सेटिंग्स"}`)
	installUIPack(t, i18n.French, `{"Settings":"Paramètres"}`)

	a := shapeApp(t)
	a.setLanguage(i18n.Hindi)
	if got := settings.Load().Language; got != "hi" {
		t.Fatalf("saved language = %q, want hi", got)
	}
	if got := trText("Settings"); got != "सेटिंग्स" {
		t.Fatalf("Hindi Settings = %q", got)
	}
	a.setLanguage(i18n.French)
	if got := trText("Settings"); got != "Paramètres" {
		t.Fatalf("French Settings = %q", got)
	}
}

func TestOnboardingCardsLayout(t *testing.T) {
	useOnboardingVersion(t)
	t.Setenv("HOME", t.TempDir())
	a := shapeApp(t)
	a.home = true
	a.startOnboarding()
	win, err := headless.NewWindow(1200, 900)
	if err != nil {
		t.Skip(err)
	}
	var router gioinput.Router
	for i := range a.tourUI.steps {
		a.tourUI.step = i
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: time.Now(),
			Constraints: layout.Exact(image.Pt(1200, 900)), Source: router.Source()}
		a.tour(gtx)
		router.Frame(&ops)
		win.Frame(&ops)
	}
}

func TestWelcomeLayoutPausesNormalUI(t *testing.T) {
	useOnboardingVersion(t)
	t.Setenv("HOME", t.TempDir())
	a := shapeApp(t)
	a.startOnboarding()
	win, err := headless.NewWindow(1200, 900)
	if err != nil {
		t.Skip(err)
	}
	var router gioinput.Router
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: time.Now(),
		Constraints: layout.Exact(image.Pt(1200, 900)), Source: router.Source()}
	a.layout(gtx)
	router.Frame(&ops)
	win.Frame(&ops)
	if !a.welcomeActive() {
		t.Fatal("full-screen welcome did not remain active in the app layout")
	}
}

func TestOnboardingStaysVisibleAcrossHomeAndNotebook(t *testing.T) {
	useOnboardingVersion(t)
	t.Setenv("HOME", t.TempDir())
	a := shapeApp(t)
	a.home = true
	a.startOnboarding()
	a.home = false
	a.syncOnboardingPage()
	if a.tourUI.home {
		t.Fatal("onboarding stayed tied to Home after opening a notebook")
	}
	a.home = true
	a.syncOnboardingPage()
	if !a.tourUI.home {
		t.Fatal("onboarding did not follow the user back to Home")
	}
}

func TestOnboardingWelcomeHandsOffToWritingAndHome(t *testing.T) {
	useOnboardingVersion(t)
	t.Setenv("HOME", t.TempDir())
	a := shapeApp(t)
	a.home = false
	a.startOnboarding()
	if !a.welcomeActive() || !a.tourUI.steps[a.tourUI.step].welcome {
		t.Fatal("onboarding did not open with the animated welcome")
	}
	oldMotion := motionOff
	motionOff = false
	t.Cleanup(func() { motionOff = oldMotion })
	a.welcomePage(C{}, a.tourUI.steps[0], welcomeSplashFor)
	if a.tourUI.step != 0 {
		t.Fatal("first page advanced automatically without input")
	}
	a.tourNext()
	if !a.welcomeActive() || !a.tourUI.steps[a.tourUI.step].platform {
		t.Fatal("manual navigation did not continue to the platform page")
	}
	a.tourNext()
	if !a.welcomeActive() || a.tourUI.steps[a.tourUI.step].art != "write" {
		t.Fatal("platform page did not hand off to the writing page")
	}
	for a.tourUI.step < len(a.tourUI.steps)-1 {
		a.tourNext()
	}
	if a.tourUI.steps[a.tourUI.step].art != "finish" {
		t.Fatal("onboarding did not end with the finish page")
	}
	a.tourNext()
	if !a.tourUI.outro || !a.tourUI.on {
		t.Fatal("final page did not start the shutter transition")
	}
	motionOff = true
	a.welcomeOutro(C{Constraints: layout.Exact(image.Pt(1200, 900)), Ops: new(op.Ops)})
	if a.tourUI.on || !a.home {
		t.Fatal("finishing the shutter transition did not open Home")
	}
}

func TestReplayOnboardingIgnoresSavedVersion(t *testing.T) {
	useOnboardingVersion(t)
	t.Setenv("HOME", t.TempDir())
	a := shapeApp(t)
	a.cfg.OnboardingVersion = onboardingVersion
	a.replayOnboarding()
	if !a.welcomeActive() || !a.tourUI.steps[a.tourUI.step].welcome {
		t.Fatal("replay did not open the animated intro despite the saved version")
	}
}

func TestOnboardingFinishesOnceAndAccountCanBeSkipped(t *testing.T) {
	useOnboardingVersion(t)
	t.Setenv("HOME", t.TempDir())
	a := shapeApp(t)
	a.startOnboarding()
	a.tourUI.step = len(a.tourUI.steps) - 2
	if !a.tourUI.steps[a.tourUI.step].account {
		t.Fatal("account step is missing")
	}
	a.tourNext() // Skip for now: continue without starting Google sign-in.
	if !a.tourUI.on || a.tourUI.step != len(a.tourUI.steps)-1 {
		t.Fatal("skipping Google sign-in did not continue to the final card")
	}
	a.endTour()
	if !a.tourUI.outro {
		t.Fatal("skipping onboarding did not start the Home transition")
	}
	oldMotion := motionOff
	motionOff = true
	t.Cleanup(func() { motionOff = oldMotion })
	a.welcomeOutro(C{Constraints: layout.Exact(image.Pt(1200, 900)), Ops: new(op.Ops)})
	if a.tourUI.on {
		t.Fatal("onboarding remained open after the skip transition")
	}
	if got := settings.Load().OnboardingVersion; got != onboardingVersion {
		t.Fatalf("saved onboarding version = %q", got)
	}
	a.cfg.OnboardingVersion = ""
	a.startOnboarding()
	if a.tourUI.on {
		t.Fatal("onboarding appeared again after being completed")
	}
}

func TestOnboardingOutroHandsOffToHomeInSameFrame(t *testing.T) {
	useOnboardingVersion(t)
	t.Setenv("HOME", t.TempDir())
	a := shapeApp(t)
	a.replayOnboarding()
	a.tourUI.step = len(a.tourUI.steps) - 1
	a.tourUI.outro = true
	a.tourUI.outroAt = time.Now().Add(-welcomeOutroFor)
	win, err := headless.NewWindow(1200, 900)
	if err != nil {
		t.Skip(err)
	}
	var router gioinput.Router
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: time.Now(),
		Constraints: layout.Exact(image.Pt(1200, 900)), Source: router.Source()}
	a.layout(gtx)
	router.Frame(&ops)
	win.Frame(&ops)
	if a.tourUI.on || a.welcomeActive() || !a.home {
		t.Fatal("outro did not hand off to Home in the same frame")
	}
}

func TestOnboardingOutroAnimationFrames(t *testing.T) {
	useOnboardingVersion(t)
	t.Setenv("HOME", t.TempDir())
	a := shapeApp(t)
	a.replayOnboarding()
	a.tourUI.step = len(a.tourUI.steps) - 1
	a.tourUI.outro = true
	win, err := headless.NewWindow(1200, 900)
	if err != nil {
		t.Skip(err)
	}
	var router gioinput.Router
	for _, since := range []time.Duration{0, 100 * time.Millisecond, 550 * time.Millisecond, time.Second} {
		now := time.Now()
		a.tourUI.outroAt = now.Add(-since)
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: now,
			Constraints: layout.Exact(image.Pt(1200, 900)), Source: router.Source()}
		a.welcomeOutro(gtx)
		router.Frame(&ops)
		win.Frame(&ops)
		if !a.tourUI.on || !a.tourUI.outro {
			t.Fatalf("outro ended before its duration: since=%v", since)
		}
	}
}

func TestOnboardingFinalAnimationFrames(t *testing.T) {
	useOnboardingVersion(t)
	t.Setenv("HOME", t.TempDir())
	a := shapeApp(t)
	a.replayOnboarding()
	a.tourUI.step = len(a.tourUI.steps) - 1
	win, err := headless.NewWindow(1200, 900)
	if err != nil {
		t.Skip(err)
	}
	var router gioinput.Router
	for _, since := range []time.Duration{time.Millisecond, 20 * time.Millisecond, 100 * time.Millisecond, time.Second} {
		now := time.Now()
		a.tourUI.stepAt = now.Add(-since)
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: now,
			Constraints: layout.Exact(image.Pt(1200, 900)), Source: router.Source()}
		a.tour(gtx)
		router.Frame(&ops)
		win.Frame(&ops)
	}
}

func TestOnboardingGoogleNextAdvancesWithoutClosing(t *testing.T) {
	useOnboardingVersion(t)
	t.Setenv("HOME", t.TempDir())
	a := shapeApp(t)
	a.startOnboarding()
	a.tourUI.step = len(a.tourUI.steps) - 2
	if !a.tourUI.steps[a.tourUI.step].account {
		t.Fatal("Google account step is missing")
	}
	a.tourUI.next.Click()
	a.tourClicks(C{Ops: new(op.Ops), Now: time.Now()})
	if a.tourUI.step != len(a.tourUI.steps)-1 {
		t.Fatalf("Google Next step = %d, want final page", a.tourUI.step)
	}
	if !a.tourUI.on || a.tourUI.outro {
		t.Fatal("Google Next closed the intro instead of opening the final page")
	}
}

func TestOnboardingGoogleLoginDoesNotOpenHomeFirst(t *testing.T) {
	useOnboardingVersion(t)
	t.Setenv("HOME", t.TempDir())
	a := shapeApp(t)
	a.startOnboarding()
	a.tourUI.step = len(a.tourUI.steps) - 2
	// Simulate an already-pending login so the test never opens a browser or
	// starts network work. The intro must remain visible while it waits.
	a.signCancel = func() {}
	a.tourUI.accountSignIn.Click()
	a.tourClicks(C{Ops: new(op.Ops), Now: time.Now()})
	if !a.tourUI.on || a.tourUI.outro || !a.tourUI.signInFromIntro {
		t.Fatalf("Google login closed the intro or started the Home transition: on=%v outro=%v fromIntro=%v step=%d", a.tourUI.on, a.tourUI.outro, a.tourUI.signInFromIntro, a.tourUI.step)
	}
}

func TestOnboardingSingleKeyActionPerFrame(t *testing.T) {
	useOnboardingVersion(t)
	t.Setenv("HOME", t.TempDir())
	a := shapeApp(t)
	a.replayOnboarding()
	a.tourUI.step = len(a.tourUI.steps) - 2
	var router gioinput.Router
	frame := func() {
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: time.Now(),
			Constraints: layout.Exact(image.Pt(1200, 900)), Source: router.Source()}
		a.welcomeKeys(gtx)
		router.Frame(&ops)
	}
	frame()
	router.Queue(giokey.Event{Name: giokey.NameReturn, State: giokey.Press}, giokey.Event{Name: giokey.NameEnter, State: giokey.Press})
	frame()
	if a.tourUI.step != len(a.tourUI.steps)-1 || a.tourUI.outro {
		t.Fatalf("one key frame advanced twice: step=%d outro=%v", a.tourUI.step, a.tourUI.outro)
	}
}

func TestOnboardingArrowKeysNavigate(t *testing.T) {
	useOnboardingVersion(t)
	t.Setenv("HOME", t.TempDir())
	a := shapeApp(t)
	a.replayOnboarding()
	var router gioinput.Router
	frame := func() {
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: time.Now(),
			Constraints: layout.Exact(image.Pt(1200, 900)), Source: router.Source()}
		a.welcomeKeys(gtx)
		router.Frame(&ops)
	}
	press := func(name giokey.Name) {
		router.Queue(giokey.Event{Name: name, State: giokey.Press})
		frame()
		frame()
	}
	frame() // register the key filters before queuing events
	press(giokey.NameRightArrow)
	if a.tourUI.step != 1 {
		t.Fatalf("Right Arrow step = %d, want 1", a.tourUI.step)
	}
	press(giokey.NameLeftArrow)
	if a.tourUI.step != 0 {
		t.Fatalf("Left Arrow step = %d, want 0", a.tourUI.step)
	}
	press(giokey.NameLeftArrow)
	if a.tourUI.step != 0 {
		t.Fatalf("Left Arrow moved before the first page: step = %d", a.tourUI.step)
	}
}
