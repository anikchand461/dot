package ui

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"dot/internal/canvas"
)

func phoneKeyFrame(a *App, r *input.Router, size image.Point) {
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: time.Now(),
		Constraints: layout.Exact(size), Source: r.Source()}
	a.drainResults()
	a.handleKeys(gtx)
	if a.home {
		a.homeClicks(gtx)
		a.homeView(gtx)
	} else {
		a.handleClicks(gtx)
		a.canvasArea(gtx)
	}
	r.Frame(&ops)
}

func phoneBeginTextEdit(t *testing.T, a *App, r *input.Router) {
	t.Helper()
	a.home = false
	a.setDocument(newPresets()[0].build(), "")
	a.cv.Tool = canvas.Text
	size := image.Pt(412, 915)
	phoneInteractionFrame(a, r, size)
	a.cv.InsertText("Hello")
	a.cv.Tool = canvas.Text
	phoneInteractionFrame(a, r, size)
	sel, ok := a.cv.SelectionRect()
	if !ok {
		t.Fatal("text selection was not created")
	}
	at := f32.Pt(float32(sel.Min.X+sel.Max.X)/2, float32(sel.Min.Y+sel.Max.Y)/2)
	r.Queue(
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: at},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: at},
	)
	phoneInteractionFrame(a, r, size)
	if !a.cv.Editing() {
		t.Fatal("text editing did not start")
	}
}

func TestPhoneBackNavigatesWithoutQuitting(t *testing.T) {
	a, r := newPhoneInteractionApp(t)
	a.home = false
	a.setDocument(newPresets()[0].build(), "")
	size := image.Pt(412, 915)
	phoneInteractionFrame(a, r, size)
	phoneKeyFrame(a, r, size) // register Gio's key filters before queuing Back

	r.Queue(key.Event{Name: key.NameBack, State: key.Press})
	phoneKeyFrame(a, r, size)
	if !a.home {
		t.Fatal("Back did not return from the notebook to Home")
	}

	// At the root, Back is consumed without closing the app or changing page.
	r.Queue(key.Event{Name: key.NameBack, State: key.Press})
	phoneKeyFrame(a, r, size)
	if !a.home {
		t.Fatal("root Back unexpectedly left Home")
	}
}

func TestPhoneWorkspaceDrawerBack(t *testing.T) {
	a, r := newPhoneInteractionApp(t)
	a.home = false
	a.setDocument(newPresets()[0].build(), "")
	a.cv.Tool = canvas.Select
	size := image.Pt(412, 915)
	phoneInteractionFrame(a, r, size)

	a.phone.workspaceBtn.Click()
	phoneInteractionFrame(a, r, size)
	if !a.phone.workspaceDrawer {
		t.Fatal("Tools button did not open the tools sheet")
	}
	phoneKeyFrame(a, r, size) // register key filters
	r.Queue(key.Event{Name: key.NameBack, State: key.Press})
	phoneKeyFrame(a, r, size)
	if a.phone.workspaceDrawer {
		t.Fatal("Back did not close the tools sheet")
	}

	a.phone.moreBtn.Click()
	phoneInteractionFrame(a, r, size)
	if !a.phone.moreSheet {
		t.Fatal("More button did not open the More sheet")
	}
	a.phone.workspacePages.Click()
	phoneInteractionFrame(a, r, size)
	if !a.showPages || a.phone.moreSheet {
		t.Fatal("Pages action did not open Pages and close the More sheet")
	}

	a.showPages = false
	a.phone.moreBtn.Click()
	phoneInteractionFrame(a, r, size)
	phoneKeyFrame(a, r, size)
	r.Queue(key.Event{Name: key.NameBack, State: key.Press})
	phoneKeyFrame(a, r, size)
	if a.phone.moreSheet {
		t.Fatal("Back did not close the More sheet")
	}
}

func TestPhoneBackFinishesTextEditing(t *testing.T) {
	a, r := newPhoneInteractionApp(t)
	phoneBeginTextEdit(t, a, r)
	phoneKeyFrame(a, r, image.Pt(412, 915)) // register key filters while the editor is focused
	r.Queue(key.Event{Name: key.NameBack, State: key.Press})
	phoneKeyFrame(a, r, image.Pt(412, 915))
	if a.cv.Editing() {
		t.Fatal("Back did not finish text editing")
	}
	if a.home {
		t.Fatal("Back while editing text skipped directly to Home")
	}
}

func TestPhoneTextDoneButton(t *testing.T) {
	a, r := newPhoneInteractionApp(t)
	phoneBeginTextEdit(t, a, r)
	a.fmtDone.Click()
	phoneInteractionFrame(a, r, image.Pt(412, 915))
	if a.cv.Editing() {
		t.Fatal("Done did not finish text editing")
	}
}
