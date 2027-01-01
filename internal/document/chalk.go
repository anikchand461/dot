package document

import (
	"math"

	"gioui.org/f32"
)

// ChalkGrains builds an uneven, streaky chalk stroke out of multiple
// parallel dry-brush bands that thicken, thin, and break unevenly along
// the stroke—solid and legible in the core, ragged along the edges.
// Seeded from the stroke so it stays identical across redraws.
func (s *Stroke) ChalkGrains() []Sparkle {
	if len(s.Points) < 2 {
		return nil
	}
	seed := uint32(int32(s.Points[0].X*43+s.Points[0].Y*29)) | 1
	rnd := rng(seed)
	var out []Sparkle
	var next, arc float32

	const bands = 5
	// Per-band phase offsets so each longitudinal rib breaks independently.
	var phase [bands]float64
	for b := range bands {
		phase[b] = float64(rnd()) * 10
	}

	for i := 1; i < len(s.Points); i++ {
		a, b := s.Points[i-1], s.Points[i]
		d := b.Sub(a)
		l := float32(math.Hypot(float64(d.X), float64(d.Y)))
		if l < 1e-4 {
			continue
		}
		u := d.Div(l)
		n := f32.Pt(-u.Y, u.X)
		w := s.WidthAt(i)
		step := max(0.28, w*0.24)
		t := next
		for ; t < l; t += step {
			pos := arc + t
			center := a.Add(u.Mul(t))

			// Slight organic wobble of the whole stroke's center & thickness.
			wobble := float32(math.Sin(float64(pos)*0.35+phase[0])) * w * 0.08
			center = center.Add(n.Mul(wobble))

			for band := range bands {
				// Normalized position across the nib (-1 .. +1).
				frac := float32(band)/float32(bands-1)*2 - 1
				isEdge := band == 0 || band == bands-1

				// Longitudinal dry-brush skip wave: inner ribs stay mostly solid,
				// outer ribs break into uneven streaks and gaps.
				wave := math.Sin(float64(pos)*0.22+phase[band]) +
					0.65*math.Sin(float64(pos)*0.61+phase[band]*1.7) +
					0.45*float64(rnd())
				thresh := -0.85
				if isEdge {
					thresh = -0.15
				}
				if wave < thresh {
					continue
				}

				lat := frac*w*0.38 + rnd()*w*0.07
				at := center.Add(n.Mul(lat))
				rx := step * (0.72 + 0.35*(rnd()+1)/2)
				ry := max(0.18, w*(0.13+0.08*(rnd()+1)/2))
				if isEdge {
					ry *= 0.78
				}

				c := s.Color
				if wave < thresh+0.45 {
					c.A = uint8(float32(s.Color.A) * 0.72)
				}
				out = append(out, Sparkle{Poly: chalkShard(at, u, rx, ry, rnd()), Color: c})
			}
		}
		arc += l
		next = t - l
	}
	return out
}

// chalkShard returns a small ragged quad aligned along the stroke direction.
func chalkShard(c, dir f32.Point, rx, ry, jitter float32) []f32.Point {
	n := f32.Pt(-dir.Y, dir.X)
	j := jitter * 0.25
	return []f32.Point{
		c.Add(dir.Mul(rx)).Add(n.Mul(ry * j)),
		c.Add(n.Mul(ry * (1 + j))),
		c.Sub(dir.Mul(rx)).Sub(n.Mul(ry * j)),
		c.Sub(n.Mul(ry * (1 - j))),
	}
}
