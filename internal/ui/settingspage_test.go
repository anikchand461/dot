package ui

import (
	"image"
	"testing"
	"time"

	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"

	"dot/internal/document"
	"dot/internal/settings"
	"dot/internal/stats"
)

// Each control on the Settings page changes its setting, and it's kept.
func TestSettingsPage(t *testing.T) {
	defer func() { applyTheme(false, nil); motionOff = false }()
	k := newKeyApp(t, document.New())
	a := k.App
	var r input.Router
	now := time.Now()
	frame := func() {
		var ops op.Ops
		now = now.Add(20 * time.Millisecond)
		gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: now, Constraints: layout.Exact(image.Pt(1100, 4000)), Source: r.Source()}
		a.settingsClicks(gtx)
		a.handleClicks(gtx)
		a.settingsView(gtx)
		r.Frame(&ops)
	}
	a.home = true
	a.openSettings()
	frame()
	if a.homePage() != "settings" {
		t.Fatal("not on Settings")
	}
	s := &a.settingsUI
	click := func(c *widget.Clickable) { c.Click(); frame() }
	click(&s.light)
	click(&s.xopp)
	click(&s.byName)
	click(&s.saves[2])
	got := settings.Load()
	if !lightTheme || got.Theme != "light" || got.NewFormat != "xopp" || !got.SortByName || !a.homeUI.byName || got.AutosaveSecs != 60 {
		t.Fatalf("not kept: %+v", got)
	}
	if a.autosaveEvery() != time.Minute {
		t.Error("autosave", a.autosaveEvery())
	}
	a.cv.Ink.Sensitivity, a.cv.SnapShapes = 0.25, false // moved in the pen panel or here
	frame()
	if got = settings.Load(); got.Sensitivity != 0.25 || got.SnapShapes {
		t.Error("the writing settings weren't kept")
	}

	// Reset asks twice, and leaves what isn't a preference.
	a.cfg.SaveDir = t.TempDir()
	dir := a.cfg.SaveDir
	click(&s.reset)
	if a.cfg.NewFormat != "xopp" {
		t.Fatal("reset without asking")
	}
	click(&s.reset)
	got = settings.Load()
	if lightTheme || got.NewFormat == "xopp" || got.SortByName || got.AutosaveSecs != 0 || !got.SnapShapes {
		t.Errorf("not reset: %+v", got)
	}
	if got.SaveDir != dir || !got.TourDone {
		t.Error("reset lost the notebook folder or the tour")
	}

	// Leaving: the notebooks again.
	a.openFolder(a.cfg.Dir())
	if a.homePage() != "notebooks" {
		t.Error("still on", a.homePage())
	}
	// From a notebook, the key opens it.
	a.home = false
	k.press(kSC, ",")
	if !a.home || a.homePage() != "settings" {
		t.Error("the key didn't open Settings")
	}
}

func TestPagesReplaceEachOther(t *testing.T) {
	k := newKeyApp(t, document.New())
	a := k.App
	a.home = true
	for _, p := range []struct {
		open func()
		name string
	}{{a.openStats, "analytics"}, {a.openBoard, "leaderboard"}, {a.openSettings, "settings"}, {a.openStats, "analytics"}, {a.openSettings, "settings"}} {
		p.open()
		if a.homePage() != p.name {
			t.Errorf("on %s, want %s", a.homePage(), p.name)
		}
	}
}

// Buttons ease towards hovered and back, then rest (no frames asked for,
// nothing remembered); with animations off they snap.
func TestMotion(t *testing.T) {
	defer func() { motionOff = false }()
	a := &App{}
	var c widget.Clickable
	var r input.Router
	now := time.Now()
	gtx := func() C {
		now = now.Add(16 * time.Millisecond)
		return layout.Context{Ops: new(op.Ops), Now: now, Source: r.Source()}
	}
	last := float32(0)
	for i := range 30 {
		_, _, on := a.motion(gtx(), &c, true)
		if on < last || i == 2 && (on <= 0 || on >= 1) {
			t.Fatalf("frame %d: %v after %v", i, on, last)
		}
		last = on
	}
	if last != 1 {
		t.Fatal("never arrived:", last)
	}
	for range 30 {
		a.motion(gtx(), &c, false)
	}
	if len(a.moves) != 0 {
		t.Error("a resting button is still remembered")
	}
	motionOff = true
	if _, _, on := a.motion(gtx(), &c, true); on != 1 {
		t.Error("animations off, but it eased:", on)
	}
}

func TestNotices(t *testing.T) {
	for el, want := range map[time.Duration]float32{0: 0, noticeIn: 1, noticeIn + time.Second: 1, noticeIn + 2*time.Second + noticeOut: 0} {
		if got := inView(el, 2*time.Second); got != want {
			t.Errorf("%v in: %v, want %v", el, got, want)
		}
	}
	// A badge comes, stays a while and goes; not at all if turned off.
	k := newKeyApp(t, document.New())
	a := k.App
	a.home = true
	now := time.Now()
	a.pops, a.popAt = []stats.Badge{stats.Badges[0]}, now
	for range 60 {
		now = now.Add(100 * time.Millisecond)
		var ops op.Ops
		a.notices(layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: now, Constraints: layout.Exact(image.Pt(900, 600))})
	}
	if len(a.pops) != 0 {
		t.Error("the badge never left")
	}
}

// A page nobody is touching asks for no frames.
func TestPagesRest(t *testing.T) {
	k := newKeyApp(t, document.New())
	a := k.App
	a.home = true
	for _, open := range []func(){a.leavePages, func() { a.homeUI.gallery = true }, a.openBoard, a.openSettings} {
		a.leavePages()
		open()
		var r input.Router
		now := time.Now()
		for range 60 {
			now = now.Add(20 * time.Millisecond)
			var ops op.Ops
			gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: now, Constraints: layout.Exact(image.Pt(1280, 860)), Source: r.Source()}
			a.homeClicks(gtx)
			a.homeView(gtx)
			a.notices(gtx)
			r.Frame(&ops)
		}
		var at time.Time
		for range 3 {
			now = now.Add(20 * time.Millisecond)
			var ops op.Ops
			r.WakeupTime() // forget earlier requests
			gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: now, Constraints: layout.Exact(image.Pt(1280, 860)), Source: r.Source()}
			a.homeView(gtx)
			a.notices(gtx)
			r.Frame(&ops)
			at = now.Add(time.Hour)
			if w, ok := r.WakeupTime(); ok {
				at = w
			}
		}
		if wait := at.Sub(now); wait < 500*time.Millisecond {
			t.Errorf("%s asks for a frame in %v", a.homePage(), wait)
		}
	}
}
