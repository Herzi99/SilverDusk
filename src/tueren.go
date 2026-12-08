package main

// Doors of built towns: a house cut out of a Dark Dawn town keeps its door.
// Stepping in leads into the house's own interior from the original town;
// the way out of the interior leads back to the built town.
//
// The interior is the game's own (shared with the original town). The built
// town's door exit goes to entrance 0x100+id of the interior (a copy of the
// door's entrance row, added to the interior's entrance tables). While
// Matthew is inside, the door's id is kept in one byte of story flags
// (0x1df8–0x1dff, saved with the game): the interior's events getter sees
// entrance 0x100+id when he comes in and keeps the id, clears it when he comes
// in from an original town, and while it is set returns copies of its event
// tables in which the way out to the original town leads to the built town.
// The built town clears the byte when it loads.
//
// The door data were measured in the game (doorsurvey.py in the test
// harness): from the entrance in front of each door, Matthew walks into it.

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

const (
	doorFlagFirst = 0x1df8 // 8 flags: one byte, the id of the door Matthew came in by
	doorEntBase   = 0x100  // interior entrance numbers of built doors
	townDoorEnt   = 200    // built town: entrance numbers in front of doors
	townDoorExit  = 200    // built town: exit ids of doors
)

// kDoor: a door of a catalogue building, in the coordinates of its source map.
type kDoor struct {
	EX, EZ  float64 // the entrance in front of the door
	Dir     uint32  // its facing (game units)
	PX, PZ  float64 // where Matthew is when the door takes him in
	In      int     // interior area
	InEnt   int     // interior entrance
	Back    []int   // areas the interior's way out leads to
	BackEnt int     // entrance there (the one in front of the door)
}

// harapa: houses of hrpr_town_1a; the interiors (hrpr_ph_1..4) lead back
// to one of Harapa's town maps (69–71, by story state: during the eclipse 71,
// after it 70).
var hrpBack = []int{69, 70, 71}

var kDoors = map[string][]kDoor{
	"hausA": {{-17.5, -5.5, 0, -17.5, -6.06, 75, 1, hrpBack, 9}},
	"hausB": {{-8, -4.5, 0, -8, -5.45, 76, 2, hrpBack, 6}},
	"hausC": {{-16, 5.5, 0, -16, 4.94, 75, 4, hrpBack, 10}},
	"hausD": {{-5, 9.5, 0, -5, 8.55, 76, 3, hrpBack, 7}},
	"hausF": {{4, 9.5, 0, 4, 8.55, 76, 1, hrpBack, 5}},
	"hausG": {{10, -2.5, 0, 10, -3.6, 77, 1, hrpBack, 11}},
}

// townDoor: a door placed in a built town.
type townDoor struct {
	ID       int // 1..255
	Town     int // area of the built town
	TownEnt  int
	In       int
	InEnt    int
	Back     []int
	BackEnt  int
	Cells    [][3]float64
	Free     [][2]float64 // cells that keep their floor: the door and the way to it
	FreeT    [][2]int     // terrain cells that keep their floor as they are (own houses)
	EX, EZ   float64
	Dir      uint32
	ObjIndex int
	Music    int  // the built town's piece: it plays in the interior too
	Own      bool // into a room built in the builder (no interior to patch)
}

// cellsAround: the 1x1 cells (centres on .5) that hold point p; a point on
// a cell border belongs to both.
func cellsAround(v float64) []float64 {
	f := math.Floor(v)
	if math.Abs(v-math.Round(v)) < 0.05 {
		r := math.Round(v)
		return []float64{r - 0.5, r + 0.5}
	}
	return []float64{f + 0.5}
}

// planDoors: the doors of a town's buildings (no height yet).
func planDoors(pl *Plan) []townDoor {
	var out []townDoor
	for i, o := range pl.Objekte {
		ds, ok := kDoors[o.Typ]
		b := kB[o.Typ]
		cx, cz := (b.x0+b.x1)/2, (b.z0+b.z1)/2
		if b.ax != 0 || b.az != 0 {
			cx, cz = b.ax, b.az
		}
		if o.Typ == "eigenhaus" { // its door only leads somewhere into a room of the project
			if o.Innen == nil || o.Innen.Typ != "stadt" {
				continue
			}
			ds, ok, cx, cz = []kDoor{hausDoor(o)}, true, o.X, o.Z
		}
		if !ok {
			continue
		}
		// buildings keep their facing (objProps), so the door only moves
		for _, d := range ds {
			td := townDoor{In: d.In, InEnt: d.InEnt, Back: d.Back, BackEnt: d.BackEnt, Dir: d.Dir, ObjIndex: i,
				EX: o.X + d.EX - cx, EZ: o.Z + d.EZ - cz}
			if o.Innen != nil && o.Innen.Typ == "stadt" && o.Innen.Gebiet > 0 {
				td.In, td.InEnt, td.Own = o.Innen.Gebiet, o.Innen.Eingang, true
			}
			px, pz := o.X+d.PX-cx, o.Z+d.PZ-cz
			if o.Typ == "eigenhaus" {
				// one terrain cell wide way in, and the exit covers all of
				// it (terrain cells sit on whole numbers, exit cells on
				// halves): wider floor would let Matthew walk past the
				// exit into the house
				dx, dz := td.EX-px, td.EZ-pz
				l := math.Hypot(dx, dz)
				alongZ := math.Abs(dz) >= math.Abs(dx)
				if alongZ {
					k := math.Round(px)
					for _, z := range cellsAround(pz) {
						td.Cells = append(td.Cells, [3]float64{k - 0.5, 0, z}, [3]float64{k + 0.5, 0, z})
					}
				} else {
					k := math.Round(pz)
					for _, x := range cellsAround(px) {
						td.Cells = append(td.Cells, [3]float64{x, 0, k - 0.5}, [3]float64{x, 0, k + 0.5})
					}
				}
				for s := 0.0; s <= l+1; s += 0.25 {
					x, z := px+dx/l*s, pz+dz/l*s
					if alongZ {
						x = px
					} else {
						z = pz
					}
					td.FreeT = append(td.FreeT, [2]int{int(math.Round(x)), int(math.Round(z))})
				}
				out = append(out, td)
				continue
			}
			for _, x := range cellsAround(px) {
				for _, z := range cellsAround(pz) {
					td.Cells = append(td.Cells, [3]float64{x, 0, z})
				}
			}
			// floor from the door to the entrance and one cell beyond: the
			// house's hole is only a rough box and may cover the doorstep
			dx, dz := td.EX-px, td.EZ-pz
			l := math.Hypot(dx, dz)
			for s := 0.0; s <= l+1; s += 0.25 {
				x, z := px+dx/l*s, pz+dz/l*s
				for _, cx := range cellsAround(x) {
					for _, cz := range cellsAround(z) {
						td.Free = append(td.Free, [2]float64{cx, cz})
					}
				}
			}
			out = append(out, td)
		}
	}
	return out
}

// doorFree: the door cells must have floor (buildings make holes). The
// terrain's cells are centred on whole numbers, the exit cells on halves:
// every exit cell frees the four terrain cells it touches (keys: centres).
func doorFree(ds []townDoor) map[[2]int]bool {
	m := map[[2]int]bool{}
	for _, d := range ds {
		for _, c := range d.FreeT {
			m[c] = true
		}
		for _, c := range d.Free {
			for _, x := range []float64{c[0] - 0.5, c[0] + 0.5} {
				for _, z := range []float64{c[1] - 0.5, c[1] + 0.5} {
					m[[2]int{int(math.Round(x)), int(math.Round(z))}] = true
				}
			}
		}
	}
	return m
}

// stateAddrs: the story flag byte for the door id and the current
// area/entrance (u16 area, u16 entrance; kept in the save).
func (r *ROM) stateAddrs(e engineFns) (doorByte, cur uint32, err error) {
	a9, _, err := r.arm9Dec()
	if err != nil {
		return 0, 0, err
	}
	w := func(a uint32) uint32 { return le.Uint32(a9[a-0x2000000:]) }
	flags := w(e.FlagGet + 0x24)
	st := w(e.Save + 0x20)
	if flags>>24 != 2 || st>>24 != 2 {
		return 0, 0, errors.New("Spielstand-Adressen nicht gefunden")
	}
	return flags + doorFlagFirst/8, st + 0xf8, nil
}

// townDoorClear: code for the built town's start routine (template slot 2):
// clear the door byte, then run the original routine.
func townDoorClear(ov []byte, e engineFns, doorByte uint32) ([]byte, error) {
	for len(ov)%4 != 0 {
		ov = append(ov, 0)
	}
	orig := le.Uint32(ov[tmplInitSlot:])
	at := ML.FieldBase + uint32(len(ov))
	a := &armAsm{base: at}
	a.w(0xE92D0003) // push {r0, r1}
	a.ldr(0, doorByte)
	a.w(0xE3A01000) // mov r1, #0
	a.w(0xE5C01000) // strb r1, [r0]
	a.w(0xE8BD0003) // pop {r0, r1}
	a.ldr(15, orig) // ldr pc, =orig (interworking)
	code, err := a.bytes()
	if err != nil {
		return nil, err
	}
	ov = append(ov, code...)
	le.PutUint32(ov[tmplInitSlot:], at)
	return ov, nil
}

// applyDoorInteriors: the interiors' side of the doors of all built towns.
func (r *ROM) applyDoorInteriors(logf func(string, ...any)) error {
	if len(r.townDoors) == 0 {
		return nil
	}
	e, err := r.engine()
	if err != nil {
		return err
	}
	doorByte, cur, err := r.stateAddrs(e)
	if err != nil {
		return err
	}
	byOvl := map[int][]townDoor{}
	var ovls []int
	for _, d := range r.townDoors {
		ovl, _, err := r.ddAreaRow(d.In)
		if err != nil {
			return err
		}
		if byOvl[ovl] == nil {
			ovls = append(ovls, ovl)
		}
		byOvl[ovl] = append(byOvl[ovl], d)
	}
	sort.Ints(ovls)
	for _, ovl := range ovls {
		ds := byOvl[ovl]
		d, err := r.loadDDOverlay(ovl)
		if err != nil {
			return err
		}
		if len(d.events) == 0 || len(d.ents) == 0 {
			return fmt.Errorf("Innenraum (Overlay %d): Tabellen nicht gefunden", ovl)
		}
		ov := append([]byte(nil), d.ov...)
		for len(ov) < d.ram {
			ov = append(ov, 0)
		}
		for len(ov)%4 != 0 {
			ov = append(ov, 0)
		}
		// entrance tables: rows 0x100+id copied from the door's entrance
		var entFrom, entTo []uint32
		for _, t := range d.ents {
			var rows, extra []byte
			o := d.at(t)
			for ; o+32 <= len(d.ov) && le.Uint32(d.ov[o:]) != 0xffff; o += 32 {
				row := d.ov[o : o+32]
				rows = append(rows, row...)
				for _, td := range ds {
					if int(le.Uint32(row)) == td.InEnt {
						c := append([]byte(nil), row...)
						le.PutUint32(c, uint32(doorEntBase+td.ID))
						extra = append(extra, c...)
					}
				}
			}
			if len(extra) == 0 || o+32 > len(d.ov) {
				continue
			}
			nt := ML.FieldBase + uint32(len(ov))
			ov = append(ov, rows...)
			ov = append(ov, extra...)
			ov = append(ov, d.ov[o:o+32]...) // end row
			entFrom, entTo = append(entFrom, t), append(entTo, nt)
		}
		if len(entFrom) == 0 {
			return fmt.Errorf("Innenraum (Overlay %d): Eingang nicht gefunden", ovl)
		}
		// event tables per door: the way out leads to the built town
		type swap struct {
			id       int
			from, to uint32
		}
		var swaps []swap
		for _, td := range ds {
			for _, t := range d.events {
				var rows []byte
				n := 0
				for _, o := range d.eventRows(t) {
					row := append([]byte(nil), d.ov[o:o+16]...)
					if le.Uint32(row)&0xff == 9 && int(le.Uint16(row[14:])) == td.BackEnt {
						for _, a := range td.Back {
							if int(le.Uint16(row[12:])) == a {
								le.PutUint16(row[12:], uint16(td.Town))
								le.PutUint16(row[14:], uint16(td.TownEnt))
								n++
								break
							}
						}
					}
					rows = append(rows, row...)
				}
				if n == 0 {
					continue
				}
				nt := ML.FieldBase + uint32(len(ov))
				ov = append(ov, rows...)
				ov = append(ov, 0xff, 0xff, 0xff, 0xff, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
				swaps = append(swaps, swap{td.ID, t, nt})
			}
		}
		if len(swaps) == 0 {
			return fmt.Errorf("Innenraum (Overlay %d): Weg nach draußen nicht gefunden", ovl)
		}
		// entrances getter: the extended tables
		vtEnt, vtEv := d.vt+4*5, d.vt+4*7
		at := ML.FieldBase + uint32(len(ov))
		a := &armAsm{base: at}
		a.w(0xE92D4010) // push {r4, lr}
		a.bl(le.Uint32(ov[vtEnt:]))
		var outs []int
		for i := range entFrom {
			a.ldr(1, entFrom[i])
			a.w(0xE1500001) // cmp r0, r1
			nx := a.branch(condNE)
			a.ldr(0, entTo[i])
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
		le.PutUint32(ov[vtEnt:], at)
		// upd: keep or clear the door byte for the way Matthew came in
		// (entrance 0x100+id: a built door; an original door: none);
		// returns it. Every wrapper below asks it first, as the game may
		// call the getters and the start routine in any order.
		upd := ML.FieldBase + uint32(len(ov))
		a = &armAsm{base: upd}
		a.w(0xE92D4070) // push {r4, r5, r6, lr}
		a.ldr(1, cur)
		a.w(0xE1D120B0) // ldrh r2, [r1]       area
		a.w(0xE1D130B2) // ldrh r3, [r1, #2]   entrance
		a.ldr(4, doorByte)
		a.w(0xE3530C01)      // cmp r3, #0x100
		a.w(0xA2435C01)      // subge r5, r3, #0x100
		a.w(0xA5C45000)      // strbge r5, [r4]
		set := a.branch(0xA) // bge
		seen := map[[2]int]bool{}
		for _, td := range ds {
			k := [2]int{td.In, td.InEnt}
			if seen[k] {
				continue
			}
			seen[k] = true
			a.ldr(6, uint32(td.In))
			a.w(0xE1520006) // cmp r2, r6
			nx := a.branch(condNE)
			a.ldr(6, uint32(td.InEnt))
			a.w(0xE1530006) // cmp r3, r6
			a.w(0x03A05000) // moveq r5, #0
			a.w(0x05C45000) // strbeq r5, [r4]
			a.here(nx)
		}
		a.here(set)
		a.w(0xE5D40000) // ldrb r0, [r4]
		a.w(0xE8BD8070) // pop {r4, r5, r6, pc}
		code, err = a.bytes()
		if err != nil {
			return err
		}
		ov = append(ov, code...)
		// events getter: the swapped tables while the byte is set
		at = ML.FieldBase + uint32(len(ov))
		a = &armAsm{base: at}
		a.w(0xE92D4070) // push {r4, r5, r6, lr}
		a.bl(le.Uint32(ov[vtEv:]))
		a.w(0xE1A04000) // mov r4, r0
		a.bl(upd)
		a.w(0xE1A05000) // mov r5, r0
		a.w(0xE1A00004) // mov r0, r4
		a.w(0xE3550000) // cmp r5, #0
		a.w(0x08BD8070) // popeq {r4, r5, r6, pc}
		outs = nil
		for _, s := range swaps {
			a.ldr(6, uint32(s.id))
			a.w(0xE1550006) // cmp r5, r6
			nx := a.branch(condNE)
			a.ldr(1, s.from)
			a.w(0xE1500001) // cmp r0, r1
			nx2 := a.branch(condNE)
			a.ldr(0, s.to)
			outs = append(outs, a.branch(condAL))
			a.here(nx)
			a.here(nx2)
		}
		for _, o := range outs {
			a.here(o)
		}
		a.w(0xE8BD8070) // pop {r4, r5, r6, pc}
		code, err = a.bytes()
		if err != nil {
			return err
		}
		ov = append(ov, code...)
		le.PutUint32(ov[vtEv:], at)
		// people getter: nobody of the original town while the byte is
		// set (the built town's house is empty, not the king's hall)
		empty := ML.FieldBase + uint32(len(ov))
		er := make([]byte, 24)
		le.PutUint32(er, 0xffff)
		ov = append(ov, er...)
		vtPpl, vtStart := d.vt+4*6, d.vt+4*2
		at = ML.FieldBase + uint32(len(ov))
		a = &armAsm{base: at}
		a.w(0xE92D4010) // push {r4, lr}
		a.bl(le.Uint32(ov[vtPpl:]))
		a.w(0xE1A04000) // mov r4, r0
		a.bl(upd)
		a.w(0xE3500000) // cmp r0, #0
		a.w(0x01A00004) // moveq r0, r4
		skipE := a.branch(condEQ)
		a.ldr(0, empty)
		a.here(skipE)
		a.w(0xE8BD8010) // pop {r4, pc}
		code, err = a.bytes()
		if err != nil {
			return err
		}
		ov = append(ov, code...)
		le.PutUint32(ov[vtPpl:], at)
		// start routine: after the interior's own music, the built town's
		if mfn, err := r.musicFn(); err == nil {
			at = ML.FieldBase + uint32(len(ov))
			a = &armAsm{base: at}
			a.w(0xE92D4010) // push {r4, lr}
			a.bl(le.Uint32(ov[vtStart:]))
			a.w(0xE1A04000) // mov r4, r0
			a.bl(upd)
			a.w(0xE3500000) // cmp r0, #0
			none := a.branch(condEQ)
			var plays []int
			for _, td := range ds {
				a.ldr(1, uint32(td.ID))
				a.w(0xE1500001) // cmp r0, r1
				nx := a.branch(condNE)
				a.ldr(0, uint32(td.Music))
				plays = append(plays, a.branch(condAL))
				a.here(nx)
			}
			skip := a.branch(condAL)
			for _, p := range plays {
				a.here(p)
			}
			a.w(0xE3A01080) // mov r1, #0x80
			a.w(0xE3A02000) // mov r2, #0
			a.w(0xE3A03000) // mov r3, #0
			a.w(0xE24DD008) // sub sp, sp, #8
			a.w(0xE58D2000) // str r2, [sp]
			a.bl(mfn)
			a.w(0xE28DD008) // add sp, sp, #8
			a.here(skip)
			a.here(none)
			a.w(0xE1A00004) // mov r0, r4
			a.w(0xE8BD8010) // pop {r4, pc}
			code, err = a.bytes()
			if err != nil {
				return err
			}
			ov = append(ov, code...)
			le.PutUint32(ov[vtStart:], at)
		}
		if err := r.setOverlay(ovl, ov); err != nil {
			return err
		}
		logf("  Innenräume (Overlay %d): %d Türen aus gebauten Orten", ovl, len(ds))
	}
	return nil
}
