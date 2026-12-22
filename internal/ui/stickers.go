package ui

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"dot/internal/canvas"
	"dot/internal/document"
	"dot/internal/export"
	"dot/internal/settings"
)

// The sticker library: anything you've drawn, saved once and dropped into
// any page later. Each sticker is a small one-page notebook file in the
// settings folder, so it keeps everything (ink, shapes, text, pictures).

type sticker struct {
	path    string
	name    string
	pack    string
	section string
	search  string
	items   []document.Item
	bounds  document.Rect
	use     widget.Clickable
	del     widget.Clickable
	dl      widget.Clickable
}

type stickerState struct {
	on          bool
	loaded      bool
	list        []*sticker
	uml         []*sticker
	sys         []*sticker
	scroll      widget.List
	close       widget.Clickable
	getPacks    widget.Clickable // download packs from the internet (desktop only)
	search      widget.Editor
	searchClear widget.Clickable
	tab         int // 0=All, 1=Stickers, 2=UML, 3=System Design
	tabs        [4]widget.Clickable
}

func (a *App) loadStickers() {
	s := &a.stickerUI
	s.loaded, s.list = true, nil
	if len(s.uml) == 0 {
		s.uml = umlComponents()
	}
	if len(s.sys) == 0 {
		s.sys = sysDesignComponents()
	}
	dir, err := settings.StickerDir()
	if err != nil {
		return
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.xopp"))
	sort.Sort(sort.Reverse(sort.StringSlice(files))) // names are times: newest first
	for _, f := range files {
		d, err := document.OpenFile(f)
		if err != nil || len(d.Pages) == 0 {
			continue
		}
		p := d.Pages[0]
		b, ok := p.ContentBounds()
		if !ok {
			continue
		}
		var items []document.Item
		var meta []string
		var name, pack string
		for _, l := range p.Layers {
			for _, it := range l.Items {
				items = append(items, it)
				if el, ok := it.(*document.RawElement); ok {
					if n := el.Attr("inkName"); n != "" {
						if name == "" {
							name = n
						}
						meta = append(meta, n)
					}
					if pk := el.Attr("inkPack"); pk != "" {
						if pack == "" {
							pack = pk
						}
						meta = append(meta, pk)
					}
					if tg := el.Attr("inkTags"); tg != "" {
						meta = append(meta, tg)
					}
					if el.Name == "text" && strings.TrimSpace(el.Inner) != "" {
						meta = append(meta, strings.TrimSpace(el.Inner))
					}
				}
			}
		}
		meta = append(meta, strings.TrimSuffix(filepath.Base(f), ".xopp"))
		s.list = append(s.list, &sticker{
			path:    f,
			name:    name,
			pack:    pack,
			section: "Stickers",
			search:  strings.Join(meta, " "),
			items:   items,
			bounds:  b,
		})
	}
}

// saveSticker adds the selection to the library.
func (a *App) saveSticker() {
	items := a.cv.SelectedItems()
	if len(items) == 0 {
		a.notify("Select something to save as a sticker")
		return
	}
	dir, err := settings.StickerDir()
	if err == nil {
		err = os.MkdirAll(dir, 0o755)
	}
	if err != nil {
		a.notifyRaw("Couldn't save the sticker: " + err.Error())
		return
	}
	b, _ := (&document.Page{Layers: []*document.Layer{{Items: items}}}).ContentBounds()
	p := document.NewPage(b.Max.X+4, b.Max.Y+4, document.StylePlain, document.White)
	p.TopLayer().Items = items
	path := filepath.Join(dir, fmt.Sprintf("%d.xopp", time.Now().UnixNano()))
	f, err := os.Create(path)
	if err == nil {
		err = document.Save(f, &document.Document{Pages: []*document.Page{p}})
		f.Close()
	}
	if err != nil {
		a.notifyRaw("Couldn't save the sticker: " + err.Error())
		return
	}
	a.stickerUI.loaded = false // reload with the new one
	a.notify("Saved to stickers")
}

// downloadSticker saves the sticker as a PNG picture file.
func (a *App) downloadSticker(st *sticker) {
	data, err := export.ItemsPNG(st.items, 4)
	if err != nil {
		a.notifyRaw("Couldn't export the sticker: " + err.Error())
		return
	}
	name := "sticker"
	if st.name != "" {
		name = strings.ToLower(strings.ReplaceAll(st.name, " ", "-"))
	} else if n, err := strconv.ParseInt(strings.TrimSuffix(filepath.Base(st.path), ".xopp"), 10, 64); err == nil {
		name = "sticker " + time.Unix(0, n).Format("2006-01-02 15.04")
	}
	a.exportBytes(name+".png", data, "Sticker downloaded as PNG")
}

func (a *App) stickerClicks(gtx C) {
	s := &a.stickerUI
	if s.close.Clicked(gtx) {
		s.on = false
	}
	if !touchUI && s.getPacks.Clicked(gtx) {
		a.openPackDialog()
	}
	if s.searchClear.Clicked(gtx) {
		s.search.SetText("")
	}
	for i := range s.tabs {
		if s.tabs[i].Clicked(gtx) {
			s.tab = i
		}
	}
	for _, group := range [3][]*sticker{s.list, s.uml, s.sys} {
		for _, st := range group {
			if st.use.Clicked(gtx) {
				a.cv.InsertItems(st.items)
			}
			if st.path != "" && st.del.Clicked(gtx) {
				os.Remove(st.path)
				s.loaded = false
			}
			if st.dl.Clicked(gtx) {
				a.downloadSticker(st)
			}
		}
	}
}

func filterStickers(list []*sticker, q string) []*sticker {
	tokens := strings.Fields(strings.ToLower(q))
	if len(tokens) == 0 {
		return list
	}
	var out []*sticker
	for _, st := range list {
		hay := strings.ToLower(st.search)
		ok := true
		for _, tok := range tokens {
			if !strings.Contains(hay, tok) {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, st)
		}
	}
	return out
}

type stickerRow struct {
	kind  int // 0=head, 1=search, 2=tabs, 3=hint, 4=section, 5=grid, 6=empty
	title string
	items []*sticker
}

func (a *App) stickerPanel(gtx C) D {
	s := &a.stickerUI
	if !s.loaded {
		a.loadStickers()
	}
	s.scroll.Axis = layout.Vertical
	s.search.SingleLine = true
	gtx = floating(gtx, 320)
	head := func(gtx C) D {
		ch := []layout.FlexChild{
			layout.Flexed(1, func(gtx C) D {
				l := material.H6(a.th, trText("Stickers & Components"))
				l.Color = cText
				return l.Layout(gtx)
			}),
		}
		if !touchUI { // sticker packs come from the internet: desktop only
			ch = append(ch, layout.Rigid(func(gtx C) D { return a.iconBtn(gtx, &s.getPacks, gDownload, false, "Get sticker packs") }))
		}
		ch = append(ch, layout.Rigid(func(gtx C) D { return a.iconBtn(gtx, &s.close, gClose, false, "Close") }))
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, ch...)
	}
	hint := "Click any item to drop it onto the page. Select objects and press ☆ to save a custom sticker."
	const cols = 3
	q := strings.TrimSpace(s.search.Text())

	rows := []stickerRow{{kind: 0}, {kind: 1}, {kind: 2}}
	if q == "" {
		rows = append(rows, stickerRow{kind: 3})
	}

	addSection := func(title string, list []*sticker) {
		matched := filterStickers(list, q)
		if len(matched) == 0 {
			return
		}
		rows = append(rows, stickerRow{kind: 4, title: title})
		for i := 0; i < len(matched); i += cols {
			end := min(i+cols, len(matched))
			rows = append(rows, stickerRow{kind: 5, items: matched[i:end]})
		}
	}

	before := len(rows)
	if s.tab == 0 || s.tab == 1 {
		var custom []*sticker
		var packs []string
		groups := map[string][]*sticker{}
		for _, st := range s.list {
			if st.pack == "" {
				custom = append(custom, st)
				continue
			}
			if _, ok := groups[st.pack]; !ok {
				packs = append(packs, st.pack)
			}
			groups[st.pack] = append(groups[st.pack], st)
		}
		if len(custom) > 0 {
			addSection("MY STICKERS", custom)
		}
		for _, pk := range packs {
			addSection(strings.ToUpper(pk), groups[pk])
		}
	}
	if s.tab == 0 || s.tab == 2 {
		addSection("UML COMPONENTS", s.uml)
	}
	if s.tab == 0 || s.tab == 3 {
		addSection("SYSTEM DESIGN", s.sys)
	}
	if len(rows) == before {
		msg := "No matching stickers or components."
		if q != "" {
			msg = fmt.Sprintf("No matches for %q.", q)
		} else if s.tab == 1 {
			msg = "No saved stickers yet. Select items and press ☆, or download a sticker pack."
		}
		rows = append(rows, stickerRow{kind: 6, title: msg})
	}

	tabLabels := [4]string{"All", "Stickers", "UML", "System"}
	return layout.Inset{Top: 8, Left: 16, Right: 12, Bottom: 12}.Layout(gtx, func(gtx C) D {
		return material.List(a.th, &s.scroll).Layout(gtx, len(rows), func(gtx C, i int) D {
			row := rows[i]
			switch row.kind {
			case 0:
				return head(gtx)
			case 1:
				return layout.Inset{Top: 6, Bottom: 6}.Layout(gtx, func(gtx C) D {
					ch := []layout.FlexChild{
						layout.Flexed(1, func(gtx C) D {
							return a.wideFieldLive(gtx, &s.search, "Search stickers, UML, system design…")
						}),
					}
					if q != "" {
						ch = append(ch, layout.Rigid(func(gtx C) D {
							return a.iconBtn(gtx, &s.searchClear, gClose, false, "Clear search")
						}))
					}
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx, ch...)
				})
			case 2:
				return layout.Inset{Bottom: 6}.Layout(gtx, func(gtx C) D {
					var chips []layout.Widget
					for idx, label := range tabLabels {
						idx, label := idx, label
						chips = append(chips, func(gtx C) D {
							return a.rawChip(gtx, &s.tabs[idx], label, s.tab == idx)
						})
					}
					return flow(gtx, chips...)
				})
			case 3:
				return layout.Inset{Top: 2, Bottom: 8}.Layout(gtx, func(gtx C) D { return a.rawText(gtx, hint, cMuted, 12) })
			case 4:
				return layout.Inset{Top: 6, Bottom: 4}.Layout(gtx, func(gtx C) D { return a.rawTitle(gtx, row.title) })
			case 6:
				return layout.Inset{Top: 12, Bottom: 12}.Layout(gtx, func(gtx C) D { return a.rawText(gtx, row.title, cMuted, 12) })
			}
			gap := gtx.Dp(8)
			tw := (gtx.Constraints.Max.X - (cols-1)*gap) / cols
			var ch []layout.FlexChild
			for c, st := range row.items {
				st := st
				if c > 0 {
					ch = append(ch, layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gap, 0)} }))
				}
				ch = append(ch, layout.Rigid(func(gtx C) D { return a.stickerTile(gtx, st, tw) }))
			}
			return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx C) D { return layout.Flex{}.Layout(gtx, ch...) })
		})
	})
}

// stickerTile draws a sticker scaled into a square tile, on the paper
// colour of the current page so it looks as it will when dropped.
func (a *App) stickerTile(gtx C, st *sticker, w int) D {
	d := st.use.Layout(gtx, func(gtx C) D {
		r := image.Rectangle{Max: image.Pt(w, w)}
		bg := a.doc.Pages[a.cv.Current()].Background.Color
		ring := cBorder
		if st.use.Hovered() {
			ring = cAccent
		}
		paint.FillShape(gtx.Ops, ring, clip.UniformRRect(r, gtx.Dp(10)).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, bg, clip.UniformRRect(r.Inset(gtx.Dp(1.5)), gtx.Dp(9)).Op(gtx.Ops))
		pad := float32(gtx.Dp(8))
		bw, bh := st.bounds.Max.X-st.bounds.Min.X, st.bounds.Max.Y-st.bounds.Min.Y
		k := min((float32(w)-2*pad)/max(bw, 1), (float32(w)-2*pad)/max(bh, 1))
		off := f32.Pt((float32(w)-bw*k)/2, (float32(w)-bh*k)/2)
		cl := clip.UniformRRect(r, gtx.Dp(9)).Push(gtx.Ops)
		t := op.Affine(f32.AffineId().Offset(st.bounds.Min.Mul(-1)).Scale(f32.Point{}, f32.Pt(k, k)).Offset(off)).Push(gtx.Ops)
		for _, it := range st.items {
			canvas.DrawItem(gtx.Ops, it)
		}
		t.Pop()
		cl.Pop()
		return D{Size: r.Max}
	})
	if st.use.Hovered() || (st.path != "" && st.del.Hovered()) || st.dl.Hovered() {
		x := gtx.Dp(18)
		dlX := w - x - gtx.Dp(4)
		if st.path != "" {
			t := op.Offset(image.Pt(w-x-gtx.Dp(4), gtx.Dp(4))).Push(gtx.Ops)
			st.del.Layout(gtx, func(gtx C) D {
				r := image.Rectangle{Max: image.Pt(x, x)}
				paint.FillShape(gtx.Ops, cDanger, clip.Ellipse(r).Op(gtx.Ops))
				t := op.Offset(image.Pt(gtx.Dp(3), gtx.Dp(3))).Push(gtx.Ops)
				gDelete(gtx, x-gtx.Dp(6), cWhite)
				t.Pop()
				if st.del.Hovered() {
					a.tooltip(gtx, "Delete sticker", image.Pt(x/2, x+gtx.Dp(4)))
				}
				return D{Size: r.Max}
			})
			t.Pop()
			dlX = w - 2*x - gtx.Dp(8)
		}
		d := op.Offset(image.Pt(dlX, gtx.Dp(4))).Push(gtx.Ops)
		st.dl.Layout(gtx, func(gtx C) D {
			r := image.Rectangle{Max: image.Pt(x, x)}
			paint.FillShape(gtx.Ops, cAccent, clip.Ellipse(r).Op(gtx.Ops))
			t := op.Offset(image.Pt(gtx.Dp(3), gtx.Dp(3))).Push(gtx.Ops)
			gDownload(gtx, x-gtx.Dp(6), cWhite)
			t.Pop()
			if st.dl.Hovered() {
				a.tooltip(gtx, "Download as PNG", image.Pt(x/2, x+gtx.Dp(4)))
			}
			return D{Size: r.Max}
		})
		d.Pop()
	}
	if st.name != "" {
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx C) D { return d }),
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Top: 3}.Layout(gtx, func(gtx C) D {
					gtx.Constraints.Min.X, gtx.Constraints.Max.X = w, w
					l := material.Body2(a.th, st.name)
					l.Color = cMuted
					l.TextSize = 11
					l.MaxLines = 1
					return l.Layout(gtx)
				})
			}),
		)
	}
	return d
}
