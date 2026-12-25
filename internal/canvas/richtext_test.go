package canvas

import (
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/pointer"

	"dot/internal/document"
)

func richBox(text string, wrap float32) *document.RawElement {
	e := document.NewText(f32.Pt(100, 100), 14, document.Black, text)
	e.SetAttr(document.RichAttr, "1")
	if wrap > 0 {
		e.SetAttr(document.WrapAttr, document.FormatNum(wrap))
	}
	return e
}

// Lines wrap to the box's width, with a hanging indent after a bullet or
// a checkbox, and each line has its mark.
func TestLayoutRich(t *testing.T) {
	e := richBox("**Title** *here*\n- a bullet that is long enough to wrap onto more lines than one\n[ ] task\n[x] done", 160)
	lay := LayoutRich(e, MeasureLine)
	if lay.W != 160 {
		t.Fatalf("width %v, want the box's 160", lay.W)
	}
	if len(lay.Marks) != 3 || lay.Marks[0].Kind != document.BulletLine || lay.Marks[2].Kind != document.TaskDoneLine || lay.Marks[2].Src != 3 {
		t.Fatalf("marks %+v", lay.Marks)
	}
	var title, here bool
	indent, wrapped := float32(0), 0
	for _, r := range lay.Runs {
		if r.Text == "Title" && r.Bold && !r.Italic {
			title = true
		}
		if r.Text == "here" && r.Italic {
			here = true
		}
		if r.X+MeasureLine(FontAttr("Sans", r.Bold, r.Italic), 14, r.Text) > 160+0.5 {
			t.Errorf("%q runs past the box's edge", r.Text)
		}
		if r.Y > lay.LineH*0.5 && r.Y < lay.LineH*4 && !strings.Contains(r.Text, "task") {
			indent = r.X
			wrapped++
		}
		if r.Done != (r.Text == "done") {
			t.Errorf("%q done = %v", r.Text, r.Done)
		}
	}
	if !title || !here {
		t.Fatal("bold or italic lost")
	}
	if wrapped < 2 || indent < 14 {
		t.Fatalf("the bullet's text should wrap with an indent (%d lines, indent %v)", wrapped, indent)
	}
	if b, _ := document.ItemBounds(e); b.Max.X-b.Min.X != 160 || b.Max.Y-b.Min.Y != lay.H {
		t.Fatalf("bounds %v don't match the layout %vx%v", b, lay.W, lay.H)
	}
}

// Strikethrough, inline code and links lay out in their own styles, with
// their markers hidden and code measured in the Mono face.
func TestLayoutRichExtras(t *testing.T) {
	url := "https://example.com"
	e := richBox("a ~~old~~ `code` [site]("+url+") end", 0)
	lay := LayoutRich(e, MeasureLine)
	var old, code, site bool
	for _, r := range lay.Runs {
		if strings.ContainsAny(r.Text, "~`") || strings.Contains(r.Text, url) {
			t.Fatalf("a marker or URL was drawn: %q", r.Text)
		}
		switch r.Text {
		case "old":
			old = r.Strike
		case "code":
			fam, _, _ := ParseFont(r.FontAttr("Serif", false, false))
			code = r.Code && fam == "Mono"
		case "site":
			site = r.Link == url
		}
	}
	if !old || !code || !site {
		t.Fatalf("extras lost: old %v code %v site %v in %+v", old, code, site, lay.Runs)
	}
}

func TestLayoutRichUnderline(t *testing.T) {
	e := richBox("plain __under__ **bold __both__**", 0)
	lay := LayoutRich(e, MeasureLine)
	var under, both bool
	for _, r := range lay.Runs {
		if strings.Contains(r.Text, "__") {
			t.Fatalf("underline marker was drawn: %q", r.Text)
		}
		if strings.Contains(r.Text, "under") && r.Underline {
			under = true
		}
		if strings.Contains(r.Text, "both") && r.Underline && r.Bold {
			both = true
		}
	}
	if !under || !both {
		t.Fatalf("underline styles lost: %+v", lay.Runs)
	}

	// The box-wide default underlines every run, including plain text.
	e.SetAttr(document.UnderlineAttr, "1")
	for _, r := range LayoutRich(e, MeasureLine).Runs {
		if !r.Underline {
			t.Errorf("box-wide underline missing from %q", r.Text)
		}
	}
}

// Clicking bold or italic on a mixed selection makes all of the visible
// selection bold/italic rather than wrapping the markers; clicking again
// removes it. The surrounding lines and list prefixes stay as they were.
func TestFormatTextMixedStyles(t *testing.T) {
	c, frame := addPageCanvas(t)
	d := document.New()
	c.SetDocument(d)
	frame()
	c.startText(d.Pages[0], f32.Pt(100, 100))
	set := func(s string, a, b int) { c.editor.SetText(s); c.editor.SetCaret(a, b) }

	// The whole line is partly bold: bold normalises it to all bold, then
	// unwraps it.
	mixed := "one **two** three"
	set(mixed, 0, len([]rune(mixed)))
	if !c.FormatText("bold") || c.editor.Text() != "**one two three**" {
		t.Fatalf("mixed bold: %q", c.editor.Text())
	}
	if s, e := c.editor.Selection(); s != 2 || e != len([]rune("**one two three**"))-2 {
		t.Fatalf("selection after normalising bold: %d..%d", s, e)
	}
	c.FormatText("bold")
	if got := c.editor.Text(); got != "one two three" {
		t.Fatalf("bold off: %q", got)
	}

	// Only the selected words change; a partial bold selection extends
	// bold over all the visible selected words.
	set("a **bold** plain", 0, 8)
	if !c.FormatText("bold") || c.editor.Text() != "**a bold** plain" {
		t.Fatalf("partial mixed bold: %q", c.editor.Text())
	}
	// Italic behaves the same way.
	set("a *it* plain", 0, 6)
	if !c.FormatText("italic") || c.editor.Text() != "*a it* plain" {
		t.Fatalf("partial mixed italic: %q", c.editor.Text())
	}
	// A bullet's prefix is kept and untouched lines stay byte for byte.
	set("- **one** two\nplain *it*", 0, 13)
	if !c.FormatText("bold") || c.editor.Text() != "- **one two**\nplain *it*" {
		t.Fatalf("bold in a bullet: %q", c.editor.Text())
	}
	// Styling a link's label keeps the destination, and formatting text
	// beside a mixed-style link keeps the whole link together.
	url := "https://example.com"
	set("[site]("+url+")", 1, 5)
	if !c.FormatText("italic") || c.editor.Text() != "[*site*]("+url+")" {
		t.Fatalf("italic link label: %q", c.editor.Text())
	}
	linked := "[**bold** link](" + url + ") plain"
	set(linked, len([]rune(linked))-5, len([]rune(linked)))
	if !c.FormatText("bold") || c.editor.Text() != "[**bold** link]("+url+") **plain**" {
		t.Fatalf("bold beside a link: %q", c.editor.Text())
	}

	// Underline uses the same selection and toggle behavior as bold/italic.
	set("a plain", 2, 7)
	if !c.FormatText("underline") || c.editor.Text() != "a __plain__" {
		t.Fatalf("underline on: %q", c.editor.Text())
	}
	c.FormatText("underline")
	if got := c.editor.Text(); got != "a plain" {
		t.Fatalf("underline off: %q", got)
	}
	set("**bold**", 0, len([]rune("**bold**")))
	if !c.FormatText("underline") || c.editor.Text() != "**__bold__**" {
		t.Fatalf("underline with bold: %q", c.editor.Text())
	}
}

// Tapping a checkbox ticks it (one undo step); tapping again unticks it;
// a plain text box's "[ ]" is just text.
func TestTickTask(t *testing.T) {
	c, frame := addPageCanvas(t)
	d := document.New()
	page := d.Pages[0]
	box := richBox("[ ] milk\n[ ] eggs", 0)
	plain := document.NewText(f32.Pt(100, 300), 14, document.Black, "[ ] not a task")
	page.TopLayer().Items = append(page.TopLayer().Items, box, plain)
	c.SetDocument(d)
	c.CentreOn(page, f32.Pt(200, 200))
	frame()
	c.SetTool(Pen)
	tap := func(at f32.Point) {
		for _, k := range []pointer.Kind{pointer.Press, pointer.Release} {
			frame(pointer.Event{Kind: k, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: c.toScreen(page, at), Time: time.Second})
		}
	}
	mk := richLayout(box).Marks[1] // eggs
	tap(f32.Pt(100+mk.X+mk.Size/2, 100+mk.Y+mk.Size/2))
	got := page.Layers[0].Items[0].(*document.RawElement) // replaced where it was
	if got.Text() != "[ ] milk\n[x] eggs" {
		t.Fatalf("after tapping eggs: %q", got.Text())
	}
	for _, it := range page.Layers[0].Items {
		if s, ok := it.(*document.Stroke); ok {
			t.Fatalf("the tap drew a stroke %v", s.Points)
		}
	}
	c.History.Undo(c.Doc)
	if box := page.Layers[0].Items[0].(*document.RawElement); box.Text() != "[ ] milk\n[ ] eggs" {
		t.Fatalf("undo gave %q", box.Text())
	}
	if _, _, _, ok := taskAt(page, f32.Pt(105, 307)); ok {
		t.Fatal("a plain text box's [ ] counted as a checkbox")
	}
}

// With the Text tool, a drag makes a box that wraps at the drag's width;
// a click makes one that doesn't. New boxes are formatted boxes.
func TestTextBoxDrag(t *testing.T) {
	c, frame := addPageCanvas(t)
	d := document.New()
	page := d.Pages[0]
	c.SetDocument(d)
	c.CentreOn(page, f32.Pt(300, 300))
	frame()
	c.SetTool(Text)
	ev := func(k pointer.Kind, at f32.Point) {
		frame(pointer.Event{Kind: k, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: c.toScreen(page, at), Time: time.Second})
	}
	ev(pointer.Press, f32.Pt(100, 200))
	ev(pointer.Move, f32.Pt(200, 210))
	ev(pointer.Move, f32.Pt(300, 220))
	ev(pointer.Release, f32.Pt(300, 220))
	if c.editing == nil || c.editing.wrap != 200 || !c.editing.rich {
		t.Fatalf("a 200 pt drag: editing %+v", c.editing)
	}
	c.editor.SetText("some words")
	c.FinishText()
	e := page.Layers[0].Items[0].(*document.RawElement)
	if !document.IsRich(e) || e.Float(document.WrapAttr) != 200 || e.Float("x") != 100 {
		t.Fatalf("the new box: rich %v wrap %v x %v", document.IsRich(e), e.Float(document.WrapAttr), e.Float("x"))
	}
	ev(pointer.Press, f32.Pt(100, 400))
	ev(pointer.Release, f32.Pt(102, 400))
	if c.editing == nil || c.editing.wrap != 0 {
		t.Fatal("a click should make a box that doesn't wrap")
	}
}

// The format buttons: bold and italic wrap the selection (and unwrap
// it); bullet and task put their marker on the selected lines (and take
// it off).
func TestFormatText(t *testing.T) {
	c, frame := addPageCanvas(t)
	d := document.New()
	c.SetDocument(d)
	frame()
	c.startText(d.Pages[0], f32.Pt(100, 100))
	set := func(s string, a, b int) { c.editor.SetText(s); c.editor.SetCaret(a, b) }
	set("make this bold", 5, 9)
	if !c.FormatText("bold") || c.editor.Text() != "make **this** bold" {
		t.Fatalf("bold: %q", c.editor.Text())
	}
	if s, e := c.editor.Selection(); min(s, e) != 7 || max(s, e) != 11 {
		t.Fatalf("the word should stay selected (%d..%d)", s, e)
	}
	c.FormatText("bold")
	if c.editor.Text() != "make this bold" {
		t.Fatalf("bold again should unwrap: %q", c.editor.Text())
	}
	set("nothing selected", 3, 3)
	if c.FormatText("italic") {
		t.Fatal("italic with nothing selected should style the whole box instead")
	}
	set("milk\neggs\nbread", 0, 9)
	c.FormatText("bullet")
	if c.editor.Text() != "- milk\n- eggs\nbread" {
		t.Fatalf("bullets: %q", c.editor.Text())
	}
	c.editor.SetCaret(0, 12)
	c.FormatText("bullet")
	if c.editor.Text() != "milk\neggs\nbread" {
		t.Fatalf("bullets off: %q", c.editor.Text())
	}
	set("call mum", 2, 2)
	c.FormatText("task")
	if c.editor.Text() != "[ ] call mum" {
		t.Fatalf("task: %q", c.editor.Text())
	}
}

func TestLayoutRichAlignAndSpacing(t *testing.T) {
	measure := func(_ string, size float32, s string) float32 {
		return float32(len([]rune(s))) * size * 0.5
	}
	e := document.NewText(f32.Pt(0, 0), 12, document.Black, "hi")
	e.SetAttr(document.RichAttr, "1")
	e.SetAttr(document.WrapAttr, "200")
	e.SetAttr(document.AlignAttr, "center")
	layCenter := LayoutRich(e, measure)
	if len(layCenter.Runs) != 1 || layCenter.Runs[0].X <= 50 {
		t.Fatalf("center run X = %v, expected > 50", layCenter.Runs)
	}

	e.SetAttr(document.AlignAttr, "right")
	layRight := LayoutRich(e, measure)
	if len(layRight.Runs) != 1 || layRight.Runs[0].X <= layCenter.Runs[0].X {
		t.Fatalf("right run X = %v, expected > center (%v)", layRight.Runs, layCenter.Runs[0].X)
	}

	// Justify spreads words across the wrap width on non-final wrapped lines.
	ej := document.NewText(f32.Pt(0, 0), 12, document.Black, "one two three four five six seven")
	ej.SetAttr(document.RichAttr, "1")
	ej.SetAttr(document.WrapAttr, "120")
	ej.SetAttr(document.AlignAttr, "justify")
	layJust := LayoutRich(ej, measure)
	if len(layJust.Runs) < 3 {
		t.Fatalf("expected multiple runs for justified wrapped text, got %d", len(layJust.Runs))
	}

	// LineHeightAttr increases total height.
	e.SetText("line1\nline2")
	e.SetAttr(document.AlignAttr, "left")
	hDefault := LayoutRich(e, measure).H
	e.SetAttr(document.LineHeightAttr, "1.8")
	hTall := LayoutRich(e, measure).H
	if hTall <= hDefault {
		t.Fatalf("expected lineHeight 1.8 height (%v) > default (%v)", hTall, hDefault)
	}

	// QuoteLine and nested BulletLine emit marks with expected kinds/indents.
	eq := document.NewText(f32.Pt(0, 0), 12, document.Black, "> quoted\n  - nested")
	eq.SetAttr(document.RichAttr, "1")
	layQ := LayoutRich(eq, measure)
	if len(layQ.Marks) != 2 || layQ.Marks[0].Kind != document.QuoteLine || layQ.Marks[1].Indent != 1 {
		t.Fatalf("unexpected marks: %+v", layQ.Marks)
	}
}
