package main

// afterend.go: after the end of Dark Dawn (flag 0x711, set in a save made
// after the credits) the places cut off by the story's points of no return
// can be reached again. Before the end nothing changes.
//
// Each gate is a story flag the area code checks; in the post-game the check
// answers "not yet" so the area shows its earlier, open state.

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// pnrGate: in the area overlay of Folder, every flag check inside the code
// that loads Flag as a literal is wrapped (post-game: "clear").
type pnrGate struct {
	Name   string
	Folder string
	Flag   uint32
	Nth    int // only the Nth place that loads Flag (1-based, by address); 0 = all
}

var pnrGates = []pnrGate{
	// Konpa Cave, the room south of the pillar puzzle: the rock Blados's men
	// drop (0x8a4 cave-in started, 0x8a5 rock down) closes the way north to
	// Konpa Ruins, the Goma Range and Patcher's Place.
	{"Konpa-Höhle: Einsturz", "gnp_cave_b1f7", 0x8a5, 0},
	// Kaocho Palace: while 0x939 is set, the start routine puts an invisible
	// barrier at the foot of the stairs to the throne room (where the guards
	// stand). Only that check (the 2nd); the 1st belongs to a condition routine.
	{"Palast von Kaocho: Sperre vor der Treppe", "ccho_cas_1f1", 0x939, 2},
}

// pnrExit: in the area of Folder, the exit cell Cell leads elsewhere after the
// end (a row with flag 0x711|0x4000 before the original ones).
type pnrExit struct {
	Name      string
	Folder    string
	Cell      uint16
	Area, Ent int
	Typ       uint32 // row type: 9 exit cell (0 = 9), 5 door
	Face      uint16 // facing Matthew needs (0 = any)
}

var pnrExits = []pnrExit{
	// Konpa Cave: the rooms north of the cave-in (pillar pit, vine ledges)
	// can only be passed going south; coming back from Harapa the way north
	// leads out at Konpa Ruins on the Goma side (where the world map enters).
	{"Konpa-Höhle: Weg nach Norden", "gnp_cave_b1f7", 100, 45, 1, 0, 0},
	// Kaocho Palace: the throne room door (closed by flag 0x233 since the
	// story moved on); the guards step aside after the end (pnrMoves)
	{"Palast von Kaocho: Thronsaal", "ccho_cas_1f1", 40, 117, 1, 5, 0x8000},
}

// openAfterEnd applies the gates.
func (r *ROM) openAfterEnd(logf func(string, ...any)) error {
	e, err := r.engine()
	if err != nil {
		return err
	}
	for _, g := range pnrGates {
		n, err := r.applyPnrGate(e, g)
		if err != nil {
			return fmt.Errorf("%s: %v", g.Name, err)
		}
		logf("%s: nach dem Ende offen (%d Abfragen)", g.Name, n)
	}
	if err := r.applyPnrMoves(e, logf); err != nil {
		return err
	}
	for _, x := range pnrExits {
		if err := r.applyPnrExit(x); err != nil {
			return fmt.Errorf("%s: %v", x.Name, err)
		}
		logf("%s: nach dem Ende umgeleitet", x.Name)
	}
	if err := r.redirectEpilogueBelinsk(logf); err != nil {
		return err
	}
	if err := r.openEpilogueCastleOpera(logf); err != nil {
		return err
	}
	return nil
}

// openEpilogueCastleOpera makes the castle and opera reachable in the epilogue
// upper city (area 425). The door transition fires off the floor cell (0x901)
// the event references, but the epilogue keeps a closed door on the original
// cell tile so the player never steps onto it. A test proved the cell IS the
// trigger: moved to a reachable ground tile (y=0) it works. So move each door's
// trigger cell onto the walkable approach in front of the door at ground level,
// and bring the matching return entrances down to the ground too, so coming out
// of the castle does not strand the player up on the (no longer climbable)
// castle platform. The castle uses the main-hall door (cell 107 -> 213 ent 4),
// not the tower door (cell 104 -> ent 3).
func (r *ROM) openEpilogueCastleOpera(logf func(string, ...any)) error {
	const area = 425
	ovl, _, err := r.ddAreaRow(area)
	if err != nil {
		return err
	}
	d, err := r.loadDDOverlay(ovl)
	if err != nil {
		return err
	}
	ov := append([]byte(nil), d.ov...)
	setCell := func(id int, x, y, z float64) int {
		n := 0
		for o := 0; o+20 <= len(ov); o += 4 {
			if le.Uint32(ov[o+12:]) == 0x901 && int(le.Uint32(ov[o+16:])) == id {
				fxw(ov[o:], x)
				fxw(ov[o+4:], y)
				fxw(ov[o+8:], z)
				n++
			}
		}
		return n
	}
	// Both doors are reached off a floor cell (0x901) the event references.
	// The epilogue keeps a closed door on the original tile, so move each
	// trigger onto the walkable ground square in front of the real door. Use
	// single-tile cells 107 (castle) and 104 (opera): tests showed a one-tile
	// cell fires anywhere reachable, while the opera's own two-tile cell 105
	// never fires wherever it is put.
	c107 := setCell(107, -0.5, 0, 14.0) // castle approach (straight north)
	// send the castle trigger to the ground-floor main hall (212 ent 1), as
	// normal Belinsk does, not the upper-floor side door it has here
	castleMainHall := uint32(212) | uint32(1)<<16
	redir := 0
	for _, t := range d.events {
		for _, o := range d.eventRows(t) {
			if le.Uint32(ov[o:])&0xff == 9 && le.Uint16(ov[o+4:]) == 107 {
				le.PutUint32(ov[o+12:], castleMainHall)
				redir++
			}
		}
	}
	// the main hall (212) comes back to 425 ent 4/5; move those to the ground
	// south of the castle trigger so leaving does not strand or loop
	ents := 0
	for _, t := range d.ents {
		for o := d.at(t); o+32 <= len(ov) && le.Uint32(ov[o:]) != 0xffff; o += 32 {
			switch le.Uint32(ov[o:]) {
			case 4:
				fxw(ov[o+4:], -0.5)
				fxw(ov[o+8:], 0)
				fxw(ov[o+12:], 16.0)
				le.PutUint32(ov[o+16:], 0) // face south, away from the trigger
				ents++
			case 5:
				fxw(ov[o+4:], -6.5)
				fxw(ov[o+8:], 0)
				fxw(ov[o+12:], 16.0)
				le.PutUint32(ov[o+16:], 0)
				ents++
			}
		}
	}
	if c107 == 0 || redir == 0 || ents == 0 {
		return fmt.Errorf("Epilog-Belinsk: Schloss-Zellen nicht gefunden (107:%d redir:%d ents:%d)", c107, redir, ents)
	}
	logf("Epilog-Belinsk (425): Schloss (Haupthalle 212) erreichbar gemacht")
	return r.setOverlay(ovl, ov)
}

// redirectEpilogueBelinsk sends the exits and triggers of the epilogue Belinsk
// (area 424, brfn_town_1_ep) out to the world map (area 3, entrance 95 — the
// normal Belinsk world-map point). After the final battle the player is dropped
// into this epilogue town, where leaving normally runs the farewell cutscene
// that ends the game; here it leads into the restored world instead. Area 424
// only exists after the battle, so no flag gate is needed. The type-5 building
// doors are left intact. (Belinsk re-entry still loads the epilogue/eclipse
// variant — handled separately.)
func (r *ROM) redirectEpilogueBelinsk(logf func(string, ...any)) error {
	const area, toArea, toEnt = 424, 3, 95
	ovl, _, err := r.ddAreaRow(area)
	if err != nil {
		return err
	}
	d, err := r.loadDDOverlay(ovl)
	if err != nil {
		return err
	}
	ov := append([]byte(nil), d.ov...)
	param := uint32(toArea) | uint32(toEnt)<<16
	// The epilogue town has no world-map exit of its own; the player leaves by
	// a cutscene. Normal Belinsk (206) exits to the world map from floor cell
	// 101, which in this epilogue area is the south gate the player enters by.
	// So replace the ending cutscene (type 2, cell 51, flag 0x4503) with that
	// same gate exit, and leave the inner connections alone: walking up still
	// leads to the restored castle (425) and harbour, only the south gate
	// returns to the world map.
	done, gated := 0, 0
	for _, t := range d.events {
		for _, o := range d.eventRows(t) {
			typ := le.Uint32(d.ov[o:]) & 0xff
			cell := le.Uint16(d.ov[o+4:])
			flag := le.Uint16(d.ov[o+6:])
			act := le.Uint16(d.ov[o+10:])
			if typ == 2 && cell == 51 && flag == 0x4503 {
				le.PutUint32(ov[o:], 9)        // type 9 = floor exit (like 206)
				le.PutUint16(ov[o+4:], 101)    // the south gate cell
				le.PutUint16(ov[o+6:], 0)      // no flag
				le.PutUint16(ov[o+8:], 0xffff) // face
				le.PutUint16(ov[o+10:], 9)     // act = area transition
				le.PutUint32(ov[o+12:], param) // → world map
				done++
				continue
			}
			// The other unconditional scripted events of the epilogue (the
			// ending cutscene fires through them) must not run during the
			// after-end free roam. Gate them on 0x711 so they stay active in
			// the normal game but switch off once the game is finished.
			if flag == 0 && (typ == 2 || (typ == 4 && act == 3)) {
				le.PutUint16(ov[o+6:], uint16(flagAfterDD)) // active only while 0x711 is clear
				gated++
			}
		}
	}
	if done == 0 {
		return fmt.Errorf("Epilog-Belinsk: Endsequenz-Zeile (Tor) nicht gefunden")
	}
	logf("Epilog-Belinsk (424): Südtor → Weltkarte, Schloss/Hafen bleiben erreichbar (%d Skripte nach dem Ende aus)", gated)
	// Place the after-end arrival just inside the south gate (where the town
	// is entered), facing into town. The world-map row routes to entrance 19;
	// move that entrance from the town centre to the gate. The free corridor
	// runs from here north to the central cell, so there is room to walk.
	moved := false
	for _, t := range d.ents {
		for o := d.at(t); o+32 <= len(ov) && le.Uint32(ov[o:]) != 0xffff; o += 32 {
			if le.Uint32(ov[o:]) == 19 {
				fxw(ov[o+4:], -0.5)             // x: gate centre
				fxw(ov[o+8:], 0)                // y
				fxw(ov[o+12:], 17.5)            // z: just inside the south gate
				le.PutUint32(ov[o+16:], 0x8000) // face north, into town
				moved = true
			}
		}
	}
	if !moved {
		return fmt.Errorf("Epilog-Belinsk: Eingang 19 nicht gefunden")
	}
	logf("Epilog-Belinsk (424): Ankunft ans Südtor gelegt")
	return r.setOverlay(ovl, ov)
}

func (r *ROM) applyPnrExit(x pnrExit) error {
	area, err := r.areaOfFolder(x.Folder)
	if err != nil {
		return err
	}
	ovl, _, err := r.ddAreaRow(area)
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
	for len(ov)%4 != 0 {
		ov = append(ov, 0)
	}
	typ := x.Typ
	if typ == 0 {
		typ = 9
	}
	face := x.Face
	if face == 0 {
		face = 0xffff
	}
	done := 0
	for _, t := range d.events {
		rows := d.eventRows(t)
		has := false
		for _, o := range rows {
			if le.Uint32(d.ov[o:])&0xff == typ && le.Uint16(d.ov[o+4:]) == x.Cell {
				has = true
			}
		}
		if !has {
			continue
		}
		nt := ML.FieldBase + uint32(len(ov))
		row := make([]byte, 16)
		le.PutUint32(row[0:], typ)
		le.PutUint16(row[4:], x.Cell)
		le.PutUint16(row[6:], uint16(flagAfterDD)|flagSet)
		le.PutUint16(row[8:], face)
		le.PutUint16(row[10:], 9)
		le.PutUint32(row[12:], uint32(x.Area)|uint32(x.Ent)<<16)
		ov = append(ov, row...)
		for _, o := range rows {
			ov = append(ov, d.ov[o:o+16]...)
		}
		ov = append(ov, 0xff, 0xff, 0xff, 0xff, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
		// the getter's literal pool points at the new table
		g := int(d.getters[0]&^1 - ML.FieldBase)
		for o := g &^ 3; o+4 <= len(d.ov) && o < g+0x240; o += 4 {
			if le.Uint32(ov[o:]) == t {
				le.PutUint32(ov[o:], nt)
				done++
			}
		}
	}
	if done == 0 {
		return fmt.Errorf("Ausgang %d nicht gefunden", x.Cell)
	}
	return r.setOverlay(ovl, ov)
}

// areaOfTalkKey: the area of a key of the after-end texts, a map folder
// (its first area) or "folder@area" for one of several areas with the same
// folder (as tink: the village before and after a part of the story).
func (r *ROM) areaOfTalkKey(key string) (int, error) {
	name, num, ok := strings.Cut(key, "@")
	if !ok {
		return r.areaOfFolder(key)
	}
	a, err := strconv.Atoi(num)
	if err != nil {
		return 0, fmt.Errorf("Karte %s: Gebiet %q", name, num)
	}
	if f, err := r.ddAreaFolder(a); err != nil || f != name {
		return 0, fmt.Errorf("Gebiet %d ist nicht die Karte %s", a, name)
	}
	return a, nil
}

func (r *ROM) areaOfFolder(folder string) (int, error) {
	for a := 0; a < 470; a++ {
		if f, err := r.ddAreaFolder(a); err == nil && f == folder {
			return a, nil
		}
	}
	return 0, fmt.Errorf("Karte %s nicht gefunden", folder)
}

func (r *ROM) applyPnrGate(e engineFns, g pnrGate) (int, error) {
	area, err := r.areaOfFolder(g.Folder)
	if err != nil {
		return 0, err
	}
	ovl, _, err := r.ddAreaRow(area)
	if err != nil {
		return 0, err
	}
	return r.wrapGateOvl(e, ovl, g)
}

// wrapGateOvl: applyPnrGate on an overlay given by number.
func (r *ROM) wrapGateOvl(e engineFns, ovl int, g pnrGate) (int, error) {
	d, err := r.loadDDOverlay(ovl)
	if err != nil {
		return 0, err
	}
	ov := append([]byte(nil), d.ov...)
	// code ranges: from an "ldr rX, [pc, #n]" that loads the flag to its literal
	type span struct{ a, b int }
	var spans []span
	for o := 0; o+4 <= len(d.ov); o += 4 {
		w := le.Uint32(d.ov[o:])
		if w&0x0FFF0000 != 0x059F0000 { // ldr rX, [pc, #+imm]
			continue
		}
		lit := o + 8 + int(w&0xFFF)
		if lit+4 <= len(d.ov) && le.Uint32(d.ov[lit:]) == g.Flag {
			spans = append(spans, span{o, lit})
		}
	}
	if g.Nth > 0 {
		if g.Nth > len(spans) {
			return 0, fmt.Errorf("Abfrage %d von Merker %#x nicht gefunden", g.Nth, g.Flag)
		}
		spans = spans[g.Nth-1 : g.Nth]
	}
	if len(spans) == 0 {
		return 0, fmt.Errorf("Abfrage von Merker %#x nicht gefunden", g.Flag)
	}
	for len(ov) < d.ram {
		ov = append(ov, 0)
	}
	for len(ov)%4 != 0 {
		ov = append(ov, 0)
	}
	// helper: r0 = flag -> get(flag) && !get(0x711)
	at := ML.FieldBase + uint32(len(ov))
	a := &armAsm{base: at}
	a.w(0xE92D4010) // push {r4, lr}
	a.bl(e.FlagGet)
	a.w(0xE3500000) // cmp r0, #0
	a.w(0x08BD8010) // popeq {r4, pc}
	a.ldr(0, flagAfterDD)
	a.bl(e.FlagGet)
	a.w(0xE3500000) // cmp r0, #0
	a.w(0x03A00001) // moveq r0, #1
	a.w(0x13A00000) // movne r0, #0
	a.w(0xE8BD8010) // pop {r4, pc}
	code, err := a.bytes()
	if err != nil {
		return 0, err
	}
	ov = append(ov, code...)
	n := 0
	for _, s := range spans {
		for o := s.a; o < s.b; o += 4 {
			w := le.Uint32(ov[o:])
			if w&0x0F000000 != 0x0B000000 || w>>28 == 0xF {
				continue
			}
			pc := ML.FieldBase + uint32(o)
			off := int32(w<<8) >> 6
			if uint32(int32(pc)+8+off) != e.FlagGet {
				continue
			}
			no := (int32(at) - int32(pc+8)) >> 2
			le.PutUint32(ov[o:], w&0xFF000000|uint32(no)&0xFFFFFF)
			n++
			if g.Nth > 0 {
				break // only the call right after this load
			}
		}
	}
	if n == 0 {
		return 0, fmt.Errorf("keine Abfrage von Merker %#x im Code", g.Flag)
	}
	return n, r.setOverlay(ovl, ov)
}

// eclipseFlags: story flags that keep places in their Grave Eclipse state.
// 0x33: Harapa, Passaj, Kaocho, Ayuthay and their surroundings (area code and
// the world map's entrance rows check it).
var eclipseFlags = []uint32{0x33}

// eclipseOverAfterEnd: when the world map loads after the end of the game,
// the eclipse flags are cleared, so the towns show their state without the
// eclipse. Hooked into the world map overlay's start routine (function 2).
func (r *ROM) eclipseOverAfterEnd(logf func(string, ...any)) error {
	e, err := r.engine()
	if err != nil {
		return err
	}
	// 0xb0a (the eclipse has begun) also lays the purple veil over the
	// Ei-Jei region and keeps Kaocho's people in the palace. It stays as it
	// is elsewhere (Belinsk keeps its risen tower), so only the area code of
	// Konpa Ruins, Harapa, Passaj, Kaocho and Ayuthay reads it as clear,
	// and on the world map the checks that make the veil.
	var eiJei []int
	for o := 58; o <= 92; o++ {
		if o != 71 && o != 72 && o != 76 { // not area overlays of that region
			eiJei = append(eiJei, o)
		}
	}
	if err := r.wrapFlagsIn(append([]int{48}, eiJei...), []uint32{0xb0a}, logf); err != nil {
		return err
	}
	// the engine (ovl 0, always resident) reads 0xb0a to run the eclipse:
	// shadow-monster battles everywhere and the eclipse music. ovl 0 cannot
	// grow (its bss already reaches the area-overlay load address), so the
	// wrap stub goes into a run of free bytes inside it. After the end 0xb0a
	// reads clear there too, so battles and music go back to normal.
	if ov0, err := r.overlay(0); err == nil {
		gap, run := -1, 0
		for o := 0; o < len(ov0); o++ {
			if ov0[o] == 0 {
				if run++; run >= 96 && gap < 0 {
					gap = (o - run + 1 + 3) &^ 3 // first 4-aligned offset of the run
				}
			} else {
				run = 0
			}
		}
		if gap < 0 {
			return fmt.Errorf("Engine: keine freie Lücke in ovl0 für den Finsternis-Wrap")
		}
		n, err := r.wrapFlagGetsInPlace(e, 0, []uint32{0xb0a}, gap)
		if err != nil {
			return err
		}
		logf("Engine: Grabfinsternis-Kämpfe/Musik nach dem Ende aus (%d Abfragen)", n)
	} else {
		return err
	}
	// the world map: the purple veil around the risen Luna Tower goes, the
	// rest stays. 0xb0a is read four times there; the 3rd hides six objects
	// (0x42-0x47: drift_ice_a..f, the frozen sea) while it is clear, the
	// others make the veil.
	for _, nth := range []int{1, 2, 4} {
		if _, err := r.wrapGateOvl(e, 3, pnrGate{"Weltkarte: Schleier", "", 0xb0a, nth}); err != nil {
			return fmt.Errorf("Weltkarte: Schleier: %v", err)
		}
	}
	logf("Weltkarte: der lila Schleier ist nach dem Ende weg")
	ov, err := r.overlay(3)
	if err != nil {
		return err
	}
	vt := findFuncTable(ov)
	if vt < 0 {
		return fmt.Errorf("Weltkarte: Funktionstabelle nicht gefunden")
	}
	orig := le.Uint32(ov[vt+8:])
	for len(ov)%4 != 0 {
		ov = append(ov, 0)
	}
	at := ML.FieldBase + uint32(len(ov))
	a := &armAsm{base: at}
	a.w(0xE92D401F) // push {r0-r4, lr}
	a.ldr(0, flagAfterDD)
	a.bl(e.FlagGet)
	a.w(0xE3500000) // cmp r0, #0
	skip := a.branch(condEQ)
	for _, f := range eclipseFlags {
		a.ldr(0, f)
		a.bl(e.FlagClear)
	}
	a.here(skip)
	a.w(0xE8BD401F) // pop {r0-r4, lr}
	a.ldr(12, orig)
	a.w(0xE12FFF1C) // bx r12
	code, err := a.bytes()
	if err != nil {
		return err
	}
	ov = append(ov, code...)
	if len(ov) > ov3Space {
		return fmt.Errorf("Weltkarte: kein Platz mehr im Overlay (%#x von %#x)", len(ov), ov3Space)
	}
	le.PutUint32(ov[vt+8:], at)
	r.SetFile(r.OvlFid[3], lz40Encode(ov))
	r.fixOvl(3, uint32(len(ov)), 0, -1)
	logf("Grabfinsternis nach dem Ende vorbei (%d Merker)", len(eclipseFlags))
	return nil
}

// afterEndTalks: what the people of the places freed from the eclipse say
// after the end. Map folder (the first area of an area overlay) -> character
// -> text. The defaults are drafts; a project can change them (nachEndeTexte).
func afterEndTalks(override map[string]map[string]string) (map[string]map[string]string, error) {
	raw, err := modData.ReadFile("moddata/nachende_texte.json")
	if err != nil {
		return nil, err
	}
	t := map[string]map[string]string{}
	if err := json.Unmarshal(raw, &t); err != nil {
		return nil, err
	}
	for f, m := range override {
		if t[f] == nil {
			t[f] = map[string]string{}
		}
		for c, s := range m {
			if strings.TrimSpace(s) == "" {
				delete(t[f], c) // empty: the person keeps the game's own words
			} else {
				t[f][c] = s
			}
		}
	}
	return t, nil
}

// applyAfterEndTalks puts a talk row with flag 0x711 in front of each plain
// talk row (action 1) of these people, so after the end they say the new text.
func (r *ROM) applyAfterEndTalks(talks map[string]map[string]string, logf func(string, ...any)) error {
	var folders []string
	for f := range talks {
		folders = append(folders, f)
	}
	sort.Strings(folders)
	total := 0
	for _, folder := range folders {
		area, err := r.areaOfTalkKey(folder)
		if err != nil {
			return err
		}
		ovl, msgNr, err := r.ddAreaRow(area)
		if err != nil {
			return err
		}
		d, err := r.loadDDOverlay(ovl)
		if err != nil {
			return fmt.Errorf("%s: %v", folder, err)
		}
		if len(d.events) == 0 {
			return fmt.Errorf("%s: Gespräche nicht gefunden", folder)
		}
		first := r.Names[msgNr+mapFileFidBase]
		base, err := r.textBase(first)
		if err != nil {
			return err
		}
		if r.areaTexts == nil {
			r.areaTexts = map[string][]string{}
		}
		msgOf := map[uint16]uint32{}
		front := map[uint16]bool{} // "!id": before every talk row, also scripted ones
		var fresh []uint16         // "+id": a person who has no talk row at all
		for cs, text := range talks[folder] {
			prio := strings.HasPrefix(cs, "!")
			c, err := strconv.Atoi(strings.TrimLeft(cs, "!+"))
			if prio {
				front[uint16(c)] = true
			}
			if strings.HasPrefix(cs, "+") {
				fresh = append(fresh, uint16(c))
			}
			if err != nil {
				return fmt.Errorf("%s: Figur %q", folder, cs)
			}
			msgOf[uint16(c)] = uint32(base + len(r.areaTexts[first]))
			r.areaTexts[first] = append(r.areaTexts[first], wrapMsg(text))
		}
		ov := append([]byte(nil), d.ov...)
		for len(ov) < d.ram {
			ov = append(ov, 0)
		}
		for len(ov)%4 != 0 {
			ov = append(ov, 0)
		}
		g := int(d.getters[0]&^1 - ML.FieldBase)
		n := 0
		for _, t := range d.events {
			var rows []byte
			added := 0
			done := map[uint16]bool{}
			sort.Slice(fresh, func(i, j int) bool { return fresh[i] < fresh[j] })
			for _, c := range fresh {
				row := make([]byte, 16)
				le.PutUint32(row[0:], 4) // talk
				le.PutUint16(row[4:], c)
				le.PutUint16(row[6:], uint16(flagAfterDD)|flagSet)
				le.PutUint16(row[8:], 0xffff)
				le.PutUint16(row[10:], 1) // message
				le.PutUint32(row[12:], 0x2000000|msgOf[c])
				rows = append(rows, row...)
				added++
			}
			for _, o := range d.eventRows(t) {
				e := d.ov[o : o+16]
				if le.Uint32(e)&0xff == 4 && (le.Uint16(e[10:]) == 1 || front[le.Uint16(e[4:])] && !done[le.Uint16(e[4:])]) {
					if m, ok := msgOf[le.Uint16(e[4:])]; ok {
						row := append([]byte(nil), e...)
						le.PutUint16(row[6:], uint16(flagAfterDD)|flagSet)
						le.PutUint16(row[10:], 1) // message
						le.PutUint32(row[12:], 0x2000000|m)
						rows = append(rows, row...)
						added++
						if front[le.Uint16(e[4:])] {
							done[le.Uint16(e[4:])] = true // once, at the first row
						}
					}
				}
				rows = append(rows, e...)
			}
			if added == 0 {
				continue
			}
			nt := ML.FieldBase + uint32(len(ov))
			ov = append(ov, rows...)
			ov = append(ov, 0xff, 0xff, 0xff, 0xff, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
			for o := g &^ 3; o+4 <= len(d.ov) && o < g+0x240; o += 4 {
				if le.Uint32(ov[o:]) == t {
					le.PutUint32(ov[o:], nt)
				}
			}
			n += added
		}
		if n > 0 {
			if err := r.setOverlay(ovl, ov); err != nil {
				return err
			}
		}
		total += n
	}
	logf("  %d neue Sätze der Bewohner nach dem Ende", total)
	return nil
}

// pnrMove: after the end a person of an area stands elsewhere (shifted by
// DX, DZ, facing Dir in game units). The rows keep their order: talk rows
// may name people by their place in the table.
type pnrMove struct {
	Folder string
	Char   int
	DX, DZ float64
	Dir    uint32
	Hide   bool // gone after the end (the row's flag: shown only while 0x711 is clear)
}

var pnrMoves = []pnrMove{
	// Kaocho Palace: the two guards before the throne room are gone
	// (people rows carry a flag in their upper half: 0x093a / 0x4939 here)
	{"ccho_cas_1f1", 434, 0, 0, 0, true},
	{"ccho_cas_1f1", 435, 0, 0, 0, true},
	// the throne room: Lady Chalis (German: Jass) of the Tuaparang no longer stands beside
	// King Uwon after the end
	{"ccho_cas_2f1", 109, 0, 0, 0, true},
}

func (r *ROM) applyPnrMoves(e engineFns, logf func(string, ...any)) error {
	// grouped by overlay: several areas (floors) can share one overlay and
	// its people getter, which is hooked only once
	byOvl := map[int][]pnrMove{}
	var order []int
	for _, m := range pnrMoves {
		area, err := r.areaOfFolder(m.Folder)
		if err != nil {
			return err
		}
		ovl, _, err := r.ddAreaRow(area)
		if err != nil {
			return err
		}
		if byOvl[ovl] == nil {
			order = append(order, ovl)
		}
		byOvl[ovl] = append(byOvl[ovl], m)
	}
	for _, ovl := range order {
		folder := byOvl[ovl][0].Folder
		d, err := r.loadDDOverlay(ovl)
		if err != nil {
			return err
		}
		ov := append([]byte(nil), d.ov...)
		for len(ov) < d.ram {
			ov = append(ov, 0)
		}
		for len(ov)%4 != 0 {
			ov = append(ov, 0)
		}
		var from, to []uint32
		for _, t := range d.people {
			rows := d.peopleRows(t)
			hit := false
			for _, p := range rows {
				for _, m := range byOvl[ovl] {
					if p.Char == m.Char {
						hit = true
					}
				}
			}
			if !hit {
				continue
			}
			nt := ML.FieldBase + uint32(len(ov))
			for _, p := range rows {
				row := append([]byte(nil), d.ov[p.off:p.off+24]...)
				for _, m := range byOvl[ovl] {
					if p.Char == m.Char && m.Hide {
						le.PutUint32(row[0:], uint32(flagAfterDD)<<16|uint32(p.Char))
					} else if p.Char == m.Char {
						le.PutUint32(row[8:], uint32(int32(math.Round((p.X+m.DX)*4096))))
						le.PutUint32(row[16:], uint32(int32(math.Round((p.Z+m.DZ)*4096))))
						le.PutUint32(row[20:], le.Uint32(row[20:])&^0xffff|m.Dir)
					}
				}
				ov = append(ov, row...)
			}
			ov = append(ov, d.ov[d.at(t)+24*len(rows):d.at(t)+24*len(rows)+24]...) // end row
			from, to = append(from, t), append(to, nt)
		}
		if len(from) == 0 {
			return fmt.Errorf("%s: Figuren nicht gefunden", folder)
		}
		// people getter: after the end the moved tables
		at := ML.FieldBase + uint32(len(ov))
		a := &armAsm{base: at}
		a.w(0xE92D4010) // push {r4, lr}
		a.bl(d.getters[1])
		a.w(0xE1A04000) // mov r4, r0
		a.ldr(0, flagAfterDD)
		a.bl(e.FlagGet)
		a.w(0xE3500000) // cmp r0, #0
		a.w(0xE1A00004) // mov r0, r4
		a.w(0x08BD8010) // popeq {r4, pc}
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
		code, err := a.bytes()
		if err != nil {
			return err
		}
		ov = append(ov, code...)
		le.PutUint32(ov[d.vt+4*6:], at)
		if err := r.setOverlay(ovl, ov); err != nil {
			return err
		}
		logf("%s: %d Figuren stehen nach dem Ende woanders", folder, len(byOvl[ovl]))
	}
	return nil
}
