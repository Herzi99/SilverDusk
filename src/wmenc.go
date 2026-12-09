package main

// Random battles on the world map: two maps of encounter zones,
// mapdata/wldmap/encdata.bin (on foot) and encdataSea.bin (by ship), a byte
// for every 4 x 4 cell: "WENC", size, width, height, then the cells. The
// game reads the size from the header but looks a cell up as if the map
// were centred on the world's origin: column x/4 + w/2, row z/4 + h/2
// (overlay 0, two "asr" for w/2 and h/2). The grown grid gets maps over
// the whole grid (x from -384-48*wmWest, z from -288) with the old maps
// copied in, and the lookup's centre set to the old origin's cell.

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"sort"
)

// encCell: the game's cells are 4 x 4. On a grid of more than wmEncFine
// tiles the grown maps use 8 x 8 cells (the lookup is patched to match), so
// the two maps, which the game keeps in its heap, stay as small as the old
// ones; the old map's zones are then kept at the coarser cells.
var encCell = 4

const wmEncFine = 240

func setEncCell() {
	encCell = 4
	if wmWidth*wmRows > wmEncFine {
		encCell = 8
	}
}

func wmEncSize() (w, h, col0, row0 int) {
	w = wmWidth * 48 / encCell
	h = wmRows * 48 / encCell
	col0 = (384 + 48*wmWest) / encCell // column of x = 0
	row0 = 288 / encCell               // row of z = 0
	return
}

// widenEncMaps grows both encounter maps to the grid and fills the painted
// tiles with their zones.
func (pr *Projekt) widenEncMaps(r *ROM, logf func(string, ...any)) error {
	w, h, col0, row0 := wmEncSize()
	for _, sea := range []bool{false, true} {
		name := "mapdata/wldmap/encdata.bin"
		if sea {
			name = "mapdata/wldmap/encdataSea.bin"
		}
		fid, ok := r.ByName[name]
		if !ok {
			return fmt.Errorf("%s fehlt", name)
		}
		d := r.File(fid)
		if len(d) < 16 || string(d[:4]) != "WENC" {
			return fmt.Errorf("%s: unbekanntes Format", name)
		}
		ow, oh := int(le.Uint32(d[8:])), int(le.Uint32(d[12:]))
		if len(d) < 16+ow*oh {
			return fmt.Errorf("%s ist zu kurz", name)
		}
		out := make([]byte, 16+w*h)
		copy(out, "WENC")
		le.PutUint32(out[4:], uint32(len(out)))
		le.PutUint32(out[8:], uint32(w))
		le.PutUint32(out[12:], uint32(h))
		cells := out[16:]
		// the old map (4 x 4 cells): centred on the origin; for coarser
		// cells, the zone most of the old cells in a cell have (a zone
		// before no zone)
		f := encCell / 4
		for nj := 0; nj < h; nj++ {
			for ni := 0; ni < w; ni++ {
				count := map[byte]int{}
				for dj := 0; dj < f; dj++ {
					for di := 0; di < f; di++ {
						i, j := (ni-col0)*f+di+ow/2, (nj-row0)*f+dj+oh/2
						if i >= 0 && i < ow && j >= 0 && j < oh {
							count[d[16+j*ow+i]]++
						}
					}
				}
				best, bn := byte(0), 0
				for v, c := range count {
					if c > bn || (c == bn && (best == 0 || (v != 0 && v < best))) {
						best, bn = v, c
					}
				}
				cells[nj*w+ni] = best
			}
		}
		// painted tiles: their zone on their land (on foot) or their sea
		for _, k := range pr.Welt.Kacheln {
			if !wmTileOK(k.X, k.Z) {
				continue
			}
			zone := k.KampfLand
			if sea {
				zone = k.KampfMeer
			}
			ox, oz := wmTileOrigin(k.X, k.Z)
			for cj := 0; cj < 48/encCell; cj++ {
				for ci := 0; ci < 48/encCell; ci++ {
					// the field cells under this encounter cell (2 x 2
					// units each)
					fc := encCell / 2
					wet := 0
					for dj := 0; dj < fc; dj++ {
						for di := 0; di < fc; di++ {
							c := k.cell(ci*fc+di, cj*fc+dj)
							if c == '~' || c == ',' {
								wet++
							}
						}
					}
					v := byte(0)
					if (sea && 2*wet >= fc*fc) || (!sea && 2*wet < fc*fc) {
						v = byte(zone)
					}
					x, z := int(ox)-24+ci*encCell, int(oz)-24+cj*encCell
					ni, nj := x/encCell+col0, z/encCell+row0
					if x < 0 {
						ni = (x-encCell+1)/encCell + col0
					}
					if ni >= 0 && ni < w && nj >= 0 && nj < h {
						cells[nj*w+ni] = v
					}
				}
			}
		}
		r.SetFile(fid, out)
	}
	logf("  Kampfgebiete: Karten %d × %d Felder", w, h)
	return nil
}

// widenEncCode: the lookup's centre is the old origin's cell, not w/2, h/2.
func (r *ROM) widenEncCode() error {
	ov0, err := r.overlay(0)
	if err != nil {
		return err
	}
	ov0 = append([]byte(nil), ov0...)
	// add r0, r2, r2, lsr #31; asr r4, r0, #1; asr r0, r1, #1
	p, _ := hex.DecodeString("a20f82e0c040a0e1c100a0e1")
	i := bytes.Index(ov0, p)
	if i < 0 || bytes.Count(ov0, p) != 1 {
		return fmt.Errorf("Weltkarte: Kampfgebiet-Abfrage im Spiel nicht gefunden")
	}
	_, _, col0, row0 := wmEncSize()
	c, ok1 := armImm(uint32(col0))
	rr, ok2 := armImm(uint32(row0))
	if !ok1 || !ok2 {
		return fmt.Errorf("Weltkarte: Kampfgebiet-Mitte passt nicht")
	}
	le.PutUint32(ov0[i+4:], 0xE3A04000|c)  // mov r4, #col0
	le.PutUint32(ov0[i+8:], 0xE3A00000|rr) // mov r0, #row0
	if encCell != 4 {
		// the cell size: mov sl, #0x4000; ...; add r0, r3, #0x4000; ...;
		// add r0, r5, #0x4000 (x + 4 and z + 4, divided by 4)
		for _, s := range []struct {
			at  int
			was uint32
		}{{0xc, 0xE3A0A901}, {0x1c, 0xE2830901}, {0x30, 0xE2850901}} {
			j := i + s.at
			if le.Uint32(ov0[j:]) != s.was {
				return fmt.Errorf("Weltkarte: Kampfgebiet-Zellen im Spiel nicht gefunden")
			}
			v, _ := armImm(uint32(encCell) << 12)
			le.PutUint32(ov0[j:], s.was&^0xFFF|v)
		}
	}
	return r.setOverlay(0, ov0)
}

type encZoneInfo struct {
	Zone int     `json:"zone"`
	X    float64 `json:"x"` // centre of its cells on the old map
	Z    float64 `json:"z"`
	N    int     `json:"n"` // cells
}

// encZones: the encounter zones of the old world map, on foot and by ship,
// for the builder to name them by a place nearby.
func encZones(r *ROM) map[string][]encZoneInfo {
	out := map[string][]encZoneInfo{}
	for key, name := range map[string]string{"land": "mapdata/wldmap/encdata.bin", "meer": "mapdata/wldmap/encdataSea.bin"} {
		fid, ok := r.ByName[name]
		if !ok {
			continue
		}
		d := r.File(fid)
		if len(d) < 16 {
			continue
		}
		w, h := int(le.Uint32(d[8:])), int(le.Uint32(d[12:]))
		if len(d) < 16+w*h || w != 192 { // not the game's own map
			continue
		}
		sum := map[int][3]float64{}
		for j := 0; j < h; j++ {
			for i := 0; i < w; i++ {
				v := int(d[16+j*w+i])
				if v == 0 {
					continue
				}
				s := sum[v]
				s[0] += float64((i-w/2)*encCell + 2)
				s[1] += float64((j-h/2)*encCell + 2)
				s[2]++
				sum[v] = s
			}
		}
		var list []encZoneInfo
		for v, s := range sum {
			list = append(list, encZoneInfo{v, s[0] / s[2], s[1] / s[2], int(s[2])})
		}
		sort.Slice(list, func(a, b int) bool { return list[a].Zone < list[b].Zone })
		out[key] = list
	}
	return out
}
