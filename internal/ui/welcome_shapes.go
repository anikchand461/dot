package ui

import (
	"image"
	"image/color"
	"math"
	"time"

	"gioui.org/f32"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// welcomePolygon draws a real filled and stroked polygon for the diagram page.
func welcomePolygon(gtx C, points []image.Point, fill, stroke color.NRGBA, width float32) {
	if len(points) < 2 {
		return
	}
	var path clip.Path
	path.Begin(gtx.Ops)
	path.MoveTo(f32.Pt(float32(points[0].X), float32(points[0].Y)))
	for _, p := range points[1:] {
		path.LineTo(f32.Pt(float32(p.X), float32(p.Y)))
	}
	path.Close()
	spec := path.End()
	if fill.A != 0 {
		paint.FillShape(gtx.Ops, fill, clip.Outline{Path: spec}.Op())
	}
	if width > 0 {
		paint.FillShape(gtx.Ops, stroke, clip.Stroke{Path: spec, Width: width}.Op())
	}
}

// welcomeArrow draws an animated connector with a proper arrowhead.
func welcomeArrow(gtx C, from, to image.Point, progress float32, col color.NRGBA) {
	progress = clamp01(progress)
	if progress <= 0 {
		return
	}
	end := image.Pt(from.X+int(float32(to.X-from.X)*progress), from.Y+int(float32(to.Y-from.Y)*progress))
	if end == from {
		return
	}
	var line clip.Path
	line.Begin(gtx.Ops)
	line.MoveTo(f32.Pt(float32(from.X), float32(from.Y)))
	line.LineTo(f32.Pt(float32(end.X), float32(end.Y)))
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: line.End(), Width: 2}.Op())
	if progress < 0.82 {
		return
	}
	dx, dy := float32(to.X-from.X), float32(to.Y-from.Y)
	length := float32(math.Hypot(float64(dx), float64(dy)))
	if length == 0 {
		return
	}
	ux, uy := dx/length, dy/length
	px, py := -uy, ux
	tip := f32.Pt(float32(end.X), float32(end.Y))
	base := tip.Sub(f32.Pt(ux*11, uy*11))
	left := base.Add(f32.Pt(px*5, py*5))
	right := base.Sub(f32.Pt(px*5, py*5))
	var head clip.Path
	head.Begin(gtx.Ops)
	head.MoveTo(tip)
	head.LineTo(left)
	head.MoveTo(tip)
	head.LineTo(right)
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: head.End(), Width: 2}.Op())
}

// welcomeShapesSceneDetailed shows a real diagram canvas with rectangles,
// an ellipse, a triangle, a diamond, connectors, and selection handles.
func (a *App) welcomeShapesSceneDetailed(gtx C, r image.Rectangle, since time.Duration) {
	progress := easeOut(float32(since.Seconds()) / 1.1)
	if motionOff {
		progress = 1
	}
	// A compact shape toolbar makes the page read as a diagram editor.
	for i := 0; i < 4; i++ {
		x := r.Min.X + welcomeDp(gtx, 20+i*30)
		y := r.Min.Y + gtx.Dp(14)
		col := faded(cMuted, 0.55)
		switch i {
		case 0:
			paint.FillShape(gtx.Ops, col, clip.UniformRRect(image.Rect(x, y, x+gtx.Dp(16), y+gtx.Dp(12)), 2).Op(gtx.Ops))
		case 1:
			paint.FillShape(gtx.Ops, col, clip.Ellipse(image.Rect(x, y, x+gtx.Dp(15), y+gtx.Dp(12))).Op(gtx.Ops))
		case 2:
			welcomePolygon(gtx, []image.Point{{x, y + 12}, {x + 8, y}, {x + 16, y + 12}}, col, col, 0)
		case 3:
			welcomePolygon(gtx, []image.Point{{x + 8, y}, {x + 16, y + 6}, {x + 8, y + 12}, {x, y + 6}}, col, col, 0)
		}
	}
	w := min(gtx.Dp(104), r.Dx()/5)
	h := gtx.Dp(48)
	rect := image.Rect(r.Min.X+gtx.Dp(28), r.Min.Y+gtx.Dp(48), r.Min.X+gtx.Dp(28)+w, r.Min.Y+gtx.Dp(48)+h)
	ellipse := image.Rect(r.Max.X-gtx.Dp(28)-w, r.Min.Y+gtx.Dp(48), r.Max.X-gtx.Dp(28), r.Min.Y+gtx.Dp(48)+h)
	tri := []image.Point{
		{r.Min.X + gtx.Dp(48), r.Max.Y - gtx.Dp(28)},
		{r.Min.X + gtx.Dp(104), r.Max.Y - gtx.Dp(28)},
		{r.Min.X + gtx.Dp(76), r.Max.Y - gtx.Dp(82)},
	}
	diamondCenter := image.Pt(r.Max.X-gtx.Dp(82), r.Max.Y-gtx.Dp(58))
	diamond := []image.Point{
		{diamondCenter.X, diamondCenter.Y - gtx.Dp(28)},
		{diamondCenter.X + gtx.Dp(34), diamondCenter.Y},
		{diamondCenter.X, diamondCenter.Y + gtx.Dp(28)},
		{diamondCenter.X - gtx.Dp(34), diamondCenter.Y},
	}
	rectCenter := welcomeRectCenter(rect)
	ellipseCenter := welcomeRectCenter(ellipse)
	welcomeArrow(gtx, image.Pt(rect.Max.X+6, rectCenter.Y), image.Pt(ellipse.Min.X-6, ellipseCenter.Y), progress, welcomeBlue)
	welcomeArrow(gtx, image.Pt(rectCenter.X, rect.Max.Y+6), image.Pt(tri[2].X, tri[2].Y-6), progress, welcomeViolet)
	welcomeArrow(gtx, image.Pt(ellipseCenter.X, ellipse.Max.Y+6), image.Pt(diamondCenter.X, diamond[0].Y-6), progress, welcomeTeal)
	welcomeArrow(gtx, image.Pt(tri[1].X+6, tri[1].Y-12), image.Pt(diamond[3].X-6, diamondCenter.Y), progress, welcomePink)

	gradient(gtx, rect, color.NRGBA{24, 28, 48, 240}, color.NRGBA{35, 27, 62, 240}, clip.UniformRRect(rect, gtx.Dp(8)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, withAlpha(welcomeViolet, 0x90), clip.Stroke{Path: clip.UniformRRect(rect, gtx.Dp(8)).Path(gtx.Ops), Width: 1}.Op())
	gradient(gtx, ellipse, color.NRGBA{18, 39, 55, 240}, color.NRGBA{20, 55, 65, 240}, clip.Ellipse(ellipse).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, withAlpha(welcomeTeal, 0x90), clip.Stroke{Path: clip.Ellipse(ellipse).Path(gtx.Ops), Width: 1}.Op())
	welcomePolygon(gtx, tri, color.NRGBA{30, 28, 55, 230}, withAlpha(welcomeViolet, 0x90), 1)
	welcomePolygon(gtx, diamond, color.NRGBA{24, 40, 52, 230}, withAlpha(welcomePink, 0x90), 1)
	a.welcomeTextAt(gtx, rect.Min.X+gtx.Dp(10), rect.Min.Y+gtx.Dp(12), "Idea", 10, color.NRGBA{224, 230, 244, 255})
	a.welcomeTextAt(gtx, ellipse.Min.X+gtx.Dp(18), ellipse.Min.Y+gtx.Dp(12), "Plan", 10, color.NRGBA{224, 230, 244, 255})
	a.welcomeTextAt(gtx, tri[0].X+gtx.Dp(8), tri[0].Y-gtx.Dp(20), "Note", 9, color.NRGBA{190, 200, 220, 255})
	a.welcomeTextAt(gtx, diamondCenter.X-gtx.Dp(14), diamondCenter.Y-gtx.Dp(5), "Share", 9, color.NRGBA{190, 200, 220, 255})
	for _, p := range []image.Point{rect.Min, image.Pt(rect.Max.X, rect.Min.Y), rect.Max, image.Pt(rect.Min.X, rect.Max.Y)} {
		d := gtx.Dp(5)
		paint.FillShape(gtx.Ops, cWhite, clip.Rect(image.Rect(p.X-d/2, p.Y-d/2, p.X+d/2, p.Y+d/2)).Op())
	}
}
