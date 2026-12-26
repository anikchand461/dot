package ui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"time"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"dot/internal/canvas"
	"dot/internal/document"
	"dot/internal/ink"
	"dot/internal/settings"
)

// ---- radial tool wheel ----
//
// An on-demand circular tool ring that pops up at the cursor/pen when
// triggered (right-click on the canvas or press T) and disappears as soon
// as a tool is picked, leaving 100% of the page unobstructed.

const radialAnim = 220 * time.Millisecond

type dockRadial struct {
	open       bool
	closing    bool
	from       float32
	sub        bool // show 2nd concentric ring for tool options (colours, nibs, sizes, shapes)
	subClosing bool
	subFrom    float32
	subAt      time.Time
	center     image.Point
	at         time.Time
	orb        widget.Clickable
	orbPos     image.Point
	backdrop   widget.Clickable
	closeBtn   widget.Clickable
	moreBtn     widget.Clickable
	backToWheel widget.Clickable
	sizes       [4]widget.Clickable
	hiSizes     [4]widget.Clickable
	erSizes     [4]widget.Clickable
	fillNone    widget.Clickable
	eraseW      widget.Clickable
	eraseP      widget.Clickable
}

func (a *App) dockStyle() string {
	switch a.cfg.DockStyle {
	case "simple", "liquid", "radial":
		return a.cfg.DockStyle
	}
	if a.cfg.PlainToolbar {
		return "simple"
	}
	return "liquid"
}

func (a *App) setDockStyle(style string) {
	a.cfg.DockStyle = style
	a.cfg.PlainToolbar = style == "simple"
	plainDock = a.cfg.PlainToolbar
	if style != "radial" {
		a.radial.open = false
	}
	settings.Save(a.collectSettings())
}

func (r *dockRadial) mainProgress(now time.Time) (k, alpha float32, active bool) {
	if motionOff {
		if r.open {
			return 1, 1, true
		}
		r.closing = false
		return 0, 0, false
	}
	if !r.open && !r.closing {
		return 0, 0, false
	}
	raw := float32(1)
	if !r.at.IsZero() {
		raw = clamp01(float32(now.Sub(r.at)) / float32(radialAnim))
	}
	if r.open {
		k = r.from + (1-r.from)*springOut(raw)
		alpha = clamp01(r.from + (1-r.from)*easeOut(raw))
		return k, alpha, true
	}
	if raw >= 1 {
		r.closing = false
		return 0, 0, false
	}
	e := easeOut(raw)
	k = r.from * (1 - e)
	return k, clamp01(k), true
}

func (r *dockRadial) subProgress(now time.Time) (k, alpha float32, active bool) {
	if motionOff {
		if r.sub {
			return 1, 1, true
		}
		r.subClosing = false
		return 0, 0, false
	}
	if !r.sub && !r.subClosing {
		return 0, 0, false
	}
	raw := float32(1)
	if !r.subAt.IsZero() {
		raw = clamp01(float32(now.Sub(r.subAt)) / float32(radialAnim))
	}
	if r.sub {
		k = r.subFrom + (1-r.subFrom)*springOut(raw)
		alpha = clamp01(r.subFrom + (1-r.subFrom)*easeOut(raw))
		return k, alpha, true
	}
	if raw >= 1 {
		r.subClosing = false
		return 0, 0, false
	}
	e := easeOut(raw)
	k = r.subFrom * (1 - e)
	return k, clamp01(k), true
}

func (a *App) setRadialSub(on bool, now time.Time) {
	r := &a.radial
	if r.sub == on {
		return
	}
	k, _, _ := r.subProgress(now)
	r.subFrom = clamp01(k)
	r.subAt = now
	r.sub = on
	r.subClosing = !on
}

func (a *App) openRadial(pos image.Point, now time.Time) {
	r := &a.radial
	k, _, _ := r.mainProgress(now)
	r.from = clamp01(k)
	r.open = true
	r.closing = false
	r.center = pos
	r.at = now
}

func (a *App) closeRadial() {
	r := &a.radial
	if !r.open {
		return
	}
	now := time.Now()
	k, _, _ := r.mainProgress(now)
	r.from = clamp01(k)
	r.open = false
	r.closing = !motionOff
	r.at = now
	if r.sub {
		sk, _, _ := r.subProgress(now)
		r.subFrom = clamp01(sk)
		r.sub = false
		r.subClosing = !motionOff
		r.subAt = now
	}
}

var (
	radialWidths   = [4]float32{0.5, 1.5, 3.0, 6.0}
	radialHiWidths = [4]float32{10, 18, 28, 40}
	radialErRadii  = [4]float32{5, 10, 18, 28}
)

func (a *App) radialClicks(gtx C) {
	r := &a.radial
	if r.backToWheel.Clicked(gtx) {
		a.showStyle = false
		pos := r.orbPos
		if pos == (image.Point{}) {
			pos = a.pointerAt
		}
		a.openRadial(pos, gtx.Now)
		a.setRadialSub(true, gtx.Now)
		return
	}
	if r.orb.Clicked(gtx) {
		if r.open {
			a.closeRadial()
		} else {
			pos := r.orbPos
			if pos == (image.Point{}) {
				pos = a.pointerAt
			}
			a.openRadial(pos, gtx.Now)
		}
	}
	if !r.open {
		return
	}
	if r.backdrop.Clicked(gtx) || r.closeBtn.Clicked(gtx) {
		a.closeRadial()
		return
	}
	if r.moreBtn.Clicked(gtx) {
		a.closeRadial()
		a.showStyle = true
		return
	}
	for i, w := range radialWidths {
		if r.sizes[i].Clicked(gtx) {
			a.cv.PenWidth = w
			a.notifyRaw(fmt.Sprintf("%.1f pt", w))
			a.closeRadial()
			return
		}
	}
	for i, w := range radialHiWidths {
		if r.hiSizes[i].Clicked(gtx) {
			a.cv.HighlighterWidth = w
			a.notifyRaw(fmt.Sprintf("%.0f pt", w))
			a.closeRadial()
			return
		}
	}
	for i, rad := range radialErRadii {
		if r.erSizes[i].Clicked(gtx) {
			a.cv.EraserRadius = rad
			a.notifyRaw(fmt.Sprintf("Eraser %.0f pt", rad*2))
			a.closeRadial()
			return
		}
	}
	if r.fillNone.Clicked(gtx) {
		a.cv.FillColor = color.NRGBA{}
		a.notify("Fill: None")
		a.closeRadial()
		return
	}
	if r.eraseW.Clicked(gtx) {
		a.cv.EraserMode = canvas.EraseStroke
		a.cv.SetTool(canvas.Eraser)
		a.notify("Eraser: Whole strokes")
		a.closeRadial()
		return
	}
	if r.eraseP.Clicked(gtx) {
		a.cv.EraserMode = canvas.ErasePartial
		a.cv.SetTool(canvas.Eraser)
		a.notify("Eraser: Only what it touches")
		a.closeRadial()
		return
	}
	pal := penPalette
	if a.cv.Tool == canvas.Highlighter {
		pal = hiPalette
	}
	for i, c := range pal[:min(8, len(pal))] {
		if a.colors[i].Clicked(gtx) {
			switch a.cv.Tool {
			case canvas.Highlighter:
				a.cv.HighlighterColor = c
			case canvas.Fill:
				a.cv.FillColor = c
			default:
				a.cv.PenColor = c
			}
			a.closeRadial()
			return
		}
	}
	for _, st := range ink.StyleOrder {
		if a.penStyles[st].Clicked(gtx) {
			a.cv.SetTool(canvas.Pen)
			a.cv.PenStyle = st
			a.notifyRaw(ink.StyleNames[st] + " pen")
			a.closeRadial()
			return
		}
	}
	for i, k := range ink.Gallery {
		if a.shapeKinds[i].Clicked(gtx) {
			a.cv.SetTool(canvas.Shape)
			a.cv.ShapeKind = k
			a.notifyRaw("Shape: " + ink.ShapeNames[k])
			a.closeRadial()
			return
		}
	}
}

// radialOrb draws the compact floating orb when the radial wheel is closed.
func (a *App) radialOrb(gtx C) D {
	sz := gtx.Dp(40)
	return a.orbWith(gtx, &a.radial.orb, sz, "Radial tools (R)")
}

// radialDock draws the circular tool wheel centered around a.radial.center,
// clamped inside the window, with smooth open/close and 2nd-ring transitions.
func (a *App) radialDock(gtx C) {
	r := &a.radial
	k, alpha, active := r.mainProgress(gtx.Now)
	if !active {
		return
	}

	items := a.dockShown()
	// Include the Style (colour & width) button in the ring too.
	items = append(items, dockItem{
		id: "style", name: "Colour & width", click: &a.styleBtn, g: gPalPalette,
		tip: "Colour & width", active: a.showStyle,
	})
	if len(items) == 0 {
		return
	}

	if !motionOff && (r.at != (time.Time{}) && float32(gtx.Now.Sub(r.at)) < float32(radialAnim) ||
		r.subAt != (time.Time{}) && float32(gtx.Now.Sub(r.subAt)) < float32(radialAnim)) {
		gtx.Execute(op.InvalidateCmd{})
	}

	subK, subAlpha, subActive := r.subProgress(gtx.Now)

	size := gtx.Constraints.Max
	btnSize := gtx.Dp(44)
	radius := float64(gtx.Dp(104)) * float64(k)
	outerR := radius + float64(gtx.Dp(72))*float64(subK)
	padRadius := radius + float64(gtx.Dp(72))*float64(clamp01(subK))
	pad := gtx.Dp(16) + btnSize/2 + int(padRadius)

	cx, cy := r.center.X, r.center.Y
	if cx <= 0 && cy <= 0 {
		cx, cy = size.X/2, size.Y/2
	}
	cx = clampInt(cx, pad, max(pad, size.X-pad))
	cy = clampInt(cy, pad, max(pad, size.Y-pad))

	// Click-away backdrop (only while open, not while fading out).
	if r.open {
		r.backdrop.Layout(gtx, func(gtx C) D {
			return D{Size: size}
		})
	}

	opFade := paint.PushOpacity(gtx.Ops, alpha)
	defer opFade.Pop()

	// Subtle translucent ring connecting the tool buttons.
	drawRingTrack := func(rad float64, width int, ringAlpha uint8) {
		rr := int(rad)
		if rr <= btnSize/2 {
			return
		}
		ringRect := image.Rect(cx-rr, cy-rr, cx+rr, cy+rr)
		ringCol := cSurface
		ringCol.A = ringAlpha
		paint.FillShape(gtx.Ops, ringCol, clip.Stroke{
			Path:  clip.Ellipse(ringRect).Path(gtx.Ops),
			Width: float32(width),
		}.Op())
		borderCol := cBorder
		borderCol.A = uint8(float32(140) * float32(ringAlpha) / 215.0)
		paint.FillShape(gtx.Ops, borderCol, clip.Stroke{
			Path:  clip.Ellipse(ringRect).Path(gtx.Ops),
			Width: 1,
		}.Op())
	}
	if subActive && subAlpha > 0 {
		drawRingTrack(outerR, btnSize+gtx.Dp(6), uint8(190*subAlpha))
	}
	drawRingTrack(radius, btnSize+gtx.Dp(8), 215)

	// Center hub: shows hovered tool name (or current tool) and closes on click.
	hubR := max(1, int(float32(gtx.Dp(34))*clamp01(0.4+0.6*k)))
	hubRect := image.Rect(cx-hubR, cy-hubR, cx+hubR, cy+hubR)
	hubOff := op.Offset(hubRect.Min).Push(gtx.Ops)
	r.closeBtn.Layout(gtx, func(gtx C) D {
		sz := image.Pt(hubR*2, hubR*2)
		paint.FillShape(gtx.Ops, cSurface, clip.Ellipse{Max: sz}.Op(gtx.Ops))
		paint.FillShape(gtx.Ops, cBorder, clip.Stroke{Path: clip.Ellipse{Max: sz}.Path(gtx.Ops), Width: 1}.Op())
		isz := max(1, int(float32(gtx.Dp(20))*clamp01(k)))
		ioff := op.Offset(image.Pt((sz.X-isz)/2, (sz.Y-isz)/2)).Push(gtx.Ops)
		a.toolGlyph()(gtx, isz, cAccent)
		ioff.Pop()
		return D{Size: sz}
	})
	hubOff.Pop()

	// Tool buttons arranged evenly around the inner circle (starting from top).
	n := len(items)
	hoveredLabel := ""
	for i, it := range items {
		angle := -math.Pi/2 + 2*math.Pi*float64(i)/float64(n)
		bx := cx + int(math.Round(radius*math.Cos(angle))) - btnSize/2
		by := cy + int(math.Round(radius*math.Sin(angle))) - btnSize/2
		off := op.Offset(image.Pt(bx, by)).Push(gtx.Ops)
		g := gtx
		g.Constraints = layout.Exact(image.Pt(btnSize, btnSize))
		a.radialBtn(g, it, btnSize)
		if it.click.Hovered() {
			hoveredLabel = it.name
		}
		off.Pop()
	}

	// 2nd concentric ring: tool options (colours, pen nibs, sizes, shapes)
	// expanding smoothly outward around the inner wheel.
	if subActive && subAlpha > 0 {
		subFade := paint.PushOpacity(gtx.Ops, subAlpha)
		if lbl := a.radialSubRing(gtx, cx, cy, outerR); lbl != "" {
			hoveredLabel = lbl
		}
		subFade.Pop()
	}

	if r.open && hoveredLabel != "" {
		a.rawTooltip(gtx, hoveredLabel, image.Pt(cx, cy+hubR+gtx.Dp(8)))
	}

	_ = f32.Pt
}

type radialNode struct {
	label string
	click *widget.Clickable
	draw  func(gtx C, sz int)
}

func (a *App) radialSubRing(gtx C, cx, cy int, rad float64) string {
	cv := a.cv
	var nodes []radialNode

	addColorsAndSizes := func() {
		cur := cv.PenColor
		cur.A = 0xff
		for i, c := range penPalette[:min(8, len(penPalette))] {
			i, c := i, c
			cc := c
			cc.A = 0xff
			nodes = append(nodes, radialNode{
				label: "Colour",
				click: &a.colors[i],
				draw: func(gtx C, sz int) {
					a.radialCircleBtn(gtx, &a.colors[i], sz, cc == cur, func(gtx C, sz int, _ color.NRGBA) {
						m := sz / 5
						r := image.Rect(m, m, sz-m, sz-m)
						paint.FillShape(gtx.Ops, c, clip.Ellipse(r).Op(gtx.Ops))
					})
				},
			})
		}
		for i, w := range radialWidths {
			i, w := i, w
			active := math.Abs(float64(cv.PenWidth-w)) < 0.25
			nodes = append(nodes, radialNode{
				label: fmt.Sprintf("%.1f pt", w),
				click: &a.radial.sizes[i],
				draw: func(gtx C, sz int) {
					a.radialCircleBtn(gtx, &a.radial.sizes[i], sz, active, func(gtx C, sz int, fg color.NRGBA) {
						dotR := max(2, min(sz/3, int(float32(sz)*0.12+w*1.6)))
						c := sz / 2
						paint.FillShape(gtx.Ops, fg, clip.Ellipse(image.Rect(c-dotR, c-dotR, c+dotR, c+dotR)).Op(gtx.Ops))
					})
				},
			})
		}
	}

	switch cv.Tool {
	case canvas.Eraser:
		nodes = append(nodes,
			radialNode{
				label: "Whole strokes",
				click: &a.radial.eraseW,
				draw: func(gtx C, sz int) {
					a.radialCircleBtn(gtx, &a.radial.eraseW, sz, cv.EraserMode == canvas.EraseStroke, gEraser)
				},
			},
			radialNode{
				label: "Only what it touches",
				click: &a.radial.eraseP,
				draw: func(gtx C, sz int) {
					a.radialCircleBtn(gtx, &a.radial.eraseP, sz, cv.EraserMode == canvas.ErasePartial, gPalBrush)
				},
			},
		)
		for i, rad := range radialErRadii {
			i, rad := i, rad
			active := math.Abs(float64(cv.EraserRadius-rad)) < 2
			nodes = append(nodes, radialNode{
				label: fmt.Sprintf("%.0f pt", rad*2),
				click: &a.radial.erSizes[i],
				draw: func(gtx C, sz int) {
					a.radialCircleBtn(gtx, &a.radial.erSizes[i], sz, active, func(gtx C, sz int, fg color.NRGBA) {
						dotR := max(3, min(sz/3, int(float32(sz)*0.12+rad*0.45)))
						c := sz / 2
						paint.FillShape(gtx.Ops, fg, clip.Ellipse(image.Rect(c-dotR, c-dotR, c+dotR, c+dotR)).Op(gtx.Ops))
					})
				},
			})
		}
	case canvas.Highlighter:
		cur := cv.HighlighterColor
		cur.A = 0xff
		for i, c := range hiPalette[:min(8, len(hiPalette))] {
			i, c := i, c
			cc := c
			cc.A = 0xff
			nodes = append(nodes, radialNode{
				label: "Highlighter colour",
				click: &a.colors[i],
				draw: func(gtx C, sz int) {
					a.radialCircleBtn(gtx, &a.colors[i], sz, cc == cur, func(gtx C, sz int, _ color.NRGBA) {
						m := sz / 5
						paint.FillShape(gtx.Ops, c, clip.Ellipse(image.Rect(m, m, sz-m, sz-m)).Op(gtx.Ops))
					})
				},
			})
		}
		for i, w := range radialHiWidths {
			i, w := i, w
			active := math.Abs(float64(cv.HighlighterWidth-w)) < 2
			nodes = append(nodes, radialNode{
				label: fmt.Sprintf("%.0f pt", w),
				click: &a.radial.hiSizes[i],
				draw: func(gtx C, sz int) {
					a.radialCircleBtn(gtx, &a.radial.hiSizes[i], sz, active, func(gtx C, sz int, fg color.NRGBA) {
						dotR := max(3, min(sz/3, int(float32(sz)*0.12+w*0.28)))
						c := sz / 2
						paint.FillShape(gtx.Ops, fg, clip.Ellipse(image.Rect(c-dotR, c-dotR, c+dotR, c+dotR)).Op(gtx.Ops))
					})
				},
			})
		}
	case canvas.Fill:
		nodes = append(nodes, radialNode{
			label: "No fill (None)",
			click: &a.radial.fillNone,
			draw: func(gtx C, sz int) {
				a.radialCircleBtn(gtx, &a.radial.fillNone, sz, cv.FillColor.A == 0, iconGlyph(icons.ContentClear))
			},
		})
		cur := cv.FillColor
		cur.A = 0xff
		for i, c := range penPalette[:min(8, len(penPalette))] {
			i, c := i, c
			cc := c
			cc.A = 0xff
			nodes = append(nodes, radialNode{
				label: "Fill colour",
				click: &a.colors[i],
				draw: func(gtx C, sz int) {
					a.radialCircleBtn(gtx, &a.colors[i], sz, cv.FillColor.A > 0 && cc == cur, func(gtx C, sz int, _ color.NRGBA) {
						m := sz / 5
						paint.FillShape(gtx.Ops, c, clip.Ellipse(image.Rect(m, m, sz-m, sz-m)).Op(gtx.Ops))
					})
				},
			})
		}
	case canvas.Text:
		_, bold, italic, _, _ := cv.TextStyle()
		nodes = append(nodes,
			radialNode{
				label: "Bold",
				click: &a.boldBtn,
				draw: func(gtx C, sz int) {
					a.radialCircleBtn(gtx, &a.boldBtn, sz, bold, iconGlyph(icons.EditorFormatBold))
				},
			},
			radialNode{
				label: "Italic",
				click: &a.italicBtn,
				draw: func(gtx C, sz int) {
					a.radialCircleBtn(gtx, &a.italicBtn, sz, italic, iconGlyph(icons.EditorFormatItalic))
				},
			},
		)
		addColorsAndSizes()
	case canvas.Shape:
		for i, k := range ink.Gallery {
			i, k := i, k
			nodes = append(nodes, radialNode{
				label: ink.ShapeNames[k],
				click: &a.shapeKinds[i],
				draw: func(gtx C, sz int) {
					a.radialCircleBtn(gtx, &a.shapeKinds[i], sz, cv.ShapeKind == k, func(gtx C, isz int, fg color.NRGBA) {
						drawShapeGlyph(gtx, k, isz, fg)
					})
				},
			})
		}
		addColorsAndSizes()
	case canvas.Pen:
		for _, st := range ink.StyleOrder {
			st := st
			nodes = append(nodes, radialNode{
				label: ink.StyleNames[st],
				click: &a.penStyles[st],
				draw: func(gtx C, sz int) {
					a.radialCircleBtn(gtx, &a.penStyles[st], sz, cv.PenStyle == st, func(gtx C, isz int, fg color.NRGBA) {
						drawTip(gtx, st, isz, fg)
					})
				},
			})
		}
		addColorsAndSizes()
	default:
		addColorsAndSizes()
	}

	nodes = append(nodes, radialNode{
		label: "More options…",
		click: &a.radial.moreBtn,
		draw: func(gtx C, sz int) {
			a.radialCircleBtn(gtx, &a.radial.moreBtn, sz, false, iconGlyph(icons.NavigationMoreHoriz))
		},
	})

	btnSize := gtx.Dp(38)
	n := len(nodes)
	hovered := ""
	for i, nd := range nodes {
		angle := -math.Pi/2 + 2*math.Pi*float64(i)/float64(n)
		bx := cx + int(math.Round(rad*math.Cos(angle))) - btnSize/2
		by := cy + int(math.Round(rad*math.Sin(angle))) - btnSize/2
		off := op.Offset(image.Pt(bx, by)).Push(gtx.Ops)
		g := gtx
		g.Constraints = layout.Exact(image.Pt(btnSize, btnSize))
		nd.draw(g, btnSize)
		if nd.click != nil && nd.click.Hovered() {
			hovered = nd.label
		}
		off.Pop()
	}
	return hovered
}

func (a *App) radialCircleBtn(gtx C, c *widget.Clickable, sz int, active bool, g glyph) D {
	return c.Layout(gtx, func(gtx C) D {
		pt := image.Pt(sz, sz)
		bg, fg, border := cSurface, cText, cBorder
		if active {
			bg, fg = cAccent, cWhite
		} else if c.Hovered() {
			border, fg = cAccent, cAccent
		}
		paint.FillShape(gtx.Ops, bg, clip.Ellipse{Max: pt}.Op(gtx.Ops))
		if !active {
			paint.FillShape(gtx.Ops, border, clip.Stroke{Path: clip.Ellipse{Max: pt}.Path(gtx.Ops), Width: 1}.Op())
		}
		isz := sz * 8 / 15
		off := op.Offset(image.Pt((sz-isz)/2, (sz-isz)/2)).Push(gtx.Ops)
		g(gtx, isz, fg)
		off.Pop()
		return D{Size: pt}
	})
}

func drawShapeGlyph(gtx C, k ink.Shape, sz int, fg color.NRGBA) {
	m := float32(max(2, sz/6))
	st := &document.Stroke{
		Color:  fg,
		Width:  float32(gtx.Dp(1.5)),
		Points: ink.Build(k, f32.Pt(m, m), f32.Pt(float32(sz)-m, float32(sz)-m)),
	}
	canvas.DrawStroke(gtx.Ops, st)
}

func (a *App) radialBtn(gtx C, it dockItem, sz int) D {
	return it.click.Layout(gtx, func(gtx C) D {
		pt := image.Pt(sz, sz)
		bg := cSurface
		fg := cText
		border := cBorder
		if it.active {
			bg = cAccent
			fg = cWhite
		} else if it.click.Hovered() {
			border = cAccent
			fg = cAccent
		}
		paint.FillShape(gtx.Ops, bg, clip.Ellipse{Max: pt}.Op(gtx.Ops))
		if !it.active {
			paint.FillShape(gtx.Ops, border, clip.Stroke{Path: clip.Ellipse{Max: pt}.Path(gtx.Ops), Width: 1}.Op())
		}
		isz := sz * 8 / 15
		off := op.Offset(image.Pt((sz-isz)/2, (sz-isz)/2)).Push(gtx.Ops)
		it.g(gtx, isz, fg)
		off.Pop()
		return D{Size: pt}
	})
}

