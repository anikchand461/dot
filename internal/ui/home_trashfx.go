package ui

import (
	"fmt"
	"image"
	"math"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget/material"
)

// Moving a notebook to the Trash: its card cracks from the middle, breaks
// into pieces that tumble away and fade, and the cards after it slide into
// the gap. With motion off (Settings) it simply goes.

const (
	trashFor  = 760 * time.Millisecond // the card breaking apart
	reflowFor = 650 * time.Millisecond // the others moving up
)

// reapTrashed takes the notebooks that have finished breaking apart off
// Home, and keeps frames coming while any is.
func (a *App) reapTrashed(gtx C) {
	h := &a.homeUI
	if len(h.fading) == 0 {
		return
	}
	var keep []*noteInfo
	for _, n := range h.fading {
		if gtx.Now.Sub(n.dying) < trashFor {
			keep = append(keep, n)
			continue
		}
		a.dropNote(n)
		h.reflowAt = gtx.Now
	}
	h.fading = keep
	gtx.Execute(op.InvalidateCmd{})
}

// cardShift is how far from its place in the grid (at, in px) n's card is
// drawn: after a notebook goes, the cards after it glide to their new
// places instead of jumping there.
func (a *App) cardShift(gtx C, n *noteInfo, at f32.Point) image.Point {
	h := &a.homeUI
	if motionOff || !n.placed || h.reflowAt.IsZero() || gtx.Now.Sub(h.reflowAt) > reflowFor {
		n.pos, n.posAt, n.placed = at, gtx.Now, true
		return image.Point{}
	}
	dt := float64(max(0, min(gtx.Now.Sub(n.posAt), maxStep)))
	n.posAt = gtx.Now
	k := float32(1 - math.Exp(-dt/float64(85*time.Millisecond)))
	n.pos = n.pos.Add(at.Sub(n.pos).Mul(k))
	d := n.pos.Sub(at)
	if abs32(d.X) < 0.5 && abs32(d.Y) < 0.5 {
		n.pos = at
		return image.Point{}
	}
	gtx.Execute(op.InvalidateCmd{})
	return image.Pt(int(math.Round(float64(d.X))), int(math.Round(float64(d.Y))))
}

// shatterCard draws n's card breaking apart, w wide, over the cards
// around it.
func (a *App) shatterCard(gtx C, n *noteInfo, w int) D {
	m := op.Record(gtx.Ops)
	d := a.shatter(gtx, n, w)
	op.Defer(gtx.Ops, m.Stop())
	return d
}

func (a *App) shatter(gtx C, n *noteInfo, w int) D {
	th := thumbHeight(w)
	size := image.Pt(w, th+gtx.Dp(50))
	p := min(1, max(0, float32(gtx.Now.Sub(n.dying))/float32(trashFor)))
	gtx.Execute(op.InvalidateCmd{})
	if p >= 1 {
		return D{Size: size}
	}

	// The name and date fade and sink first.
	if p < 0.3 {
		k := p / 0.3
		o := paint.PushOpacity(gtx.Ops, 1-k)
		t := op.Offset(image.Pt(gtx.Dp(2), th+gtx.Dp(8)+int(k*float32(gtx.Dp(6))))).Push(gtx.Ops)
		l := material.Body2(a.th, n.name)
		l.Font.Weight, l.Color, l.MaxLines, l.TextSize = font.Medium, cText, 1, unit.Sp(13.5)
		lg := gtx
		lg.Constraints.Min = image.Point{}
		lg.Constraints.Max.X = w - gtx.Dp(4)
		l.Layout(lg)
		t.Pop()
		o.Pop()
	}

	const cols, rows = 4, 5
	rad := gtx.Dp(8)
	mid := f32.Pt(float32(w)/2, float32(th)*0.42) // where it cracks from
	reach := float32(math.Hypot(float64(w), float64(th))) / 2
	dp := gtx.Metric.PxPerDp
	crack := min(1, p/0.12) // the gaps opening between the pieces
	for j := range rows {
		for i := range cols {
			r := image.Rect(w*i/cols, th*j/rows, w*(i+1)/cols, th*(j+1)/rows)
			c := f32.Pt(float32(r.Min.X+r.Max.X)/2, float32(r.Min.Y+r.Max.Y)/2)
			d := c.Sub(mid)
			dist := float32(math.Hypot(float64(d.X), float64(d.Y)))
			dir := f32.Pt(0, -1)
			if dist > 0 {
				dir = d.Mul(1 / dist)
			}
			r1, r2, r3 := noise(i, j, 1), noise(i, j, 2), noise(i, j, 3)
			// The pieces nearest the crack go first.
			delay := 0.1 + 0.25*min(1, dist/reach) + 0.06*r1
			q := min(1, max(0, (p-delay)/(1-delay)))
			t := q * 0.62 // seconds the piece has been flying, roughly
			speed := (70 + 60*r2) * dp
			fall := 900 * dp // gravity
			off := f32.Pt(dir.X*0.7, dir.Y).Add(f32.Pt((r3-0.5)*0.5, -0.35)).Mul(speed * t).Add(f32.Pt(0, 0.5*fall*t*t))
			turn := (r2 - 0.5) * 2.4 * q
			scale := 1 - 0.3*q
			alpha := 1 - q*q
			if alpha <= 0 {
				continue
			}
			gap := crack * 0.9 * dp
			piece := image.Rect(r.Min.X+int(gap), r.Min.Y+int(gap), r.Max.X-int(gap), r.Max.Y-int(gap))

			o := paint.PushOpacity(gtx.Ops, alpha)
			m := f32.AffineId().Offset(c.Mul(-1)).Scale(f32.Point{}, f32.Pt(scale, scale)).Rotate(f32.Point{}, turn).Offset(c.Add(off))
			tr := op.Affine(m).Push(gtx.Ops)
			card := clip.UniformRRect(image.Rect(0, 0, w, th), rad).Push(gtx.Ops)
			pc := clip.Rect(piece).Push(gtx.Ops)
			paint.Fill(gtx.Ops, cardBG)
			drawThumb(gtx, n, w, th)
			if p < 0.18 { // a flash of light as it breaks
				paint.Fill(gtx.Ops, withAlpha(cWhite, uint8(60*(1-p/0.18))))
			}
			pc.Pop()
			card.Pop()
			edge := clip.Stroke{Path: clip.Rect(piece).Path(), Width: float32(gtx.Dp(1))}.Op()
			paint.FillShape(gtx.Ops, withAlpha(cText, uint8(40*alpha)), edge)
			tr.Pop()
			o.Pop()
		}
	}
	return D{Size: size}
}

// drawThumb draws n's first page filling a w×th card, as noteCard does.
func drawThumb(gtx C, n *noteInfo, w, th int) {
	if n.thumbSize.X <= 0 {
		return
	}
	sx, sy := float32(w)/float32(n.thumbSize.X), float32(th)/float32(n.thumbSize.Y)
	s, pos := max(sx, sy), f32.Point{}
	if n.thumbSize.X > n.thumbSize.Y {
		s = min(sx, sy)
		pos.Y = (float32(th) - float32(n.thumbSize.Y)*s) / 2
	} else {
		pos.X = (float32(w) - float32(n.thumbSize.X)*s) / 2
	}
	t := op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(s, s)).Offset(pos)).Push(gtx.Ops)
	n.thumb.Filter = paint.FilterLinear
	n.thumb.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	t.Pop()
}

// noise is a steady pseudo-random number in [0, 1) for piece i, j.
func noise(i, j, k int) float32 {
	x := uint32(i*73856093 ^ j*19349663 ^ k*83492791)
	x ^= x >> 13
	x *= 0x5bd1e995
	x ^= x >> 15
	return float32(x%10000) / 10000
}

// ---- cards finding their places ----

const (
	cardInFor  = 260 * time.Millisecond
	thumbInFor = 220 * time.Millisecond
)

// watchOrder notices the cards changing order or set in the same place (a
// pin, a sort, a search, a rename, a new notebook), so they glide.
func (a *App) watchOrder(gtx C, shown []*noteInfo) {
	h := &a.homeUI
	if h.known == nil { // what's there when Home first shows isn't new
		h.known = map[string]bool{}
		for _, n := range shown {
			h.known[n.path] = true
		}
	}
	var b strings.Builder
	for _, n := range shown {
		b.WriteString(n.path)
		b.WriteByte(0)
	}
	fmt.Fprint(&b, h.pinned, h.byName)
	where := a.homePage() + "\x00" + a.homeDir()
	if order := b.String(); order != h.order {
		if h.order != "" && where == h.orderAt && !motionOff {
			h.reflowAt = gtx.Now
		}
		h.order = order
	}
	h.orderAt = where
}

// cardIn starts n's card growing and fading into view when it wasn't
// there a moment ago (a search match, a new notebook); the returned func
// ends it.
func (a *App) cardIn(gtx C, n *noteInfo, w int) func() {
	h := &a.homeUI
	if h.known == nil {
		h.known = map[string]bool{}
	}
	fresh := !h.known[n.path] && time.Since(n.mod) < time.Minute // made just now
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
	s := 0.9 + 0.1*k
	mid := f32.Pt(float32(w)/2, float32(thumbHeight(w))/2)
	o := paint.PushOpacity(gtx.Ops, k)
	t := op.Affine(f32.AffineId().Scale(mid, f32.Pt(s, s))).Push(gtx.Ops)
	return func() { t.Pop(); o.Pop() }
}

// thumbIn is how far n's picture is into fading in, having just arrived.
func (a *App) thumbIn(gtx C, n *noteInfo) float32 {
	el := gtx.Now.Sub(n.thumbAt)
	if n.thumbAt.IsZero() || el >= thumbInFor || motionOff {
		return 1
	}
	gtx.Execute(op.InvalidateCmd{})
	return float32(ease(float64(max(0, el)) / float64(thumbInFor)))
}
