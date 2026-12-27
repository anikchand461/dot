package canvas

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"

	"dot/internal/document"
	"dot/internal/pdf"
)

// findPDF writes a PDF of n pages, each with two lines: "Hello Dot" and,
// under it, "search here".
func findPDF(t *testing.T, n int) string {
	t.Helper()
	content := "BT /F1 20 Tf 100 700 Td (Hello Dot) Tj 0 -30 Td (search here) Tj ET"
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"", // pages, below
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}
	var kids []string
	for i := 0; i < n; i++ {
		kids = append(kids, fmt.Sprintf("%d 0 R", len(objs)+1))
		objs = append(objs, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 3 0 R /Resources << /Font << /F1 4 0 R >> >> >>")
	}
	objs[1] = fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), n)
	var b strings.Builder
	b.WriteString("%PDF-1.4\n")
	offs := make([]int, len(objs))
	for i, o := range objs {
		offs[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, o := range offs {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xref)
	path := filepath.Join(t.TempDir(), "find.pdf")
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func waitFind(t *testing.T, c *Canvas) (cur, total int) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		cur, total, _, searching, _ := c.FindStatus()
		if !searching {
			return cur, total
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("search never finished")
	return 0, 0
}

// boxesOf waits for the boxes of hit i (worked out on demand).
func boxesOf(t *testing.T, c *Canvas, i int) []document.Rect {
	t.Helper()
	c.find.mu.Lock()
	p := c.find.hits[i].Page
	c.find.mu.Unlock()
	c.wantBoxes(p)
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(2 * time.Millisecond) {
		c.find.mu.Lock()
		h := c.find.hits[i]
		c.find.mu.Unlock()
		if h.boxed {
			return h.Boxes
		}
	}
	t.Fatal("boxes never came")
	return nil
}

func TestFindInPDF(t *testing.T) {
	path := findPDF(t, 3)
	sizes, err := pdf.PageSizes(path)
	if err != nil {
		t.Fatal(err)
	}
	doc := document.NewPDFDocument(path, sizes)
	// A plain page in between: skipped, and doesn't upset the order.
	doc.Pages = append(doc.Pages[:1], append([]*document.Page{{Width: 612, Height: 792}}, doc.Pages[1:]...)...)
	c := &Canvas{Doc: doc}
	c.FindOpen()

	c.Find("dot") // any case
	if _, total := waitFind(t, c); total != 3 {
		t.Fatalf("%d matches for %q, want 3", total, "dot")
	}
	if c.find.hits[0].boxed {
		t.Fatal("boxes worked out before anyone looked")
	}
	bs := boxesOf(t, c, 0)
	if c.find.hits[0].Page != doc.Pages[0] || len(bs) != 1 {
		t.Fatalf("first hit on %v, boxes %v", c.find.hits[0].Page, bs)
	}
	if b := bs[0]; b.Min.X < 150 || b.Min.X > 170 || b.Min.Y < 70 || b.Max.Y > 100 {
		t.Fatalf("box %v not where %q is drawn", b, "Dot")
	}
	if c.find.hits[1].Page != doc.Pages[2] {
		t.Fatal("second hit not on the second PDF page")
	}

	// A phrase over a line break matches, with a box on each line.
	c.Find("DOT   search")
	if _, total := waitFind(t, c); total != 3 || len(boxesOf(t, c, 0)) != 2 {
		t.Fatalf("phrase over two lines: %d matches, boxes %v", total, c.find.hits)
	}

	// Stepping wraps around both ways.
	c.syncFind() // picks the first match
	c.FindNext(-1)
	if cur, _, _, _, _ := c.FindStatus(); cur != 3 {
		t.Fatalf("previous from the first is %d, want 3", cur)
	}
	c.FindNext(1)
	if cur, _, _, _, _ := c.FindStatus(); cur != 1 {
		t.Fatalf("next from the last is %d, want 1", cur)
	}

	c.Find("nowhere")
	if _, total := waitFind(t, c); total != 0 {
		t.Fatalf("%d matches for text that isn't there", total)
	}

	// Closing lets go of everything.
	c.FindClose()
	findText.Lock()
	kept := findText.m
	findText.Unlock()
	if kept != nil || c.find.hits != nil {
		t.Fatal("closing the find bar kept page text or matches")
	}
}

func TestNormQuery(t *testing.T) {
	for in, want := range map[string]string{
		"  Hello\tWorld  ": "hello world",
		"":                 "",
		"ÉCOLE":            "école",
	} {
		if got := string(normQuery(in)); got != want {
			t.Errorf("normQuery(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFindInNotebookText(t *testing.T) {
	doc := document.New()
	// Page 0: plain text + handwritten stroke + hidden-layer text (ignored).
	p0 := doc.Pages[0]
	plain := document.NewText(f32.Pt(60, 80), 14, document.Black, "Hello Dot\nSecond line here")
	p0.TopLayer().Items = append(p0.TopLayer().Items,
		&document.Stroke{Points: []f32.Point{f32.Pt(10, 10), f32.Pt(50, 50)}},
		plain,
	)
	hidden := &document.Layer{Hidden: true, Items: []document.Item{
		document.NewText(f32.Pt(10, 10), 14, document.Black, "hidden secret"),
	}}
	p0.Layers = append(p0.Layers, hidden)

	// Page 1: rich text with markdown markers and checklists.
	p1 := &document.Page{Width: p0.Width, Height: p0.Height}
	rich := document.NewText(f32.Pt(60, 100), 14, document.Black, "# Meeting **Notes**\n[ ] Buy *dot* milk\n- Second item")
	rich.SetAttr(document.RichAttr, "1")
	rich.SetAttr(document.WrapAttr, "200")
	p1.TopLayer().Items = append(p1.TopLayer().Items, rich)
	doc.Pages = append(doc.Pages, p1)

	c := &Canvas{Doc: doc}
	if !c.HasSearchableText() {
		t.Fatal("HasSearchableText() = false, want true")
	}

	c.FindOpen()
	defer c.FindClose()

	// Matches "dot" across plain text (page 0) and rich italic text (page 1).
	c.Find("dot")
	if _, total := waitFind(t, c); total != 2 {
		t.Fatalf("%d matches for %q, want 2", total, "dot")
	}
	bs0 := boxesOf(t, c, 0)
	if len(bs0) != 1 || bs0[0].Min.X <= 60 || bs0[0].Min.Y < 80 {
		t.Fatalf("plain text hit box = %v", bs0)
	}
	bs1 := boxesOf(t, c, 1)
	if len(bs1) != 1 || bs1[0].Min.X <= 60 || bs1[0].Min.Y <= 100 {
		t.Fatalf("rich text hit box = %v", bs1)
	}

	// Rich text markers are stripped when searching.
	c.Find("meeting notes")
	if _, total := waitFind(t, c); total != 1 {
		t.Fatalf("%d matches for %q, want 1", total, "meeting notes")
	}
	c.Find("buy dot")
	if _, total := waitFind(t, c); total != 1 {
		t.Fatalf("%d matches for %q, want 1", total, "buy dot")
	}

	// Hidden layer text is not searched.
	c.Find("secret")
	if _, total := waitFind(t, c); total != 0 {
		t.Fatalf("%d matches for hidden text, want 0", total)
	}
}

func TestHasSearchableTextHandwritingOnly(t *testing.T) {
	doc := document.New()
	doc.Pages[0].TopLayer().Items = append(doc.Pages[0].TopLayer().Items,
		&document.Stroke{Points: []f32.Point{f32.Pt(0, 0), f32.Pt(100, 100)}},
		document.NewText(f32.Pt(10, 10), 14, document.Black, "   \n  "),
	)
	c := &Canvas{Doc: doc}
	if c.HasSearchableText() {
		t.Fatal("HasSearchableText() = true for strokes + whitespace only, want false")
	}
}
