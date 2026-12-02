package ui

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"

	"dot/internal/settings"
)

func TestFolderSigSeesChanges(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "a.dott"), []byte("x"), 0o644)
	s0 := folderSig(root, root)
	if s0 == 0 || folderSig(root, root) != s0 {
		t.Fatal("not stable")
	}
	steps := []struct {
		name string
		do   func()
	}{
		{"a new notebook", func() { os.WriteFile(filepath.Join(root, "b.xopp"), []byte("y"), 0o644) }},
		{"a new folder", func() { os.Mkdir(filepath.Join(root, "Physics"), 0o755) }},
		{"a notebook moved into it", func() { os.Rename(filepath.Join(root, "b.xopp"), filepath.Join(root, "Physics", "b.xopp")) }},
		{"a notebook changed", func() {
			os.WriteFile(filepath.Join(root, "a.dott"), []byte("longer"), 0o644)
		}},
		{"a notebook deleted", func() { os.Remove(filepath.Join(root, "a.dott")) }},
		{"a PDF added", func() { os.WriteFile(filepath.Join(root, "paper.pdf"), []byte("%PDF"), 0o644) }},
	}
	prev := s0
	for _, st := range steps {
		st.do()
		if s := folderSig(root, root); s == prev {
			t.Errorf("didn't notice %s", st.name)
		} else {
			prev = s
		}
	}
	// Things Home doesn't show change nothing.
	os.WriteFile(filepath.Join(root, "notes.txt"), []byte("z"), 0o644)
	os.Mkdir(filepath.Join(root, ".hidden"), 0o755)
	if folderSig(root, root) != prev {
		t.Error("noticed a file Home doesn't list")
	}
}

func TestHomeRefreshesByItself(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "first.dott"), []byte("x"), 0o644)
	a := &App{cfg: settings.Settings{SaveDir: root}, home: true, results: make(chan func(), 64)}
	drain := func() {
		for {
			select {
			case f := <-a.results:
				if f != nil {
					f()
				}
			case <-time.After(400 * time.Millisecond):
				return
			}
		}
	}
	a.scanNotes()
	drain()
	if len(a.homeUI.notes) != 1 {
		t.Fatalf("%d notebooks, want 1", len(a.homeUI.notes))
	}
	// A notebook and a folder appear from outside dot!.
	os.WriteFile(filepath.Join(root, "second.xopp"), []byte("y"), 0o644)
	os.Mkdir(filepath.Join(root, "Maths"), 0o755)
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Now: time.Now().Add(folderWatch + time.Second)}
	a.watchFolder(gtx)
	drain() // the fingerprint differs: a rescan starts
	drain() // …and finishes
	if len(a.homeUI.notes) != 2 || len(a.homeUI.folders) != 1 {
		t.Errorf("after adding: %d notebooks, %d folders; want 2 and 1", len(a.homeUI.notes), len(a.homeUI.folders))
	}
}
