package main

// Collision of pasted pieces along their own outline: where a body would
// touch the piece (between a little over its ground and about chest height),
// the outline seen from above (its convex hull), grown by half a body, is cut out of the floor
// (ColFile.CutHole), whose new rim is a wall. A house's door keeps a way
// in: the hull is cut back behind the point where the door takes Matthew in
// on a strip as wide as the door; beside it the hull reaches the front.

import (
	"math"
	"sort"
)

const (
	hullLow  = 0.15 // over the ground: steps and rugs do not count
	hullHigh = 1.3  // a body's height: roofs and tree crowns do not count
	// the game keeps only the middle of a body off a hole: the outline
	// grows by about half a body, so no arm or shoulder goes into a wall
	bodyR = 0.4
)

// hullPieces: convex pieces of floor to cut out under a piece whose
// triangles (world space) stand on ground y; doors: entrance and the point
// where the door takes Matthew in.
func hullPieces(ws [][3]Vec, y float64, doors [][2]Vec) [][]Vec {
	var pts [][2]float64
	lo, hi := y+hullLow, y+hullHigh
	for _, w := range ws {
		for _, p := range slabPoints(w, lo, hi) {
			for k := 0; k < 8; k++ {
				sn, cs := math.Sincos(float64(k) * math.Pi / 4)
				pts = append(pts, [2]float64{p.X + bodyR*cs, p.Z + bodyR*sn})
			}
		}
	}
	h := hullXZ(pts)
	if len(h) < 3 || polyArea2(h) < 0.05 {
		return nil
	}
	pieces := [][][2]float64{h}
	for _, d := range doors {
		e, in := d[0], d[1]
		ox, oz := e.X-in.X, e.Z-in.Z // outward
		l := math.Hypot(ox, oz)
		if l < 1e-6 {
			continue
		}
		ox, oz = ox/l, oz/l
		px, pz := -oz, ox
		const back, half = 0.35, 0.7
		var next [][][2]float64
		for _, pc := range pieces {
			// behind the door point
			s := func(q [2]float64) float64 { return (q[0]-in.X)*ox + (q[1]-in.Z)*oz }
			t := func(q [2]float64) float64 { return (q[0]-in.X)*px + (q[1]-in.Z)*pz }
			deep := clipHalf(pc, func(q [2]float64) float64 { return -back - s(q) })
			front := clipHalf(pc, func(q [2]float64) float64 { return s(q) + back })
			left := clipHalf(front, func(q [2]float64) float64 { return -half - t(q) })
			right := clipHalf(front, func(q [2]float64) float64 { return t(q) - half })
			for _, x := range [][][2]float64{deep, left, right} {
				if len(x) >= 3 && polyArea2(x) > 0.02 {
					next = append(next, x)
				}
			}
		}
		pieces = next
	}
	var out [][]Vec
	for _, pc := range pieces {
		var poly []Vec
		for _, q := range pc {
			poly = append(poly, Vec{q[0], y, q[1]})
		}
		out = append(out, poly)
	}
	return out
}

// slabPoints: the corners of the part of triangle w between heights lo and hi.
func slabPoints(w [3]Vec, lo, hi float64) []Vec {
	poly := []Vec{w[0], w[1], w[2]}
	cut := func(pts []Vec, keep func(Vec) float64) []Vec {
		var out []Vec
		for i := range pts {
			p, q := pts[i], pts[(i+1)%len(pts)]
			sp, sq := keep(p), keep(q)
			if sp >= 0 {
				out = append(out, p)
			}
			if (sp > 0 && sq < 0) || (sp < 0 && sq > 0) {
				t := sp / (sp - sq)
				out = append(out, Vec{p.X + (q.X-p.X)*t, p.Y + (q.Y-p.Y)*t, p.Z + (q.Z-p.Z)*t})
			}
		}
		return out
	}
	poly = cut(poly, func(v Vec) float64 { return v.Y - lo })
	if len(poly) == 0 {
		return nil
	}
	return cut(poly, func(v Vec) float64 { return hi - v.Y })
}

// hullXZ: counter-clockwise (x/z), Andrew's monotone chain.
func hullXZ(pts [][2]float64) [][2]float64 {
	if len(pts) < 3 {
		return nil
	}
	sort.Slice(pts, func(i, j int) bool {
		if pts[i][0] != pts[j][0] {
			return pts[i][0] < pts[j][0]
		}
		return pts[i][1] < pts[j][1]
	})
	cross := func(o, a, b [2]float64) float64 {
		return (a[0]-o[0])*(b[1]-o[1]) - (a[1]-o[1])*(b[0]-o[0])
	}
	var h [][2]float64
	for _, p := range pts {
		for len(h) >= 2 && cross(h[len(h)-2], h[len(h)-1], p) <= 1e-9 {
			h = h[:len(h)-1]
		}
		h = append(h, p)
	}
	for i, t := len(pts)-2, len(h)+1; i >= 0; i-- {
		p := pts[i]
		for len(h) >= t && cross(h[len(h)-2], h[len(h)-1], p) <= 1e-9 {
			h = h[:len(h)-1]
		}
		h = append(h, p)
	}
	return h[:len(h)-1]
}

// clipHalf keeps the part of a convex polygon where f >= 0 (f linear).
func clipHalf(pts [][2]float64, f func([2]float64) float64) [][2]float64 {
	var out [][2]float64
	for i := range pts {
		p, q := pts[i], pts[(i+1)%len(pts)]
		fp, fq := f(p), f(q)
		if fp >= 0 {
			out = append(out, p)
		}
		if (fp > 0 && fq < 0) || (fp < 0 && fq > 0) {
			t := fp / (fp - fq)
			out = append(out, [2]float64{p[0] + (q[0]-p[0])*t, p[1] + (q[1]-p[1])*t})
		}
	}
	return out
}

func polyArea2(p [][2]float64) float64 {
	s := 0.0
	for i := range p {
		a, b := p[i], p[(i+1)%len(p)]
		s += a[0]*b[1] - b[0]*a[1]
	}
	return math.Abs(s) / 2
}
