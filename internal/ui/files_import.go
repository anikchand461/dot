package ui

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"dot/internal/document"
	"dot/internal/pdf"
)

// externalFileSet is the result of sorting dropped or copied paths into
// what dot! can open and what it has to skip.
type externalFileSet struct {
	all       []string // supported files, in order
	pdfs      []string
	notebooks []string
	skipped   []string
}

// classifyExternalFiles stats paths and sorts them into PDFs, notebooks and
// things to skip (directories, missing files, other file types).
func classifyExternalFiles(paths []string) externalFileSet {
	var set externalFileSet
	seen := map[string]bool{}
	for _, p := range paths {
		if p == "" {
			continue
		}
		clean := filepath.Clean(p)
		if seen[clean] {
			continue
		}
		seen[clean] = true
		fi, err := os.Stat(clean)
		if err != nil || fi.IsDir() || !isHomeFile(clean) {
			set.skipped = append(set.skipped, p)
			continue
		}
		set.all = append(set.all, clean)
		if strings.EqualFold(filepath.Ext(clean), ".pdf") {
			set.pdfs = append(set.pdfs, clean)
		} else {
			set.notebooks = append(set.notebooks, clean)
		}
	}
	return set
}

// copyExternalFile copies src into dir without overwriting: if the name is
// taken it becomes "name 2.ext", "name 3.ext", ... as Finder does. A
// Xournal++ background PDF beside a notebook is copied too.
func copyExternalFile(src, dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	base := filepath.Base(src)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	for i := 1; i < 1000; i++ {
		name := base
		if i > 1 {
			name = fmt.Sprintf("%s %d%s", stem, i, ext)
		}
		dst := filepath.Join(dir, name)
		err := copyNew(src, dst)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		// Xournal++ keeps an attached PDF beside the file: <name>.xopp.bg.pdf
		if err := copyNew(src+".bg.pdf", dst+".bg.pdf"); err != nil && !errors.Is(err, fs.ErrNotExist) {
			os.Remove(dst)
			if errors.Is(err, fs.ErrExist) {
				continue
			}
			return "", err
		}
		return dst, nil
	}
	return "", errors.New("there are too many files with that name")
}

// fileImportResult says what importFilesToDir did.
type fileImportResult struct {
	added   []string // new files, in the destination folder
	skipped []string // paths that weren't supported files
	failed  []string // one message per file that couldn't be copied
}

// importFilesToDir copies the supported files among paths into dir.
func importFilesToDir(paths []string, dir string) fileImportResult {
	set := classifyExternalFiles(paths)
	res := fileImportResult{skipped: set.skipped}
	for _, src := range set.all {
		dst, err := copyExternalFile(src, dir)
		if err != nil {
			res.failed = append(res.failed, filepath.Base(src)+": "+err.Error())
			continue
		}
		res.added = append(res.added, dst)
	}
	return res
}

// importFolder is the folder a notebook drop goes into: the folder holding
// the open notebook when it is in the library, otherwise the library root.
func (a *App) importFolder() string {
	root := filepath.Clean(a.cfg.Dir())
	if a.path != "" {
		d := filepath.Clean(filepath.Dir(a.path))
		if d == root || strings.HasPrefix(d, root+string(filepath.Separator)) {
			return d
		}
	}
	return root
}

// handleExternalFiles adds files pasted from the clipboard or dropped onto
// the window. On Home they are copied into the folder Home is showing. In a
// notebook, PDFs become pages after the current page and notebook files are
// copied beside the open notebook.
func (a *App) handleExternalFiles(paths []string) {
	if len(paths) == 0 {
		return
	}
	set := classifyExternalFiles(paths)
	if a.home {
		if len(set.all) == 0 {
			a.notify("Can only add PDFs, dot! and Xournal notebooks")
			return
		}
		dir := a.homeDir()
		a.async(func() func() {
			res := importFilesToDir(set.all, dir)
			res.skipped = set.skipped
			return func() {
				a.scanNotes()
				a.notifyImportResult(res, dir)
			}
		})
		return
	}
	if len(set.all) == 0 {
		a.notify("Can only add PDFs, dot! and Xournal notebooks")
		return
	}
	dir := a.importFolder()
	notebooks, pdfs, skipped := set.notebooks, set.pdfs, set.skipped
	a.async(func() func() {
		res := fileImportResult{}
		if len(notebooks) > 0 {
			copied := importFilesToDir(notebooks, dir)
			res.added = copied.added
			res.failed = copied.failed
		}
		type pdfLoad struct {
			path  string
			sizes [][2]float32
			err   error
		}
		loads := make([]pdfLoad, 0, len(pdfs))
		for _, p := range pdfs {
			sizes, err := pdf.PageSizes(p)
			loads = append(loads, pdfLoad{path: p, sizes: sizes, err: err})
		}
		return func() {
			var parts []string
			if len(res.added) > 0 || len(res.failed) > 0 {
				if len(res.added) > 0 {
					parts = append(parts, importResultMessage(res, dir))
				}
				if len(res.failed) > 0 {
					parts = append(parts, "Couldn't copy "+res.failed[0])
				}
			}
			var pages []*document.Page
			var names []string
			var pdfErrs []string
			for _, load := range loads {
				if load.err != nil {
					pdfErrs = append(pdfErrs, filepath.Base(load.path)+": "+load.err.Error())
					continue
				}
				pages = append(pages, document.NewPDFDocument(load.path, load.sizes).Pages...)
				names = append(names, filepath.Base(load.path))
			}
			if len(pages) > 0 {
				a.insertPages(pages)
				if len(names) == 1 {
					parts = append(parts, fmt.Sprintf("Added %d %s from %s", len(pages), plural(len(pages), "page"), names[0]))
				} else {
					parts = append(parts, fmt.Sprintf("Added %d %s from %d PDFs", len(pages), plural(len(pages), "page"), len(names)))
				}
			}
			if len(pdfErrs) > 0 {
				parts = append(parts, "Couldn't open "+pdfErrs[0])
			}
			if len(skipped) > 0 && len(parts) > 0 {
				parts = append(parts, fmt.Sprintf("skipped %d", len(skipped)))
			}
			if len(parts) == 0 {
				a.notify("Can only add PDFs, dot! and Xournal notebooks")
				return
			}
			a.notifyRaw(strings.Join(parts, " · "))
		}
	})
}

// notifyImportResult shows what copying into dir did, plus skipped files.
func (a *App) notifyImportResult(res fileImportResult, dir string) {
	msg := ""
	if len(res.added) > 0 {
		msg = importResultMessage(res, dir)
	} else if len(res.failed) > 0 {
		msg = "Couldn't copy " + res.failed[0]
	} else if len(res.skipped) > 0 {
		msg = "Can only add PDFs, dot! and Xournal notebooks"
	} else {
		msg = "Nothing to add"
	}
	a.notifyRaw(msg)
}

// importResultMessage is the toast for copied files.
func importResultMessage(res fileImportResult, dir string) string {
	msg := ""
	switch len(res.added) {
	case 1:
		msg = "Added " + filepath.Base(res.added[0])
	case 0:
	default:
		msg = fmt.Sprintf("Added %d files to %s", len(res.added), filepath.Base(dir))
	}
	if len(res.skipped) > 0 && msg != "" {
		msg += fmt.Sprintf(" · skipped %d", len(res.skipped))
	}
	if len(res.failed) > 0 && msg != "" {
		msg += fmt.Sprintf(" · %d failed", len(res.failed))
	}
	return msg
}

// fileDropOverlay dims the window and invites a drop while files are
// dragged over it.
func (a *App) fileDropOverlay(gtx C) {
	if !a.dropHover {
		return
	}
	size := gtx.Constraints.Max
	paint.FillShape(gtx.Ops, color.NRGBA{0x0a, 0x0b, 0x0f, 0xb0}, clip.Rect{Max: size}.Op())
	r := image.Rectangle{Max: size}.Inset(gtx.Dp(18))
	paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x24), clip.UniformRRect(r, gtx.Dp(18)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, cAccent, clip.Stroke{
		Path:  clip.UniformRRect(r, gtx.Dp(18)).Path(gtx.Ops),
		Width: float32(gtx.Dp(2)),
	}.Op())
	label := "Drop PDFs or notebooks here"
	if a.home {
		label = "Drop files to add them to " + filepath.Base(a.homeDir())
	}
	at(gtx, layout.Center, layout.Inset{}, func(gtx C) D {
		return a.rawText(gtx, label, cText, 18)
	})
}

// dropTarget picks the side of a split window under a drop position.
func (a *App) dropTarget(pos image.Point) *App {
	p := a.pane
	if p == nil || a.winSize.X <= 0 {
		return a
	}
	left := int(float32(a.winSize.X) * a.splitFrac)
	if pos.X >= left {
		return p
	}
	return a
}

// setDropHover highlights whichever side of the window the dragged files
// are over, or clears it when the drag leaves.
func (a *App) setDropHover(e app.FileDragEvent) {
	if e.Active {
		target := a.dropTarget(e.Position)
		a.dropHover = target == a
		if a.pane != nil {
			a.pane.dropHover = target == a.pane
		}
	} else {
		a.dropHover = false
		if a.pane != nil {
			a.pane.dropHover = false
		}
	}
	a.redraw()
}

// handleFileDrop adds files dropped onto the window to the side they were
// dropped on.
func (a *App) handleFileDrop(e app.FileDropEvent) {
	a.dropHover = false
	if a.pane != nil {
		a.pane.dropHover = false
	}
	target := a.dropTarget(e.Position)
	target.handleExternalFiles(e.Files)
	a.redraw()
}
