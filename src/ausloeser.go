package main

// Triggers (Auslöser): a scene that plays when the party walks into a place
// of the map, in own towns and rooms as in Dark Dawn's own places.
//
// The game does this with its trigger cells. An area overlay lists them
// through its function 12: 20-byte rows (fx32 x, y, z, u8 shape, u8 event
// type, s16 flag, s16 id, u16 more), ended by a row of shape 0. ovl0
// 0x21471a8 (EU) finds the cell under Matthew: shape 1 is the square of one
// map unit around its point (cells sit on halves, 7.5 covers 7 to 8), within
// half a unit of its height; the flag works as an event row's (the cell
// counts only while it is clear, with 0x4000 only while it is set; 0
// always). The event type is 9 for an exit, 3 for something to search, 2 for
// a step-on trigger. While Matthew walks, the field (ovl0 0x214bc00) looks
// up the event row of type 2 with the cell's id that is active (its flag
// and facing fit, 0x2147e84) and asks for it (0x21673b8, the slot of type
// 2); the field's event routine then runs the row as it runs the rows of
// talking and exits (16 bytes: type, id, flag, facing, action, param).
// Tüftlers Laden (area 23) has four step-on triggers of its own (ids
// 0x5a–0x5d, active while flag 0x833 is set).
//
// A trigger of the project is a set of step-on cells (all cells whose
// middle lies in its circle) and a type 2 row with action 3: a script of
// the overlay by number (the overlay's function 11 gives its address, the
// build puts the trigger's scripts in front of it), run by the game's script
// routine as the game's own triggers and scenes on entering are. (A scene
// run from a callback of the row, action 2, as for people who are talked
// to, works for talking but not here: after the scene the field stays
// locked, or shows a tutorial word, depending on the row's id; the step-on
// path is deeper in the event thread's stack.)
//
// Every trigger has a story flag (Merker): the row is active only while it
// is clear, and the script sets it first, so the field does not ask for the
// row again while the scene plays or Matthew stands in the circle.
//
//   - "einmal" (once): the flag stays set, so the scene plays one time, also
//     after saving and loading.
//   - "immer" (every time): a ring of cells around the circle, whose row is
//     active only while the flag is set, clears it again when the party
//     walks out, and so does the area's start routine (the party may leave
//     the circle through a door); the scene plays each time the party comes
//     into the circle.
//
// A condition (Bedingung) on another story flag lets story patches chain
// scenes: it is the flag of the trigger's cells, so the cells count only
// while that flag is set (or clear). Setzt sets one more flag when the scene
// has played.

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// Ausloeser is a trigger of a town, room or Dark Dawn place.
type Ausloeser struct {
	ID string `json:"id,omitempty"`
	// Figur: the trigger lies around this person of the place (X, Z are
	// then where the person stands)
	Figur string  `json:"figur,omitempty"`
	X     float64 `json:"x"`
	Z     float64 `json:"z"`
	// Radius in map units (cells whose middle lies within it); 0: 1.5
	Radius float64 `json:"radius,omitempty"`
	// Modus: "einmal" (once, the default) or "immer" (every time)
	Modus string `json:"modus,omitempty"`
	// Merker: the trigger's story flag (set while it has played; for "immer"
	// until the party leaves the circle)
	Merker int `json:"merker,omitempty"`
	// Bedingung: plays only while this story flag is set (BedingungAus:
	// only while it is clear); 0 = always
	Bedingung    int  `json:"bedingung,omitempty"`
	BedingungAus bool `json:"bedingungAus,omitempty"`
	// Setzt: a story flag set when the scene has played (for the next
	// trigger of a story)
	Setzt int            `json:"setzt,omitempty"`
	Szene []SzeneSchritt `json:"szene,omitempty"`
}

// trigFirstID: the first id of the project's trigger cells; the game's own
// event ids stay below 0x400 (talk rows name characters up to about 0x3e7).
const trigFirstID = 0x7a00

// trigKind: a step-on cell (type 2 event rows).
const trigKind = 0x201

func (a *Ausloeser) once() bool { return a.Modus != "immer" }

// trigOnLoad: the Modus of a trigger that plays each time its area starts
// (without the ring of "immer"); only the story builder's test uses it.
const trigOnLoad = "laden"

func (a *Ausloeser) radius() float64 {
	if a.Radius <= 0 {
		return 1.5
	}
	return math.Min(a.Radius, 12)
}

// at: where the trigger lies (on its person when it has one).
func (a *Ausloeser) at(people []PlanFigur) (float64, float64, error) {
	if a.Figur == "" {
		return a.X, a.Z, nil
	}
	for _, f := range people {
		if f.ID == a.Figur {
			return f.X, f.Z, nil
		}
	}
	return 0, 0, fmt.Errorf("Auslöser: keine Figur %q", a.Figur)
}

// trigCells: the step-on cells of a trigger around x, z (cell middles on
// halves; at least the cell under the point).
func trigCells(x, z, radius float64, id uint32, floor func(x, z float64) float64) []areaCell {
	var out []areaCell
	r := math.Max(radius, 0.5)
	for cx := math.Floor(x-r) + 0.5; cx <= x+r; cx++ {
		for cz := math.Floor(z-r) + 0.5; cz <= z+r; cz++ {
			if math.Hypot(cx-x, cz-z) > r {
				continue
			}
			out = append(out, areaCell{cx, floor(cx, cz), cz, trigKind, id})
		}
	}
	if len(out) == 0 {
		cx, cz := math.Floor(x)+0.5, math.Floor(z)+0.5
		out = append(out, areaCell{cx, floor(cx, cz), cz, trigKind, id})
	}
	return out
}

// trigRow: the event row of a trigger: action 3, its script by number.
func (a *Ausloeser) trigRow(id uint16) areaEvent {
	return areaEvent{Type: 2, ID: id, Flag: uint16(a.Merker), Facing: -1, Action: 3, Param: uint32(id)}
}

// rearmRow: the row of an every-time trigger's ring (active while the flag
// is set).
func (a *Ausloeser) rearmRow(id uint16) areaEvent {
	return areaEvent{Type: 2, ID: id, Flag: uint16(a.Merker) | flagSet, Facing: -1, Action: 3, Param: uint32(id)}
}

// cellKind: the kind of the trigger's cells, with the condition as their
// flag.
func (a *Ausloeser) cellKind() uint32 {
	k := uint32(trigKind)
	if a.Bedingung > 0 && a.Bedingung < 0x2000 {
		f := uint32(a.Bedingung)
		if !a.BedingungAus {
			f |= flagSet
		}
		k |= f << 16
	}
	return k
}

// bytes: the 16-byte event row.
func (e areaEvent) bytes() []byte {
	row := make([]byte, 16)
	le.PutUint32(row[0:], e.Type)
	le.PutUint16(row[4:], e.ID)
	le.PutUint16(row[6:], e.Flag)
	le.PutUint16(row[8:], uint16(e.Facing))
	le.PutUint16(row[10:], e.Action)
	le.PutUint32(row[12:], e.Param)
	return row
}

// flagCmd: the script command that sets (0x5f) or clears (0x60) a flag.
func flagCmd(set bool, flag int) []byte {
	c := make([]byte, 32)
	op := uint32(0x60)
	if set {
		op = 0x5f
	}
	le.PutUint32(c, op)
	le.PutUint32(c[8:], uint32(flag))
	return c
}

// scriptEnd: the end of a script (a command of zeros, szene.go)
var scriptEnd = make([]byte, 32)

// scriptEndAt: the offset of a script's end command (-1: none).
func scriptEndAt(sc []byte) int {
	for o := 0; o+32 <= len(sc); o += 32 {
		if le.Uint32(sc[o:]) == 0 {
			return o
		}
	}
	return -1
}

// trigScript: the trigger's script: its flag first, the scene, then the
// flag of Setzt.
func (a *Ausloeser) trigScript(scene []byte) ([]byte, error) {
	if a.Merker <= 0 || a.Merker >= 0x2000 {
		return nil, errors.New("Auslöser ohne Merker")
	}
	if a.Bedingung >= 0x2000 {
		return nil, errors.New("Auslöser: falscher Merker in der Bedingung")
	}
	end := scriptEndAt(scene)
	if end < 0 {
		return nil, errors.New("Auslöser: Szene ohne Ende")
	}
	b := append(flagCmd(true, a.Merker), scene[:end]...)
	if a.Setzt > 0 && a.Setzt < 0x2000 {
		b = append(b, flagCmd(true, a.Setzt)...)
	}
	// the scene's data (names, lists) stays behind the end
	return append(append(b, scriptEnd...), scene[end+32:]...), nil
}

// trigBuilt is what one place's triggers add to its overlay: event rows
// (their scripts by number: the row's id), the scripts, cells, and cases for
// the area's start routine.
type trigBuilt struct {
	rows    []areaEvent
	scripts [][]byte // scripts[i] is the script of rows[i]
	cells   []areaCell
	start   []mCase
}

// trigRearmID: the ring of trigger id n has id n+trigRearmID.
const trigRearmID = 0x100

// buildTriggers makes the cells, rows and scripts of a place's triggers.
// who names the persons of the place (character or actor number), firstID
// is the id of the first one; "" in the scene of a trigger on a person is
// that person, in a free trigger's scene Matthew.
func (r *ROM) buildTriggers(ts []Ausloeser, firstID int, people []PlanFigur, who func(string) (int, error), msg func(langText) int, floor func(x, z float64) float64) (trigBuilt, int, error) {
	var out trigBuilt
	n := 0
	for i := range ts {
		a := &ts[i]
		if len(a.Szene) == 0 {
			continue
		}
		x, z, err := a.at(people)
		if err != nil {
			return out, 0, err
		}
		self := 0 // a free trigger: "" is Matthew
		if a.Figur != "" {
			if self, err = who(a.Figur); err != nil {
				return out, 0, err
			}
		}
		sc, err := r.sceneScript(a.Szene, self, who, msg, floor)
		if err == nil {
			sc, err = a.trigScript(sc)
		}
		if err != nil {
			return out, 0, fmt.Errorf("Auslöser %s: %v", trigName(i, a), err)
		}
		id := uint16(firstID + n)
		n++
		if int(id) >= trigFirstID+trigRearmID {
			return out, 0, errors.New("zu viele Auslöser an einem Ort")
		}
		out.rows = append(out.rows, a.trigRow(id))
		out.scripts = append(out.scripts, sc)
		cells := trigCells(x, z, a.radius(), uint32(id), floor)
		for k := range cells {
			cells[k].Attr = a.cellKind()
		}
		out.cells = append(out.cells, cells...)
		if a.Modus == trigOnLoad {
			// a test of a story scene (szenentest.go): again each time the
			// area starts, so after every loading of the saved game
			out.start = append(out.start, mCase{Ops: []mOp{{Kind: "unflag", A: a.Merker}}, Cont: true})
		}
		if !a.once() {
			// the ring: one and a half cells wide, so that no step across it
			// is missed
			out.rows = append(out.rows, a.rearmRow(id+trigRearmID))
			out.scripts = append(out.scripts, append(flagCmd(false, a.Merker), scriptEnd...))
			out.cells = append(out.cells, trigRing(x, z, a.radius(), uint32(id+trigRearmID), floor)...)
			out.start = append(out.start, mCase{Ops: []mOp{{Kind: "unflag", A: a.Merker}}, Cont: true})
		}
	}
	return out, n, nil
}

// trigRing: the cells around a trigger's circle (middles farther than
// radius, within radius + 1.5).
func trigRing(x, z, radius float64, id uint32, floor func(x, z float64) float64) []areaCell {
	in := map[[2]float64]bool{}
	for _, c := range trigCells(x, z, radius, 0, floor) {
		in[[2]float64{c.X, c.Z}] = true
	}
	var out []areaCell
	for _, c := range trigCells(x, z, math.Max(radius, 0.5)+1.5, id, floor) {
		if !in[[2]float64{c.X, c.Z}] {
			out = append(out, c)
		}
	}
	return out
}

// appendTrigScripts puts the scripts behind the overlay and a new script
// function (slot: the file offset of function 11 in the overlay's table)
// that gives them for their numbers and asks the old one for all others.
func appendTrigScripts(ov []byte, slot int, rows []areaEvent, scripts [][]byte) ([]byte, error) {
	return appendTrigScriptsFiles(ov, slot, rows, scripts, nil, 0)
}

// appendTrigScriptsFiles: as appendTrigScripts; files[i] >= 0 is the scene
// file of row i: the new function runs it with the loader (the field is in
// r6 when the event routine asks, ovl0 EU 0x2147b14) and gives the game an
// empty script to run after it.
func appendTrigScriptsFiles(ov []byte, slot int, rows []areaEvent, scripts [][]byte, files []int, loader uint32) ([]byte, error) {
	if len(rows) == 0 {
		return ov, nil
	}
	for len(ov)%4 != 0 {
		ov = append(ov, 0)
	}
	orig := le.Uint32(ov[slot:])
	if orig < ML.FieldBase || orig >= ML.FieldBase+uint32(len(ov)) {
		return nil, errors.New("Auslöser: Skript-Funktion des Gebiets nicht gefunden")
	}
	addrs := make([]uint32, len(rows))
	empty := uint32(0)
	for i := range rows {
		if i < len(files) && files[i] >= 0 {
			if empty == 0 {
				empty = ML.FieldBase + uint32(len(ov))
				ov = append(ov, scriptEnd...)
			}
			addrs[i] = empty
			continue
		}
		addrs[i] = ML.FieldBase + uint32(len(ov))
		ov = append(ov, sceneReloc(scripts[i], addrs[i])...)
		for len(ov)%4 != 0 {
			ov = append(ov, 0)
		}
	}
	a := &armAsm{base: ML.FieldBase + uint32(len(ov))}
	for i, ev := range rows {
		a.ldr(2, ev.Param)
		a.w(0xE1510002) // cmp r1, r2
		j := a.branch(condNE)
		if i < len(files) && files[i] >= 0 {
			if loader == 0 {
				return nil, errors.New("Auslöser: Szenendatei ohne Lader")
			}
			a.w(0xE92D4010) // push {r4, lr}
			a.w(0xE1A00006) // mov r0, r6  (the field)
			a.ldr(1, uint32(files[i]))
			a.bl(loader)
			a.w(0xE8BD4010) // pop {r4, lr}
		}
		a.ldr(0, addrs[i])
		a.w(0xE12FFF1E) // bx lr
		a.here(j)
	}
	a.ldr(12, orig)
	a.w(0xE12FFF1C) // bx r12 (ARM or Thumb)
	c, err := a.bytes()
	if err != nil {
		return nil, err
	}
	le.PutUint32(ov[slot:], a.base)
	return append(ov, c...), nil
}

// trigName: how a trigger is named in messages and the translations list.
func trigName(i int, a *Ausloeser) string {
	if strings.TrimSpace(a.ID) != "" {
		return a.ID
	}
	return fmt.Sprint(i + 1)
}
