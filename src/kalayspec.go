package main

// Kalay, main map (town and harbour). Layout after the GBA town, larger and
// with a harbour quarter:
// palace gate north, market with the fountain in the middle, Nordtor in the
// north-east (road to the new bridge), Unterstadt east, Friedhof west,
// harbour south (sea south and west, as on the world map), Südtor south-east.
// Coordinates: x east, z south, y up; city ground y = 0.

import (
	"errors"
	"math"
	"os"
	"strconv"
)

type kalayLayout struct{}

// kalayPiece: a rectangle of an original DD map set down in Kalay (centre of
// the source rectangle goes to At, floor at the source centre goes to Y).
type kalayPiece struct {
	Src            string
	X0, Z0, X1, Z1 float64
	At             Vec
	Rot            int
}

func (p kalayPiece) rect() (x0, z0, x1, z1 float64) {
	w, d := (p.X1-p.X0)/2, (p.Z1-p.Z0)/2
	if p.Rot%2 != 0 {
		w, d = d, w
	}
	return p.At.X - w, p.At.Z - d, p.At.X + w, p.At.Z + d
}

func kalayPieces() []kalayPiece {
	return []kalayPiece{
		// market: plaza with the centre basin, stalls and the domed houses
		// (west houses = Gelehrtengasse); Harapa town, original heights
		{"hrpr_town_1a", -21, -12, 14, 13, Vec{0, 1, -4}, 0},
		// harbour: quay, stairs, piers and boats of Port Ragol; quay at y 0
		{"urgo_town", -18, -5.2, 8, 11, Vec{-4, -3, 20.4}, 0},
		// north-east: inn and shops block with the tall house
		{"hrpr_town_1a", 15, -14, 28, -2, Vec{23, 1, -19}, 0},
		// Hammet's palace gate (big domed hall) on the north wall
		{"hrpr_town_2a", -7, -21, 7, -12, Vec{0, 0, -24}, 0},
		// Gelehrtengasse (west): Kraden's study, Jenna's and Ivan's houses
		{"hrpr_town_2a", -9, -9, 1, 1, Vec{-23, 0, -20}, 0},
		{"hrpr_town_2a", -9, -1, 1, 9, Vec{-23, 0, -9}, 0},
		{"hrpr_town_2a", -9, -9, 1, 1, Vec{-11, 0, -23}, 1},
		// Unterstadt (east)
		{"hrpr_town_2a", 1, 3, 11, 13, Vec{22, 0, 1}, 0},
		{"hrpr_town_2a", -9, -1, 1, 9, Vec{22, 0, 11}, 2},
		{"hrpr_town_2a", 1, 3, 11, 13, Vec{11, 0, -23}, 3},
	}
}

// city interior (inside the wall)
func (kalayLayout) inner(x, z float64) float64 { return sdRoundBox(x, z, 0, -4, 29, 24, 7) }

// gate openings in the wall
func (kalayLayout) gate(x, z float64) bool {
	for _, g := range [][4]float64{
		{29.5, -6, 2.8, 2.6}, // Nordtor (east wall, north part: road to the bridge)
		{22, 18, 3.0, 3.0},   // Südtor (south-east)
	} {
		if math.Abs(x-g[0]) < g[2] && math.Abs(z-g[1]) < g[3] {
			return true
		}
	}
	return false
}

// pieceCover marks the 1-unit cells fully covered by a pasted piece's
// geometry (seen from above); only those become holes in the terrain, so the
// terrain fills right up to the piece's ragged border.
type pieceCover struct {
	x0, z0 float64
	n      int
	full   []bool
	near   []bool // cell touched by a piece at all
}

func (c *pieceCover) idx(x, z float64) int {
	i, j := int(math.Floor(x-c.x0)), int(math.Floor(z-c.z0))
	if i < 0 || j < 0 || i >= c.n || j >= c.n {
		return -1
	}
	return j*c.n + i
}

func (a *App) kalayCover(ext float64) (*pieceCover, error) {
	c := &pieceCover{x0: -ext - 1, z0: -ext - 1, n: int(2*ext) + 3}
	c.full = make([]bool, c.n*c.n)
	c.near = make([]bool, c.n*c.n)
	hits := make([]int, c.n*c.n*5)
	for _, p := range kalayPieces() {
		sel := pieceSel{p.X0, p.Z0, p.X1, p.Z1}
		sel.norm()
		src, err := a.rom.LoadMapModel(p.Src)
		if err != nil {
			return nil, err
		}
		info, err := a.pieceInfo(p.Src, sel)
		if err != nil {
			return nil, err
		}
		pos, _ := pieceXF(sel, p.Rot, p.At.X, p.At.Y-info.FloorY, p.At.Z)
		for _, ti := range src.pieceTris(sel) {
			w := triWorld(src.Tris[ti])
			var q [3]Vec
			for k := range w {
				q[k] = pos(w[k])
			}
			mnx, mxx := math.Min(q[0].X, math.Min(q[1].X, q[2].X)), math.Max(q[0].X, math.Max(q[1].X, q[2].X))
			mnz, mxz := math.Min(q[0].Z, math.Min(q[1].Z, q[2].Z)), math.Max(q[0].Z, math.Max(q[1].Z, q[2].Z))
			for z := math.Floor(mnz); z <= mxz; z++ {
				for x := math.Floor(mnx); x <= mxx; x++ {
					id := c.idx(x+0.5, z+0.5)
					if id < 0 {
						continue
					}
					for s, o := range [][2]float64{{0.05, 0.05}, {0.95, 0.05}, {0.05, 0.95}, {0.95, 0.95}, {0.5, 0.5}} {
						if pointInTri2(x+o[0], z+o[1], q) {
							hits[id*5+s] = 1
							c.near[id] = true
						}
					}
				}
			}
		}
	}
	for id := range c.full {
		c.full[id] = hits[id*5] == 1 && hits[id*5+1] == 1 && hits[id*5+2] == 1 && hits[id*5+3] == 1 && hits[id*5+4] == 1
	}
	return c, nil
}

func (k kalayLayout) inPiece(x, z float64, pad float64) bool {
	for _, p := range kalayPieces() {
		x0, z0, x1, z1 := p.rect()
		if x > x0-pad && x < x1+pad && z > z0-pad && z < z1+pad {
			return true
		}
	}
	return false
}

func (k kalayLayout) height(x, z float64) float64 {
	d := k.inner(x, z)
	// sea: south and west
	sea := math.Max(z-27, -x-36)
	// harbour basin: the sea reaches in up to the quay
	if x > -17.5 && x < 9.5 && z > 14 {
		return -6.25
	}
	if k.inPiece(x, z, 0) {
		return 0
	}
	if d < 0 {
		return 0
	}
	if d < 1.4 && !k.gate(x, z) {
		return 2.5 // wall
	}
	// outside: low dunes falling to the sea
	h := 0.0 // flat sand outside, level with the gates (entrances need floor at y 0)
	if sea > -6 {
		t := sstep(-6, 1, sea)
		h = h*(1-t) - 6.25*t
	}
	return h
}

func kalaySpec(r *ROM, cov *pieceCover) terrSpec {
	k := kalayLayout{}
	const (
		tSand = iota
		tGround
		tPave
		tWall
		tWallTop
		tSea
		tBank
	)
	attr := uint32(0)
	if c, err := r.LoadCol("hrpr_town_1a"); err == nil {
		cnt := map[uint32]int{}
		for _, t := range c.Tris {
			if t.N.Y > 0.9 {
				cnt[t.Attr]++
			}
		}
		for a, v := range cnt {
			if v > cnt[attr] {
				attr = a
			}
		}
	}
	road := func(x, z float64) bool {
		// Nordtor -> market, market -> Südtor, west lane
		return distSeg(x, z, 30, -6, 17, -6) < 1.6 ||
			distSeg(x, z, 14, 6, 22, 18) < 1.6 ||
			distSeg(x, z, -18, -14, -18, 10) < 1.3
	}
	texs := []terrTex{
		{"hrpr_town_1a", 5122}, // hrp_jimen02 sand
		{"hrpr_town_1a", 255},  // hrp_jimen01 town ground
		{"hrpr_town_1a", 4361}, // hrp_renga02 paving
		{"hrpr_town_1a", 5735}, // hrp_gwall01 wall face
		{"hrpr_town_1a", 216},  // hrp_renga01 wall top
		{"urgo_town", 114},     // umisoko sea
		{"hrpr_town_1a", 6126}, // hrp_dansa01 bank
	}
	if os.Getenv("KTINK") != "" {
		texs[0], texs[1], texs[2] = terrTex{"tink", 399}, terrTex{"tink", 399}, terrTex{"tink", 1482}
	}
	return terrSpec{
		X0: -kalayExt(), Z0: -kalayExt(), X1: kalayExt(), Z1: kalayExt(), Step: 1,
		H: func(x, z float64) float64 {
			h := k.height(x, z)
			// grid points on a piece's border sit a hair lower: no flicker
			// where the terrain runs under the piece's edge
			for _, o := range [][2]float64{{-0.5, -0.5}, {0.5, -0.5}, {-0.5, 0.5}, {0.5, 0.5}} {
				if id := cov.idx(x+o[0], z+o[1]); id >= 0 && cov.near[id] {
					return h - 0.0625
				}
			}
			return h
		},
		Hole: func(x, z float64) bool {
			id := cov.idx(x, z)
			return id >= 0 && cov.full[id]
		},
		Jitter: 0.2,
		Attr:   attr,
		Light:  Vec{-0.45, 0.9, 0.55},
		Texs:   texs,
		Tex: func(c, n Vec) int {
			switch {
			case c.Y < -5.5:
				return tSea
			case n.Y < 0.7 && k.inner(c.X, c.Z) < 2:
				return tWall
			case n.Y < 0.7:
				return tBank
			case c.Y > 2.2:
				return tWallTop
			case k.inner(c.X, c.Z) < 0 && road(c.X, c.Z):
				return tPave
			case k.inner(c.X, c.Z) < 0 || k.gate(c.X, c.Z):
				return tGround
			}
			return tSand
		},
		Walk: func(c, n Vec) bool { return n.Y > 0.8 && c.Y > -1 && c.Y < 2 },
		Tint: func(p Vec, sh float64) [3]float64 {
			if p.Y < -5 {
				return [3]float64{sh * 0.42, sh * 0.5, sh * 0.85}
			}
			return [3]float64{sh, sh, sh}
		},
	}
}

func distSeg(x, z, ax, az, bx, bz float64) float64 {
	dx, dz := bx-ax, bz-az
	t := ((x-ax)*dx + (z-az)*dz) / (dx*dx + dz*dz)
	t = math.Max(0, math.Min(1, t))
	return math.Hypot(x-ax-t*dx, z-az-t*dz)
}

// setWorldArrival sets where the player appears on the world map for an
// arrival id (offset from the place model of the row's zone).
func setWorldArrival(r *ROM, id int, dx, dz float64) error {
	ofid := r.OvlFid[3]
	ov, err := lz40Decode(r.File(ofid))
	if err != nil {
		return err
	}
	tab := int(le.Uint32(ov[0x29a4:])) - int(ML.FieldBase)
	for p := tab; p+12 <= len(ov); p += 12 {
		i := int16(le.Uint16(ov[p:]))
		if i == -1 {
			break
		}
		if int(i) == id {
			fxw(ov[p+4:], dx)
			fxw(ov[p+8:], dz)
			r.SetFile(ofid, lz40Encode(ov))
			return nil
		}
	}
	return errors.New("arrival id not found")
}

func kalayPosScale() float64 {
	if v := os.Getenv("KSCALE"); v != "" {
		f, _ := strconv.ParseFloat(v, 64)
		return f
	}
	return 4
}

func kalayExt() float64 {
	if v := os.Getenv("KEXT"); v != "" {
		f, _ := strconv.ParseFloat(v, 64)
		return f
	}
	return 31
}
