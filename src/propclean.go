package main

import (
	"math"
	"strings"
)

// Cut out of a town, a house brings the barrels, jugs and sacks that stood
// around it, often cut in half by the rectangle. propTex: the textures those
// small things are drawn with; small free-standing pieces of them go.
var propTex = map[string]bool{"hrp_obj01": true, "hrp_obj02": true, "hukuro_ita": true}

// smallProps marks (true) the triangles that belong to a small thing with
// some depth (a barrel, a jug, a sack: under propMax across, deeper than
// propMinDepth): pieces of those textures joined by shared corners. Flat
// pieces of the same textures (windows, signs on a wall) stay.
func smallProps(ws [][3]Vec, texs []string) []bool {
	const propMax, propMinDepth = 1.6, 0.12
	drop := make([]bool, len(ws))
	key := func(v Vec) [3]int64 {
		return [3]int64{int64(math.Round(v.X * 64)), int64(math.Round(v.Y * 64)), int64(math.Round(v.Z * 64))}
	}
	parent := make([]int, len(ws))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	at := map[[3]int64]int{}
	for i, w := range ws {
		if !propTex[texs[i]] {
			continue
		}
		for _, v := range w {
			k := key(v)
			if j, ok := at[k]; ok {
				parent[find(i)] = find(j)
			} else {
				at[k] = i
			}
		}
	}
	type box struct{ lo, hi Vec }
	boxes := map[int]*box{}
	for i, w := range ws {
		if !propTex[texs[i]] {
			continue
		}
		r := find(i)
		b := boxes[r]
		if b == nil {
			b = &box{w[0], w[0]}
			boxes[r] = b
		}
		for _, v := range w {
			b.lo = Vec{math.Min(b.lo.X, v.X), math.Min(b.lo.Y, v.Y), math.Min(b.lo.Z, v.Z)}
			b.hi = Vec{math.Max(b.hi.X, v.X), math.Max(b.hi.Y, v.Y), math.Max(b.hi.Z, v.Z)}
		}
	}
	for i := range ws {
		if !propTex[texs[i]] {
			continue
		}
		b := boxes[find(i)]
		e := b.hi.Sub(b.lo)
		mx := math.Max(e.X, math.Max(e.Y, e.Z))
		mn := math.Min(e.X, math.Min(e.Y, e.Z))
		drop[i] = mx < propMax && mn > propMinDepth
	}
	return drop
}

// keepsProps: pieces that keep their small things (the market stand's goods,
// the tent); houses and halls leave them out.
func keepsProps(id string) bool { return id == "stand" || id == "zelt" || isDeko(id) }

// isHouse: a building (with a door, or a dome or hall of Harapa), whose
// loose surroundings go too (looseParts); furniture and trees stay whole.
func isHouse(id string) bool {
	switch id {
	case "halle", "hausE", "kuppel1", "kuppel2", "kuppel3":
		return true
	}
	return len(kDoors[id]) > 0
}

// looseParts marks (true) the triangles of things that stand loose around a
// building cut out of a town: fences, lamp posts, rubble, a sign on a post,
// stray pieces of wall, sparks in the air. The triangles are grouped into
// parts that touch (shared corners, or a corner on another's surface); the
// largest part is the building. A part that does not touch it goes if it is
// small (under looseMax across), or thin seen from above (a fence, a
// wall piece, a post), unless it is about as big as the building (a second
// house of a pair).
func looseParts(ws [][3]Vec, house bool) []bool {
	const (
		looseMax  = 2.0
		looseThin = 0.45
		touchEps  = 0.04
		cell      = 0.5
	)
	n := len(ws)
	drop := make([]bool, n)
	if n == 0 || !house {
		return drop
	}
	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	union := func(a, b int) {
		if ra, rb := find(a), find(b); ra != rb {
			parent[ra] = rb
		}
	}
	key := func(v Vec) [3]int64 {
		return [3]int64{int64(math.Round(v.X * 64)), int64(math.Round(v.Y * 64)), int64(math.Round(v.Z * 64))}
	}
	at := map[[3]int64]int{}
	for i, w := range ws {
		for _, v := range w {
			k := key(v)
			if j, ok := at[k]; ok {
				union(i, j)
			} else {
				at[k] = i
			}
		}
	}
	// corners lying on another triangle (pieces set against each other)
	type ck [3]int
	grid := map[ck][]int{}
	gk := func(x, y, z float64) ck {
		return ck{int(math.Floor(x / cell)), int(math.Floor(y / cell)), int(math.Floor(z / cell))}
	}
	for i, w := range ws {
		lo, hi := w[0], w[0]
		for _, v := range w[1:] {
			lo = Vec{math.Min(lo.X, v.X), math.Min(lo.Y, v.Y), math.Min(lo.Z, v.Z)}
			hi = Vec{math.Max(hi.X, v.X), math.Max(hi.Y, v.Y), math.Max(hi.Z, v.Z)}
		}
		a, b := gk(lo.X-touchEps, lo.Y-touchEps, lo.Z-touchEps), gk(hi.X+touchEps, hi.Y+touchEps, hi.Z+touchEps)
		for x := a[0]; x <= b[0]; x++ {
			for y := a[1]; y <= b[1]; y++ {
				for z := a[2]; z <= b[2]; z++ {
					grid[ck{x, y, z}] = append(grid[ck{x, y, z}], i)
				}
			}
		}
	}
	for i, w := range ws {
		for _, v := range w {
			for _, j := range grid[gk(v.X, v.Y, v.Z)] {
				if find(i) == find(j) {
					continue
				}
				if pointTriDist(v, ws[j]) < touchEps {
					union(i, j)
				}
			}
		}
	}
	type part struct {
		lo, hi Vec
		area   float64
	}
	parts := map[int]*part{}
	for i, w := range ws {
		r := find(i)
		p := parts[r]
		if p == nil {
			p = &part{lo: w[0], hi: w[0]}
			parts[r] = p
		}
		for _, v := range w {
			p.lo = Vec{math.Min(p.lo.X, v.X), math.Min(p.lo.Y, v.Y), math.Min(p.lo.Z, v.Z)}
			p.hi = Vec{math.Max(p.hi.X, v.X), math.Max(p.hi.Y, v.Y), math.Max(p.hi.Z, v.Z)}
		}
		e1, e2 := w[1].Sub(w[0]), w[2].Sub(w[0])
		c := Vec{e1.Y*e2.Z - e1.Z*e2.Y, e1.Z*e2.X - e1.X*e2.Z, e1.X*e2.Y - e1.Y*e2.X}
		p.area += math.Sqrt(c.X*c.X+c.Y*c.Y+c.Z*c.Z) / 2
	}
	main, best := -1, -1.0
	for r, p := range parts {
		if p.area > best {
			main, best = r, p.area
		}
	}
	gone := map[int]bool{}
	for r, p := range parts {
		if r == main || p.area > 0.4*best {
			continue
		}
		e := p.hi.Sub(p.lo)
		across := math.Max(e.X, math.Max(e.Y, e.Z))
		thin := math.Min(e.X, e.Z) < looseThin
		if across < looseMax || thin {
			gone[r] = true
		}
	}
	for i := range ws {
		drop[i] = gone[find(i)]
	}
	// Things set against the building (barrels, a lamp post, a rug at the
	// door, a border of planks, a fence): pieces of their own (no corner
	// shared with another piece) whose middle lies outside the walls (the
	// outline of the tall upright triangles), that stay low or are thin.
	for i := range parent {
		parent[i] = i
	}
	for i, w := range ws {
		for _, v := range w {
			if j := at[key(v)]; j != i {
				union(i, j)
			}
		}
	}
	parts = map[int]*part{}
	for i, w := range ws {
		r := find(i)
		p := parts[r]
		if p == nil {
			p = &part{lo: w[0], hi: w[0]}
			parts[r] = p
		}
		for _, v := range w {
			p.lo = Vec{math.Min(p.lo.X, v.X), math.Min(p.lo.Y, v.Y), math.Min(p.lo.Z, v.Z)}
			p.hi = Vec{math.Max(p.hi.X, v.X), math.Max(p.hi.Y, v.Y), math.Max(p.hi.Z, v.Z)}
		}
	}
	var wall [][2]float64
	ground := math.Inf(1)
	for _, w := range ws {
		for _, v := range w {
			ground = math.Min(ground, v.Y)
		}
	}
	for i, w := range ws {
		// walls: upright triangles of big pieces (not a post's sides)
		if pe := parts[find(i)].hi.Sub(parts[find(i)].lo); math.Max(pe.X, pe.Z) < 2 {
			continue
		}
		e1, e2 := w[1].Sub(w[0]), w[2].Sub(w[0])
		nrm := e1.Cross(e2)
		lo, hi := math.Min(w[0].Y, math.Min(w[1].Y, w[2].Y)), math.Max(w[0].Y, math.Max(w[1].Y, w[2].Y))
		if l := nrm.Len(); l > 0 && math.Abs(nrm.Y/l) < 0.3 && hi-lo > 0.9 && lo < ground+1.0 {
			for _, v := range w {
				wall = append(wall, [2]float64{v.X, v.Z})
			}
		}
	}
	walls := hullXZ(wall)
	if len(walls) < 3 {
		return drop
	}
	inside := func(x, z float64) bool {
		for k := range walls {
			a, b := walls[k], walls[(k+1)%len(walls)]
			if (b[0]-a[0])*(z-a[1])-(b[1]-a[1])*(x-a[0]) < 0 {
				return false
			}
		}
		return true
	}
	gone = map[int]bool{}
	for r, p := range parts {
		e := p.hi.Sub(p.lo)
		mid := p.lo.Add(vscale(e, 0.5))
		if inside(mid.X, mid.Z) || p.lo.Y > ground+0.5 {
			continue
		}
		low := p.hi.Y < ground+1.3
		thin := math.Min(e.X, e.Z) < 1.1 && math.Max(e.X, e.Z) < 4
		if (low && math.Max(e.X, e.Z) < 3.5) || thin {
			gone[r] = true
		}
	}
	for i := range ws {
		if gone[find(i)] {
			drop[i] = true
		}
	}
	return drop
}

// pointTriDist: distance of p to triangle w.
func pointTriDist(p Vec, w [3]Vec) float64 {
	a, b, c := w[0], w[1], w[2]
	ab, ac, ap := b.Sub(a), c.Sub(a), p.Sub(a)
	dot := func(u, v Vec) float64 { return u.X*v.X + u.Y*v.Y + u.Z*v.Z }
	d1, d2 := dot(ab, ap), dot(ac, ap)
	near := func(q Vec) float64 { d := p.Sub(q); return math.Sqrt(dot(d, d)) }
	if d1 <= 0 && d2 <= 0 {
		return near(a)
	}
	bp := p.Sub(b)
	d3, d4 := dot(ab, bp), dot(ac, bp)
	if d3 >= 0 && d4 <= d3 {
		return near(b)
	}
	vc := d1*d4 - d3*d2
	if vc <= 0 && d1 >= 0 && d3 <= 0 {
		v := d1 / (d1 - d3)
		return near(a.Add(vscale(ab, v)))
	}
	cp := p.Sub(c)
	d5, d6 := dot(ab, cp), dot(ac, cp)
	if d6 >= 0 && d5 <= d6 {
		return near(c)
	}
	vb := d5*d2 - d1*d6
	if vb <= 0 && d2 >= 0 && d6 <= 0 {
		w := d2 / (d2 - d6)
		return near(a.Add(vscale(ac, w)))
	}
	va := d3*d6 - d5*d4
	if va <= 0 && (d4-d3) >= 0 && (d5-d6) >= 0 {
		w := (d4 - d3) / ((d4 - d3) + (d5 - d6))
		return near(b.Add(vscale(c.Sub(b), w)))
	}
	den := 1 / (va + vb + vc)
	v, w2 := vb*den, vc*den
	return near(a.Add(vscale(ab, v)).Add(vscale(ac, w2)))
}

func vscale(v Vec, k float64) Vec { return Vec{v.X * k, v.Y * k, v.Z * k} }

// Signs of shops, inns and sanctums: boards with a symbol (a house for the
// inn, a sword, a shield, a leaf for the item shop, the sanctum's star …).
// The game draws each as a flat board (two triangles of one of these
// textures, an atlas of four symbols; the texture coordinates pick one) or,
// in a few towns, a small carved sign of its own (Kaocho, Ayuthay, the
// border town, Rago's harbour). They hang on walls, stand on roofs or on
// shop counters. Cut out of a town, a house leaves them out; they are
// pieces of their own (schild.go). The notice boards of Passaj's road and
// the ruins (crid_kanban, gnp_r_kanban) are no shop signs.
func isSignTex(t string) bool {
	switch t {
	case "crid_kanban", "gnp_r_kanban":
		return false
	case "ayty_shop_a":
		return true
	}
	return strings.Contains(t, "kanban")
}
