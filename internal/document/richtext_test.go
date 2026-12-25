package document

import (
	"reflect"
	"testing"

	"gioui.org/f32"
)

func TestParseRich(t *testing.T) {
	sp := func(text string, b, i bool) RichSpan { return RichSpan{Text: text, Bold: b, Italic: i} }
	for _, c := range []struct {
		in   string
		kind LineKind
		want []RichSpan
	}{
		{"plain words", PlainLine, []RichSpan{sp("plain words", false, false)}},
		{"a **bold** word", PlainLine, []RichSpan{sp("a ", false, false), sp("bold", true, false), sp(" word", false, false)}},
		{"*italic* and ***both***", PlainLine, []RichSpan{sp("italic", false, true), sp(" and ", false, false), sp("both", true, true)}},
		{"**bold with *italic* inside**", PlainLine, []RichSpan{sp("bold with ", true, false), sp("italic", true, true), sp(" inside", true, false)}},
		{"This is *italic*.", PlainLine, []RichSpan{sp("This is ", false, false), sp("italic", false, true), sp(".", false, false)}},
		{"(*italic*)", PlainLine, []RichSpan{sp("(", false, false), sp("italic", false, true), sp(")", false, false)}},
		{"so **bold**!", PlainLine, []RichSpan{sp("so ", false, false), sp("bold", true, false), sp("!", false, false)}},
		{"2*3*4 = 24", PlainLine, []RichSpan{sp("2*3*4 = 24", false, false)}},           // maths stays maths
		{"x*y*z", PlainLine, []RichSpan{sp("x*y*z", false, false)}},                     // names stay names
		{"a * b and c * d", PlainLine, []RichSpan{sp("a * b and c * d", false, false)}}, // lone stars
		{"**not closed", PlainLine, []RichSpan{sp("**not closed", false, false)}},
		{"- milk", BulletLine, []RichSpan{sp("milk", false, false)}},
		{"* eggs", BulletLine, []RichSpan{sp("eggs", false, false)}},
		{"• **bread**", BulletLine, []RichSpan{sp("bread", true, false)}},
		{"[ ] call mum", TaskLine, []RichSpan{sp("call mum", false, false)}},
		{"[x] done", TaskDoneLine, []RichSpan{sp("done", false, false)}},
		{"[ ]", TaskLine, nil},
		{"-not a bullet", PlainLine, []RichSpan{sp("-not a bullet", false, false)}},
	} {
		got := ParseRich(c.in)
		if len(got) != 1 || got[0].Kind != c.kind || !reflect.DeepEqual(got[0].Spans, c.want) {
			t.Errorf("%q: %+v, want kind %v %+v", c.in, got, c.kind, c.want)
		}
	}
	lines := ParseRich("one\n\n- two")
	if len(lines) != 3 || lines[1].Spans != nil || lines[2].Src != 2 || lines[2].Kind != BulletLine {
		t.Fatalf("lines %+v", lines)
	}
}

func TestParseRichExtras(t *testing.T) {
	url := "https://example.com/a_(b)"
	for _, c := range []struct {
		in   string
		want []RichSpan
	}{
		{"~~old~~", []RichSpan{{Text: "old", Strike: true}}},
		{"a ~~struck~~ word", []RichSpan{{Text: "a "}, {Text: "struck", Strike: true}, {Text: " word"}}},
		{"~not~ ~~yes~~", []RichSpan{{Text: "~not~ "}, {Text: "yes", Strike: true}}},
		{"`code`", []RichSpan{{Text: "code", Code: true}}},
		{"`x * y` stays code", []RichSpan{{Text: "x * y", Code: true}, {Text: " stays code"}}},
		{"` code `", []RichSpan{{Text: "code", Code: true}}},
		{"``a ` b``", []RichSpan{{Text: "a ` b", Code: true}}},
		{"[site](" + url + ")", []RichSpan{{Text: "site", Link: url}}},
		{"[**bold** link](" + url + ")", []RichSpan{{Text: "bold", Bold: true, Link: url}, {Text: " link", Link: url}}},
		{"[x]() and [y] (z)", []RichSpan{{Text: "[x]() and [y] (z)"}}},
		{"~~**both**~~", []RichSpan{{Text: "both", Bold: true, Strike: true}}},
		{"**bold `code`**", []RichSpan{{Text: "bold ", Bold: true}, {Text: "code", Bold: true, Code: true}}},
	} {
		got := ParseRich(c.in)[0].Spans
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: %+v, want %+v", c.in, got, c.want)
		}
	}
	// The recorded offsets span exactly each visible run, skipping hidden
	// markers (strike, code padding, link parentheses and URL).
	text := "a ~~old~~ ` code ` [site](" + url + ") end"
	r := []rune(text)
	for _, line := range ParseRichPos(text) {
		for _, sp := range line.Spans {
			if got := string(r[sp.Start:sp.End]); got != sp.Text {
				t.Errorf("span %q has raw range %q", sp.Text, got)
			}
		}
	}
}

func TestParseRichUnderline(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want []RichSpan
	}{
		{in: "__under__", want: []RichSpan{{Text: "under", Underline: true}}},
		{in: "a __under__ word", want: []RichSpan{{Text: "a "}, {Text: "under", Underline: true}, {Text: " word"}}},
		{in: "__under **bold**__", want: []RichSpan{{Text: "under ", Underline: true}, {Text: "bold", Bold: true, Underline: true}}},
		{in: "**bold __under__**", want: []RichSpan{{Text: "bold ", Bold: true}, {Text: "under", Bold: true, Underline: true}}},
		{in: "__not closed", want: []RichSpan{{Text: "__not closed"}}},
		{in: "snake_case", want: []RichSpan{{Text: "snake_case"}}},
	} {
		got := ParseRich(tc.in)[0].Spans
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q: %+v, want %+v", tc.in, got, tc.want)
		}
	}
}

func TestContinueMarker(t *testing.T) {
	for _, c := range []struct {
		line   string
		marker string
		prefix int
		ok     bool
	}{
		{"- milk", "- ", 2, true},
		{"* eggs", "- ", 2, true},
		{"• bread", "- ", 2, true},
		{"[ ] task", "[ ] ", 4, true},
		{"[x] done", "[ ] ", 4, true},
		{"[ ]", "[ ] ", 3, true},
		{"plain", "", 0, false},
	} {
		marker, prefix, ok := ContinueMarker(c.line)
		if marker != c.marker || prefix != c.prefix || ok != c.ok {
			t.Errorf("%q: %q %d %v, want %q %d %v", c.line, marker, prefix, ok, c.marker, c.prefix, c.ok)
		}
	}
}

func TestToggleTask(t *testing.T) {
	text := "Shopping\n[ ] milk\n[x] eggs"
	if got := ToggleTask(text, 1); got != "Shopping\n[x] milk\n[x] eggs" {
		t.Fatalf("ticking: %q", got)
	}
	if got := ToggleTask(text, 2); got != "Shopping\n[ ] milk\n[ ] eggs" {
		t.Fatalf("unticking: %q", got)
	}
	if ToggleTask(text, 0) != text || ToggleTask(text, 9) != text {
		t.Fatal("a line that isn't a task changed")
	}
	e := NewText(f32Zero(), 12, Black, "x")
	if IsRich(e) {
		t.Fatal("a plain text box read as formatted")
	}
	e.SetAttr(RichAttr, "1")
	if !IsRich(e) {
		t.Fatal("a formatted text box not recognised")
	}
}

func f32Zero() f32.Point { return f32.Point{} }

func TestHeadings(t *testing.T) {
	lines := ParseRich("# Title\n## Sub\nplain\n- bullet\n#hashtag\n#")
	if lines[0].Kind != Heading1Line || len(lines[0].Spans) != 1 || lines[0].Spans[0].Text != "Title" {
		t.Errorf("# line: %+v", lines[0])
	}
	if lines[1].Kind != Heading2Line || lines[1].Spans[0].Text != "Sub" {
		t.Errorf("## line: %+v", lines[1])
	}
	if lines[2].Kind != PlainLine || lines[3].Kind != BulletLine {
		t.Errorf("plain/bullet: %v %v", lines[2].Kind, lines[3].Kind)
	}
	if lines[4].Kind != PlainLine || lines[5].Kind != PlainLine {
		t.Error("#hashtag and a lone # must stay plain")
	}
	for line, want := range map[string]int{"# t": 2, "## t": 3, "- t": 2, "[ ] t": 4, "plain": 0} {
		if got := HiddenPrefix(line); got != want {
			t.Errorf("HiddenPrefix(%q) = %d, want %d", line, got, want)
		}
	}
	// Enter on a heading does not continue its marker: the next line is plain.
	if _, _, ok := ContinueMarker("# title"); ok {
		t.Error("a heading continued onto the next line")
	}
	if _, _, ok := ContinueMarker("## title"); ok {
		t.Error("a subtitle continued onto the next line")
	}
}

func TestRichBlocksIndentAndAlign(t *testing.T) {
	lines := ParseRich("### Subhead\n> Quoted\n  - nested\n    [x] deep")
	if len(lines) != 4 {
		t.Fatalf("got %d lines, want 4", len(lines))
	}
	if lines[0].Kind != Heading3Line || lines[0].Spans[0].Text != "Subhead" {
		t.Errorf("line 0 = %+v", lines[0])
	}
	if lines[1].Kind != QuoteLine || lines[1].Spans[0].Text != "Quoted" {
		t.Errorf("line 1 = %+v", lines[1])
	}
	if lines[2].Kind != BulletLine || lines[2].Indent != 1 || lines[2].Spans[0].Text != "nested" {
		t.Errorf("line 2 = %+v", lines[2])
	}
	if lines[3].Kind != TaskDoneLine || lines[3].Indent != 2 || lines[3].Spans[0].Text != "deep" {
		t.Errorf("line 3 = %+v", lines[3])
	}

	next, d := IndentLine("- item", 1)
	if d != 2 || next != "  - item" {
		t.Errorf("IndentLine(+1) = %q, %d", next, d)
	}
	next, d = IndentLine("  - item", -1)
	if d != -2 || next != "- item" {
		t.Errorf("IndentLine(-1) = %q, %d", next, d)
	}

	if m, _, ok := ContinueMarker("  - nested"); !ok || m != "  - " {
		t.Errorf("ContinueMarker(nested) = %q, %v", m, ok)
	}
	if m, _, ok := ContinueMarker("> quote"); !ok || m != "> " {
		t.Errorf("ContinueMarker(quote) = %q, %v", m, ok)
	}

	if NormalizeAlign("CENTER") != "center" || NormalizeAlign("bogus") != "left" {
		t.Errorf("NormalizeAlign failed")
	}
}
