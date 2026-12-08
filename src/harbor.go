package main

// Harbors of built towns: the ship docks at the town and leaves from it,
// like Tonfon.
//
// On the world map the game treats an arrival as "on the ship" only for a
// fixed list of arrival ids (18, 101, 116, 200, 201, 500 and 501..502 as a
// range, checked in several places of overlay 3). The range check
// "id - 501 <= 1" is widened to 501..510, so ids 505..510 are free for
// built harbors.
//
// A harbor is either a world place of its own that leads to a town entrance
// marked "Schiff" (a landing stage placed freely on the world map), or the
// town's own world place when the town has a ship entrance and a harbor
// (catalogue object "hafen") and the place lies by the sea. Then:
//   - its entrance row gets a larger box, so the ship reaches it from the
//     water (docking: into the town at that entrance),
//   - a ship arrival (id 505 + k) lies further out on the water side,
//   - the town gets an exit right behind the ship entrance that leads to
//     that arrival: walking back onto the pier means sailing off.

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
)

const (
	shipArrFirst = 505
	shipArrLast  = 560 // 505..510 harbors, 511.. sea links (sealinks.go)
	harborBox    = 8.0
)

type harbor struct {
	place   int // world place (instance index)
	city    string
	ent     int     // town entrance (Schiff)
	arrival int     // ship arrival id
	wx, wz  float64 // towards the sea
}

// harbors: the harbors of the project, with the side of the sea. Needs the
// world map as the build has it (places added and moved).
func (pr *Projekt) harbors(r *ROM) []harbor {
	type cand struct {
		idx  int
		o    *WeltOrt
		auto bool
	}
	var cs []cand
	for k, o := range pr.Welt.Orte {
		if idx, err := strconv.Atoi(k); err == nil {
			cs = append(cs, cand{idx, o, false})
		}
	}
	for k, o := range pr.Welt.Neu {
		cs = append(cs, cand{firstNewPlace + k, o, false})
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].idx < cs[j].idx })
	shipEnt := func(city string) (int, bool, bool) { // ship entrance, has a harbor object
		for _, c := range pr.Staedte {
			if c.Name != city {
				continue
			}
			hafen := false
			for _, o := range c.Objekte {
				if o.Typ == "hafen" {
					hafen = true
				}
			}
			for _, m := range c.Marken {
				if m.Typ == "eingang" && m.Schiff {
					return m.ID, hafen, true
				}
			}
		}
		return 0, false, false
	}
	var out []harbor
	done := map[string]bool{}
	// landing stages of their own first
	for _, c := range cs {
		o := c.o
		if o == nil || o.Geloescht || o.Ziel == nil || o.Ziel.Typ != "stadt" {
			continue
		}
		ent, _, ok := shipEnt(o.Ziel.Stadt)
		if ok && ent == o.Ziel.Eingang {
			out = append(out, harbor{place: c.idx, city: o.Ziel.Stadt, ent: ent})
			done[o.Ziel.Stadt] = true
		}
	}
	// then towns with a harbor by the sea: their own place
	for _, c := range cs {
		o := c.o
		if o == nil || o.Geloescht || o.Ziel == nil || o.Ziel.Typ != "stadt" || done[o.Ziel.Stadt] {
			continue
		}
		if ent, hafen, ok := shipEnt(o.Ziel.Stadt); ok && hafen {
			out = append(out, harbor{place: c.idx, city: o.Ziel.Stadt, ent: ent})
			done[o.Ziel.Stadt] = true
		}
	}
	// the sea side of each place; none: no harbor
	cols, _ := worldCols(r)
	var keep []harbor
	for _, h := range out {
		x, z, ok := worldPlacePos(r, h.place)
		for _, c := range cs {
			if c.idx == h.place && c.o.X != nil && c.o.Z != nil { // moved in the project
				x, z, ok = *c.o.X, *c.o.Z, true
			}
		}
		if !ok || cols == nil {
			continue
		}
		if h.wx, h.wz, ok = seaSide(cols, x, z); ok {
			keep = append(keep, h)
		}
	}
	if len(keep) > 6 {
		keep = keep[:6]
	}
	for i := range keep {
		keep[i].arrival = shipArrFirst + i
	}
	return keep
}

// seaSide: the direction from (x, z) in which the sea lies (sea triangles,
// type 7, without walkable ground over them), if there is sea close by.
func seaSide(cols []*wmCol, x, z float64) (float64, float64, bool) {
	sea := func(px, pz float64) bool {
		found := false
		for _, c := range cols {
			n := int(le.Uint32(c.data))
			for k := 0; k < n; k++ {
				P, typ := c.tri(k)
				if _, in := triHeight(P, px, pz); !in {
					continue
				}
				if typ == 7 || typ == 13 || typ == 18 {
					found = true
				} else if !bridgeSqueeze[typ] {
					return false // walkable ground there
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
		for d := 6.0; d <= 18; d += 3 {
			if sea(x+dx*d, z+dz*d) {
				n++
			}
		}
		if n > best {
			bx, bz, best = dx, dz, n
		}
	}
	return bx, bz, best >= 3
}

// worldPlacePos: position of a world map instance.
func worldPlacePos(r *ROM, idx int) (float64, float64, bool) {
	raw := r.File(r.ByName["mapdata/wldmap/worldmap.narc"])
	names, files := narcNames(raw), narcFiles(raw)
	for i, n := range names {
		if n != "worldInst.bin" {
			continue
		}
		inst, err := lz40Decode(files[i])
		if err != nil {
			return 0, 0, false
		}
		p := 9
		cnt := int(le.Uint32(inst[5:]))
		for e := 0; e < cnt && p+12 <= len(inst); e++ {
			c := int(le.Uint32(inst[p+4:]))
			nl := int(le.Uint32(inst[p+8:]))
			p += 12 + nl
			for k := 0; k < c; k++ {
				if int(le.Uint32(inst[p:])) == idx {
					return fx(inst[p+8:]), fx(inst[p+16:]), true
				}
				p += 64
			}
			p += 4 + 5
		}
	}
	return 0, 0, false
}

// harborExits adds to every harbor town an exit just behind its ship
// entrance (on the water side) that leads to the ship arrival.
func (pr *Projekt) harborExits(r *ROM) {
	for _, h := range pr.harbors(r) {
		for ci := range pr.Staedte {
			c := &pr.Staedte[ci]
			if c.Name != h.city {
				continue
			}
			for _, m := range c.Marken {
				if m.Typ != "eingang" || m.ID != h.ent {
					continue
				}
				// facing: 0 = north (-z), 90 = east
				a := m.Dir * math.Pi / 180
				fx, fz := math.Sin(a), -math.Cos(a)
				c.Marken = append(c.Marken, PlanMark{Typ: "ausgang", ID: 190 + h.ent,
					X: m.X - fx*1.5, Z: m.Z - fz*1.5, W: 1 + math.Abs(fz), D: 1 + math.Abs(fx), Area: 3, Ent: h.arrival})
				// one cell deep, a cell away from the arrival place (arriving
				// on an exit cell would sail off at once)
				break
			}
		}
	}
}

// worldShipRange widens the world map's "on the ship" arrival range.
func worldShipRange(r *ROM) (int, error) {
	ofid := r.OvlFid[3]
	ov, err := lz40Decode(r.File(ofid))
	if err != nil {
		return 0, err
	}
	n := 0
	for o := 0; o+12 <= len(ov); o += 4 {
		w0 := le.Uint32(ov[o:])
		// mvn r0, #0x1f4 (or sub r0, rY, #0x1f8 with rY = 3) ;
		// add r0, rX, r0 ; cmp r0, #1. The copy that tells 501 from 502
		// (cmp r1) is left alone.
		if w0 != 0xE3E00F7D && w0&0xFFF0FFFF != 0xE2400F7E {
			continue
		}
		w1, w2 := le.Uint32(ov[o+4:]), le.Uint32(ov[o+8:])
		if w1&0xFFF0FFFF != 0xE0800000 || w2 != 0xE3500001 {
			continue
		}
		le.PutUint32(ov[o+8:], 0xE3500000|uint32(shipArrLast-501))
		n++
	}
	if n == 0 {
		return 0, errors.New("Weltkarte: Schiffs-Ankünfte nicht gefunden")
	}
	r.SetFile(ofid, lz40Encode(ov))
	return n, nil
}

// applyHarbors: world map side of the harbors (after the places are built).
func (pr *Projekt) applyHarbors(r *ROM, logf func(string, ...any)) error {
	hs := pr.harbors(r)
	if len(hs) > 6 {
		hs = hs[:6]
	}
	if len(hs) == 0 && len(r.seaRows) == 0 {
		return nil
	}
	n, err := worldShipRange(r)
	if err != nil {
		return err
	}
	ofid := r.OvlFid[3]
	ov, err := lz40Decode(r.File(ofid))
	if err != nil {
		return err
	}
	tab := int(le.Uint32(ov[0x38e4:])) - int(ML.FieldBase)
	arr := int(le.Uint32(ov[0x29a4:])) - int(ML.FieldBase)
	if tab < 0 || arr < 0 || tab >= len(ov) || arr >= len(ov) {
		return errors.New("Weltkarte: Tabellen nicht gefunden")
	}
	// the arrival table is copied behind the overlay with the new rows
	var at []byte
	walk := map[int][2]float64{}
	for q := arr; q+12 <= len(ov); q += 12 {
		if int16(le.Uint16(ov[q:])) == -1 {
			break
		}
		id := int(le.Uint16(ov[q:]))
		walk[id] = [2]float64{fx(ov[q+4:]), fx(ov[q+8:])}
		at = append(at, ov[q:q+12]...)
	}
	// entrance rows: copied, each harbor zone gets a row for the ship (facing: heading from the water to the land;
	// rows facing "any" are for walkers only, like Tonfon's)
	var tb [][]byte
	for q := tab; q+20 <= len(ov); q += 20 {
		if int16(le.Uint16(ov[q:])) == -1 {
			break
		}
		tb = append(tb, append([]byte(nil), ov[q:q+20]...))
	}
	r.noteOvl3Table(ov, len(tb))
	// tables moved behind the overlay before (new places) are rebuilt in place
	if tab != r.ovl3DeadOff && tab < arr && arr+len(at)+12 == len(ov) {
		ov = ov[:tab]
	}
	for _, h := range hs {
		zone := h.place + 40
		at0 := -1
		var area int
		for i, e := range tb {
			if int(le.Uint16(e)) == zone {
				if at0 < 0 {
					at0 = i
				}
				area = int(le.Uint16(e[16:]))
			}
		}
		if at0 < 0 {
			return fmt.Errorf("Hafen %s: Ort %d hat keinen Eingang auf der Weltkarte", h.city, h.place)
		}
		wx, wz := h.wx, h.wz
		face := uint16(math.Round(math.Atan2(-wx, -wz)/(2*math.Pi)*65536)) & 0xffff // heading to the land, like Tonfon (0xc000: sailing west)
		row := make([]byte, 20)
		le.PutUint16(row[0:], uint16(zone))
		le.PutUint16(row[4:], face)
		fxw(row[8:], harborBox)
		fxw(row[12:], harborBox)
		le.PutUint16(row[16:], uint16(area))
		le.PutUint16(row[18:], uint16(h.ent))
		// in front of the zone's own rows: a row facing "any" ends the
		// search for the ship (Tonfon keeps it last)
		tb = append(tb[:at0], append([][]byte{row}, tb[at0:]...)...)
		a := make([]byte, 12)
		le.PutUint16(a[0:], uint16(h.arrival))
		le.PutUint16(a[2:], uint16(zone))
		fxw(a[4:], wx*(2*harborBox+4)) // well outside the docking box
		fxw(a[8:], wz*(2*harborBox+4))
		at = append(at, a...)
		logf("  Hafen %s: das Schiff legt an Ort %d an (Richtung %#x, Ankunft %d)", h.city, h.place, face, h.arrival)
	}
	zones := []int{0x74}
	for _, h := range hs {
		zones = append(zones, h.place+40)
	}
	// sea links: transitions and landing places (sealinks.go)
	for _, sr := range r.seaRows {
		row := make([]byte, 20)
		le.PutUint16(row[0:], uint16(sr.zone))
		le.PutUint16(row[4:], sr.face)
		fxw(row[8:], sr.box)
		fxw(row[12:], sr.box)
		le.PutUint16(row[16:], 3)
		le.PutUint16(row[18:], uint16(sr.ent))
		at0 := len(tb)
		for i, e := range tb {
			if int(le.Uint16(e)) == sr.zone {
				at0 = i
				break
			}
		}
		tb = append(tb[:at0], append([][]byte{row}, tb[at0:]...)...)
		if sr.ent < footArrFirst {
			zones = append(zones, sr.zone)
		}
	}
	for _, sa := range r.seaArrs {
		a := make([]byte, 12)
		le.PutUint16(a[0:], uint16(sa.id))
		le.PutUint16(a[2:], uint16(sa.zone))
		fxw(a[4:], sa.dx)
		fxw(a[8:], sa.dz)
		at = append(at, a...)
	}
	var foot []int
	for _, sr := range r.seaRows {
		if sr.ent >= footArrFirst {
			foot = append(foot, sr.zone)
		}
	}
	if err := harborDockZones(&ov, zones, foot); err != nil {
		return err
	}
	if err := worldShipShow(r, &ov); err != nil {
		return err
	}
	for len(ov)%4 != 0 {
		ov = append(ov, 0)
	}
	tabAddr := int(ML.FieldBase) + len(ov)
	for _, e := range tb {
		ov = append(ov, e...)
	}
	term := make([]byte, 20)
	le.PutUint16(term, 0xffff)
	ov = append(ov, term...)
	le.PutUint32(ov[0x38e4:], uint32(tabAddr))
	at = append(at, 0xff, 0xff, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	for len(ov)%4 != 0 {
		ov = append(ov, 0)
	}
	addr := int(ML.FieldBase) + len(ov)
	ov = append(ov, at...)
	if len(ov) > ov3Space {
		return errors.New("Weltkarte: kein Platz für die Hafen-Ankünfte")
	}
	for k, d := range []int{0, 4, 8, 2} {
		le.PutUint32(ov[0x29a4+4*k:], uint32(addr+d))
	}
	r.SetFile(ofid, lz40Encode(ov))
	r.fixOvl(3, uint32(len(ov)), 0, -1)
	logf("  Schiffs-Ankünfte erweitert (%d Stellen)", n)
	return nil
}

// harborDockZones: on the ship the world map docks only at three zones
// (0x65, 0x67 Tonfon, 0x74): "cmp r7, #0x65; cmpne r7, #0x67; beq dock;
// cmp r7, #0x74; bne next". The last test jumps to added code that also
// accepts the harbor zones.
func harborDockZones(ovp *[]byte, zones []int, footZones []int) error {
	fa, err := (*ROM)(nil).followAddrs()
	if err != nil {
		return err
	}
	shipMode := fa.Party + 0x54 // save+0x2c42: 4 on the ship
	ov := *ovp
	at := -1
	for o := 0; o+20 <= len(ov); o += 4 {
		if le.Uint32(ov[o:]) == 0xE3570065 && le.Uint32(ov[o+4:]) == 0x13570067 &&
			le.Uint32(ov[o+8:])&0xFF000000 == 0x0A000000 && le.Uint32(ov[o+12:]) == 0xE3570074 &&
			le.Uint32(ov[o+16:])&0xFF000000 == 0x1A000000 {
			at = o
			break
		}
	}
	if at < 0 {
		return errors.New("Weltkarte: Anlege-Prüfung nicht gefunden")
	}
	target := func(o int) uint32 { // branch target of the instruction at file offset o
		off := int32(le.Uint32(ov[o:])<<8) >> 6
		return uint32(int32(ML.FieldBase) + int32(o) + 8 + off)
	}
	dock, next := target(at+8), target(at+16)
	for len(ov)%4 != 0 {
		ov = append(ov, 0)
	}
	code := ML.FieldBase + uint32(len(ov))
	a := &armAsm{base: code}
	for _, z := range zones {
		a.ldr(0, uint32(z))
		a.w(0xE1570000) // cmp r7, r0
		a.ldr(0, dock)
		a.w(0x012FFF10) // bxeq r0
	}
	// landing places: the party goes ashore on the world map itself, where
	// nothing ends the ship mode (a town's arrival does): end it here
	for _, z := range footZones {
		a.ldr(0, uint32(z))
		a.w(0xE1570000) // cmp r7, r0
		skip := a.branch(condNE)
		a.ldr(1, shipMode)
		a.w(0xE3A00000) // mov r0, #0
		a.w(0xE1C100B0) // strh r0, [r1]
		a.ldr(0, dock)
		a.w(0xE12FFF10) // bx r0
		a.here(skip)
	}
	a.ldr(0, next)
	a.w(0xE12FFF10) // bx r0
	b, err := a.bytes()
	if err != nil {
		return err
	}
	ov = append(ov, b...)
	// the "cmp r7, #0x74" becomes a branch to the added code
	off := (int32(code) - int32(ML.FieldBase+uint32(at+12)+8)) >> 2
	le.PutUint32(ov[at+12:], 0xEA000000|uint32(off)&0xFFFFFF)
	*ovp = ov
	return nil
}

// shipUsedFlag: set by Silver Dusk once the party has sailed (saved with
// the game); from then on the ship stays on the world map where it was left,
// like after story flag 0xb10. Missions get flags only below it.
const shipUsedFlag = 0x1d7f

// worldShipShow: the world map shows the party's ship only once story flag
// 0xb10 is set (the ship is the party's): "mov r0, #0xb10; bl FlagGet;
// cmp r0, #0; mov r0, r4; beq hide". A harbor or landing place lets the
// party sail before that, so the call goes to added code that also says
// yes when the party arrives on the ship (the game's ship arrivals and
// 500..shipArrLast) or is on it (ship mode 4) – and then sets shipUsedFlag –
// or when shipUsedFlag is set: the ship lies where the party left it.
func worldShipShow(r *ROM, ovp *[]byte) error {
	fa, err := r.followAddrs()
	if err != nil {
		return err
	}
	e, err := r.engine()
	if err != nil {
		return err
	}
	doorByte, _, err := r.stateAddrs(e)
	if err != nil {
		return err
	}
	usedByte := doorByte - doorFlagFirst/8 + shipUsedFlag/8
	usedBit := uint32(1) << (shipUsedFlag & 7)
	ov := *ovp
	at := -1
	for o := 0; o+20 <= len(ov); o += 4 {
		if le.Uint32(ov[o:]) == 0xE3A00EB1 && le.Uint32(ov[o+4:])&0xFF000000 == 0xEB000000 &&
			le.Uint32(ov[o+8:]) == 0xE3500000 && le.Uint32(ov[o+12:]) == 0xE1A00004 &&
			le.Uint32(ov[o+16:])&0xFF000000 == 0x0A000000 {
			at = o
			break
		}
	}
	if at < 0 {
		return errors.New("Weltkarte: Schiffs-Prüfung nicht gefunden")
	}
	off := int32(le.Uint32(ov[at+4:])<<8) >> 6
	flagGet := uint32(int32(ML.FieldBase) + int32(at+4) + 8 + off)
	for len(ov)%4 != 0 {
		ov = append(ov, 0)
	}
	code := ML.FieldBase + uint32(len(ov))
	a := &armAsm{base: code}
	a.w(0xE92D4000) // push {lr}
	a.bl(flagGet)   // r0 = 0xb10 still
	a.w(0xE3500000) // cmp r0, #0
	a.w(0x18BD8000) // popne {pc}
	a.ldr(1, fa.Party)
	a.w(0xE1D125B4) // ldrh r2, [r1, #0x54]: ship mode
	a.w(0xE3520004) // cmp r2, #4
	yes := a.branch(condEQ)
	a.w(0xE1D121B4) // ldrh r2, [r1, #0x14]: arrival
	var hits []int
	for _, id := range []uint32{0x12, 0xc8, 0x65, 0x74} {
		a.w(0xE3520000 | id) // cmp r2, #id
		hits = append(hits, a.branch(condEQ))
	}
	a.ldr(3, 500)
	a.w(0xE0523003)                           // subs r3, r2, r3
	a.w(0xE3530000 | uint32(shipArrLast-500)) // cmp r3, #n  (500..shipArrLast)
	ls := a.branch(0x9)                       // bls
	// not on the ship: shown when it was used before
	a.ldr(1, usedByte)
	a.w(0xE5D10000)           // ldrb r0, [r1]
	a.w(0xE2100000 | usedBit) // ands r0, r0, #bit
	a.w(0x13A00001)           // movne r0, #1
	a.w(0xE8BD8000)           // pop {pc}
	a.here(yes)
	for _, h := range hits {
		a.here(h)
	}
	a.here(ls)
	a.ldr(1, usedByte)
	a.w(0xE5D10000)           // ldrb r0, [r1]
	a.w(0xE3800000 | usedBit) // orr r0, r0, #bit
	a.w(0xE5C10000)           // strb r0, [r1]
	a.w(0xE3A00001)           // mov r0, #1
	a.w(0xE8BD8000)           // pop {pc}
	b, err := a.bytes()
	if err != nil {
		return err
	}
	ov = append(ov, b...)
	boff := (int32(code) - int32(ML.FieldBase+uint32(at+4)+8)) >> 2
	le.PutUint32(ov[at+4:], 0xEB000000|uint32(boff)&0xFFFFFF)
	*ovp = ov
	return nil
}
