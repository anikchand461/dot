package ui

import (
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/op"
	"github.com/pion/webrtc/v4"

	"dot/internal/document"
	"dot/internal/live"
)

func liveStroke(x float32) *document.Stroke {
	return &document.Stroke{Tool: document.ToolPen, Color: color.NRGBA{A: 255}, Width: 2,
		Points: []f32.Point{{X: x, Y: 100}, {X: x + 40, Y: 140}, {X: x + 80, Y: 110}}}
}

func inkCount(a *App) int { return len(a.doc.Pages[0].TopLayer().Items) }

// Ann hosts her notebook, invites Bob; Bob joins, and both write.
func TestLiveTogether(t *testing.T) {
	live.UseLoopback()
	old := liveICE
	liveICE = func(context.Context) []webrtc.ICEServer { return nil }
	defer func() { liveICE = old }()

	ann := live.Person{ID: "ann", Name: "Ann Lee", Email: "ann@example.com"}
	bob := live.Person{ID: "bob", Name: "Bob Ray", Email: "bob@example.com"}
	local := live.NewLocal()

	host, guest := newPaletteApp(t), newPaletteApp(t)
	host.home, guest.home = false, false
	host.liveUI.who = func() (live.Person, bool) { return ann, true }
	guest.liveUI.who = func() (live.Person, bool) { return bob, true }
	host.liveUI.via, guest.liveUI.via = local.As, local.As
	host.path = "/tmp/Physics.dott"
	p := host.doc.Pages[0]
	p.TopLayer().Items = append(p.TopLayer().Items, liveStroke(60))
	p.Touch()

	var ops op.Ops
	size := image.Pt(1200, 800)
	frames := func(what string, ok func() bool) {
		t.Helper()
		deadline := time.Now().Add(20 * time.Second)
		for !ok() {
			if time.Now().After(deadline) {
				t.Fatal("gave up waiting: " + what)
			}
			host.fullFrame(&ops, size, 1)
			guest.fullFrame(&ops, size, 1)
			time.Sleep(15 * time.Millisecond)
		}
	}

	// Ann opens the panel and starts a room; she gets a code.
	host.fullFrame(&ops, size, 1)
	host.liveUI.btn.Click()
	host.fullFrame(&ops, size, 1)
	if !host.liveUI.on {
		t.Fatal("the people button didn't open the panel")
	}
	shot(t, host.keyApp(), "live-start.png")
	host.liveUI.start.Click()
	frames("Ann's room opens", func() bool { return host.liveOn() })
	defer host.endLive(true)
	code := host.liveUI.s.Code()
	if code == "" {
		t.Fatal("no code")
	}
	shot(t, host.keyApp(), "live-code.png")

	// Bob, on Home, chooses Join room and types it.
	guest.home = true
	guest.liveUI.joinRoom.Click()
	guest.fullFrame(&ops, size, 1)
	if !guest.liveUI.dialog {
		t.Fatal("Join room didn't ask for a code")
	}
	guest.liveUI.code.SetText(code)
	shot(t, guest.keyApp(), "live-join.png")
	guest.liveUI.joinGo.Click()
	frames("Bob has Ann's notebook", func() bool { return guest.liveCopy && inkCount(guest.App) == 1 })
	if guest.home {
		t.Error("Bob is still on Home")
	}
	if guest.baseName() != "Physics" {
		t.Errorf("Bob's window says %q", guest.baseName())
	}

	// Both write; both see both.
	gp := guest.doc.Pages[0]
	gp.TopLayer().Items = append(gp.TopLayer().Items, liveStroke(300))
	gp.Touch()
	frames("Ann sees Bob's stroke", func() bool { return inkCount(host.App) == 2 })
	p.TopLayer().Items = append(p.TopLayer().Items, liveStroke(500))
	p.Touch()
	frames("Bob sees Ann's", func() bool { return inkCount(guest.App) == 3 })

	// A page Bob adds shows up for Ann.
	guest.addPageAtEnd()
	frames("Ann gets Bob's page", func() bool { return len(host.doc.Pages) == 2 })

	// Ann's pointer shows on Bob's page, with her name.
	host.liveUI.s.Send(live.Msg{T: "cursor", Page: host.doc.Pages[0].ID, X: 200, Y: 200})
	frames("Bob sees Ann's pointer", func() bool { _, ok := guest.liveUI.s.Cursors()["ann"]; return ok })
	guest.liveUI.on = true
	shot(t, guest.keyApp(), "live-guest.png")
	host.liveUI.on = true
	shot(t, host.keyApp(), "live-host.png")
	guest.liveUI.s.Send(live.Msg{T: "cursor", Page: guest.doc.Pages[0].ID, X: 250, Y: 260})
	frames("Ann sees Bob's pointer", func() bool { _, ok := host.liveUI.s.Cursors()["bob"]; return ok })
	host.liveUI.on = false
	shot(t, host.keyApp(), "live-cursor.png")

	// Bob's copy isn't saved while the session goes on (only when he
	// leaves, it ends, or he chooses to).
	guest.doSave(false, true)
	if _, err := os.Stat(guest.keptPath()); err == nil || !guest.liveCopy {
		t.Error("Bob's copy was saved during the session")
	}

	// Ann ends it; Bob's copy is saved to his notebooks.
	kept := guest.keptPath()
	host.endLive(true)
	frames("Bob sees it end", func() bool { return guest.liveUI.s == nil })
	if guest.liveCopy || guest.path != kept || inkCount(guest.App) != 3 {
		t.Fatalf("Bob's copy: live %v, at %q (want %q)", guest.liveCopy, guest.path, kept)
	}
	if filepath.Base(kept) != "Physics (from Ann).dott" {
		t.Errorf("saved as %q", filepath.Base(kept))
	}
	d, err := document.OpenFile(kept)
	if err != nil || len(d.Pages[0].TopLayer().Items) != 3 {
		t.Errorf("the saved copy: %v", err)
	}
}

// shot saves the window to DOT_SHOTS, when it's set, to look at.
func shot(t *testing.T, k *keyApp, name string) {
	dir := os.Getenv("DOT_SHOTS")
	if dir == "" {
		return
	}
	size := image.Pt(1200, 800)
	win, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skip(err)
	}
	defer win.Release()
	var ops op.Ops
	for range 20 { // past the panels' slide
		k.fullFrame(&ops, size, 1)
		time.Sleep(20 * time.Millisecond)
	}
	win.Frame(&ops)
	img := image.NewRGBA(image.Rectangle{Max: size})
	win.Screenshot(img)
	f, _ := os.Create(filepath.Join(dir, name))
	png.Encode(f, img)
	f.Close()
}

// keyApp is the window's test wrapper, for shot.
func (k *keyApp) keyApp() *keyApp { return k }

// The host leaves: the others carry on, the first to join hosting.
func TestLiveHostLeaves(t *testing.T) {
	live.UseLoopback()
	old := liveICE
	liveICE = func(context.Context) []webrtc.ICEServer { return nil }
	defer func() { liveICE = old }()
	ann := live.Person{ID: "ann", Name: "Ann", Email: "ann@example.com"}
	bob := live.Person{ID: "bob", Name: "Bob", Email: "bob@example.com"}
	cat := live.Person{ID: "cat", Name: "Cat", Email: "cat@example.com"}
	local := live.NewLocal()
	apps := map[string]*keyApp{}
	for _, p := range []live.Person{ann, bob, cat} {
		k := newPaletteApp(t)
		k.home = false
		k.liveUI.who = func() (live.Person, bool) { return p, true }
		k.liveUI.via = local.As
		apps[p.ID] = k
	}
	A, B, C := apps["ann"], apps["bob"], apps["cat"]
	A.path = "/tmp/Maths.dott"
	A.doc.Pages[0].TopLayer().Items = append(A.doc.Pages[0].TopLayer().Items, liveStroke(10))
	A.doc.Pages[0].Touch()
	var ops op.Ops
	size := image.Pt(1200, 800)
	frames := func(what string, ok func() bool) {
		t.Helper()
		deadline := time.Now().Add(25 * time.Second)
		for !ok() {
			if time.Now().After(deadline) {
				t.Fatal("gave up waiting: " + what)
			}
			for _, k := range []*keyApp{A, B, C} {
				k.fullFrame(&ops, size, 1)
			}
			time.Sleep(15 * time.Millisecond)
		}
	}
	A.liveUI.start.Click()
	A.liveUI.on = true
	frames("Ann's room opens", func() bool { return A.liveOn() })
	code := A.liveUI.s.Code()
	for _, k := range []*keyApp{B, C} {
		k.joinRoom(code)
		frames("joins", func() bool { return k.liveCopy && inkCount(k.App) >= 1 })
	}
	frames("all see three", func() bool { return len(C.liveUI.s.People()) == 3 })

	A.endLive(false) // Ann leaves; Bob and Cat carry on
	frames("Bob hosts", func() bool { return B.liveUI.s != nil && B.liveUI.s.Hosting() })
	frames("Cat is back, with Bob", func() bool {
		if C.liveUI.s == nil {
			return false
		}
		st, _ := C.liveUI.s.State()
		return st == live.Live && C.liveUI.s.Host().ID == "bob"
	})
	C.doc.Pages[0].TopLayer().Items = append(C.doc.Pages[0].TopLayer().Items, liveStroke(200))
	C.doc.Pages[0].Touch()
	frames("Bob sees Cat's stroke", func() bool { return inkCount(B.App) == 2 })
	if A.liveOn() || A.liveCopy || A.path != "/tmp/Maths.dott" {
		t.Error("Ann's own notebook isn't hers as before")
	}
	if C.baseName() != "Maths" {
		t.Errorf("Cat's window says %q", C.baseName())
	}
	B.endLive(true)
	frames("Cat's session ends", func() bool { return C.liveUI.s == nil })
	if C.liveCopy {
		t.Error("Cat's copy wasn't saved")
	}
}
