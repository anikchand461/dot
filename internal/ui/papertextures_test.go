package ui

import (
	"bytes"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"dot/internal/canvas"
	"dot/internal/document"
	"dot/internal/export"
)

func TestPaperTexturesLoadAndExport(t *testing.T) {
	if len(paperTextures) != 4 {
		t.Fatalf("got %d paperTextures, want 4", len(paperTextures))
	}
	for _, pt := range paperTextures {
		path := paperTexturePath(pt.file)
		if path == "" {
			t.Fatalf("paperTexturePath(%q) returned empty", pt.file)
		}
		img, err := canvas.LoadBackgroundImage(path)
		if err != nil {
			t.Fatalf("LoadBackgroundImage(%q): %v", pt.file, err)
		}
		if img.Bounds().Dx() == 0 || img.Bounds().Dy() == 0 {
			t.Fatalf("%q decoded to empty bounds %v", pt.file, img.Bounds())
		}
	}

	// Verify a textured page can use any colour, round-trip through .dott, and export to PDF.
	d := texturedDoc(color.NRGBA{0x74, 0x88, 0xa8, 0xff}, "torn.png")()
	p := d.Pages[0]
	if p.Background.Type != "pixmap" {
		t.Fatalf("Background.Type = %q, want pixmap", p.Background.Type)
	}
	custom := color.NRGBA{0x3a, 0x9d, 0x8f, 0xff}
	p.Background.Color = custom

	dottPath := filepath.Join(t.TempDir(), "textured.dott")
	f, err := os.Create(dottPath)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := document.SaveDott(f, d, nil); err != nil {
		f.Close()
		t.Fatalf("SaveDott: %v", err)
	}
	f.Close()
	reopened, err := document.OpenFile(dottPath)
	if err != nil {
		t.Fatalf("OpenFile: %v", err)
	}
	gotBG := reopened.Pages[0].Background
	if gotBG.Type != "pixmap" || gotBG.Color != custom {
		t.Fatalf("reopened background = %+v, want pixmap with color %+v", gotBG, custom)
	}
	if _, err := os.Stat(gotBG.ImagePath); err != nil {
		t.Fatalf("reopened ImagePath %q missing: %v", gotBG.ImagePath, err)
	}

	var pdfBuf bytes.Buffer
	if err := export.FinalPDF(&pdfBuf, reopened); err != nil {
		t.Fatalf("FinalPDF: %v", err)
	}
	if pdfBuf.Len() == 0 {
		t.Fatal("FinalPDF wrote 0 bytes")
	}
}
