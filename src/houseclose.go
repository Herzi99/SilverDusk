package main

// houseclose.go: buildings cut out of a Dark Dawn town. The towns are made
// for a camera that looks from the south: a building has its front wall, but
// back and side walls are missing where the camera never sees them or where
// a neighbour stood, and pieces of the neighbours' walls stick out of the cut.
//
// closeHouse works on the geometry alone (any town, any textures):
//   - the footprint is the convex hull of the points where walls meet the
//     ground;
//   - wall pieces outside it are left out;
//   - every side of the hull that has no wall gets one, from the ground to
//     the top of the walls, with the material and texture density of the
//     building's main wall.

import (
	"math"
	"os"
	"sort"
)

type pickedTri struct {
	t    tri
	w    [3]Vec // source position (after the roof trim)
	flip bool   // reverse the winding
}

// wallNormal: the normal of a standing triangle (walls), ok false otherwise.
func wallNormal(w [3]Vec) (Vec, bool) {
	n := triNormal(w)
	if math.IsNaN(n.X) || math.Abs(n.Y) > 0.5 {
		return Vec{}, false
	}
	return n, true
}

func triArea(w [3]Vec) float64 {
	return w[1].Sub(w[0]).Cross(w[2].Sub(w[0])).Len() / 2
}

type pt2 struct{ x, z float64 }

func convexHull(p []pt2) []pt2 {
	if len(p) < 3 {
		return nil
	}
	sort.Slice(p, func(i, j int) bool { return p[i].x < p[j].x || p[i].x == p[j].x && p[i].z < p[j].z })
	cross := func(o, a, b pt2) float64 { return (a.x-o.x)*(b.z-o.z) - (a.z-o.z)*(b.x-o.x) }
	var h []pt2
	for _, q := range p {
		for len(h) >= 2 && cross(h[len(h)-2], h[len(h)-1], q) <= 0 {
			h = h[:len(h)-1]
		}
		h = append(h, q)
	}
	lo := len(h) + 1
	for i := len(p) - 2; i >= 0; i-- {
		q := p[i]
		for len(h) >= lo && cross(h[len(h)-2], h[len(h)-1], q) <= 0 {
			h = h[:len(h)-1]
		}
		h = append(h, q)
	}
	return h[:len(h)-1] // counter-clockwise in (x, z)
}

// distOutside: how far (x, z) lies outside the convex polygon h (≤ 0 inside).
func distOutside(h []pt2, x, z float64) float64 {
	d := math.Inf(-1)
	for i := range h {
		a, b := h[i], h[(i+1)%len(h)]
		ex, ez := b.x-a.x, b.z-a.z
		l := math.Hypot(ex, ez)
		if l < 1e-9 {
			continue
		}
		// outward normal of a counter-clockwise polygon in (x, z)
		nx, nz := ez/l, -ex/l
		d = math.Max(d, (x-a.x)*nx+(z-a.z)*nz)
	}
	return d
}

func closeHouse(in []pickedTri, sel pieceSel) []pickedTri {
	if os.Getenv("NOCLOSE") != "" {
		return in
	}
	// the ground: the lowest wall bottom
	g := math.Inf(1)
	for _, p := range in {
		if _, ok := wallNormal(p.w); ok {
			for _, v := range p.w {
				g = math.Min(g, v.Y)
			}
		}
	}
	if math.IsInf(g, 1) {
		return in
	}
	// points where walls stand on the ground, away from the cut's edges
	// (neighbours sit there)
	const inset = 0.8
	var base []pt2
	area := map[int]float64{} // main wall material
	sample := map[int]pickedTri{}
	top := g
	for _, p := range in {
		if _, ok := wallNormal(p.w); !ok {
			continue
		}
		c := centroid(p.w)
		if c.X < sel.X0+inset || c.X > sel.X1-inset || c.Z < sel.Z0+inset || c.Z > sel.Z1-inset {
			continue
		}
		onGround := false
		for _, v := range p.w {
			if v.Y < g+0.25 {
				onGround = true
			}
		}
		if onGround {
			a := triArea(p.w)
			area[p.t.matID] += a
			if s, ok := sample[p.t.matID]; !ok || triArea(s.w) < a {
				sample[p.t.matID] = p
			}
			for _, v := range p.w {
				top = math.Max(top, v.Y)
			}
		}
	}
	// the main wall: the material with the most wall standing on the ground;
	// the footprint is where it stands (posts, barrels and awnings aside)
	mainMat, best := -1, 0.0
	for m, a := range area {
		if a > best {
			mainMat, best = m, a
		}
	}
	if mainMat < 0 {
		return in
	}
	for _, p := range in {
		if _, ok := wallNormal(p.w); !ok || p.t.matID != mainMat {
			continue
		}
		c := centroid(p.w)
		if c.X < sel.X0+inset || c.X > sel.X1-inset || c.Z < sel.Z0+inset || c.Z > sel.Z1-inset {
			continue
		}
		for _, v := range p.w {
			if v.Y < g+0.25 {
				base = append(base, pt2{v.X, v.Z})
			}
		}
	}
	hull := convexHull(base)
	if len(hull) < 3 {
		return in
	}
	// leave out wall pieces outside the footprint
	var out []pickedTri
	for _, p := range in {
		if _, ok := wallNormal(p.w); ok && p.t.matID == mainMat {
			c := centroid(p.w)
			if distOutside(hull, c.X, c.Z) > 0.4 {
				continue
			}
		}
		out = append(out, p)
	}
	if os.Getenv("HOUSEWALLS") == "" { // new walls: experimental, off
		return out
	}
	s := sample[mainMat]
	// texture density: texture units per world unit along the sample's edges
	dens := 0.0
	for k := 0; k < 3; k++ {
		a, b := s.t.v[k], s.t.v[(k+1)%3]
		dw := s.w[(k+1)%3].Sub(s.w[k]).Len()
		if dw > 0.05 {
			dens = math.Max(dens, math.Hypot(b.s-a.s, b.t-a.t)/dw)
		}
	}
	if dens == 0 {
		dens = 16
	}
	col := s.t.v[0].c
	// each hull side: is a wall there already?
	h := top - g
	if h < 0.5 {
		return out
	}
	for i := range hull {
		a, b := hull[i], hull[(i+1)%len(hull)]
		ex, ez := b.x-a.x, b.z-a.z
		l := math.Hypot(ex, ez)
		if l < 0.3 {
			continue
		}
		nx, nz := ez/l, -ex/l
		covered := 0.0
		for _, p := range out {
			n, ok := wallNormal(p.w)
			if !ok || n.X*nx+n.Z*nz < 0.5 {
				continue
			}
			c := centroid(p.w)
			// near the side and within its length
			d := (c.X-a.x)*nx + (c.Z-a.z)*nz
			u := ((c.X-a.x)*ex + (c.Z-a.z)*ez) / l
			if math.Abs(d) < 0.5 && u > -0.2 && u < l+0.2 {
				covered += triArea(p.w)
			}
		}
		if covered > 0.5*l*h {
			continue
		}
		// a wall a little inside the side, so it does not fight with the rim
		const in = 0.02
		p0 := Vec{a.x - nx*in, g, a.z - nz*in}
		p1 := Vec{b.x - nx*in, g, b.z - nz*in}
		p2 := Vec{b.x - nx*in, top, b.z - nz*in}
		p3 := Vec{a.x - nx*in, top, a.z - nz*in}
		su, tv := l*dens, h*dens
		mk := func(q [3]Vec, st [3][2]float64) pickedTri {
			t := s.t
			for k := 0; k < 3; k++ {
				t.v[k] = vtx{q[k].X, q[k].Y, q[k].Z, st[k][0], st[k][1], col}
			}
			pt := pickedTri{t: t, w: q}
			// facing outwards
			if n := triNormal(q); n.X*nx+n.Z*nz < 0 {
				pt.flip = true
			}
			return pt
		}
		out = append(out,
			mk([3]Vec{p0, p1, p2}, [3][2]float64{{0, tv}, {su, tv}, {su, 0}}),
			mk([3]Vec{p0, p2, p3}, [3][2]float64{{0, tv}, {su, 0}, {0, 0}}))
	}
	return out
}
