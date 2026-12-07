package main

// New world map content in tiles of the 16 x 12 grid (worldmap.narc, member
// x*12+z = wmXXx_ZZz). Tile x covers world X x*48-384 .. x*48-336, tile z
// world Z z*48-288 .. z*48-240. The tile's model is in tile coordinates
// (centre 0, 0), its collision (inner file 0, see bridge.go) in world
// coordinates.

import (
	"errors"
	"fmt"
	"math"
)

const (
	wmTileSize = 48.0
	wmGridX    = 16
	wmGridZ    = 12
)

// wmTileOrigin: the world position of a tile's centre.
func wmTileOrigin(tx, tz int) (float64, float64) {
	return float64(tx)*wmTileSize - 384 + 24, float64(tz)*wmTileSize - 288 + 24
}

// moveWMCol returns a copy of a world collision file moved by (dx, dz).
func moveWMCol(src []byte, dx, dz float64) ([]byte, error) {
	b := append([]byte(nil), src...)
	add := func(o int, d float64) {
		v := int32(le.Uint32(b[o:])) + int32(math.Round(d*4096))
		le.PutUint32(b[o:], uint32(v))
	}
	pt := func(o int) { add(o, dx); add(o+8, dz) }
	n := int(le.Uint32(b))
	o := 4
	for k := 0; k < n; k++ {
		for i := 0; i < 3; i++ {
			pt(o + 12*i)
		}
		o += 52
	}
	o += 24 // bounding box: tile coordinates
	ne := int(le.Uint32(b[o:]))
	o += 4
	for k := 0; k < ne; k++ {
		pt(o + 8) // edge start
		o += 44
	}
	if o > len(b) {
		return nil, errors.New("collision cut off")
	}
	x, err := parseWMIndex(b[o:])
	if err != nil {
		return nil, err
	}
	if len(x.head) >= 8 && le.Uint32(x.head) == 0 {
		np := int(le.Uint32(x.head[4:]))
		for i := 0; i < np && 8+12*i+12 <= len(x.head); i++ {
			v := x.head[8+12*i:]
			for j, d := range []float64{dx, 0, dz} {
				w := int32(le.Uint32(v[4*j:])) + int32(math.Round(d*4096))
				le.PutUint32(v[4*j:], uint32(w))
			}
		}
	} else {
		return nil, errors.New("tile index head not understood")
	}
	var walk func(nd *wmNode)
	walk = func(nd *wmNode) {
		if nd == nil {
			return
		}
		nd.min.X += dx
		nd.min.Z += dz
		nd.max.X += dx
		nd.max.Z += dz
		walk(nd.kids[0])
		walk(nd.kids[1])
	}
	walk(x.root)
	// the ship's walls (behind the tree): u32 n, n x 44-byte edges
	if len(x.tail) >= 4 {
		ne2 := int(le.Uint32(x.tail))
		for k := 0; k < ne2 && 4+44*k+44 <= len(x.tail); k++ {
			e := x.tail[4+44*k:]
			for j, d := range []float64{dx, 0, dz} {
				w := int32(le.Uint32(e[8+4*j:])) + int32(math.Round(d*4096))
				le.PutUint32(e[8+4*j:], uint32(w))
			}
		}
	}
	return append(b[:o], x.bytes()...), nil
}

// copyWMTile puts a copy of tile (sx, sz) at (tx, tz).
func copyWMTile(r *ROM, sx, sz, tx, tz int) error {
	wfid := r.ByName["mapdata/wldmap/worldmap.narc"]
	raw := r.File(wfid)
	files := narcFiles(raw)
	si, ti := wmMember(sx, sz), wmMember(tx, tz)
	if ti >= len(files) {
		return fmt.Errorf("Kachel %d,%d gibt es nicht (Raster nicht erweitert)", tx, tz)
	}
	t := files[si]
	comp := len(t) > 0 && t[0] == 0x40
	if comp {
		var err error
		if t, err = lz40Decode(t); err != nil {
			return err
		}
	}
	inner := narcFiles(t)
	c := inner[0]
	ic := len(c) > 0 && c[0] == 0x40
	if ic {
		c, _ = lz40Decode(c)
	}
	ax, az := wmTileOrigin(sx, sz)
	bx, bz := wmTileOrigin(tx, tz)
	nc, err := moveWMCol(c, bx-ax, bz-az)
	if err != nil {
		return err
	}
	if ic {
		inner[0] = lz40Encode(nc)
	} else {
		inner[0] = nc
	}
	t = narcBuild(t, inner)
	if comp {
		t = lz40Encode(t)
	}
	files[ti] = t
	r.SetFile(wfid, narcBuild(raw, files))
	return nil
}

// freeTiles: tiles of the grid with nothing on them (ice plains of type 13,
// or a few triangles of open sea), where new tiles may go.
func freeTiles(r *ROM) [][2]int {
	cols, err := worldCols(r)
	if err != nil {
		return nil
	}
	var out [][2]int
	for _, c := range cols {
		var x, z int
		if _, err := fmt.Sscanf(c.name, "wm%dx_%dz.bin", &x, &z); err != nil || x >= 50 {
			continue
		}
		n := int(le.Uint32(c.data))
		ice, sea := 0, 0
		for k := 0; k < n; k++ {
			switch _, ty := c.tri(k); ty {
			case 13:
				ice++
			case 7:
				sea++
			}
		}
		if (ice == n && n > 0) || (sea == n && n > 0 && n <= 12) {
			out = append(out, [2]int{x, z})
		}
	}
	return out
}

// freeTilesWide: the free tiles plus the columns a wider grid adds.
func freeTilesWide(r *ROM) [][2]int {
	out := freeTiles(r)
	seen := map[[2]int]bool{}
	for _, t := range out {
		seen[t] = true
	}
	for x := -wmExtra; x < wmGridX+wmExtra; x++ {
		if x >= 0 && x < wmGridX {
			continue
		}
		for z := 0; z < wmGridZ; z++ {
			if !seen[[2]int{x, z}] {
				out = append(out, [2]int{x, z})
			}
		}
	}
	return out
}
