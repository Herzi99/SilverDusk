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
// as ice (a copy of tile (15, 0)).

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
)

const (
	wmExtra = 4 // new columns on each side
	wmSouth = 4 // new rows south of the old map
	wmRows  = wmGridZ + wmSouth
)

// wmColumnOK: the columns of the grid in old numbering, -wmExtra .. 16+wmExtra-1.
func wmColumnOK(x int) bool { return x >= -wmExtra && x < wmGridX+wmExtra }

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
		return wmNewFirst + (x+wmExtra)*wmRows + z
	case x >= wmGridX:
		return wmNewFirst + (wmExtra+x-wmGridX)*wmRows + z
	case z >= wmGridZ:
		return wmNewFirst + 2*wmExtra*wmRows + x*wmSouth + z - wmGridZ
	}
	return x*wmGridZ + z
}

// wmNewTiles: the tiles the grown grid adds, in member order.
func wmNewTiles() (t [][2]int) {
	for x := -wmExtra; x < wmGridX+wmExtra; x++ {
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
		if wmNewTile(k.X, k.Z) {
			return true
		}
	}
	return false
}

// widenWMArchive appends the new columns to worldmap.narc (ice tiles).
func (r *ROM) widenWMArchive() error {
	wfid := r.ByName["mapdata/wldmap/worldmap.narc"]
	raw := r.File(wfid)
	names, files := narcNames(raw), narcFiles(raw)
	if len(files) != wmBaseMembers || len(names) != len(files) {
		return fmt.Errorf("worldmap.narc hat %d Dateien statt %d", len(files), wmBaseMembers)
	}
	ice := files[15*wmGridZ]
	var nn []string
	var ff [][]byte
	for i, t := range wmNewTiles() {
		if wmMember(t[0], t[1]) != wmNewFirst+i {
			return errors.New("Weltkarte: Kachelreihenfolge stimmt nicht")
		}
		nn = append(nn, fmt.Sprintf("wm%02dx_%02dz.bin", t[0], t[1]))
		ff = append(ff, ice)
	}
	names = append(append(append([]string{}, names[:wmNewFirst]...), nn...), names[wmNewFirst:]...)
	files = append(append(append([][]byte{}, files[:wmNewFirst]...), ff...), files[wmNewFirst:]...)
	r.SetFile(wfid, narcBuildNamed(names, files))
	for _, t := range wmNewTiles() {
		if err := copyWMTile(r, 15, 0, t[0], t[1]); err != nil {
			return err
		}
	}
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
	{"bound", "019090e00801004ac00059e3", 8},                   // cmp sb, #0xc0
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
	put := func(name string, w uint32) { le.PutUint32(ov0[at[name]:], w) }
	imm := func(v uint32) uint32 {
		e, ok := armImm(v)
		if !ok {
			panic(fmt.Sprintf("immediate %#x", v))
		}
		return e
	}
	W := uint32(wmExtra)
	width := uint32(wmGridX) + 2*W
	H := uint32(wmRows)
	put("width", 0xE3A01000|imm(width))
	put("height", 0xE3A02000|imm(H))
	put("col6", 0xE3510000|imm(6+W))
	put("origin", 0xE245C000|imm((360+48*W)<<12))
	put("rows", 0xE3A00000|imm(H))
	put("index", 0xE2800000|imm((8+W)*H+6))
	put("bound", 0xE3590000|imm(width*H))
	// member routines in overlay 3: (x, z) -> r5 member, x back to old numbering
	ov3, err := r.overlay(worldMapOvl)
	if err != nil {
		return err
	}
	ov3 = append([]byte(nil), ov3...)
	// the camera's box on the world map: x -360..360 (centres of the outer
	// columns), y -40..40, z -288..288; set up as
	//   mov r2, #0x28000; ...; mov r1, #0x168000; stm r0, {r1, r2}; ...
	//   sub r0, r2, #0x190000 (40-400 = -360)
	{
		p1, _ := hex.DecodeString("5a19a0e3") // mov r1, #0x168000
		p2, _ := hex.DecodeString("190842e2") // sub r0, r2, #0x190000
		i1, i2 := bytes.Index(ov3, p1), bytes.Index(ov3, p2)
		if i1 < 0 || i2 < 0 || i2 < i1 || i2-i1 > 0x30 {
			return errors.New("Weltkarte: Kamerabereich im Spiel nicht gefunden")
		}
		le.PutUint32(ov3[i1:], 0xE3A01000|imm((360+48*W)<<12))
		le.PutUint32(ov3[i2:], 0xE2420000|imm((400+48*W)<<12))
		// z max: mov r0, #0x120000 a few words on
		p3, _ := hex.DecodeString("1208a0e3")
		i3 := bytes.Index(ov3[i2:i2+0x20], p3)
		if i3 < 0 {
			return errors.New("Weltkarte: Kamerabereich (Süden) im Spiel nicht gefunden")
		}
		le.PutUint32(ov3[i2+i3:], 0xE3A00000|imm(uint32(288+48*wmSouth)<<12))
	}
	for len(ov3)%4 != 0 {
		ov3 = append(ov3, 0)
	}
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
		a.w(0xE2400000 | rx<<16 | imm(wmGridX-W)) // sub r0, rx, #16-W
		a.w(0xE3A0C000 | H)
		a.w(0xE0250C90 | rz<<12)
		addR5(wmNewFirst)
		a.w(0xE12FFF1E)
		a.here(south)
		a.w(0xE240000C | rz<<16)  // sub r0, rz, #12
		a.w(0xE3A0C000 | wmSouth) // mov ip, #S
		a.w(0xE0250C90 | rx)      // mla r5, rx, ip, r0
		addR5(uint32(wmNewFirst + 2*wmExtra*wmRows))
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
