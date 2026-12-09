package main

// A wider world map grid: wmExtra more columns of tiles on each side of the
// 16 x 12 grid, so new tiles can lie west of the old map (and east).
//
// The game (overlay 0) keeps the grid size in its world map manager (width
// 16, height 12, set once), but also has the old grid built in:
//   - the tile origin: centre of tile 0 at x -360 (sub ip, r5, #0x168000),
//     and tile (6, 8) is set apart by its column;
//   - the tile under a position: x/48*12 + z/48 + 0x66 (102 = 8*12 + 6);
//   - the neighbour walk stops at tile 192 (cmp sb, #0xc0);
//   - the loaders: archive member = x*12 + z, with seven middle tiles
//     swapped for 192..198 while flag 0x8c0 is set (cmp x, #5..8);
//   - overlay 3 keeps the camera in the box x -360..360 (the outer columns'
//     centres), y -40..40, z -288..288.
// The grid grows the same on both sides (the index keeps the map's centre at
// the origin). The loaders call a routine in overlay 3 that turns the new
// column back into the old one (so the swaps still match) and gives the new
// columns members behind all of the archive's files. Each new tile starts
// as open sea (one shared tile, the edge of the world).

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// The most the builder lets a project use: 16 new columns in the west, 12
// new rows in the south.
const (
	wmWestMax  = 16
	wmSouthMax = 12
	wmEast     = 0 // new columns east of the old map
)

// The grid a build uses: only as many new columns and rows as the project's
// tiles need. The game keeps a record of 180 bytes for every tile of the
// grid in its heap, next to the tiles it has loaded; with the full grid
// (768 tiles) the heap ran out on the world map, loading a tile failed and
// its data was written to address 0 (the start of the fast code memory),
// so the game froze.
var (
	wmWest  = wmWestMax
	wmSouth = wmSouthMax
	wmRows  = wmGridZ + wmSouth
	wmWidth = wmGridX + wmWest + wmEast
)

func setWMGrid(west, south int) {
	wmWest, wmSouth = west, south
	wmRows = wmGridZ + wmSouth
	wmWidth = wmGridX + wmWest + wmEast
}

// sizeWMGrid sets the grid to what the project's tiles need and returns a
// function that sets it back to the most.
func (pr *Projekt) sizeWMGrid() func() {
	west, south := 0, 0
	for _, k := range pr.Welt.Kacheln {
		if !wmTileOK(k.X, k.Z) {
			continue
		}
		if -k.X > west {
			west = -k.X
		}
		if k.Z-wmGridZ+1 > south {
			south = k.Z - wmGridZ + 1
		}
	}
	// the game compares tile numbers with the number of tiles in single
	// instructions, so that number has to fit one (8 bits, rotated): grow
	// the grid a little until it does (more open sea at the edge)
	for w := west; w <= wmWestMax; w++ {
		for s := south; s <= wmSouthMax; s++ {
			if _, ok := armImm(uint32((wmGridX + w + wmEast) * (wmGridZ + s))); ok {
				setWMGrid(w, s)
				return func() { setWMGrid(wmWestMax, wmSouthMax) }
			}
		}
	}
	setWMGrid(wmWestMax, wmSouthMax)
	return func() {}
}

// wmColumnOK: the columns of the grid in old numbering, -wmWest .. 16+wmEast-1.
func wmColumnOK(x int) bool { return x >= -wmWest && x < wmGridX+wmEast }

// wmTileOK: is (x, z) on the grown grid (rows 0 .. 12+wmSouth-1)?
func wmTileOK(x, z int) bool { return wmColumnOK(x) && z >= 0 && z < wmRows }

// wmNewTile: is (x, z) a tile the grown grid adds?
func wmNewTile(x, z int) bool { return x < 0 || x >= wmGridX || z >= wmGridZ }

// wmBaseMembers: members of worldmap.narc before the grid grew: 192 tiles,
// 7 alternative tiles, worldInst.bin, worldobject.narc, worldtex.narc. The
// game finds the last three counting from the end, so the new columns go
// in front of them, from wmNewFirst on.
const (
	wmBaseMembers = 202
	wmNewFirst    = wmGridX*wmGridZ + 7
)

// wmMember: the archive member of tile (x, z), x in old numbering. The new
// members: the west columns and the east columns (all rows each), then the
// south rows under the old columns.
func wmMember(x, z int) int {
	switch {
	case x < 0:
		return wmNewFirst + (x+wmWest)*wmRows + z
	case x >= wmGridX:
		return wmNewFirst + (wmWest+x-wmGridX)*wmRows + z
	case z >= wmGridZ:
		return wmNewFirst + (wmWest+wmEast)*wmRows + x*wmSouth + z - wmGridZ
	}
	return x*wmGridZ + z
}

// wmNewTiles: the tiles the grown grid adds, in member order.
func wmNewTiles() (t [][2]int) {
	for x := -wmWest; x < wmGridX+wmEast; x++ {
		if x >= 0 && x < wmGridX {
			continue
		}
		for z := 0; z < wmRows; z++ {
			t = append(t, [2]int{x, z})
		}
	}
	for x := 0; x < wmGridX; x++ {
		for z := wmGridZ; z < wmRows; z++ {
			t = append(t, [2]int{x, z})
		}
	}
	return
}

// needWideGrid: does the project put tiles outside the old grid?
func (pr *Projekt) needWideGrid() bool {
	for _, k := range pr.Welt.Kacheln {
		if wmNewTile(k.X, k.Z) && wmTileOK(k.X, k.Z) {
			return true
		}
	}
	return false
}

// widenWMArchive appends the new columns to worldmap.narc (open sea).
func (r *ROM) widenWMArchive() error {
	wfid := r.ByName["mapdata/wldmap/worldmap.narc"]
	raw := r.File(wfid)
	names, files := narcNames(raw), narcFiles(raw)
	if len(files) != wmBaseMembers || len(names) != len(files) {
		return fmt.Errorf("worldmap.narc hat %d Dateien statt %d", len(files), wmBaseMembers)
	}
	// the new tiles all share one tile of open sea; its collision lies far
	// outside the world, so they are the world's edge (the ship stops there)
	var sea WeltKachel
	for j := 0; j < kachelN; j++ {
		sea.Felder = append(sea.Felder, strings.Repeat("~", kachelN))
	}
	filler, err := r.wmTileFile(sea, -20000, -20000)
	if err != nil {
		return err
	}
	var nn []string
	var ff [][]byte
	for i, t := range wmNewTiles() {
		if wmMember(t[0], t[1]) != wmNewFirst+i {
			return errors.New("Weltkarte: Kachelreihenfolge stimmt nicht")
		}
		nn = append(nn, fmt.Sprintf("wm%02dx_%02dz.bin", t[0], t[1]))
		ff = append(ff, filler)
	}
	names = append(append(append([]string{}, names[:wmNewFirst]...), nn...), names[wmNewFirst:]...)
	files = append(append(append([][]byte{}, files[:wmNewFirst]...), ff...), files[wmNewFirst:]...)
	r.SetFile(wfid, narcBuildNamed(names, files))
	// (the archive stores the shared tile once); tiles the project paints
	// get their own files later
	return nil
}

// ovl0 patch places (EU and US, same code): pattern, offset of the
// instruction in it
type wmSite struct {
	name string
	pat  string
	at   int
}

var wmSites = []wmSite{
	{"width", "1010a0e3202d80e5282d80e5", 0},                   // mov r1, #0x10
	{"height", "1010a0e3202d80e5282d80e5581d80e50c20a0e3", 16}, // mov r2, #0xc
	{"col6", "92030ce0060051e3", 4},                            // cmp r1, #6 (tile (6, 8))
	{"origin", "0cc6a0e142e94ce25ac945e2", 8},                  // sub ip, r5, #0x168000
	{"index", "400686e0660080e2", 4},                           // add r0, r0, #0x66
	{"rows", "0c00a0e30610a0e1920006e0", 0},                    // mov r0, #0xc (x*12 in the index)
	{"irows", "0c00a0e391000be0", 0},                           // mov r0, #0xc (x*12: places to tiles)
	{"ioff", "900303e0a00083e0", 0},                            // mul r3, r0, r3; add r0, r3, r0, lsr #1 (w/2*h + h/2)
	{"bound", "019090e00801004ac00059e3", 8},                   // cmp sb, #0xc0
	{"unload", "060051e1c0005113", 4},                          // cmpne r1, #0xc0 (tiles >= 192 were never unloaded)
	{"load1", "0c00a0e3986025e0", 0},                           // mov r0, #0xc; mla r5, r8, r0, r6
	{"load2", "0c00a0e3974025e0", 0},                           // mov r0, #0xc; mla r5, r7, r0, r4
}

// widenWMCode patches overlay 0 and adds the member routines to overlay 3.
func (r *ROM) widenWMCode() error {
	ov0, err := r.overlay(0)
	if err != nil {
		return err
	}
	ov0 = append([]byte(nil), ov0...)
	at := map[string]int{}
	for _, s := range wmSites {
		p, _ := hex.DecodeString(s.pat)
		i := bytes.Index(ov0, p)
		if i < 0 || bytes.Count(ov0, p) != 1 {
			return fmt.Errorf("Weltkarte: Stelle %q im Spiel nicht gefunden", s.name)
		}
		at[s.name] = i + s.at
	}
	put := func(name string, w uint32) {
		i, ok := at[name]
		if !ok {
			panic("wmgrid: no site " + name)
		}
		le.PutUint32(ov0[i:], w)
	}
	imm := func(v uint32) uint32 {
		e, ok := armImm(v)
		if !ok {
			panic(fmt.Sprintf("immediate %#x", v))
		}
		return e
	}
	W, E, H := uint32(wmWest), uint32(wmEast), uint32(wmRows)
	if W > 0xFF || H > 0xFF {
		return errors.New("Weltkarte: Raster zu groß")
	}
	width := uint32(wmWidth)
	ov3, err := r.overlay(worldMapOvl)
	if err != nil {
		return err
	}
	ov3 = append([]byte(nil), ov3...)
	for len(ov3)%4 != 0 {
		ov3 = append(ov3, 0)
	}
	// big: "op rd, rn, #v" at a site; when v does not fit one instruction,
	// the site jumps (b, so lr and the flags stay) to a stub in overlay 3
	// that does it in parts and jumps back.
	big := func(name string, op uint32, v uint32) {
		if e, ok := armImm(v); ok {
			put(name, op|e)
			return
		}
		rd := op >> 12 & 0xF
		a := &armAsm{base: ML.FieldBase + uint32(len(ov3))}
		first := true
		for v > 0 {
			sh := uint32(0)
			for v>>sh&3 == 0 {
				sh += 2
			}
			p := v & (0xFF << sh)
			if first {
				a.w(op | imm(p))
				first = false
			} else {
				a.w(op&^0xF0000 | rd<<16 | imm(p))
			}
			v -= p
		}
		back := ML.Ov0Base + uint32(at[name]) + 4
		a.w(0xEA000000 | ((back-a.pc()-8)>>2)&0xFFFFFF)
		c, err := a.bytes()
		if err != nil {
			panic(err)
		}
		from := ML.Ov0Base + uint32(at[name])
		put(name, 0xEA000000|((a.base-from-8)>>2)&0xFFFFFF)
		ov3 = append(ov3, c...)
	}
	put("width", 0xE3A01000|imm(width))
	put("height", 0xE3A02000|imm(H))
	put("col6", 0xE3510000|imm(6+W))
	put("rows", 0xE3A00000|imm(H))
	// places to tiles: tile = x/48*H + z/48 + centre, the centre counted
	// as if the grid grew evenly (w/2*h + h/2); set it in two instructions
	put("irows", 0xE3A00000|imm(H))
	{
		c := (8+W)*H + 6
		lo := c & 0xFF
		put("ioff", 0xE3A00000|imm(c-lo))                    // mov r0, #c-lo
		le.PutUint32(ov0[at["ioff"]+4:], 0xE2800000|imm(lo)) // add r0, r0, #lo
	}
	big("origin", 0xE245C000, (360+48*W)<<12) // sub ip, r5, #...
	big("index", 0xE2800000, (8+W)*H+6)       // add r0, r0, #...
	put("bound", 0xE3590000|imm(width*H))     // cmp sb, #...
	put("unload", 0x13510000|imm(width*H))    // cmpne r1, #...
	// the camera's box on the world map: x -360..360 (centres of the outer
	// columns), y -40..40, z -288..288; set up as
	//   mov r2, #0x28000; ...; mov r1, #0x168000; stm r0, {r1, r2}; ...
	//   sub r0, r2, #0x190000 (40-400 = -360); ...; mov r0, #0x120000
	{
		p1, _ := hex.DecodeString("5a19a0e3") // mov r1, #0x168000
		p2, _ := hex.DecodeString("190842e2") // sub r0, r2, #0x190000
		i1, i2 := bytes.Index(ov3, p1), bytes.Index(ov3, p2)
		if i1 < 0 || i2 < 0 || i2 < i1 || i2-i1 > 0x30 {
			return errors.New("Weltkarte: Kamerabereich im Spiel nicht gefunden")
		}
		le.PutUint32(ov3[i1:], 0xE3A01000|imm((360+48*E)<<12))
		le.PutUint32(ov3[i2:], 0xE2420000|imm((400+48*W)<<12))
		p3, _ := hex.DecodeString("1208a0e3")
		i3 := bytes.Index(ov3[i2:i2+0x20], p3)
		if i3 < 0 {
			return errors.New("Weltkarte: Kamerabereich (Süden) im Spiel nicht gefunden")
		}
		le.PutUint32(ov3[i2+i3:], 0xE3A00000|imm(uint32(288+48*wmSouth)<<12))
	}
	// member routines: (grid column rx, row rz) -> r5 member, rx back to the
	// old numbering
	routine := func(rx, rz uint32) uint32 {
		a := &armAsm{base: ML.FieldBase + uint32(len(ov3))}
		addR5 := func(v uint32) { // add r5, r5, #v (in encodable parts)
			for v > 0 {
				sh := uint32(0)
				for v>>sh&3 == 0 {
					sh += 2
				}
				p := v & (0xFF << sh)
				a.w(0xE2855000 | imm(p))
				v -= p
			}
		}
		a.w(0xE2400000 | rx<<16 | rx<<12 | imm(W)) // sub rx, rx, #W
		a.w(0xE3500000 | rx<<16)                   // cmp rx, #0
		west := a.branch(condLT)
		a.w(0xE3500000 | rx<<16 | wmGridX) // cmp rx, #16
		east := a.branch(condGE)
		a.w(0xE3500000 | rz<<16 | wmGridZ) // cmp rz, #12
		south := a.branch(condGE)
		a.w(0xE3A0000C)               // mov r0, #12
		a.w(0xE0250090 | rz<<12 | rx) // mla r5, rx, r0, rz
		a.w(0xE12FFF1E)               // bx lr
		a.here(west)
		a.w(0xE2800000 | rx<<16 | imm(W)) // add r0, rx, #W
		a.w(0xE3A0C000 | H)               // mov ip, #H
		a.w(0xE0250C90 | rz<<12)          // mla r5, r0, ip, rz
		addR5(wmNewFirst)
		a.w(0xE12FFF1E)
		a.here(east)
		a.w(0xE2400000 | rx<<16 | wmGridX) // sub r0, rx, #16
		a.w(0xE3A0C000 | H)
		a.w(0xE0250C90 | rz<<12)
		addR5(wmNewFirst + W*H)
		a.w(0xE12FFF1E)
		a.here(south)
		a.w(0xE240000C | rz<<16)          // sub r0, rz, #12
		a.w(0xE3A0C000 | uint32(wmSouth)) // mov ip, #S
		a.w(0xE0250C90 | rx)              // mla r5, rx, ip, r0
		addR5(uint32(wmNewFirst + (wmWest+wmEast)*wmRows))
		a.w(0xE12FFF1E)
		c, err := a.bytes()
		if err != nil {
			panic(err)
		}
		start := a.base
		ov3 = append(ov3, c...)
		return start
	}
	r1 := routine(8, 6)
	r2 := routine(7, 4)
	if len(ov3) > ov3Space {
		return errors.New("Weltkarte: kein Platz für das größere Raster")
	}
	bl := func(name string, to uint32) {
		from := ML.Ov0Base + uint32(at[name])
		put(name, 0xEB000000|((to-from-8)>>2)&0xFFFFFF)
		le.PutUint32(ov0[at[name]+4:], 0xE1A00000) // nop
	}
	bl("load1", r1)
	bl("load2", r2)
	if err := r.setOverlay(0, ov0); err != nil {
		return err
	}
	return r.setOverlay(worldMapOvl, ov3)
}
