package export

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"image"
	"image/color"
	"image/png"
	"io"
	"strings"
	"testing"

	"gioui.org/f32"

	"dot/internal/document"
)

func readZipEntries(t *testing.T, data []byte) map[string]string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("open docx zip: %v", err)
	}
	out := make(map[string]string, len(zr.File))
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open zip entry %s: %v", f.Name, err)
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatalf("read zip entry %s: %v", f.Name, err)
		}
		out[f.Name] = string(b)
	}
	return out
}

func assertValidXML(t *testing.T, name, content string) {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(content))
	for {
		_, err := dec.Token()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatalf("invalid XML in %s: %v\n%s", name, err, content)
		}
	}
}

func TestDOCXRichTextAndStructure(t *testing.T) {
	d := document.New()
	rich := document.NewText(
		f32.Pt(50, 60),
		14,
		document.Black,
		"# Title\n## Subtitle\n**Bold** *italic* __under__ ~~strike~~ `code` [docs](https://docs.google.com)\n- bullet\n[ ] todo\n[x] done",
	)
	rich.SetAttr(document.RichAttr, "1")
	d.Pages[0].TopLayer().Items = append(d.Pages[0].TopLayer().Items, rich)

	var buf bytes.Buffer
	if err := DOCX(&buf, d); err != nil {
		t.Fatalf("DOCX: %v", err)
	}

	entries := readZipEntries(t, buf.Bytes())
	for _, required := range []string{
		"[Content_Types].xml",
		"_rels/.rels",
		"word/document.xml",
		"word/styles.xml",
		"word/numbering.xml",
		"word/settings.xml",
		"word/_rels/document.xml.rels",
	} {
		content, ok := entries[required]
		if !ok {
			t.Fatalf("missing %s in docx", required)
		}
		assertValidXML(t, required, content)
	}

	docXML := entries["word/document.xml"]
	for _, want := range []string{
		`<w:pStyle w:val="Heading1"/>`,
		`<w:pStyle w:val="Heading2"/>`,
		`<w:numId w:val="1"/>`,
		`<w:b/>`,
		`<w:i/>`,
		`<w:u w:val="single"/>`,
		`<w:strike/>`,
		`Courier New`,
		`<w:hyperlink r:id="`,
		`Title`,
		`Subtitle`,
		`Bold`,
		`italic`,
		`☐ `,
		`☑ `,
	} {
		if !strings.Contains(docXML, want) {
			t.Errorf("word/document.xml missing %q", want)
		}
	}
	for _, rawMarker := range []string{"**", "~~", "`code`", "](https://"} {
		if strings.Contains(docXML, rawMarker) {
			t.Errorf("word/document.xml leaked raw markdown marker %q", rawMarker)
		}
	}
	if !strings.Contains(entries["word/_rels/document.xml.rels"], `Target="https://docs.google.com" TargetMode="External"`) {
		t.Errorf("document.xml.rels missing external hyperlink relationship")
	}
}

func TestDOCXMediaStrokesOptionsAndMultiPage(t *testing.T) {
	d := document.New()
	d.Pages = append(d.Pages, d.Pages[0].Clone())

	// Page 1: an image and a stroke.
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.SetNRGBA(x, y, color.NRGBA{20, 120, 220, 255})
		}
	}
	var imgBuf bytes.Buffer
	_ = png.Encode(&imgBuf, img)
	imgElem := &document.RawElement{Name: "image", Inner: base64.StdEncoding.EncodeToString(imgBuf.Bytes())}
	imgElem.SetAttr("left", "40")
	imgElem.SetAttr("top", "40")
	imgElem.SetAttr("right", "140")
	imgElem.SetAttr("bottom", "140")
	stroke := &document.Stroke{
		Tool:   document.ToolPen,
		Color:  color.NRGBA{200, 40, 40, 255},
		Width:  3,
		Points: []f32.Point{{X: 40, Y: 200}, {X: 140, Y: 220}, {X: 200, Y: 210}},
	}
	d.Pages[0].TopLayer().Items = []document.Item{imgElem, stroke}

	// Page 2: plain text.
	d.Pages[1].TopLayer().Items = []document.Item{
		document.NewText(f32.Pt(50, 50), 12, document.Black, "Page two"),
	}

	var buf bytes.Buffer
	err := DOCXWithOptions(&buf, d, DOCXOptions{
		Quality:     Balanced,
		Header:      "My Notes",
		Date:        "23 Dec 2026",
		PageNumbers: true,
	})
	if err != nil {
		t.Fatalf("DOCXWithOptions: %v", err)
	}

	entries := readZipEntries(t, buf.Bytes())
	for _, want := range []string{"word/header1.xml", "word/footer1.xml", "word/media/image1.jpg", "word/media/image2.png"} {
		if _, ok := entries[want]; !ok {
			t.Fatalf("missing %s in docx", want)
		}
	}
	assertValidXML(t, "word/header1.xml", entries["word/header1.xml"])
	assertValidXML(t, "word/footer1.xml", entries["word/footer1.xml"])
	assertValidXML(t, "word/document.xml", entries["word/document.xml"])

	if !strings.Contains(entries["word/header1.xml"], "My Notes") || !strings.Contains(entries["word/header1.xml"], "23 Dec 2026") {
		t.Errorf("header1.xml missing header or date")
	}
	if !strings.Contains(entries["word/footer1.xml"], `w:instr="PAGE"`) {
		t.Errorf("footer1.xml missing PAGE field")
	}
	if !strings.Contains(entries["word/document.xml"], `<w:br w:type="page"/>`) {
		t.Errorf("document.xml missing page break for multi-page doc")
	}
}
