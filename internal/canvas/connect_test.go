package canvas

import (
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"dot/internal/document"
	"dot/internal/ink"
)

func boxAt(min, max f32.Point) *document.Stroke {
	return &document.Stroke{Tool: document.ToolPen, Color: document.Black, Width: 1.5, Points: ink.Build(ink.Rect, min, max)}
}

func strokes(p *document.Page) (boxes, arrows []*document.Stroke) {
	for _, it := range p.TopLayer().Items {
		if s, ok := it.(*document.Stroke); ok {
			if s.Ctrl != nil {
				arrows = append(arrows, s)
			} else if connectable(s) {
				boxes = append(boxes, s)
			}
		}
	}
	return boxes, arrows
}

// drag presses at a, moves to b in steps and releases there.
func drag(frame func(...pointer.Event), a, b f32.Point) {
	ev := func(k pointer.Kind, p f32.Point) pointer.Event {
		return pointer.Event{Kind: k, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: p}
	}
	frame(ev(pointer.Press, a))
	for i := 1; i <= 4; i++ {
		frame(ev(pointer.Move, a.Add(b.Sub(a).Mul(float32(i)/4))))
	}
	frame(ev(pointer.Release, b))
}

func TestSproutedArrowFollowsMovedBox(t *testing.T) {
	c, frame := addPageCanvas(t)
	page := c.Doc.Pages[0]
	layer := page.TopLayer()
	layer.Items = nil
	box := boxAt(f32.Pt(100, 100), f32.Pt(200, 160))
	layer.Items = append(layer.Items, box)
	c.Tool = Select
	c.sel = newSelection(page, []selItem{{layer, box}})
	if !c.Sprout(0) {
		t.Fatal("Sprout refused a selected box")
	}
	boxes, arrows := strokes(page)
	if len(boxes) != 2 || len(arrows) != 1 || arrows[0].Bind != document.BindStart|document.BindEnd {
		t.Fatalf("after sprout: %d boxes, %d arrows", len(boxes), len(arrows))
	}
	if b := boxes[1].Bounds(); b.Min.X < 200 {
		t.Fatalf("sprouted box overlaps: %v", b)
	}

	// Drag the first box down; the arrow's start should come with it.
	c.sel = newSelection(page, []selItem{{layer, box}})
	frame()
	at := c.toScreen(page, f32.Pt(150, 130))
	drag(frame, at, at.Add(f32.Pt(0, 200)))
	boxes, arrows = strokes(page)
	moved, arrow := boxes[0], arrows[0]
	if moved.Bounds().Min.Y < 150 {
		t.Fatalf("box didn't move: %v", moved.Bounds())
	}
	if !stuckTo(moved, arrow.Ctrl[0], arrow.Width) || !stuckTo(boxes[1], arrow.Ctrl[2], arrow.Width) {
		t.Fatalf("arrow came off its boxes: %v", arrow.Ctrl)
	}
	// Moving is one undo step: box and arrow both go back.
	c.History.Undo(c.Doc)
	boxes, arrows = strokes(page)
	if boxes[0].Bounds().Min.Y > 110 || !stuckTo(boxes[0], arrows[0].Ctrl[0], arrows[0].Width) {
		t.Fatal("undo didn't restore box and arrow together")
	}
}

func TestArrowToolSticksToBoxes(t *testing.T) {
	c, frame := addPageCanvas(t)
	page := c.Doc.Pages[0]
	layer := page.TopLayer()
	layer.Items = []document.Item{boxAt(f32.Pt(60, 60), f32.Pt(140, 120)), boxAt(f32.Pt(300, 260), f32.Pt(380, 320))}
	c.Tool, c.ShapeKind = Shape, ink.Arrow
	frame()
	// Drag between the boxes' side connectors (right edge of box 0 to left edge of box 1).
	drag(frame, c.toScreen(page, f32.Pt(140, 90)), c.toScreen(page, f32.Pt(300, 290)))
	boxes, arrows := strokes(page)
	if len(arrows) != 1 {
		t.Fatalf("%d arrows drawn", len(arrows))
	}
	a := arrows[0]
	if a.Bind != document.BindStart|document.BindEnd || !stuckTo(boxes[0], a.Ctrl[0], a.Width) || !stuckTo(boxes[1], a.Ctrl[2], a.Width) {
		t.Fatalf("arrow not stuck: bind %d ctrl %v", a.Bind, a.Ctrl)
	}
	if pointInPoly(a.Ctrl[2], boxes[1].Points) {
		t.Fatal("arrow end is inside the box, not on its edge")
	}

	// Drawing from box interiors (away from connectors) must not auto-attach.
	drag(frame, c.toScreen(page, f32.Pt(100, 90)), c.toScreen(page, f32.Pt(340, 290)))
	_, arrows = strokes(page)
	if len(arrows) != 2 {
		t.Fatalf("%d arrows drawn", len(arrows))
	}
	if arrows[1].Bind != 0 {
		t.Fatalf("arrow drawn from box interior auto-attached: bind %d", arrows[1].Bind)
	}

	// Dragging the arrow alone takes it off its boxes.
	c.Tool = Select
	c.sel = newSelection(page, []selItem{{layer, a}})
	frame()
	mid := c.toScreen(page, a.Ctrl[0].Mul(0.7).Add(a.Ctrl[2].Mul(0.3))) // not on a bend handle
	drag(frame, mid, mid.Add(f32.Pt(0, 300)))
	if _, arrows = strokes(page); arrows[0].Bind != 0 {
		t.Fatalf("moved arrow still stuck: %d", arrows[0].Bind)
	}
}

func TestSideHandleDragMakesConnectedBox(t *testing.T) {
	c, frame := addPageCanvas(t)
	page := c.Doc.Pages[0]
	layer := page.TopLayer()
	box := boxAt(f32.Pt(100, 100), f32.Pt(180, 150))
	layer.Items = []document.Item{box}
	c.Tool = Select
	c.sel = newSelection(page, []selItem{{layer, box}})
	frame()
	hs, ok := c.sproutHandles()
	if !ok {
		t.Fatal("no side handles on a selected box")
	}
	drop := c.toScreen(page, f32.Pt(140, 400))
	drag(frame, hs[1], drop)
	boxes, arrows := strokes(page)
	if len(boxes) != 2 || len(arrows) != 1 {
		t.Fatalf("%d boxes, %d arrows", len(boxes), len(arrows))
	}
	if ctr := centre(boxes[1]); hypot(ctr.Sub(f32.Pt(140, 400))) > 2 {
		t.Fatalf("new box at %v, want it where it was dropped", ctr)
	}
}

func TestBoxSelect(t *testing.T) {
	c, frame := addPageCanvas(t)
	page := c.Doc.Pages[0]
	layer := page.TopLayer()
	in1, in2, out := boxAt(f32.Pt(200, 100), f32.Pt(240, 130)), boxAt(f32.Pt(300, 160), f32.Pt(340, 200)), boxAt(f32.Pt(300, 300), f32.Pt(340, 340))
	layer.Items = []document.Item{in1, in2, out}
	c.Tool, c.SelectBox = Select, true
	frame()
	drag(frame, c.toScreen(page, f32.Pt(180, 80)), c.toScreen(page, f32.Pt(360, 220)))
	if c.sel == nil || len(c.sel.items) != 2 {
		t.Fatalf("box select picked %v", c.sel)
	}
	for _, si := range c.sel.items {
		if si.item == out {
			t.Fatal("selected a box outside the rectangle")
		}
	}
}

func TestDeleteShapeRemovesConnectedArrows(t *testing.T) {
	c, frame := addPageCanvas(t)
	page := c.Doc.Pages[0]
	layer := page.TopLayer()
	box := boxAt(f32.Pt(100, 100), f32.Pt(180, 160))
	layer.Items = []document.Item{box}
	c.Tool = Select
	c.sel = newSelection(page, []selItem{{layer, box}})
	frame()
	if !c.Sprout(0) {
		t.Fatal("Sprout failed")
	}
	boxes, arrows := strokes(page)
	if len(boxes) != 2 || len(arrows) != 1 {
		t.Fatalf("got %d boxes, %d arrows; want 2, 1", len(boxes), len(arrows))
	}
	// Delete the original box; the connected arrow should be removed too.
	c.sel = newSelection(page, []selItem{{layer, box}})
	c.DeleteSelection()
	boxes, arrows = strokes(page)
	if len(boxes) != 1 || len(arrows) != 0 {
		t.Fatalf("after delete: %d boxes, %d arrows; want 1, 0", len(boxes), len(arrows))
	}
	// Undo should restore both the box and its connected arrow.
	c.History.Undo(c.Doc)
	boxes, arrows = strokes(page)
	if len(boxes) != 2 || len(arrows) != 1 {
		t.Fatalf("after undo: %d boxes, %d arrows; want 2, 1", len(boxes), len(arrows))
	}
}

func TestShiftClickMultiSelect(t *testing.T) {
	c, frame := addPageCanvas(t)
	page := c.Doc.Pages[0]
	layer := page.TopLayer()
	b1 := boxAt(f32.Pt(100, 100), f32.Pt(160, 150))
	b2 := boxAt(f32.Pt(240, 100), f32.Pt(300, 150))
	layer.Items = []document.Item{b1, b2}
	c.Tool = Select
	frame()

	click := func(pt f32.Point, mods key.Modifiers, tick int) {
		sp := c.toScreen(page, pt)
		ts := time.Second + time.Duration(tick)*500*time.Millisecond // avoid double-tap
		frame(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Modifiers: mods, Position: sp, Time: ts})
		frame(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: sp, Time: ts + 10*time.Millisecond})
	}

	click(f32.Pt(130, 125), 0, 0)
	if c.sel == nil || len(c.sel.items) != 1 || c.sel.items[0].item != b1 {
		t.Fatalf("click b1: got %v", c.sel)
	}
	click(f32.Pt(270, 125), key.ModShift, 1)
	if c.sel == nil || len(c.sel.items) != 2 {
		t.Fatalf("shift+click b2: got %v", c.sel)
	}
	click(f32.Pt(130, 125), key.ModShift, 2)
	if c.sel == nil || len(c.sel.items) != 1 || c.sel.items[0].item != b2 {
		t.Fatalf("shift+click b1 toggle off: got %v", c.sel)
	}
	click(f32.Pt(270, 125), key.ModShift, 3)
	if c.sel != nil {
		t.Fatalf("shift+click b2 toggle off: expected nil sel, got %v", c.sel)
	}
}
