package main

// Generating world map tiles: a sea tile as base (water surface and its
// animations), islands as terrain (terrain.go) textured from Dark Dawn's own
// tiles, collision in the world map format (bridge.go, wmindex.go).

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// wmTileFiles: the inner files of tile idx (decompressed).
func wmTileFiles(r *ROM, idx int) ([][]byte, error) {
	files := narcFiles(r.File(r.ByName["mapdata/wldmap/worldmap.narc"]))
	if idx < 0 || idx >= len(files) {
		return nil, errors.New("no such tile")
	}
	t := files[idx]
	if len(t) > 0 && t[0] == 0x40 {
		var err error
		if t, err = lz40Decode(t); err != nil {
			return nil, err
		}
	}
	var out [][]byte
	for _, m := range narcFiles(t) {
		if len(m) > 0 && m[0] == 0x40 {
			m, _ = lz40Decode(m)
		}
		out = append(out, append([]byte(nil), m...))
	}
	return out, nil
}

// wmTileModel: the model of tile idx, for editing in memory.
func wmTileModel(r *ROM, idx int) (*MapModel, error) {
	inner, err := wmTileFiles(r, idx)
	if err != nil {
		return nil, err
	}
	wmInit(r)
	for _, m := range inner {
		if len(m) > 4 && string(m[:4]) == "BMD0" {
			mm := &MapModel{rom: r, Folder: fmt.Sprintf("wm:%d", idx), fid: -1, file: m,
				pending: map[int][]byte{}, grow: map[int][]Vec{}, tileTex: wmTex}
			return mm, mm.decode()
		}
	}
	return nil, errors.New("tile has no model")
}

// loadModelSrc: a map's model, or "wm:N" for world map tile N.
func (a *App) loadModelSrc(name string) (*MapModel, error) {
	if strings.HasPrefix(name, "wm:") {
		idx, err := strconv.Atoi(name[3:])
		if err != nil {
			return nil, err
		}
		return wmTileModel(a.rom, idx)
	}
	return a.rom.LoadMapModel(name)
}

// WeltKachel: one tile of the world map built by the project. Felder are
// 24 rows of 24 cells (2 units each, row 0 = north, -z): '~' sea, ','
// shallows, '.' beach, 'g' grass, 'w' forest, 'b' rock; Hoehe the same grid
// of land heights 0-9 (missing: 1).
type WeltKachel struct {
	X      int      `json:"x"`
	Z      int      `json:"z"`
	Felder []string `json:"felder"`
	Hoehe  []string `json:"hoehe,omitempty"`
	// KampfLand, KampfMeer: encounter zones (encdata.bin / encdataSea.bin)
	// for the tile's land and sea; 0 = no battles
	KampfLand int `json:"kampfLand,omitempty"`
	KampfMeer int `json:"kampfMeer,omitempty"`
}

const (
	kachelN    = 24
	kachelCell = wmTileSize / kachelN
	wmSeaTile  = 138 // open sea (11, 6): base model, animations
)

// textures of generated tiles: a triangle of Dark Dawn's own tiles each
var wmGenTex = []terrTex{
	{"wm:44", 79},  // 0 sand (tuti01)
	{"wm:2", 151},  // 1 grass (jimen_grass)
	{"wm:2", 62},   // 2 forest (jukan_tink)
	{"wm:3", 91},   // 3 rock (yama01)
	{"wm:7", 11},   // 4 cliff (clif)
	{"wm:0", 10},   // 5 shallows (shoal01a), more see-through than in the game
	{"wm:37", 346}, // 6 surf (siranami)
}

func (k *WeltKachel) cell(i, j int) byte {
	if j < 0 || j >= len(k.Felder) || i < 0 || i >= len(k.Felder[j]) {
		return '~'
	}
	return k.Felder[j][i]
}

func (k *WeltKachel) level(i, j int) float64 {
	if j < 0 || j >= len(k.Hoehe) || i < 0 || i >= len(k.Hoehe[j]) {
		return 1
	}
	c := k.Hoehe[j][i]
	if c < '0' || c > '9' {
		return 1
	}
	return float64(c - '0')
}

func wmLand(c byte) bool { return c == '.' || c == 'g' || c == 'w' || c == 'b' }

// cellHeight: the height a cell's centre aims for.
func (k *WeltKachel) cellHeight(i, j int) float64 {
	switch c := k.cell(i, j); c {
	case '~':
		return -2
	case ',':
		return -0.6
	case '.':
		return 0.35
	case 'b':
		return 0.8 + k.level(i, j)*0.9 + 2.5
	default:
		return 0.8 + k.level(i, j)*0.9
	}
}

// localCell: the cell under tile coordinates (x, z).
func localCell(x, z float64) (int, int) {
	return int(math.Floor((x + 24) / kachelCell)), int(math.Floor((z + 24) / kachelCell))
}

// buildWMTile builds tile (k.X, k.Z) from the plan.
func (r *ROM) buildWMTile(k WeltKachel) error {
	if !wmTileOK(k.X, k.Z) {
		return fmt.Errorf("Kachel %d,%d liegt nicht im Raster", k.X, k.Z)
	}
	ox, oz := wmTileOrigin(k.X, k.Z)
	f, err := r.wmTileFile(k, ox, oz)
	if err != nil {
		return err
	}
	wfid := r.ByName["mapdata/wldmap/worldmap.narc"]
	raw := r.File(wfid)
	files := narcFiles(raw)
	ti := wmMember(k.X, k.Z)
	if ti >= len(files) {
		return fmt.Errorf("Kachel %d,%d liegt außerhalb der alten Karte, aber das Raster ist nicht erweitert", k.X, k.Z)
	}
	files[ti] = f
	r.SetFile(wfid, narcBuild(raw, files))
	return nil
}

// wmTileFile builds the archive file of a painted tile, its collision moved
// to (ox, oz).
func (r *ROM) wmTileFile(k WeltKachel, ox, oz float64) ([]byte, error) {
	if len(k.Felder) != kachelN {
		return nil, fmt.Errorf("Kachel %d,%d: %d Zeilen statt %d", k.X, k.Z, len(k.Felder), kachelN)
	}
	inner, err := wmTileFiles(r, wmSeaTile)
	if err != nil {
		return nil, err
	}
	m, err := wmTileModel(r, wmSeaTile)
	if err != nil {
		return nil, err
	}
	a := &App{rom: r, tileModel: m, tileCol: &ColFile{triSize: 52}}
	// heights at the vertices (cell corners): mean of the four cells around,
	// a land corner next to the sea stays at the beach
	Hc := func(i, j int) float64 { // height at the corner (i, j)
		sum, n := 0.0, 0.0
		land, sea := false, false
		for _, d := range [][2]int{{-1, -1}, {0, -1}, {-1, 0}, {0, 0}} {
			c := k.cell(i+d[0], j+d[1])
			if wmLand(c) {
				land = true
			} else {
				sea = true
			}
			sum += k.cellHeight(i+d[0], j+d[1])
			n++
		}
		h := sum / n
		if land && sea {
			h = math.Min(h, 0.15) // the coast line
		}
		return h
	}
	// between the corners the ground runs smoothly (no terraces), so slopes
	// stay walkable
	H := func(x, z float64) float64 {
		fx, fz := (x+24)/kachelCell, (z+24)/kachelCell
		i, j := int(math.Floor(fx)), int(math.Floor(fz))
		u, v := fx-float64(i), fz-float64(j)
		a := Hc(i, j)*(1-u) + Hc(i+1, j)*u
		b := Hc(i, j+1)*(1-u) + Hc(i+1, j+1)*u
		return a*(1-v) + b*v
	}
	// shallows (',') get the game's shoal decal: its material draws only
	// where the depth equals what is there already, so it has to lie
	// exactly on the sea surface (height 0), like in the game's own tiles
	shoal := 5
	var extra []extraTri
	for j := 0; j < kachelN; j++ {
		for i := 0; i < kachelN; i++ {
			if k.cell(i, j) != ',' {
				continue
			}
			x0, z0 := -24+float64(i)*kachelCell, -24+float64(j)*kachelCell
			x1, z1 := x0+kachelCell, z0+kachelCell
			A, B, C, D := Vec{x0, 0, z0}, Vec{x1, 0, z0}, Vec{x1, 0, z1}, Vec{x0, 0, z1}
			extra = append(extra, extraTri{V: [3]Vec{A, B, C}, Tex: shoal, Up: true}, extraTri{V: [3]Vec{A, C, D}, Tex: shoal, Up: true})
		}
	}
	spec := terrSpec{
		X0: -24, Z0: -24, X1: 24, Z1: 24, Step: 1,
		H:     H,
		Texs:  wmGenTex,
		Alpha: map[int]int{5: 10}, // shallows: more see-through than in the game
		Light: Vec{-0.45, 0.9, 0.55},
		Attr:  2,
		Extra: extra,
		Hole: func(x, z float64) bool {
			return H(x-0.5, z-0.5) < -0.25 && H(x+0.5, z-0.5) < -0.25 && H(x-0.5, z+0.5) < -0.25 && H(x+0.5, z+0.5) < -0.25
		},
		Tex: func(c, n Vec) int {
			if n.Y < 0.55 {
				return 4
			}
			i, j := localCell(c.X, c.Z)
			switch k.cell(i, j) {
			case 'g':
				return 1
			case 'w':
				return 2
			case 'b':
				return 3
			}
			return 0
		},
		Walk: func(c, n Vec) bool {
			if c.Y < 0.1 || n.Y < 0.8 {
				return false
			}
			i, j := localCell(c.X, c.Z)
			return k.cell(i, j) != 'b'
		},
	}
	if _, err := a.buildTerrain("", spec); err != nil {
		return nil, err
	}
	col, err := k.collision(a.tileCol)
	if err != nil {
		return nil, err
	}
	if col, err = moveWMCol(col, ox, oz); err != nil {
		return nil, err
	}
	for i, f := range inner {
		switch {
		case i == 0:
			inner[i] = col
		case len(f) > 4 && string(f[:4]) == "BMD0":
			inner[i] = m.file
		}
	}
	raw := r.File(r.ByName["mapdata/wldmap/worldmap.narc"])
	tmpl := narcFiles(raw)[wmSeaTile]
	if len(tmpl) > 0 && tmpl[0] == 0x40 {
		tmpl, _ = lz40Decode(tmpl)
	}
	return lz40Encode(narcBuild(tmpl, inner)), nil
}

// collision: walkable land from the terrain (type 2), the sea as type 7 at
// height 0; walls for walkers around the land and for the ship around the
// sea (not on the tile's border: the neighbours go on there). Tile
// coordinates; the caller moves it into the world.
func (k *WeltKachel) collision(land *ColFile) ([]byte, error) {
	type ctri struct {
		V   [3]Vec
		Typ uint16
	}
	var tris []ctri
	var walls, ship []ColEdge
	border := func(e ColEdge) bool {
		a, b := e.P, e.P.Add(e.D)
		on := func(v, w float64) bool { return math.Abs(v-w) < 0.01 }
		for _, w := range []float64{-24, 24} {
			if on(a.X, w) && on(b.X, w) || on(a.Z, w) && on(b.Z, w) {
				return true
			}
		}
		return false
	}
	for _, t := range land.Tris {
		tris = append(tris, ctri{t.V, 2})
	}
	for _, e := range land.Edges {
		if !border(e) {
			walls = append(walls, e)
		}
	}
	// sea: greedy rectangles of water cells
	sea := &ColFile{}
	used := make([][]bool, kachelN)
	for j := range used {
		used[j] = make([]bool, kachelN)
	}
	wet := func(i, j int) bool { c := k.cell(i, j); return c == '~' || c == ',' }
	for j := 0; j < kachelN; j++ {
		for i := 0; i < kachelN; i++ {
			if used[j][i] || !wet(i, j) {
				continue
			}
			w := 1
			for i+w < kachelN && !used[j][i+w] && wet(i+w, j) {
				w++
			}
			d := 1
			for j+d < kachelN {
				ok := true
				for ii := i; ii < i+w; ii++ {
					if used[j+d][ii] || !wet(ii, j+d) {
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
			x0, z0 := -24+float64(i)*kachelCell, -24+float64(j)*kachelCell
			x1, z1 := x0+float64(w)*kachelCell, z0+float64(d)*kachelCell
			for _, t := range [][3]Vec{{{x0, 0, z0}, {x1, 0, z1}, {x1, 0, z0}}, {{x0, 0, z0}, {x0, 0, z1}, {x1, 0, z1}}} {
				sea.Tris = append(sea.Tris, ColTri{V: t, N: Vec{0, 1, 0}})
			}
		}
	}
	// rim of the sea: between rectangles of different sizes the shared
	// edges do not match, so an edge is a wall only where no water lies
	// right across it
	seaAt := func(x, z float64) bool {
		if x <= -24 || x >= 24 || z <= -24 || z >= 24 {
			return true
		}
		i, j := localCell(x, z)
		return wet(i, j)
	}
	base := len(tris)
	for _, t := range sea.Tris {
		tris = append(tris, ctri{t.V, 7})
	}
	for _, e := range sea.OpenEdges(nil) {
		if border(e) {
			continue
		}
		m := e.P.Add(Vec{e.D.X * 0.5, 0, e.D.Z * 0.5})
		if seaAt(m.X+e.N.X*0.1, m.Z+e.N.Z*0.1) && seaAt(m.X-e.N.X*0.1, m.Z-e.N.Z*0.1) {
			continue
		}
		e.Tri += base
		ship = append(ship, e)
	}
	if len(tris) == 0 {
		return nil, errors.New("leere Kachel")
	}
	// file
	var b []byte
	u32 := func(v uint32) { b = le.AppendUint32(b, v) }
	f32 := func(v float64) { u32(uint32(int32(math.Round(v * 4096)))) }
	vec := func(v Vec) { f32(v.X); f32(v.Y); f32(v.Z) }
	u32(uint32(len(tris)))
	minY, maxY := math.Inf(1), math.Inf(-1)
	for _, t := range tris {
		for _, v := range t.V {
			vec(v)
			minY, maxY = math.Min(minY, v.Y), math.Max(maxY, v.Y)
		}
		vec(triNormal(t.V))
		b = le.AppendUint16(b, t.Typ)
		b = le.AppendUint16(b, 0)
	}
	vec(Vec{-24, minY, -24})
	vec(Vec{24, maxY, 24})
	edges := func(es []ColEdge) {
		sort.SliceStable(es, func(i, j int) bool { return es[i].Tri < es[j].Tri })
		u32(uint32(len(es)))
		for _, e := range es {
			u32(uint32(e.Tri))
			u32(uint32(e.Edge))
			vec(e.P)
			vec(e.D)
			vec(e.N)
		}
	}
	edges(walls)
	// index: a tree of halves down to cells of 6 x 6
	var split func(mn, mx Vec, depth int) *wmNode
	split = func(mn, mx Vec, depth int) *wmNode {
		n := &wmNode{min: mn, max: mx}
		if mx.X-mn.X <= 6.01 && mx.Z-mn.Z <= 6.01 {
			return n
		}
		if depth%2 == 0 {
			mid := (mn.X + mx.X) / 2
			n.kids = [2]*wmNode{split(mn, Vec{mid, mx.Y, mx.Z}, depth+1), split(Vec{mid, mn.Y, mn.Z}, mx, depth+1)}
		} else {
			mid := (mn.Z + mx.Z) / 2
			n.kids = [2]*wmNode{split(mn, Vec{mx.X, mx.Y, mid}, depth+1), split(Vec{mn.X, mn.Y, mid}, mx, depth+1)}
		}
		return n
	}
	x := &wmIndex{head: make([]byte, 8), root: split(Vec{-24, minY, -24}, Vec{24, maxY, 24}, 0)}
	for id, t := range tris {
		x.add(uint32(id), t.V)
	}
	x.recount(x.root)
	var tail []byte
	{
		save := b
		b = nil
		edges(ship)
		tail, b = b, save
	}
	x.tail = tail
	b = append(b, x.bytes()...)
	return b, nil
}
