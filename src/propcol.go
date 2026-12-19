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

// hullKind: what of a piece blocks the way.
type hullKind int

const (
	hullThing hullKind = iota // up to a body's height
	hullHouse                 // with the eaves of its roof
	hullTree                  // its crown, drawn in to its middle
	hullRound                 // up to a body's height, keeping its round shape (the fountain)
)

const (
	hullEaves   = 3.2  // over the ground: a house's roof edge
	hullCorners = 6    // corners of an outline at most (each costs floor pieces)
	treeShare   = 0.55 // of a tree's crown that blocks
	hullLow     = 0.15 // over the ground: steps and rugs do not count
	hullHigh    = 1.3  // a body's height: roofs and tree crowns do not count
	// the game keeps only the middle of a body off a hole: the outline
	// grows by about half a body, so no arm or shoulder goes into a wall
	bodyR = 0.4
)

// hullPieces: convex pieces of floor to cut out under a piece whose
// triangles (world space) stand on ground y; doors: entrance and the point
// where the door takes Matthew in.
func hullPieces(ws [][3]Vec, y float64, doors [][2]Vec, kind hullKind) [][]Vec {
	var pts [][2]float64
	lo, hi := y+hullLow, y+hullHigh
	switch kind {
	case hullHouse: // the roof's eaves too: under them one looks inside
		hi = y + hullEaves
	case hullTree: // the crown, drawn in to its middle part
		hi = math.Inf(1)
	}
	var raw [][2]float64
	for _, w := range ws {
		for _, p := range slabPoints(w, lo, hi) {
			raw = append(raw, [2]float64{p.X, p.Z})
		}
	}
	if kind == hullTree && len(raw) > 0 {
		cx, cz := 0.0, 0.0
		for _, p := range raw {
			cx, cz = cx+p[0], cz+p[1]
		}
		cx, cz = cx/float64(len(raw)), cz/float64(len(raw))
		for i, p := range raw {
			raw[i] = [2]float64{cx + (p[0]-cx)*treeShare, cz + (p[1]-cz)*treeShare}
		}
	}
	for _, p := range raw {
		for k := 0; k < 8; k++ {
			sn, cs := math.Sincos(float64(k) * math.Pi / 4)
			pts = append(pts, [2]float64{p[0] + bodyR*cs, p[1] + bodyR*sn})
		}
	}
	corners := hullCorners
	if kind == hullRound {
		corners = 8
	} else if kind != hullHouse {
		corners = 5 // trees and things: a little round is enough
	}
	h := fewCorners(simplifyHull(hullXZ(pts)), corners)
	if len(h) < 3 || polyArea2(h) < 0.05 {
		return nil
	}
	// a house's front (where its doors are) only as far as its walls:
	// under the eaves there one walks along the house, seen from the
	// camera's side
	if kind == hullHouse && len(doors) > 0 {
		body := hullPieces(ws, y, nil, hullThing)
		for _, d := range doors {
			e, in := d[0], d[1]
			ox, oz := e.X-in.X, e.Z-in.Z
			l := math.Hypot(ox, oz)
			if l < 1e-6 || len(body) == 0 {
				continue
			}
			ox, oz = ox/l, oz/l
			front := math.Inf(-1)
			for _, v := range body[0] {
				front = math.Max(front, (v.X-in.X)*ox+(v.Z-in.Z)*oz)
			}
			if c := clipHalf(h, func(q [2]float64) float64 { return front - ((q[0]-in.X)*ox + (q[1]-in.Z)*oz) }); len(c) >= 3 {
				h = c
			}
		}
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

// simplifyHull drops corners of a convex outline that bend it little or
// lie close to the next one (the grown outline is round at its corners):
// every corner costs floor triangles in the collision file. A dropped
// corner takes at most about a tenth of a cell off the outline, well within
// the half body it was grown by.
func simplifyHull(h [][2]float64) [][2]float64 {
	for changed := true; changed && len(h) > 4; {
		changed = false
		for k := 0; k < len(h) && len(h) > 4; k++ {
			n := len(h)
			a, b, c := h[(k+n-1)%n], h[k], h[(k+1)%n]
			ux, uz := b[0]-a[0], b[1]-a[1]
			vx, vz := c[0]-b[0], c[1]-b[1]
			lu, lv := math.Hypot(ux, uz), math.Hypot(vx, vz)
			if lu < 1e-9 || lv < 1e-9 {
				h = append(h[:k], h[k+1:]...)
				changed = true
				continue
			}
			turn := math.Abs(math.Atan2(ux*vz-uz*vx, ux*vx+uz*vz))
			// how far the straight edge a-c passes inside b
			dist := math.Abs((c[0]-a[0])*(b[1]-a[1])-(c[1]-a[1])*(b[0]-a[0])) / math.Hypot(c[0]-a[0], c[1]-a[1])
			if turn < 0.35 || dist < 0.12 || (math.Min(lu, lv) < 0.5 && dist < 0.2) {
				h = append(h[:k], h[k+1:]...)
				changed = true
			}
		}
	}
	return h
}

// hullKindOf: houses block with their eaves, trees with their crown.
func hullKindOf(id string, b kBuild) hullKind {
	switch {
	case isHouse(id):
		return hullHouse
	case b.block > 0 && b.block < 0.3 && b.x1-b.x0 > 2 && b.z1-b.z0 > 2:
		return hullTree
	}
	return hullThing
}

// fewCorners: a convex outline cut down to at most n corners, growing it a
// little: each time the corner is taken whose two neighbouring edges,
// carried on until they meet, add the least ground.
func fewCorners(h [][2]float64, n int) [][2]float64 {
	for len(h) > n {
		best, bestArea := -1, math.Inf(1)
		var bestP [2]float64
		m := len(h)
		for k := 0; k < m; k++ {
			// replace corners k and k+1 by where edges (k-1,k) and (k+1,k+2) meet
			a, b := h[(k+m-1)%m], h[k]
			c, d := h[(k+1)%m], h[(k+2)%m]
			ux, uz := b[0]-a[0], b[1]-a[1]
			vx, vz := c[0]-d[0], c[1]-d[1]
			den := ux*vz - uz*vx
			if math.Abs(den) < 1e-9 {
				continue
			}
			t := ((c[0]-a[0])*vz - (c[1]-a[1])*vx) / den
			if t < 1 {
				continue // the edges meet behind: not outward
			}
			p := [2]float64{a[0] + ux*t, a[1] + uz*t}
			area := math.Abs((c[0]-b[0])*(p[1]-b[1])-(c[1]-b[1])*(p[0]-b[0])) / 2
			if area < bestArea {
				best, bestArea, bestP = k, area, p
			}
		}
		if best < 0 || bestArea > 1.5 {
			break
		}
		var out [][2]float64
		for k := 0; k < m; k++ {
			switch k {
			case best:
				out = append(out, bestP)
			case (best + 1) % m:
			default:
				out = append(out, h[k])
			}
		}
		h = out
	}
	return h
}
