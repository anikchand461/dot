package canvas

import (
	"image"
	"image/color"
	"math"
	"strings"
	"sync"
	"unicode"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"

	"dot/internal/document"
)

// ---- formatted text boxes (see document/richtext.go) ----
//
// LayoutRich places a formatted text box's words, bullets and checkboxes,
// wrapping its lines to its width. The screen, PDF and SVG all draw from
// the same layout, so they match.

// RichRun is a piece of text in one style, at X, Y (its line's top, pt
// from the box's corner).
type RichRun struct {
	X, Y         float32
	Text         string
	Bold, Italic bool
	Underline    bool
	Strike, Code bool
	Link         string
	Color        string  // inline colour override ("#rrggbb[aa]")
	Font         string  // inline font family override
	Done         bool    // on a ticked task: drawn faded
	Size         float32 // 0: the box's size; headings or inline size spans are explicit
}

// FontAttr is the run's font attribute: code in Mono, else inline Font
// if set, else family, with the box's and run's bold/italic.
func (r RichRun) FontAttr(family string, boxBold, boxItalic bool) string {
	if r.Code {
		family = "Mono"
	} else if r.Font != "" {
		family = r.Font
	}
	return FontAttr(family, boxBold || r.Bold, boxItalic || r.Italic)
}

// RichMark is a line's bullet, checkbox, or quote bar, in a Size square at X, Y.
type RichMark struct {
	Kind       document.LineKind
	Indent     int
	X, Y, Size float32
	Src        int // the source line, to tick
}

// RichStyle holds box-wide formatting options for a rich text box.
type RichStyle struct {
	Underline  bool
	Align      string
	LineHeight float32
}

// RichLayout is a formatted text box, laid out.
type RichLayout struct {
	Runs  []RichRun
	Marks []RichMark
	W, H  float32
	LineH float32
}

// RichStop is where the caret sits for one source rune boundary, in pt
// from the formatted box's corner.
type RichStop struct {
	X, Y  float32
	Line  int  // index in RichEditLayout.Lines
	Click bool // a visible text boundary a pointer can place the caret on
}

// RichLineBox is one laid-out line of a formatted box, in pt.
type RichLineBox struct {
	X0, Y, H float32
}

// RichRect is a rectangle in pt from the formatted box's corner.
type RichRect struct {
	MinX, MinY, MaxX, MaxY float32
}

// RichEditLayout is a formatted box's layout with what an editor needs to
// draw its selection and caret through the hidden markers.
type RichEditLayout struct {
	RichLayout
	Stops     []RichStop // one per source rune boundary
	Lines     []RichLineBox
	lineRange [][2]int // source rune range of each line
}

// LayoutRich lays out e, measuring with measure (a font attribute, size
// and text give a width in pt).
func LayoutRich(e *document.RawElement, measure func(fontAttr string, size float32, s string) float32) RichLayout {
	st := RichStyle{
		Underline:  e.Attr(document.UnderlineAttr) == "1",
		Align:      e.Attr(document.AlignAttr),
		LineHeight: e.Float(document.LineHeightAttr),
	}
	out, _ := layoutRich(e.Text(), e.Attr("font"), e.Float("size"), e.Float(document.WrapAttr), measure, st, false)
	return out
}

// LayoutRichEdit lays out formatted text for editing: the same visual
// layout as LayoutRich, plus caret stops and lines mapped through the
// hidden markers.
func LayoutRichEdit(text, fontAttr string, size, wrap float32, measure func(fontAttr string, size float32, s string) float32) RichEditLayout {
	return LayoutRichEditWithUnderline(text, fontAttr, size, wrap, measure, false)
}

// LayoutRichEditWithUnderline is LayoutRichEdit with a box-wide underline
// style in addition to any inline underline markers.
func LayoutRichEditWithUnderline(text, fontAttr string, size, wrap float32, measure func(fontAttr string, size float32, s string) float32, underline bool) RichEditLayout {
	return LayoutRichEditStyled(text, fontAttr, size, wrap, measure, RichStyle{Underline: underline})
}

// LayoutRichEditStyled is LayoutRichEdit with full box-wide styling.
func LayoutRichEditStyled(text, fontAttr string, size, wrap float32, measure func(fontAttr string, size float32, s string) float32, style RichStyle) RichEditLayout {
	_, ed := layoutRich(text, fontAttr, size, wrap, measure, style, true)
	return ed
}

// lineStyle is a line's text size and whether it is bold: a # title and a
// ## subtitle are bigger than the box's text, scaled from the Title and
// Subtitle presets so a paragraph-sized box gets the preset sizes.
func lineStyle(kind document.LineKind, size float32) (float32, bool) {
	para := TextPresets[2].Size
	if para <= 0 {
		para = 14
	}
	switch kind {
	case document.Heading1Line:
		return size * TextPresets[0].Size / para, true
	case document.Heading2Line:
		return size * TextPresets[1].Size / para, false
	case document.Heading3Line:
		return size * 18 / para, true
	}
	return size, false
}

func layoutRich(text, fontAttr string, size, wrap float32, measure func(string, float32, string) float32, style RichStyle, edit bool) (RichLayout, RichEditLayout) {
	if size <= 0 {
		size = 12
	}
	lineScale := style.LineHeight
	if lineScale <= 0 {
		lineScale = 1.15
	}
	align := document.NormalizeAlign(style.Align)
	fam, boxBold, boxItalic := ParseFont(fontAttr)
	lh := size * lineScale * 1.08 // the line height labels use, with a little air
	indent := size * 1.35
	paraGap := size * 0.25
	var out RichLayout
	var ed RichEditLayout
	out.LineH = lh
	if edit {
		ed.Stops = make([]RichStop, len([]rune(text))+1)
		for i := range ed.Stops {
			ed.Stops[i].Line = -1
		}
	}
	type visualLine struct {
		runStart, runEnd int
		markIdx          int
		lineBoxIdx       int
		x0, visEndX      float32
		lastInPara       bool
		runStopRanges    [][2]int // per-run [rawStart, rawEnd) for justify
	}
	var vlines []visualLine
	y := float32(0)
	attr := func(b, i bool) string { return FontAttr(fam, boxBold || b, boxItalic || i) }
	for lineIdx, line := range document.ParseRichPos(text) {
		if lineIdx > 0 {
			y += paraGap
		}
		lsize, lbold := lineStyle(line.Kind, size)
		llh := lsize * lineScale * 1.08 // this line's height
		x0 := float32(0)
		markIdx := -1
		switch line.Kind {
		case document.BulletLine, document.TaskLine, document.TaskDoneLine:
			indOff := float32(line.Indent) * indent
			markIdx = len(out.Marks)
			out.Marks = append(out.Marks, RichMark{Kind: line.Kind, Indent: line.Indent, X: indOff + size*0.1, Y: y + (lh-size*0.8)/2, Size: size * 0.8, Src: line.Src})
			x0 = indOff + indent
		case document.QuoteLine:
			markIdx = len(out.Marks)
			out.Marks = append(out.Marks, RichMark{Kind: document.QuoteLine, X: size * 0.15, Y: y + llh*0.08, Size: llh * 0.84, Src: line.Src})
			x0 = size * 0.9
		}
		done := line.Kind == document.TaskDoneLine
		curLine := len(ed.Lines)
		if edit {
			ed.Lines = append(ed.Lines, RichLineBox{X0: x0, Y: y, H: llh})
			ed.lineRange = append(ed.lineRange, [2]int{line.Start, line.End})
			for i := line.Start; i < line.Start+line.Prefix && i < len(ed.Stops); i++ {
				ed.Stops[i] = RichStop{X: x0, Y: y, Line: curLine}
			}
			if tb := line.Start + line.Prefix; tb >= 0 && tb < len(ed.Stops) {
				ed.Stops[tb] = RichStop{X: x0, Y: y, Line: curLine, Click: true}
			}
		}
		// Words (with the space after each), in their spans' styles.
		type word struct {
			text         string
			bold, italic bool
			underline    bool
			strike, code bool
			link         string
			color, font  string
			size         float32
			rawStart     int
		}
		var words []word
		for _, sp := range line.Spans {
			off := sp.Start
			for _, w := range splitKeepSpaces(sp.Text) {
				words = append(words, word{w, sp.Bold, sp.Italic, sp.Underline, sp.Strike, sp.Code, sp.Link, sp.Color, sp.Font, sp.Size, off})
				off += len([]rune(w))
			}
		}
		x := x0
		visEndX := x0
		lineRunStart := len(out.Runs)
		var lineRunRanges [][2]int
		var cur *RichRun
		pushVisualLine := func(lastInPara bool) {
			vlines = append(vlines, visualLine{
				runStart:      lineRunStart,
				runEnd:        len(out.Runs),
				markIdx:       markIdx,
				lineBoxIdx:    curLine,
				x0:            x0,
				visEndX:       visEndX,
				lastInPara:    lastInPara,
				runStopRanges: lineRunRanges,
			})
			markIdx = -1
			lineRunRanges = nil
		}
		newLine := func() {
			if x > out.W {
				out.W = x
			}
			pushVisualLine(false)
			y += llh
			x, visEndX, cur = x0, x0, nil
			lineRunStart = len(out.Runs)
			if edit {
				curLine = len(ed.Lines)
				ed.Lines = append(ed.Lines, RichLineBox{X0: x0, Y: y, H: llh})
			}
		}
		for _, w := range words {
			wb := w.bold || lbold // a # title is bold however it is written
			wu := w.underline || style.Underline
			wsize := lsize
			if w.size > 0 {
				wsize = w.size
			}
			a := attr(wb, w.italic)
			if w.font != "" {
				a = FontAttr(w.font, boxBold || wb, boxItalic || w.italic)
			}
			if w.code {
				a = FontAttr("Mono", boxBold || wb, boxItalic || w.italic)
			}
			ww := measure(a, wsize, w.text)
			trimmed := strings.TrimRight(w.text, " ")
			tw := measure(a, wsize, trimmed)
			if wrap > 0 && x > x0 && x+tw > wrap {
				newLine()
				if strings.TrimSpace(w.text) == "" {
					if edit {
						wr := []rune(w.text)
						for k := 1; k <= len(wr); k++ {
							idx := w.rawStart + k
							if idx >= 0 && idx < len(ed.Stops) && ed.Stops[idx].Line < 0 {
								click := k == len(wr)
								ed.Stops[idx] = RichStop{X: x0, Y: y, Line: curLine, Click: click}
							}
						}
					}
					continue // no space at the start of a wrapped line
				}
			}
			if align != "justify" && cur != nil && cur.Bold == wb && cur.Italic == w.italic && cur.Underline == wu && cur.Strike == w.strike && cur.Code == w.code && cur.Link == w.link && cur.Color == w.color && cur.Font == w.font && cur.Size == wsize {
				cur.Text += w.text
				if len(lineRunRanges) > 0 {
					lineRunRanges[len(lineRunRanges)-1][1] = w.rawStart + len([]rune(w.text))
				}
			} else {
				out.Runs = append(out.Runs, RichRun{X: x, Y: y, Text: w.text, Bold: wb, Italic: w.italic, Underline: wu, Strike: w.strike, Code: w.code, Link: w.link, Color: w.color, Font: w.font, Done: done, Size: wsize})
				cur = &out.Runs[len(out.Runs)-1]
				lineRunRanges = append(lineRunRanges, [2]int{w.rawStart, w.rawStart + len([]rune(w.text))})
			}
			if trimmed != "" {
				visEndX = x + tw
			}
			if edit {
				wr := []rune(w.text)
				px := x
				for k := 0; k <= len(wr); k++ {
					if k > 0 {
						px = x + measure(a, wsize, string(wr[:k]))
					}
					if idx := w.rawStart + k; idx >= 0 && idx < len(ed.Stops) {
						ed.Stops[idx] = RichStop{X: px, Y: y, Line: curLine, Click: true}
					}
				}
			}
			x += ww
		}
		if x > out.W {
			out.W = x
		}
		pushVisualLine(true)
		y += llh
	}
	if wrap > 0 {
		out.W = max(out.W, wrap)
	}
	out.H = max(y, lh)
	for i := range out.Runs { // runs end without their trailing space
		out.Runs[i].Text = strings.TrimRight(out.Runs[i].Text, " ")
	}
	if edit {
		// Boundaries inside hidden markers take the position of the visible
		// text beside them.
		for _, r := range ed.lineRange {
			start, end := max(0, r[0]), min(r[1], len(ed.Stops)-1)
			last := -1
			for i := start; i <= end; i++ {
				if ed.Stops[i].Line >= 0 {
					last = i
				} else if last >= 0 {
					ed.Stops[i] = RichStop{X: ed.Stops[last].X, Y: ed.Stops[last].Y, Line: ed.Stops[last].Line}
				}
			}
			next := -1
			for i := end; i >= start; i-- {
				if ed.Stops[i].Line >= 0 {
					next = i
				} else if next >= 0 {
					ed.Stops[i] = RichStop{X: ed.Stops[next].X, Y: ed.Stops[next].Y, Line: ed.Stops[next].Line}
				}
			}
		}
		for i := range ed.Stops {
			if ed.Stops[i].Line < 0 {
				if i > 0 {
					ed.Stops[i] = RichStop{X: ed.Stops[i-1].X, Y: ed.Stops[i-1].Y, Line: ed.Stops[i-1].Line}
				} else {
					ed.Stops[i] = RichStop{}
				}
			}
		}
	}
	// Apply horizontal alignment (center, right, justify) across all visual lines.
	if align != "left" && out.W > 0 {
		boxW := out.W
		for _, vl := range vlines {
			if vl.visEndX >= boxW {
				continue
			}
			switch align {
			case "center", "right":
				dx := boxW - vl.visEndX
				if align == "center" {
					dx /= 2
				}
				for ri := vl.runStart; ri < vl.runEnd; ri++ {
					out.Runs[ri].X += dx
				}
				if vl.markIdx >= 0 && vl.markIdx < len(out.Marks) {
					out.Marks[vl.markIdx].X += dx
				}
				if edit && vl.lineBoxIdx >= 0 && vl.lineBoxIdx < len(ed.Lines) {
					ed.Lines[vl.lineBoxIdx].X0 += dx
					for si := range ed.Stops {
						if ed.Stops[si].Line == vl.lineBoxIdx {
							ed.Stops[si].X += dx
						}
					}
				}
			case "justify":
				nRuns := vl.runEnd - vl.runStart
				if wrap > 0 && !vl.lastInPara && nRuns > 1 {
					gap := (boxW - vl.visEndX) / float32(nRuns-1)
					for g := 1; g < nRuns; g++ {
						shift := float32(g) * gap
						out.Runs[vl.runStart+g].X += shift
						if edit && g < len(vl.runStopRanges) {
							rng := vl.runStopRanges[g]
							for si := max(0, rng[0]); si <= min(rng[1], len(ed.Stops)-1); si++ {
								if ed.Stops[si].Line == vl.lineBoxIdx {
									ed.Stops[si].X += shift
								}
							}
						}
					}
				}
			}
		}
	}
	if edit {
		ed.RichLayout = out
	}
	return out, ed
}

// caretBox returns the caret's pt x and vertical span for source boundary i.
func (l RichEditLayout) caretBox(i int) (x, y0, y1 float32, ok bool) {
	if i < 0 || i >= len(l.Stops) {
		return 0, 0, 0, false
	}
	s := l.Stops[i]
	if s.Line < 0 || s.Line >= len(l.Lines) {
		return s.X, s.Y, s.Y + 12, true
	}
	b := l.Lines[s.Line]
	return s.X, b.Y + b.H*0.12, b.Y + b.H*0.88, true
}

// caretAt returns the source rune boundary nearest pt (in the box's pt
// coordinates) for a pointer click.
func (l RichEditLayout) caretAt(pt f32.Point) int {
	if len(l.Stops) == 0 {
		return 0
	}
	line := 0
	if len(l.Lines) > 0 {
		best := float32(math.MaxFloat32)
		for i, b := range l.Lines {
			d := float32(0)
			switch {
			case pt.Y < b.Y:
				d = b.Y - pt.Y
			case pt.Y > b.Y+b.H:
				d = pt.Y - (b.Y + b.H)
			}
			if d < best {
				best, line = d, i
			}
		}
	}
	best, idx := float32(math.MaxFloat32), -1
	for i, s := range l.Stops {
		if !s.Click || s.Line != line {
			continue
		}
		d := abs32(s.X - pt.X)
		if d < best {
			best, idx = d, i
		}
	}
	if idx >= 0 {
		return idx
	}
	// Fallback for a line with no clickable stop: nearest stop overall.
	for i, s := range l.Stops {
		if s.Line < 0 {
			continue
		}
		d := abs32(s.X-pt.X) + abs32(s.Y-pt.Y)
		if d < best {
			best, idx = d, i
		}
	}
	if idx < 0 {
		return 0
	}
	return idx
}

// selectionRects returns the highlighted boxes for source boundaries [a,b).
func (l RichEditLayout) selectionRects(a, b int) []RichRect {
	if a > b {
		a, b = b, a
	}
	a, b = max(0, a), min(b, len(l.Stops)-1)
	if a >= b || len(l.Lines) == 0 {
		return nil
	}
	minX := make([]float32, len(l.Lines))
	maxX := make([]float32, len(l.Lines))
	for i := range minX {
		minX[i], maxX[i] = float32(math.MaxFloat32), -float32(math.MaxFloat32)
	}
	for i := a; i <= b && i < len(l.Stops); i++ {
		s := l.Stops[i]
		if s.Line < 0 || s.Line >= len(l.Lines) {
			continue
		}
		if s.X < minX[s.Line] {
			minX[s.Line] = s.X
		}
		if s.X > maxX[s.Line] {
			maxX[s.Line] = s.X
		}
	}
	var out []RichRect
	for i, b := range l.Lines {
		if maxX[i] > minX[i] {
			out = append(out, RichRect{minX[i], b.Y + b.H*0.08, maxX[i], b.Y + b.H*0.92})
		}
	}
	return out
}

// splitKeepSpaces splits s into words, each keeping the spaces after it.
func splitKeepSpaces(s string) []string {
	var out []string
	start := 0
	r := []rune(s)
	for i := 1; i <= len(r); i++ {
		if i == len(r) || unicode.IsSpace(r[i-1]) && !unicode.IsSpace(r[i]) {
			out = append(out, string(r[start:i]))
			start = i
		}
	}
	return out
}

// richCache keeps layouts for the screen: a text box is laid out once,
// not every time it's drawn or hit-tested (edits make a new box).
var richCache = struct {
	sync.Mutex
	m map[*document.RawElement]richEntry
}{m: map[*document.RawElement]richEntry{}}

type richEntry struct {
	key string
	lay RichLayout
}

// richLayout is e's layout for the screen, cached.
func richLayout(e *document.RawElement) RichLayout {
	key := e.Inner + "\x00" + e.Attr("font") + "\x00" + e.Attr("size") + "\x00" + e.Attr(document.WrapAttr) + "\x00" + e.Attr(document.UnderlineAttr) + "\x00" + e.Attr(document.AlignAttr) + "\x00" + e.Attr(document.LineHeightAttr)
	richCache.Lock()
	if c, ok := richCache.m[e]; ok && c.key == key {
		richCache.Unlock()
		return c.lay
	}
	richCache.Unlock()
	lay := LayoutRich(e, MeasureLine)
	richCache.Lock()
	if len(richCache.m) > 4000 {
		richCache.m = map[*document.RawElement]richEntry{}
	}
	richCache.m[e] = richEntry{key, lay}
	richCache.Unlock()
	return lay
}

func init() {
	document.RichSize = func(e *document.RawElement) (float32, float32) {
		l := richLayout(e)
		return l.W, l.H
	}
}

// drawRich draws a formatted text box at its place (the caller has
// turned it): its runs in their styles, then its bullets and checkboxes.
func drawRich(ops *op.Ops, e *document.RawElement, sh *text.Shaper) {
	size := e.Float("size")
	if size <= 0 {
		size = 12
	}
	lay := richLayout(e)
	defer op.Affine(f32.AffineId().Offset(f32.Pt(e.Float("x"), e.Float("y")))).Push(ops).Pop()
	drawRichLayout(ops, lay, size, e.Attr("font"), e.Color(), sh, e.Float(document.LineHeightAttr))
}

// drawRichLayout draws a formatted box's runs in their styles, then its
// bullets and checkboxes, with the box's corner at the ops origin.
func drawRichLayout(ops *op.Ops, lay RichLayout, size float32, fontAttr string, ink color.NRGBA, sh *text.Shaper, lineScale ...float32) {
	if size <= 0 {
		size = 12
	}
	ls := float32(1.15)
	if len(lineScale) > 0 && lineScale[0] > 0 {
		ls = lineScale[0]
	}
	fam, boxBold, boxItalic := ParseFont(fontAttr)
	faded := ink
	faded.A = uint8(float32(ink.A) * 0.5)
	gtx := layout.Context{Ops: ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Constraints{Max: image.Pt(1<<20, 1<<20)}}
	for _, r := range lay.Runs {
		rsize := r.Size
		if rsize <= 0 {
			rsize = size
		}
		rlineh := rsize * ls * 1.08
		col := ink
		if r.Color != "" {
			if parsed, ok := document.ParseColor(r.Color); ok {
				col = parsed
			}
		}
		if r.Done {
			col.A = uint8(float32(col.A) * 0.5)
		}
		if r.Link != "" {
			col = Accent
			if r.Done {
				col.A = uint8(float32(col.A) * 0.5)
			}
		}
		fa := r.FontAttr(fam, boxBold, boxItalic)
		rfam, rb, ri := ParseFont(fa)
		m := op.Record(ops)
		paint.ColorOp{Color: col}.Add(ops)
		c := m.Stop()
		at := op.Affine(f32.AffineId().Offset(f32.Pt(r.X, r.Y))).Push(ops)
		d := widget.Label{LineHeightScale: ls}.Layout(gtx, sh, GioFont(rfam, rb, ri), unit.Sp(rsize), r.Text, c)
		at.Pop()
		w := float32(d.Size.X)
		if r.Done || r.Strike { // struck through
			ly := r.Y + rlineh*0.52
			paint.FillShape(ops, col, clip.Rect{Min: image.Pt(int(r.X), int(ly)), Max: image.Pt(int(r.X+w), int(ly+max(1, rsize*0.07)))}.Op())
		}
		if r.Underline || r.Link != "" { // explicit underline and links
			ly := r.Y + rlineh*0.88
			paint.FillShape(ops, col, clip.Rect{Min: image.Pt(int(r.X), int(ly)), Max: image.Pt(int(r.X+w), int(ly+max(1, rsize*0.06)))}.Op())
		}
	}
	for _, mk := range lay.Marks {
		drawMark(ops, mk, ink)
	}
}

// drawMark draws a bullet (a dot) or a checkbox (a rounded square, with
// a tick when done) in the ink's colour.
func drawMark(ops *op.Ops, mk RichMark, ink color.NRGBA) {
	s := mk.Size
	switch mk.Kind {
	case document.BulletLine:
		r := s * 0.2
		c := f32.Pt(mk.X+s*0.45, mk.Y+s*0.5)
		switch {
		case mk.Indent == 1:
			var p clip.Path
			p.Begin(ops)
			circle(&p, c, r)
			paint.FillShape(ops, ink, clip.Stroke{Path: p.End(), Width: max(0.8, s*0.1)}.Op())
		case mk.Indent >= 2:
			hs := r * 0.9
			rect := image.Rect(int((c.X-hs)*64), int((c.Y-hs)*64), int((c.X+hs)*64), int((c.Y+hs)*64))
			t := op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(1.0/64, 1.0/64))).Push(ops)
			paint.FillShape(ops, ink, clip.Rect(rect).Op())
			t.Pop()
		default:
			var p clip.Path
			p.Begin(ops)
			circle(&p, c, r)
			paint.FillShape(ops, ink, clip.Outline{Path: p.End()}.Op())
		}
	case document.QuoteLine:
		barW := max(2, s*0.14)
		barCol := Accent
		barCol.A = uint8(float32(ink.A) * 0.85)
		rect := image.Rect(int(mk.X*64), int(mk.Y*64), int((mk.X+barW)*64), int((mk.Y+s)*64))
		t := op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(1.0/64, 1.0/64))).Push(ops)
		paint.FillShape(ops, barCol, clip.UniformRRect(rect, int(barW*32)).Op(ops))
		t.Pop()
	case document.TaskLine, document.TaskDoneLine:
		w := max(0.8, s*0.09)
		box := clip.RRect{Rect: image.Rect(int(mk.X*64), int(mk.Y*64), int((mk.X+s)*64), int((mk.Y+s)*64)), NW: int(s * 64 * 0.18), NE: int(s * 64 * 0.18), SW: int(s * 64 * 0.18), SE: int(s * 64 * 0.18)}
		t := op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(1.0/64, 1.0/64))).Push(ops)
		if mk.Kind == document.TaskDoneLine {
			paint.FillShape(ops, ink, box.Op(ops))
		} else {
			paint.FillShape(ops, ink, clip.Stroke{Path: box.Path(ops), Width: w * 64}.Op())
		}
		t.Pop()
		if mk.Kind == document.TaskDoneLine { // a white tick on the filled box
			var p clip.Path
			p.Begin(ops)
			p.MoveTo(f32.Pt(mk.X+s*0.24, mk.Y+s*0.52))
			p.LineTo(f32.Pt(mk.X+s*0.43, mk.Y+s*0.72))
			p.LineTo(f32.Pt(mk.X+s*0.78, mk.Y+s*0.3))
			paint.FillShape(ops, color.NRGBA{0xff, 0xff, 0xff, ink.A}, clip.Stroke{Path: p.End(), Width: w * 1.4}.Op())
		}
	}
}

// taskAt is the formatted text box with a checkbox under pt on page, and
// which source line the checkbox is on.
func taskAt(page *document.Page, pt f32.Point) (*document.RawElement, *document.Layer, int, bool) {
	for li := len(page.Layers) - 1; li >= 0; li-- {
		l := page.Layers[li]
		if l.Hidden {
			continue
		}
		for i := len(l.Items) - 1; i >= 0; i-- {
			e, ok := l.Items[i].(*document.RawElement)
			if !ok || !document.IsRich(e) || document.IsLocked(e) {
				continue
			}
			b, _ := document.ItemBounds(e)
			if !b.Expand(4).Contains(pt) {
				continue
			}
			// Into the box's own (unturned) coordinates.
			r := document.RawBox(e)
			local := f32.AffineId().Rotate(r.Min.Add(r.Max).Mul(0.5), -document.Rotation(e)).Transform(pt).
				Sub(f32.Pt(e.Float("x"), e.Float("y")))
			for _, mk := range richLayout(e).Marks {
				if mk.Kind != document.TaskLine && mk.Kind != document.TaskDoneLine {
					continue
				}
				pad := mk.Size * 0.35
				if local.X >= mk.X-pad && local.X <= mk.X+mk.Size+pad && local.Y >= mk.Y-pad && local.Y <= mk.Y+mk.Size+pad {
					return e, l, mk.Src, true
				}
			}
		}
	}
	return nil, nil, 0, false
}

// toggleTaskAt ticks (or unticks) a checkbox tapped at pt, as one undo
// step. It reports whether there was one.
func (c *Canvas) toggleTaskAt(page *document.Page, pt f32.Point) bool {
	e, l, line, ok := taskAt(page, pt)
	if !ok {
		return false
	}
	n := e.Clone()
	n.SetText(document.ToggleTask(e.Text(), line))
	c.History.Do(c.Doc, &document.Splice{Page: page, Layer: l, Old: e, New: []document.Item{n}})
	return true
}

// textTargetAt reports whether a click at pt with the Text tool edits
// something there (a text box) or labels it (a shape, an arrow), rather
// than starting a new box.
func (c *Canvas) textTargetAt(page *document.Page, pt f32.Point) bool {
	for _, l := range page.Layers {
		for _, it := range l.Items {
			if r, ok := it.(*document.RawElement); ok && r.Name == "text" && !document.IsLocked(r) {
				if b, _ := document.ItemBounds(r); b.Expand(3).Contains(pt) {
					return true
				}
			}
		}
	}
	if c.arrowAt(page, pt) != nil {
		return true
	}
	_, _, ok := c.shapeAt(page, pt)
	return ok
}

// minWrap is the narrowest box a drag makes; a shorter drag is a click.
const minWrap = 36

// finishTextBox starts typing where the Text tool was clicked, or, after
// a drag, in a box as wide as the drag, its text wrapping inside it.
func (c *Canvas) finishTextBox() {
	page, a, b := c.gPage, c.gStart, c.gLast
	if page == nil {
		return
	}
	w := b.X - a.X
	if w < 0 {
		w = -w
	}
	if w < minWrap {
		c.startText(page, a)
		return
	}
	c.startText(page, a)
	if te := c.editing; te != nil && te.old == nil {
		te.wrap = w
		te.pos = f32.Pt(min(a.X, b.X), min(a.Y, b.Y))
	}
}

// drawTextBoxDrag shows the box being dragged out with the Text tool.
func (c *Canvas) drawTextBoxDrag(ops *op.Ops, p *document.Page) {
	if c.gesture != gTextBox || c.gPage != p {
		return
	}
	a, b := c.gStart, c.gLast
	if d := b.X - a.X; d < minWrap && d > -minWrap {
		return
	}
	r := document.Rect{Min: f32.Pt(min(a.X, b.X), min(a.Y, b.Y)), Max: f32.Pt(max(a.X, b.X), max(a.Y, b.Y)+c.TextSize*1.3)}
	var path clip.Path
	path.Begin(ops)
	path.MoveTo(r.Min)
	path.LineTo(f32.Pt(r.Max.X, r.Min.Y))
	path.LineTo(r.Max)
	path.LineTo(f32.Pt(r.Min.X, r.Max.Y))
	path.Close()
	paint.FillShape(ops, Accent, clip.Stroke{Path: path.End(), Width: 1.2 / c.scale}.Op())
}

// FormatText formats the text being typed. "bold", "italic" and
// "underline" wrap the selected words in their markers, or unwrap them
// (false when no words are selected: the caller styles the whole box instead);
// "bullet" and
// "task" put their marker at the start of the selected lines, or take it
// off when they all have it.
func (c *Canvas) FormatText(kind string) bool {
	te := c.editing
	if te == nil {
		return false
	}
	r := []rune(c.editor.Text())
	s, e := c.editor.Selection()
	if s > e {
		s, e = e, s
	}
	s, e = max(0, min(s, len(r))), max(0, min(e, len(r)))
	switch kind {
	case "bold", "italic", "underline":
		if s == e {
			return false
		}
		if out, ns, ne, ok := formatRichSelection(string(r), s, e, kind); ok {
			c.editor.SetText(out)
			c.editor.SetCaret(ns, ne)
		} else {
			return false
		}
	case "bullet", "task":
		prefix := "- "
		if kind == "task" {
			prefix = "[ ] "
		}
		lines := strings.Split(string(r), "\n")
		// Which lines the selection covers.
		first, last, at := -1, -1, 0
		for i, l := range lines {
			end := at + len([]rune(l))
			if first < 0 && s <= end {
				first = i
			}
			if e <= end || i == len(lines)-1 {
				last = i
				break
			}
			at = end + 1
		}
		if first < 0 {
			first = last
		}
		all := true
		for i := first; i <= last; i++ {
			k, _ := richKind(lines[i])
			if (kind == "bullet") != (k == document.BulletLine) || kind == "task" && k != document.TaskLine && k != document.TaskDoneLine {
				all = false
			}
		}
		delta := 0
		for i := first; i <= last; i++ {
			_, rest := richKind(lines[i])
			before := len([]rune(lines[i]))
			if all {
				lines[i] = rest
			} else {
				lines[i] = prefix + rest
			}
			delta += len([]rune(lines[i])) - before
		}
		c.editor.SetText(strings.Join(lines, "\n"))
		end := max(0, e+delta)
		c.editor.SetCaret(end, end)
	default:
		return false
	}
	te.rich, te.focus = true, true
	return true
}

// richChar is one visible rune of parsed rich text and its source offset.
type richChar struct {
	r   rune
	old int
	sp  document.RichSpan
}

// formatRichSelection applies bold, italic, underline, strike, or code to the
// visible text selected by [s,e) in text. If all of it already has the style it
// is removed; mixed styles are normalized to all styled rather than wrapped in
// nested markers. It returns the new text and selection range.
func formatRichSelection(text string, s, e int, kind string) (string, int, int, bool) {
	hasStyle := func(sp document.RichSpan) bool {
		switch kind {
		case "italic":
			return sp.Italic
		case "underline":
			return sp.Underline
		case "strike":
			return sp.Strike
		case "code":
			return sp.Code
		default:
			return sp.Bold
		}
	}
	setStyle := func(sp document.RichSpan, on bool) document.RichSpan {
		switch kind {
		case "italic":
			sp.Italic = on
		case "underline":
			sp.Underline = on
		case "strike":
			sp.Strike = on
		case "code":
			sp.Code = on
		default:
			sp.Bold = on
		}
		return sp
	}
	return editRichSelection(text, s, e, func(selected []richChar) (func(document.RichSpan) document.RichSpan, bool) {
		allStyled := true
		for _, ch := range selected {
			if !unicode.IsSpace(ch.r) && !hasStyle(ch.sp) {
				allStyled = false
				break
			}
		}
		target := !allStyled
		return func(sp document.RichSpan) document.RichSpan { return setStyle(sp, target) }, true
	})
}

// applyRichSelectionAttr applies a colour, font, or size update to the visible
// text selected by [s,e) in text, returning the rebuilt text and selection.
func applyRichSelectionAttr(text string, s, e int, fn func(document.RichSpan) document.RichSpan) (string, int, int, bool) {
	return editRichSelection(text, s, e, func(_ []richChar) (func(document.RichSpan) document.RichSpan, bool) {
		return fn, true
	})
}

func editRichSelection(text string, s, e int, plan func(selected []richChar) (func(document.RichSpan) document.RichSpan, bool)) (string, int, int, bool) {
	lines := document.ParseRichPos(text)
	lineChars := make([][]richChar, len(lines))
	var selected []richChar
	anyVisible := false
	firstLine, firstOld := -1, -1
	lastLine, lastOld := -1, -1
	for li, ln := range lines {
		for _, sp := range ln.Spans {
			rs := []rune(sp.Text)
			for k, ch := range rs {
				old := sp.Start + k
				rc := richChar{ch, old, sp.RichSpan}
				lineChars[li] = append(lineChars[li], rc)
				if old < s || old >= e {
					continue
				}
				selected = append(selected, rc)
				if firstLine < 0 {
					firstLine, firstOld = li, old
				}
				lastLine, lastOld = li, old
				if !unicode.IsSpace(ch) {
					anyVisible = true
				}
			}
		}
	}
	if !anyVisible || firstLine < 0 {
		return text, s, e, false
	}
	update, ok := plan(selected)
	if !ok {
		return text, s, e, false
	}

	r := []rune(text)
	type builtLine struct {
		raw     string
		changed bool
		mapping map[int]int // old raw index -> offset in the rebuilt line
	}
	built := make([]builtLine, len(lines))
	for li, ln := range lines {
		raw := string(r[ln.Start:ln.End])
		chars := lineChars[li]
		changed := false
		for _, ch := range chars {
			if ch.old >= s && ch.old < e && !sameRichStyle(ch.sp, update(ch.sp)) {
				changed = true
				break
			}
		}
		if !changed {
			built[li] = builtLine{raw: raw}
			continue
		}
		// Apply the target style to every selected rune on this line.
		for i := range chars {
			if chars[i].old >= s && chars[i].old < e {
				chars[i].sp = update(chars[i].sp)
			}
		}
		prefix := string(r[ln.Start : ln.Start+ln.Prefix])
		var out []rune
		mapping := map[int]int{}
		for i := 0; i < len(chars); {
			j := i + 1
			for j < len(chars) && chars[j].sp.Link == chars[i].sp.Link {
				j++
			}
			emitRichRun(&out, chars[i:j], mapping)
			i = j
		}
		rawOut := prefix + string(out)
		// Mapping offsets are relative to the content; add the prefix.
		for old, off := range mapping {
			mapping[old] = off + ln.Prefix
		}
		built[li] = builtLine{raw: rawOut, changed: true, mapping: mapping}
	}

	var outRunes []rune
	lineStart := make([]int, len(lines))
	for li, bl := range built {
		lineStart[li] = len(outRunes)
		outRunes = append(outRunes, []rune(bl.raw)...)
		if li < len(lines)-1 {
			outRunes = append(outRunes, '\n')
		}
	}
	mapPos := func(li, old int) int {
		if built[li].changed {
			return lineStart[li] + built[li].mapping[old]
		}
		return lineStart[li] + old - lines[li].Start
	}
	ns := mapPos(firstLine, firstOld)
	ne := mapPos(lastLine, lastOld) + 1
	return string(outRunes), ns, ne, true
}

// sameRichStyle compares two spans' style (ignoring their text).
func sameRichStyle(a, b document.RichSpan) bool {
	return a.Bold == b.Bold && a.Italic == b.Italic && a.Underline == b.Underline &&
		a.Strike == b.Strike && a.Code == b.Code && a.Link == b.Link &&
		a.Color == b.Color && a.Font == b.Font && a.Size == b.Size
}

// emitRichRun writes a run of adjacent visible runes in canonical marker
// form, keeping a link's label under one [label](url) wrapper even when
// the label itself mixes emphasis. It records where each old raw rune
// landed in out.
func emitRichRun(out *[]rune, run []richChar, mapping map[int]int) {
	if len(run) == 0 {
		return
	}
	if link := run[0].sp.Link; link != "" {
		*out = append(*out, '[')
		for i := 0; i < len(run); {
			j := i + 1
			for j < len(run) && sameRichStyleIgnoringLink(run[i].sp, run[j].sp) {
				j++
			}
			st := run[i].sp
			st.Link = ""
			emitRichStyled(out, run[i:j], st, mapping)
			i = j
		}
		*out = append(*out, ']', '(')
		*out = append(*out, []rune(link)...)
		*out = append(*out, ')')
		return
	}
	for i := 0; i < len(run); {
		j := i + 1
		for j < len(run) && sameRichStyle(run[i].sp, run[j].sp) {
			j++
		}
		emitRichStyled(out, run[i:j], run[i].sp, mapping)
		i = j
	}
}

// sameRichStyleIgnoringLink compares two spans' styles except Link.
func sameRichStyleIgnoringLink(a, b document.RichSpan) bool {
	a.Link, b.Link = "", ""
	return sameRichStyle(a, b)
}

// emitRichStyled writes a run with its emphasis and code markers. Leading
// and trailing spaces stay outside emphasis markers (markers only open and
// close around visible words), while code spans keep their own padding.
func emitRichStyled(out *[]rune, run []richChar, st document.RichSpan, mapping map[int]int) {
	if len(run) == 0 {
		return
	}
	emph := st.Bold || st.Italic || st.Underline || st.Strike
	if emph && !st.Code {
		lead := 0
		for lead < len(run) && unicode.IsSpace(run[lead].r) {
			lead++
		}
		trail := len(run)
		for trail > lead && unicode.IsSpace(run[trail-1].r) {
			trail--
		}
		if lead > 0 || trail < len(run) {
			plain := document.RichSpan{}
			if lead > 0 {
				emitRichWrapped(out, run[:lead], plain, mapping)
			}
			if trail > lead {
				emitRichWrapped(out, run[lead:trail], st, mapping)
			}
			if trail < len(run) {
				emitRichWrapped(out, run[trail:], plain, mapping)
			}
			return
		}
	}
	emitRichWrapped(out, run, st, mapping)
}

func emitRichWrapped(out *[]rune, run []richChar, st document.RichSpan, mapping map[int]int) {
	switch {
	case st.Color != "":
		*out = append(*out, []rune("{c:"+st.Color+"}")...)
		st.Color = ""
		emitRichWrapped(out, run, st, mapping)
		*out = append(*out, []rune("{/c}")...)
	case st.Font != "":
		*out = append(*out, []rune("{f:"+st.Font+"}")...)
		st.Font = ""
		emitRichWrapped(out, run, st, mapping)
		*out = append(*out, []rune("{/f}")...)
	case st.Size > 0:
		*out = append(*out, []rune("{s:"+document.FormatNum(st.Size)+"}")...)
		st.Size = 0
		emitRichWrapped(out, run, st, mapping)
		*out = append(*out, []rune("{/s}")...)
	case st.Strike:
		*out = append(*out, '~', '~')
		st.Strike = false
		emitRichWrapped(out, run, st, mapping)
		*out = append(*out, '~', '~')
	case st.Bold:
		*out = append(*out, '*', '*')
		st.Bold = false
		emitRichWrapped(out, run, st, mapping)
		*out = append(*out, '*', '*')
	case st.Italic:
		*out = append(*out, '*')
		st.Italic = false
		emitRichWrapped(out, run, st, mapping)
		*out = append(*out, '*')
	case st.Underline:
		*out = append(*out, '_', '_')
		st.Underline = false
		emitRichWrapped(out, run, st, mapping)
		*out = append(*out, '_', '_')
	case st.Code:
		var b strings.Builder
		for _, c := range run {
			b.WriteRune(c.r)
		}
		txt := b.String()
		n := 1
		longest := 0
		cur := 0
		for _, c := range txt {
			if c == '`' {
				cur++
				longest = max(longest, cur)
			} else {
				cur = 0
			}
		}
		n = max(1, longest+1)
		pad := strings.HasPrefix(txt, "`") || strings.HasSuffix(txt, "`") ||
			strings.HasPrefix(txt, " ") && strings.HasSuffix(txt, " ") && strings.TrimSpace(txt) != ""
		for i := 0; i < n; i++ {
			*out = append(*out, '`')
		}
		if pad {
			*out = append(*out, ' ')
		}
		for _, c := range run {
			mapping[c.old] = len(*out)
			*out = append(*out, c.r)
		}
		if pad {
			*out = append(*out, ' ')
		}
		for i := 0; i < n; i++ {
			*out = append(*out, '`')
		}
	default:
		for _, c := range run {
			mapping[c.old] = len(*out)
			*out = append(*out, c.r)
		}
	}
}

// richKind is a line's list marker kind and the text after it.
func richKind(line string) (document.LineKind, string) {
	ls := document.ParseRich(line)
	if len(ls) == 0 || ls[0].Kind == document.PlainLine {
		return document.PlainLine, line
	}
	for _, p := range []string{"[ ] ", "[x] ", "[X] ", "- ", "* ", "• "} {
		if strings.HasPrefix(line, p) {
			return ls[0].Kind, line[len(p):]
		}
	}
	return ls[0].Kind, strings.TrimLeft(line, "[]xX-*• ")
}
