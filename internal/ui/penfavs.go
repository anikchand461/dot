package ui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"dot/internal/canvas"
	"dot/internal/document"
	"dot/internal/ink"
	"dot/internal/settings"
)

// Pen favourites: saved pen setups in the toolbar, right after the colour
// & thickness button, always one tap (or key 1–8) away. The + after them
// saves the pen in hand.

const maxFavs = 8

// currentFav is the active pen as a favourite.
func (a *App) currentFav() settings.PenFav {
	cv := a.cv
	arr := func(c color.NRGBA) [4]uint8 { return [4]uint8{c.R, c.G, c.B, c.A} }
	if cv.Tool == canvas.Highlighter {
		return settings.PenFav{Highlighter: true, Color: arr(cv.HighlighterColor), Width: cv.HighlighterWidth}
	}
	return settings.PenFav{Style: int(cv.PenStyle), Color: arr(cv.PenColor), Width: cv.PenWidth}
}

// useFav switches to favourite i.
func (a *App) useFav(i int) {
	if i >= len(a.cfg.PenFavs) {
		return
	}
	f := a.cfg.PenFavs[i]
	cv := a.cv
	c := color.NRGBA{f.Color[0], f.Color[1], f.Color[2], f.Color[3]}
	a.arrowSel, cv.SelectBox = false, false
	if f.Highlighter {
		cv.SetTool(canvas.Highlighter)
		cv.HighlighterColor, cv.HighlighterWidth = c, f.Width
		return
	}
	cv.SetTool(canvas.Pen)
	cv.PenStyle, cv.PenColor, cv.PenWidth = ink.Style(min(f.Style, len(ink.StyleNames)-1)), c, f.Width
}

func (a *App) favClicks(gtx C) {
	for i := range a.favBtns {
		if a.favBtns[i].Clicked(gtx) {
			a.useFav(i)
		}
	}
	changed := false
	for i := range a.favDel {
		if a.favDel[i].Clicked(gtx) && i < len(a.cfg.PenFavs) {
			a.cfg.PenFavs = append(a.cfg.PenFavs[:i], a.cfg.PenFavs[i+1:]...)
			changed = true
		}
	}
	if a.favAdd.Clicked(gtx) && len(a.cfg.PenFavs) < maxFavs {
		a.cfg.PenFavs = append(a.cfg.PenFavs, a.currentFav())
		changed = true
		a.notifyRaw(fmt.Sprintf("Saved as favourite %d", len(a.cfg.PenFavs)))
	}
	if changed {
		settings.Save(a.collectSettings())
	}
}

// favRow is the favourites in the toolbar, then a + to save the pen in
// hand (shown with the pen or highlighter, when there's room for more).
func (a *App) favRow(gtx C) D {
	writing := a.cv.Tool == canvas.Pen || a.cv.Tool == canvas.Highlighter || a.tourUI.on // the tour points at ☆
	cur := a.currentFav()
	var ch []layout.FlexChild
	for i, f := range a.cfg.PenFavs {
		ch = append(ch, layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: dockGap(), Right: dockGap()}.Layout(gtx, func(gtx C) D { return a.favButton(gtx, i, f, writing && f == cur) })
		}))
	}
	if writing && len(a.cfg.PenFavs) < maxFavs {
		tip := "Save this pen as a favourite"
		if len(a.cfg.PenFavs) == 0 {
			tip = "Save this pen as a favourite: it stays here, one click away"
		}
		ch = append(ch, layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: dockGap()}.Layout(gtx, func(gtx C) D { return a.dockBtn(gtx, &a.favAdd, gStar, false, tip, false) })
		}))
	}
	if len(ch) == 0 {
		a.favRowW = 0
		return D{}
	}
	ch = append([]layout.FlexChild{layout.Rigid(dockSep)}, ch...)
	d := layout.Flex{Alignment: layout.Middle}.Layout(gtx, ch...)
	a.favRowW = d.Size.X
	return d
}

// favButton draws favourite i: a short stroke in its colour, thickness
// and pen type; hovering shows its key and a × to remove it.
func (a *App) favButton(gtx C, i int, f settings.PenFav, active bool) D {
	sz := gtx.Dp(dockSize())
	d := a.favBtns[i].Layout(gtx, func(gtx C) D {
		r := image.Rectangle{Max: image.Pt(sz, sz)}
		col := color.NRGBA{f.Color[0], f.Color[1], f.Color[2], 0xff}
		if f.Highlighter {
			col.A = 0xa0
		}
		// Pick a contrasting tile background so both light (white/yellow) and
		// dark (black/navy) inks stand out clearly.
		luma := 0.299*float32(col.R) + 0.587*float32(col.G) + 0.114*float32(col.B)
		lightInk := luma > 155
		paper := color.NRGBA{0xe4, 0xe5, 0xec, 0xff}
		border := color.NRGBA{0xc4, 0xc7, 0xd2, 0xff}
		numCol := color.NRGBA{0x48, 0x4b, 0x56, 0xff}
		if a.favBtns[i].Hovered() || active {
			paper = color.NRGBA{0xf2, 0xf3, 0xf8, 0xff}
		}
		if lightInk {
			paper = color.NRGBA{0x26, 0x29, 0x33, 0xff}
			border = color.NRGBA{0x46, 0x4a, 0x58, 0xff}
			numCol = color.NRGBA{0xb4, 0xb8, 0xc4, 0xff}
			if a.favBtns[i].Hovered() || active {
				paper = color.NRGBA{0x32, 0x36, 0x42, 0xff}
			}
		}
		tile := r.Inset(gtx.Dp(2))
		ring := clip.Ellipse(r.Inset(1)).Path(gtx.Ops)
		if plainDock { // the normal bar's little sheets of paper
			tile = r.Inset(gtx.Dp(3))
			paint.FillShape(gtx.Ops, paper, clip.UniformRRect(tile, gtx.Dp(7)).Op(gtx.Ops))
			paint.FillShape(gtx.Ops, border, clip.Stroke{Path: clip.UniformRRect(tile, gtx.Dp(7)).Path(gtx.Ops), Width: float32(gtx.Dp(1))}.Op())
			ring = clip.UniformRRect(r.Inset(1), gtx.Dp(9)).Path(gtx.Ops)
		} else {
			paint.FillShape(gtx.Ops, paper, clip.Ellipse(tile).Op(gtx.Ops))
			paint.FillShape(gtx.Ops, border, clip.Stroke{Path: clip.Ellipse(tile).Path(gtx.Ops), Width: float32(gtx.Dp(1))}.Op())
		}
		if active {
			paint.FillShape(gtx.Ops, cAccent, clip.Stroke{Path: ring, Width: float32(gtx.Dp(2))}.Op())
		}
		// A little "s" curve, reflecting the pen's colour, thickness and style.
		s := float32(sz)
		w := max(1.8, min(f.Width*float32(gtx.Dp(1))*1.1, s*0.3))
		stStyle := ink.Style(min(f.Style, len(ink.StyleNames)-1))
		var pts []f32.Point
		var ws []float32
		if f.Highlighter {
			for k := 0; k <= 24; k++ {
				t := float32(k) / 24
				pts = append(pts, f32.Pt(s*0.2+s*0.6*t, s*0.48+s*0.16*float32(math.Sin(float64(t)*2*math.Pi))))
				ws = append(ws, w)
			}
		} else {
			eng := ink.Engine{Cfg: a.cv.Ink, Style: stStyle, Base: w}
			eng.Cfg.Smoothing = 0
			ptAt := func(k int) f32.Point {
				t := float32(k) / 24
				return f32.Pt(s*0.2+s*0.6*t, s*0.48+s*0.16*float32(math.Sin(float64(t)*2*math.Pi)))
			}
			pressAt := func(k int) float32 {
				t := float32(k) / 24
				return 0.35 + 0.55*float32(math.Sin(float64(t)*math.Pi))
			}
			eng.Begin(ptAt(0), pressAt(0), true, 0)
			for k := 1; k <= 24; k++ {
				eng.Add(ptAt(k), pressAt(k), 0.1, 0)
			}
			pts, ws = eng.Finish(ptAt(24))
		}
		st := &document.Stroke{Color: col, Width: w, Points: pts, Widths: ws,
			Rainbow: !f.Highlighter && stStyle == ink.Rainbow, Glitter: !f.Highlighter && stStyle == ink.Glitter, Chalk: !f.Highlighter && stStyle == ink.Chalk}
		canvas.DrawStroke(gtx.Ops, st)
		// Its key, crisp and tucked cleanly inside the bottom-right.
		nt := op.Offset(image.Pt(tile.Max.X-gtx.Dp(10), tile.Max.Y-gtx.Dp(12))).Push(gtx.Ops)
		a.rawText(gtx, strconv.Itoa(i+1), numCol, 9)
		nt.Pop()
		if a.favBtns[i].Hovered() {
			kind := "Highlighter"
			if !f.Highlighter {
				kind = ink.StyleNames[min(f.Style, len(ink.StyleNames)-1)]
			}
			a.rawTooltip(gtx, fmt.Sprintf("Favourite %d: %s · %.1f pt  (press %d)", i+1, kind, f.Width, i+1), image.Pt(sz/2, sz+gtx.Dp(6)))
		}
		return D{Size: r.Max}
	})
	// The × to remove it, over the top-right corner while hovered.
	if a.favBtns[i].Hovered() || a.favDel[i].Hovered() {
		x := gtx.Dp(14)
		t := op.Offset(image.Pt(sz-x+gtx.Dp(3), -gtx.Dp(3))).Push(gtx.Ops)
		a.favDel[i].Layout(gtx, func(gtx C) D {
			r := image.Rectangle{Max: image.Pt(x, x)}
			paint.FillShape(gtx.Ops, cDanger, clip.Ellipse(r).Op(gtx.Ops))
			arm, th := x/4, max(1, gtx.Dp(1))
			c := x / 2
			for _, k := range []int{1, -1} {
				var p clip.Path
				p.Begin(gtx.Ops)
				p.MoveTo(f32.Pt(float32(c-arm), float32(c-k*arm)))
				p.LineTo(f32.Pt(float32(c+arm), float32(c+k*arm)))
				paint.FillShape(gtx.Ops, cWhite, clip.Stroke{Path: p.End(), Width: float32(th)}.Op())
			}
			return D{Size: r.Max}
		})
		t.Pop()
	}
	return d
}
