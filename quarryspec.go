package main

import (
	"errors"
	"math"
	"os"
)

func sstep(a, b, x float64) float64 {
	t := math.Max(0, math.Min(1, (x-a)/(b-a)))
	return t * t * (3 - 2*t)
}

func sdCapsule(x, z, ax, az, bx, bz, r float64) float64 {
	px, pz, bax, baz := x-ax, z-az, bx-ax, bz-az
	h := math.Max(0, math.Min(1, (px*bax+pz*baz)/(bax*bax+baz*baz)))
	return math.Hypot(px-bax*h, pz-baz*h) - r
}

func sdRoundBox(x, z, cx, cz, hx, hz, r float64) float64 {
	qx, qz := math.Abs(x-cx)-hx+r, math.Abs(z-cz)-hz+r
	return math.Hypot(math.Max(qx, 0), math.Max(qz, 0)) + math.Min(math.Max(qx, qz), 0) - r
}

// The collapsed quarry behind Tüftlers Laden (Silver Dusk 1.4): entry from
// the shop in the east, the terraced quarry basin with the rubble pit, the
// neck full of rubble and the crack west through the Goma rock towards
// Kalay's valley, a ledge above a ravine.
type quarryLayout struct{}

func (quarryLayout) walkD(x, z float64) float64 {
	d := sdCapsule(x, z, 33, 5.5, 19, 5.5, 2.0)
	d = math.Min(d, sdRoundBox(x, z, 11, 4.2, 8.5, 5.2, 3))
	d = math.Min(d, sdCapsule(x, z, 4, 5.8, -8, 6.4, 2.3))
	d = math.Min(d, sdCapsule(x, z, -8, 6.4, -33, 6.6, 1.6))
	return d
}

// pitD: the rubble cut south of the walkway (the camera looks from the south,
// so it opens that way): a hall under the vine wall, a corridor one square
// wide and the niche at its end where the Schlickzahn lies.
func (quarryLayout) pitD(x, z float64) float64 {
	d := sdRoundBox(x, z, 8.5, 8.4, 2.1, 2.5, 0.8)
	d = math.Min(d, sdRoundBox(x, z, 8.5, 12.5, 0.6, 2.2, 0))
	return math.Min(d, sdRoundBox(x, z, 8.5, 15.3, 1.6, 1.0, 0.5))
}

// goma: 0 in the quarry, 1 in the Goma crack
func (quarryLayout) goma(x, z float64) float64 {
	return 1 - sstep(-10, -6, x+(fbm(x*0.12+2, z*0.12)-0.5)*9)
}

func (q quarryLayout) height(x, z float64) float64 {
	n := fbm(x*0.22+40, z*0.22)
	d := q.walkD(x, z) + (n-0.5)*1.4*(1-0.6*q.goma(x, z))
	g := q.goma(x, z)
	zc := 5.5
	if x < 4 {
		zc = 6.4
	}
	var h float64
	if d <= 0 {
		h = 0
	} else if z < zc+(fbm(x*0.4, 3)-0.5)*2 {
		// north: quarry benches, Goma cliff in the west
		t := d/3.0 + 0.55
		k := math.Floor(t)
		bench := 2.8 * (k + sstep(0.6, 1.0, t-k))
		bench = math.Min(bench, 14) + (fbm(x*0.5, z*0.5)-0.5)*0.6*sstep(1, 2, d)
		cliff := math.Min(16, 5.5*d) + (fbm(x*0.35+9, z*0.35)-0.5)*3*sstep(0.5, 2, d)
		h = bench*(1-g) + cliff*g
	} else {
		// south: low quarry rim, ravine below the ledge in the west
		rim := 2.2*sstep(0.1, 1.3, d) + (fbm(x*0.4, z*0.4+7)-0.5)*0.8*sstep(1, 3, d)
		rav := -10*sstep(0.15, 1.6, d) + 7*sstep(6, 11, d) + (fbm(x*0.3+5, z*0.3)-0.5)*2.5*sstep(1, 3, d)
		h = rim*(1-g) + rav*g
	}
	if p := q.pitD(x, z); p < 0.6 {
		h = math.Min(h, -4*(1-sstep(-0.1, 0.4, p)))
	}
	return h
}

func quarrySpec(r *ROM) terrSpec {
	q := quarryLayout{}
	const (
		tGround = iota // tink ground
		tRoad          // tink road
		tCliff         // tink cliff
		tGomaCliff
		tGomaTop
		tGomaRoad
		tRubble
	)
	attr := uint32(0)
	if c, err := r.LoadCol("tink"); err == nil {
		cnt := map[uint32]int{}
		for _, t := range c.Tris {
			if t.N.Y > 0.9 {
				cnt[t.Attr]++
			}
		}
		for k, v := range cnt {
			if v > cnt[attr] {
				attr = k
			}
		}
	}
	return terrSpec{
		PreciseCol: true,
		Warp: func(x, z float64, p Vec) Vec {
			// rubble cut: pull the foot of each wall under its edge
			if q.pitD(x, z) > 0 {
				return p
			}
			h := q.height(x, z)
			nx, nz, moved := x, z, false
			for _, d := range [][2]float64{{0, -1}} { // walls facing the camera
				if q.height(x+d[0], z+d[1])-h > 3 {
					nx, nz, moved = nx+d[0]*0.9, nz+d[1]*0.9, true
				}
			}
			if moved {
				p.X, p.Z = nx, nz
			}
			return p
		},
		X0: -31, Z0: -17, X1: 31, Z1: 19, Step: 1,
		H:      q.height,
		Jitter: 0.45,
		Attr:   attr,
		Light:  Vec{-0.45, 0.9, 0.55},
		Texs: []terrTex{
			{"tink", 399}, {"tink", 1482}, {"tink", 404},
			{"goma_gake_1", 0}, {"goma_gake_1", 542}, {"goma_gake_1", 1706},
			{"rock_mt_1", 757},
		},
		Tex: func(c, n Vec) int {
			g := q.goma(c.X, c.Z) > 0.5
			gf := c.X+(fbm(c.X*0.2+7, c.Z*0.2)-0.5)*6 < -15
			if n.Y < 0.72 {
				if g {
					return tGomaCliff
				}
				return tCliff
			}
			if c.Y < -1.5 && c.Y > -4.5 && q.pitD(c.X, c.Z) < 1 {
				return tRubble
			}
			onWalk := q.walkD(c.X, c.Z) < -0.2 && math.Abs(c.Y) < 0.3
			if gf || (g && c.Y > 1.5) {
				return tGomaTop
			}
			_ = onWalk
			return tGround
		},
		Walk: func(c, n Vec) bool {
			return n.Y > 0.82 && c.Y < 0.45 && c.Y > -4.6
		},
		Tint: func(p Vec, sh float64) [3]float64 {
			k := sh * (0.8 + 0.26*fbm(p.X*0.33+11, p.Z*0.33))
			if p.Y < -1 {
				k *= math.Max(0.35, 1+p.Y/16)
			}
			// warmer towards the Goma rock in the west
			w := 1 - sstep(-16, 0, p.X+(fbm(p.X*0.12+2, p.Z*0.12)-0.5)*6)
			return [3]float64{k, k * (1 - 0.13*w), k * (1 - 0.3*w) * (1 + 0.08*sstep(-2, -10, p.Y))}
		},
	}
}

func quarryProps() []propSpec {
	wood := []string{"jimen_wood", "saku", "bridge", "kui_pl"}
	barrel := func(x, z, rot float64) propSpec {
		return propSpec{Src: "tink", Sel: pieceSel{4, 0, 5, 1.1}, Texs: []string{"taru"},
			Anchor: Vec{4.5, 0.2, 0.55}, At: Vec{x, 0.2, z}, RotDeg: rot, Block: 0.45}
	}
	return []propSpec{
		// Tüftler's boardwalk into his quarry
		{Src: "tink", Sel: pieceSel{-7, 3, 0, 6}, Texs: wood, Anchor: Vec{-3.5, 0, 4.4}, At: Vec{23.5, 0.03, 4.4}},
		barrel(20.6, 3.0, 0),
		barrel(21.5, 2.5, 35),
		barrel(14.5, 0.2, 10),
	}
}

type qObj struct {
	Name    string
	X, Y, Z float64
	Rot     float64
	Scale   float64 // 0 = 1
}

// setObjects brings the object types into the map and replaces the object
// list with objs (numbered from 0 in this order).
func (a *App) setObjects(folder string, objs []qObj) error {
	f, fid, err := a.instFor(folder)
	if err != nil {
		return err
	}
	// take each object from a map where it works the way we use it
	a.objectSource("")
	for n, m := range map[string]string{"rock_move": "goma_gake_3", "tuta_grow_4up": "tink", "tuta_grow_4down": "tnfn_town_3"} {
		a.objSrc[n] = m
	}
	kindOf := map[string]int{}
	for i, k := range f.Kinds {
		kindOf[k.Name] = i
	}
	for _, o := range objs {
		if _, ok := kindOf[o.Name]; ok {
			continue
		}
		if _, err := a.importObject(folder, o.Name); err != nil {
			return err
		}
		g, err := a.kindGap(folder, o.Name)
		if err != nil {
			return err
		}
		kindOf[o.Name] = len(f.Kinds)
		f.Kinds = append(f.Kinds, InstKind{Type: 0, Name: o.Name, Gap: g})
	}
	tmpl := make([]byte, 0x4c)
	for i := 0x44; i < 0x4c; i++ {
		tmpl[i] = 0xFF
	}
	f.Recs = nil
	for i, o := range objs {
		sc := o.Scale
		if sc == 0 {
			sc = 1
		}
		f.Recs = append(f.Recs, InstRec{Kind: kindOf[o.Name], Index: int32(i), Flag: 1,
			X: o.X, Y: o.Y, Z: o.Z, SX: sc, SY: sc, SZ: sc, RotY: o.Rot, Raw: tmpl})
	}
	// the inst header says which animation files the map has
	// (.nsbca .nsbma .nsbta .nsbtp .nsbva; 0xFF: none)
	for k, ext := range []string{".nsbca", ".nsbma", ".nsbta", ".nsbtp", ".nsbva"} {
		if f.Header[k] != 0xFF {
			continue
		}
		_, d, _, ok := a.rom.loadPlain("mapdata/flmap/" + folder + "/" + folder + ext)
		if !ok {
			continue
		}
		if nf, err := parseNFile(d); err == nil && len(nf.Blocks) > 0 {
			if b, err := parseNBlock(nf.Blocks[0], 0); err == nil && len(b.Dict.Names) > 0 {
				f.Header[k] = 0
			}
		}
	}
	a.rom.SetFile(fid, lz40Encode(f.Build()))
	return nil
}

// The rubble cut puzzle (Silver Dusk 1.4, first part):
//  1. A block fell onto the rim right where the vine roots (Move it aside).
//  2. Growth: the vine grows down the cut wall.
//  3. Down in the cut the old quarry rails: block A stands in the corridor to
//     the niche; it can only leave the corridor northwards onto the cross rail,
//     and there B and C stand on either side. Move B or C out along the rail
//     first, then A sideways: the corridor is free. Pushing A south only parks
//     it on the niche. Climbing up and coming back resets the blocks.
func quarryObjects() []qObj {
	return []qObj{
		{Name: "rock_move", X: 8.5, Y: 0, Z: 4.5},                        // 40 on the rim
		{Name: "rock_move", X: 8.5, Y: -4, Z: 12.5},                      // 41 A, corridor
		{Name: "rock_move", X: 7.5, Y: -4, Z: 10.5},                      // 42 B
		{Name: "rock_move", X: 9.5, Y: -4, Z: 10.5},                      // 43 C
		{Name: "tuta_grow_4down", X: 8.5, Y: 0, Z: quarryVineWall + 0.1}, // 44
	}
}

// quarryRails: the cells the blocks may stand on (Move cells, attr 0x201 id 0x1e000014).
func quarryRails() [][3]float64 {
	var c [][3]float64
	for x := 6.5; x <= 10.5; x++ { // rim
		c = append(c, [3]float64{x, 0, 4.5})
	}
	for x := 6.5; x <= 10.5; x++ { // cross rail in the cut
		c = append(c, [3]float64{x, -4, 10.5})
	}
	for z := 11.5; z <= 15.5; z++ { // corridor rail into the niche
		c = append(c, [3]float64{8.5, -4, z})
	}
	return c
}

// quarryMoveCells turns rail positions into the cell rows the original
// goma_gake_3 uses for its pillar (attr 0x201, id 0x1e000014). Without them the
// game shows the target dot but never lets a pillar be grabbed; a pillar's own
// cell must be marked, and it can only be moved onto marked cells.
func quarryMoveCells(rails [][3]float64) []areaCell {
	var cs []areaCell
	for _, r := range rails {
		cs = append(cs, areaCell{r[0], r[1], r[2], 0x201, 0x1e000014})
	}
	return cs
}

const (
	quarryVineWall = 5.0   // z of the cut's north wall (vertical after Warp) where the vine climbs
	quarryVineFlag = 0x831 // set when Growth makes the vine grow
)

// quarryCells: Move tracks for the pillars and the vine's climbing cells.
func vineCellFlag() uint32 {
	if os.Getenv("QVINEFREE") != "" {
		return 0
	}
	return quarryVineFlag
}

func quarryCells() []areaCell {
	return append(quarryMoveCells(quarryRails()), vineCells(8.5, -4, 0, quarryVineWall, 0.5, 0.5, vineCellFlag())...)
}

func quarryEvents() []areaEvent {
	var ev []areaEvent
	for id := uint16(40); id <= 43; id++ {
		ev = append(ev, psyRow(1, id, 0, 0), areaEvent{Type: 5, ID: id, Facing: -1, Action: 2})
	}
	return append(ev, psyRow(3, 44, quarryVineFlag, growCb(quarryVineFlag)))
}

// lockWorldEntrance makes a world-map place lead back onto the world map
// next to itself (warp 3,zone): nothing to enter yet.
func lockWorldEntrance(r *ROM, zone int) error { return setWorldEntrance(r, zone, 3, zone) }

// setWorldEntrance points a world-map place (zone) at area/entrance.
func setWorldEntrance(r *ROM, zone, area, ent int) error {
	ofid := r.OvlFid[3]
	ov, err := lz40Decode(r.File(ofid))
	if err != nil {
		return err
	}
	tab := int(le.Uint32(ov[0x38e4:])) - int(ML.FieldBase)
	if tab < 0 || tab >= len(ov) {
		return errors.New("world entrance table not found")
	}
	found := false
	for i := 0; tab+i*20+20 <= len(ov); i++ {
		e := ov[tab+i*20:]
		z := int16(le.Uint16(e))
		if z == -1 {
			break
		}
		if int(z) == zone {
			le.PutUint16(e[16:], uint16(area))
			le.PutUint16(e[18:], uint16(ent))
			found = true
		}
	}
	if !found {
		return errors.New("zone not in world entrance table")
	}
	r.SetFile(ofid, lz40Encode(ov))
	return nil
}
