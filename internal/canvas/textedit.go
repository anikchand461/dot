package canvas

import (
	"image"
	"image/color"
	"math"
	"strings"
	"time"
	"unicode"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"

	"dot/internal/document"
)

const (
	editPlaceholder        = "Type something…"
	editPlaceholderCompact = "Type here…"
	richSyntaxTip          = "Tip:  **bold**  *italic*  __underline__  ~~strike~~  `code`  [link](url)  - list  [ ] task  # title  ## subtitle  / commands"
	richSyntaxTipCompact   = "Tip: **bold**  *italic*  __underline__"
)

var richHintColor = color.NRGBA{0x90, 0x90, 0x98, 0xa8}

func richHintColorFor(bg color.NRGBA, compact bool) color.NRGBA {
	if !compact {
		return richHintColor
	}
	if document.IsDark(bg) {
		return color.NRGBA{0xd8, 0xd8, 0xe0, 0xff}
	}
	return color.NRGBA{0x5f, 0x5f, 0x68, 0xff}
}

// layoutRichEditor lays out, draws and handles pointer input for the
// formatted text box being edited. The widget.Editor still supplies key,
// IME and clipboard handling; its text is painted transparently and the
// words are drawn richly underneath, with the markers hidden.
func (c *Canvas) layoutRichEditor(gtx layout.Context, te *textEdit, at f32.Point) {
	sh := Shaper()
	fontAttr := FontAttr(te.family, te.bold, te.italic)

	transparent := func() op.CallOp {
		m := op.Record(gtx.Ops)
		paint.ColorOp{Color: color.NRGBA{}}.Add(gtx.Ops)
		return m.Stop()
	}
	noText, noSel := transparent(), transparent()
	before := c.editor.Text()
	c.richKeys(gtx)
	_, prevSelEnd := c.editor.Selection()
	c.editor.Alignment = text.Start
	c.editor.LineHeightScale = 1.15
	if te.wrap > 0 {
		c.editor.WrapPolicy = text.WrapWords
	}
	if gtx.Constraints.Min.X < 1 {
		gtx.Constraints.Min.X = 1
	}
	if h := int(math.Ceil(float64(te.size * 1.15 * 1.08 * c.scale))); gtx.Constraints.Min.Y < h {
		gtx.Constraints.Min.Y = h
	}
	c.editor.Layout(gtx, sh, GioFont(te.family, te.bold, te.italic),
		unit.Sp(te.size*c.scale/gtx.Metric.PxPerSp), noText, noSel)

	txt := c.editor.Text()
	placeholder, placeholderSize := editPlaceholder, te.size
	if c.CompactText {
		placeholder = editPlaceholderCompact
		placeholderSize = min(te.size, 18)
	}
	if txt != before { // typing or editing the rich box's markdown
		c.typedAt = gtx.Now
		if !c.ReadOnly && len([]rune(txt)) > len([]rune(before)) {
			if updated := c.applySmartTypography(); updated != "" {
				txt = updated
			}
		}
	}
	key := txt + "\x00" + fontAttr + "\x00" + document.FormatNum(te.size) + "\x00" + document.FormatNum(te.wrap) +
		"\x00" + document.NormalizeAlign(te.align) + "\x00" + document.FormatNum(te.lineHeight)
	if te.underline {
		key += "\x00underline"
	}
	if te.layKey != key {
		te.lay = LayoutRichEditStyled(txt, fontAttr, te.size, te.wrap, MeasureLine, RichStyle{
			Underline:  te.underline,
			Align:      te.align,
			LineHeight: te.lineHeight,
		})
		te.layKey = key
	}
	lay := te.lay

	dispW, dispH := lay.W, lay.H
	if txt == "" {
		pw, ph := measureText(fontAttr, placeholderSize, placeholder)
		if pw > dispW {
			dispW = pw
		}
		if ph > dispH {
			dispH = ph
		}
	}
	if dispH <= 0 {
		dispH = lay.LineH
	}
	if dispW <= 0 {
		dispW = 1
	}
	box := image.Rect(0, 0, int(math.Ceil(float64(dispW*c.scale))), int(math.Ceil(float64(dispH*c.scale))))
	box = box.Inset(-gtx.Dp(4))
	c.editRect = box.Add(image.Pt(int(at.X), int(at.Y)))

	// Pointer: the rich box handles clicks and drags itself so the caret
	// lands on the visible words, not the hidden markers.
	c.richEditorPointer(gtx, te, at, lay, prevSelEnd)

	selStart, selEnd := c.editor.Selection()
	rawLen := len(lay.Stops) - 1
	caret := max(0, min(selStart, rawLen))
	c.updateSlash(te, selStart, selEnd)
	if te.blinkAt.IsZero() || te.blinkText != txt || te.blinkCaret != caret {
		te.blinkAt, te.blinkText, te.blinkCaret = gtx.Now, txt, caret
	}
	showCaret := false
	if gtx.Focused(&c.editor) {
		dt := gtx.Now.Sub(te.blinkAt)
		if dt < 10*time.Second {
			showCaret = dt%time.Second < time.Second/2
			gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(time.Second/2 - dt%(time.Second/2))})
		} else {
			showCaret = true
		}
	}

	// Selection highlight, in screen px.
	if selStart != selEnd {
		a, b := selStart, selEnd
		if a > b {
			a, b = b, a
		}
		selCol := color.NRGBA{Accent.R, Accent.G, Accent.B, 0x60}
		for _, r := range lay.selectionRects(a, b) {
			rect := image.Rect(
				int(math.Floor(float64(at.X+r.MinX*c.scale))),
				int(math.Floor(float64(at.Y+r.MinY*c.scale))),
				int(math.Ceil(float64(at.X+r.MaxX*c.scale))),
				int(math.Ceil(float64(at.Y+r.MaxY*c.scale))),
			)
			paint.FillShape(gtx.Ops, selCol, clip.Rect(rect).Op())
		}
	}

	// The rich words, bullets and checkboxes, then the placeholder if empty.
	t := op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(c.scale, c.scale)).Offset(at)).Push(gtx.Ops)
	drawRichLayout(gtx.Ops, lay.RichLayout, te.size, fontAttr, te.color, sh, te.lineHeight)
	if txt == "" {
		drawPtLabel(gtx.Ops, sh, fontAttr, placeholderSize, placeholder, richHintColorFor(te.page.Background.Color, c.CompactText))
	}
	t.Pop()

	// Caret, in screen px above the text.
	if showCaret {
		if x, y0, y1, ok := lay.caretBox(caret); ok {
			cx := int(math.Round(float64(at.X + x*c.scale)))
			top := int(math.Round(float64(at.Y + y0*c.scale)))
			bot := int(math.Round(float64(at.Y + y1*c.scale)))
			w := max(1, gtx.Dp(1))
			paint.FillShape(gtx.Ops, te.color, clip.Rect{Min: image.Pt(cx, top), Max: image.Pt(cx+w, bot)}.Op())
		}
	}

	// Focus outline around the box.
	outlineWidth := float32(1)
	if c.CompactText {
		outlineWidth = float32(gtx.Dp(2))
	}
	paint.FillShape(gtx.Ops, Accent, clip.Stroke{
		Path:  clip.UniformRRect(c.editRect, gtx.Dp(3)).Path(gtx.Ops),
		Width: outlineWidth,
	}.Op())

	// The syntax hints live in a small tip below the empty box instead of
	// in the placeholder, so they vanish as soon as writing starts.
	if txt == "" {
		c.drawRichSyntaxTip(gtx, te, at, dispH)
	}

	// The "/" command menu, above the box's own decorations.
	if te.slashOn {
		c.drawSlashMenu(gtx, te, at, lay, caret)
		te.selBarBox = image.Rectangle{}
		te.selBarRects = te.selBarRects[:0]
	} else if selStart != selEnd && !c.ReadOnly {
		c.drawSelectionBar(gtx, te, at, lay, selStart, selEnd)
	} else {
		te.selBarBox = image.Rectangle{}
		te.selBarRects = te.selBarRects[:0]
	}

	// Topmost pointer area of the box (for the next frame's hit test).
	area := clip.Rect(c.editRect).Push(gtx.Ops)
	pointer.CursorText.Add(gtx.Ops)
	event.Op(gtx.Ops, &c.editPointer)
	area.Pop()
}

// richKeys handles the keys whose meaning changes because the markers are
// hidden: Enter continues a bullet or task on the new line, and Backspace
// removes a line's marker instead of a hidden character of it.
func (c *Canvas) richKeys(gtx layout.Context) {
	if c.ReadOnly {
		return
	}
	// While the "/" menu is open, the arrows pick a command and Enter
	// applies it, instead of moving the caret or starting a new line.
	if te := c.editing; te != nil && te.slashOn {
		for {
			ev, ok := gtx.Event(
				key.Filter{Focus: &c.editor, Name: key.NameUpArrow},
				key.Filter{Focus: &c.editor, Name: key.NameDownArrow},
				key.Filter{Focus: &c.editor, Name: key.NameEnter, Optional: key.ModShift},
				key.Filter{Focus: &c.editor, Name: key.NameReturn, Optional: key.ModShift},
			)
			if !ok {
				break
			}
			e, ok := ev.(key.Event)
			if !ok || e.State != key.Press || !gtx.Focused(&c.editor) {
				continue
			}
			switch e.Name {
			case key.NameUpArrow:
				te.slashSel = (te.slashSel + len(slashItems) - 1) % len(slashItems)
			case key.NameDownArrow:
				te.slashSel = (te.slashSel + 1) % len(slashItems)
			default:
				c.chooseSlash(te, te.slashSel)
			}
		}
	}
	for {
		ev, ok := gtx.Event(
			key.Filter{Focus: &c.editor, Name: key.NameEnter, Optional: key.ModShift},
			key.Filter{Focus: &c.editor, Name: key.NameReturn, Optional: key.ModShift},
		)
		if !ok {
			break
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press || !gtx.Focused(&c.editor) {
			continue
		}
		c.richEnter()
	}
	for {
		ev, ok := gtx.Event(key.Filter{Focus: &c.editor, Name: key.NameDeleteBackward})
		if !ok {
			break
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press || !gtx.Focused(&c.editor) {
			continue
		}
		c.richBackspace()
	}
	for {
		ev, ok := gtx.Event(key.Filter{Focus: &c.editor, Name: key.NameTab, Optional: key.ModShift})
		if !ok {
			break
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press || !gtx.Focused(&c.editor) {
			continue
		}
		delta := 1
		if e.Modifiers.Contain(key.ModShift) {
			delta = -1
		}
		c.richIndent(delta)
	}
	for _, sc := range []struct {
		name  key.Name
		align string
	}{{"L", "left"}, {"E", "center"}, {"R", "right"}, {"J", "justify"}} {
		for {
			ev, ok := gtx.Event(key.Filter{Focus: &c.editor, Name: sc.name, Required: key.ModShortcut | key.ModShift})
			if !ok {
				break
			}
			e, ok := ev.(key.Event)
			if ok && e.State == key.Press && gtx.Focused(&c.editor) {
				c.SetTextAlign(sc.align)
			}
		}
	}
	for {
		ev, ok := gtx.Event(key.Filter{Focus: &c.editor, Name: "X", Required: key.ModShortcut | key.ModShift})
		if !ok {
			break
		}
		e, ok := ev.(key.Event)
		if ok && e.State == key.Press && gtx.Focused(&c.editor) {
			c.applyInlineRichToggle("strike")
		}
	}
	for {
		ev, ok := gtx.Event(key.Filter{Focus: &c.editor, Name: "E", Required: key.ModShortcut})
		if !ok {
			break
		}
		e, ok := ev.(key.Event)
		if ok && e.State == key.Press && gtx.Focused(&c.editor) && !e.Modifiers.Contain(key.ModShift) {
			c.applyInlineRichToggle("code")
		}
	}
}

// richEnter splits the line at the selection, giving a bullet or task line
// the same kind of marker on the new line (a ticked task starts open).
func (c *Canvas) richEnter() {
	txt := c.editor.Text()
	r := []rune(txt)
	start, end := c.editor.Selection()
	a, b := min(start, end), max(start, end)
	a, b = max(0, min(a, len(r))), max(0, min(b, len(r)))
	ls, le := lineBounds(txt, a)
	marker, prefix, marked := document.ContinueMarker(string(r[ls:le]))
	if marked && b <= ls+prefix { // caret inside or right before the hidden marker
		a, b = ls+prefix, ls+prefix
		c.editor.SetCaret(a, b)
	}
	ins := "\n"
	if marked {
		ins += marker
	}
	c.editor.Insert(ins)
}

// richBackspace removes a marked line's hidden marker as one step when the
// caret is at the start of its text. On an empty item after another line it
// also joins that line, taking the new empty marker away.
func (c *Canvas) richBackspace() {
	txt := c.editor.Text()
	r := []rune(txt)
	start, end := c.editor.Selection()
	if start != end {
		c.editor.Delete(-1)
		return
	}
	pos := max(0, min(start, len(r)))
	if pos == 0 {
		c.editor.Delete(-1)
		return
	}
	ls, le := lineBounds(txt, pos)
	prefix := document.HiddenPrefix(string(r[ls:le]))
	if prefix > 0 && pos == ls+prefix {
		if strings.TrimSpace(string(r[ls+prefix:le])) == "" && ls > 0 {
			c.editor.SetCaret(le, le)
			c.editor.Delete(-(le - (ls - 1)))
		} else {
			c.editor.SetCaret(pos, pos)
			c.editor.Delete(-prefix)
		}
		return
	}
	c.editor.Delete(-1)
}

// richEditorPointer maps pointer presses, drags and multi-clicks onto the
// source text through the rich layout.
func (c *Canvas) richEditorPointer(gtx layout.Context, te *textEdit, at f32.Point, lay RichEditLayout, selEnd int) {
	local := func(p f32.Point) f32.Point {
		return f32.Pt((p.X-at.X)/c.scale, (p.Y-at.Y)/c.scale)
	}
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &c.editPointer, Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel})
		if !ok {
			break
		}
		e, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		switch e.Kind {
		case pointer.Press:
			if te.slashOn { // a click on the "/" menu's rows is its own
				p := image.Pt(int(e.Position.X), int(e.Position.Y))
				onMenu := false
				for _, r := range te.slashRects {
					if p.In(r) {
						onMenu = true
						break
					}
				}
				if onMenu {
					break // skip caret placement; the menu handles the click
				}
			}
			if len(te.selBarRects) > 0 {
				p := image.Pt(int(e.Position.X), int(e.Position.Y))
				for _, r := range te.selBarRects {
					if p.In(r) {
						return
					}
				}
			}
			if e.Source == pointer.Mouse && e.Buttons&pointer.ButtonPrimary == 0 {
				continue
			}
			idx := lay.caretAt(local(e.Position))
			gtx.Execute(key.FocusCmd{Tag: &c.editor})
			if !c.ReadOnly {
				gtx.Execute(key.SoftKeyboardCmd{Show: true})
			}
			te.blinkAt, te.blinkText, te.blinkCaret = gtx.Now, c.editor.Text(), idx
			if gtx.Now.Sub(te.clickAt) <= 500*time.Millisecond &&
				math.Hypot(float64(e.Position.X-te.clickPos.X), float64(e.Position.Y-te.clickPos.Y)) <= float64(gtx.Dp(6)) {
				te.clicks++
			} else {
				te.clicks = 1
			}
			te.clickAt, te.clickPos = gtx.Now, e.Position
			if e.Modifiers.Contain(key.ModShift) {
				c.editor.SetCaret(idx, selEnd)
				te.anchor, te.selecting = selEnd, false
				break
			}
			switch {
			case te.clicks == 2:
				a, b := wordBounds(c.editor.Text(), idx)
				c.editor.SetCaret(b, a)
				te.selecting = false
			case te.clicks >= 3:
				a, b := lineBounds(c.editor.Text(), idx)
				c.editor.SetCaret(b, a)
				te.selecting = false
			default:
				c.editor.SetCaret(idx, idx)
				te.anchor, te.selecting = idx, true
			}
		case pointer.Drag:
			if !te.selecting {
				continue
			}
			idx := lay.caretAt(local(e.Position))
			c.editor.SetCaret(idx, te.anchor)
			te.blinkAt, te.blinkText, te.blinkCaret = gtx.Now, c.editor.Text(), idx
		case pointer.Release, pointer.Cancel:
			te.selecting = false
		}
	}
}

// drawRichSyntaxTip draws the syntax onboarding tip below an empty
// rich text box.
func (c *Canvas) drawRichSyntaxTip(gtx layout.Context, te *textEdit, at f32.Point, dispH float32) {
	tipPx := float32(gtx.Dp(13))
	tipText := richSyntaxTip
	maxWidth := 1 << 20
	wrap := text.WrapHeuristically
	radius := unit.Dp(6)
	if c.CompactText {
		tipPx = float32(gtx.Dp(13))
		tipText = richSyntaxTipCompact
		maxWidth = max(1, c.view.X-2*gtx.Dp(8))
		wrap = text.WrapWords
		radius = 8
	}
	size := unit.Sp(tipPx / gtx.Metric.PxPerSp)
	sh := Shaper()
	font := GioFont("Sans", false, false)

	isDark := document.IsDark(te.page.Background.Color)
	// Fully opaque, adaptive text color for readability.
	tipFg := color.NRGBA{0x3a, 0x3a, 0x40, 0xff}
	if isDark {
		tipFg = color.NRGBA{0xd8, 0xd8, 0xe0, 0xff}
	}

	cm := op.Record(gtx.Ops)
	paint.ColorOp{Color: tipFg}.Add(gtx.Ops)
	col := cm.Stop()
	lgtx := layout.Context{
		Ops:         gtx.Ops,
		Metric:      gtx.Metric,
		Constraints: layout.Constraints{Max: image.Pt(maxWidth, 1<<20)},
	}
	m := op.Record(gtx.Ops)
	label := widget.Label{LineHeightScale: 1.2, WrapPolicy: wrap}
	dims := label.Layout(lgtx, sh, font, size, tipText, col)
	call := m.Stop()

	padX, padY := gtx.Dp(10), gtx.Dp(6)
	if c.CompactText {
		padX, padY = gtx.Dp(8), gtx.Dp(5)
	}
	w, h := dims.Size.X+2*padX, dims.Size.Y+2*padY
	x := int(at.X)
	y := int(at.Y + dispH*c.scale + float32(gtx.Dp(8)))
	if x+w > c.view.X-gtx.Dp(4) {
		x = max(gtx.Dp(4), c.view.X-w-gtx.Dp(4))
	}
	if y+h > c.view.Y-gtx.Dp(4) {
		y = int(at.Y) - h - gtx.Dp(8)
	}
	y = max(gtx.Dp(4), y)
	// More visible background with a subtle border.
	tipBg := color.NRGBA{0x00, 0x00, 0x00, 0x1a}
	tipBorder := color.NRGBA{0x00, 0x00, 0x00, 0x2a}
	if c.CompactText {
		if isDark {
			tipBg = color.NRGBA{0x20, 0x20, 0x28, 0xf0}
			tipBorder = color.NRGBA{0xff, 0xff, 0xff, 0x38}
		} else {
			tipBg = color.NRGBA{0xff, 0xff, 0xff, 0xe8}
			tipBorder = color.NRGBA{0x00, 0x00, 0x00, 0x24}
		}
	} else if isDark {
		tipBg = color.NRGBA{0xff, 0xff, 0xff, 0x20}
		tipBorder = color.NRGBA{0xff, 0xff, 0xff, 0x30}
	}
	rect := image.Rect(0, 0, w, h)
	off := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
	// Background
	paint.FillShape(gtx.Ops, tipBg, clip.UniformRRect(rect, gtx.Dp(radius)).Op(gtx.Ops))
	// Border
	paint.FillShape(gtx.Ops, tipBorder, clip.Stroke{
		Path:  clip.UniformRRect(rect, gtx.Dp(radius)).Path(gtx.Ops),
		Width: float32(gtx.Dp(1)),
	}.Op())
	inner := op.Offset(image.Pt(padX, padY)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	inner.Pop()
	off.Pop()
}

// drawPtLabel draws a single line of text in pt units at the ops origin.
func drawPtLabel(ops *op.Ops, sh *text.Shaper, fontAttr string, size float32, s string, col color.NRGBA) {
	gtx := layout.Context{
		Ops:         ops,
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Constraints{Max: image.Pt(1<<20, 1<<20)},
	}
	fam, b, i := ParseFont(fontAttr)
	m := op.Record(ops)
	paint.ColorOp{Color: col}.Add(ops)
	c := m.Stop()
	widget.Label{LineHeightScale: 1.15}.Layout(gtx, sh, GioFont(fam, b, i), unit.Sp(size), s, c)
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '\'' || r == '’' || r == '_'
}

// wordBounds returns the rune range of the word at idx.
func wordBounds(text string, idx int) (int, int) {
	r := []rune(text)
	idx = max(0, min(idx, len(r)))
	if idx == len(r) || !isWordRune(r[idx]) {
		if idx > 0 && isWordRune(r[idx-1]) {
			idx--
		} else {
			return idx, idx
		}
	}
	a, b := idx, idx+1
	for a > 0 && isWordRune(r[a-1]) {
		a--
	}
	for b < len(r) && isWordRune(r[b]) {
		b++
	}
	return a, b
}

// lineBounds returns the rune range of the source line at idx.
func lineBounds(text string, idx int) (int, int) {
	r := []rune(text)
	idx = max(0, min(idx, len(r)))
	a, b := idx, idx
	for a > 0 && r[a-1] != '\n' {
		a--
	}
	for b < len(r) && r[b] != '\n' {
		b++
	}
	return a, b
}

// slashItems and slashMarks: the "/" menu's commands and the marker each
// one writes into the line, so a choice renders exactly like typing the
// marker would (an empty marker gives a plain paragraph).
var slashItems = []string{"Title  (#)", "Subtitle  (##)", "Paragraph", "Bullet list  (-)", "Checklist  ([ ])", "Heading 3  (###)", "Quote  (>)"}
var slashMarks = []string{"# ", "## ", "", "- ", "[ ] ", "### ", "> "}

// SlashOpen reports whether the "/" command menu is open in the text box.
func (c *Canvas) SlashOpen() bool { return c.editing != nil && c.editing.slashOn }

// CloseSlash closes the "/" command menu, keeping the text box open.
func (c *Canvas) CloseSlash() {
	if c.editing != nil {
		c.editing.slashOn = false
	}
}

// slashContext finds a slash immediately before the caret and the source
// line containing it. The slash can be anywhere in the line, not just on a
// line of its own.
func slashContext(txt string, caret int) (slash, lineStart, lineEnd int, ok bool) {
	r := []rune(txt)
	caret = max(0, min(caret, len(r)))
	if caret == 0 || r[caret-1] != '/' {
		return 0, 0, 0, false
	}
	lineStart, lineEnd = lineBounds(txt, caret)
	slash = caret - 1
	if slash < lineStart || slash >= lineEnd {
		return 0, 0, 0, false
	}
	return slash, lineStart, lineEnd, true
}

// updateSlash opens the "/" menu as soon as the caret is immediately after
// a typed slash, on any line, and closes it when that is no longer true.
func (c *Canvas) updateSlash(te *textEdit, start, end int) {
	if !te.rich || c.ReadOnly || start != end {
		te.slashOn = false
		return
	}
	if _, _, _, ok := slashContext(c.editor.Text(), start); !ok {
		te.slashOn = false
		return
	}
	if !te.slashOn {
		te.slashOn, te.slashSel = true, 0
	}
}

// chooseSlash applies menu item i to the current line. It removes the slash
// and any existing line marker, then puts the chosen marker at the start of
// the line so the other text is preserved.
func (c *Canvas) chooseSlash(te *textEdit, i int) {
	te.slashOn = false
	if i < 0 || i >= len(slashMarks) {
		return
	}
	txt := c.editor.Text()
	start, end := c.editor.Selection()
	if start != end {
		return
	}
	r := []rune(txt)
	caret := max(0, min(start, len(r)))
	slash, ls, le, ok := slashContext(txt, caret)
	if !ok {
		return // the line changed; there is no slash to replace
	}
	prefix := document.HiddenPrefix(string(r[ls:le]))
	contentStart := ls + prefix
	if slash < contentStart {
		return // the slash is part of the existing marker, not a command
	}
	line := slashMarks[i] + string(r[contentStart:slash]) + string(r[slash+1:le])
	c.editor.SetCaret(le, ls)
	c.editor.Insert(line)
}

// drawSlashMenu draws the "/" command menu under the caret and takes its
// pointer input. The rows are kept in screen coordinates for hit tests.
func (c *Canvas) drawSlashMenu(gtx layout.Context, te *textEdit, at f32.Point, lay RichEditLayout, caret int) {
	// A click on a row chooses it; a click anywhere else dismisses the menu.
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &c.slashPointer, Kinds: pointer.Press})
		if !ok {
			break
		}
		e, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		p := image.Pt(int(e.Position.X), int(e.Position.Y))
		chosen := -1
		for i, r := range te.slashRects {
			if p.In(r) {
				chosen = i
				break
			}
		}
		if chosen >= 0 {
			c.chooseSlash(te, chosen)
		} else {
			te.slashOn = false
		}
	}
	if !te.slashOn {
		return
	}
	x, _, y1, ok := lay.caretBox(caret)
	if !ok {
		te.slashOn = false
		return
	}
	pad, rowH, w := gtx.Dp(4), gtx.Dp(30), gtx.Dp(210)
	h := pad*2 + rowH*len(slashItems)
	mx := max(gtx.Dp(4), min(int(at.X+x*c.scale), c.view.X-w-gtx.Dp(4)))
	my := max(gtx.Dp(4), min(int(at.Y+y1*c.scale)+gtx.Dp(6), c.view.Y-h-gtx.Dp(4)))
	menu := image.Rect(mx, my, mx+w, my+h)
	dark := document.IsDark(te.page.Background.Color)
	bg, fg := color.NRGBA{0xff, 0xff, 0xff, 0xf2}, color.NRGBA{0x20, 0x20, 0x26, 0xff}
	if dark {
		bg, fg = color.NRGBA{0x28, 0x28, 0x30, 0xf2}, color.NRGBA{0xf0, 0xf0, 0xf4, 0xff}
	}
	paint.FillShape(gtx.Ops, bg, clip.UniformRRect(menu, gtx.Dp(8)).Op(gtx.Ops))
	sh := Shaper()
	te.slashRects = te.slashRects[:0]
	for i, label := range slashItems {
		r := image.Rect(mx+pad, my+pad+i*rowH, mx+w-pad, my+pad+(i+1)*rowH)
		te.slashRects = append(te.slashRects, r)
		col := fg
		if i == te.slashSel {
			paint.FillShape(gtx.Ops, Accent, clip.UniformRRect(r, gtx.Dp(6)).Op(gtx.Ops))
			col = color.NRGBA{0xff, 0xff, 0xff, 0xff}
		}
		cm := op.Record(gtx.Ops)
		paint.ColorOp{Color: col}.Add(gtx.Ops)
		call := cm.Stop()
		lgtx := layout.Context{Ops: gtx.Ops, Metric: gtx.Metric, Constraints: layout.Constraints{Max: r.Size()}}
		off := op.Offset(r.Min.Add(image.Pt(gtx.Dp(8), (rowH-gtx.Dp(20))/2))).Push(gtx.Ops)
		widget.Label{LineHeightScale: 1, MaxLines: 1}.Layout(lgtx, sh, GioFont("Sans", i < 2, false), unit.Sp(14), label, call)
		off.Pop()
	}
	// The menu takes its own pointer area, so rows outside the text box
	// can be clicked too.
	area := clip.Rect(menu).Push(gtx.Ops)
	event.Op(gtx.Ops, &c.slashPointer)
	area.Pop()
}

// richIndent indents or unindents the current list/task line by delta levels.
func (c *Canvas) richIndent(delta int) {
	txt := c.editor.Text()
	r := []rune(txt)
	start, end := c.editor.Selection()
	a, b := min(start, end), max(start, end)
	a, b = max(0, min(a, len(r))), max(0, min(b, len(r)))
	ls, le := lineBounds(txt, a)
	next, d := document.IndentLine(string(r[ls:le]), delta)
	if d == 0 {
		return
	}
	c.editor.SetCaret(le, ls)
	c.editor.Insert(next)
	na := max(ls, a+d)
	nb := max(ls, b+d)
	c.editor.SetCaret(na, nb)
}

// applySmartTypography replaces common ASCII sequences (->, <-, ..., -- )
// right before the caret with their typographic equivalents.
func (c *Canvas) applySmartTypography() string {
	start, end := c.editor.Selection()
	if start != end {
		return ""
	}
	txt := c.editor.Text()
	r := []rune(txt)
	pos := max(0, min(start, len(r)))
	type rule struct {
		seq  string
		repl string
		minP int // minimum offset from line start
	}
	ls, _ := lineBounds(txt, pos)
	linePos := pos - ls
	for _, rl := range []rule{
		{"...", "…", 3},
		{"->", "→", 2},
		{"<-", "←", 2},
		{"-- ", "— ", 4}, // requires at least 1 char before "-- " so "- " bullets & "---" stay safe
	} {
		sr := []rune(rl.seq)
		n := len(sr)
		if pos < n || linePos < rl.minP {
			continue
		}
		if rl.seq == "-- " && pos-n > ls && r[pos-n-1] == '-' {
			continue
		}
		if string(r[pos-n:pos]) == rl.seq {
			c.editor.SetCaret(pos, pos-n)
			c.editor.Insert(rl.repl)
			return c.editor.Text()
		}
	}
	return ""
}

// applyInlineRichToggle toggles an inline style ("bold", "italic", "underline",
// "strike", "code") on the current text selection.
func (c *Canvas) applyInlineRichToggle(kind string) bool {
	te := c.editing
	if te == nil || !te.rich {
		return false
	}
	start, end := c.editor.Selection()
	a, b := min(start, end), max(start, end)
	if a >= b {
		return false
	}
	next, ns, ne, ok := formatRichSelection(c.editor.Text(), a, b, kind)
	if !ok {
		return false
	}
	c.editor.SetText(next)
	c.editor.SetCaret(ns, ne)
	te.focus = true
	return true
}

// toggleSelectionMarker wraps or unwraps the selected text with marker
// (e.g., "**", "*", "__", "~~", "`").
func (c *Canvas) toggleSelectionMarker(marker string) {
	switch marker {
	case "**":
		if c.applyInlineRichToggle("bold") {
			return
		}
	case "*":
		if c.applyInlineRichToggle("italic") {
			return
		}
	case "__":
		if c.applyInlineRichToggle("underline") {
			return
		}
	case "~~":
		if c.applyInlineRichToggle("strike") {
			return
		}
	case "`":
		if c.applyInlineRichToggle("code") {
			return
		}
	}
	txt := c.editor.Text()
	r := []rune(txt)
	start, end := c.editor.Selection()
	a, b := min(start, end), max(start, end)
	a, b = max(0, min(a, len(r))), max(0, min(b, len(r)))
	if a >= b {
		return
	}
	mr := []rune(marker)
	ml := len(mr)
	sel := string(r[a:b])
	// If already wrapped inside or immediately outside [a, b), unwrap it.
	if len([]rune(sel)) >= 2*ml && strings.HasPrefix(sel, marker) && strings.HasSuffix(sel, marker) {
		inner := string([]rune(sel)[ml : len([]rune(sel))-ml])
		c.editor.SetCaret(b, a)
		c.editor.Insert(inner)
		c.editor.SetCaret(a, a+len([]rune(inner)))
		return
	}
	if a >= ml && b+ml <= len(r) && string(r[a-ml:a]) == marker && string(r[b:b+ml]) == marker {
		c.editor.SetCaret(b+ml, a-ml)
		c.editor.Insert(sel)
		c.editor.SetCaret(a-ml, b-ml)
		return
	}
	c.editor.SetCaret(b, a)
	c.editor.Insert(marker + sel + marker)
	c.editor.SetCaret(a+ml, b+ml)
}

// drawSelectionBar draws a floating formatting pill below the active text
// selection for one-click inline styles, alignment, and text colour.
func (c *Canvas) drawSelectionBar(gtx layout.Context, te *textEdit, at f32.Point, lay RichEditLayout, selStart, selEnd int) {
	type barBtn struct {
		label  string
		marker string
		align  string
		bold   bool
		italic bool
	}
	btns := []barBtn{
		{label: "B", marker: "**", bold: true},
		{label: "I", marker: "*", italic: true},
		{label: "U", marker: "__"},
		{label: "S", marker: "~~"},
		{label: "</>", marker: "`"},
		{label: "L", align: "left"},
		{label: "C", align: "center"},
		{label: "R", align: "right"},
		{label: "J", align: "justify"},
	}
	swatches := []color.NRGBA{
		te.color,
		{0x2b, 0x7a, 0xff, 0xff}, // blue
		{0xe5, 0x39, 0x35, 0xff}, // red
		{0x2e, 0xa0, 0x43, 0xff}, // green
		{0xf5, 0x9e, 0x0b, 0xff}, // amber
		{0x9c, 0x27, 0xb0, 0xff}, // purple
		{0x00, 0xac, 0xc1, 0xff}, // teal
	}

	// Handle clicks from the previous frame's pill rects.
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &c.selBarPointer, Kinds: pointer.Press})
		if !ok {
			break
		}
		e, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		p := image.Pt(int(e.Position.X), int(e.Position.Y))
		for i, r := range te.selBarRects {
			if !p.In(r) {
				continue
			}
			if i < len(btns) {
				b := btns[i]
				if b.marker != "" {
					c.toggleSelectionMarker(b.marker)
				} else if b.align != "" {
					c.SetTextAlign(b.align)
				}
			} else if si := i - len(btns); si >= 0 && si < len(swatches) {
				col := swatches[si]
				hex := document.ColorString(col)
				c.applySelectionSpanUpdate(func(sp document.RichSpan) document.RichSpan {
					if col == te.color {
						sp.Color = ""
					} else {
						sp.Color = hex
					}
					return sp
				})
			}
			gtx.Execute(key.FocusCmd{Tag: &c.editor})
			break
		}
	}

	a, b := min(selStart, selEnd), max(selStart, selEnd)
	rects := lay.selectionRects(a, b)
	if len(rects) == 0 {
		te.selBarBox = image.Rectangle{}
		te.selBarRects = te.selBarRects[:0]
		return
	}
	first := rects[0]
	last := rects[len(rects)-1]
	btnW, btnH, pad := gtx.Dp(26), gtx.Dp(26), gtx.Dp(4)
	rowGap := gtx.Dp(2)
	swH := gtx.Dp(22)
	barW := pad*2 + len(btns)*btnW
	barH := pad*2 + btnH + rowGap + swH
	cx := int(at.X + (first.MinX+first.MaxX)*0.5*c.scale)
	bx := max(gtx.Dp(4), min(cx-barW/2, c.view.X-barW-gtx.Dp(4)))
	// Place below the selection so it never collides with the textbox toolbar above.
	by := int(at.Y+last.MaxY*c.scale) + gtx.Dp(8)
	if by > c.view.Y-barH-gtx.Dp(4) {
		by = max(gtx.Dp(4), int(at.Y+first.MinY*c.scale)-barH-gtx.Dp(8))
	}
	bar := image.Rect(bx, by, bx+barW, by+barH)
	te.selBarBox = bar

	dark := document.IsDark(te.page.Background.Color)
	bg := color.NRGBA{0xff, 0xff, 0xff, 0xf6}
	fg := color.NRGBA{0x20, 0x20, 0x26, 0xff}
	border := color.NRGBA{0x00, 0x00, 0x00, 0x22}
	if dark {
		bg = color.NRGBA{0x28, 0x28, 0x30, 0xf6}
		fg = color.NRGBA{0xf0, 0xf0, 0xf4, 0xff}
		border = color.NRGBA{0xff, 0xff, 0xff, 0x28}
	}
	paint.FillShape(gtx.Ops, bg, clip.UniformRRect(bar, gtx.Dp(8)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, border, clip.Stroke{
		Path:  clip.UniformRRect(bar, gtx.Dp(8)).Path(gtx.Ops),
		Width: float32(gtx.Dp(1)),
	}.Op())

	curAlign := document.NormalizeAlign(te.align)
	sh := Shaper()
	te.selBarRects = te.selBarRects[:0]
	for i, b := range btns {
		r := image.Rect(bx+pad+i*btnW, by+pad, bx+pad+(i+1)*btnW, by+pad+btnH)
		te.selBarRects = append(te.selBarRects, r)
		col := fg
		if b.align != "" && b.align == curAlign {
			paint.FillShape(gtx.Ops, Accent, clip.UniformRRect(r.Inset(gtx.Dp(2)), gtx.Dp(5)).Op(gtx.Ops))
			col = color.NRGBA{0xff, 0xff, 0xff, 0xff}
		}
		cm := op.Record(gtx.Ops)
		paint.ColorOp{Color: col}.Add(gtx.Ops)
		call := cm.Stop()
		lgtx := layout.Context{Ops: gtx.Ops, Metric: gtx.Metric, Constraints: layout.Constraints{Max: r.Size()}}
		lblW := gtx.Dp(14)
		if len(b.label) > 1 {
			lblW = gtx.Dp(22)
		}
		off := op.Offset(r.Min.Add(image.Pt((btnW-lblW)/2, (btnH-gtx.Dp(16))/2))).Push(gtx.Ops)
		widget.Label{LineHeightScale: 1, MaxLines: 1}.Layout(lgtx, sh, GioFont("Sans", b.bold, b.italic), unit.Sp(12), b.label, call)
		off.Pop()
	}

	// Second row: colour swatches for the selected text portion.
	swY := by + pad + btnH + rowGap
	swStep := (barW - pad*2) / len(swatches)
	dotR := gtx.Dp(7)
	for i, sw := range swatches {
		r := image.Rect(bx+pad+i*swStep, swY, bx+pad+(i+1)*swStep, swY+swH)
		te.selBarRects = append(te.selBarRects, r)
		cPt := r.Min.Add(image.Pt(r.Dx()/2, r.Dy()/2))
		dot := image.Rect(cPt.X-dotR, cPt.Y-dotR, cPt.X+dotR, cPt.Y+dotR)
		paint.FillShape(gtx.Ops, sw, clip.Ellipse(dot).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, border, clip.Stroke{
			Path:  clip.Ellipse(dot).Path(gtx.Ops),
			Width: float32(gtx.Dp(1)),
		}.Op())
	}

	area := clip.Rect(bar).Push(gtx.Ops)
	pointer.CursorPointer.Add(gtx.Ops)
	event.Op(gtx.Ops, &c.selBarPointer)
	area.Pop()
}
