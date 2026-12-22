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

func TestPhoneDrawerClosesOnOutsideClick(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("DOT_SERVER_URL", "http://127.0.0.1:9")
	cfg := settings.Default()
	cfg.TourDone, cfg.AccountIntroDone, cfg.SearchIntroDone = true, true, true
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
	a.phone.drawer, a.phone.drawerPage = true, a.homePage()

	var r input.Router
	frame := func() {
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: time.Now(),
			Constraints: layout.Exact(image.Pt(412, 915)), Source: r.Source()}
		a.homeClicks(gtx)
		a.homeView(gtx)
		r.Frame(&ops)
	}
	frame()
	if !a.phone.drawer {
		t.Fatal("drawer did not open for the test")
	}

	// The drawer is about 268 dp wide at this size. Tap well outside it.
	at := f32.Pt(350, 400)
	r.Queue(
		pointer.Event{Kind: pointer.Press, Source: pointer.Touch, PointerID: 1, Buttons: pointer.ButtonPrimary, Position: at},
		pointer.Event{Kind: pointer.Release, Source: pointer.Touch, PointerID: 1, Position: at},
	)
	frame()
	if a.phone.drawer {
		t.Fatal("outside click did not close the More drawer")
	}
}
