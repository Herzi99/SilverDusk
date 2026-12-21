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
	"fmt"
	"math"
	"sort"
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
	getters [4]uint32 // 7 events, 6 people, 5 entrances, 12 trigger cells
	cells   []uint32
}

// findFuncTable finds the 40-function table of an area overlay.
func findFuncTable(ov []byte) int {
	// ARM functions are word aligned, Thumb ones have bit 0 set
	in := func(v uint32) bool {
		return v >= ML.FieldBase && v < ML.FieldBase+uint32(len(ov)) && (v&3 == 0 || v&1 == 1)
	}
	// code-like: an ARM instruction with condition "always" or a Thumb entry
	code := func(v uint32) bool {
		if v&1 == 1 {
			return true
		}
		return le.Uint32(ov[v-ML.FieldBase:])>>28 == 0xE
	}
	for o := 4; o+160 <= len(ov); o += 4 {
		ok := true
		for k := 0; k < 40 && ok; k++ {
			ok = in(le.Uint32(ov[o+4*k:]))
		}
		if !ok || in(le.Uint32(ov[o-4:])) {
			continue
		}
		n := 0
		for k := 0; k < 40; k++ {
			if code(le.Uint32(ov[o+4*k:])) {
				n++
			}
		}
		if n >= 30 { // not a table of data pointers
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
	if fn&1 != 0 { // Thumb: ldr rX, [pc, #imm8*4]
		start := int(fn&^1 - ML.FieldBase)
		limit := start + 0x200
		for o := start; o+2 <= len(ov) && o < limit; o += 2 {
			h := le.Uint16(ov[o:])
			if h&0xF800 != 0x4800 {
				continue
			}
			lit := int((ML.FieldBase+uint32(o)+4)&^3-ML.FieldBase) + int(h&0xFF)*4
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
		return out
	}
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
	if f, ok := r.ovlFixes[id]; ok { // changed earlier in this build
		d.ram = int(f.ram + f.bss)
	}
	for k, idx := range []int{7, 6, 5, 12} {
		d.getters[k] = le.Uint32(ov[d.vt+4*idx:])
	}
	d.events = getterTables(ov, d.getters[0])
	d.people = getterTables(ov, d.getters[1])
	d.ents = getterTables(ov, d.getters[2])
	d.cells = getterTables(ov, d.getters[3])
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
	for _, o := range r.ddOrte {
		if len(o.Figuren) == 0 && len(o.Szene) == 0 && len(o.Ausloeser) == 0 {
			continue
		}
		area, err := strconv.Atoi(strings.TrimPrefix(o.Ort, ddPrefix))
		if err != nil || !strings.HasPrefix(o.Ort, ddPrefix) {
			return fmt.Errorf("unbekannter Ort %q", o.Ort)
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
	// the training ground's entrance: its keeper offers practice battles
	// (European release only: Silver Dawn's window for the battle knows
	// the European game's memory)
	if ML.Code != "BO5P" {
		logf("  Trainingsgelände: eigene Übungskämpfe nur in der europäischen Fassung")
	}
	if ovl, _, err := r.ddAreaRow(trainingArea); err == nil && ML.Code == "BO5P" {
		if _, ok := byOvl[ovl]; !ok {
			order = append(order, ovl)
		}
		dup := false
		for _, a := range byOvl[ovl] {
			dup = dup || a == trainingArea
		}
		if !dup {
			byOvl[ovl] = append(byOvl[ovl], trainingArea)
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
	// new people of these areas (from the project)
	extraOf := map[int][]int{} // area -> indices into people
	for _, area := range areas {
		for _, o := range r.ddOrte {
			if o.Ort != ddPrefix+strconv.Itoa(area) {
				continue
			}
			for _, f := range o.Figuren {
				if f.Char < 8 || f.Char >= 0xffff {
					return fmt.Errorf("Gebiet %d: unbekannte Figur", area)
				}
				extraOf[area] = append(extraOf[area], len(people))
				people = append(people, f)
			}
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
	var arrive []mCase  // scenes on entering (DDOrt.Szene)
	var trigs trigBuilt // triggers (DDOrt.Ausloeser, ausloeser.go)
	var trigFiles []int // their scene files (-1: in the overlay)
	r.sceneFileUsed = false
	nTrig := 0
	trigCells := map[int][]areaCell{} // area -> trigger cells
	var trigAreas []int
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
		// msgL adds a message given per language, msg one for every language
		msgL := func(text langText) int {
			if base < 0 {
				if base, terr = r.textBase(first); terr != nil {
					base = -2
				}
				if r.areaTexts == nil {
					r.areaTexts = map[string][]langText{}
				}
			}
			n := base + len(r.areaTexts[first])
			r.areaTexts[first] = append(r.areaTexts[first], text.wrapped())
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
		mp, err := planMissions(r.missions, ddPrefix+strconv.Itoa(area), area, people, hcell, msgL, r.missionTexts())
		if err != nil {
			return err
		}
		if err := r.addBossPlan(mp, area, people, hcell, msgL); err != nil { // placed bosses (boss.go)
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
		for _, o := range r.ddOrte {
			if o.Ort != ddPrefix+strconv.Itoa(area) || len(o.Szene) == 0 {
				continue
			}
			sc, err := r.sceneScript(o.Szene, 0, func(id string) (int, error) {
				for _, q := range people {
					if q.ID == id {
						return q.Char, nil
					}
				}
				return 0, fmt.Errorf("scene: no person %q here", id)
			}, msgL, hcell)
			if err != nil {
				return err
			}
			// an arrival script fades the screen in itself, as the game's do
			// (0x27: -1, 0, frames)
			fade := make([]byte, 32)
			le.PutUint32(fade, 0x27)
			le.PutUint32(fade[4:], 0xffffffff)
			le.PutUint32(fade[12:], 30)
			sc = append(fade, sc...)
			sop, err := r.sceneOp(sc)
			if err != nil {
				return err
			}
			c := mCase{Ops: []mOp{sop}}
			if o.SzeneMerker > 0 && o.SzeneMerker < 0x2000 {
				c.Conds = []mCond{{Flag: o.SzeneMerker}}
				c.Ops = append([]mOp{{Kind: "flag", A: o.SzeneMerker}}, c.Ops...)
			}
			if o.SzeneNach > 0 && o.SzeneNach < 0x2000 {
				c.Conds = append(c.Conds, mCond{Flag: o.SzeneNach, Set: !o.SzeneNachAus})
			}
			// not from the start routine (the field is not up yet there: the
			// screen stays black), but from an arrival event row, as the game's
			// own scenes on entering are run (type 0x0d, below)
			arrive = append(arrive, c)
		}
		for _, o := range r.ddOrte {
			if o.Ort != ddPrefix+strconv.Itoa(area) || len(o.Ausloeser) == 0 {
				continue
			}
			floor, err := r.ddFloor(d, area)
			if err != nil {
				return err
			}
			tb, n, err := r.buildTriggers(o.Ausloeser, trigFirstID+nTrig, people, func(id string) (int, error) {
				for _, q := range people {
					if q.ID == id {
						return q.Char, nil
					}
				}
				return 0, fmt.Errorf("scene: no person %q here", id)
			}, msgL, floor)
			if err != nil {
				return fmt.Errorf("Gebiet %d: %v", area, err)
			}
			nTrig += n
			trigs.rows = append(trigs.rows, tb.rows...)
			trigs.scripts = append(trigs.scripts, tb.scripts...)
			for _, sc := range tb.scripts {
				id := -1
				if len(sc) >= sceneFileThreshold {
					if id, err = r.addSceneFile(sc); err != nil {
						return err
					}
					r.sceneFileUsed = true
				}
				trigFiles = append(trigFiles, id)
			}
			start = append(tb.start, start...) // first: they let the others run too
			if len(tb.cells) > 0 {
				trigCells[area] = append(trigCells[area], tb.cells...)
				if len(trigCells[area]) == len(tb.cells) {
					trigAreas = append(trigAreas, area)
				}
			}
		}
		if area == trainingArea {
			if k, ok := charIdx[trainingKeeper]; ok {
				cs, en := trainingCases(people[k], hcell, msgL)
				cases[k] = append(cs, cases[k]...)
				ents = append(ents, en...)
			}
		}
		// new people: their texts as callback cases behind the mission cases
		for _, k := range extraOf[area] {
			f := people[k]
			if len(f.Szene) > 0 { // a scene when talked to (szene.go)
				sc, err := r.sceneScript(f.Szene, f.Char, func(id string) (int, error) {
					for _, q := range people {
						if q.ID == id {
							return q.Char, nil
						}
					}
					return 0, fmt.Errorf("scene: no person %q here", id)
				}, msgL, hcell)
				if err != nil {
					return err
				}
				sop, err := r.sceneOp(sc)
				if err != nil {
					return err
				}
				cases[k] = append(cases[k], mCase{Ops: []mOp{sop}})
			}
			if sh, ok := r.figScript(f); ok { // a merchant: the game's shop script, run as a scene's
				cases[k] = append(cases[k], mCase{Ops: []mOp{{Kind: "scene", Data: shopScript(sh)}}})
			}
			if f.Funktion != nil { // an own inn or healer (funktion.go)
				fc, err := r.funktionCases(f, msgL)
				if err != nil {
					return err
				}
				cases[k] = append(cases[k], fc...)
			}
			for _, v := range f.Varianten {
				if strings.TrimSpace(v.Text) == "" || v.Flag <= 0 || v.Flag >= 0x2000 {
					continue
				}
				cases[k] = append(cases[k], mCase{Conds: []mCond{{Flag: v.Flag, Set: v.Gesetzt}}, Ops: append([]mOp{{Kind: "msg", A: msgL(r.lt(v.Text, v.Tr["text"]))}}, v.Danach...)})
			}
			if strings.TrimSpace(f.Text) != "" {
				cases[k] = append(cases[k], mCase{Ops: []mOp{{Kind: "msg", A: msgL(r.lt(f.Text, f.Tr["text"]))}}})
			}
		}
		if base == -2 {
			return terr
		}
	}
	if len(cases) == 0 && len(extraOf) == 0 && len(start) == 0 && len(arrive) == 0 && len(trigs.rows) == 0 {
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
	// the loader of scene files (szenendatei.go)
	if r.sceneFileUsed {
		f, err := r.fileFns()
		if err != nil {
			return err
		}
		at := ML.FieldBase + uint32(len(ov))
		c, err := loaderCode(e, f, at)
		if err != nil {
			return err
		}
		ov = append(ov, c...)
		e.Loader = at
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
			var orig []mCase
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
				orig = append(orig, mCase{Conds: conds, Ops: []mOp{{Kind: "row", A: int(ML.FieldBase) + o}}})
			}
			cs = append(cs, orig...)
			cs = fillOriginal(cs, orig)
			at := ML.FieldBase + uint32(len(ov))
			c, err := callbackCode(e, at, cs)
			if err != nil {
				return err
			}
			ov = append(ov, c...)
			cbAddr[cbKey{k, ti}] = at
		}
	}
	// scenes on entering: one callback, run by an arrival row (type 0x0d,
	// param the entrance) for each entrance of the area
	var arriveAt uint32
	var entNrs []int
	if len(arrive) > 0 {
		seen := map[int]bool{}
		for _, t := range d.ents {
			for o := d.at(t); o+32 <= len(d.ov) && le.Uint32(d.ov[o:]) != 0xffff; o += 32 {
				if n := int(le.Uint32(d.ov[o:])); !seen[n] && n < 0x8000 {
					seen[n] = true
					entNrs = append(entNrs, n)
				}
			}
		}
		if len(entNrs) == 0 {
			return fmt.Errorf("Gebiet %d: keine Eingänge gefunden (Szene beim Betreten geht dort nicht)", areas[0])
		}
		arriveAt = ML.FieldBase + uint32(len(ov))
		c, err := callbackCode(e, arriveAt, arrive)
		if err != nil {
			return err
		}
		ov = append(ov, c...)
	}
	// new event tables: our rows first
	newEv := make([]uint32, len(d.events))
	for ti, t := range d.events {
		newEv[ti] = ML.FieldBase + uint32(len(ov))
		for _, n := range entNrs {
			row := make([]byte, 16)
			le.PutUint32(row[0:], 0x0d)
			le.PutUint16(row[4:], uint16(n))
			if len(arrive) == 1 && len(arrive[0].Conds) == 1 {
				// the row itself only while the flag is clear, so that the
				// area's own arrival rows still run once the scene was seen
				le.PutUint16(row[6:], uint16(arrive[0].Conds[0].Flag))
			}
			le.PutUint16(row[8:], 0xffff)
			le.PutUint16(row[10:], 2)
			le.PutUint32(row[12:], arriveAt)
			ov = append(ov, row...)
		}
		for _, ev := range trigs.rows {
			ov = append(ov, ev.bytes()...)
		}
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
	// new people: extended copies of the people tables that lie on the
	// area's map (tables of other maps of the overlay stay as they are)
	var oldPe, newPe []uint32
	for _, area := range areas {
		ks := extraOf[area]
		if len(ks) == 0 {
			continue
		}
		floor, col, err := r.ddFloorCol(d, area)
		if err != nil {
			return err
		}
		var rows, scripts []byte
		type pend struct{ row, script int }
		var fix []pend
		for _, k := range ks {
			f := people[k]
			row := make([]byte, 24)
			le.PutUint32(row[0:], uint32(f.Char)|figFlag(f)<<16)
			walks := charWalks(r, f.Char) // walks, or gets the WALK of a look-alike (walklend.go)
			switch {
			case !walks:
			case len(f.Weg) > 0:
				pts := [][3]float64{{f.X, floor(f.X, f.Z), f.Z}}
				for _, q := range f.Weg {
					pts = append(pts, [3]float64{q[0], floor(q[0], q[1]), q[1]})
				}
				wait := f.Warte
				if wait <= 0 {
					wait = 60
				}
				fix = append(fix, pend{len(rows), len(scripts)})
				scripts = append(scripts, walkScript(pts, wait)...)
			case f.Laeuft:
				le.PutUint32(row[4:], 2)
			}
			fxw(row[8:], f.X)
			fxw(row[12:], floor(f.X, f.Z))
			fxw(row[16:], f.Z)
			le.PutUint32(row[20:], planGameDir(f.Dir)|0x10000|0x2000000)
			rows = append(rows, row...)
		}
		sAt := ML.FieldBase + uint32(len(ov))
		ov = append(ov, scripts...)
		for _, fx := range fix {
			le.PutUint32(rows[fx.row+4:], sAt+uint32(fx.script))
		}
		for _, t := range d.people {
			ps := d.peopleRows(t)
			on := 0
			for _, p := range ps {
				if _, _, ok := floorAt(col, p.X, p.Y, p.Z); ok {
					on++
				}
			}
			if len(ps) > 0 && on*2 < len(ps) {
				continue
			}
			if len(ps)+len(ks) > 64 {
				return fmt.Errorf("Gebiet %d: zu viele Figuren (höchstens 64 an einem Ort)", area)
			}
			oldPe = append(oldPe, t)
			newPe = append(newPe, ML.FieldBase+uint32(len(ov)))
			for _, p := range ps {
				ov = append(ov, d.ov[p.off:p.off+24]...)
			}
			ov = append(ov, rows...)
			term := make([]byte, 24)
			le.PutUint32(term, 0xffff)
			ov = append(ov, term...)
		}
	}
	if len(oldPe) > 0 {
		code, at, err := swapStub(d.getters[1], oldPe, newPe)
		if err != nil {
			return err
		}
		ov = append(ov, code...)
		le.PutUint32(ov[d.vt+4*6:], at)
	}
	if len(trigs.rows) > 0 {
		// the triggers' scripts, given by a new script function (slot 11)
		if ov, err = appendTrigScriptsFiles(ov, d.vt+4*11, trigs.rows, trigs.scripts, trigFiles, e.Loader); err != nil {
			return err
		}
	}
	if len(trigAreas) > 0 {
		oldC, newC, err := r.ddTrigCells(d, &ov, trigAreas, trigCells)
		if err != nil {
			return err
		}
		code, at, err := swapStub(d.getters[3], oldC, newC)
		if err != nil {
			return err
		}
		ov = append(ov, code...)
		le.PutUint32(ov[d.vt+4*12:], at)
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
		return fmt.Errorf("Gebiet %d: zu viele Missionen, Szenen, neue Figuren oder Truhen für diesen Ort (Platz im Speicher reicht nicht: %d Bytes mehr, als frei sind)", areas[0], len(ov)-ddFieldLimit)
	}
	r.SetFile(r.OvlFid[ovl], lz40Encode(ov))
	r.fixOvl(ovl, uint32(len(ov)), 0, -1)
	n := 0
	for _, ks := range extraOf {
		n += len(ks)
	}
	logf("  Gebiet %v: %d Personen mit Missionen oder Texten, %d neue Figuren; Speicher %d von %d Bytes", areas, len(persons), n, len(ov)-d.ram, ddFieldLimit-d.ram)
	return nil
}

// ddFloorCol: the floor height of an area's map at x, z, and its collision.
func (r *ROM) ddFloorCol(d *ddOverlay, area int) (func(x, z float64) float64, *ColFile, error) {
	folder, err := r.ddAreaFolder(area)
	if err != nil {
		return nil, nil, err
	}
	col, err := r.LoadCol(folder)
	if err != nil {
		return nil, nil, err
	}
	// the floor the area's own people stand on, so that a figure in a
	// room under a gallery or beside stairs is not put on the floor above
	hint := math.NaN()
	var ys []float64
	for _, t := range d.people {
		for _, p := range d.peopleRows(t) {
			if _, _, ok := floorAt(col, p.X, p.Y, p.Z); ok {
				ys = append(ys, p.Y)
			}
		}
	}
	if len(ys) > 0 {
		sort.Float64s(ys)
		hint = ys[len(ys)/2]
	}
	return func(x, z float64) float64 {
		y, _, ok := floorAt(col, x, hint, z)
		if !ok {
			y, _, _ = floorAt(col, x, math.NaN(), z)
		}
		return y
	}, col, nil
}

func (r *ROM) ddFloor(d *ddOverlay, area int) (func(x, z float64) float64, error) {
	f, _, err := r.ddFloorCol(d, area)
	return f, err
}

// ddTrigCells writes new trigger cell tables behind the overlay: for every
// cell table of the overlay that lies on a trigger's map (most of its
// cells stand on that map's floor), the triggers' cells first, then the
// table's own. An overlay without cell tables gets one for the triggers'
// maps (its function then returns 0, which the swap turns into ours).
func (r *ROM) ddTrigCells(d *ddOverlay, ov *[]byte, areas []int, byArea map[int][]areaCell) (old, nw []uint32, err error) {
	rows := func(t uint32) []int {
		var out []int
		for o := d.at(t); o+20 <= len(d.ov) && len(out) < 1024; o += 20 {
			if le.Uint32(d.ov[o+12:]) == 0 && le.Uint32(d.ov[o+16:]) == 0 {
				break
			}
			out = append(out, o)
		}
		return out
	}
	cellBytes := func(cs []areaCell) []byte {
		var b []byte
		for _, c := range cs {
			row := make([]byte, 20)
			fxw(row[0:], c.X)
			fxw(row[4:], c.Y)
			fxw(row[8:], c.Z)
			le.PutUint32(row[12:], c.Attr)
			le.PutUint32(row[16:], c.ID)
			b = append(b, row...)
		}
		return b
	}
	extra := map[uint32][]areaCell{}
	for _, area := range areas {
		_, col, err := r.ddFloorCol(d, area)
		if err != nil {
			return nil, nil, err
		}
		for _, t := range d.cells {
			rs := rows(t)
			on := 0
			for _, o := range rs {
				if _, _, ok := floorAt(col, fx32(d.ov, o), fx32(d.ov, o+4), fx32(d.ov, o+8)); ok {
					on++
				}
			}
			if len(rs) == 0 || on*2 >= len(rs) || len(d.cells) == 1 {
				extra[t] = append(extra[t], byArea[area]...)
			}
		}
	}
	for len(*ov)%4 != 0 {
		*ov = append(*ov, 0)
	}
	for _, t := range d.cells {
		cs, ok := extra[t]
		if !ok {
			continue
		}
		old = append(old, t)
		nw = append(nw, ML.FieldBase+uint32(len(*ov)))
		*ov = append(*ov, cellBytes(cs)...)
		for _, o := range rows(t) {
			*ov = append(*ov, d.ov[o:o+20]...)
		}
		*ov = append(*ov, make([]byte, 20)...)
	}
	if len(old) == 0 {
		// no table of the overlay lies on the map (or it has none)
		var all []areaCell
		for _, a := range areas {
			all = append(all, byArea[a]...)
		}
		old = append(old, 0)
		nw = append(nw, ML.FieldBase+uint32(len(*ov)))
		*ov = append(*ov, cellBytes(all)...)
		*ov = append(*ov, make([]byte, 20)...)
	}
	return old, nw, nil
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
	if f, ok := r.ovlFixes[id]; ok {
		f.ram = uint32(len(ov)) // a second change of the same overlay: keep bss and source
		r.ovlFixes[id] = f
	} else {
		ovt := le.Uint32(r.Data[0x50:])
		e := r.Data[ovt+uint32(32*id):]
		r.fixOvl(id, uint32(len(ov)), le.Uint32(e[12:]), -1)
	}
	return nil
}

// ddAreaFolder: the map folder of an area (mapdata/flmap/<folder>).
func (r *ROM) ddAreaFolder(area int) (string, error) {
	a9, _, err := r.arm9Dec()
	if err != nil {
		return "", err
	}
	ov0, err := r.overlay(0)
	if err != nil {
		return "", err
	}
	ro := ML.AreaTab + 12*area
	if area < 0 || ro+12 > len(a9) {
		return "", fmt.Errorf("area %d does not exist", area)
	}
	mapNr := int(le.Uint16(a9[ro+6:]))
	if mapNr >= mapCount {
		return "", fmt.Errorf("area %d has no map", area)
	}
	v := int(int32(le.Uint32(ov0[ML.MapTabs[".col"]+4*mapNr:])))
	if v <= 0 {
		return "", fmt.Errorf("area %d has no map", area)
	}
	n := r.Names[v+mapFileFidBase]
	if i := strings.LastIndex(n, "/"); i > 0 {
		n = n[:i]
	}
	return strings.TrimPrefix(n, "mapdata/flmap/"), nil
}

// ddMapPerson: a person who already stands in one of Dark Dawn's places.
type ddMapPerson struct {
	Char int     `json:"char"`
	X    float64 `json:"x"`
	Z    float64 `json:"z"`
	Dir  float64 `json:"dir"`
	Move string  `json:"move"`
}

type ddMapInfo struct {
	Area   int           `json:"area"`
	Folder string        `json:"folder"`
	PNG    []byte        `json:"png"`
	Bounds Bounds        `json:"bounds"`
	People []ddMapPerson `json:"people"`
	// Frei: bytes left in the area's overlay before the shop overlays
	// (ddFieldLimit), for what the project adds there (triggers, scenes)
	Frei int `json:"frei"`
	// Tabellen: what copying the area's event tables takes (every scene
	// or person added needs them), Zellen: its trigger cell tables (for
	// triggers), Eingaenge: entrances (a scene on entering has a row for
	// each in every event table)
	Tabellen  int `json:"tabellen"`
	Zellen    int `json:"zellen"`
	Eingaenge int `json:"eingaenge"`
	Ereignis  int `json:"ereignisTabellen"`
	// Begehbar: where there is floor, one character per map unit from
	// (X0, Z0): '1' floor, '0' none (the story builder's checks)
	Begehbar *ddWalk `json:"begehbar,omitempty"`
}

type ddWalk struct {
	X0   int      `json:"x0"`
	Z0   int      `json:"z0"`
	Rows []string `json:"rows"`
}

// ddMapData: a top view of an area's map and the people of the overlay's
// people tables that stand on it (tables of other maps lie elsewhere).
func ddMapData(r *ROM, area int) (*ddMapInfo, error) {
	folder, err := r.ddAreaFolder(area)
	if err != nil {
		return nil, err
	}
	png, b, err := RenderMapTop(r, folder, 1024)
	if err != nil {
		return nil, err
	}
	out := &ddMapInfo{Area: area, Folder: folder, PNG: png, Bounds: b}
	ovl, _, err := r.ddAreaRow(area)
	if err != nil {
		return nil, err
	}
	d, err := r.loadDDOverlay(ovl)
	if err != nil {
		return out, nil
	}
	c, err := r.LoadCol(folder)
	if err != nil {
		return out, nil
	}
	seen := map[[3]int]bool{}
	for _, t := range d.people {
		ps := d.peopleRows(t)
		on := 0
		for _, p := range ps {
			if _, _, ok := floorAt(c, p.X, p.Y, p.Z); ok {
				on++
			}
		}
		if on*2 < len(ps) {
			continue
		}
		for _, p := range ps {
			k := [3]int{p.Char, int(p.X * 16), int(p.Z * 16)}
			if p.Char < 8 || seen[k] {
				continue
			}
			seen[k] = true
			out.People = append(out.People, ddMapPerson{Char: p.Char, X: p.X, Z: p.Z, Dir: gameDirDeg(p.Dir), Move: ddMoveKind(p.Move)})
		}
	}
	out.Frei = ddFieldLimit - d.ram
	for _, t := range d.events {
		out.Tabellen += 16 * (len(d.eventRows(t)) + 1)
	}
	out.Ereignis = len(d.events)
	for _, t := range d.cells {
		for o := d.at(t); o+20 <= len(d.ov) && !(le.Uint32(d.ov[o+12:]) == 0 && le.Uint32(d.ov[o+16:]) == 0); o += 20 {
			out.Zellen += 20
		}
		out.Zellen += 20
	}
	for _, t := range d.ents {
		for o := d.at(t); o+32 <= len(d.ov) && le.Uint32(d.ov[o:]) != 0xffff; o += 32 {
			out.Eingaenge++
		}
	}
	out.Begehbar = ddWalkGrid(c, b)
	return out, nil
}

// ddWalkGrid: the cells of the map's top view that have floor.
func ddWalkGrid(c *ColFile, b Bounds) *ddWalk {
	if b.Scale <= 0 {
		return nil
	}
	span := float64(b.Size) / b.Scale
	x0, z0 := int(math.Floor(b.MinX)), int(math.Floor(-b.MinY))
	n := int(math.Ceil(span)) + 1
	if n > 400 {
		return nil
	}
	cells := map[[2]int]bool{}
	for _, t := range c.Tris {
		if t.N.Y < 0.5 {
			continue
		}
		mnx, mxx := math.Min(t.V[0].X, math.Min(t.V[1].X, t.V[2].X)), math.Max(t.V[0].X, math.Max(t.V[1].X, t.V[2].X))
		mnz, mxz := math.Min(t.V[0].Z, math.Min(t.V[1].Z, t.V[2].Z)), math.Max(t.V[0].Z, math.Max(t.V[1].Z, t.V[2].Z))
		for i := int(math.Floor(mnx)); i <= int(math.Floor(mxx)); i++ {
			for j := int(math.Floor(mnz)); j <= int(math.Floor(mxz)); j++ {
				if cells[[2]int{i, j}] {
					continue
				}
				if pointInTri2(float64(i)+0.5, float64(j)+0.5, t.V) {
					cells[[2]int{i, j}] = true
				}
			}
		}
	}
	out := &ddWalk{X0: x0, Z0: z0}
	for j := 0; j < n; j++ {
		row := make([]byte, n)
		for i := range row {
			row[i] = '0'
			if cells[[2]int{x0 + i, z0 + j}] {
				row[i] = '1'
			}
		}
		out.Rows = append(out.Rows, string(row))
	}
	return out
}

// DDOrt: what the project adds to one of Dark Dawn's own places.
type DDOrt struct {
	Ort     string      `json:"ort"` // "dd:69"
	Figuren []PlanFigur `json:"figuren,omitempty"`
	Objekte []PlanObj   `json:"objekte,omitempty"`
	// Szene: a scene played when the party comes into the place (szene.go);
	// with SzeneMerker > 0 only while that story flag is clear (it is set
	// when the scene starts), so once
	Szene       []SzeneSchritt `json:"szene,omitempty"`
	SzeneMerker int            `json:"szeneMerker,omitempty"`
	// SzeneNach: the scene on entering only while this story flag is set
	// (SzeneNachAus: clear), for a story's scenes one after another
	SzeneNach    int  `json:"szeneNach,omitempty"`
	SzeneNachAus bool `json:"szeneNachAus,omitempty"`
	// Ausloeser: scenes that play when the party walks into a place of the
	// map (ausloeser.go)
	Ausloeser []Ausloeser `json:"ausloeser,omitempty"`
}

// buildDDObjects pastes the project's catalogue objects into the maps of
// Dark Dawn's own places (model and collision, like in own towns).
func (r *ROM) buildDDObjects(logf func(string, ...any)) error {
	a := &App{rom: r, buildUndo: map[string][]buildSnapshot{}}
	done := map[string]bool{}
	for i := range r.ddOrte {
		o := &r.ddOrte[i]
		// chests and puzzle objects: into the map's object list (the
		// chests' figures join the place's people, built with the missions)
		pp := &Plan{Objekte: o.Objekte}
		if err := r.chestFigures(pp); err != nil {
			return fmt.Errorf("%s: %w", o.Ort, err)
		}
		pp.splitRaetsel()
		o.Objekte = pp.Objekte
		o.Figuren = append(o.Figuren, pp.Figuren...)
		var objs []PlanObj
		for _, ob := range o.Objekte {
			if ob.Typ != "brunnen" && ob.Typ != "eigenhaus" {
				objs = append(objs, ob)
			}
		}
		if len(objs) == 0 && len(pp.Raetsel) == 0 {
			continue
		}
		area, err := strconv.Atoi(strings.TrimPrefix(o.Ort, ddPrefix))
		if err != nil {
			return fmt.Errorf("unbekannter Ort %q", o.Ort)
		}
		folder, err := r.ddAreaFolder(area)
		if err != nil {
			return err
		}
		if done[folder] {
			return fmt.Errorf("%s: zwei Orte teilen sich diese Karte; setze die Gebäude nur in einem davon", folder)
		}
		done[folder] = true
		col, err := r.LoadCol(folder)
		if err != nil {
			return err
		}
		floor := func(x, z float64) float64 {
			y, _, _ := floorAt(col, x, math.NaN(), z)
			return y
		}
		if len(objs) > 0 {
			if err := a.pasteProps(folder, objProps(objs, floor)); err != nil {
				return fmt.Errorf("%s: %w", folder, err)
			}
			if err := r.ddObjectHoles(folder, objs, floor); err != nil {
				return fmt.Errorf("%s: %w", folder, err)
			}
		}
		if err := r.vortexAnimFiles(folder, pp); err != nil {
			return fmt.Errorf("%s: %w", folder, err)
		}
		if err := a.placePuzzles(folder, pp, floor); err != nil {
			return fmt.Errorf("%s: %w", folder, err)
		}
		if err := a.placeFountains(folder, objs, floor); err != nil {
			return fmt.Errorf("%s: %w", folder, err)
		}
		if len(pp.Raetsel) > 0 { // opened chests: their frame routine (buildDDBarriers)
			r.ddBarriers = append(r.ddBarriers, ddBarrier{area: area, plan: pp, ground: floor})
		}
		if err := a.fitModelBox(folder); err != nil {
			return err
		}
		logf("  %s: %d Gebäude und Gegenstände, %d Truhen und Rätsel-Objekte", folder, len(objs), len(pp.Raetsel))
	}
	return nil
}

// ddBarrier: chests (and barriers) placed in one of Dark Dawn's areas.
type ddBarrier struct {
	area   int
	plan   *Plan
	ground func(x, z float64) float64
}

// buildDDBarriers wraps the frame routine (function 3) of the areas' overlays
// so an opened chest shows its open lid, like in built towns (schalter.go).
// Runs after the missions, which also change these overlays.
func (r *ROM) buildDDBarriers(logf func(string, ...any)) error {
	if len(r.ddBarriers) == 0 {
		return nil
	}
	e, err := r.engine()
	if err != nil {
		return err
	}
	_, cur, err := r.stateAddrs(e)
	if err != nil {
		return err
	}
	for _, b := range r.ddBarriers {
		ovl, _, err := r.ddAreaRow(b.area)
		if err != nil {
			return err
		}
		d, err := r.loadDDOverlay(ovl)
		if err != nil {
			return err
		}
		ov := append([]byte(nil), d.ov...)
		for len(ov) < d.ram {
			ov = append(ov, 0)
		}
		ov, err = appendBarriersAt(ov, d.vt+4*3, &barrierGuard{Cur: cur, Area: b.area}, e, b.plan, b.ground)
		if err == nil {
			ov, err = appendVortexes(ov, d.vt+4*3, &barrierGuard{Cur: cur, Area: b.area}, e, b.plan, b.ground)
		}
		if err != nil {
			return fmt.Errorf("Gebiet %d: %w", b.area, err)
		}
		if len(ov) > ddFieldLimit {
			return fmt.Errorf("Gebiet %d: zu viele Truhen und Rätsel-Objekte für diesen Ort (Platz im Speicher reicht nicht)", b.area)
		}
		r.SetFile(r.OvlFid[ovl], lz40Encode(ov))
		r.fixOvl(ovl, uint32(len(ov)), 0, -1)
		logf("  Gebiet %d: Truhen bleiben offen", b.area)
	}
	return nil
}

// ddObjectHoles gives the catalogue objects in a place of Dark Dawn their
// collision: the floor under them is cut out and its new rim made a wall
// (ColFile.CutHole), as big as in built towns (kB.block), at least a cell
// for a trunk. Doors lead nowhere here (doors are made for built towns),
// so buildings with doors are closed too.
func (r *ROM) ddObjectHoles(folder string, objs []PlanObj, floor func(x, z float64) float64) error {
	col, err := r.LoadCol(folder)
	if err != nil {
		return err
	}
	n := 0
	for _, o := range objs {
		b, ok := kB[o.Typ]
		if !ok || b.block <= 0 || o.raised() {
			continue
		}
		ax, az := (b.x0+b.x1)/2, (b.z0+b.z1)/2
		if b.ax != 0 || b.az != 0 {
			ax, az = b.ax, b.az
		}
		hw := math.Max((b.x1-b.x0)/2*b.block, 0.5)
		hd := math.Max((b.z1-b.z0)/2*b.block, 0.5)
		ox, oz := (b.x0+b.x1)/2-ax, (b.z0+b.z1)/2-az
		rot := o.Rot
		if !b.turn {
			rot = 0
		}
		sn, cs := math.Sincos(rot * math.Pi / 180)
		y := floor(o.X, o.Z)
		var poly []Vec
		for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			dx, dz := ox+d[0]*hw, oz+d[1]*hd
			poly = append(poly, Vec{o.X + dx*cs + dz*sn, y, o.Z - dx*sn + dz*cs})
		}
		n += col.CutHole(poly, y, 1)
	}
	if n > 0 {
		r.SaveCol(folder, col)
	}
	return nil
}

// sceneOp: a scene of a Dark Dawn place: in a file of its own when it is
// not tiny (szenendatei.go), else in the overlay.
func (r *ROM) sceneOp(sc []byte) (mOp, error) {
	if len(sc) < sceneFileThreshold {
		return mOp{Kind: "scene", Data: sc}, nil
	}
	id, err := r.addSceneFile(sc)
	if err != nil {
		return mOp{}, err
	}
	r.sceneFileUsed = true
	return mOp{Kind: "scenefile", A: id}, nil
}
