package document

import (
	"image/color"
	"math"

	"gioui.org/f32"
)

// ChalkGrain is one ragged quad of a chalk stroke stored inline to avoid
// per-grain slice allocations.
type ChalkGrain struct {
	Poly  [4]f32.Point
	Color color.NRGBA
}

const chalkBands = 2

// ChalkBase returns the matte inner core stroke drawn beneath the ragged
// chalk edge grains, replacing 3 dense interior grain bands with 1 path.
func (s *Stroke) ChalkBase() *Stroke {
	base := s.Clone()
	base.Chalk, base.Fill = false, color.NRGBA{}
	base.Color.A = uint8(float32(s.Color.A) * 0.92)
	base.Width = s.Width * 0.54
	for i := range base.Widths {
		base.Widths[i] *= 0.54
	}
	return base
}

type chalkCache struct {
	ok     bool
	ptsLen int
	pts0   f32.Point
	color  color.NRGBA
	width  float32
	next   float32
	arc    float32
	rng    uint32
	phase  [chalkBands]float64
	grains []ChalkGrain
}

// ChalkQuads returns the cached, inline-allocated chalk grains for s,
// extending the cache incrementally when points are appended during drawing.
func (s *Stroke) ChalkQuads() []ChalkGrain {
	if len(s.Points) < 2 {
		return nil
	}
	cc := &s.chalk
	if cc.ok && cc.color == s.Color && cc.width == s.Width && cc.pts0 == s.Points[0] && len(s.Points) >= cc.ptsLen {
		if len(s.Points) == cc.ptsLen {
			return cc.grains
		}
		// Points were appended (live drawing): resume from cc.ptsLen.
	} else {
		*cc = chalkCache{
			ok:    true,
			pts0:  s.Points[0],
			color: s.Color,
			width: s.Width,
			rng:   uint32(int32(s.Points[0].X*43+s.Points[0].Y*29)) | 1,
			grains: cc.grains[:0],
		}
		cc.ptsLen = 1
		for b := range chalkBands {
			cc.phase[b] = float64(nextRNG(&cc.rng)) * 10
		}
	}

	next, arc, rngState := cc.next, cc.arc, cc.rng
	for i := cc.ptsLen; i < len(s.Points); i++ {
		a, b := s.Points[i-1], s.Points[i]
		d := b.Sub(a)
		l := float32(math.Hypot(float64(d.X), float64(d.Y)))
		if l < 1e-4 {
			continue
		}
		u := d.Div(l)
		n := f32.Pt(-u.Y, u.X)
		w := s.WidthAt(i)
		step := max(0.65, w*0.48)
		t := next
		for ; t < l; t += step {
			pos := arc + t
			center := a.Add(u.Mul(t))

			// Slight organic wobble of the whole stroke's center & thickness.
			wobble := float32(math.Sin(float64(pos)*0.35+cc.phase[0])) * w * 0.08
			center = center.Add(n.Mul(wobble))

			for band := range chalkBands {
				// Left (-1) and right (+1) ragged chalk edges around the core.
				frac := float32(band)*2 - 1

				// Longitudinal dry-brush skip wave so outer edges break into
				// uneven streaks and gaps.
				wave := math.Sin(float64(pos)*0.22+cc.phase[band]) +
					0.65*math.Sin(float64(pos)*0.61+cc.phase[band]*1.7) +
					0.45*float64(nextRNG(&rngState))
				const thresh = -0.20
				if wave < thresh {
					continue
				}

				lat := frac*w*0.34 + nextRNG(&rngState)*w*0.08
				at := center.Add(n.Mul(lat))
				rx := step * (0.70 + 0.35*(nextRNG(&rngState)+1)/2)
				ry := max(0.22, w*(0.15+0.08*(nextRNG(&rngState)+1)/2))

				c := s.Color
				if wave < thresh+0.45 {
					c.A = uint8(float32(s.Color.A) * 0.72)
				}
				cc.grains = append(cc.grains, ChalkGrain{Poly: chalkShard(at, u, rx, ry, nextRNG(&rngState)), Color: c})
			}
		}
		arc += l
		next = t - l
	}
	cc.ptsLen = len(s.Points)
	cc.next, cc.arc, cc.rng = next, arc, rngState
	return cc.grains
}

func nextRNG(x *uint32) float32 {
	v := *x
	v ^= v << 13
	v ^= v >> 17
	v ^= v << 5
	*x = v
	return float32(v)/float32(1<<31) - 1
}

// ChalkGrains builds an uneven, streaky chalk stroke out of multiple
// parallel dry-brush bands that thicken, thin, and break unevenly along
// the stroke—solid and legible in the core, ragged along the edges.
// Seeded from the stroke so it stays identical across redraws.
func (s *Stroke) ChalkGrains() []Sparkle {
	quads := s.ChalkQuads()
	if len(quads) == 0 {
		return nil
	}
	out := make([]Sparkle, len(quads))
	for i := range quads {
		poly := quads[i].Poly
		out[i] = Sparkle{Poly: poly[:], Color: quads[i].Color}
	}
	return out
}

// chalkShard returns a small ragged quad aligned along the stroke direction.
func chalkShard(c, dir f32.Point, rx, ry, jitter float32) [4]f32.Point {
	n := f32.Pt(-dir.Y, dir.X)
	j := jitter * 0.25
	return [4]f32.Point{
		c.Add(dir.Mul(rx)).Add(n.Mul(ry * j)),
		c.Add(n.Mul(ry * (1 + j))),
		c.Sub(dir.Mul(rx)).Sub(n.Mul(ry * j)),
		c.Sub(n.Mul(ry * (1 - j))),
	}
}
