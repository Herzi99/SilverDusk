package main

// Terrain: build a whole landscape (floors, cliffs, terraces) from a height
// function as one coherent mesh, textured with surfaces borrowed from other
// maps, shaded through vertex colours, and with collision for the walkable
// parts. Used for new areas so they do not look stitched together.

import (
	"errors"
	"math"
)

// terrTex is a texture source: triangle Tri of map Map.
type terrTex struct {
	Map string
	Tri int
}

type extraTri struct {
	V   [3]Vec
	Tex int
	Up  bool    // flip to face upwards if needed
	AO  float64 // shade factor (0 = 1)
	// ST, if set, gives the corners' texture coordinates in texels of the
	// source texture (rows of stones laid along a curve), instead of the
	// world mapping of the source triangle
	ST *[3][2]float64
}

type terrSpec struct {
	X0, Z0, X1, Z1 float64
	Step           float64
	// Warp, if set, moves a vertex after the jitter; x, z are its grid
	// position. Used to pull the foot of a cut wall under its edge so the
	// wall stands vertical (vines need that).
	Warp func(x, z float64, p Vec) Vec
	H    func(x, z float64) float64
	// Tex picks the texture (index into Texs) for a triangle.
	Tex func(c Vec, n Vec) int
	// TexAt, if set, picks it from the triangle's undisturbed grid corners
	// (cell centres) instead: lets the caller keep texture borders on the
	// cell borders (overlays in Extra) instead of zigzags across cells
	TexAt func(g [3]Vec, c Vec, n Vec) int
	Texs  []terrTex
	// Alpha: polygon alpha per texture index (1..31), for borrowed
	// materials that should be more see-through here
	Alpha map[int]int
	// TexScale: texture repeats per world unit relative to the source
	// triangle (0 = 1), per texture index
	TexScale map[int]float64
	// Walk tells walkable triangles; they become the collision floor.
	Walk   func(c Vec, n Vec) bool
	Jitter float64 // horizontal roughness of steep parts
	Attr   uint32
	Light  Vec
	// Dim darkens every vertex colour (caves); 0 = as lit
	Dim float64
	// Hole, if set, leaves out triangles (by centroid) where pasted pieces go.
	Hole func(x, z float64) bool
	// PreciseCol: collision follows warped cells exactly (climbing puzzles
	// need the floor right up to a cut wall); otherwise warped flat cells
	// use the plain grid cell, which gives far smaller files
	PreciseCol bool
	// Block: cells whose floor is not walkable (under walls and buildings);
	// their border becomes the wall the game checks
	Block func(x, z float64) bool
	// Extra: more triangles (drawn only, no collision) with a texture index
	Extra []extraTri
	// Tint lets the caller colour a vertex (shade 0..1 already applied).
	Tint func(p Vec, shade float64) [3]float64
}

// value noise
func hash2(i, j int) float64 {
	h := uint32(i)*374761393 + uint32(j)*668265263
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h&0xffff) / 65535
}

func vnoise(x, z float64) float64 {
	i, j := math.Floor(x), math.Floor(z)
	fx, fz := x-i, z-j
	ux, uz := fx*fx*(3-2*fx), fz*fz*(3-2*fz)
	a := hash2(int(i), int(j))
	b := hash2(int(i)+1, int(j))
	c := hash2(int(i), int(j)+1)
	d := hash2(int(i)+1, int(j)+1)
	return a + (b-a)*ux + (c-a)*uz + (a-b-c+d)*ux*uz
}

func fbm(x, z float64) float64 {
	return vnoise(x, z)*0.6 + vnoise(x*2.1+17, z*2.1+5)*0.3 + vnoise(x*4.3+3, z*4.3+41)*0.1
}

func (a *App) buildTerrain(folder string, s terrSpec) (int, error) {
	if s.Step <= 0 {
		return 0, errors.New("step")
	}
	nx := int(math.Round((s.X1-s.X0)/s.Step)) + 1
	nz := int(math.Round((s.Z1-s.Z0)/s.Step)) + 1
	hs := make([][]float64, nz)
	for j := range hs {
		hs[j] = make([]float64, nx)
		for i := range hs[j] {
			hs[j][i] = s.H(s.X0+float64(i)*s.Step, s.Z0+float64(j)*s.Step)
		}
	}
	hAt := func(i, j int) float64 {
		if i < 0 {
			i = 0
		}
		if j < 0 {
			j = 0
		}
		if i >= nx {
			i = nx - 1
		}
		if j >= nz {
			j = nz - 1
		}
		return hs[j][i]
	}
	// vertex positions, steep places pushed around a bit
	pos := make([][]Vec, nz)
	for j := range pos {
		pos[j] = make([]Vec, nx)
		for i := range pos[j] {
			x, z := s.X0+float64(i)*s.Step, s.Z0+float64(j)*s.Step
			h := hs[j][i]
			steep := 0.0
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				steep = math.Max(steep, math.Abs(hAt(i+d[0], j+d[1])-h))
			}
			p := Vec{x, h, z}
			if steep > 0.8 && i > 0 && j > 0 && i < nx-1 && j < nz-1 {
				k := math.Min(1, (steep-0.8)/1.5) * s.Jitter
				p.X += (vnoise(x*1.7+3, z*1.7) - 0.5) * 2 * k
				p.Z += (vnoise(x*1.7, z*1.7+9) - 0.5) * 2 * k
				p.Y += (vnoise(x*2.3+7, z*2.3+1) - 0.5) * k
			}
			if s.Warp != nil {
				p = s.Warp(x, z, p)
			}
			pos[j][i] = p
		}
	}
	// smooth vertex normals and ambient occlusion
	norm := func(i, j int) Vec {
		dx := (hAt(i+1, j) - hAt(i-1, j)) / (2 * s.Step)
		dz := (hAt(i, j+1) - hAt(i, j-1)) / (2 * s.Step)
		return Vec{-dx, 1, -dz}.Norm()
	}
	ao := func(i, j int) float64 {
		h := hs[j][i]
		sum, n := 0.0, 0
		for dj := -3; dj <= 3; dj++ {
			for di := -3; di <= 3; di++ {
				if d := hAt(i+di, j+dj) - h; d > 0 {
					sum += math.Min(d, 6) / math.Max(1, math.Hypot(float64(di), float64(dj)))
				}
				n++
			}
		}
		return math.Max(0.45, 1-sum/float64(n)*0.55)
	}
	L := s.Light.Norm()
	col := func(i, j int) uint32 {
		n := norm(i, j)
		d := n.X*L.X + n.Y*L.Y + n.Z*L.Z
		sh := (0.62 + 0.38*math.Max(0, d)) * ao(i, j)
		rgb := [3]float64{sh, sh, sh}
		if s.Tint != nil {
			rgb = s.Tint(pos[j][i], sh)
		}
		if s.Dim > 0 {
			for q := range rgb {
				rgb[q] *= s.Dim
			}
		}
		c := func(v float64) uint32 { return uint32(math.Max(0, math.Min(31, math.Round(v*31)))) }
		return c(rgb[0]) | c(rgb[1])<<5 | c(rgb[2])<<10
	}
	// texture mapping per source
	type texMap struct {
		src    *MapModel
		st     tri
		sa, sb float64
		ta, tb float64
		w, h   float64
		part   meshPart
	}
	srcs := map[string]*MapModel{}
	tms := make([]*texMap, len(s.Texs))
	for k, t := range s.Texs {
		src := srcs[t.Map]
		if src == nil {
			var err error
			if src, err = a.loadModelSrc(t.Map); err != nil {
				return 0, err
			}
			srcs[t.Map] = src
		}
		if t.Tri < 0 || t.Tri >= len(src.Tris) {
			return 0, errors.New("terrain: bad source triangle")
		}
		st := src.Tris[t.Tri]
		if st.mat == nil || st.mat.tex == nil {
			return 0, errors.New("terrain: source has no texture")
		}
		sw := triWorld(st)
		sn := triNormal(sw)
		var suv [3][2]float64
		for q := range sw {
			suv[q][0], suv[q][1] = planeUV(sw[q], sn)
		}
		sa, sb, ok1 := fitUV(suv, [3]float64{st.v[0].s, st.v[1].s, st.v[2].s})
		ta, tb, ok2 := fitUV(suv, [3]float64{st.v[0].t, st.v[1].t, st.v[2].t})
		if !ok1 || !ok2 {
			return 0, errors.New("terrain: source triangle has no usable mapping")
		}
		tms[k] = &texMap{src: src, st: st, sa: sa, sb: sb, ta: ta, tb: tb,
			w: float64(st.mat.tex.w), h: float64(st.mat.tex.h),
			part: meshPart{MatID: st.matID, Tex: st.mat.texName, Pal: st.mat.palName, Alpha: s.Alpha[k]}}
	}
	c := a.tileCol
	if c == nil {
		var err error
		if c, err = a.rom.LoadCol(folder); err != nil {
			return 0, err
		}
	}
	walk := map[int]bool{}
	ntri := 0
	colCell := make([][]float64, nz)
	colSet := make([][]bool, nz)
	for j := range colCell {
		colCell[j] = make([]float64, nx)
		colSet[j] = make([]bool, nx)
	}
	put := func(t [3]Vec, n Vec, k int, cs [3]uint32, st *[3][2]float64) {
		tm := tms[k]
		var mt [3]meshVert
		var su, sv [3]float64
		for q, p := range t {
			if st != nil {
				su[q], sv[q] = st[q][0], st[q][1]
				continue
			}
			var u, v float64
			if n.Y >= 0.7 {
				u, v = p.X, p.Z
			} else if math.Abs(n.X) > math.Abs(n.Z) {
				u, v = -p.Z*math.Copysign(1, n.X), p.Y
			} else {
				u, v = p.X*math.Copysign(1, n.Z), p.Y
			}
			if sc := s.TexScale[k]; sc > 0 {
				u, v = u*sc, v*sc
			}
			su[q], sv[q] = tm.sa*u+tm.sb*v, tm.ta*u+tm.tb*v
		}
		// keep texture coordinates small: shift by whole (mirrored) repeats
		shift := func(a [3]float64, w float64) [3]float64 {
			m := math.Min(a[0], math.Min(a[1], a[2]))
			o := math.Floor(m/(2*w)) * 2 * w
			return [3]float64{a[0] - o, a[1] - o, a[2] - o}
		}
		su, sv = shift(su, tm.w), shift(sv, tm.h)
		for q := range t {
			mt[q] = meshVert{P: t[q], S: su[q], T: sv[q], C: cs[q]}
		}
		tm.part.Tris = append(tm.part.Tris, mt)
	}
	// free colour for extra geometry: light by its normal
	freeCol := func(p, n Vec, ao float64) uint32 {
		d := n.X*L.X + n.Y*L.Y + n.Z*L.Z
		sh := (0.62 + 0.38*math.Max(0, d)) * ao
		rgb := [3]float64{sh, sh, sh}
		if s.Tint != nil {
			rgb = s.Tint(p, sh)
		}
		c := func(v float64) uint32 { return uint32(math.Max(0, math.Min(31, math.Round(v*31)))) }
		return c(rgb[0]) | c(rgb[1])<<5 | c(rgb[2])<<10
	}
	emit := func(ids [3][2]int) {
		var t [3]Vec
		for q, id := range ids {
			t[q] = pos[id[1]][id[0]]
		}
		// orientation from the undisturbed grid, so overhangs made by the
		// jitter keep facing outwards
		var g [3]Vec
		for q, id := range ids {
			g[q] = Vec{s.X0 + float64(id[0])*s.Step, hs[id[1]][id[0]], s.Z0 + float64(id[1])*s.Step}
		}
		if triNormal(g).Y < 0 {
			t[1], t[2] = t[2], t[1]
			ids[1], ids[2] = ids[2], ids[1]
		}
		n := triNormal(t)
		cen := centroid(t)
		if s.Hole != nil {
			if gc := centroid(g); s.Hole(gc.X, gc.Z) {
				return
			}
		}
		k := -1
		if s.TexAt != nil {
			k = s.TexAt(g, cen, n)
		} else {
			k = s.Tex(cen, n)
		}
		put(t, n, k, [3]uint32{col(ids[0][0], ids[0][1]), col(ids[1][0], ids[1][1]), col(ids[2][0], ids[2][1])}, nil)
		ntri++
		cellBlocked := func(i, j int) bool {
			return s.Block != nil && s.Block(s.X0+(float64(i)+0.5)*s.Step, s.Z0+(float64(j)+0.5)*s.Step)
		}
		if n.Y <= 0 {
			return
		}
		// flat triangles on the plain grid: collision comes later as big
		// merged rectangles (the col file was twice the size of an original
		// town's); walkability is decided per cell
		flat := n.Y > 0.9999
		i0, j0, i1, j1 := ids[0][0], ids[0][1], ids[0][0], ids[0][1]
		for _, id := range ids {
			// warped cells too: their collision is the plain grid cell
			// (steps then stop the player half a unit early)
			if hs[id[1]][id[0]] != hs[ids[0][1]][ids[0][0]] {
				flat = false
			}
			if s.PreciseCol {
				p := pos[id[1]][id[0]]
				if p.X != s.X0+float64(id[0])*s.Step || p.Z != s.Z0+float64(id[1])*s.Step {
					flat = false
				}
			}
			i0, j0 = min(i0, id[0]), min(j0, id[1])
			i1, j1 = max(i1, id[0]), max(j1, id[1])
		}
		if flat {
			h := hs[ids[0][1]][ids[0][0]]
			for jj := j0; jj < j1; jj++ {
				for ii := i0; ii < i1; ii++ {
					cc := Vec{s.X0 + (float64(ii)+0.5)*s.Step, h, s.Z0 + (float64(jj)+0.5)*s.Step}
					if cellBlocked(ii, jj) || !s.Walk(cc, n) {
						continue
					}
					colCell[jj][ii] = h
					colSet[jj][ii] = true
				}
			}
			return
		}
		if !s.Walk(cen, n) {
			return
		}
		if gc := centroid(g); s.Block != nil && s.Block(gc.X, gc.Z) {
			return
		}
		walk[len(c.Tris)] = true
		c.Tris = append(c.Tris, ColTri{V: t, N: n, Attr: s.Attr})
	}
	// flat stretches become big pieces (far fewer triangles; the DS map heap
	// is small): blocks of up to 16 cells a side with one height, one
	// texture and no hole
	done := make([][]bool, nz)
	for j := range done {
		done[j] = make([]bool, nx)
	}
	cellTex := func(i, j int) int {
		c := Vec{s.X0 + (float64(i)+0.5)*s.Step, hs[j][i], s.Z0 + (float64(j)+0.5)*s.Step}
		if s.Hole != nil && s.Hole(c.X, c.Z) {
			return -1
		}
		if s.TexAt != nil {
			// both triangles of the cell must agree
			p := func(ii, jj int) Vec {
				return Vec{s.X0 + float64(ii)*s.Step, hs[jj][ii], s.Z0 + float64(jj)*s.Step}
			}
			up := Vec{0, 1, 0}
			a := s.TexAt([3]Vec{p(i, j), p(i+1, j+1), p(i+1, j)}, c, up)
			b := s.TexAt([3]Vec{p(i, j), p(i, j+1), p(i+1, j+1)}, c, up)
			if a != b {
				return -1
			}
			return a
		}
		return s.Tex(c, Vec{0, 1, 0})
	}
	// greedy rectangles of flat cells with one height and one texture
	cellOK := func(i, j int) (float64, int, bool) {
		h0 := hs[j][i]
		for _, d := range [][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
			ii, jj := i+d[0], j+d[1]
			if hs[jj][ii] != h0 {
				return 0, 0, false
			}
			if s.Warp != nil {
				x, z := s.X0+float64(ii)*s.Step, s.Z0+float64(jj)*s.Step
				if p := s.Warp(x, z, Vec{x, h0, z}); p.X != x || p.Z != z {
					return 0, 0, false
				}
			}
		}
		t := cellTex(i, j)
		return h0, t, t >= 0
	}
	type cinfo struct {
		h  float64
		t  int
		ok bool
	}
	ci := make([][]cinfo, nz)
	for j := 0; j+1 < nz; j++ {
		ci[j] = make([]cinfo, nx)
		for i := 0; i+1 < nx; i++ {
			h, t, ok := cellOK(i, j)
			ci[j][i] = cinfo{h, t, ok}
		}
	}
	// only cells whose neighbours are flat at the same height join bigger
	// pieces: a big piece next to a slope leaves cracks (T-junctions)
	inner := make([][]bool, nz)
	for j := 0; j+1 < nz; j++ {
		inner[j] = make([]bool, nx)
		for i := 0; i+1 < nx; i++ {
			c0 := ci[j][i]
			if !c0.ok {
				continue
			}
			okn := true
			for dj := -1; dj <= 1 && okn; dj++ {
				for di := -1; di <= 1; di++ {
					ii, jj := i+di, j+dj
					if ii < 0 || jj < 0 || ii+1 >= nx || jj+1 >= nz {
						continue
					}
					if c := ci[jj][ii]; !c.ok || c.h != c0.h {
						okn = false
						break
					}
				}
			}
			inner[j][i] = okn
		}
	}
	for j := 0; j+1 < nz; j++ {
		for i := 0; i+1 < nx; i++ {
			c0 := ci[j][i]
			if done[j][i] || !c0.ok || !inner[j][i] {
				continue
			}
			same := func(ii, jj int) bool {
				c := ci[jj][ii]
				return !done[jj][ii] && c.ok && inner[jj][ii] && c.h == c0.h && c.t == c0.t
			}
			w := 1
			for i+w+1 < nx && w < 16 && same(i+w, j) {
				w++
			}
			d := 1
			for j+d+1 < nz && d < 16 {
				ok := true
				for ii := i; ii < i+w; ii++ {
					if !same(ii, j+d) {
						ok = false
						break
					}
				}
				if !ok {
					break
				}
				d++
			}
			if w < 2 || d < 2 {
				continue
			}
			// a fan around a grid point inside, through every grid point
			// of the rim: the cells around meet it corner to corner (a big
			// quad meeting small cells in T-junctions shows thin cracks)
			c := [2]int{i + w/2, j + d/2}
			var rim [][2]int
			for k := 0; k < d; k++ {
				rim = append(rim, [2]int{i, j + k})
			}
			for k := 0; k < w; k++ {
				rim = append(rim, [2]int{i + k, j + d})
			}
			for k := d; k > 0; k-- {
				rim = append(rim, [2]int{i + w, j + k})
			}
			for k := w; k > 0; k-- {
				rim = append(rim, [2]int{i + k, j})
			}
			for k := range rim {
				emit([3][2]int{c, rim[k], rim[(k+1)%len(rim)]})
			}
			for jj := j; jj < j+d; jj++ {
				for ii := i; ii < i+w; ii++ {
					done[jj][ii] = true
				}
			}
		}
	}
	for j := 0; j+1 < nz; j++ {
		for i := 0; i+1 < nx; i++ {
			if done[j][i] {
				continue
			}
			a00, a10, a01, a11 := [2]int{i, j}, [2]int{i + 1, j}, [2]int{i, j + 1}, [2]int{i + 1, j + 1}
			// split along the diagonal that follows the terrain better
			if math.Abs(hs[j][i]-hs[j+1][i+1]) <= math.Abs(hs[j][i+1]-hs[j+1][i]) {
				emit([3][2]int{a00, a11, a10})
				emit([3][2]int{a00, a01, a11})
			} else {
				emit([3][2]int{a00, a01, a10})
				emit([3][2]int{a10, a01, a11})
			}
		}
	}
	// extra geometry (smooth paths and walls drawn as lines)
	for _, e := range s.Extra {
		n := triNormal(e.V)
		if n.Y < -0.01 && e.Up {
			e.V[1], e.V[2] = e.V[2], e.V[1]
			if e.ST != nil {
				st := *e.ST
				st[1], st[2] = st[2], st[1]
				e.ST = &st
			}
			n = triNormal(e.V)
		}
		ao := e.AO
		if ao == 0 {
			ao = 1
		}
		put(e.V, n, e.Tex, [3]uint32{freeCol(e.V[0], n, ao), freeCol(e.V[1], n, ao), freeCol(e.V[2], n, ao)}, e.ST)
		ntri++
	}
	// merged collision rectangles: greedy, same height, any size
	used := make([][]bool, nz)
	for j := range used {
		used[j] = make([]bool, nx)
	}
	for j := 0; j < nz; j++ {
		for i := 0; i < nx; i++ {
			if !colSet[j][i] || used[j][i] {
				continue
			}
			h := colCell[j][i]
			same := func(ii, jj int) bool { return colSet[jj][ii] && !used[jj][ii] && colCell[jj][ii] == h }
			w := 1
			for i+w < nx && same(i+w, j) && w < 24 {
				w++
			}
			d := 1
			for j+d < nz && d < 24 {
				ok := true
				for ii := i; ii < i+w; ii++ {
					if !same(ii, j+d) {
						ok = false
						break
					}
				}
				if !ok {
					break
				}
				d++
			}
			for jj := j; jj < j+d; jj++ {
				for ii := i; ii < i+w; ii++ {
					used[jj][ii] = true
				}
			}
			x0, z0 := s.X0+float64(i)*s.Step, s.Z0+float64(j)*s.Step
			x1, z1 := x0+float64(w)*s.Step, z0+float64(d)*s.Step
			for _, t := range [][3]Vec{{{x0, h, z0}, {x1, h, z1}, {x1, h, z0}}, {{x0, h, z0}, {x0, h, z1}, {x1, h, z1}}} {
				walk[len(c.Tris)] = true
				c.Tris = append(c.Tris, ColTri{V: t, N: Vec{0, 1, 0}, Attr: s.Attr})
			}
		}
	}
	first := len(c.Edges)
	// merged quads meet small cells in T-junctions; an edge is only a wall
	// if there is no walkable floor right across it
	var walkTris []int
	for i := range walk {
		walkTris = append(walkTris, i)
	}
	floorNear := func(x, z, y float64) bool {
		for _, i := range walkTris {
			t := c.Tris[i].V
			if !pointInTri2(x, z, t) {
				continue
			}
			if math.Abs(centroid(t).Y-y) < 0.6 {
				return true
			}
		}
		return false
	}
	for _, e := range c.OpenEdges(walk) {
		m := Vec{e.P.X + e.D.X*0.5, e.P.Y + e.D.Y*0.5, e.P.Z + e.D.Z*0.5}
		dl := math.Hypot(e.D.X, e.D.Z)
		if dl < 1e-6 {
			continue
		}
		ox, oz := -e.D.Z/dl*0.05, e.D.X/dl*0.05
		if floorNear(m.X+ox, m.Z+oz, m.Y) && floorNear(m.X-ox, m.Z-oz, m.Y) {
			continue
		}
		c.Edges = append(c.Edges, e)
	}
	c.MergeSeams(first)
	c.RecalcBounds()
	m := a.tileModel
	if m == nil {
		var err error
		if m, err = a.rom.LoadMapModel(folder); err != nil {
			return 0, err
		}
	}
	// parts grouped by source map (one call each, so materials are shared);
	// big parts split in tiles so each sits in a node near it
	bySrc := map[*MapModel][]meshPart{}
	var srcOrder []*MapModel
	for _, tm := range tms {
		if len(tm.part.Tris) == 0 {
			continue
		}
		tiles := map[[2]int][][3]meshVert{}
		var keys [][2]int
		for _, t := range tm.part.Tris {
			cc := centroid([3]Vec{t[0].P, t[1].P, t[2].P})
			k := [2]int{int(math.Floor(cc.X / terrTile)), int(math.Floor(cc.Z / terrTile))}
			if _, ok := tiles[k]; !ok {
				keys = append(keys, k)
			}
			tiles[k] = append(tiles[k], t)
		}
		if _, ok := bySrc[tm.src]; !ok {
			srcOrder = append(srcOrder, tm.src)
		}
		for _, k := range keys {
			p := tm.part
			p.Tris = tiles[k]
			bySrc[tm.src] = append(bySrc[tm.src], p)
		}
	}
	for _, src := range srcOrder {
		if err := m.addParts(src, bySrc[src]); err != nil {
			return 0, err
		}
	}
	if err := m.Save(); err != nil {
		return 0, err
	}
	if a.tileCol == nil {
		a.rom.SaveCol(folder, c)
	}
	return ntri, nil
}

// terrTile: size of the pieces a terrain texture is cut into (each piece is
// one shape). Few shapes matter more than node culling: with more than about
// 100 shapes the change to the world map hangs.
const terrTile = 1000.0

func pointInTri2(x, z float64, t [3]Vec) bool {
	d := func(a, b Vec) float64 { return (x-b.X)*(a.Z-b.Z) - (a.X-b.X)*(z-b.Z) }
	d1, d2, d3 := d(t[0], t[1]), d(t[1], t[2]), d(t[2], t[0])
	neg := d1 < 0 || d2 < 0 || d3 < 0
	pos := d1 > 0 || d2 > 0 || d3 > 0
	return !(neg && pos)
}
