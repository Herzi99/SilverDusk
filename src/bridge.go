package main

// Bridges on the world map.
//
// A bridge is the game's own bridge model (worldobject "bridge", 5.66 long
// along its x axis, deck 2.4 wide), stretched to the length between two banks
// and turned along them, as Dark Dawn places its bridges.
//
// World collision (inner file 0 of every tile narc wmXXx_YYz):
//
//	u32 n; n x 52-byte triangles (3 x fx32 vertex, fx32 normal, u16 type, u16 0);
//	bbox (6 x fx32); u32 ne; ne x 44-byte edges (u32 tri, u32 edge no.,
//	fx32 start[3], vec[3], normal[3] pointing to the walkable side), sorted
//	by tri; then a spatial index of the original triangle footprints.
//
// New triangles would need a new index, so the deck is made from the
// triangles already there: water, cliff and slope triangles under the deck
// are squeezed into the deck rectangle and laid on the deck (type 8, like
// Dark Dawn's own bridge decks). Walls (edges) inside the deck are cut out;
// two walls along the deck sides keep Matthew on it. The game only checks
// edges of triangles near the player, so the side walls are listed for every
// deck triangle.

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

// WeltBruecke: a bridge from bank A to bank B (world map coordinates).
type WeltBruecke struct {
	AX float64 `json:"ax"`
	AZ float64 `json:"az"`
	BX float64 `json:"bx"`
	BZ float64 `json:"bz"`
}

const (
	bridgeModelLen = 5.66
	bridgeHalfW    = 1.2
	bridgeMaxLen   = 16
)

// collision triangle types: walkable ground keeps its shape, the rest under a
// deck becomes deck (0 wall, 5 steep slope, 6 river bank, 7 sea, 13 sea floor,
// 15 cliff, 18 deep)
var bridgeSqueeze = map[uint16]bool{0: true, 5: true, 6: true, 7: true, 13: true, 15: true, 18: true}

type wmCol struct {
	name string
	idx  int // file in worldmap.narc
	data []byte
}

func worldCols(r *ROM) ([]*wmCol, error) {
	raw := r.File(r.ByName["mapdata/wldmap/worldmap.narc"])
	names, files := narcNames(raw), narcFiles(raw)
	var out []*wmCol
	for i, n := range names {
		if !strings.HasPrefix(n, "wm") || !strings.HasSuffix(n, "z.bin") {
			continue
		}
		t := files[i]
		if len(t) > 0 && t[0] == 0x40 {
			var err error
			if t, err = lz40Decode(t); err != nil {
				return nil, err
			}
		}
		c := narcFiles(t)[0]
		if len(c) > 0 && c[0] == 0x40 {
			c, _ = lz40Decode(c)
		}
		out = append(out, &wmCol{n, i, c})
	}
	return out, nil
}

func (c *wmCol) tri(k int) (P [3]Vec, typ uint16) {
	o := 4 + 52*k
	for i := 0; i < 3; i++ {
		P[i] = Vec{fx32(c.data, o+12*i), fx32(c.data, o+12*i+4), fx32(c.data, o+12*i+8)}
	}
	return P, le.Uint16(c.data[o+48:])
}

// groundAt: height of the highest walkable triangle over (x, z).
func groundAt(cols []*wmCol, x, z float64) (float64, bool) {
	best, ok := math.Inf(-1), false
	for _, c := range cols {
		n := int(le.Uint32(c.data))
		for k := 0; k < n; k++ {
			P, typ := c.tri(k)
			if bridgeSqueeze[typ] {
				continue
			}
			if y, in := triHeight(P, x, z); in && y > best {
				best, ok = y, true
			}
		}
	}
	return best, ok
}

func triHeight(P [3]Vec, x, z float64) (float64, bool) {
	d := (P[1].Z-P[2].Z)*(P[0].X-P[2].X) + (P[2].X-P[1].X)*(P[0].Z-P[2].Z)
	if math.Abs(d) < 1e-9 {
		return 0, false
	}
	a := ((P[1].Z-P[2].Z)*(x-P[2].X) + (P[2].X-P[1].X)*(z-P[2].Z)) / d
	b := ((P[2].Z-P[0].Z)*(x-P[2].X) + (P[0].X-P[2].X)*(z-P[2].Z)) / d
	c := 1 - a - b
	const e = -1e-4
	if a < e || b < e || c < e {
		return 0, false
	}
	return a*P[0].Y + b*P[1].Y + c*P[2].Y, true
}

// bridgeGeo: the deck in local coordinates u (along A->B, 0..L) and v (across).
type bridgeGeo struct {
	ax, az, dx, dz, L float64
	hA, hB            float64
}

func (g bridgeGeo) local(x, z float64) (u, v float64) {
	rx, rz := x-g.ax, z-g.az
	return rx*g.dx + rz*g.dz, -rx*g.dz + rz*g.dx
}
func (g bridgeGeo) world(u, v float64) (x, z float64) {
	return g.ax + u*g.dx - v*g.dz, g.az + u*g.dz + v*g.dx
}
func (g bridgeGeo) deckY(u float64) float64 {
	t := math.Min(math.Max(u/g.L, 0), 1)
	return g.hA + (g.hB-g.hA)*t
}

// clipSeg returns the part [t0, t1] of the segment p->p+d (xz) inside the deck.
func (g bridgeGeo) clipSeg(sx, sz, ex, ez float64) (float64, float64, bool) {
	u0, v0 := g.local(sx, sz)
	u1, v1 := g.local(ex, ez)
	t0, t1 := 0.0, 1.0
	for _, c := range [][2]float64{{u0, u1 - u0}, {-u0 + g.L, -(u1 - u0)}, {v0 + bridgeHalfW, v1 - v0}, {-v0 + bridgeHalfW, -(v1 - v0)}} {
		// keep where c0 + t*c1 >= 0
		c0, c1 := c[0], c[1]
		if math.Abs(c1) < 1e-12 {
			if c0 < 0 {
				return 0, 0, false
			}
			continue
		}
		t := -c0 / c1
		if c1 > 0 {
			t0 = math.Max(t0, t)
		} else {
			t1 = math.Min(t1, t)
		}
	}
	return t0, t1, t1-t0 > 1e-6
}

// addBridges puts the bridges into the world map: models and collision.
func addBridges(r *ROM, bs []WeltBruecke, logf func(string, ...any)) error {
	if len(bs) == 0 {
		return nil
	}
	cols, err := worldCols(r)
	if err != nil {
		return err
	}
	changed := map[*wmCol]bool{}
	var places []*WorldPlace
	for i, b := range bs {
		name := fmt.Sprintf("Brücke %d", i+1)
		dx, dz := b.BX-b.AX, b.BZ-b.AZ
		L := math.Hypot(dx, dz)
		if L < 2 {
			return fmt.Errorf("%s ist zu kurz", name)
		}
		if L > bridgeMaxLen {
			return fmt.Errorf("%s ist zu lang (höchstens %d)", name, bridgeMaxLen)
		}
		hA, okA := groundAt(cols, b.AX, b.AZ)
		hB, okB := groundAt(cols, b.BX, b.BZ)
		if !okA || !okB {
			return fmt.Errorf("%s: beide Enden müssen auf begehbarem Land liegen", name)
		}
		if math.Abs(hA-hB) > 2.5 {
			return fmt.Errorf("%s: die Ufer sind zu verschieden hoch (%.1f)", name, math.Abs(hA-hB))
		}
		g := bridgeGeo{b.AX, b.AZ, dx / L, dz / L, L, hA, hB}
		n, err := g.applyDeck(cols, changed)
		if err == errNoIndex { // a tile with an index we can't rewrite: old way
			n, err = g.apply(cols, changed)
		}
		if err != nil {
			return fmt.Errorf("%s: %v", name, err)
		}
		logf("  %s: Länge %.1f, Höhe %.1f–%.1f, %d Dreiecke als Deck", name, L, hA, hB, n)
		// model: local x along A->B; the game turns x by rotY to (cos, -sin)
		rot := math.Atan2(-g.dz, g.dx) * 180 / math.Pi
		places = append(places, &WorldPlace{Name: "bridge", Share: true, Decor: true,
			X: (b.AX + b.BX) / 2, Y: (hA + hB) / 2, Z: (b.AZ + b.BZ) / 2, RotY: math.Mod(rot+360, 360),
			ScaleX: (L + 0.3) / bridgeModelLen})
	}
	// write the changed collision files back
	wfid := r.ByName["mapdata/wldmap/worldmap.narc"]
	raw := r.File(wfid)
	files := narcFiles(raw)
	for c := range changed {
		t := files[c.idx]
		comp := len(t) > 0 && t[0] == 0x40
		if comp {
			t, _ = lz40Decode(t)
		}
		inner := narcFiles(t)
		ic := len(inner[0]) > 0 && inner[0][0] == 0x40
		if ic {
			inner[0] = lz40Encode(c.data)
		} else {
			inner[0] = c.data
		}
		t = narcBuild(t, inner)
		if comp {
			t = lz40Encode(t)
		}
		files[c.idx] = t
	}
	r.SetFile(wfid, narcBuild(raw, files))
	return addWorldPlaces(r, places)
}

// apply lays the deck into every tile under it; returns the number of deck
// triangles.
func (g bridgeGeo) apply(cols []*wmCol, changed map[*wmCol]bool) (int, error) {
	// sample points of the deck (for the coverage check)
	type pt struct{ u, v float64 }
	var samples []pt
	for u := 0.3; u < g.L-0.3; u += 0.25 {
		for v := -bridgeHalfW + 0.2; v <= bridgeHalfW-0.2; v += 0.25 {
			samples = append(samples, pt{u, v})
		}
	}
	covered := make([]bool, len(samples))
	total := 0
	for _, c := range cols {
		d := append([]byte(nil), c.data...)
		n := int(le.Uint32(d))
		var deck []uint32
		for k := 0; k < n; k++ {
			P, typ := c.tri(k)
			// walkable ground at deck height covers the deck too
			if !bridgeSqueeze[typ] {
				for i, s := range samples {
					if !covered[i] {
						x, z := g.world(s.u, s.v)
						if y, in := triHeight(P, x, z); in && math.Abs(y-g.deckY(s.u)) < 0.6 {
							covered[i] = true
						}
					}
				}
				continue
			}
			var minU, maxU, minV, maxV = math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
			for _, p := range P {
				u, v := g.local(p.X, p.Z)
				minU, maxU = math.Min(minU, u), math.Max(maxU, u)
				minV, maxV = math.Min(minV, v), math.Max(maxV, v)
			}
			if maxU < 0 || minU > g.L || maxV < -bridgeHalfW || minV > bridgeHalfW {
				continue
			}
			var Q [3]Vec
			for i, p := range P {
				u, v := g.local(p.X, p.Z)
				u = math.Min(math.Max(u, 0), g.L)
				v = math.Min(math.Max(v, -bridgeHalfW), bridgeHalfW)
				x, z := g.world(u, v)
				Q[i] = Vec{x, g.deckY(u), z}
			}
			nv := Q[1].Sub(Q[0]).Cross(Q[2].Sub(Q[0]))
			L := nv.Len()
			if L < 1e-4 {
				continue
			}
			if nv.Y < 0 {
				Q[1], Q[2] = Q[2], Q[1]
				nv = Vec{-nv.X, -nv.Y, -nv.Z}
			}
			o := 4 + 52*k
			vals := []float64{Q[0].X, Q[0].Y, Q[0].Z, Q[1].X, Q[1].Y, Q[1].Z, Q[2].X, Q[2].Y, Q[2].Z, nv.X / L, nv.Y / L, nv.Z / L}
			for i, x := range vals {
				le.PutUint32(d[o+4*i:], uint32(int32(math.Round(x*4096))))
			}
			le.PutUint16(d[o+48:], 8)
			le.PutUint16(d[o+50:], 0)
			deck = append(deck, uint32(k))
			for i, s := range samples {
				if !covered[i] {
					x, z := g.world(s.u, s.v)
					if _, in := triHeight(Q, x, z); in {
						covered[i] = true
					}
				}
			}
		}
		// edges: cut out what lies on the deck, add the side walls
		e := 4 + 52*n + 24
		ne := int(le.Uint32(d[e:]))
		rec := func(k int) []byte { return d[e+4+44*k : e+4+44*k+44] }
		cut := false
		var recs [][]byte
		for k := 0; k < ne; k++ {
			r := rec(k)
			s := Vec{fx32(r, 8), fx32(r, 12), fx32(r, 16)}
			v := Vec{fx32(r, 20), fx32(r, 24), fx32(r, 28)}
			t0, t1, in := g.clipSeg(s.X, s.Z, s.X+v.X, s.Z+v.Z)
			if !in {
				recs = append(recs, r)
				continue
			}
			cut = true
			piece := func(a, b float64) {
				if b-a < 0.02 {
					return
				}
				q := append([]byte(nil), r...)
				ps := Vec{s.X + v.X*a, s.Y + v.Y*a, s.Z + v.Z*a}
				for i, x := range []float64{ps.X, ps.Y, ps.Z, v.X * (b - a), v.Y * (b - a), v.Z * (b - a)} {
					le.PutUint32(q[8+4*i:], uint32(int32(math.Round(x*4096))))
				}
				recs = append(recs, q)
			}
			piece(0, t0)
			piece(t1, 1)
		}
		if len(deck) == 0 && !cut {
			continue
		}
		wall := func(tri uint32, side float64) []byte {
			b := make([]byte, 44)
			le.PutUint32(b, tri)
			x0, z0 := g.world(0, side*bridgeHalfW)
			x1, z1 := g.world(g.L, side*bridgeHalfW)
			// normal towards the deck middle
			nx, nz := -g.dz*(-side), g.dx*(-side)
			for i, x := range []float64{x0, g.hA, z0, x1 - x0, g.hB - g.hA, z1 - z0, nx, 0, nz} {
				le.PutUint32(b[8+4*i:], uint32(int32(math.Round(x*4096))))
			}
			return b
		}
		for _, t := range deck {
			recs = append(recs, wall(t, -1), wall(t, 1))
		}
		for i := 1; i < len(recs); i++ {
			for j := i; j > 0 && le.Uint32(recs[j]) < le.Uint32(recs[j-1]); j-- {
				recs[j], recs[j-1] = recs[j-1], recs[j]
			}
		}
		nd := append([]byte(nil), d[:e]...)
		var cnt [4]byte
		le.PutUint32(cnt[:], uint32(len(recs)))
		nd = append(nd, cnt[:]...)
		for _, x := range recs {
			nd = append(nd, x...)
		}
		nd = append(nd, d[e+4+44*ne:]...)
		c.data = nd
		changed[c] = true
		total += len(deck)
	}
	miss := 0
	for _, cv := range covered {
		if !cv {
			miss++
		}
	}
	if total == 0 {
		return 0, errors.New("hier ist kein Wasser oder Abhang zu überbrücken")
	}
	if len(samples) > 0 && miss*20 > len(samples) {
		return 0, fmt.Errorf("das Deck hätte Lücken (%d%%); setze die Brücke etwas anders", miss*100/len(samples))
	}
	return total, nil
}

var errNoIndex = errors.New("tile index not supported")

// applyDeck gives the bridge its own deck: new triangles (type 8) along the
// whole deck, entered into the tiles' spatial index (wmindex.go), with walls
// along both sides; the banks' walls across the deck are cut out. What lay
// under the deck stays as it was.
func (g bridgeGeo) applyDeck(cols []*wmCol, changed map[*wmCol]bool) (int, error) {
	type tile struct {
		c   *wmCol
		idx *wmIndex
		new [][3]Vec
	}
	var tiles []*tile
	for _, c := range cols {
		d := c.data
		n := int(le.Uint32(d))
		e := 4 + 52*n + 24
		ne := int(le.Uint32(d[e:]))
		x, err := parseWMIndex(d[e+4+44*ne:])
		if err != nil {
			// does the deck touch this tile at all?
			for k := 0; k < n; k++ {
				P, _ := c.tri(k)
				for _, p := range P {
					u, v := g.local(p.X, p.Z)
					if u >= -1 && u <= g.L+1 && math.Abs(v) <= bridgeHalfW+1 {
						return 0, errNoIndex
					}
				}
			}
			continue
		}
		tiles = append(tiles, &tile{c: c, idx: x})
	}
	// deck pieces: strips of at most 1.5 along the bridge, each in the tile
	// whose index covers its middle
	steps := int(math.Ceil(g.L / 1.5))
	corner := func(u, v float64) Vec { x, z := g.world(u, v); return Vec{x, g.deckY(u), z} }
	for i := 0; i < steps; i++ {
		u0, u1 := g.L*float64(i)/float64(steps), g.L*float64(i+1)/float64(steps)
		mx, mz := g.world((u0+u1)/2, 0)
		var t *tile
		for _, tl := range tiles {
			r := tl.idx.root
			if mx >= r.min.X && mx <= r.max.X && mz >= r.min.Z && mz <= r.max.Z {
				t = tl
				break
			}
		}
		if t == nil {
			return 0, errors.New("die Brücke liegt nicht ganz auf der Weltkarte")
		}
		a, b, c, d := corner(u0, -bridgeHalfW), corner(u1, -bridgeHalfW), corner(u1, bridgeHalfW), corner(u0, bridgeHalfW)
		t.new = append(t.new, [3]Vec{a, b, c}, [3]Vec{a, c, d})
	}
	total := 0
	for _, t := range tiles {
		d := t.c.data
		n := int(le.Uint32(d))
		e := 4 + 52*n + 24
		ne := int(le.Uint32(d[e:]))
		// walls of the banks across the deck
		var recs [][]byte
		cut := false
		for k := 0; k < ne; k++ {
			r := d[e+4+44*k : e+4+44*k+44]
			s := Vec{fx32(r, 8), fx32(r, 12), fx32(r, 16)}
			v := Vec{fx32(r, 20), fx32(r, 24), fx32(r, 28)}
			t0, t1, in := g.clipSeg(s.X, s.Z, s.X+v.X, s.Z+v.Z)
			if !in || math.Abs(s.Y-g.deckY(0)) > 3 && math.Abs(s.Y-g.deckY(g.L)) > 3 {
				recs = append(recs, append([]byte(nil), r...))
				continue
			}
			cut = true
			piece := func(a, b float64) {
				if b-a < 0.02 {
					return
				}
				q := append([]byte(nil), r...)
				ps := Vec{s.X + v.X*a, s.Y + v.Y*a, s.Z + v.Z*a}
				for i, x := range []float64{ps.X, ps.Y, ps.Z, v.X * (b - a), v.Y * (b - a), v.Z * (b - a)} {
					le.PutUint32(q[8+4*i:], uint32(int32(math.Round(x*4096))))
				}
				recs = append(recs, q)
			}
			piece(0, t0)
			piece(t1, 1)
		}
		if len(t.new) == 0 && !cut {
			continue
		}
		// the new triangles
		tris := append([]byte(nil), d[4:4+52*n]...)
		// cliffs and slopes reaching up to the deck would block it: they are
		// laid onto the deck (as the old way did with everything under it)
		for k := 0; k < n; k++ {
			P, typ := t.c.tri(k)
			if !bridgeSqueeze[typ] {
				continue
			}
			high := false
			for u := 0.0; u <= g.L && !high; u += 0.25 {
				for v := -bridgeHalfW; v <= bridgeHalfW+1e-9; v += 0.3 {
					x, z := g.world(u, v)
					if y, in := triHeight(P, x, z); in && y > g.deckY(u)-1.0 {
						high = true
						break
					}
				}
			}
			if !high {
				continue
			}
			var Q [3]Vec
			for i, p := range P {
				u, v := g.local(p.X, p.Z)
				u = math.Min(math.Max(u, 0), g.L)
				v = math.Min(math.Max(v, -bridgeHalfW), bridgeHalfW)
				Q[i] = corner(u, v)
			}
			nv := Q[1].Sub(Q[0]).Cross(Q[2].Sub(Q[0]))
			if nv.Len() < 1e-6 {
				Q[0].Y, Q[1].Y, Q[2].Y = Q[0].Y-3, Q[1].Y-3, Q[2].Y-3 // a sliver: out of the way
				nv = Vec{0, 1, 0}
			}
			if nv.Y < 0 {
				Q[1], Q[2] = Q[2], Q[1]
				nv = Vec{-nv.X, -nv.Y, -nv.Z}
			}
			nv = nv.Norm()
			o := 52 * k
			for i, x := range []float64{Q[0].X, Q[0].Y, Q[0].Z, Q[1].X, Q[1].Y, Q[1].Z, Q[2].X, Q[2].Y, Q[2].Z, nv.X, nv.Y, nv.Z} {
				le.PutUint32(tris[o+4*i:], uint32(int32(math.Round(x*4096))))
			}
			le.PutUint16(tris[o+48:], 8)
			le.PutUint16(tris[o+50:], 0)
		}
		wall := func(tri uint32, side float64) []byte {
			b := make([]byte, 44)
			le.PutUint32(b, tri)
			x0, z0 := g.world(0, side*bridgeHalfW)
			x1, z1 := g.world(g.L, side*bridgeHalfW)
			nx, nz := -g.dz*(-side), g.dx*(-side) // towards the deck middle
			for i, x := range []float64{x0, g.hA, z0, x1 - x0, g.hB - g.hA, z1 - z0, nx, 0, nz} {
				le.PutUint32(b[8+4*i:], uint32(int32(math.Round(x*4096))))
			}
			return b
		}
		for j, Q := range t.new {
			nv := Q[1].Sub(Q[0]).Cross(Q[2].Sub(Q[0]))
			if nv.Y < 0 {
				Q[1], Q[2] = Q[2], Q[1]
				nv = Vec{-nv.X, -nv.Y, -nv.Z}
			}
			nv = nv.Norm()
			rec := make([]byte, 52)
			for i, x := range []float64{Q[0].X, Q[0].Y, Q[0].Z, Q[1].X, Q[1].Y, Q[1].Z, Q[2].X, Q[2].Y, Q[2].Z, nv.X, nv.Y, nv.Z} {
				le.PutUint32(rec[4*i:], uint32(int32(math.Round(x*4096))))
			}
			le.PutUint16(rec[48:], 8)
			tris = append(tris, rec...)
			id := uint32(n + j)
			t.idx.add(id, Q)
			recs = append(recs, wall(id, -1), wall(id, 1))
		}
		sort.SliceStable(recs, func(i, j int) bool { return le.Uint32(recs[i]) < le.Uint32(recs[j]) })
		var nd []byte
		var w [4]byte
		le.PutUint32(w[:], uint32(n+len(t.new)))
		nd = append(nd, w[:]...)
		nd = append(nd, tris...)
		nd = append(nd, d[4+52*n:e]...) // bounding box
		le.PutUint32(w[:], uint32(len(recs)))
		nd = append(nd, w[:]...)
		for _, r := range recs {
			nd = append(nd, r...)
		}
		nd = append(nd, t.idx.bytes()...)
		t.c.data = nd
		changed[t.c] = true
		total += len(t.new)
	}
	if total == 0 {
		return 0, errors.New("die Brücke liegt nicht auf der Weltkarte")
	}
	return total, nil
}
