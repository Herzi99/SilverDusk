package main

// Missions in Dark Dawn's own places.
//
// An area overlay hands its tables to the game through a table of 40
// functions (index 2 start routine, 5 entrances, 6 people, 7 events). The
// people and event functions return one of a few fixed tables, chosen by map
// or story progress. For a place with mission steps the build:
//
//   - writes new event tables behind the overlay: one talk row per person of
//     the missions first (action 2: a callback), then the original rows;
//   - puts a new events function in the function table that calls the old one
//     and swaps the tables it returns for the new ones;
//   - lets each callback do the mission step that is open, or else run the
//     person's first matching original row through the game's own event
//     routine (so they say what they always say);
//   - for battles adds return entrances (entrance function swapped the same
//     way) and a start routine that runs the old one first.
//
// Persons are named by character number; event rows below 100 name an actor
// slot (8 + index in the people table) and count for that person when the
// slot holds them in every people table of the overlay.

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// DDPrefix: a mission step's Stadt for a Dark Dawn area ("dd:69"); FigurID
// is then "c<character>".
const ddPrefix = "dd:"

// ddFieldLimit: area overlays (with bss) must end before the shop overlays
// (EU 0x21f78c0, 0x9720 behind the field base).
const ddFieldLimit = 0x9720

type ddOverlay struct {
	id      int
	ov      []byte
	vt      int // file offset of function 0 of the table
	ram     int // file length + bss: where new data may start
	events  []uint32
	people  []uint32
	ents    []uint32
	getters [3]uint32 // 7 events, 6 people, 5 entrances
}

// findFuncTable finds the 40-function table of an area overlay.
func findFuncTable(ov []byte) int {
	in := func(v uint32) bool { return v >= ML.FieldBase && v < ML.FieldBase+uint32(len(ov)) && v&3 == 0 }
	for o := 4; o+160 <= len(ov); o += 4 {
		ok := true
		for k := 0; k < 40 && ok; k++ {
			ok = in(le.Uint32(ov[o+4*k:]))
		}
		if ok && !in(le.Uint32(ov[o-4:])) {
			return o
		}
	}
	return -1
}

// getterTables: the overlay addresses a short getter function loads from its
// literal pool (ARM code; stops at the first literal).
func getterTables(ov []byte, fn uint32) []uint32 {
	var out []uint32
	seen := map[uint32]bool{}
	start := int(fn - ML.FieldBase)
	limit := start + 0x200
	for o := start; o+4 <= len(ov) && o < limit; o += 4 {
		w := le.Uint32(ov[o:])
		// ldr rX, [pc, #imm] (up)
		if w&0x0F7F0000 == 0x051F0000 && w&0x00800000 != 0 {
			lit := o + 8 + int(w&0xFFF)
			if lit < limit {
				limit = lit
			}
			if lit+4 <= len(ov) {
				v := le.Uint32(ov[lit:])
				if v >= ML.FieldBase && v < ML.FieldBase+uint32(len(ov)) && !seen[v] {
					seen[v] = true
					out = append(out, v)
				}
			}
		}
	}
	return out
}

func (d *ddOverlay) at(addr uint32) int { return int(addr - ML.FieldBase) }

// eventRows: offsets of the rows of an event table (end: type -1).
func (d *ddOverlay) eventRows(t uint32) []int {
	var out []int
	for o := d.at(t); o+16 <= len(d.ov) && le.Uint32(d.ov[o:]) != 0xffffffff && len(out) < 512; o += 16 {
		out = append(out, o)
	}
	return out
}

type ddPerson struct {
	Char    int
	X, Y, Z float64
	Dir     uint32
	Move    uint32
	off     int // file offset of the row
}

// peopleRows: the persons of a people table (end: 0xffff).
func (d *ddOverlay) peopleRows(t uint32) []ddPerson {
	var out []ddPerson
	for o := d.at(t); o+24 <= len(d.ov) && le.Uint32(d.ov[o:]) != 0xffff && len(out) < 128; o += 24 {
		out = append(out, ddPerson{Char: int(le.Uint32(d.ov[o:]) & 0xffff), X: fx32(d.ov, o+8), Y: fx32(d.ov, o+12), Z: fx32(d.ov, o+16), Dir: le.Uint32(d.ov[o+20:]) & 0xffff, Move: le.Uint32(d.ov[o+4:]), off: o})
	}
	return out
}

// loadDDOverlay reads an area overlay and its tables.
func (r *ROM) loadDDOverlay(id int) (*ddOverlay, error) {
	ov, err := r.overlay(id)
	if err != nil {
		return nil, err
	}
	d := &ddOverlay{id: id, ov: ov}
	d.vt = findFuncTable(ov)
	if d.vt < 0 {
		return nil, fmt.Errorf("overlay %d: function table not found", id)
	}
	ovt := le.Uint32(r.Data[0x50:])
	e := r.Data[ovt+uint32(32*id):]
	d.ram = int(le.Uint32(e[8:]) + le.Uint32(e[12:]))
	for k, idx := range []int{7, 6, 5} {
		d.getters[k] = le.Uint32(ov[d.vt+4*idx:])
	}
	d.events = getterTables(ov, d.getters[0])
	d.people = getterTables(ov, d.getters[1])
	d.ents = getterTables(ov, d.getters[2])
	return d, nil
}

// ddAreaRow: overlay and text file number of an area.
func (r *ROM) ddAreaRow(area int) (ovl, msg int, err error) {
	a9, _, err := r.arm9Dec()
	if err != nil {
		return 0, 0, err
	}
	ro := ML.AreaTab + 12*area
	if area < 0 || ro+12 > len(a9) {
		return 0, 0, fmt.Errorf("area %d does not exist", area)
	}
	return int(le.Uint32(a9[ro:])), int(le.Uint16(a9[ro+4:])), nil
}

// buildDDMissions puts the mission steps that take place in Dark Dawn's own
// areas into their overlays.
func (r *ROM) buildDDMissions(logf func(string, ...any)) error {
	byOvl := map[int][]int{} // overlay -> areas
	var order []int
	for _, m := range r.missions {
		for _, s := range m.Schritte {
			if !strings.HasPrefix(s.Stadt, ddPrefix) {
				continue
			}
			area, err := strconv.Atoi(s.Stadt[len(ddPrefix):])
			if err != nil {
				return fmt.Errorf("mission %q: unknown place %q", m.Name, s.Stadt)
			}
			ovl, _, err := r.ddAreaRow(area)
			if err != nil {
				return err
			}
			if _, ok := byOvl[ovl]; !ok {
				order = append(order, ovl)
			}
			dup := false
			for _, a := range byOvl[ovl] {
				dup = dup || a == area
			}
			if !dup {
				byOvl[ovl] = append(byOvl[ovl], area)
			}
		}
	}
	if len(order) == 0 {
		return nil
	}
	e, err := r.engine()
	if err != nil {
		return err
	}
	for _, ovl := range order {
		if err := r.buildDDOverlay(e, ovl, byOvl[ovl], logf); err != nil {
			return err
		}
	}
	return nil
}

func (r *ROM) buildDDOverlay(e engineFns, ovl int, areas []int, logf func(string, ...any)) error {
	d, err := r.loadDDOverlay(ovl)
	if err != nil {
		return err
	}
	if len(d.events) == 0 || len(d.people) == 0 {
		return fmt.Errorf("Gebiet %d: Personen oder Gespräche nicht gefunden", areas[0])
	}
	// the persons: every character of the people tables
	var people []PlanFigur
	charIdx := map[int]int{}
	for _, t := range d.people {
		for _, p := range d.peopleRows(t) {
			if _, ok := charIdx[p.Char]; ok || p.Char < 8 {
				continue
			}
			charIdx[p.Char] = len(people)
			people = append(people, PlanFigur{ID: fmt.Sprintf("c%d", p.Char), Char: p.Char, X: p.X, Z: p.Z, Dir: gameDirDeg(p.Dir)})
		}
	}
	heightOf := map[[2]float64]float64{}
	for _, t := range d.people {
		for _, p := range d.peopleRows(t) {
			heightOf[[2]float64{p.X, p.Z}] = p.Y
		}
	}
	// slot k holds the same character in every people table?
	slotChar := map[int]int{}
	for k := 0; k < 64; k++ {
		c := -1
		for _, t := range d.people {
			ps := d.peopleRows(t)
			if k >= len(ps) {
				c = -2
				break
			}
			if c == -1 {
				c = ps[k].Char
			} else if c != ps[k].Char {
				c = -2
			}
		}
		if c >= 0 {
			slotChar[8+k] = c
		}
	}
	// mission cases per person, from every area that uses this overlay
	cases := map[int][]mCase{}
	var ents []areaEntrance
	var start []mCase
	for _, area := range areas {
		_, msgNr, err := r.ddAreaRow(area)
		if err != nil {
			return err
		}
		if msgNr == 0 {
			return fmt.Errorf("Gebiet %d hat keine Texte; dort gehen keine Missionen", area)
		}
		first := r.Names[msgNr+mapFileFidBase]
		base := -1
		var terr error
		msg := func(text string) int {
			if base < 0 {
				if base, terr = r.textBase(first); terr != nil {
					base = -2
				}
				if r.areaTexts == nil {
					r.areaTexts = map[string][]string{}
				}
			}
			n := base + len(r.areaTexts[first])
			r.areaTexts[first] = append(r.areaTexts[first], wrapMsg(text))
			return n
		}
		hcell := func(x, z float64) float64 {
			best, bd := 0.0, 1e9
			for k, y := range heightOf {
				if dd := (k[0]-x)*(k[0]-x) + (k[1]-z)*(k[1]-z); dd < bd {
					best, bd = y, dd
				}
			}
			return best
		}
		mp, err := planMissions(r.missions, ddPrefix+strconv.Itoa(area), area, people, hcell, msg, r.missionItems())
		if err != nil {
			return err
		}
		if base == -2 {
			return terr
		}
		for k, cs := range mp.cases {
			cases[k] = append(cases[k], cs...)
		}
		ents = append(ents, mp.ents...)
		start = append(start, mp.start...)
	}
	if len(cases) == 0 {
		return nil
	}
	if len(ents) > 0 && len(d.ents) == 0 {
		return fmt.Errorf("Gebiet %d: Eingänge nicht gefunden (Kämpfe gehen dort nicht)", areas[0])
	}
	// new data behind the overlay's bss
	ov := append([]byte(nil), d.ov...)
	for len(ov) < d.ram {
		ov = append(ov, 0)
	}
	for len(ov)%4 != 0 {
		ov = append(ov, 0)
	}
	// entrance tables with the battle returns (their rows get Matthew's
	// position when a battle starts)
	e.EntRows = map[int][]uint32{}
	newEn := make([]uint32, len(d.ents))
	if len(ents) > 0 {
		for ti, t := range d.ents {
			var cam uint32
			var rows []byte
			for o := d.at(t); o+32 <= len(d.ov) && le.Uint32(d.ov[o:]) != 0xffff; o += 32 {
				if cam == 0 {
					cam = le.Uint32(d.ov[o+20:])
				}
				rows = append(rows, d.ov[o:o+32]...)
			}
			newEn[ti] = ML.FieldBase + uint32(len(ov))
			for _, en := range ents {
				row := make([]byte, 32)
				le.PutUint32(row[0:], uint32(en.Nr))
				fxw(row[4:], en.X)
				fxw(row[8:], en.Y)
				fxw(row[12:], en.Z)
				le.PutUint32(row[16:], en.Dir)
				le.PutUint32(row[20:], cam)
				e.EntRows[en.Nr] = append(e.EntRows[en.Nr], newEn[ti]+uint32(len(rows)))
				rows = append(rows, row...)
			}
			term := make([]byte, 32)
			le.PutUint32(term, 0xffff)
			ov = append(ov, append(rows, term...)...)
		}
	}
	// callbacks: per person and event table (the fallback rows differ)
	type cbKey struct{ person, table int }
	cbAddr := map[cbKey]uint32{}
	var persons []int
	for k := range cases {
		persons = append(persons, k)
	}
	sortInts(persons)
	for ti, t := range d.events {
		for _, k := range persons {
			cs := append([]mCase(nil), cases[k]...)
			ch := people[k].Char
			for _, o := range d.eventRows(t) {
				if le.Uint32(d.ov[o:])&0xff != 4 {
					continue
				}
				id := int(le.Uint16(d.ov[o+4:]))
				if id != ch && slotChar[id] != ch {
					continue
				}
				var conds []mCond
				if f := le.Uint16(d.ov[o+6:]); f != 0 && f != 0xffff {
					conds = []mCond{{Flag: int(f & 0x3fff), Set: f&flagSet != 0}}
				}
				cs = append(cs, mCase{Conds: conds, Ops: []mOp{{Kind: "row", A: int(ML.FieldBase) + o}}})
			}
			at := ML.FieldBase + uint32(len(ov))
			c, err := callbackCode(e, at, cs)
			if err != nil {
				return err
			}
			ov = append(ov, c...)
			cbAddr[cbKey{k, ti}] = at
		}
	}
	// new event tables: our rows first
	newEv := make([]uint32, len(d.events))
	for ti, t := range d.events {
		newEv[ti] = ML.FieldBase + uint32(len(ov))
		for _, k := range persons {
			row := make([]byte, 16)
			le.PutUint32(row[0:], 4)
			le.PutUint16(row[4:], uint16(people[k].Char))
			le.PutUint16(row[8:], 0xffff)
			le.PutUint16(row[10:], 2)
			le.PutUint32(row[12:], cbAddr[cbKey{k, ti}])
			ov = append(ov, row...)
		}
		for _, o := range d.eventRows(t) {
			ov = append(ov, d.ov[o:o+16]...)
		}
		ov = append(ov, 0xff, 0xff, 0xff, 0xff, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	}
	swapStub := func(orig uint32, from, to []uint32) ([]byte, uint32, error) {
		at := ML.FieldBase + uint32(len(ov))
		a := &armAsm{base: at}
		a.w(0xE92D4010) // push {r4, lr}
		a.bl(orig)
		var outs []int
		for i := range from {
			a.ldr(1, from[i])
			a.w(0xE1500001) // cmp r0, r1
			nx := a.branch(condNE)
			a.ldr(0, to[i])
			outs = append(outs, a.branch(condAL))
			a.here(nx)
		}
		for _, o := range outs {
			a.here(o)
		}
		a.w(0xE8BD8010) // pop {r4, pc}
		b, err := a.bytes()
		return b, at, err
	}
	code, at, err := swapStub(d.getters[0], d.events, newEv)
	if err != nil {
		return err
	}
	ov = append(ov, code...)
	le.PutUint32(ov[d.vt+4*7:], at)
	if len(ents) > 0 {
		code, at, err := swapStub(d.getters[2], d.ents, newEn)
		if err != nil {
			return err
		}
		ov = append(ov, code...)
		le.PutUint32(ov[d.vt+4*5:], at)
	}
	if len(start) > 0 {
		orig := le.Uint32(d.ov[d.vt+4*2:])
		at := ML.FieldBase + uint32(len(ov))
		c, err := initCode(e, at, orig, start)
		if err != nil {
			return err
		}
		ov = append(ov, c...)
		le.PutUint32(ov[d.vt+4*2:], at)
	}
	if len(ov) > ddFieldLimit {
		return errors.New(fmt.Sprintf("Gebiet %d: zu viele Missionen für diesen Ort (Platz im Speicher reicht nicht)", areas[0]))
	}
	r.SetFile(r.OvlFid[ovl], lz40Encode(ov))
	r.fixOvl(ovl, uint32(len(ov)), 0, -1)
	logf("  Gebiet %v: %d Personen mit Missionen", areas, len(persons))
	return nil
}

// gameDirDeg turns a game direction (0 south, 0x4000 east) into the
// editor's degrees (0 north, 90 east).
func gameDirDeg(g uint32) float64 {
	deg := float64(g&0xffff) / 65536 * 360
	v := 180 - deg
	for v < 0 {
		v += 360
	}
	for v >= 360 {
		v -= 360
	}
	return v
}

func sortInts(a []int) {
	for i := 1; i < len(a); i++ {
		for j := i; j > 0 && a[j] < a[j-1]; j-- {
			a[j], a[j-1] = a[j-1], a[j]
		}
	}
}

// ddPlaceInfo: a Dark Dawn area for the editor: its map folder and the
// characters of its people tables.
type ddPlaceInfo struct {
	Area  int    `json:"area"`
	Map   string `json:"map"`
	Chars []int  `json:"chars"`
	// Moves: how each person moves in the game ("steht", "umher", "weg")
	Moves map[int]string `json:"moves"`
}

func ddMoveKind(v uint32) string {
	switch {
	case v == 2:
		return "umher"
	case v >= ML.FieldBase:
		return "weg"
	}
	return "steht"
}

// ddPlacesData lists the areas whose people can be given mission steps.
func ddPlacesData(r *ROM) ([]ddPlaceInfo, error) {
	a9, _, err := r.arm9Dec()
	if err != nil {
		return nil, err
	}
	ov0, err := r.overlay(0)
	if err != nil {
		return nil, err
	}
	test := map[int]bool{}
	for _, s := range townSlots {
		test[s.Area] = true
	}
	for a := 448; a <= 463; a++ {
		test[a] = true
	}
	cache := map[int]*ddOverlay{}
	var out []ddPlaceInfo
	for area := 0; ; area++ {
		ro := ML.AreaTab + 12*area
		if ro+12 > len(a9) || area > 600 {
			break
		}
		if test[area] {
			continue
		}
		ovl, msg, mapNr := int(le.Uint32(a9[ro:])), int(le.Uint16(a9[ro+4:])), int(le.Uint16(a9[ro+6:]))
		if msg == 0 || ovl <= 0 || ovl > 600 || mapNr >= mapCount {
			continue
		}
		if _, ok := r.OvlFid[ovl]; !ok {
			continue
		}
		d, ok := cache[ovl]
		if !ok {
			d, _ = r.loadDDOverlay(ovl)
			cache[ovl] = d
		}
		if d == nil || len(d.events) == 0 {
			continue
		}
		seen := map[int]bool{}
		var chars []int
		moves := map[int]string{}
		for _, t := range d.people {
			for _, p := range d.peopleRows(t) {
				if p.Char >= 8 && !seen[p.Char] {
					seen[p.Char] = true
					chars = append(chars, p.Char)
					moves[p.Char] = ddMoveKind(p.Move)
				}
			}
		}
		if len(chars) == 0 {
			continue
		}
		folder := ""
		if v := int(int32(le.Uint32(ov0[ML.MapTabs[".col"]+4*mapNr:]))); v > 0 {
			n := r.Names[v+mapFileFidBase]
			if i := strings.LastIndex(n, "/"); i > 0 {
				n = n[:i]
			}
			folder = strings.TrimPrefix(n, "mapdata/flmap/")
		}
		out = append(out, ddPlaceInfo{Area: area, Map: folder, Chars: chars, Moves: moves})
	}
	return out, nil
}

// DDBewegung changes how a person of one of Dark Dawn's own places moves:
// "steht" stands, "umher" walks around near its place. Every person with
// that character in the place's overlay gets it.
type DDBewegung struct {
	Ort      string `json:"ort"` // "dd:69"
	Char     int    `json:"char"`
	Bewegung string `json:"bewegung"`
}

// applyDDMoves writes the movement settings into the people tables.
func (r *ROM) applyDDMoves(ms []DDBewegung, logf func(string, ...any)) error {
	byOvl := map[int][]DDBewegung{}
	var order []int
	for _, m := range ms {
		if !strings.HasPrefix(m.Ort, ddPrefix) {
			continue
		}
		area, err := strconv.Atoi(m.Ort[len(ddPrefix):])
		if err != nil {
			return fmt.Errorf("unbekannter Ort %q", m.Ort)
		}
		ovl, _, err := r.ddAreaRow(area)
		if err != nil {
			return err
		}
		if _, ok := byOvl[ovl]; !ok {
			order = append(order, ovl)
		}
		byOvl[ovl] = append(byOvl[ovl], m)
	}
	for _, ovl := range order {
		d, err := r.loadDDOverlay(ovl)
		if err != nil {
			return err
		}
		n := 0
		for _, m := range byOvl[ovl] {
			var v uint32
			switch m.Bewegung {
			case "steht":
				v = 0
			case "umher":
				v = 2
			default:
				return fmt.Errorf("%s: unbekannte Bewegung %q", m.Ort, m.Bewegung)
			}
			for _, t := range d.people {
				for _, p := range d.peopleRows(t) {
					if p.Char == m.Char {
						le.PutUint32(d.ov[p.off+4:], v)
						n++
					}
				}
			}
		}
		if n == 0 {
			continue
		}
		if err := r.setOverlay(ovl, d.ov); err != nil {
			return err
		}
	}
	return nil
}

// setOverlay stores a changed overlay of the same size.
func (r *ROM) setOverlay(id int, ov []byte) error {
	r.SetFile(r.OvlFid[id], lz40Encode(ov))
	if _, ok := r.ovlFixes[id]; !ok {
		ovt := le.Uint32(r.Data[0x50:])
		e := r.Data[ovt+uint32(32*id):]
		r.fixOvl(id, uint32(len(ov)), le.Uint32(e[12:]), -1)
	}
	return nil
}
