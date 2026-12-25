package canvas

import (
	"image"
	"image/color"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"dot/internal/document"
	inp "dot/internal/input"
)

// The rich editing layout hides the markers: caret stops for the marker
// runes sit at the visible text beside them.
func TestLayoutRichEditStops(t *testing.T) {
	text := "a **bold** c"
	lay := LayoutRichEdit(text, FontAttr("Sans", false, false), 14, 0, MeasureLine)
	// Raw runes: 0:a 1:space 2:* 3:* 4:b 5:o 6:l 7:d 8:* 9:* 10:space 11:c
	if len(lay.Stops) != len([]rune(text))+1 {
		t.Fatalf("stops %d, want %d", len(lay.Stops), len([]rune(text))+1)
	}
	start, end := lay.Stops[4], lay.Stops[8]
	if start.X >= end.X {
		t.Fatalf("bold word has no width: %v..%v", start.X, end.X)
	}
	for _, mk := range []int{3} { // inside the opening **
		if lay.Stops[mk].X != lay.Stops[4].X {
			t.Errorf("stop %d at %v, want the bold start %v", mk, lay.Stops[mk].X, lay.Stops[4].X)
		}
		if lay.Stops[mk].Click {
			t.Errorf("stop %d inside a marker should not be clickable", mk)
		}
	}
	for _, mk := range []int{9} { // inside the closing ** sits at the word's end
		if lay.Stops[mk].X != lay.Stops[8].X {
			t.Errorf("stop %d at %v, want the bold end %v", mk, lay.Stops[mk].X, lay.Stops[8].X)
		}
	}
	// Clicking halfway through the bold word lands on a visible boundary
	// inside it, not on a hidden marker.
	mid := f32.Pt((lay.Stops[5].X+lay.Stops[6].X)/2, lay.Stops[5].Y+2)
	if got := lay.caretAt(mid); got < 4 || got > 8 {
		t.Fatalf("click in bold word gave stop %d", got)
	}
}

// A formatted box laid out for editing has the same words and styles as
// the final layout, without its markers in the runs.
func TestLayoutRichEditHidesMarkers(t *testing.T) {
	text := "a **bold** *it*\n- item\n[ ] task"
	lay := LayoutRichEdit(text, FontAttr("Sans", false, false), 14, 0, MeasureLine)
	var bold, italic, item, task bool
	for _, r := range lay.Runs {
		if strings.Contains(r.Text, "*") || strings.Contains(r.Text, "- ") || strings.Contains(r.Text, "[ ]") {
			t.Fatalf("a marker was drawn: %q", r.Text)
		}
		switch r.Text {
		case "bold":
			bold = r.Bold && !r.Italic
		case "it":
			italic = r.Italic && !r.Bold
		case "item":
			item = true
		case "task":
			task = true
		}
	}
	if !bold || !italic || !item || !task {
		t.Fatalf("missing styled words: %+v", lay.Runs)
	}
	if len(lay.Marks) != 2 || lay.Marks[0].Kind != document.BulletLine || lay.Marks[1].Kind != document.TaskLine {
		t.Fatalf("marks %+v", lay.Marks)
	}
}

// The markers for strikethrough, inline code and links are hidden while
// editing too, with every raw rune boundary mapped to a caret stop.
func TestLayoutRichEditExtras(t *testing.T) {
	url := "https://example.com"
	text := "a ~~old~~ `code` [site](" + url + ") end"
	lay := LayoutRichEdit(text, FontAttr("Sans", false, false), 14, 0, MeasureLine)
	if len(lay.Stops) != len([]rune(text))+1 {
		t.Fatalf("stops %d, want %d", len(lay.Stops), len([]rune(text))+1)
	}
	var old, code, site bool
	for _, r := range lay.Runs {
		if strings.ContainsAny(r.Text, "~`") || strings.Contains(r.Text, url) || strings.Contains(r.Text, "](") {
			t.Fatalf("a marker or URL was drawn: %q", r.Text)
		}
		switch r.Text {
		case "old":
			old = r.Strike && !r.Code
		case "code":
			fam, _, _ := ParseFont(r.FontAttr("Sans", false, false))
			code = r.Code && fam == "Mono"
		case "site":
			site = r.Link == url && !r.Code
		}
	}
	if !old || !code || !site {
		t.Fatalf("extras lost in edit layout: old %v code %v site %v in %+v", old, code, site, lay.Runs)
	}
}

// Clicking a formatted box while editing puts the caret at the visible
// word rather than at the hidden marker positions, and keeps editing.
func TestRichEditorPointer(t *testing.T) {
	c, frame := addPageCanvas(t)
	d := c.Doc
	page := d.Pages[0]
	c.CentreOn(page, f32.Pt(200, 200))
	frame()
	txt := "a **bold** c"
	c.startText(page, f32.Pt(100, 100))
	c.editor.SetText(txt)
	c.editor.SetCaret(0, 0)
	frame() // register the rich box's pointer area
	te := c.editing
	if te == nil {
		t.Fatal("not editing")
	}
	at := c.toScreen(page, te.pos)
	lay := LayoutRichEdit(txt, FontAttr(te.family, te.bold, te.italic), te.size, te.wrap, MeasureLine)
	// Click between the 'o' and 'l' of "bold" (raw boundary 6).
	stop := lay.Stops[6]
	click := f32.Pt(at.X+stop.X*c.scale, at.Y+(stop.Y+lay.LineH*0.5)*c.scale)
	frame(
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: click, Time: time.Second},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: click, Time: time.Second},
	)
	if c.editing == nil {
		t.Fatal("clicking inside the box should not commit it")
	}
	if s, e := c.editor.Selection(); s != 6 || e != 6 {
		t.Fatalf("click between o and l gave selection %d..%d, want 6..6", s, e)
	}

	// Dragging from there to the end of the line selects through the
	// closing markers to the visible end.
	c.editing.clickAt = time.Time{}
	from := f32.Pt(at.X+stop.X*c.scale, at.Y+(stop.Y+lay.LineH*0.5)*c.scale)
	end := lay.Stops[len([]rune(txt))]
	to := f32.Pt(at.X+end.X*c.scale, at.Y+(end.Y+lay.LineH*0.5)*c.scale)
	frame(
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: from, Time: 2 * time.Second},
		pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: to, Time: 3 * time.Second},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: to, Time: 4 * time.Second},
	)
	s, e := c.editor.Selection()
	if min(s, e) != 6 || max(s, e) != len([]rune(txt)) {
		t.Fatalf("drag selection %d..%d", s, e)
	}
}

// Enter on a bullet or task line starts a new bullet or (open) task on
// the next line; Backspace removes a marker as one step. Plain lines keep
// the ordinary newline.
func TestRichEnterContinuesList(t *testing.T) {
	doc := document.New()
	c := New(doc, &document.History{}, inp.NewProvider(), material.NewTheme())
	var r input.Router
	now := time.Now()
	frame := func(evs ...event.Event) {
		for _, e := range evs {
			r.Queue(e)
		}
		var ops op.Ops
		now = now.Add(16 * time.Millisecond)
		gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 2, PxPerSp: 2}, Now: now,
			Constraints: layout.Exact(image.Pt(1000, 1600)), Source: r.Source()}
		c.Layout(gtx)
		r.Frame(&ops)
	}
	frame()
	page := doc.Pages[0]
	c.CentreOn(page, f32.Pt(200, 200))
	c.startText(page, f32.Pt(100, 100))
	frame()
	frame()
	set := func(text string, caret int) {
		c.editor.SetText(text)
		c.editor.SetCaret(caret, caret)
		frame()
		frame()
	}
	press := func(name key.Name) {
		frame(key.Event{Name: name, State: key.Press})
		frame(key.Event{Name: name, State: key.Release})
	}
	for _, tc := range []struct {
		in, want string
		caret    int
	}{
		{"- milk", "- milk\n- ", 6},
		{"[ ] task", "[ ] task\n[ ] ", 9},
		{"[x] done", "[x] done\n[ ] ", 9},
		{"plain", "plain\n", 5},
		{"- milk", "- mi\n- lk", 4}, // split in the middle
	} {
		set(tc.in, tc.caret)
		press(key.NameReturn)
		if got := c.editor.Text(); got != tc.want {
			t.Errorf("Enter on %q: %q, want %q", tc.in, got, tc.want)
		}
		if s, e := c.editor.Selection(); s != e {
			t.Errorf("Enter on %q left a selection %d..%d", tc.in, s, e)
		}
	}
	// An empty item after another line collapses back into that line.
	set("- milk", 6)
	press(key.NameReturn)
	if got := c.editor.Text(); got != "- milk\n- " {
		t.Fatalf("enter on a bullet: %q", got)
	}
	press(key.NameDeleteBackward)
	if got := c.editor.Text(); got != "- milk" {
		t.Errorf("backspace on the new empty bullet: %q", got)
	}
	if s, e := c.editor.Selection(); s != 6 || e != 6 {
		t.Errorf("caret after removing the empty bullet: %d..%d", s, e)
	}
	// Backspace at the start of an item's text drops just its marker.
	set("- milk", 2)
	press(key.NameDeleteBackward)
	s, e := c.editor.Selection()
	if got := c.editor.Text(); got != "milk" || s != 0 || e != 0 {
		t.Errorf("backspace at a bullet's text: %q (%d..%d)", got, s, e)
	}
	set("[ ] task", 4)
	press(key.NameDeleteBackward)
	if got := c.editor.Text(); got != "task" {
		t.Errorf("backspace at a task's text: %q", got)
	}
}

func TestRichHeadingsLayout(t *testing.T) {
	lay := LayoutRichEdit("# Title\n## Sub\nplain", FontAttr("Sans", false, false), 14, 0, MeasureLine)
	if len(lay.Marks) != 0 {
		t.Errorf("headings must not draw bullet marks: %v", lay.Marks)
	}
	if len(lay.Runs) != 3 {
		t.Fatalf("runs: %d", len(lay.Runs))
	}
	if !lay.Runs[0].Bold || lay.Runs[0].Size <= 14 {
		t.Errorf("title run: bold=%v size=%v", lay.Runs[0].Bold, lay.Runs[0].Size)
	}
	if lay.Runs[0].Size <= lay.Runs[1].Size {
		t.Errorf("title %v should be bigger than subtitle %v", lay.Runs[0].Size, lay.Runs[1].Size)
	}
	if lay.Runs[1].Bold || lay.Runs[2].Size != 14 || lay.Runs[2].Bold {
		t.Errorf("subtitle/plain runs: %+v %+v", lay.Runs[1], lay.Runs[2])
	}
	if len(lay.Lines) != 3 || lay.Lines[0].H <= lay.Lines[2].H {
		t.Errorf("line heights: %+v", lay.Lines)
	}
	// The same layout feeds the screen and the exports.
	flat := LayoutRich(mustText(t, "# Title", 14), MeasureLine)
	if len(flat.Runs) != 1 || flat.Runs[0].Size != lay.Runs[0].Size {
		t.Errorf("export layout differs: %+v", flat.Runs)
	}
}

func mustText(t *testing.T, text string, size float32) *document.RawElement {
	t.Helper()
	e := document.NewText(f32.Pt(0, 0), size, color.NRGBA{0, 0, 0, 255}, text)
	e.SetAttr(document.RichAttr, "1")
	return e
}

func TestRichHeadingsAndSlash(t *testing.T) {
	doc := document.New()
	c := New(doc, &document.History{}, inp.NewProvider(), material.NewTheme())
	var r input.Router
	now := time.Now()
	frame := func(evs ...event.Event) {
		for _, e := range evs {
			r.Queue(e)
		}
		var ops op.Ops
		now = now.Add(16 * time.Millisecond)
		gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 2, PxPerSp: 2}, Now: now,
			Constraints: layout.Exact(image.Pt(1000, 1600)), Source: r.Source()}
		c.Layout(gtx)
		r.Frame(&ops)
	}
	frame()
	page := doc.Pages[0]
	c.CentreOn(page, f32.Pt(200, 200))
	c.startText(page, f32.Pt(100, 100))
	frame()
	frame()
	set := func(text string, caret int) {
		c.editor.SetText(text)
		c.editor.SetCaret(caret, caret)
		frame()
		frame()
	}
	press := func(name key.Name) {
		frame(key.Event{Name: name, State: key.Press})
		frame(key.Event{Name: name, State: key.Release})
	}

	// Enter on a title starts a plain line, not another title.
	set("# Title", 7)
	press(key.NameReturn)
	if got := c.editor.Text(); got != "# Title\n" {
		t.Errorf("Enter on a title: %q", got)
	}
	// Backspace at a title's text drops the whole "# " marker in one step.
	set("# Title", 2)
	press(key.NameDeleteBackward)
	if got := c.editor.Text(); got != "Title" {
		t.Errorf("backspace at a title's text: %q", got)
	}

	// "/" opens the command menu; ↓ picks, Enter applies.
	set("/", 1)
	if !c.SlashOpen() {
		t.Fatal("the / menu didn't open")
	}
	press(key.NameDownArrow)
	press(key.NameReturn)
	if got := c.editor.Text(); got != "## " {
		t.Errorf("subtitle choice: %q", got)
	}
	if c.SlashOpen() {
		t.Error("the menu stayed open after choosing")
	}
	// The other choices write their markers; Paragraph removes the slash.
	for i, want := range []string{"# ", "## ", "", "- ", "[ ] "} {
		set("/", 1)
		c.chooseSlash(c.editing, i)
		if got := c.editor.Text(); got != want {
			t.Errorf("choice %d: %q, want %q", i, got, want)
		}
	}
	// Typing past the slash closes the menu; Esc closes it too.
	set("/", 1)
	c.editor.Insert("x")
	frame()
	frame()
	if c.SlashOpen() {
		t.Error("the menu stayed open after typing /x")
	}
	set("/", 1)
	c.CloseSlash()
	if c.SlashOpen() {
		t.Error("CloseSlash didn't close the menu")
	}
	if c.editor.Text() != "/" {
		t.Errorf("closing the menu changed the text: %q", c.editor.Text())
	}

	// The command menu is available after existing text and on later lines,
	// not only when the whole line is a single slash.
	for _, tc := range []struct {
		name, text, want string
		caret, choice    int
	}{
		{name: "after text", text: "hello/", want: "# hello", caret: 6, choice: 0},
		{name: "later line", text: "first\nsecond/", want: "first\n- second", caret: 13, choice: 3},
		{name: "replace marker", text: "- item/", want: "# item", caret: 7, choice: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			set(tc.text, tc.caret)
			if !c.SlashOpen() {
				t.Fatalf("the / menu didn't open for %q", tc.text)
			}
			c.chooseSlash(c.editing, tc.choice)
			if got := c.editor.Text(); got != tc.want {
				t.Errorf("choice for %q: %q, want %q", tc.text, got, tc.want)
			}
		})
	}
}

func TestUnderlineDefaultText(t *testing.T) {
	c, _ := addPageCanvas(t)
	c.SetTextUnderline(true)
	page := c.Doc.Pages[0]
	c.startText(page, f32.Pt(100, 100))
	c.editor.SetText("hello")
	c.commitText()

	var e *document.RawElement
	for _, it := range page.TopLayer().Items {
		if r, ok := it.(*document.RawElement); ok && r.Text() == "hello" {
			e = r
		}
	}
	if e == nil {
		t.Fatal("committed text box not found")
	}
	if got := e.Attr(document.UnderlineAttr); got != "1" {
		t.Fatalf("underline attribute = %q, want 1", got)
	}
	for _, r := range LayoutRich(e, MeasureLine).Runs {
		if !r.Underline {
			t.Errorf("default underline missing from %q", r.Text)
		}
	}
}

func TestEditorSelectAllUndoAndDelay(t *testing.T) {
	doc := document.New()
	c := New(doc, &document.History{}, inp.NewProvider(), material.NewTheme())
	var r input.Router
	now := time.Now()
	frame := func(evs ...event.Event) {
		for _, e := range evs {
			r.Queue(e)
		}
		var ops op.Ops
		now = now.Add(16 * time.Millisecond)
		gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 2, PxPerSp: 2}, Now: now,
			Constraints: layout.Exact(image.Pt(1000, 1600)), Source: r.Source()}
		c.Layout(gtx)
		r.Frame(&ops)
	}
	frame()
	page := doc.Pages[0]
	c.CentreOn(page, f32.Pt(200, 200))
	c.startText(page, f32.Pt(100, 100))
	frame()
	frame()
	c.editor.SetText("hello world")
	c.editor.SetCaret(3, 3)
	frame()
	frame()
	// ⌘A selects the box's text, not the page's objects.
	frame(key.Event{Name: "A", Modifiers: key.ModShortcut, State: key.Press})
	frame(key.Event{Name: "A", Modifiers: key.ModShortcut, State: key.Release})
	if s, e := c.editor.Selection(); s != 0 || e != len([]rune("hello world")) {
		t.Errorf("⌘A selection: %d..%d", s, e)
	}
	// ⌘Z undoes the typing in the box.
	c.editor.SetText("abc")
	c.editor.SetCaret(3, 3)
	frame()
	frame()
	c.editor.Insert("d")
	frame()
	frame()
	if got := c.editor.Text(); got != "abcd" {
		t.Fatalf("typed: %q", got)
	}
	frame(key.Event{Name: "Z", Modifiers: key.ModShortcut, State: key.Press})
	frame(key.Event{Name: "Z", Modifiers: key.ModShortcut, State: key.Release})
	if got := c.editor.Text(); got != "abc" {
		t.Errorf("⌘Z in the box: %q, want abc", got)
	}

	// The format bar's delay is configurable: 0.5 s expires after a second,
	// the default (0) keeps it for 2 s.
	c.editing = &textEdit{}
	c.typedAt = time.Now()
	c.now = c.typedAt
	c.TypingIdleFor = 500 * time.Millisecond
	if !c.TypingActive() {
		t.Error("typing not active right after typing")
	}
	c.now = c.typedAt.Add(time.Second)
	if c.TypingActive() {
		t.Error("0.5 s delay still active after 1 s")
	}
	c.TypingIdleFor = 0
	if !c.TypingActive() {
		t.Error("the default 2 s delay expired after 1 s")
	}
	c.now = c.typedAt.Add(3 * time.Second)
	if c.TypingActive() {
		t.Error("the default 2 s delay outlived 3 s")
	}
}

func TestSelectionBarStyleAndColorClick(t *testing.T) {
	c, frame := addPageCanvas(t)
	page := c.Doc.Pages[0]
	c.startText(page, f32.Pt(100, 100))
	c.editor.SetText("hello world")
	// Backward selection of "world" (11 -> 6) must still show the selection bar.
	c.editor.SetCaret(11, 6)
	frame()
	if c.editing == nil || len(c.editing.selBarRects) < 11 {
		t.Fatalf("selection bar not laid out: rects=%d", len(c.editing.selBarRects))
	}

	// Clicking the Bold button (index 0) must keep editing open and bold only "world".
	bRect := c.editing.selBarRects[0]
	bMid := f32.Pt(float32(bRect.Min.X+bRect.Dx()/2), float32(bRect.Min.Y+bRect.Dy()/2))
	frame(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: bMid})
	frame(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: bMid})
	if c.editing == nil {
		t.Fatal("clicking selection bar committed/closed the text box")
	}
	if got := c.editor.Text(); got != "hello **world**" {
		t.Fatalf("after bold click: got %q, want %q", got, "hello **world**")
	}

	// Clicking a colour swatch (index 10 = blue) must colour only "world".
	cRect := c.editing.selBarRects[10]
	cMid := f32.Pt(float32(cRect.Min.X+cRect.Dx()/2), float32(cRect.Min.Y+cRect.Dy()/2))
	frame(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: cMid})
	frame(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: cMid})
	if c.editing == nil {
		t.Fatal("clicking colour swatch committed/closed the text box")
	}
	if got := c.editor.Text(); got != "hello {c:#2b7affff}**world**{/c}" {
		t.Fatalf("after colour click: got %q, want %q", got, "hello {c:#2b7affff}**world**{/c}")
	}
}
