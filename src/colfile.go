package main

// Field-map collision (mapdata/flmap/<map>/<map>.col, LZ40-compressed).
//
//	u32  triangle count
//	tri  [count] 52 bytes: 3 vertices, normal (fx32 x,y,z each), u32 attribute
//	     (older test maps use 48-byte triangles without the attribute)
//	fx32 bounding box: min x,y,z, max x,y,z
//	u32  edge count
//	edge [count] 44 bytes: u32 triangle, u32 edge (0..2, from vertex i to i+1),
//	     start point, direction (end - start), inward wall normal (fx32 x,y,z)
//	...  two more sections (special zones and a point list) kept byte for byte
//
// The edges are the invisible walls along the rim of the walkable surface.
// Only floor triangles (|normal.y| >= 0.5, attribute low half != 2) carry
// edges. Which open floor edges get a wall is a level-design choice: where
// the player may step or jump down, there is none.
// There is no spatial index: the game checks every triangle, so triangles can
// simply be appended.

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

type Vec struct{ X, Y, Z float64 }

func (a Vec) Sub(b Vec) Vec { return Vec{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec) Add(b Vec) Vec { return Vec{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec) Cross(b Vec) Vec {
	return Vec{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X}
}
func (a Vec) Len() float64 { return math.Sqrt(a.X*a.X + a.Y*a.Y + a.Z*a.Z) }
func (a Vec) Norm() Vec {
	l := a.Len()
	if l == 0 {
		return a
	}
	return Vec{a.X / l, a.Y / l, a.Z / l}
}

type ColTri struct {
	V    [3]Vec `json:"v"`
	N    Vec    `json:"n"`
	Attr uint32 `json:"attr"`
}

type ColEdge struct {
	Tri  int `json:"tri"`
	Edge int `json:"edge"`
	P    Vec `json:"p"`
	D    Vec `json:"d"`
	N    Vec `json:"n"`
}

type ColFile struct {
	Tris    []ColTri  `json:"tris"`
	Min     Vec       `json:"min"`
	Max     Vec       `json:"max"`
	Edges   []ColEdge `json:"edges"`
	Extra   []byte    `json:"-"`
	triSize int
}

func fx(b []byte) float64 { return float64(int32(le.Uint32(b))) / 4096 }
func putFx(b []byte, v float64) {
	le.PutUint32(b, uint32(int32(math.Round(v*4096))))
}
func readVec(b []byte) Vec   { return Vec{fx(b), fx(b[4:]), fx(b[8:])} }
func putVec(b []byte, v Vec) { putFx(b, v.X); putFx(b[4:], v.Y); putFx(b[8:], v.Z) }

// ParseCol reads a decompressed .col file.
func ParseCol(d []byte) (*ColFile, error) {
	if len(d) < 4 {
		return nil, errors.New("collision file too short")
	}
	nt := int(le.Uint32(d))
	for _, ts := range []int{52, 48} {
		p := 4 + nt*ts
		if nt > 0x10000 || p+28 > len(d) {
			continue
		}
		ne := int(le.Uint32(d[p+24:]))
		q := p + 28 + ne*44
		if ne > 0x10000 || q+4 > len(d) {
			continue
		}
		if ts == 48 && q+4 != len(d) {
			continue
		}
		c := &ColFile{triSize: ts, Min: readVec(d[p:]), Max: readVec(d[p+12:]), Extra: append([]byte(nil), d[q:]...)}
		for i := 0; i < nt; i++ {
			b := d[4+i*ts:]
			t := ColTri{V: [3]Vec{readVec(b), readVec(b[12:]), readVec(b[24:])}, N: readVec(b[36:])}
			if ts == 52 {
				t.Attr = le.Uint32(b[48:])
			}
			c.Tris = append(c.Tris, t)
		}
		bad := false
		for i := 0; i < ne; i++ {
			b := d[p+28+i*44:]
			e := ColEdge{Tri: int(le.Uint32(b)), Edge: int(le.Uint32(b[4:])), P: readVec(b[8:]), D: readVec(b[20:]), N: readVec(b[32:])}
			if e.Tri >= nt || e.Edge > 2 {
				bad = true
				break
			}
			c.Edges = append(c.Edges, e)
		}
		if !bad {
			return c, nil
		}
	}
	return nil, fmt.Errorf("unknown collision layout (%d triangles, %d bytes)", nt, len(d))
}

// Build writes the file back (uncompressed).
func (c *ColFile) Build() []byte {
	ts := c.triSize
	if ts == 0 {
		ts = 52
	}
	out := make([]byte, 4+len(c.Tris)*ts+28+len(c.Edges)*44)
	le.PutUint32(out, uint32(len(c.Tris)))
	for i, t := range c.Tris {
		b := out[4+i*ts:]
		putVec(b, t.V[0])
		putVec(b[12:], t.V[1])
		putVec(b[24:], t.V[2])
		putVec(b[36:], t.N)
		if ts == 52 {
			le.PutUint32(b[48:], t.Attr)
		}
	}
	// the game merges the edge list with the triangles near the player and
	// expects it sorted by triangle (every original file is)
	sort.SliceStable(c.Edges, func(i, j int) bool { return c.Edges[i].Tri < c.Edges[j].Tri })
	p := 4 + len(c.Tris)*ts
	putVec(out[p:], c.Min)
	putVec(out[p+12:], c.Max)
	le.PutUint32(out[p+24:], uint32(len(c.Edges)))
	for i, e := range c.Edges {
		b := out[p+28+i*44:]
		le.PutUint32(b, uint32(e.Tri))
		le.PutUint32(b[4:], uint32(e.Edge))
		putVec(b[8:], e.P)
		putVec(b[20:], e.D)
		putVec(b[32:], e.N)
	}
	return append(out, c.Extra...)
}

// edgeKey identifies an edge independent of direction, on the fx32 grid.
type edgeKey [6]int32

func fxi(v float64) int32 { return int32(math.Round(v * 4096)) }

func keyOf(a, b Vec) edgeKey {
	ka := [3]int32{fxi(a.X), fxi(a.Y), fxi(a.Z)}
	kb := [3]int32{fxi(b.X), fxi(b.Y), fxi(b.Z)}
	if kb[0] < ka[0] || kb[0] == ka[0] && (kb[1] < ka[1] || kb[1] == ka[1] && kb[2] < ka[2]) {
		ka, kb = kb, ka
	}
	return edgeKey{ka[0], ka[1], ka[2], kb[0], kb[1], kb[2]}
}

// wallEdge builds the edge record for edge k of triangle i.
func (c *ColFile) wallEdge(i, k int) ColEdge {
	t := c.Tris[i]
	a, b := t.V[k], t.V[(k+1)%3]
	d := b.Sub(a)
	// horizontal direction pointing into the surface (the game's own rule
	// for 97% of its edges; the rest are on slopes)
	n := t.N.Cross(d)
	n.Y = 0
	return ColEdge{Tri: i, Edge: k, P: a, D: d, N: n.Norm()}
}

// OpenEdges returns the edges of the given triangles that no other triangle
// in the set shares: the rim of that surface.
func (c *ColFile) OpenEdges(set map[int]bool) []ColEdge {
	count := map[edgeKey]int{}
	for i := range c.Tris {
		if set != nil && !set[i] {
			continue
		}
		t := c.Tris[i]
		for k := 0; k < 3; k++ {
			count[keyOf(t.V[k], t.V[(k+1)%3])]++
		}
	}
	var out []ColEdge
	for i := range c.Tris {
		if set != nil && !set[i] {
			continue
		}
		t := c.Tris[i]
		for k := 0; k < 3; k++ {
			if count[keyOf(t.V[k], t.V[(k+1)%3])] == 1 {
				out = append(out, c.wallEdge(i, k))
			}
		}
	}
	return out
}

// RecalcBounds sets the bounding box from the triangles.
func (c *ColFile) RecalcBounds() {
	if len(c.Tris) == 0 {
		return
	}
	mn := c.Tris[0].V[0]
	mx := mn
	for _, t := range c.Tris {
		for _, v := range t.V {
			mn = Vec{math.Min(mn.X, v.X), math.Min(mn.Y, v.Y), math.Min(mn.Z, v.Z)}
			mx = Vec{math.Max(mx.X, v.X), math.Max(mx.Y, v.Y), math.Max(mx.Z, v.Z)}
		}
	}
	c.Min, c.Max = mn, mx
}

// triNormal is the unit normal of a triangle as the game stores it.
func triNormal(v [3]Vec) Vec {
	return v[1].Sub(v[0]).Cross(v[2].Sub(v[0])).Norm()
}

func (r *ROM) colPath(folder string) string {
	return "mapdata/flmap/" + folder + "/" + folder + ".col"
}

func (r *ROM) LoadCol(folder string) (*ColFile, error) {
	fid, ok := r.ByName[r.colPath(folder)]
	if !ok {
		return nil, errors.New("this map has no collision file")
	}
	d := r.File(fid)
	if len(d) > 0 && d[0] == 0x40 {
		var err error
		if d, err = lz40Decode(d); err != nil {
			return nil, err
		}
	}
	return ParseCol(d)
}

func (r *ROM) SaveCol(folder string, c *ColFile) {
	r.SetFile(r.ByName[r.colPath(folder)], lz40Encode(c.Build()))
}

// ExtendFromEdge adds a rectangular floor in front of wall edge ei, reaching
// length units outward. The wall along the seam is removed and the new rim
// gets walls. It returns the four corners (seam start, seam end, far end,
// far start) for building the matching model geometry.
func (c *ColFile) ExtendFromEdge(ei int, length float64) ([4]Vec, error) {
	if ei < 0 || ei >= len(c.Edges) {
		return [4]Vec{}, errors.New("no such edge")
	}
	e := c.Edges[ei]
	out := Vec{-e.N.X, 0, -e.N.Z}.Norm()
	if out.Len() == 0 {
		return [4]Vec{}, errors.New("edge has no direction")
	}
	p0, p1 := e.P, e.P.Add(e.D)
	far := Vec{out.X * length, 0, out.Z * length}
	q := [4]Vec{p0, p1, p1.Add(far), p0.Add(far)}
	attr := c.Tris[e.Tri].Attr
	base := len(c.Tris)
	for _, v := range [][3]Vec{{q[0], q[1], q[2]}, {q[0], q[2], q[3]}} {
		if triNormal(v).Y < 0 {
			v[1], v[2] = v[2], v[1]
		}
		c.Tris = append(c.Tris, ColTri{V: v, N: triNormal(v), Attr: attr})
	}
	c.Edges = append(c.Edges[:ei], c.Edges[ei+1:]...)
	seam := keyOf(p0, p1)
	for i := base; i < len(c.Tris); i++ {
		t := c.Tris[i]
		for k := 0; k < 3; k++ {
			a, b := t.V[k], t.V[(k+1)%3]
			if keyOf(a, b) == seam {
				continue
			}
			shared := false
			for j := base; j < len(c.Tris); j++ {
				if j == i {
					continue
				}
				for kk := 0; kk < 3; kk++ {
					if keyOf(c.Tris[j].V[kk], c.Tris[j].V[(kk+1)%3]) == keyOf(a, b) {
						shared = true
					}
				}
			}
			if !shared {
				c.Edges = append(c.Edges, c.wallEdge(i, k))
			}
		}
	}
	c.RecalcBounds()
	return q, nil
}

// nearestAttr returns the attribute of the collision triangle closest to p
// whose kind (floor or wall) matches.
func (c *ColFile) nearestAttr(p Vec, floor bool) uint32 {
	best, bd := uint32(0), math.Inf(1)
	for _, t := range c.Tris {
		if (math.Abs(t.N.Y) >= 0.5) != floor || t.Attr&0xffff == 2 {
			continue
		}
		m := Vec{(t.V[0].X + t.V[1].X + t.V[2].X) / 3, (t.V[0].Y + t.V[1].Y + t.V[2].Y) / 3, (t.V[0].Z + t.V[1].Z + t.V[2].Z) / 3}
		if d := m.Sub(p).Len(); d < bd {
			best, bd = t.Attr, d
		}
	}
	return best
}

// AddWall adds a vertical wall from a to b (their Y is the foot height),
// h units high. It blocks from both sides.
func (c *ColFile) AddWall(a, b Vec, h float64) {
	d := b.Sub(a)
	d.Y = 0
	if d.Len() < 1e-3 {
		return
	}
	mid := Vec{(a.X + b.X) / 2, a.Y, (a.Z + b.Z) / 2}
	attr := c.nearestAttr(mid, false)
	a2, b2 := Vec{a.X, a.Y + h, a.Z}, Vec{b.X, a.Y + h, b.Z}
	b0 := Vec{b.X, a.Y, b.Z}
	base := len(c.Tris)
	for _, t := range [][3]Vec{{a, b0, b2}, {a, b2, a2}} {
		c.Tris = append(c.Tris, ColTri{V: t, N: triNormal(t), Attr: attr})
	}
	// the floor triangle under the wall, for the edge records
	ft := base
	for i, t := range c.Tris[:base] {
		if t.N.Y < 0.5 {
			continue
		}
		if y, ok := heightOn(t.V, mid.X, mid.Z); ok && math.Abs(y-a.Y) < 0.5 {
			ft = i
			break
		}
	}
	n := Vec{0, 1, 0}.Cross(d).Norm()
	for _, s := range []float64{1, -1} {
		c.Edges = append(c.Edges, ColEdge{Tri: ft, Edge: 0, P: Vec{a.X, a.Y, a.Z}, D: Vec{d.X, 0, d.Z}, N: Vec{n.X * s, 0, n.Z * s}})
	}
	c.RecalcBounds()
}

// AddRamp adds a sloped floor over the rectangle x0..x1, z0..z1 rising from
// y0 to y1 along axis (0: +x, 1: -x, 2: +z, 3: -z). The two long sides get
// walls, the low and high ends stay open.
func (c *ColFile) AddRamp(x0, z0, x1, z1, y0, y1 float64, axis int) [4]Vec {
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	if z0 > z1 {
		z0, z1 = z1, z0
	}
	hAt := func(x, z float64) float64 {
		var f float64
		switch axis {
		case 0:
			f = (x - x0) / (x1 - x0)
		case 1:
			f = (x1 - x) / (x1 - x0)
		case 2:
			f = (z - z0) / (z1 - z0)
		default:
			f = (z1 - z) / (z1 - z0)
		}
		return y0 + (y1-y0)*f
	}
	q := [4]Vec{{x0, hAt(x0, z0), z0}, {x1, hAt(x1, z0), z0}, {x1, hAt(x1, z1), z1}, {x0, hAt(x0, z1), z1}}
	attr := c.nearestAttr(Vec{(x0 + x1) / 2, (y0 + y1) / 2, (z0 + z1) / 2}, true)
	base := len(c.Tris)
	for _, t := range [][3]Vec{{q[0], q[1], q[2]}, {q[0], q[2], q[3]}} {
		if triNormal(t).Y < 0 {
			t[1], t[2] = t[2], t[1]
		}
		c.Tris = append(c.Tris, ColTri{V: t, N: triNormal(t), Attr: attr})
	}
	// walls along the slope only; the ends connect to whatever is there
	var ends [][2]Vec
	for _, e := range c.OpenEdges(map[int]bool{base: true, base + 1: true}) {
		dx, dz := math.Abs(e.D.X), math.Abs(e.D.Z)
		alongX := dx > dz
		if (axis < 2) == alongX {
			c.Edges = append(c.Edges, e)
		} else {
			ends = append(ends, [2]Vec{e.P, e.P.Add(e.D)})
		}
	}
	for _, e := range ends {
		c.OpenSeam(e[0], e[1])
	}
	c.RecalcBounds()
	return q
}

// overlap is the length two edges share when they lie on the same line at
// the same height (within tol), else 0.
func edgeOverlap(a0, a1, b0, b1 Vec, tol float64) float64 {
	d := a1.Sub(a0)
	d.Y = 0
	l := d.Len()
	if l < 1e-6 {
		return 0
	}
	u := Vec{d.X / l, 0, d.Z / l}
	dist := func(p Vec) float64 { // distance of p from the line through a0
		q := p.Sub(a0)
		return math.Abs(q.X*u.Z - q.Z*u.X)
	}
	if dist(b0) > tol || dist(b1) > tol || math.Abs(b0.Y-a0.Y) > 0.35 || math.Abs(b1.Y-a1.Y) > 0.35 && math.Abs(b1.Y-a0.Y) > 0.35 {
		return 0
	}
	t0 := (b0.X-a0.X)*u.X + (b0.Z-a0.Z)*u.Z
	t1 := (b1.X-a0.X)*u.X + (b1.Z-a0.Z)*u.Z
	if t0 > t1 {
		t0, t1 = t1, t0
	}
	return math.Max(0, math.Min(l, t1)-math.Max(0, t0))
}

// OpenSeam removes walls lying along the segment a-b (e.g. where a ramp
// meets the ground). It returns how many walls were removed.
func (c *ColFile) OpenSeam(a, b Vec) int {
	n := 0
	keep := c.Edges[:0]
	for _, e := range c.Edges {
		q := e.P.Add(e.D)
		el := math.Hypot(e.D.X, e.D.Z)
		if el > 0 && edgeOverlap(a, b, e.P, q, 0.08) >= 0.6*el {
			n++
			continue
		}
		keep = append(keep, e)
	}
	c.Edges = keep
	return n
}

// MergeSeams removes pairs of walls where new floor (edges from index
// first on) meets existing floor at the same height: both walls face each
// other along the same line.
func (c *ColFile) MergeSeams(first int) int {
	drop := map[int]bool{}
	for i := first; i < len(c.Edges); i++ {
		e := c.Edges[i]
		el := math.Hypot(e.D.X, e.D.Z)
		for j := 0; j < first; j++ {
			if drop[j] {
				continue
			}
			o := c.Edges[j]
			if e.N.X*o.N.X+e.N.Z*o.N.Z > -0.9 { // must face each other
				continue
			}
			ol := math.Hypot(o.D.X, o.D.Z)
			ov := edgeOverlap(e.P, e.P.Add(e.D), o.P, o.P.Add(o.D), 0.08)
			if ov >= 0.6*math.Min(el, ol) {
				drop[i], drop[j] = true, true
			}
		}
	}
	keep := c.Edges[:0]
	for i, e := range c.Edges {
		if !drop[i] {
			keep = append(keep, e)
		}
	}
	c.Edges = keep
	return len(drop) / 2
}

// AddEdgeWall blocks the line a-b like the original maps do: two edge
// records (one per side) on the floor triangle under the middle of the
// line, no wall triangles (the game treats their top as floor).
func (c *ColFile) AddEdgeWall(a, b Vec) bool {
	d := b.Sub(a)
	d.Y = 0
	if d.Len() < 1e-3 {
		return false
	}
	mid := Vec{(a.X + b.X) / 2, (a.Y + b.Y) / 2, (a.Z + b.Z) / 2}
	ft, best := -1, 1e9
	for i, t := range c.Tris {
		if t.N.Y < 0.5 || !pointInTri2(mid.X, mid.Z, t.V) {
			continue
		}
		if y, ok := heightOn(t.V, mid.X, mid.Z); ok && math.Abs(y-mid.Y) < best {
			ft, best = i, math.Abs(y-mid.Y)
		}
	}
	if ft < 0 || best > 1.5 {
		return false
	}
	y, _ := heightOn(c.Tris[ft].V, a.X, a.Z)
	p := Vec{a.X, y, a.Z}
	n := Vec{0, 1, 0}.Cross(d).Norm()
	for _, s := range []float64{1, -1} {
		c.Edges = append(c.Edges, ColEdge{Tri: ft, Edge: 0, P: p, D: Vec{d.X, 0, d.Z}, N: Vec{n.X * s, 0, n.Z * s}})
	}
	return true
}

// CutHole cuts the convex polygon poly (x/z, either winding) out of the
// floor triangles whose height at its corners lies within tol of y, and
// puts walls on the new rim: the game checks walls only on triangle edges
// (edge records), so a wall in the middle of a triangle does nothing.
// The cut triangles are split into convex pieces (fanned), keeping their
// winding, attribute and normal; their old walls carry over to the pieces
// that lie on them. Returns how many triangles were cut.
func (c *ColFile) CutHole(poly []Vec, y, tol float64) int {
	n := len(poly)
	if n < 3 {
		return 0
	}
	// counter-clockwise in x/z (inside on the left of each edge)
	area := 0.0
	for i := range poly {
		a, b := poly[i], poly[(i+1)%n]
		area += a.X*b.Z - b.X*a.Z
	}
	if area < 0 {
		p := make([]Vec, n)
		for i := range poly {
			p[i] = poly[n-1-i]
		}
		poly = p
	}
	side := func(e int, p Vec) float64 { // > 0: inside of edge e
		a, b := poly[e], poly[(e+1)%n]
		return (b.X-a.X)*(p.Z-a.Z) - (b.Z-a.Z)*(p.X-a.X)
	}
	clip := func(pts []Vec, e int, keepIn bool) []Vec {
		var out []Vec
		for i := range pts {
			p, q := pts[i], pts[(i+1)%len(pts)]
			sp, sq := side(e, p), side(e, q)
			if !keepIn {
				sp, sq = -sp, -sq
			}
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
	polyArea := func(pts []Vec) float64 {
		s := 0.0
		for i := range pts {
			a, b := pts[i], pts[(i+1)%len(pts)]
			s += a.X*b.Z - b.X*a.Z
		}
		return s / 2
	}
	onLine := func(a, b, p Vec) bool { // p on segment a-b (x/z)
		d := Vec{b.X - a.X, 0, b.Z - a.Z}
		l := math.Hypot(d.X, d.Z)
		if l < 1e-6 {
			return false
		}
		cr := (d.X*(p.Z-a.Z) - d.Z*(p.X-a.X)) / l
		t := (d.X*(p.X-a.X) + d.Z*(p.Z-a.Z)) / (l * l)
		return math.Abs(cr) < 2e-3 && t > -1e-3 && t < 1+1e-3
	}
	overlaps := func(t ColTri) bool {
		for _, v := range t.V {
			inAll := true
			for e := 0; e < n; e++ {
				inAll = inAll && side(e, v) > 1e-6
			}
			if inAll {
				return true
			}
		}
		for _, p := range poly {
			if pointInTri2(p.X, p.Z, t.V) {
				return true
			}
		}
		// edges crossing
		for k := 0; k < 3; k++ {
			a, b := t.V[k], t.V[(k+1)%3]
			for e := 0; e < n; e++ {
				p, q := poly[e], poly[(e+1)%n]
				d1 := (b.X-a.X)*(p.Z-a.Z) - (b.Z-a.Z)*(p.X-a.X)
				d2 := (b.X-a.X)*(q.Z-a.Z) - (b.Z-a.Z)*(q.X-a.X)
				d3 := side(e, a)
				d4 := side(e, b)
				if d1*d2 < 0 && d3*d4 < 0 {
					return true
				}
			}
		}
		return false
	}
	oldWalls := map[int][]ColEdge{}
	for _, e := range c.Edges {
		oldWalls[e.Tri] = append(oldWalls[e.Tri], e)
	}
	var tris []ColTri
	var edges []ColEdge
	cut := 0
	for i, t := range c.Tris {
		if t.N.Y < 0.5 || !overlaps(t) {
			k := len(tris)
			tris = append(tris, t)
			for _, e := range oldWalls[i] {
				e.Tri = k
				edges = append(edges, e)
			}
			continue
		}
		hy, ok := heightOn(t.V, poly[0].X, poly[0].Z)
		if !ok {
			hy = (t.V[0].Y + t.V[1].Y + t.V[2].Y) / 3
		}
		if math.Abs(hy-y) > tol {
			k := len(tris)
			tris = append(tris, t)
			for _, e := range oldWalls[i] {
				e.Tri = k
				edges = append(edges, e)
			}
			continue
		}
		cut++
		ccw := polyArea(t.V[:]) > 0
		rest := t.V[:]
		var pieces [][]Vec
		for e := 0; e < n && len(rest) >= 3; e++ {
			if out := clip(rest, e, false); len(out) >= 3 && math.Abs(polyArea(out)) > 1e-5 {
				pieces = append(pieces, out)
			}
			rest = clip(rest, e, true)
		}
		// the planar height of the cut triangle at a point
		plane := func(p Vec) Vec {
			a, b, cc := t.V[0], t.V[1], t.V[2]
			d := (b.Z-cc.Z)*(a.X-cc.X) + (cc.X-b.X)*(a.Z-cc.Z)
			if math.Abs(d) < 1e-12 {
				return p
			}
			l1 := ((b.Z-cc.Z)*(p.X-cc.X) + (cc.X-b.X)*(p.Z-cc.Z)) / d
			l2 := ((cc.Z-a.Z)*(p.X-cc.X) + (a.X-cc.X)*(p.Z-cc.Z)) / d
			return Vec{p.X, l1*a.Y + l2*b.Y + (1-l1-l2)*cc.Y, p.Z}
		}
		for _, pc := range pieces {
			if (polyArea(pc) > 0) != ccw {
				for l, r := 0, len(pc)-1; l < r; l, r = l+1, r-1 {
					pc[l], pc[r] = pc[r], pc[l]
				}
			}
			// the hole's corners that lie on the piece's sides become
			// corners of the piece, so its sides end where the hole's do
			var full []Vec
			for f := range pc {
				a, b := pc[f], pc[(f+1)%len(pc)]
				full = append(full, a)
				var on []Vec
				for _, q := range poly {
					if onLine(a, b, q) && math.Hypot(q.X-a.X, q.Z-a.Z) > 1e-3 && math.Hypot(q.X-b.X, q.Z-b.Z) > 1e-3 {
						on = append(on, q)
					}
				}
				sort.Slice(on, func(x, y int) bool {
					return math.Hypot(on[x].X-a.X, on[x].Z-a.Z) < math.Hypot(on[y].X-a.X, on[y].Z-a.Z)
				})
				full = append(full, on...)
			}
			// fanned from the centre: no flat triangles where corners lie
			// in a row
			var ctr Vec
			for _, p := range full {
				ctr = ctr.Add(p)
			}
			ctr = Vec{ctr.X / float64(len(full)), 0, ctr.Z / float64(len(full))}
			for f := range full {
				v := [3]Vec{plane(ctr), plane(full[f]), plane(full[(f+1)%len(full)])}
				if math.Abs(polyArea(v[:])) < 1e-6 {
					continue
				}
				nt := ColTri{V: v, N: t.N, Attr: t.Attr}
				k := len(tris)
				tris = append(tris, nt)
				c2 := &ColFile{Tris: tris}
				for s := 1; s < 2; s++ { // edge 1: the piece's side
					a, b := v[s], v[(s+1)%3]
					wall := false
					for e := 0; e < n && !wall; e++ { // on the hole's rim
						wall = onLine(poly[e], poly[(e+1)%n], a) && onLine(poly[e], poly[(e+1)%n], b)
					}
					for _, oe := range oldWalls[i] { // on an old wall
						if wall {
							break
						}
						p0, p1 := t.V[oe.Edge], t.V[(oe.Edge+1)%3]
						wall = onLine(p0, p1, a) && onLine(p0, p1, b)
					}
					if wall {
						edges = append(edges, c2.wallEdge(k, s))
					}
				}
			}
		}
	}
	if cut == 0 {
		return 0
	}
	c.Tris, c.Edges = tris, edges
	c.RecalcBounds()
	return cut
}
