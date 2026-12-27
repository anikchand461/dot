package ui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"time"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"dot/internal/canvas"
	"dot/internal/document"
)

func (a *App) pageGridClicks(gtx C) {
	g := &a.pageGrid
	if !g.on {
		return
	}
	g.now = gtx.Now
	if g.closeBtn.Clicked(gtx) {
		a.closePageGrid()
	}
	if g.addBtn.Clicked(gtx) {
		a.addGridPage()
	}
	if g.selectBtn.Clicked(gtx) {
		if len(g.sel) == len(a.doc.Pages) {
			a.gridClearSelection()
		} else {
			a.gridSelectAll()
		}
	}
	if g.zoomOutBtn.Clicked(gtx) {
		a.gridAdjustDensity(-1)
	}
	if g.zoomInBtn.Clicked(gtx) {
		a.gridAdjustDensity(1)
	}
	if g.rotLeftBtn.Clicked(gtx) {
		a.rotateGridPages(-90)
	}
	if g.rotRightBtn.Clicked(gtx) {
		a.rotateGridPages(90)
	}
	if g.dupBtn.Clicked(gtx) {
		a.duplicateGridPages()
	}
	if g.delBtn.Clicked(gtx) {
		a.deleteGridPages()
	}
	if g.extDottBtn.Clicked(gtx) {
		a.extractGridPages(false)
	}
	if g.extPDFBtn.Clicked(gtx) {
		a.extractGridPages(true)
	}
	if g.openBtn.Clicked(gtx) {
		idx, _ := a.selectedGridPages()
		if len(idx) > 0 {
			a.cv.ScrollToPage(idx[0])
			a.closePageGrid()
		}
	}
}

func (a *App) addGridPage() {
	g := &a.pageGrid
	indices, _ := a.selectedGridPages()
	at := a.cv.Current() + 1
	if len(indices) > 0 {
		at = indices[len(indices)-1] + 1
	}
	at = clampInt(at, 0, len(a.doc.Pages))
	ref := a.doc.Pages[max(0, at-1)]
	p := document.NewPage(ref.Width, ref.Height, ref.Background.StyleOr(document.StylePlain), ref.Background.Color)
	if ref.Infinite {
		p.Width, p.Height, p.Infinite = document.InfiniteSize, document.InfiniteSize, true
	}
	copyPreset(p, ref)
	a.hist.Do(a.doc, &document.InsertPage{Index: at, Page: p})
	if g.sel == nil {
		g.sel = map[*document.Page]bool{}
	}
	clear(g.sel)
	g.sel[p] = true
	g.anchor = p
	a.notifyRaw(fmt.Sprintf("Page %d added", at+1))
}

func (a *App) pageGridView(gtx C) {
	a.pageGridClicks(gtx)
	if !a.pageGrid.on {
		if _, had := a.popFX[&a.pageGrid]; had {
			delete(a.popFX, &a.pageGrid)
			gtx.Execute(op.InvalidateCmd{})
		}
		return
	}
	a.pop(gtx, &a.pageGrid, popOpen(&a.pageGrid.on), popDialog(gtx), a.pageGridBody)
}

func (a *App) pageGridBody(gtx C) {
	g := &a.pageGrid
	a.pruneGridSelection()
	full := gtx.Constraints.Max
	paint.Fill(gtx.Ops, canvas.DeskColor)
	block(gtx, image.Rectangle{Max: full}, 0)

	layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(a.pageGridHeader),
		layout.Flexed(1, a.pageGridContent),
	)

	// Floating bottom action pill when one or more pages are selected.
	a.pop(gtx, "pagegrid-bar", func() bool { return g.on && len(g.sel) > 0 }, popSlide(gtx, 0, 22), func(gtx C) {
		at(gtx, layout.S, layout.Inset{Bottom: 16, Left: 12, Right: 12}, a.pageGridActionBar)
	})
}

func (a *App) pageGridHeader(gtx C) D {
	g := &a.pageGrid
	n := len(a.doc.Pages)
	selCount := len(g.sel)
	selectLabel := "Select all"
	allSelected := selCount == n && n > 0
	if allSelected {
		selectLabel = "Clear"
	}
	m := op.Record(gtx.Ops)
	dims := layout.Inset{Top: 10, Bottom: 10, Left: 16, Right: 16}.Layout(gtx, func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				l := material.Body1(a.th, trText("Page Grid"))
				l.Font.Weight, l.Color, l.TextSize = font.SemiBold, cText, unit.Sp(16)
				return l.Layout(gtx)
			}),
			layout.Flexed(1, func(gtx C) D {
				return layout.Inset{Left: 12, Right: 12}.Layout(gtx, func(gtx C) D {
					if selCount > 0 {
						msg := fmt.Sprintf("%d of %d selected", selCount, n)
						l := material.Body2(a.th, msg)
						l.Color, l.TextSize, l.MaxLines = cAccent, unit.Sp(13), 1
						return l.Layout(gtx)
					}
					msg := fmt.Sprintf("%d %s", n, plural(n, "page"))
					if gtx.Constraints.Max.X > gtx.Dp(420) {
						msg += " · Click to select · Drag to reorder · Double-click to open"
					}
					l := material.Body2(a.th, msg)
					l.Color, l.TextSize, l.MaxLines = cMuted, unit.Sp(12.5), 1
					return l.Layout(gtx)
				})
			}),
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Top: 6, Right: 4}.Layout(gtx, func(gtx C) D {
					return a.rawChip(gtx, &g.selectBtn, selectLabel, allSelected)
				})
			}),
			layout.Rigid(func(gtx C) D {
				return a.iconBtn(gtx, &g.zoomOutBtn, gMinus, false, "More pages on screen")
			}),
			layout.Rigid(func(gtx C) D {
				return a.iconBtn(gtx, &g.zoomInBtn, gZoomIn, false, "Larger thumbnails")
			}),
			layout.Rigid(vsep),
			layout.Rigid(func(gtx C) D {
				return a.iconBtn(gtx, &g.addBtn, gAdd, false, "Add page")
			}),
			layout.Rigid(func(gtx C) D {
				return a.iconBtn(gtx, &g.closeBtn, gClose, false, "Close  Esc")
			}),
		)
	})
	call := m.Stop()
	paint.FillShape(gtx.Ops, cSurface, clip.Rect{Max: dims.Size}.Op())
	paint.FillShape(gtx.Ops, cBorder, clip.Rect{Min: image.Pt(0, dims.Size.Y-1), Max: dims.Size}.Op())
	call.Add(gtx.Ops)
	return dims
}

func (a *App) pageGridContent(gtx C) D {
	g := &a.pageGrid
	g.now = gtx.Now
	n := len(a.doc.Pages)
	geo := a.computeGridGeo(gtx, n)
	g.lastGeo = geo

	// Ensure target page is visible (centered on initial open, minimal scroll on arrow keys).
	if g.scrollTo >= 0 && g.scrollTo < n && geo.stepY > 0 {
		targetRow := g.scrollTo / geo.cols
		rowTop := targetRow * geo.stepY
		rowBot := rowTop + geo.cellH
		viewH := max(geo.cellH, geo.viewSize.Y-geo.padY-gtx.Dp(84))
		maxScroll := max(0, geo.rows*geo.stepY+geo.padY+gtx.Dp(84)-geo.viewSize.Y)
		targetY := geo.scrollY
		if rowTop < geo.scrollY || rowBot > geo.scrollY+viewH {
			if rowTop < geo.scrollY {
				targetY = rowTop
			} else {
				targetY = rowBot - viewH
			}
			// On initial jump far down, center the row nicely.
			if abs(float32(targetY-geo.scrollY)) > float32(viewH) {
				targetY = max(0, rowTop-(geo.viewSize.Y-geo.cellH)/2)
			}
		}
		targetY = clampInt(targetY, 0, maxScroll)
		g.list.Position = layout.Position{First: targetY / geo.stepY, Offset: targetY % geo.stepY}
		geo.scrollY = targetY
		g.scrollTo = -1
		g.lastGeo = geo
	}

	a.gridAreaEvents(gtx, geo)

	selFlags := make([]bool, n)
	for i, p := range a.doc.Pages {
		selFlags[i] = g.sel[p]
	}
	var slots []int
	var movingCount int
	if g.moving && g.from >= 0 && g.to >= 0 {
		slots, _, movingCount = gridReorderPlan(n, g.from, g.to, selFlags)
	}

	var visible []*document.Page
	curPage := clampInt(a.cv.Current(), 0, max(0, n-1))

	if g.known == nil {
		g.known = map[*document.Page]bool{}
	}

	list := material.List(a.th, &g.list)
	list.AnchorStrategy = material.Overlay
	dims := layout.Inset{Top: unit.Dp(12)}.Layout(gtx, func(gtx C) D {
		return list.Layout(gtx, geo.rows+1, func(gtx C, row int) D {
			if row == geo.rows {
				return D{Size: image.Pt(gtx.Constraints.Max.X, gtx.Dp(84))}
			}
			for col := 0; col < geo.cols; col++ {
				i := row*geo.cols + col
				if i >= n {
					break
				}
				p := a.doc.Pages[i]
				visible = append(visible, p)
				anim := a.gridAnim(p)
				if !g.known[p] {
					g.known[p] = true
					if !motionOff {
						anim.bornAt = gtx.Now
					}
					anim.lastW, anim.lastH, anim.lastRot = p.Width, p.Height, p.Background.Rotate
				} else if !motionOff && anim.lastSpin != 0 && (anim.lastW != p.Width || anim.lastH != p.Height || anim.lastRot != p.Background.Rotate) {
					// Rotation changed via Undo/Redo: spin back smoothly.
					anim.rotFrom = float32(anim.lastSpin)
					anim.rotAt = gtx.Now
					anim.lastSpin = -anim.lastSpin
					anim.lastW, anim.lastH, anim.lastRot = p.Width, p.Height, p.Background.Rotate
				} else {
					anim.lastW, anim.lastH, anim.lastRot = p.Width, p.Height, p.Background.Rotate
				}
				if g.moving && (i == g.from || (movingCount > 1 && selFlags[i])) {
					continue
				}
				dest := i
				if g.moving && i < len(slots) {
					dest = slots[i]
				}
				natural := f32.Pt(float32(geo.padX+col*geo.stepX), float32(geo.padY+row*geo.stepY))
				target := f32.Pt(float32(geo.padX+(dest%geo.cols)*geo.stepX), float32(geo.padY+(dest/geo.cols)*geo.stepY))
				dx, dy := a.gridPageShift(gtx, p, target)
				ox := int(math.Round(float64(target.X-natural.X))) + dx
				oy := int(math.Round(float64(target.Y-natural.Y))) + dy
				t := op.Offset(image.Pt(geo.padX+col*geo.stepX+ox, oy)).Push(gtx.Ops)
				a.drawGridCell(gtx, i, p, geo, i == curPage, false, 1)
				t.Pop()
			}
			return D{Size: image.Pt(gtx.Constraints.Max.X, geo.stepY)}
		})
	})

	a.cv.SyncThumbPDFs(visible)
	a.cv.EvictThumbRasters()
	a.drawGridGhosts(gtx, geo)

	// Register the viewport-wide pointer area with PassOp so list scrolling
	// works normally while drags and clicks are tracked in stable coordinates.
	pass := pointer.PassOp{}.Push(gtx.Ops)
	area := clip.Rect{Max: geo.viewSize}.Push(gtx.Ops)
	event.Op(gtx.Ops, &g.areaTag)
	area.Pop()
	pass.Pop()

	// Draw the lifted page (or multi-page stack) on top following the pointer.
	if g.moving && g.from >= 0 && g.from < n {
		pos := g.dragPos.Sub(g.grabOffset)
		p := a.doc.Pages[g.from]
		lift := op.Record(gtx.Ops)
		t := op.Offset(image.Pt(int(pos.X), int(pos.Y))).Push(gtx.Ops)
		mid := f32.Pt(float32(geo.cellW)/2, float32(geo.cellH)/2)
		s := op.Affine(f32.AffineId().Scale(mid, f32.Pt(1.04, 1.04))).Push(gtx.Ops)
		if movingCount > 1 {
			// Subtle stacked-card silhouette underneath.
			st := op.Offset(image.Pt(gtx.Dp(6), gtx.Dp(6))).Push(gtx.Ops)
			stackR := image.Rectangle{Max: image.Pt(geo.cellW, geo.thumbH)}
			paint.FillShape(gtx.Ops, cSurface2, clip.UniformRRect(stackR, gtx.Dp(8)).Op(gtx.Ops))
			paint.FillShape(gtx.Ops, cBorder, clip.Stroke{Path: clip.UniformRRect(stackR, gtx.Dp(8)).Path(gtx.Ops), Width: 1}.Op())
			st.Pop()
		}
		softShadow(gtx, image.Rectangle{Max: image.Pt(geo.cellW, geo.thumbH)}, gtx.Dp(10))
		a.drawGridCell(gtx, g.from, p, geo, g.from == curPage, true, movingCount)
		s.Pop()
		t.Pop()
		op.Defer(gtx.Ops, lift.Stop())
		gtx.Execute(op.InvalidateCmd{})
	}
	return dims
}

func (a *App) gridPageShift(gtx C, p *document.Page, target f32.Point) (dx, dy int) {
	anim := a.gridAnim(p)
	if motionOff || !anim.placed || gtx.Now.Sub(anim.posAt) > 500*time.Millisecond {
		anim.pos, anim.posAt, anim.placed = target, gtx.Now, true
		return 0, 0
	}
	dt := float64(max(0, min(gtx.Now.Sub(anim.posAt), maxStep)))
	anim.posAt = gtx.Now
	k := float32(1 - math.Exp(-dt/float64(75*time.Millisecond)))
	anim.pos = anim.pos.Add(target.Sub(anim.pos).Mul(k))
	d := anim.pos.Sub(target)
	if abs(d.X) < 0.5 && abs(d.Y) < 0.5 {
		anim.pos = target
		return 0, 0
	}
	gtx.Execute(op.InvalidateCmd{})
	return int(math.Round(float64(d.X))), int(math.Round(float64(d.Y)))
}

func (a *App) drawGridGhosts(gtx C, geo gridGeo) {
	g := &a.pageGrid
	if len(g.dying) == 0 {
		return
	}
	if motionOff {
		g.dying = nil
		return
	}
	defer clip.Rect{Max: geo.viewSize}.Push(gtx.Ops).Pop()
	keep := g.dying[:0]
	for _, gh := range g.dying {
		el := gtx.Now.Sub(gh.at)
		if el >= gridDeleteFor {
			continue
		}
		keep = append(keep, gh)
		prog := max(0, min(1, float32(el)/float32(gridDeleteFor)))
		e := smooth(prog)
		x := gh.pos.X
		y := gh.pos.Y - float32(geo.scrollY) + float32(gtx.Dp(18))*e
		if y+float32(geo.cellH) < 0 || y > float32(geo.viewSize.Y) {
			continue
		}
		sc := 1 - 0.28*e
		tilt := float32(0.065) * e
		if gh.seed%2 == 0 {
			tilt = -tilt
		}
		mid := f32.Pt(float32(geo.cellW)/2, float32(geo.thumbH)/2)
		opac := paint.PushOpacity(gtx.Ops, 1-e)
		t := op.Offset(image.Pt(int(x), int(y))).Push(gtx.Ops)
		tr := op.Affine(f32.AffineId().Scale(mid, f32.Pt(sc, sc)).Rotate(mid, tilt)).Push(gtx.Ops)
		a.drawGridCell(gtx, gh.num-1, gh.page, geo, false, true, 1)
		wellR := image.Rectangle{Max: image.Pt(geo.cellW, geo.thumbH)}
		paint.FillShape(gtx.Ops, withAlpha(danger, uint8((1-e)*0x70)), clip.Stroke{Path: clip.UniformRRect(wellR, gtx.Dp(8)).Path(gtx.Ops), Width: float32(gtx.Dp(2))}.Op())
		tr.Pop()
		t.Pop()
		opac.Pop()
	}
	g.dying = keep
	if len(g.dying) > 0 {
		gtx.Execute(op.InvalidateCmd{})
	}
}

func (a *App) drawGridCell(gtx C, i int, p *document.Page, geo gridGeo, current, lifted bool, stackCount int) {
	g := &a.pageGrid
	selected := g.sel[p]
	hovered := !lifted && !g.moving && g.hoverIdx == i
	anim := a.gridAnim(p)

	// Pop-in animation for newly added/duplicated/restored pages.
	if !lifted && !motionOff && !anim.bornAt.IsZero() {
		if el := gtx.Now.Sub(anim.bornAt); el < gridBornFor {
			k := smooth(max(0, min(1, float32(el)/float32(gridBornFor))))
			sc := 0.80 + 0.20*k
			mid := f32.Pt(float32(geo.cellW)/2, float32(geo.thumbH)/2)
			defer paint.PushOpacity(gtx.Ops, k).Pop()
			defer op.Affine(f32.AffineId().Scale(mid, f32.Pt(sc, sc))).Push(gtx.Ops).Pop()
			gtx.Execute(op.InvalidateCmd{})
		} else {
			anim.bornAt = time.Time{}
		}
	}

	// Ease hover and selection weights smoothly.
	hoverT, selT := float32(0), float32(0)
	if hovered {
		hoverT = 1
	}
	if selected {
		selT = 1
	}
	if motionOff || lifted {
		anim.hoverV, anim.selV, anim.stateAt = hoverT, selT, gtx.Now
	} else {
		if anim.stateAt.IsZero() {
			anim.stateAt = gtx.Now
		}
		dt := max(0, min(gtx.Now.Sub(anim.stateAt), maxStep))
		anim.stateAt = gtx.Now
		step := float32(dt) / float32(gridHoverFor)
		anim.hoverV += max(-step, min(step, hoverT-anim.hoverV))
		anim.selV += max(-step, min(step, selT-anim.selV))
		if anim.hoverV != hoverT || anim.selV != selT {
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	hv, sv := smooth(anim.hoverV), smooth(anim.selV)

	wellR := image.Rectangle{Max: image.Pt(geo.cellW, geo.thumbH)}
	rad := gtx.Dp(8)

	switch {
	case lifted:
		paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x26), clip.UniformRRect(wellR, rad).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, cAccent, clip.Stroke{Path: clip.UniformRRect(wellR, rad).Path(gtx.Ops), Width: float32(gtx.Dp(2))}.Op())
	default:
		baseBG := withAlpha(cSurface, 0x80)
		if current {
			baseBG = withAlpha(cSurface, 0xc0)
		}
		bg := blend(baseBG, cSurface2, hv)
		bg = blend(bg, withAlpha(cAccent, 0x20), sv)
		paint.FillShape(gtx.Ops, bg, clip.UniformRRect(wellR, rad).Op(gtx.Ops))
		if sv > 0 {
			w := float32(gtx.Dp(1)) + float32(gtx.Dp(1))*sv
			paint.FillShape(gtx.Ops, blend(cBorder, cAccent, sv), clip.Stroke{Path: clip.UniformRRect(wellR, rad).Path(gtx.Ops), Width: w}.Op())
		} else if hv > 0 {
			paint.FillShape(gtx.Ops, withAlpha(cBorder, uint8(0xff*hv)), clip.Stroke{Path: clip.UniformRRect(wellR, rad).Path(gtx.Ops), Width: 1}.Op())
		} else if current {
			paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x70), clip.Stroke{Path: clip.UniformRRect(wellR, rad).Path(gtx.Ops), Width: 1}.Op())
		}
	}

	// Fit the page thumbnail inside the well while preserving its aspect ratio.
	pad := gtx.Dp(10)
	availW := float32(max(1, geo.cellW-2*pad))
	availH := float32(max(1, geo.thumbH-2*pad))
	area := document.Rect{Max: f32.Pt(p.Width, p.Height)}
	if p.Infinite {
		area = document.Rect{Min: f32.Pt(p.Width/2-300, p.Height/2-400), Max: f32.Pt(p.Width/2+300, p.Height/2+400)}
		if cb, ok := p.ContentBounds(); ok {
			area = cb.Expand(36)
		}
	}
	aw, ah := max(1, area.Max.X-area.Min.X), max(1, area.Max.Y-area.Min.Y)
	sc := min(availW/aw, availH/ah)
	pw, ph := int(aw*sc+0.5), int(ah*sc+0.5)
	ox := (geo.cellW - pw) / 2
	oy := (geo.thumbH - ph) / 2
	pageR := image.Rect(ox, oy, ox+pw, oy+ph)

	// Smooth 90-degree rotation spin around the well center when rotating pages.
	var rotPop op.TransformStack
	hasRot := false
	if !lifted && !motionOff && !anim.rotAt.IsZero() {
		if el := gtx.Now.Sub(anim.rotAt); el < gridRotFor {
			k := smooth(max(0, min(1, float32(el)/float32(gridRotFor))))
			ang := anim.rotFrom * (1 - k) * math.Pi / 180
			mid := f32.Pt(float32(geo.cellW)/2, float32(geo.thumbH)/2)
			rotPop = op.Affine(f32.AffineId().Rotate(mid, ang)).Push(gtx.Ops)
			hasRot = true
			gtx.Execute(op.InvalidateCmd{})
		} else {
			anim.rotAt = time.Time{}
		}
	}

	softShadow(gtx, pageR, gtx.Dp(4))
	cl := clip.UniformRRect(pageR, gtx.Dp(3)).Push(gtx.Ops)
	tr := op.Affine(f32.AffineId().Offset(area.Min.Mul(-1)).Scale(f32.Point{}, f32.Pt(sc, sc)).Offset(f32.Pt(float32(ox), float32(oy)))).Push(gtx.Ops)
	if img, sz, ok, retry := a.cv.PageThumb(gtx.Now, p, sc); ok {
		k := p.Width / float32(sz.X)
		it := op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(k, k))).Push(gtx.Ops)
		img.Filter = paint.FilterLinear
		img.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		it.Pop()
	} else {
		if gtx.Now.Before(retry) {
			gtx.Execute(op.InvalidateCmd{At: retry})
		}
		a.cv.PageOps(p).Add(gtx.Ops)
	}
	tr.Pop()
	cl.Pop()
	paint.FillShape(gtx.Ops, cBorder, clip.Stroke{Path: clip.UniformRRect(pageR, gtx.Dp(3)).Path(gtx.Ops), Width: 1}.Op())
	if hasRot {
		rotPop.Pop()
	}

	// Top-left selection check circle (shown when selected, hovered, or multi-selecting).
	if !lifted && (sv > 0 || hv > 0 || len(g.sel) > 0) {
		sz := gtx.Dp(22)
		bp := gtx.Dp(7)
		br := image.Rect(bp, bp, bp+sz, bp+sz)
		if sv > 0 {
			// Unselected ring beneath, then animated accent check circle on top.
			if sv < 1 {
				paint.FillShape(gtx.Ops, color.NRGBA{0x12, 0x13, 0x18, 0xb0}, clip.Ellipse(br).Op(gtx.Ops))
				paint.FillShape(gtx.Ops, cMuted, clip.Stroke{Path: clip.Ellipse(br).Path(gtx.Ops), Width: float32(gtx.Dp(1.5))}.Op())
			}
			mid := f32.Pt(float32(bp+sz/2), float32(bp+sz/2))
			popSc := 0.55 + 0.45*sv
			st := op.Affine(f32.AffineId().Scale(mid, f32.Pt(popSc, popSc))).Push(gtx.Ops)
			paint.FillShape(gtx.Ops, withAlpha(cAccent, uint8(0xff*sv)), clip.Ellipse(br).Op(gtx.Ops))
			isz := gtx.Dp(14)
			it := op.Offset(image.Pt(bp+(sz-isz)/2, bp+(sz-isz)/2)).Push(gtx.Ops)
			gCheck(gtx, isz, withAlpha(cWhite, uint8(0xff*sv)))
			it.Pop()
			st.Pop()
		} else {
			alpha := hv
			if len(g.sel) > 0 {
				alpha = 1
			}
			paint.FillShape(gtx.Ops, color.NRGBA{0x12, 0x13, 0x18, uint8(0xb0 * alpha)}, clip.Ellipse(br).Op(gtx.Ops))
			ringCol := cMuted
			if hovered && g.hoverCheck {
				ringCol = cWhite
			}
			paint.FillShape(gtx.Ops, withAlpha(ringCol, uint8(0xff*alpha)), clip.Stroke{Path: clip.Ellipse(br).Path(gtx.Ops), Width: float32(gtx.Dp(1.5))}.Op())
		}
	}

	// Top-right badge: dragged count when moving a multi-selection, else "Current".
	if lifted && stackCount > 1 {
		a.drawGridBadge(gtx, geo.cellW-gtx.Dp(8), gtx.Dp(8), fmt.Sprintf("%d pages", stackCount), cAccent, cWhite)
	} else if current && !lifted {
		a.drawGridBadge(gtx, geo.cellW-gtx.Dp(8), gtx.Dp(8), "Current", color.NRGBA{0x12, 0x13, 0x18, 0xd0}, cWhite)
	}

	// Page number below the thumbnail.
	numCol := cMuted
	if selected {
		numCol = cAccent
	} else if current {
		numCol = cText
	}
	cg := gtx
	cg.Constraints = layout.Constraints{Max: image.Pt(geo.cellW, geo.cellH-geo.thumbH)}
	m := recordWidget(cg, func(gtx C) D {
		l := material.Body2(a.th, strconv.Itoa(i+1))
		l.Color, l.TextSize = numCol, unit.Sp(12.5)
		if selected || current {
			l.Font.Weight = font.SemiBold
		}
		return l.Layout(gtx)
	})
	nt := op.Offset(image.Pt((geo.cellW-m.dims.Size.X)/2, geo.thumbH+gtx.Dp(5))).Push(gtx.Ops)
	m.call.Add(gtx.Ops)
	nt.Pop()
}

func (a *App) drawGridBadge(gtx C, rightX, topY int, label string, bg, fg color.NRGBA) {
	cg := gtx
	cg.Constraints.Min = image.Point{}
	m := recordWidget(cg, func(gtx C) D {
		return layout.Inset{Top: 3, Bottom: 3, Left: 7, Right: 7}.Layout(gtx, func(gtx C) D {
			l := material.Body2(a.th, label)
			l.Color, l.TextSize, l.Font.Weight = fg, unit.Sp(11), font.SemiBold
			return l.Layout(gtx)
		})
	})
	r := image.Rectangle{Max: m.dims.Size}
	t := op.Offset(image.Pt(rightX-m.dims.Size.X, topY)).Push(gtx.Ops)
	paint.FillShape(gtx.Ops, bg, clip.UniformRRect(r, m.dims.Size.Y/2).Op(gtx.Ops))
	m.call.Add(gtx.Ops)
	t.Pop()
}

func (a *App) pageGridActionBar(gtx C) D {
	g := &a.pageGrid
	n := len(g.sel)
	label := fmt.Sprintf("%d selected", n)
	if n == 1 {
		if idx, _ := a.selectedGridPages(); len(idx) == 1 {
			label = fmt.Sprintf("Page %d", idx[0]+1)
		}
	}
	dottLabel := "Extract .dott…"
	pdfLabel := "Extract PDF…"
	if gtx.Constraints.Max.X < gtx.Dp(620) {
		dottLabel = ".dott…"
		pdfLabel = "PDF…"
	}
	return pill(gtx, func(gtx C) D {
		ch := []layout.FlexChild{
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Left: 8, Right: 6}.Layout(gtx, func(gtx C) D {
					l := material.Body2(a.th, label)
					l.Color, l.TextSize, l.Font.Weight = cText, unit.Sp(13), font.SemiBold
					return l.Layout(gtx)
				})
			}),
			layout.Rigid(vsep),
			layout.Rigid(func(gtx C) D { return a.gridBarBtn(gtx, &g.rotLeftBtn, gRotateLeft, "Rotate 90° left") }),
			layout.Rigid(func(gtx C) D { return a.gridBarBtn(gtx, &g.rotRightBtn, gRotateRight, "Rotate 90° right") }),
			layout.Rigid(func(gtx C) D { return a.gridBarBtn(gtx, &g.dupBtn, gCopy, "Duplicate selected") }),
			layout.Rigid(func(gtx C) D { return a.gridBarBtn(gtx, &g.delBtn, gDelete, "Delete selected  Del") }),
			layout.Rigid(vsep),
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Top: 6}.Layout(gtx, func(gtx C) D { return a.rawActionChip(gtx, &g.extDottBtn, dottLabel) })
			}),
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Top: 6}.Layout(gtx, func(gtx C) D { return a.rawActionChip(gtx, &g.extPDFBtn, pdfLabel) })
			}),
		}
		if n == 1 {
			ch = append(ch, layout.Rigid(vsep), layout.Rigid(func(gtx C) D {
				return layout.Inset{Top: 6}.Layout(gtx, func(gtx C) D { return a.actionChip(gtx, &g.openBtn, "Open") })
			}))
		}
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, ch...)
	})
}

// gridBarBtn renders an icon button in the bottom floating action bar with
// its tooltip placed above the button so it never clips at the bottom edge.
func (a *App) gridBarBtn(gtx C, c *widget.Clickable, g glyph, tip string) D {
	d := a.iconBtn(gtx, c, g, false, "")
	if tip != "" && c.Hovered() {
		a.rawTooltip(gtx, tip, image.Pt(d.Size.X/2, -gtx.Dp(32)))
	}
	return d
}

// pageGridKey handles keyboard navigation and shortcuts while Page Grid is open.
func (a *App) pageGridKey(gtx C, e key.Event, act action) bool {
	a.pageGrid.now = gtx.Now
	cmd := e.Modifiers.Contain(key.ModShortcut)
	shift := e.Modifiers.Contain(key.ModShift)

	switch {
	case e.Name == key.NameEscape:
		a.closePageGrid()
		return true
	case cmd && e.Name == "A":
		a.gridSelectAll()
		return true
	case e.Name == key.NameDeleteBackward || e.Name == key.NameDeleteForward:
		a.deleteGridPages()
		return true
	case e.Name == key.NameReturn || e.Name == key.NameEnter:
		if idx, _ := a.selectedGridPages(); len(idx) > 0 {
			a.cv.ScrollToPage(idx[0])
			a.closePageGrid()
		}
		return true
	case cmd && (e.Name == "=" || e.Name == "+"):
		a.gridAdjustDensity(1)
		return true
	case cmd && e.Name == "-":
		a.gridAdjustDensity(-1)
		return true
	case e.Name == key.NameLeftArrow || e.Name == key.NameRightArrow || e.Name == key.NameUpArrow || e.Name == key.NameDownArrow:
		a.moveGridSelection(gtx, e.Name, shift)
		return true
	}

	switch act {
	case actPageGrid, actPages:
		a.closePageGrid()
		return true
	case actAddPage:
		a.addGridPage()
		return true
	case actCopyPage:
		a.duplicateGridPages()
		return true
	case actDelPage:
		a.deleteGridPages()
		return true
	case actUndo:
		a.undo()
		a.pruneGridSelection()
		return true
	case actRedo, actRedoAlt:
		a.redo()
		a.pruneGridSelection()
		return true
	case actSave, actSaveAs, actCloseWindow, actNextWindow, actTheme, actHelp, actPalette, actSettings:
		a.runAction(gtx, act)
		return true
	}
	return true
}

func (a *App) moveGridSelection(gtx C, dir key.Name, extend bool) {
	g := &a.pageGrid
	n := len(a.doc.Pages)
	if n == 0 {
		return
	}
	cur := clampInt(a.cv.Current(), 0, n-1)
	if g.anchor != nil {
		if j := slices.Index(a.doc.Pages, g.anchor); j >= 0 {
			cur = j
		}
	} else if idx, _ := a.selectedGridPages(); len(idx) > 0 {
		cur = idx[len(idx)-1]
	}
	geo := a.computeGridGeo(gtx, n)
	next := cur
	switch dir {
	case key.NameLeftArrow:
		next = max(0, cur-1)
	case key.NameRightArrow:
		next = min(n-1, cur+1)
	case key.NameUpArrow:
		if cur-geo.cols >= 0 {
			next = cur - geo.cols
		}
	case key.NameDownArrow:
		if cur+geo.cols < n {
			next = cur + geo.cols
		}
	}
	p := a.doc.Pages[next]
	if g.sel == nil {
		g.sel = map[*document.Page]bool{}
	}
	if extend {
		g.sel[p] = true
	} else {
		clear(g.sel)
		g.sel[p] = true
	}
	g.anchor = p
	g.scrollTo = next
}
