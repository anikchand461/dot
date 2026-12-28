package ui

import (
	"image"
	"testing"
	"time"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"dot/internal/canvas"
	inp "dot/internal/input"
	"dot/internal/settings"
)

func newPhoneInteractionApp(t *testing.T) (*App, *input.Router) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("DOT_SERVER_URL", "http://127.0.0.1:9")
	t.Setenv("DOT_GOOGLE_CLIENT_ID", "test.apps.googleusercontent.com")
	cfg := settings.Default()
	cfg.TourDone, cfg.HomeTourDone, cfg.AccountIntroDone, cfg.SearchIntroDone = true, true, true, true
	settings.Save(cfg)
	oldScale := uiScale
	setUIScale(0)
	t.Cleanup(func() { setUIScale(oldScale) })
	th := material.NewTheme()
	th.Shaper = canvas.Shaper()
	a := newApp(new(app.Window), th, nil, inp.NewProvider(), Options{})
	a.cfg = cfg
	a.w, a.isPane, a.home = nil, true, true
	a.cfg.SaveDir = t.TempDir()
	a.scanNotes()
	return a, new(input.Router)
}

func phoneInteractionFrame(a *App, r *input.Router, size image.Point) {
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: time.Now(),
		Constraints: layout.Exact(size), Source: r.Source()}
	a.drainResults()
	if a.home {
		a.homeClicks(gtx)
		a.homeView(gtx)
	} else {
		a.handleClicks(gtx)
		a.canvasArea(gtx)
	}
	r.Frame(&ops)
}

func phoneInteractionTap(r *input.Router, at f32.Point) {
	r.Queue(
		pointer.Event{Kind: pointer.Press, Source: pointer.Touch, PointerID: 1, Buttons: pointer.ButtonPrimary, Position: at},
		pointer.Event{Kind: pointer.Release, Source: pointer.Touch, PointerID: 1, Position: at},
	)
}

func TestPhoneBottomNavigation(t *testing.T) {
	a, r := newPhoneInteractionApp(t)
	size := image.Pt(412, 915)
	phoneInteractionFrame(a, r, size)

	// Unified 5-slot floating pill bar (Home, Notes, +, Templates, More) at y=876.
	phoneInteractionTap(r, f32.Pt(130, 876)) // Notes
	for range 3 {
		phoneInteractionFrame(a, r, size)
	}
	if !a.phone.notesView {
		t.Fatal("Notes tab did not open the notes view")
	}

	phoneInteractionTap(r, f32.Pt(282, 876)) // Templates
	for range 3 {
		phoneInteractionFrame(a, r, size)
	}
	if !a.homeUI.gallery {
		t.Fatal("Templates tab did not open the template gallery")
	}

	phoneInteractionTap(r, f32.Pt(358, 876)) // More
	for range 3 {
		phoneInteractionFrame(a, r, size)
	}
	if !a.phone.drawer {
		t.Fatal("More tab did not open the navigation drawer")
	}
}

func TestPhoneFABCreatesNotebook(t *testing.T) {
	a, r := newPhoneInteractionApp(t)
	size := image.Pt(412, 915)
	phoneInteractionFrame(a, r, size)

	// Centered + pill inside the unified bottom navigation bar.
	phoneInteractionTap(r, f32.Pt(206, 876))
	for range 3 {
		phoneInteractionFrame(a, r, size)
	}
	if a.home {
		t.Fatal("FAB did not create and open a notebook")
	}
}

func TestPhoneTopBarAndToolButtons(t *testing.T) {
	a, r := newPhoneInteractionApp(t)
	a.home = false
	a.setDocument(newPresets()[0].build(), "")
	a.cv.Tool = canvas.Select
	a.cfg.KeepButtons = false
	size := image.Pt(412, 915)
	phoneInteractionFrame(a, r, size)

	// The menu is the last 40dp target in the full-width top app bar (below 14dp safe area).
	phoneInteractionTap(r, f32.Pt(375, 41))
	phoneInteractionFrame(a, r, size)
	if !a.showMenu {
		t.Fatal("top-bar menu button did not open the menu")
	}

	a.showMenu = false
	phoneInteractionFrame(a, r, size)
	// The compact tray opens Tools; the drawer contains every tool.
	a.phone.workspaceBtn.Click()
	phoneInteractionFrame(a, r, size)
	if !a.phone.workspaceDrawer {
		t.Fatal("Tools button did not open the workspace drawer")
	}
	a.tools[1].Click()
	phoneInteractionFrame(a, r, size)
	if a.cv.Tool != canvas.Pen {
		t.Fatalf("Pen tool button selected %v, want Pen", a.cv.Tool)
	}
	if a.phone.workspaceDrawer {
		t.Fatal("workspace drawer stayed open after choosing a tool")
	}
}

func TestPhoneDrawerResetsOnWideLayout(t *testing.T) {
	a, r := newPhoneInteractionApp(t)
	a.phone.drawer, a.phone.drawerAlpha = true, 1
	phoneInteractionFrame(a, r, image.Pt(900, 915))
	if a.phone.drawer || a.phone.drawerAlpha != 0 {
		t.Fatal("phone drawer remained active after resizing to a wide layout")
	}
}

func TestPhoneBottomBarsStayBounded(t *testing.T) {
	a, r := newPhoneInteractionApp(t)
	a.home = false
	a.setDocument(newPresets()[0].build(), "")
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: time.Now(),
		Constraints: layout.Constraints{Max: image.Pt(396, 915)}, Source: r.Source()}

	tray := recordWidget(gtx, a.phoneToolTray).dims.Size
	if tray.X > 412 || tray.Y > 60 {
		t.Fatalf("phone tool tray is %v, want a bounded compact tray", tray)
	}
	zoom := recordWidget(gtx, a.phonePageZoom).dims.Size
	if zoom.X > 412 || zoom.Y > 56 {
		t.Fatalf("phone page/zoom bar is %v, want a bounded compact bar", zoom)
	}

	sheet := recordWidget(gtx, func(gtx C) D {
		return a.phoneSelectionBar(gtx, canvas.SelStyle{Strokes: true, Rects: true, Fills: true})
	}).dims.Size
	if sheet.X > 412 || sheet.Y > 220 {
		t.Fatalf("phone selection sheet is %v, want a compact bounded sheet", sheet)
	}
}

func TestPhonePenFlow(t *testing.T) {
	a, r := newPhoneInteractionApp(t)
	a.home = false
	a.setDocument(newPresets()[0].build(), "")
	a.cv.Tool = canvas.Select
	size := image.Pt(412, 915)
	phoneInteractionFrame(a, r, size)

	a.phone.workspaceBtn.Click()
	phoneInteractionFrame(a, r, size)
	a.tools[1].Click()
	phoneInteractionFrame(a, r, size)
	if a.cv.Tool != canvas.Pen || !a.showStyle || a.quickState.penStage != 0 {
		t.Fatal("tapping Pen did not open the pen picker")
	}

	a.penStyles[1].Click()
	phoneInteractionFrame(a, r, size)
	if a.quickState.penStage != 1 {
		t.Fatal("choosing a pen did not open colors and width")
	}
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: time.Now(),
		Constraints: layout.Constraints{Max: image.Pt(384, 200)}, Source: r.Source()}
	dims := recordWidget(gtx, a.phonePenStyle).dims.Size
	if dims.X > 384 || dims.Y > 140 {
		t.Fatalf("phone pen color/width panel is %v, want a bounded two-row panel", dims)
	}
}

func TestPhoneFocusButton(t *testing.T) {
	a, r := newPhoneInteractionApp(t)
	a.home = false
	a.setDocument(newPresets()[0].build(), "")
	a.cfg.KeepButtons = true
	size := image.Pt(412, 915)
	phoneInteractionFrame(a, r, size)

	// Focus mode lives in the top-bar menu on a phone.
	a.showMenu = true
	phoneInteractionFrame(a, r, size)
	a.phone.focusMenuBtn.Click()
	phoneInteractionFrame(a, r, size)
	if !a.focus {
		t.Fatal("menu Focus mode did not enter phone focus mode")
	}

	// Focus mode leaves a labelled Controls button at the top-right.
	phoneInteractionTap(r, f32.Pt(370, 37))
	phoneInteractionFrame(a, r, size)
	if a.focus {
		t.Fatal("Controls button did not restore the phone bars")
	}
}

func TestPhoneNotebookLongPressOpensMenu(t *testing.T) {
	a, r := newPhoneInteractionApp(t)
	n := &noteInfo{path: "Test.dot", name: "Test", mod: time.Now()}
	a.homeUI.all = []*noteInfo{n}
	a.homeUI.notes = []*noteInfo{n}

	frame := func() {
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: time.Now(),
			Constraints: layout.Exact(image.Pt(412, 100)), Source: r.Source()}
		a.noteMenuClicks(gtx)
		a.noteRow(gtx, n, 412)
		r.Frame(&ops)
	}
	frame() // register the notebook's touch target

	// A normal tap must not open the notebook actions.
	at := f32.Pt(50, 50)
	r.Queue(
		pointer.Event{Kind: pointer.Press, Source: pointer.Touch, PointerID: 1, Buttons: pointer.ButtonPrimary, Position: at},
		pointer.Event{Kind: pointer.Release, Source: pointer.Touch, PointerID: 1, Position: at},
	)
	frame()
	if a.homeUI.noteMenu.path != "" {
		t.Fatal("a normal notebook tap opened the actions menu")
	}

	// Hold the same notebook; aging the hold deadline avoids a slow test.
	r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Touch, PointerID: 2, Buttons: pointer.ButtonPrimary, Position: at})
	frame()
	if a.homeUI.hold.n != n {
		t.Fatal("touch press was not tracked as a notebook hold")
	}
	a.homeUI.hold.since = time.Now().Add(-holdFor)
	frame()
	if a.homeUI.noteMenu.path != n.path {
		t.Fatal("long press did not open the notebook actions menu")
	}
}

func TestPhoneInlineSearchOverlay(t *testing.T) {
	a, r := newPhoneInteractionApp(t)
	size := image.Pt(412, 915)
	phoneInteractionFrame(a, r, size)

	// 1. Tap the Home search bar to open inline search (offset by 14dp safe area).
	phoneInteractionTap(r, f32.Pt(180, 126))
	for range 3 {
		phoneInteractionFrame(a, r, size)
	}
	if !a.phone.inlineSearch {
		t.Fatal("tapping search bar did not open inline search")
	}

	// 2. Tap outside on the dimmed backdrop -> closes inline search.
	phoneInteractionTap(r, f32.Pt(200, 800))
	for range 3 {
		phoneInteractionFrame(a, r, size)
	}
	if a.phone.inlineSearch {
		t.Fatal("tapping dimmed backdrop did not close inline search")
	}

	// 3. Re-open, type text, tap × to clear, then tap × again to close.
	phoneInteractionTap(r, f32.Pt(180, 126))
	for range 3 {
		phoneInteractionFrame(a, r, size)
	}
	a.paletteUI.field.SetText("abc")
	a.refilterPalette()
	phoneInteractionFrame(a, r, size)

	a.phone.inlineClearBtn.Click()
	phoneInteractionFrame(a, r, size)
	if a.paletteUI.field.Text() != "" {
		t.Fatalf("first × click did not clear text, got %q", a.paletteUI.field.Text())
	}
	if !a.phone.inlineSearch {
		t.Fatal("first × click closed search instead of clearing text")
	}
	a.phone.inlineClearBtn.Click()
	phoneInteractionFrame(a, r, size)
	if a.phone.inlineSearch {
		t.Fatal("second × click did not close empty inline search")
	}

	// 4. Re-open and click a result row ("Templates") -> closes search & navigates.
	phoneInteractionTap(r, f32.Pt(180, 126))
	for range 3 {
		phoneInteractionFrame(a, r, size)
	}
	if !a.phone.inlineSearch {
		t.Fatal("re-opening inline search failed")
	}
	tmplIdx := -1
	for i, it := range a.paletteUI.found {
		if it.label == "Templates" {
			tmplIdx = i
			break
		}
	}
	if tmplIdx < 0 {
		t.Fatal("Templates not found in palette items")
	}
	a.paletteUI.rows[tmplIdx].Click()
	phoneInteractionFrame(a, r, size)
	if a.phone.inlineSearch {
		t.Fatal("clicking result row did not close inline search")
	}
	if !a.homeUI.gallery {
		t.Fatal("clicking Templates row did not navigate to Templates")
	}
}
