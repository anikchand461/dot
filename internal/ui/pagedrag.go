package ui

import (
	"errors"
	"fmt"
	"image"
	"math"
	"slices"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/x/explorer"

	"dot/internal/document"
	"dot/internal/export"
	"dot/internal/stats"
)

// Reordering pages by dragging their thumbnails in the Pages panel: the
// page lifts and follows the pointer, the others slide out of its way, and
// letting go moves it there (one undo puts it back). A mouse drags at
// once; a finger holds still a moment first, so a swipe still scrolls.

const pageHoldFor = 350 * time.Millisecond

type pageDrag struct {
	tags     []int // the thumbnails' pointer tags
	h        []int // their heights, as last drawn
	from, to int
	on       bool // a thumbnail is held
	moving   bool // and has been dragged (or held long enough, by touch)
	touch    bool
	id       pointer.ID
	y0, dy   float32
	at       time.Time
}

func (a *App) pageDragEvents(gtx C) {
	d := &a.pageDrag
	n := len(a.doc.Pages)
	if len(d.tags) != n {
		d.tags, d.h, d.on, d.moving = make([]int, n), make([]int, n), false, false
	}
	for i := range d.tags {
		for {
			ev, ok := gtx.Event(pointer.Filter{Target: &d.tags[i], Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel})
			if !ok {
				break
			}
			e, ok := ev.(pointer.Event)
			if !ok {
				continue
			}
			switch e.Kind {
			case pointer.Press:
				if e.Source == pointer.Mouse && !e.Buttons.Contain(pointer.ButtonPrimary) {
					break
				}
				*d = pageDrag{tags: d.tags, h: d.h, from: i, to: i, on: true, touch: e.Source == pointer.Touch, id: e.PointerID, y0: e.Position.Y, at: gtx.Now}
			case pointer.Drag:
				if !d.on || d.from != i {
					break
				}
				d.dy = e.Position.Y - d.y0
				far := abs(d.dy) > float32(gtx.Dp(6))
				if !d.moving && far {
					if d.touch && gtx.Now.Sub(d.at) < pageHoldFor { // a swipe: the list scrolls
						d.on = false
						break
					}
					d.moving = true
					gtx.Execute(pointer.GrabCmd{Tag: &d.tags[i], ID: d.id})
				}
				if d.moving {
					d.to = d.target()
				}
			case pointer.Release:
				if d.on && d.moving && d.from == i && d.to != d.from && d.to < len(a.doc.Pages) {
					a.hist.Do(a.doc, &document.MovePage{From: d.from, To: d.to})
					for j := range d.tags { // everything is in its new place already
						delete(a.slides, &d.tags[j])
					}
				}
				d.on, d.moving = false, false
			case pointer.Cancel:
				d.on, d.moving = false, false
			}
		}
	}
	if d.on && d.touch && !d.moving {
		if gtx.Now.Sub(d.at) >= pageHoldFor { // held still: it lifts
			d.moving = true
			gtx.Execute(pointer.GrabCmd{Tag: &d.tags[d.from], ID: d.id})
		} else {
			gtx.Execute(op.InvalidateCmd{At: d.at.Add(pageHoldFor)})
		}
	}
}

// target is where the held page would go if let go now.
func (d *pageDrag) target() int {
	h := func(j int) float32 {
		if d.h[j] > 0 {
			return float32(d.h[j])
		}
		return float32(d.h[d.from])
	}
	t, acc := d.from, float32(0)
	for d.dy > 0 && t+1 < len(d.h) && d.dy > acc+h(t+1)/2 {
		acc += h(t + 1)
		t++
	}
	for d.dy < 0 && t > 0 && -d.dy > acc+h(t-1)/2 {
		acc += h(t - 1)
		t--
	}
	return t
}

// thumb is page i's thumbnail: in its place, out of the held one's way,
// or (the held one) following the pointer over the rest.
func (a *App) thumb(gtx C, i int) D {
	d := &a.pageDrag
	m := op.Record(gtx.Ops)
	dims := a.thumbBody(gtx, i)
	call := m.Stop()
	if i < len(d.h) {
		d.h[i] = dims.Size.Y
	}
	held := d.on && d.moving && d.from == i
	switch {
	case held:
		// Drawn last, lifted: a touch bigger, with a shadow.
		lift := op.Record(gtx.Ops)
		t := op.Offset(image.Pt(0, int(d.dy))).Push(gtx.Ops)
		mid := f32.Pt(float32(dims.Size.X)/2, float32(dims.Size.Y)/2)
		s := op.Affine(f32.AffineId().Scale(mid, f32.Pt(1.05, 1.05))).Push(gtx.Ops)
		softShadow(gtx, image.Rect(gtx.Dp(16), gtx.Dp(6), dims.Size.X-gtx.Dp(16), dims.Size.Y-gtx.Dp(20)), gtx.Dp(8))
		call.Add(gtx.Ops)
		s.Pop()
		t.Pop()
		op.Defer(gtx.Ops, lift.Stop())
		gtx.Execute(op.InvalidateCmd{})
	default:
		off := 0
		if d.on && d.moving && i < len(d.tags) {
			hf := d.h[d.from]
			switch {
			case d.from < i && i <= d.to:
				off = -hf
			case d.to <= i && i < d.from:
				off = hf
			}
		}
		if i < len(d.tags) {
			off, _ = a.slideTo(gtx, &d.tags[i], off, 0)
		}
		t := op.Offset(image.Pt(0, off)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		t.Pop()
	}
	if i < len(d.tags) { // the thumbnail's place takes the drag (and lets clicks through)
		pass := pointer.PassOp{}.Push(gtx.Ops)
		area := clip.Rect{Max: dims.Size}.Push(gtx.Ops)
		event.Op(gtx.Ops, &d.tags[i])
		area.Pop()
		pass.Pop()
	}
	return dims
}

// ---- full-window page grid: 2D drag-reorder, multi-select, page actions ----

const (
	gridDeleteFor = 320 * time.Millisecond
	gridBornFor   = 220 * time.Millisecond
	gridRotFor    = 240 * time.Millisecond
	gridHoverFor  = 140 * time.Millisecond
)

type gridPageAnim struct {
	pos      f32.Point
	posAt    time.Time
	placed   bool
	bornAt   time.Time
	rotFrom  float32
	rotAt    time.Time
	lastSpin int
	lastW    float32
	lastH    float32
	lastRot  int
	hoverV   float32
	selV     float32
	stateAt  time.Time
}

type gridGhost struct {
	page *document.Page
	num  int
	pos  f32.Point
	at   time.Time
	seed int
}

type pageGridState struct {
	on         bool
	density    int // -1 compact, 0 default (12-20 pages), 1 large
	list       widget.List
	areaTag    int
	sel        map[*document.Page]bool
	anchor     *document.Page
	known      map[*document.Page]bool
	anim       map[*document.Page]*gridPageAnim
	dying      []gridGhost
	lastGeo    gridGeo
	now        time.Time
	hoverIdx   int
	hoverCheck bool
	pointerAt  f32.Point

	pressPos   f32.Point
	pressTime  time.Time
	pressMods  key.Modifiers
	pressID    pointer.ID
	pressTouch bool
	pressDown  bool
	pressIdx   int
	hitCheck   bool
	hitEmpty   bool

	lastClickPage *document.Page
	lastClickAt   time.Time

	moving     bool
	from, to   int
	grabOffset f32.Point
	dragPos    f32.Point
	scrollTo   int
	extracting bool

	closeBtn    widget.Clickable
	addBtn      widget.Clickable
	selectBtn   widget.Clickable
	zoomOutBtn  widget.Clickable
	zoomInBtn   widget.Clickable
	rotLeftBtn  widget.Clickable
	rotRightBtn widget.Clickable
	dupBtn      widget.Clickable
	delBtn      widget.Clickable
	extDottBtn  widget.Clickable
	extPDFBtn   widget.Clickable
	openBtn     widget.Clickable
}

type gridGeo struct {
	viewSize   image.Point
	cols       int
	cellW      int
	thumbH     int
	cellH      int
	colGap     int
	rowGap     int
	stepX      int
	stepY      int
	padX, padY int
	scrollY    int
	rows       int
	checkHit   int
}

func (g *pageGridState) reset() {
	g.on = false
	g.sel = nil
	g.anchor = nil
	g.known = nil
	g.anim = nil
	g.dying = nil
	g.hoverIdx = -1
	g.hoverCheck = false
	g.pressDown = false
	g.moving = false
	g.hitCheck = false
	g.hitEmpty = false
	g.lastClickPage = nil
	g.scrollTo = -1
}

func (a *App) gridAnim(p *document.Page) *gridPageAnim {
	g := &a.pageGrid
	if g.anim == nil {
		g.anim = map[*document.Page]*gridPageAnim{}
	}
	st := g.anim[p]
	if st == nil {
		st = &gridPageAnim{}
		g.anim[p] = st
	}
	return st
}

func (a *App) togglePageGrid() {
	if a.pageGrid.on {
		a.closePageGrid()
	} else {
		a.openPageGrid()
	}
}

func (a *App) openPageGrid() {
	a.cv.FinishText()
	a.showMenu, a.showStyle, a.showHelp = false, false, false
	a.showPages, a.showSetup, a.stickerUI.on = false, false, false
	g := &a.pageGrid
	g.on = true
	g.list.Axis = layout.Vertical
	g.hoverIdx = -1
	g.pressDown = false
	g.moving = false
	g.dying = nil
	g.anim = map[*document.Page]*gridPageAnim{}
	g.known = make(map[*document.Page]bool, len(a.doc.Pages))
	for _, p := range a.doc.Pages {
		g.known[p] = true
	}
	cur := clampInt(a.cv.Current(), 0, max(0, len(a.doc.Pages)-1))
	if g.sel == nil {
		g.sel = map[*document.Page]bool{}
	}
	clear(g.sel)
	if cur < len(a.doc.Pages) {
		p := a.doc.Pages[cur]
		g.sel[p] = true
		g.anchor = p
		g.gridAnimForOpen(p)
	}
	g.scrollTo = cur
}

func (g *pageGridState) gridAnimForOpen(p *document.Page) {
	if g.anim == nil {
		g.anim = map[*document.Page]*gridPageAnim{}
	}
	g.anim[p] = &gridPageAnim{selV: 1}
}

func (a *App) closePageGrid() {
	g := &a.pageGrid
	g.on = false
	g.pressDown = false
	g.moving = false
	g.hitCheck = false
	g.hitEmpty = false
	g.hoverIdx = -1
	delete(a.popFX, &a.pageGrid)
}

// pruneGridSelection drops pages no longer in the document (e.g. after undo).
func (a *App) pruneGridSelection() {
	g := &a.pageGrid
	if len(g.sel) == 0 && g.anchor == nil {
		return
	}
	live := make(map[*document.Page]bool, len(a.doc.Pages))
	for _, p := range a.doc.Pages {
		live[p] = true
	}
	for p := range g.sel {
		if !live[p] {
			delete(g.sel, p)
		}
	}
	for p := range g.anim {
		if !live[p] {
			delete(g.anim, p)
		}
	}
	for p := range g.known {
		if !live[p] {
			delete(g.known, p)
		}
	}
	if g.anchor != nil && !live[g.anchor] {
		g.anchor = nil
	}
}

// selectedGridPages returns the selected page indices (in document order) and pages.
func (a *App) selectedGridPages() ([]int, []*document.Page) {
	g := &a.pageGrid
	var idx []int
	var pages []*document.Page
	for i, p := range a.doc.Pages {
		if g.sel[p] {
			idx = append(idx, i)
			pages = append(pages, p)
		}
	}
	return idx, pages
}

func (a *App) gridSelectAll() {
	g := &a.pageGrid
	if g.sel == nil {
		g.sel = map[*document.Page]bool{}
	}
	for _, p := range a.doc.Pages {
		g.sel[p] = true
	}
	if len(a.doc.Pages) > 0 && g.anchor == nil {
		g.anchor = a.doc.Pages[0]
	}
}

func (a *App) gridClearSelection() {
	clear(a.pageGrid.sel)
	a.pageGrid.anchor = nil
}

func (a *App) gridAdjustDensity(delta int) {
	g := &a.pageGrid
	g.density = clampInt(g.density+delta, -1, 1)
}

func (a *App) computeGridGeo(gtx C, n int) gridGeo {
	g := &a.pageGrid
	size := gtx.Constraints.Max
	minDp, maxDp := unit.Dp(168), unit.Dp(210)
	switch g.density {
	case -1:
		minDp, maxDp = 120, 148
	case 1:
		minDp, maxDp = 220, 276
	}
	colGap := gtx.Dp(16)
	rowGap := gtx.Dp(14)
	basePad := gtx.Dp(24)
	innerW := max(gtx.Dp(120), size.X-2*basePad)
	minW := gtx.Dp(minDp)
	maxW := gtx.Dp(maxDp)
	cols := max(1, (innerW+colGap)/(minW+colGap))
	cellW := min((innerW-(cols-1)*colGap)/cols, maxW)
	totalGridW := cols*cellW + (cols-1)*colGap
	padX := max(basePad, (size.X-totalGridW)/2)
	thumbH := cellW * 124 / 100
	labelH := gtx.Dp(24)
	cellH := thumbH + labelH
	stepX := cellW + colGap
	stepY := cellH + rowGap
	rows := (n + cols - 1) / cols
	scrollY := 0
	if stepY > 0 {
		scrollY = g.list.Position.First*stepY + g.list.Position.Offset
	}
	return gridGeo{
		viewSize: size,
		cols:     cols,
		cellW:    cellW,
		thumbH:   thumbH,
		cellH:    cellH,
		colGap:   colGap,
		rowGap:   rowGap,
		stepX:    stepX,
		stepY:    stepY,
		padX:     padX,
		padY:     gtx.Dp(12),
		scrollY:  scrollY,
		rows:     rows,
		checkHit: gtx.Dp(34),
	}
}

func (geo gridGeo) cellRect(slot int) image.Rectangle {
	col := slot % geo.cols
	row := slot / geo.cols
	x := geo.padX + col*geo.stepX
	y := geo.padY + row*geo.stepY - geo.scrollY
	return image.Rect(x, y, x+geo.cellW, y+geo.cellH)
}

func (geo gridGeo) hitTest(pt f32.Point, n int) (idx int, inCheck bool) {
	x := int(pt.X) - geo.padX
	y := int(pt.Y) + geo.scrollY - geo.padY
	if x < 0 || y < 0 || geo.stepX <= 0 || geo.stepY <= 0 {
		return -1, false
	}
	col := x / geo.stepX
	remX := x % geo.stepX
	row := y / geo.stepY
	remY := y % geo.stepY
	if col >= geo.cols || remX >= geo.cellW || remY >= geo.cellH {
		return -1, false
	}
	idx = row*geo.cols + col
	if idx < 0 || idx >= n {
		return -1, false
	}
	return idx, remX <= geo.checkHit && remY <= geo.checkHit
}

func (geo gridGeo) targetSlot(cardTopLeft f32.Point, n int) int {
	if n <= 1 || geo.stepX <= 0 || geo.stepY <= 0 {
		return 0
	}
	cx := cardTopLeft.X + float32(geo.cellW)/2 - float32(geo.padX)
	cy := cardTopLeft.Y + float32(geo.cellH)/2 + float32(geo.scrollY) - float32(geo.padY)
	col := clampInt(int(math.Floor(float64(cx+float32(geo.colGap)/2)/float64(geo.stepX))), 0, geo.cols-1)
	row := max(0, int(math.Floor(float64(cy+float32(geo.rowGap)/2)/float64(geo.stepY))))
	return clampInt(row*geo.cols+col, 0, n-1)
}

// gridReorderPlan computes the destination slot for every page and the new
// page order when dragging page `from` (or the selected group containing `from`)
// to slot `to`.
func gridReorderPlan(n, from, to int, selected []bool) (slots []int, newOrder []int, movingCount int) {
	if n <= 0 {
		return nil, nil, 0
	}
	from = clampInt(from, 0, n-1)
	to = clampInt(to, 0, n-1)
	selCount := 0
	for i := 0; i < min(n, len(selected)); i++ {
		if selected[i] {
			selCount++
		}
	}
	group := selCount > 1 && from < len(selected) && selected[from]
	var moving, rest []int
	posInMoving := 0
	for i := 0; i < n; i++ {
		take := i == from
		if group {
			take = i < len(selected) && selected[i]
		}
		if take {
			if i == from {
				posInMoving = len(moving)
			}
			moving = append(moving, i)
		} else {
			rest = append(rest, i)
		}
	}
	k := len(moving)
	start := clampInt(to-posInMoving, 0, n-k)
	newOrder = make([]int, 0, n)
	newOrder = append(newOrder, rest[:start]...)
	newOrder = append(newOrder, moving...)
	newOrder = append(newOrder, rest[start:]...)
	slots = make([]int, n)
	for s, orig := range newOrder {
		slots[orig] = s
	}
	return slots, newOrder, k
}

func (a *App) gridAreaEvents(gtx C, geo gridGeo) {
	g := &a.pageGrid
	n := len(a.doc.Pages)
	if g.sel == nil {
		g.sel = map[*document.Page]bool{}
	}
	a.pruneGridSelection()

	selFlags := make([]bool, n)
	for i, p := range a.doc.Pages {
		selFlags[i] = g.sel[p]
	}

	scrollMargin := gtx.Dp(16)
	for {
		ev, ok := gtx.Event(pointer.Filter{
			Target: &g.areaTag,
			Kinds:  pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel | pointer.Move | pointer.Leave,
		})
		if !ok {
			break
		}
		e, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		switch e.Kind {
		case pointer.Move:
			g.pointerAt = e.Position
			g.hoverIdx, g.hoverCheck = geo.hitTest(e.Position, n)
		case pointer.Leave:
			g.hoverIdx, g.hoverCheck = -1, false
		case pointer.Press:
			if e.Source == pointer.Mouse && !e.Buttons.Contain(pointer.ButtonPrimary) {
				break
			}
			// Leave the scrollbar strip alone.
			if int(e.Position.X) >= geo.viewSize.X-scrollMargin {
				break
			}
			idx, inCheck := geo.hitTest(e.Position, n)
			g.pressPos = e.Position
			g.pressTime = gtx.Now
			g.pressMods = e.Modifiers
			g.pressID = e.PointerID
			g.pressTouch = e.Source == pointer.Touch
			g.pressDown = true
			g.pressIdx = idx
			g.hitCheck = inCheck
			g.hitEmpty = idx < 0
			g.moving = false
			if idx >= 0 && !inCheck {
				r := geo.cellRect(idx)
				g.from, g.to = idx, idx
				g.grabOffset = e.Position.Sub(f32.Pt(float32(r.Min.X), float32(r.Min.Y)))
				g.dragPos = e.Position
			} else {
				g.from, g.to = -1, -1
			}
		case pointer.Drag:
			if !g.pressDown {
				break
			}
			g.dragPos = e.Position
			dx, dy := e.Position.X-g.pressPos.X, e.Position.Y-g.pressPos.Y
			far := dx*dx+dy*dy > float32(gtx.Dp(6)*gtx.Dp(6))
			if g.from < 0 || g.hitCheck {
				if far {
					g.hitEmpty = false
					g.hitCheck = false
				}
				break
			}
			if !g.moving && far {
				if g.pressTouch && gtx.Now.Sub(g.pressTime) < pageHoldFor {
					// Touch swipe: let the grid list scroll.
					g.pressDown = false
					g.from = -1
					break
				}
				g.moving = true
				gtx.Execute(pointer.GrabCmd{Tag: &g.areaTag, ID: g.pressID})
			}
			if g.moving {
				g.to = geo.targetSlot(g.dragPos.Sub(g.grabOffset), n)
			}
		case pointer.Release:
			if g.pressDown && g.moving && g.from >= 0 {
				a.commitGridDrag(selFlags)
			} else if g.pressDown && g.hitCheck && g.pressIdx >= 0 && g.pressIdx < n {
				p := a.doc.Pages[g.pressIdx]
				g.sel[p] = !g.sel[p]
				if !g.sel[p] {
					delete(g.sel, p)
				}
				g.anchor = p
				g.lastClickPage = nil
			} else if g.pressDown && g.pressIdx >= 0 && g.pressIdx < n && !g.hitCheck {
				a.handleGridCellClick(gtx, g.pressIdx, g.pressMods, g.pressTouch)
			} else if g.pressDown && g.hitEmpty && g.pressMods&(key.ModShift|key.ModShortcut) == 0 {
				a.gridClearSelection()
			}
			g.pressDown, g.moving, g.hitCheck, g.hitEmpty = false, false, false, false
			g.from, g.to = -1, -1
		case pointer.Cancel:
			g.pressDown, g.moving, g.hitCheck, g.hitEmpty = false, false, false, false
			g.from, g.to = -1, -1
		}
	}

	// Touch hold-still lifts the page without requiring initial movement.
	if g.pressDown && g.pressTouch && !g.moving && g.from >= 0 && !g.hitCheck {
		if gtx.Now.Sub(g.pressTime) >= pageHoldFor {
			g.moving = true
			gtx.Execute(pointer.GrabCmd{Tag: &g.areaTag, ID: g.pressID})
			g.to = geo.targetSlot(g.dragPos.Sub(g.grabOffset), n)
		} else {
			gtx.Execute(op.InvalidateCmd{At: g.pressTime.Add(pageHoldFor)})
		}
	}

	// Auto-scroll when dragging near the top or bottom edge of the grid.
	if g.moving && geo.stepY > 0 {
		edge := float32(gtx.Dp(48))
		step := 0
		if g.dragPos.Y < edge {
			step = -gtx.Dp(10)
		} else if g.dragPos.Y > float32(geo.viewSize.Y)-edge {
			step = gtx.Dp(10)
		}
		if step != 0 {
			maxScroll := max(0, geo.rows*geo.stepY+geo.padY+gtx.Dp(84)-geo.viewSize.Y)
			nextY := clampInt(geo.scrollY+step, 0, maxScroll)
			if nextY != geo.scrollY {
				g.list.Position = layout.Position{First: nextY / geo.stepY, Offset: nextY % geo.stepY}
				geo.scrollY = nextY
				g.to = geo.targetSlot(g.dragPos.Sub(g.grabOffset), n)
				gtx.Execute(op.InvalidateCmd{})
			}
		}
	}
}

func (a *App) handleGridCellClick(gtx C, i int, mods key.Modifiers, touch bool) {
	g := &a.pageGrid
	p := a.doc.Pages[i]
	if !touch && g.lastClickPage == p && gtx.Now.Sub(g.lastClickAt) < 400*time.Millisecond && mods&(key.ModShift|key.ModShortcut) == 0 {
		g.lastClickPage = nil
		a.cv.ScrollToPage(i)
		a.closePageGrid()
		return
	}
	g.lastClickPage, g.lastClickAt = p, gtx.Now
	switch {
	case mods.Contain(key.ModShortcut):
		if g.sel[p] {
			delete(g.sel, p)
		} else {
			g.sel[p] = true
		}
		g.anchor = p
	case mods.Contain(key.ModShift):
		aIdx := i
		if g.anchor != nil {
			if j := slices.Index(a.doc.Pages, g.anchor); j >= 0 {
				aIdx = j
			}
		} else {
			g.anchor = p
		}
		lo, hi := min(aIdx, i), max(aIdx, i)
		clear(g.sel)
		for k := lo; k <= hi; k++ {
			g.sel[a.doc.Pages[k]] = true
		}
	default:
		clear(g.sel)
		g.sel[p] = true
		g.anchor = p
	}
}

func (a *App) commitGridDrag(selFlags []bool) {
	g := &a.pageGrid
	n := len(a.doc.Pages)
	if n == 0 || g.from < 0 || g.to < 0 {
		return
	}
	curPage := a.doc.Pages[clampInt(a.cv.Current(), 0, n-1)]
	_, newOrder, k := gridReorderPlan(n, g.from, g.to, selFlags)
	changed := false
	for i, orig := range newOrder {
		if i != orig {
			changed = true
			break
		}
	}
	if !changed {
		return
	}
	if k == 1 {
		to := slices.Index(newOrder, g.from)
		a.hist.Do(a.doc, &document.MovePage{From: g.from, To: to})
	} else {
		oldPages := append([]*document.Page(nil), a.doc.Pages...)
		newPages := make([]*document.Page, n)
		for i, orig := range newOrder {
			newPages[i] = oldPages[orig]
		}
		a.hist.Do(a.doc, &document.SetPages{Old: oldPages, New: newPages})
	}
	if idx := slices.Index(a.doc.Pages, curPage); idx >= 0 {
		a.cv.ScrollToPage(idx)
	}
}

// rotateGridPages turns every selected page by deg degrees (+90 or -90)
// in one undo step, updating page dimensions, ink, text, pictures, and
// PDF/pixmap backgrounds.
func (a *App) rotateGridPages(deg int) {
	_, pages := a.selectedGridPages()
	if len(pages) == 0 {
		a.notify("Select one or more pages first")
		return
	}
	rad := float32(deg) * math.Pi / 180
	fmtCmd := &document.SetFormat{
		Pages: make([]*document.Page, 0, len(pages)),
		Old:   make([]document.PageFormat, 0, len(pages)),
		New:   make([]document.PageFormat, 0, len(pages)),
	}
	var batch document.Batch
	for _, p := range pages {
		old := p.Format()
		nf := old
		if !p.Infinite {
			nf.W, nf.H = old.H, old.W
		}
		if nf.Background.Type == "pdf" || nf.Background.Type == "pixmap" {
			nf.Background.Rotate = ((nf.Background.Rotate+deg)%360 + 360) % 360
		}
		fmtCmd.Pages = append(fmtCmd.Pages, p)
		fmtCmd.Old = append(fmtCmd.Old, old)
		fmtCmd.New = append(fmtCmd.New, nf)

		var m f32.Affine2D
		if deg >= 0 {
			m = f32.AffineId().Rotate(f32.Point{}, math.Pi/2).Offset(f32.Pt(p.Height, 0))
		} else {
			m = f32.AffineId().Rotate(f32.Point{}, -math.Pi/2).Offset(f32.Pt(0, p.Width))
		}
		for _, l := range p.Layers {
			for _, it := range l.Items {
				batch = append(batch, &document.Splice{
					Page:  p,
					Layer: l,
					Old:   it,
					New:   []document.Item{document.Turned(it, m, 1, rad)},
				})
			}
		}
	}
	a.cv.ClearSelection()
	a.hist.Do(a.doc, append(document.Batch{fmtCmd}, batch...))
	if !motionOff {
		now := a.pageGrid.now
		if now.IsZero() {
			now = time.Now()
		}
		for _, p := range pages {
			anim := a.gridAnim(p)
			anim.rotFrom = -float32(deg)
			anim.rotAt = now
			anim.lastSpin = deg
			anim.lastW, anim.lastH, anim.lastRot = p.Width, p.Height, p.Background.Rotate
		}
	}
	dir := "right"
	if deg < 0 {
		dir = "left"
	}
	a.notifyRaw(fmt.Sprintf("Rotated %d %s 90° %s", len(pages), plural(len(pages), "page"), dir))
}

// duplicateGridPages clones every selected page and inserts the copies right
// after each selected run in one undo step.
func (a *App) duplicateGridPages() {
	g := &a.pageGrid
	indices, pages := a.selectedGridPages()
	if len(pages) == 0 {
		a.notify("Select one or more pages first")
		return
	}
	oldPages := append([]*document.Page(nil), a.doc.Pages...)
	selSet := make(map[int]bool, len(indices))
	for _, i := range indices {
		selSet[i] = true
	}
	var newPages []*document.Page
	var clones []*document.Page
	var run []*document.Page
	flushRun := func() {
		for _, p := range run {
			c := p.Clone()
			newPages = append(newPages, c)
			clones = append(clones, c)
		}
		run = run[:0]
	}
	for i, p := range oldPages {
		if !selSet[i] && len(run) > 0 {
			flushRun()
		}
		newPages = append(newPages, p)
		if selSet[i] {
			run = append(run, p)
		}
	}
	if len(run) > 0 {
		flushRun()
	}
	a.hist.Do(a.doc, &document.SetPages{Old: oldPages, New: newPages})
	clear(g.sel)
	for _, c := range clones {
		g.sel[c] = true
	}
	g.anchor = clones[0]
	stats.Add("page.add", int64(len(clones)))
	a.notifyRaw(fmt.Sprintf("Duplicated %d %s", len(clones), plural(len(clones), "page")))
}

// deleteGridPages removes every selected page in one undo step, keeping at
// least one page in the notebook.
func (a *App) deleteGridPages() {
	g := &a.pageGrid
	indices, _ := a.selectedGridPages()
	if len(indices) == 0 {
		a.notify("Select one or more pages first")
		return
	}
	if len(indices) >= len(a.doc.Pages) {
		a.notify("A notebook needs at least one page")
		return
	}
	oldPages := append([]*document.Page(nil), a.doc.Pages...)
	selSet := make(map[int]bool, len(indices))
	for _, i := range indices {
		selSet[i] = true
	}
	// Spawn dissolve ghosts at the deleted pages' current content positions.
	if !motionOff && g.lastGeo.cols > 0 {
		now := g.now
		if now.IsZero() {
			now = time.Now()
		}
		for _, idx := range indices {
			p := oldPages[idx]
			pos := f32.Pt(
				float32(g.lastGeo.padX+(idx%g.lastGeo.cols)*g.lastGeo.stepX),
				float32(g.lastGeo.padY+(idx/g.lastGeo.cols)*g.lastGeo.stepY),
			)
			if anim := g.anim[p]; anim != nil && anim.placed {
				pos = anim.pos
			}
			g.dying = append(g.dying, gridGhost{
				page: p,
				num:  idx + 1,
				pos:  pos,
				at:   now,
				seed: idx + 1,
			})
		}
	}
	newPages := make([]*document.Page, 0, len(oldPages)-len(indices))
	for i, p := range oldPages {
		if !selSet[i] {
			newPages = append(newPages, p)
		} else {
			delete(g.known, p)
			delete(g.anim, p)
		}
	}
	a.cv.ClearSelection()
	a.hist.Do(a.doc, &document.SetPages{Old: oldPages, New: newPages})
	clear(g.sel)
	nextIdx := clampInt(indices[0], 0, len(newPages)-1)
	g.sel[newPages[nextIdx]] = true
	g.anchor = newPages[nextIdx]
	a.cv.ScrollToPage(nextIdx)
	if k := keyLabel(actUndo); k != "" {
		a.notifyRaw(fmt.Sprintf("Deleted %d %s — %s to undo", len(indices), plural(len(indices), "page"), k))
	} else {
		a.notifyRaw(fmt.Sprintf("Deleted %d %s — Undo brings them back", len(indices), plural(len(indices), "page")))
	}
}

// extractGridPages writes the selected pages into a new .dott notebook or PDF.
func (a *App) extractGridPages(asPDF bool) {
	g := &a.pageGrid
	if g.extracting {
		return
	}
	indices, pages := a.selectedGridPages()
	if len(pages) == 0 {
		a.notify("Select one or more pages first")
		return
	}
	snaps := make([]*document.Page, len(pages))
	for i, p := range pages {
		snaps[i] = p.Snapshot()
	}
	ext := ".dott"
	if asPDF {
		ext = ".pdf"
	}
	name := extractFileName(a.baseName(), indices, ext)
	g.extracting = true
	a.async(func() func() {
		data, err := buildExtractedDoc(snaps, asPDF)
		if err == nil {
			err = saveExportFile(a.exp.CreateFile, name, data)
		}
		return func() {
			g.extracting = false
			if errors.Is(err, explorer.ErrUserDecline) {
				return
			}
			if err != nil {
				a.notifyRaw("Extract failed: " + err.Error())
				return
			}
			stats.Count("export")
			a.notifyRaw(fmt.Sprintf("Extracted %d %s · %s", len(snaps), plural(len(snaps), "page"), humanSize(len(data))))
		}
	})
}

func buildExtractedDoc(snaps []*document.Page, asPDF bool) ([]byte, error) {
	doc := &document.Document{Pages: snaps}
	if asPDF {
		for i, p := range doc.Pages {
			doc.Pages[i] = p.Cropped(36)
		}
		return renderExportPDF(doc, export.Original)
	}
	return encodeDoc(doc, "extract.dott")
}

func extractFileName(base string, indices []int, ext string) string {
	if len(indices) == 1 {
		return fmt.Sprintf("%s page %d%s", base, indices[0]+1, ext)
	}
	contiguous := true
	for i := 1; i < len(indices); i++ {
		if indices[i] != indices[i-1]+1 {
			contiguous = false
			break
		}
	}
	if contiguous {
		return fmt.Sprintf("%s pages %d-%d%s", base, indices[0]+1, indices[len(indices)-1]+1, ext)
	}
	return fmt.Sprintf("%s (%d pages)%s", base, len(indices), ext)
}

func clampInt(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	return max(lo, min(hi, v))
}
