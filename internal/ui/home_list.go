package ui

import (
	"image"
	"image/color"
	"time"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"dot/internal/marks"
)

// Home list view: notebooks as compact rows instead of cover cards.

const (
	listRowBase   = 64 // dp
	listThumbW    = 42 // dp
	listThumbPadX = 12 // dp, from the row's left edge
	listTextGap   = 14 // dp, between the preview and its name
)

func listRowHeight(gtx C, n *noteInfo) int {
	h := gtx.Dp(listRowBase)
	if len(marks.Of(n.path).Tags) > 0 {
		h += tagLineH(gtx)
	}
	return h
}

// homeListFiles is homeFiles as a list: the same groups under Today,
// Previous 7 days, Earlier (or Pinned), one notebook per row.
func (a *App) homeListFiles(gtx C, shown []*noteInfo, query string, above int) D {
	if len(shown) == 0 {
		a.homeUI.sel.grid = nil
		return a.homeEmpty(gtx, query)
	}
	avail := gtx.Constraints.Max.X
	gap := gtx.Dp(8)
	now := time.Now()
	a.homeUI.frame++
	sel := &a.homeUI.sel
	sel.grid = sel.grid[:0]
	at := above
	title := func(s string) layout.FlexChild {
		return layout.Rigid(func(gtx C) D {
			d := a.groupTitle(gtx, s)
			at += d.Size.Y
			return d
		})
	}
	var rows []layout.FlexChild
	for i := 0; i < len(shown); {
		end := len(shown)
		if pinned := a.homeUI.pinned; i < pinned {
			end = min(pinned, len(shown))
			rows = append(rows, title("Pinned"))
		} else if a.homeUI.byName {
			if pinned > 0 {
				rows = append(rows, title("Notebooks"))
			}
		} else {
			when := noteGroup(shown[i].mod, now)
			for end = i + 1; end < len(shown) && noteGroup(shown[end].mod, now) == when; {
				end++
			}
			rows = append(rows, title(when))
		}
		for ; i < end; i++ {
			n, path := shown[i], shown[i].path
			sel.grid = append(sel.grid, []string{path})
			rows = append(rows, layout.Rigid(func(gtx C) D {
				y := listRowHeight(gtx, n)
				shift := a.cardShift(gtx, n, f32.Pt(0, float32(at)))
				t := offset(gtx, shift.X, shift.Y)
				in := a.listRowIn(gtx, n)
				a.noteRow(gtx, n, avail)
				in()
				t.Pop()
				if sel.path == path {
					sel.top, sel.bottom = at-gtx.Dp(34), at+y+gap
				}
				at += y + gap
				return D{Size: image.Pt(avail, y+gap)}
			}))
		}
		i = end
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
}

// listRowIn fades a new notebook row in (like cardIn, without scaling a cover).
func (a *App) listRowIn(gtx C, n *noteInfo) func() {
	h := &a.homeUI
	if h.known == nil {
		h.known = map[string]bool{}
	}
	fresh := !h.known[n.path] && time.Since(n.mod) < time.Minute
	h.known[n.path] = true
	gliding := !h.reflowAt.IsZero() && gtx.Now.Sub(h.reflowAt) < reflowFor
	if !motionOff && (fresh || gliding && n.drawn != h.frame-1) {
		n.bornAt = gtx.Now
	}
	n.drawn = h.frame
	el := gtx.Now.Sub(n.bornAt)
	if n.bornAt.IsZero() || el >= cardInFor || motionOff {
		return func() {}
	}
	gtx.Execute(op.InvalidateCmd{})
	k := float32(ease(float64(max(0, el)) / float64(cardInFor)))
	o := paint.PushOpacity(gtx.Ops, k)
	t := offset(gtx, 0, int(float32(gtx.Dp(8))*(1-k)))
	return func() { t.Pop(); o.Pop() }
}

// noteRow is one notebook in Home's list.
func (a *App) noteRow(gtx C, n *noteInfo, w int) D {
	h := &a.homeUI
	total := listRowHeight(gtx, n)
	if !n.dying.IsZero() {
		p := min(1, max(0, float32(gtx.Now.Sub(n.dying))/float32(trashFor)))
		gtx.Execute(op.InvalidateCmd{})
		m := op.Record(gtx.Ops)
		d := a.noteRowBody(gtx, n, w, total, false, false)
		call := m.Stop()
		o := paint.PushOpacity(gtx.Ops, 1-p)
		t := offset(gtx, 0, int(float32(gtx.Dp(10))*p))
		call.Add(gtx.Ops)
		t.Pop()
		o.Pop()
		return d
	}
	mark := marks.Of(n.path)
	edge := gtx.Dp(4)
	defer clip.Rect{Min: image.Pt(-edge, -edge), Max: image.Pt(w+edge, total+edge)}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, &n.area)
	renaming := h.renaming == n
	hover := n.hovered()
	body := func(gtx C) D { return a.noteRowBody(gtx, n, w, total, hover, renaming) }
	var dims D
	if renaming {
		dims = body(gtx)
		x := gtx.Dp(listThumbPadX + listThumbW + listTextGap)
		a.renameRowField(gtx, x, gtx.Dp(3), max(gtx.Dp(80), w-x-gtx.Dp(12)))
	} else {
		dims = n.click.Layout(gtx, body)
	}
	if h.sel.keys && h.sel.path == n.path {
		selRing(gtx, w, total)
	}
	// Pin, tags, rename and delete appear on hover, laid out as siblings
	// above the row so their clicks don't open the notebook.
	if hover && !renaming && !touchUI {
		pin := "Pin to the top"
		if mark.Pinned {
			pin = "Unpin"
		}
		acts := []struct {
			c   *widget.Clickable
			g   glyph
			tip string
		}{{&n.pinBtn, gPin, tip(pin, actNotePin)}, {&n.tagBtn, gTag, tip("Tags", actNoteTags)}, {&n.renameBtn, gRename, tip("Rename", actNoteRename)}, {&n.deleteBtn, gDelete, tip("Move to Trash", actNoteTrash)}}
		sz, edge := gtx.Dp(30), gtx.Dp(6)
		gap := max(0, min(gtx.Dp(6), (w-2*edge-len(acts)*sz)/(len(acts)-1)))
		x := w - edge - len(acts)*sz - (len(acts)-1)*gap
		y := max(0, (gtx.Dp(listRowBase)-sz)/2)
		for i, act := range acts {
			t := offset(gtx, x+i*(sz+gap), y)
			a.cardAction(gtx, act.c, act.g, act.tip, act.c == &n.deleteBtn)
			t.Pop()
		}
	}
	return dims
}

func (a *App) noteRowBody(gtx C, n *noteInfo, w, total int, hover, renaming bool) D {
	base := gtx.Dp(listRowBase)
	r := image.Rect(0, 0, w, total)
	rad := gtx.Dp(10)
	in, press, _ := a.motion(gtx, &n.click, false)
	defer pressed(gtx, image.Pt(w, base), press*0.4).Pop()
	bg := cardBG
	if hover || in > 0 {
		bg = cardHover
	}
	paint.FillShape(gtx.Ops, bg, clip.UniformRRect(r, rad).Op(gtx.Ops))
	line, lw := cardLine, float32(gtx.Dp(1))
	if n.path == a.path {
		line, lw = cAccent, float32(gtx.Dp(2))
	}
	paint.FillShape(gtx.Ops, line, clip.Stroke{Path: clip.UniformRRect(r, rad).Path(gtx.Ops), Width: lw}.Op())

	// The first page as a small portrait preview.
	tw := gtx.Dp(listThumbW)
	th := tw * 13 / 10
	tx, ty := gtx.Dp(listThumbPadX), (base-th)/2
	t := offset(gtx, tx, ty)
	pic := image.Rect(0, 0, tw, th)
	cl := clip.UniformRRect(pic, gtx.Dp(5)).Push(gtx.Ops)
	paint.Fill(gtx.Ops, previewWell)
	if n.thumbSize.X > 0 && n.thumbSize.Y > 0 {
		sx, sy := float32(tw)/float32(n.thumbSize.X), float32(th)/float32(n.thumbSize.Y)
		s, pos := max(sx, sy), f32.Point{}
		if n.thumbSize.X > n.thumbSize.Y {
			s = min(sx, sy)
			pos.Y = (float32(th) - float32(n.thumbSize.Y)*s) / 2
		} else {
			pos.X = (float32(tw) - float32(n.thumbSize.X)*s) / 2
		}
		tr := op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(s, s)).Offset(pos)).Push(gtx.Ops)
		n.thumb.Filter = paint.FilterLinear
		n.thumb.Add(gtx.Ops)
		if k := a.thumbIn(gtx, n); k < 1 {
			o := paint.PushOpacity(gtx.Ops, k)
			paint.PaintOp{}.Add(gtx.Ops)
			o.Pop()
		} else {
			paint.PaintOp{}.Add(gtx.Ops)
		}
		tr.Pop()
	}
	cl.Pop()
	paint.FillShape(gtx.Ops, cardLine, clip.Stroke{Path: clip.UniformRRect(pic, gtx.Dp(5)).Path(gtx.Ops), Width: 1}.Op())
	t.Pop()

	if renaming {
		return D{Size: r.Max} // the name field is laid out on top
	}
	mark := marks.Of(n.path)
	left := gtx.Dp(listThumbPadX + listThumbW + listTextGap)
	right := gtx.Dp(12)
	if hover && !touchUI {
		right += gtx.Dp(4*30+3*6) + gtx.Dp(8)
	}
	maxText := max(gtx.Dp(40), w-left-right)
	tg := gtx
	tg.Constraints.Min = image.Point{}
	tg.Constraints.Max.X = maxText
	t = offset(gtx, left, gtx.Dp(8))
	{
		l := material.Body2(a.th, n.name)
		l.Font.Weight, l.Color, l.MaxLines, l.TextSize = font.Medium, cText, 1, unit.Sp(14)
		l.Layout(tg)
		t.Pop()
		meta := noteMeta(n)
		if kind := noteKind(n); kind != "" && !a.cfg.NoFileLabels {
			meta += " · " + kind
		}
		if mark.Pinned {
			meta += " · Pinned"
		}
		t = offset(gtx, left, gtx.Dp(29))
		l = material.Body2(a.th, meta)
		l.Color, l.TextSize, l.MaxLines = cMuted, unit.Sp(12), 1
		l.Layout(tg)
		t.Pop()
	}
	if len(mark.Tags) > 0 {
		t = offset(gtx, left, gtx.Dp(50))
		a.cardTags(gtx, n, mark.Tags, maxText)
		t.Pop()
	}
	return D{Size: r.Max}
}

// renameRowField edits a row's name in place. Enter saves, Esc cancels.
func (a *App) renameRowField(gtx C, x, y, w int) {
	h := &a.homeUI
	t := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
	defer t.Pop()
	gtx.Constraints.Min = image.Point{}
	gtx.Constraints.Max.X = w
	m := op.Record(gtx.Ops)
	dims := layout.Inset{Top: 4, Bottom: 4, Left: 8, Right: 8}.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		ed := material.Editor(a.th, &h.renameEd, trText("Name"))
		ed.Color, ed.HintColor, ed.TextSize = cText, cMuted, unit.Sp(14)
		ed.SelectionColor = color.NRGBA{cAccent.R, cAccent.G, cAccent.B, 0x70}
		return ed.Layout(gtx)
	})
	call := m.Stop()
	r := image.Rectangle{Max: dims.Size}
	paint.FillShape(gtx.Ops, previewWell, clip.UniformRRect(r, gtx.Dp(6)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, cAccent, clip.Stroke{Path: clip.UniformRRect(r, gtx.Dp(6)).Path(gtx.Ops), Width: 1.5}.Op())
	call.Add(gtx.Ops)
	if h.renameFocus {
		gtx.Execute(key.FocusCmd{Tag: &h.renameEd})
		h.renameFocus = false
	}
}
