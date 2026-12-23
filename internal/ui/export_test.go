package ui

import (
	"archive/zip"
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"dot/internal/canvas"
	"dot/internal/document"
	"dot/internal/input"
)

func exportTestApp(pages int) *App {
	th := material.NewTheme()
	th.Shaper = canvas.Shaper()
	doc := document.New()
	for len(doc.Pages) < pages {
		doc.Pages = append(doc.Pages, doc.Pages[0].Clone())
	}
	a := &App{th: th, doc: doc, cv: canvas.New(doc, &document.History{}, input.NewProvider(), th),
		results: make(chan func(), 8)}
	a.exportPDF()
	return a
}

func TestExportPages(t *testing.T) {
	a := exportTestApp(5)
	s := &a.exportUI
	if got, _ := a.exportPages(); len(got) != 5 {
		t.Fatalf("all: got %v", got)
	}
	s.mode = exportRange
	s.from.SetText("4")
	s.to.SetText("2")
	if got, _ := a.exportPages(); len(got) != 3 || got[0] != 1 || got[2] != 3 {
		t.Fatalf("range 4..2: got %v", got)
	}
	s.to.SetText("9")
	if got, msg := a.exportPages(); got != nil || msg == "" {
		t.Fatalf("out of range: got %v %q", got, msg)
	}
	s.mode = exportAll
	s.blank.Value = true
	if got, msg := a.exportPages(); got != nil || msg == "" {
		t.Fatalf("all blank: got %v %q", got, msg)
	}
	a.doc.Pages[2].Layers[0].Items = append(a.doc.Pages[2].Layers[0].Items, &document.Stroke{})
	if got, _ := a.exportPages(); len(got) != 1 || got[0] != 2 {
		t.Fatalf("skip blank: got %v", got)
	}
	// Turning the ruling off changes only the exported copy.
	s.ruling.Value = false
	d := a.exportJob([]int{2}, "").document()
	if d.Pages[0].Background.Style != document.StylePlain || a.doc.Pages[2].Background.Style == document.StylePlain {
		t.Fatalf("ruling: export %q, doc %q", d.Pages[0].Background.Style, a.doc.Pages[2].Background.Style)
	}
}

func TestExportDocsFormat(t *testing.T) {
	a := exportTestApp(1)
	a.doc.Pages[0].TopLayer().Items = append(a.doc.Pages[0].TopLayer().Items,
		document.NewText(f32.Pt(50, 50), 14, document.Black, "Editable in Google Docs"))

	pdfKey := a.exportKey([]int{0})
	a.cancelExport()
	a.exportDocs()
	docsKey := a.exportKey([]int{0})
	if pdfKey == docsKey {
		t.Fatal("exportKey did not change when switching from PDF to Docs")
	}
	a.exportUI.header.SetText("Lecture Notes")
	a.exportUI.numbers.Value = true

	data, err := a.exportJob([]int{0}, "23 Dec 2026").render()
	if err != nil {
		t.Fatalf("render docs: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("open rendered docx zip: %v", err)
	}
	foundDoc := false
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			foundDoc = true
		}
	}
	if !foundDoc {
		t.Fatal("rendered docx missing word/document.xml")
	}

	// Round-trip: encodeDoc(.docx) -> write -> document.OpenFile -> verify text
	docxPath := filepath.Join(t.TempDir(), "roundtrip.docx")
	encoded, err := encodeDoc(a.doc, docxPath)
	if err != nil {
		t.Fatalf("encodeDoc(.docx): %v", err)
	}
	if err := os.WriteFile(docxPath, encoded, 0o644); err != nil {
		t.Fatal(err)
	}
	reopened, err := document.OpenFile(docxPath)
	if err != nil {
		t.Fatalf("OpenFile(.docx): %v", err)
	}
	if len(reopened.Pages) == 0 || len(reopened.Pages[0].TopLayer().Items) == 0 {
		t.Fatal("reopened docx has no content")
	}
}

// UI_SNAP=/dir go test ./internal/ui -run ExportDialogSnapshot
func TestExportDialogSnapshot(t *testing.T) {
	dir := os.Getenv("UI_SNAP")
	if dir == "" {
		t.Skip("UI_SNAP not set")
	}
	a := exportTestApp(3)
	a.exportUI.mode = exportRange
	a.doc.Pages[0].Layers[0].Items = append(a.doc.Pages[0].Layers[0].Items, &document.Stroke{})
	w, h := 1000, 1600
	win, err := headless.NewWindow(w, h)
	if err != nil {
		t.Skip(err)
	}
	frame := func(name string, draw func(gtx C)) {
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 2, PxPerSp: 2}, Now: time.Now(),
			Constraints: layout.Exact(image.Pt(w, h))}
		draw(gtx)
		win.Frame(&ops)
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		win.Screenshot(img)
		f, _ := os.Create(filepath.Join(dir, name))
		png.Encode(f, img)
		f.Close()
	}
	a.cv.OnAddPage = func() {}
	a.cv.Zoom = 0.2
	a.w = new(app.Window)
	draw := func(gtx C) { a.cv.Layout(gtx); a.exportDialog(gtx) }
	frame("export.png", draw)
	(<-a.results)() // the size estimate
	frame("export.png", draw)
	a.exportUI.on = false
	frame("addpage.png", func(gtx C) { a.cv.Layout(gtx) })
}
