package ui

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"dot/internal/canvas"
	"dot/internal/document"
	"dot/internal/ink"
	"dot/internal/marks"
	"dot/internal/settings"
)

// fullFrame lays out the whole window, as the real one does.
func (k *keyApp) fullFrame(ops *op.Ops, size image.Point, dp float32) {
	ops.Reset()
	k.drainResults()
	gtx := layout.Context{Ops: ops, Metric: unit.Metric{PxPerDp: dp, PxPerSp: dp}, Now: time.Now(),
		Constraints: layout.Exact(size), Source: k.r.Source()}
	k.layout(gtx)
	k.r.Frame(ops)
}

func newPaletteApp(t *testing.T) *keyApp {
	k := newKeyApp(t, document.New())
	k.results, k.isPane = make(chan func(), 64), true // a pane: no window title to set
	k.cfg.NoUpdateCheck, k.cfg.NoBadgePops, k.cfg.NoFocusHint = true, true, true
	return k
}

// labels are the palette's results, in order.
func (k *keyApp) labels() []string {
	var out []string
	for _, it := range k.paletteUI.found {
		out = append(out, it.label)
	}
	return out
}

func (k *keyApp) search(q string) {
	k.paletteUI.field.SetText(q)
	k.refilterPalette()
}

func TestPaletteOpensAndCloses(t *testing.T) {
	k := newPaletteApp(t)
	var ops op.Ops
	size := image.Pt(1200, 800)
	k.fullFrame(&ops, size, 1)

	k.press(kSC, "P")
	if !k.paletteUI.on {
		t.Fatal("⌘P didn't open the search")
	}
	k.fullFrame(&ops, size, 1)
	if !k.typing(layout.Context{Source: k.r.Source()}) {
		t.Error("letters typed in the search would pick tools")
	}
	// Plain letters are text, not shortcuts.
	k.cv.SetTool(canvas.Eraser)
	k.press(0, "P")
	if k.cv.Tool != canvas.Eraser || !k.paletteUI.on {
		t.Errorf("P while searching: tool %v, open %v", k.cv.Tool, k.paletteUI.on)
	}
	// ↓ ↑ move the choice, and wrap around.
	k.press(0, key.NameDownArrow)
	if k.paletteUI.sel != 1 {
		t.Errorf("↓: choice %d", k.paletteUI.sel)
	}
	k.press(0, key.NameUpArrow)
	k.press(0, key.NameUpArrow)
	if k.paletteUI.sel != len(k.paletteUI.found)-1 {
		t.Errorf("↑ from the top: choice %d of %d", k.paletteUI.sel, len(k.paletteUI.found))
	}
	k.press(0, key.NameEscape)
	if k.paletteUI.on {
		t.Fatal("Esc didn't close it")
	}
	// ⌘P again closes it too, and it works on Home.
	k.press(kSC, "H")
	k.press(kSC, "P")
	if !k.home || !k.paletteUI.on {
		t.Fatalf("⌘P on Home: home %v open %v", k.home, k.paletteUI.on)
	}
	k.press(kSC, "P")
	if k.paletteUI.on {
		t.Fatal("⌘P didn't close it")
	}
}

func TestPaletteFinds(t *testing.T) {
	k := newPaletteApp(t)
	k.openPalette()
	// Both the theme switch and the Theme setting, at the top.
	for _, q := range []string{"brightness", "dark mode"} {
		k.search(q)
		if got := k.labels(); len(got) < 2 || !strings.Contains(strings.Join(got[:2], "|"), "Theme") ||
			!strings.Contains(strings.Join(got[:2], "|"), "dark theme") {
			t.Errorf("%q: %v", q, got)
		}
	}
	for _, c := range []struct{ q, first string }{
		{"pressure", "Pressure sensitivity"},
		{"autosave", "Save every"},
		{"leader", "Leaderboard"},
		{"stats", "Analytics"},
		{"eras", "Eraser"},
		{"split", "Split view"},
		{"prsens", "Pressure sensitivity"},
		{"liquid", "Tool bar: Liquid"},
		{"morph", "Tool bar style"},
		{"toolbar", "Tool bar style"},
	} {
		k.search(c.q)
		if got := k.labels(); len(got) == 0 || got[0] != c.first {
			t.Errorf("%q: first is %v, want %q", c.q, got, c.first)
		}
	}
	k.search("zzzqqq")
	if len(k.paletteUI.found) != 0 {
		t.Errorf("nonsense found %v", k.labels())
	}
	// In a notebook, Home's own actions aren't offered.
	k.search("sort")
	for _, l := range k.labels() {
		if strings.HasPrefix(l, "Sort:") {
			t.Error("Home's Sort is offered in a notebook")
		}
	}
}

func TestPaletteNotebooks(t *testing.T) {
	k := newPaletteApp(t)
	dir := t.TempDir()
	k.cfg.SaveDir = dir
	os.MkdirAll(filepath.Join(dir, "Physics"), 0o755)
	os.WriteFile(filepath.Join(dir, "Physics", "Lecture 3.dott"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "Shopping.xopp"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("x"), 0o644)
	var ops op.Ops
	k.openPalette()
	for range 20 {
		if len(k.paletteUI.notes) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
		k.fullFrame(&ops, image.Pt(1200, 800), 1)
	}
	if len(k.paletteUI.notes) != 2 {
		t.Fatalf("found %d notebooks, want 2", len(k.paletteUI.notes))
	}
	k.search("lecture")
	if got := k.labels(); len(got) == 0 || got[0] != "Lecture 3" || k.paletteUI.found[0].where != "Physics" {
		t.Errorf("lecture: %v", got)
	}
	k.search("txt notes")
	if len(k.paletteUI.found) != 0 {
		t.Errorf("a text file is offered: %v", k.labels())
	}
}

func TestPaletteShowsSetting(t *testing.T) {
	k := newPaletteApp(t)
	var ops op.Ops
	size := image.Pt(1200, 800)
	k.fullFrame(&ops, size, 1)
	k.openPalette()
	k.search("reset settings")
	if got := k.labels(); len(got) == 0 || got[0] != "Reset settings" {
		t.Fatalf("reset settings: %v", got)
	}
	gtx := layout.Context{Ops: new(op.Ops), Source: k.r.Source(), Now: time.Now()}
	k.runPalette(gtx, 0)
	if k.paletteUI.on || !k.settingsUI.over || k.settingsUI.find != "Reset settings" {
		t.Fatalf("open %v settings %v find %q", k.paletteUI.on, k.settingsUI.over, k.settingsUI.find)
	}
	k.fullFrame(&ops, size, 1)
	k.fullFrame(&ops, size, 1)
	if k.settingsUI.jump || k.settingsUI.findY == 0 || k.settingsUI.list.Position.Offset == 0 {
		t.Errorf("didn't scroll to the row: jump %v y %d offset %d", k.settingsUI.jump, k.settingsUI.findY, k.settingsUI.list.Position.Offset)
	}
}

// Every setting the palette offers is a row of the Settings page.
func TestPaletteSettingsExist(t *testing.T) {
	src, err := os.ReadFile("settingspage.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range paletteSettings {
		if strings.HasPrefix(s.name, "dot! ") {
			continue // the version's row
		}
		if !regexp.MustCompile(`\{"` + regexp.QuoteMeta(s.name) + `", `).Match(src) {
			t.Errorf("no Settings row is called %q", s.name)
		}
		if !strings.Contains(string(src), `group{`) || !strings.Contains(string(src), `"`+s.group+`"`) {
			t.Errorf("no Settings group is called %q", s.group)
		}
	}
}

func TestPaletteSnapshot(t *testing.T) {
	dir := os.Getenv("UI_SNAP")
	if dir == "" {
		t.Skip("UI_SNAP not set")
	}
	defer applyTheme(false, nil)
	motionOff = true // stills: everything where it ends up
	defer func() { motionOff = false }()
	k := newPaletteApp(t)
	size := image.Pt(2400, 1500)
	var ops op.Ops
	shot := func(name string) {
		win, err := headless.NewWindow(size.X, size.Y)
		if err != nil {
			t.Skip(err)
		}
		defer win.Release()
		k.fullFrame(&ops, size, 2)
		win.Frame(&ops)
		img := image.NewRGBA(image.Rectangle{Max: size})
		win.Screenshot(img)
		f, _ := os.Create(filepath.Join(dir, name+".png"))
		png.Encode(f, img)
		f.Close()
	}
	for _, light := range []bool{false, true} {
		applyTheme(light, k.th)
		k.openPalette()
		k.fullFrame(&ops, size, 2)
		shot("palette-empty-" + themeName(light))
		k.search("dark")
		k.movePalette(1)
		shot("palette-dark-" + themeName(light))
		k.closePalette(layout.Context{Source: k.r.Source(), Ops: new(op.Ops)})
	}
	// Half way in.
	applyTheme(false, k.th)
	motionOff = false
	k.openPalette()
	k.fullFrame(&ops, size, 2)
	for _, at := range []int{15, 50, 85} {
		k.paletteUI.opened = time.Now().Add(-paletteIn * time.Duration(at) / 100)
		shot(fmt.Sprintf("palette-opening-%d", at))
	}
	k.closePalette(layout.Context{Source: k.r.Source(), Ops: new(op.Ops)})
	motionOff = true
	k.showSetting(layout.Context{Now: time.Now()}, "Stabiliser")
	k.fullFrame(&ops, size, 2)
	shot("palette-setting")
}

// The card on Home that says ⌘P searches: once, and gone for good after.
func TestSearchIntroShowsOnce(t *testing.T) {
	k := newPaletteApp(t)
	k.cfg.HomeTourDone, k.cfg.SearchIntroDone = true, false
	k.isPane = false // only a window's left side shows it
	k.home = true
	if !k.showSearchIntro() {
		t.Fatal("not shown on Home")
	}
	k.press(0, key.NameEscape)
	if !k.cfg.SearchIntroDone || !settings.Load().SearchIntroDone {
		t.Fatal("Esc didn't put it away for good")
	}
	// Pressing ⌘P while it shows counts as having read it.
	k.cfg.SearchIntroDone = false
	k.press(kSC, "P")
	if !k.paletteUI.on {
		t.Fatal("⌘P didn't open the search over the card")
	}
	if !k.cfg.SearchIntroDone {
		t.Fatal("⌘P didn't put the card away")
	}
	// Not before the tour of Home.
	k.closePalette(layout.Context{Source: k.r.Source(), Ops: new(op.Ops)})
	k.cfg.SearchIntroDone, k.cfg.HomeTourDone = false, false
	if k.showSearchIntro() {
		t.Error("shown before Home's tour")
	}
}

func TestSearchInHelpMenuAndSheet(t *testing.T) {
	resetKeys()
	defer resetKeys()
	it, ok := findItem(menus(menuState{}, true), "act:"+string(actPalette))
	if !ok || it.Label != "Search Everything…" {
		t.Fatalf("Help menu: %v %+v", ok, it)
	}
	if m := menus(menuState{}, true); m[len(m)-1].Title != "Help" || m[len(m)-1].Items[0].ID != "act:"+string(actPalette) {
		t.Error("search isn't first in the Help menu")
	}
	found := false
	for _, r := range sheetRows() {
		found = found || r.id == actPalette
	}
	if !found {
		t.Error("the shortcuts sheet doesn't list it")
	}
}

func TestSearchIntroSnapshot(t *testing.T) {
	dir := os.Getenv("UI_SNAP")
	if dir == "" {
		t.Skip("UI_SNAP not set")
	}
	k := newPaletteApp(t)
	k.cfg.HomeTourDone, k.cfg.SearchIntroDone = true, false
	k.home = true
	size := image.Pt(2400, 1500)
	var ops op.Ops
	shot := func(name string) {
		win, err := headless.NewWindow(size.X, size.Y)
		if err != nil {
			t.Skip(err)
		}
		defer win.Release()
		k.fullFrame(&ops, size, 2)
		win.Frame(&ops)
		img := image.NewRGBA(image.Rectangle{Max: size})
		win.Screenshot(img)
		f, _ := os.Create(filepath.Join(dir, name+".png"))
		png.Encode(f, img)
		f.Close()
	}
	k.isPane = false
	ok := k.showSearchIntro()
	k.isPane = true
	if !ok {
		t.Fatal("card not shown")
	}
	// isPane hides the card in tests; draw it as a window would.
	k.fullFrame(&ops, size, 2)
	win, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skip(err)
	}
	ops.Reset()
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 2, PxPerSp: 2}, Now: time.Now(), Constraints: layout.Exact(size), Source: k.r.Source()}
	k.homeView(gtx)
	k.searchIntro(gtx)
	win.Frame(&ops)
	img := image.NewRGBA(image.Rectangle{Max: size})
	win.Screenshot(img)
	f, _ := os.Create(filepath.Join(dir, "search-intro.png"))
	png.Encode(f, img)
	f.Close()
	win.Release()

	k.cfg.SearchIntroDone = true
	k.openShortcuts()
	shot("shortcuts-sheet")
}

func TestPaletteExtendedSearch(t *testing.T) {
	defer func() {
		accentName = ""
		lastDarkTheme, lastLightTheme = "dark", "light"
		applyThemeNamed("dark", nil)
	}()
	k := newPaletteApp(t)
	k.home = false
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Now: time.Now()}
	runQuery := func(q, wantSub string) paletteItem {
		t.Helper()
		k.openPalette()
		k.paletteUI.field.SetText(q)
		k.refilterPalette()
		for i, it := range k.paletteUI.found {
			if strings.Contains(strings.ToLower(it.label), strings.ToLower(wantSub)) {
				k.runPalette(gtx, i)
				return it
			}
		}
		t.Fatalf("query %q did not match %q", q, wantSub)
		return paletteItem{}
	}

	// Themes & accents.
	runQuery("crimson", "Velvet crimson")
	if currentThemeName() != "crimson" {
		t.Errorf("palette theme = %q, want crimson", currentThemeName())
	}
	runQuery("matcha", "Matcha glass")
	if currentThemeName() != "matcha" || !lightTheme {
		t.Errorf("palette theme = %q (light=%v), want matcha", currentThemeName(), lightTheme)
	}
	runQuery("accent green", "Accent: Green")
	if accentName != "green" {
		t.Errorf("accentName = %q, want green", accentName)
	}

	// Pen styles, favourite pens & shapes inside a notebook.
	runQuery("glitter", "Glitter pen")
	if k.cv.Tool != canvas.Pen || k.cv.PenStyle != ink.Glitter {
		t.Errorf("pen tool=%v style=%v, want Glitter", k.cv.Tool, k.cv.PenStyle)
	}
	runQuery("hexagon", "Shape: Hexagon")
	if k.cv.Tool != canvas.Shape || k.cv.ShapeKind != ink.Hexagon {
		t.Errorf("shape tool=%v kind=%v, want Hexagon", k.cv.Tool, k.cv.ShapeKind)
	}

	// Page ruling & page jump.
	k.doc.Pages = append(k.doc.Pages,
		document.NewPage(a4W, a4H, document.StylePlain, document.White),
		document.NewPage(a4W, a4H, document.StylePlain, document.White),
		document.NewPage(a4W, a4H, document.StylePlain, document.White),
	)
	k.setDocument(k.doc, k.path)
	k.fullFrame(&ops, image.Pt(1200, 800), 1)
	k.openPalette()
	k.paletteUI.field.SetText("page 3")
	k.refilterPalette()
	if len(k.paletteUI.found) == 0 || k.paletteUI.found[0].label != "Go to page 3" {
		t.Fatalf("page jump got %v", k.paletteUI.found)
	}
	k.runPalette(gtx, 0)
	for range 30 {
		if k.cv.Current() == 2 {
			break
		}
		time.Sleep(10 * time.Millisecond)
		k.fullFrame(&ops, image.Pt(1200, 800), 1)
	}
	if k.cv.Current() != 2 {
		t.Errorf("Current() = %d, want 2 (page 3)", k.cv.Current())
	}

	// Instant calculator / unit converter.
	k.openPalette()
	k.paletteUI.field.SetText("100 cm to m")
	k.refilterPalette()
	if len(k.paletteUI.found) == 0 || k.paletteUI.found[0].label != "= 1 m" {
		t.Fatalf("calc got %v", k.paletteUI.found)
	}

	// Templates, folders & #tags.
	runQuery("cornell", "New: Cornell notes")
	if len(k.doc.Pages) == 0 {
		t.Fatal("template created empty doc")
	}

	dir := k.cfg.Dir()
	sub := filepath.Join(dir, "Physics")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	notePath := filepath.Join(sub, "Optics.dott")
	f, err := os.Create(notePath)
	if err != nil {
		t.Fatal(err)
	}
	err = document.Save(f, document.New())
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	marks.Load()
	defer marks.Load()
	if err := marks.AddTags(notePath, "physics"); err != nil {
		t.Fatal(err)
	}
	k.paletteUI.notes = listNotebooks(dir)
	k.paletteUI.field.SetText("#physics")
	k.refilterPalette()
	if len(k.paletteUI.found) == 0 || k.paletteUI.found[0].label != "#physics" {
		t.Fatalf("#tag got %v", k.paletteUI.found)
	}
	k.runPalette(gtx, 0)
	if !k.home || k.homeUI.search.Text() != "#physics" {
		t.Errorf("after #tag: home=%v search=%q", k.home, k.homeUI.search.Text())
	}

	k.openPalette()
	k.paletteUI.notes = listNotebooks(dir)
	k.paletteUI.field.SetText("Physics")
	k.refilterPalette()
	foundFolder := false
	for i, it := range k.paletteUI.found {
		if it.kind == palLibrary && it.label == "Physics" {
			foundFolder = true
			k.runPalette(gtx, i)
			break
		}
	}
	if !foundFolder {
		t.Fatal("folder Physics not found in palette")
	}
	if k.homeDir() != sub {
		t.Errorf("homeDir() = %q, want %q", k.homeDir(), sub)
	}
}

func TestPaletteBlurHelper(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 20, 20))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i+3] = 0xff
	}
	img.Pix[10*img.Stride+10*4] = 250 // bright impulse at center
	boxBlurRGBA(img, 2)
	center := img.Pix[10*img.Stride+10*4]
	neighbor := img.Pix[10*img.Stride+11*4]
	if center == 250 || center == 0 || neighbor == 0 {
		t.Fatalf("unexpected blur values center=%d neighbor=%d", center, neighbor)
	}
}

func TestPaletteClosingAnimation(t *testing.T) {
	k := newPaletteApp(t)
	var ops op.Ops
	size := image.Pt(1200, 800)
	k.fullFrame(&ops, size, 1)

	k.press(kSC, "P")
	k.fullFrame(&ops, size, 1)
	if !k.paletteUI.on || k.paletteUI.lastW == 0 {
		t.Fatalf("palette failed to lay out: on=%v lastW=%d", k.paletteUI.on, k.paletteUI.lastW)
	}
	k.press(0, key.NameEscape)
	if k.paletteUI.on {
		t.Fatal("Esc should immediately clear paletteUI.on")
	}
	if !k.paletteUI.closing {
		t.Fatal("Esc should start closing animation")
	}
	// Render across fold, veil+shrink, dot fade, and completion without panicking.
	for _, frac := range []float32{0.20, 0.55, 0.88} {
		k.paletteUI.closeAt = time.Now().Add(-time.Duration(float32(paletteClose) * frac))
		k.fullFrame(&ops, size, 1)
		if !k.paletteUI.closing {
			t.Fatalf("closing stopped early at frac=%.2f", frac)
		}
	}
	k.paletteUI.closeAt = time.Now().Add(-paletteClose - time.Millisecond)
	k.fullFrame(&ops, size, 1)
	if k.paletteUI.closing {
		t.Fatal("closing animation did not finish after paletteClose elapsed")
	}
}
