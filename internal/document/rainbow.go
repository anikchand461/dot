package document

import (
	"image/color"
	"math"
)

// rainbowCycle is how far (pt) the ink travels through the whole spectrum.
const rainbowCycle = 220

// RainbowStrokes splits a rainbow stroke into short solid strokes, each in
// the colour for its distance along the line. Neighbours share an end
// point so the ink has no gaps; the renderers draw them in order.
func (s *Stroke) RainbowStrokes() []*Stroke {
	h0, _, _ := hsv(s.Color)
	var out []*Stroke
	var dist float64
	for _, pc := range s.Pieces() {
		if pc.Dot || len(pc.Points) < 2 {
			out = append(out, &Stroke{Tool: s.Tool, Width: s.Width, Color: rainbowAt(h0, dist, s.Color.A),
				Points: pc.Points, Widths: pc.Widths})
			continue
		}
		const span = 3 // points per segment: short enough that the hue looks continuous
		for i := 0; i < len(pc.Points)-1; i += span {
			j := min(i+span, len(pc.Points)-1)
			out = append(out, &Stroke{Tool: s.Tool, Width: s.Width, Color: rainbowAt(h0, dist, s.Color.A),
				Points: pc.Points[i : j+1], Widths: pc.Widths[i : j+1]})
			for k := i; k < j; k++ {
				d := pc.Points[k+1].Sub(pc.Points[k])
				dist += math.Hypot(float64(d.X), float64(d.Y))
			}
		}
	}
	return out
}

func rainbowAt(h0, dist float64, a uint8) color.NRGBA {
	c := fromHSV(math.Mod(h0+dist/rainbowCycle*360, 360), 0.85, 0.95)
	c.A = a
	return c
}

// hsv returns hue (0–360), saturation and value (0–1).
func hsv(c color.NRGBA) (h, s, v float64) {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	mx, mn := max(r, g, b), min(r, g, b)
	v, d := mx, mx-mn
	if mx > 0 {
		s = d / mx
	}
	switch {
	case d == 0:
		h = 0
	case mx == r:
		h = math.Mod((g-b)/d, 6)
	case mx == g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	h *= 60
	if h < 0 {
		h += 360
	}
	return h, s, v
}

func fromHSV(h, s, v float64) color.NRGBA {
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - c
	var r, g, b float64
	switch {
	case h < 60:
		r, g = c, x
	case h < 120:
		r, g = x, c
	case h < 180:
		g, b = c, x
	case h < 240:
		g, b = x, c
	case h < 300:
		r, b = x, c
	default:
		r, b = c, x
	}
	return color.NRGBA{uint8((r + m) * 255), uint8((g + m) * 255), uint8((b + m) * 255), 255}
}
