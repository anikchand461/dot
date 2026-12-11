package ui

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"os"
	"path/filepath"
	"strings"
)

// What the system's file picker hands back. On a desktop it's the file
// itself, with its path. On Android it's only a stream and the file's name
// ("Syllabus.pdf"), with no path dot! could open again, so what needs a
// file on disk (a PDF, a notebook) is first copied into the notebooks
// folder.

// pickedPath is the picked file's path on disk, or "" when it has none.
func pickedPath(f any) string {
	n, ok := f.(interface{ Name() string })
	if !ok {
		return ""
	}
	p := n.Name()
	if touchUI && !filepath.IsAbs(p) { // Android: only the name
		return ""
	}
	return p
}

// pickedName is the picked file's name as the picker shows it, or def.
func pickedName(f any, def string) string {
	if n, ok := f.(interface{ Name() string }); ok {
		if b := filepath.Base(n.Name()); b != "." && b != string(filepath.Separator) && b != "" {
			return b
		}
	}
	return def
}

// keepCopy writes data into the notebooks folder as name ("name 2", … if
// another file has it; the same file picked again is reused), and returns
// its path.
func (a *App) keepCopy(name string, data []byte) (string, error) {
	dir := a.cfg.Dir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for i := 1; i < 1000; i++ {
		p := filepath.Join(dir, name)
		if i > 1 {
			p = filepath.Join(dir, fmt.Sprintf("%s %d%s", stem, i, ext))
		}
		old, err := os.ReadFile(p)
		if err == nil {
			if bytes.Equal(old, data) {
				return p, nil
			}
			continue
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
		return p, os.WriteFile(p, data, 0o644)
	}
	return "", errors.New("there are too many files with that name")
}

// chooseFile shows the system's file picker for files with these
// extensions ("pdf", "png", …).
func (a *App) chooseFile(exts ...string) (io.ReadCloser, error) {
	if touchUI {
		exts = pickerTypes(exts)
	}
	return a.exp.ChooseFile(exts...)
}

// pickerTypes is the extensions as Android's picker needs them: it looks
// each one up as a file type, which only works with the dot (".png"); an
// unknown one (".dott") would leave it nothing to show, so then any file
// may be picked.
func pickerTypes(exts []string) []string {
	var out []string
	for _, e := range exts {
		e = "." + strings.TrimPrefix(e, ".")
		if mime.TypeByExtension(e) == "" {
			return nil
		}
		out = append(out, e)
	}
	return out
}
