package document

import (
	"archive/zip"
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func buildTestDOCX(t *testing.T, entries map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, data := range entries {
		fw, err := zw.Create(name)
		if err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		if _, err := fw.Write(data); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
	return buf.Bytes()
}

func TestLoadDOCXAndOpenFile(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 12, 12))
	for y := 0; y < 12; y++ {
		for x := 0; x < 12; x++ {
			img.SetNRGBA(x, y, color.NRGBA{40, 90, 200, 255})
		}
	}
	var imgBuf bytes.Buffer
	_ = png.Encode(&imgBuf, img)

	docXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"
            xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"
            xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing"
            xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main">
  <w:body>
    <w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>Project Plan</w:t></w:r></w:p>
    <w:p><w:r><w:rPr><w:b/></w:rPr><w:t>Bold</w:t></w:r><w:r><w:t xml:space="preserve"> and </w:t></w:r><w:hyperlink r:id="rId1"><w:r><w:t>Google Docs</w:t></w:r></w:hyperlink></w:p>
    <w:p><w:pPr><w:numPr><w:ilvl w:val="0"/><w:numId w:val="1"/></w:numPr></w:pPr><w:r><w:t>First bullet</w:t></w:r></w:p>
    <w:p><w:r><w:drawing><wp:inline><wp:extent cx="1270000" cy="635000"/><a:graphic><a:graphicData><pic:pic xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:blipFill><a:blip r:embed="rId2"/></pic:blipFill></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p>
    <w:p><w:r><w:br w:type="page"/></w:r></w:p>
    <w:p><w:r><w:t>Page two</w:t></w:r></w:p>
    <w:sectPr><w:pgSz w:w="12240" w:h="15840"/><w:pgMar w:top="720" w:right="720" w:bottom="720" w:left="720"/></w:sectPr>
  </w:body>
</w:document>`

	relsXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink" Target="https://docs.google.com" TargetMode="External"/>
  <Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/image1.png"/>
</Relationships>`

	docxBytes := buildTestDOCX(t, map[string][]byte{
		"word/document.xml":           []byte(docXML),
		"word/_rels/document.xml.rels": []byte(relsXML),
		"word/media/image1.png":       imgBuf.Bytes(),
	})

	path := filepath.Join(t.TempDir(), "notes.docx")
	if err := os.WriteFile(path, docxBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	d, err := OpenFile(path)
	if err != nil {
		t.Fatalf("OpenFile(.docx): %v", err)
	}
	if len(d.Pages) != 2 {
		t.Fatalf("pages = %d, want 2", len(d.Pages))
	}
	if d.Pages[0].Width != 612 || d.Pages[0].Height != 792 {
		t.Fatalf("page size = %v x %v, want 612 x 792", d.Pages[0].Width, d.Pages[0].Height)
	}

	var texts []string
	var imgs int
	for _, it := range d.Pages[0].TopLayer().Items {
		if e, ok := it.(*RawElement); ok {
			switch e.Name {
			case "text":
				texts = append(texts, e.Text())
			case "image":
				if e.Image() == nil {
					t.Fatal("decoded image is nil")
				}
				imgs++
			}
		}
	}
	joined := strings.Join(texts, "\n")
	for _, want := range []string{"# Project Plan", "**Bold**", "[Google Docs](https://docs.google.com)", "- First bullet"} {
		if !strings.Contains(joined, want) {
			t.Errorf("page 1 text missing %q; got:\n%s", want, joined)
		}
	}
	if imgs != 1 {
		t.Errorf("page 1 images = %d, want 1", imgs)
	}
}
