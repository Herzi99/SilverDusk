package main

// Sea links on the world map (built after the new places):
//
//   - a transition (WeltUebergang) joins two places on the sea, A and B: the
//     ship sailing into A fades out and comes out next to B, and back. With
//     it new tiles (wmgen.go) far from the old sea can be reached.
//   - a landing place (WeltLandestelle) on an island: the ship docks next
//     to the beach and the party goes ashore; walking into the water there
//     brings them back aboard.
//
// Each end is an invisible place (zone). Ship rows (zone, heading) lead to
// area 3 with a ship arrival (ids 511 on, see harbor.go) or an arrival on
// foot (ids from 600); the zones are added to the ones the ship may dock at.

import (
	"fmt"
	"math"
)

type WeltUebergang struct {
	AX float64 `json:"ax"`
	AZ float64 `json:"az"`
	BX float64 `json:"bx"`
	BZ float64 `json:"bz"`
}

type WeltLandestelle struct {
	X float64 `json:"x"` // on the beach
	Z float64 `json:"z"`
}

type seaRow struct {
	zone int
	face uint16
	box  float64
	ent  int // area 3 entrance (an arrival)
}

type seaArr struct {
	id, zone int
	dx, dz   float64
}

const (
	seaLinkArrFirst = 511
	footArrFirst    = 600
	seaLinkBox      = 5.0
)

func headingFace(hx, hz float64) uint16 {
	return uint16(int(math.Round(math.Atan2(hx, hz)/(2*math.Pi)*65536)) & 0xffff)
}

// invisiblePlace: a zone without a model to see (a sliver of bridge just
// under the surface; the game takes the arrival's height and the camera
// from the place, so it must not lie deep).
func invisiblePlace(x, y, z float64, box float64, ent int) *WorldPlace {
	return &WorldPlace{Name: "bridge", Share: true, X: x, Y: y - 1, Z: z, ScaleX: 0.01, Box: box, Area: 3, Ent: ent}
}

// addSeaLinks builds the places of the transitions and landing places and
// keeps their ship rows and arrivals for applyHarbors.
func (pr *Projekt) addSeaLinks(r *ROM, logf func(string, ...any)) error {
	if len(pr.Welt.Uebergaenge) == 0 && len(pr.Welt.Landestellen) == 0 {
		return nil
	}
	cols, err := worldCols(r)
	if err != nil {
		return err
	}
	ship := seaLinkArrFirst
	foot := footArrFirst
	var places []*WorldPlace
	type pend struct {
		pl   *WorldPlace
		fill func(zone int)
	}
	var todo []pend
	// the side of the open sea: arrivals go there
	open := func(x, z float64) (float64, float64, error) {
		wx, wz, ok := openSea(cols, x, z)
		if !ok {
			return 0, 0, fmt.Errorf("bei %.0f, %.0f ist kein offenes Meer", x, z)
		}
		return wx, wz, nil
	}
	for i, u := range pr.Welt.Uebergaenge {
		name := fmt.Sprintf("Übergang %d", i+1)
		if ship+1 > shipArrLast {
			return fmt.Errorf("%s: zu viele Übergänge und Anlegestellen", name)
		}
		ax, az, err := open(u.AX, u.AZ)
		if err != nil {
			return fmt.Errorf("%s, Ende A: %v", name, err)
		}
		bx, bz, err := open(u.BX, u.BZ)
		if err != nil {
			return fmt.Errorf("%s, Ende B: %v", name, err)
		}
		arrA, arrB := ship, ship+1
		ship += 2
		// sailing into A (heading away from the open sea) leads to B's arrival
		pA := invisiblePlace(u.AX, 0, u.AZ, seaLinkBox, arrB)
		pB := invisiblePlace(u.BX, 0, u.BZ, seaLinkBox, arrA)
		d := 2*seaLinkBox + 4
		var zA int
		todo = append(todo, pend{pA, func(zone int) {
			zA = zone
			r.seaRows = append(r.seaRows, seaRow{zone, headingFace(-ax, -az), seaLinkBox, arrB})
			r.seaArrs = append(r.seaArrs, seaArr{arrA, zone, ax * d, az * d})
		}}, pend{pB, func(zone int) {
			r.seaRows = append(r.seaRows, seaRow{zone, headingFace(-bx, -bz), seaLinkBox, arrA})
			r.seaArrs = append(r.seaArrs, seaArr{arrB, zone, bx * d, bz * d})
			logf("  %s: Ort %d ↔ Ort %d (Ankünfte %d, %d)", name, zA-40, zone-40, arrA, arrB)
		}})
		places = append(places, pA, pB)
	}
	for i, l := range pr.Welt.Landestellen {
		name := fmt.Sprintf("Anlegestelle %d", i+1)
		gy, ok := groundAt(cols, l.X, l.Z)
		if !ok {
			// set a little off the beach (in the water, on a cliff): the
			// nearest walkable ground by the sea, up to 6 units away
			bx, bz, found := l.X, l.Z, false
			for rad := 0.5; rad <= 6 && !found; rad += 0.5 {
				for k := 0; k < 24 && !found; k++ {
					a := float64(k) * math.Pi / 12
					x, z := l.X+rad*math.Cos(a), l.Z+rad*math.Sin(a)
					if _, g := groundAt(cols, x, z); g {
						if _, _, e := open(x, z); e == nil {
							bx, bz, found = x, z, true
						}
					}
				}
			}
			if !found {
				return fmt.Errorf("%s bei %.0f, %.0f steht nicht auf begehbarem Land (auch nicht in der Nähe): setze sie auf den Strand einer Insel", name, l.X, l.Z)
			}
			logf("  %s: von %.1f, %.1f auf den nächsten Strand gerückt (%.1f, %.1f)", name, l.X, l.Z, bx, bz)
			l.X, l.Z = bx, bz
			gy, _ = groundAt(cols, l.X, l.Z)
		}
		wx, wz, err := open(l.X, l.Z)
		if err != nil {
			return fmt.Errorf("%s: %v", name, err)
		}
		if ship > shipArrLast {
			return fmt.Errorf("%s: zu viele Übergänge und Anlegestellen", name)
		}
		arrShip, arrFoot := ship, foot
		ship++
		foot++
		// the ship docks at S, off the beach; on foot the party walks into W
		// at the water line and is back aboard
		sx, sz := l.X+wx*9, l.Z+wz*9
		pS := invisiblePlace(sx, 0, sz, 4, arrFoot)
		pW := invisiblePlace(l.X+wx*1.5, gy, l.Z+wz*1.5, 2, arrShip)
		todo = append(todo, pend{pS, func(zone int) {
			r.seaRows = append(r.seaRows, seaRow{zone, headingFace(-wx, -wz), 4, arrFoot})
			r.seaArrs = append(r.seaArrs, seaArr{arrShip, zone, wx * 9, wz * 9})
			logf("  %s bei %.0f, %.0f: Schiff an Ort %d (Ankünfte %d an Land, %d auf See)", name, l.X, l.Z, zone-40, arrFoot, arrShip)
		}}, pend{pW, func(zone int) {
			// on foot: next to the beach place, a step inland
			r.seaArrs = append(r.seaArrs, seaArr{arrFoot, zone, -wx * 3, -wz * 3})
		}})
		places = append(places, pS, pW)
	}
	if err := addWorldPlaces(r, places); err != nil {
		return err
	}
	for _, t := range todo {
		t.fill(t.pl.idx + 40)
	}
	return nil
}

// openSea: the direction from (x, z) with the most sailable sea (type 7
// without walkable ground over it; ice and deep sea do not count).
func openSea(cols []*wmCol, x, z float64) (float64, float64, bool) {
	sea := func(px, pz float64) bool {
		found := false
		for _, c := range cols {
			n := int(le.Uint32(c.data))
			for k := 0; k < n; k++ {
				P, typ := c.tri(k)
				if _, in := triHeight(P, px, pz); !in {
					continue
				}
				if typ == 7 {
					found = true
				} else if !bridgeSqueeze[typ] || typ == 13 || typ == 18 {
					return false
				}
			}
		}
		return found
	}
	bx, bz, best := 0.0, 0.0, 0
	for k := 0; k < 16; k++ {
		a := float64(k) * math.Pi / 8
		dx, dz := math.Sin(a), math.Cos(a)
		n := 0
		for d := 4.0; d <= 20; d += 2 {
			if sea(x+dx*d, z+dz*d) {
				n++
			}
		}
		if n > best {
			bx, bz, best = dx, dz, n
		}
	}
	return bx, bz, best >= 6
}
