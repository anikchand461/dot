package ui

import (
	"image"
	"image/color"
	"strconv"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"

	"dot/internal/canvas"
	"dot/internal/document"
	"dot/internal/ink"
	"dot/internal/stats"
)

// Templates start a new notebook from Home. Their lines, boxes and
// headings are ordinary items, locked, so they stay put while you write
// (and can be unlocked to change).

type template struct {
	name  string
	build func() *document.Document
	page  *document.Page // the first page, built once, for the preview
	btn   widget.Clickable
}

var (
	tplLine = color.NRGBA{0xc4, 0xc8, 0xd0, 0xff}
	tplText = color.NRGBA{0x6b, 0x70, 0x7c, 0xff}
	tplHead = color.NRGBA{0x2b, 0x2e, 0x36, 0xff}
)

const a4W, a4H = 595.28, 841.89

// tplPage collects locked items on one page.
type tplPage struct{ *document.Page }

func newTpl(w, h float32, style document.Style) tplPage {
	return tplPage{document.NewPage(w, h, style, document.White)}
}

func (p tplPage) add(it document.Item) {
	p.TopLayer().Items = append(p.TopLayer().Items, document.WithLock(it, true))
}

func (p tplPage) line(x0, y0, x1, y1 float32) {
	p.add(&document.Stroke{Tool: document.ToolPen, Color: tplLine, Width: 0.9, Points: []f32.Point{{X: x0, Y: y0}, {X: x1, Y: y1}}})
}

func (p tplPage) box(x0, y0, x1, y1, corner float32) {
	p.add(&document.Stroke{Tool: document.ToolPen, Color: tplLine, Width: 1, Shape: "Rectangle", Corner: corner,
		Points: ink.RoundedBox(f32.Pt(x0, y0), f32.Pt(x1, y1), corner)})
}

func (p tplPage) text(x, y, size float32, col color.NRGBA, s string) {
	p.add(document.NewText(f32.Pt(x, y), size, col, s))
}

func (p tplPage) check(x, y float32) { p.box(x, y, x+11, y+11, 2) }

func doc(pages ...tplPage) *document.Document {
	d := &document.Document{}
	for _, p := range pages {
		d.Pages = append(d.Pages, p.Page)
	}
	return d
}

func cornell() *document.Document {
	p := newTpl(a4W, a4H, document.StylePlain)
	p.text(40, 34, 18, tplHead, "Topic")
	p.line(95, 52, 400, 52)
	p.text(420, 38, 11, tplText, "Date")
	p.line(452, 52, 555, 52)
	p.line(40, 78, 555, 78)
	p.text(44, 86, 10, tplText, "CUES")
	p.text(190, 86, 10, tplText, "NOTES")
	for y := float32(122); y < 680; y += 26 {
		p.line(180, y, 555, y)
	}
	p.line(170, 78, 170, 690)
	p.line(40, 690, 555, 690)
	p.text(44, 698, 10, tplText, "SUMMARY")
	for y := float32(736); y < 810; y += 26 {
		p.line(40, y, 555, y)
	}
	return doc(p)
}

func dailyPlanner() *document.Document {
	p := newTpl(a4W, a4H, document.StylePlain)
	p.text(40, 34, 22, tplHead, "Today")
	p.text(330, 44, 11, tplText, "Date")
	p.line(362, 58, 555, 58)
	p.text(40, 92, 10, tplText, "SCHEDULE")
	for i, y := 0, float32(118); i <= 15; i, y = i+1, y+40 {
		p.text(40, y-4, 10, tplText, strconv.Itoa(7+i)+":00")
		p.line(80, y+8, 300, y+8)
	}
	p.text(330, 92, 10, tplText, "TOP 3")
	for i := range 3 {
		y := float32(118 + i*30)
		p.check(330, y)
		p.line(350, y+11, 555, y+11)
	}
	p.text(330, 222, 10, tplText, "TO DO")
	for i := range 10 {
		y := float32(248 + i*28)
		p.check(330, y)
		p.line(350, y+11, 555, y+11)
	}
	p.text(330, 540, 10, tplText, "NOTES")
	p.box(330, 560, 555, 790, 10)
	return doc(p)
}

func weeklyPlanner() *document.Document {
	p := newTpl(a4H, a4W, document.StylePlain) // landscape
	p.text(40, 30, 20, tplHead, "Week of")
	p.line(130, 50, 360, 50)
	days := []string{"MONDAY", "TUESDAY", "WEDNESDAY", "THURSDAY", "FRIDAY", "SATURDAY", "SUNDAY", "NOTES"}
	const x0, y0, gap = 40, 72, 12
	w := float32(a4H-2*x0-3*gap) / 4
	h := float32(a4W-y0-36-gap) / 2
	for i, d := range days {
		x := x0 + float32(i%4)*(w+gap)
		y := y0 + float32(i/4)*(h+gap)
		p.box(x, y, x+w, y+h, 10)
		p.text(x+12, y+10, 10, tplText, d)
		for ly := y + 52; ly < y+h-10; ly += 24 {
			p.line(x+12, ly, x+w-12, ly)
		}
	}
	return doc(p)
}

func todoList() *document.Document {
	p := newTpl(a4W, a4H, document.StylePlain)
	p.text(40, 34, 22, tplHead, "To-do")
	p.line(40, 76, 555, 76)
	for i := range 24 {
		y := float32(100 + i*29)
		p.check(44, y)
		p.line(66, y+11, 555, y+11)
	}
	return doc(p)
}

func meetingNotes() *document.Document {
	p := newTpl(a4W, a4H, document.StylePlain)
	p.text(40, 34, 22, tplHead, "Meeting notes")
	for i, f := range []string{"Meeting", "Date", "Attendees"} {
		y := float32(90 + i*30)
		p.text(40, y, 11, tplText, f)
		p.line(110, y+14, 555, y+14)
	}
	p.text(40, 196, 10, tplText, "AGENDA")
	p.box(40, 214, 555, 314, 10)
	p.text(40, 332, 10, tplText, "NOTES")
	for y := float32(372); y < 640; y += 26 {
		p.line(40, y, 555, y)
	}
	p.text(40, 652, 10, tplText, "ACTION ITEMS")
	for i := range 5 {
		y := float32(676 + i*28)
		p.check(44, y)
		p.line(66, y+11, 420, y+11)
		p.line(436, y+11, 555, y+11)
	}
	p.text(436, 652, 10, tplText, "WHO")
	return doc(p)
}

func plainDoc(style document.Style) func() *document.Document {
	return func() *document.Document { return doc(newTpl(a4W, a4H, style)) }
}

func whiteboard() *document.Document {
	p := newTpl(document.InfiniteSize, document.InfiniteSize, document.StyleDotted)
	p.Infinite = true
	return doc(p)
}

func newTemplates() []*template {
	return []*template{
		{name: "Blank", build: plainDoc(document.StylePlain)},
		{name: "Lined", build: plainDoc(document.StyleLined)},
		{name: "Grid", build: plainDoc(document.StyleGraph)},
		{name: "Dots", build: plainDoc(document.StyleDotted)},
		{name: "Cornell notes", build: cornell},
		{name: "Daily planner", build: dailyPlanner},
		{name: "Weekly planner", build: weeklyPlanner},
		{name: "To-do list", build: todoList},
		{name: "Meeting notes", build: meetingNotes},
		{name: "Whiteboard ∞", build: whiteboard},
	}
}

// homeTemplates is the "Start from a template" row on Home.
func (a *App) homeTemplates(gtx C) D {
	if a.templates == nil {
		a.templates = newTemplates()
	}
	cw := gtx.Dp(104)
	var cards []layout.Widget
	for _, t := range a.templates {
		cards = append(cards, func(gtx C) D {
			return layout.Inset{Right: 14, Bottom: 12}.Layout(gtx, func(gtx C) D { return a.templateCard(gtx, t, cw) })
		})
	}
	return layout.Inset{Bottom: 18}.Layout(gtx, func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Bottom: 14}.Layout(gtx, func(gtx C) D { return a.sectionTitle(gtx, "Start from a template", hueViolet, huePink) })
			}),
			layout.Rigid(func(gtx C) D { return flow(gtx, cards...) }),
		)
	})
}

// templateCard is a small preview of the template's first page and its name.
func (a *App) templateCard(gtx C, t *template, w int) D {
	if t.page == nil {
		t.page = t.build().Pages[0]
		if t.page.Infinite { // preview the endless dot grid as a sheet of it
			t.page = document.NewPage(a4H, a4W, document.StyleDotted, document.White)
		}
	}
	return t.btn.Layout(gtx, func(gtx C) D {
		p := t.page
		ph := w * 4 / 3
		k := min(float32(w)/p.Width, float32(ph)/p.Height)
		pw, phh := int(p.Width*k), int(p.Height*k)
		box := image.Rect((w-pw)/2, ph-phh, (w-pw)/2+pw, ph)
		ring := cardLine
		if t.btn.Hovered() {
			ring = cAccent
		}
		paint.FillShape(gtx.Ops, cShadow, clip.UniformRRect(box.Add(image.Pt(0, gtx.Dp(3))).Inset(-1), gtx.Dp(6)).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, ring, clip.UniformRRect(box.Inset(-2), gtx.Dp(6)).Op(gtx.Ops))
		cl := clip.UniformRRect(box, gtx.Dp(4)).Push(gtx.Ops)
		tr := op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(k, k)).Offset(f32.Pt(float32(box.Min.X), float32(box.Min.Y)))).Push(gtx.Ops)
		canvas.DrawPage(gtx.Ops, p, nil)
		tr.Pop()
		cl.Pop()
		tt := op.Offset(image.Pt(0, ph+gtx.Dp(6))).Push(gtx.Ops)
		col := cMuted
		if t.btn.Hovered() {
			col = cText
		}
		gtx.Constraints.Max.X = w
		d := a.text(gtx, t.name, col, 12)
		tt.Pop()
		return D{Size: image.Pt(w, ph+gtx.Dp(6)+d.Size.Y)}
	})
}

// templateClicks starts a notebook from the clicked template.
func (a *App) templateClicks(gtx C) {
	for _, t := range a.templates {
		if t.btn.Clicked(gtx) {
			if a.doc.Dirty && !isEmpty(a.doc) {
				a.saveNow(a.savePath())
			}
			a.setDocument(t.build(), "")
			stats.Count("notebook.new")
			a.home = false
			a.notify("New " + t.name + " notebook")
		}
	}
}
