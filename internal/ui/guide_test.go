package ui

import (
	"image"
	"testing"

	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"

	"dot/internal/canvas"
)

func TestGuideFilter(t *testing.T) {
	if pens := filterGuidePens("all", ""); len(pens) != 12 {
		t.Fatalf("expected 12 pens, got %d", len(pens))
	}
	if shapes := filterGuideShapes("all", ""); len(shapes) != 11 {
		t.Fatalf("expected 11 shapes, got %d", len(shapes))
	}
	if fonts := filterGuideFonts("all", ""); len(fonts) == 0 {
		t.Fatal("expected fonts for empty query")
	}
	if items := filterGuideItems("all", ""); len(items) == 0 {
		t.Fatal("expected guide items for empty query")
	}

	// Searching for a specific pen should match it.
	pens := filterGuidePens("all", "fountain")
	if len(pens) != 1 || pens[0].title != "Fountain" {
		t.Fatalf("fountain search: got %+v", pens)
	}

	// Searching for a specific shape.
	shapes := filterGuideShapes("all", "diamond")
	if len(shapes) != 1 || shapes[0].name != "Diamond" {
		t.Fatalf("diamond search: got %+v", shapes)
	}

	// Searching for a tool by keyword.
	items := filterGuideItems("all", "protractor")
	if len(items) != 1 || items[0].title != "Protractor" {
		t.Fatalf("protractor search: got %+v", items)
	}

	// Category filter excludes pens when not in "all" or "pens".
	if pens := filterGuidePens("tools", "fountain"); len(pens) != 0 {
		t.Fatalf("expected 0 pens in tools category, got %d", len(pens))
	}

	// Non-matching query returns nothing.
	if len(filterGuidePens("all", "zzzqqqnotfound")) != 0 ||
		len(filterGuideShapes("all", "zzzqqqnotfound")) != 0 ||
		len(filterGuideFonts("all", "zzzqqqnotfound")) != 0 ||
		len(filterGuideItems("all", "zzzqqqnotfound")) != 0 {
		t.Fatal("expected 0 matches for nonsense query")
	}
}

func TestGuideHomeRightPaneAndModalSearch(t *testing.T) {
	k := newPaletteApp(t)
	var ops op.Ops
	size := image.Pt(1600, 1000)

	// On Home: openGuide displays in the right pane (homePage == "guide").
	k.home = true
	k.fullFrame(&ops, size, 1)
	k.openGuide()
	if !k.guideUI.on || k.guideUI.over || k.homePage() != "guide" {
		t.Fatalf("home openGuide: on=%v over=%v page=%q", k.guideUI.on, k.guideUI.over, k.homePage())
	}
	k.fullFrame(&ops, size, 1)
	k.fullFrame(&ops, size, 1)

	// Over a notebook: openGuide opens as a modal sheet (guideUI.over).
	k.home = false
	k.pageChanges()
	if k.guideUI.on {
		t.Fatal("guideUI.on should clear when leaving Home")
	}
	k.openGuide()
	if !k.guideUI.over {
		t.Fatal("notebook openGuide didn't open modal")
	}
	k.fullFrame(&ops, size, 1)
	k.fullFrame(&ops, size, 1)

	gtx := layout.Context{Source: k.r.Source()}
	if !gtx.Source.Focused(&k.guideUI.search) || !k.typing(gtx) {
		t.Fatal("the guide search box isn't focused")
	}

	// Typing letters in the guide search must not switch canvas tools.
	k.cv.SetTool(canvas.Eraser)
	k.press(0, "P")
	if k.cv.Tool != canvas.Eraser {
		t.Error("P in the guide search picked the pen")
	}

	// First Esc clears the search; second Esc closes the guide modal.
	k.guideUI.search.SetText("chalk")
	k.fullFrame(&ops, size, 1)
	k.press(0, key.NameEscape)
	if !k.guideUI.over || k.guideUI.search.Text() != "" {
		t.Fatalf("first Esc: over=%v text=%q", k.guideUI.over, k.guideUI.search.Text())
	}
	k.press(0, key.NameEscape)
	if k.guideUI.over {
		t.Fatal("second Esc didn't close the guide")
	}
}
