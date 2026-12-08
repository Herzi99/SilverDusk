package main

// Switches and barriers in built areas. A switch (r:schalter) is the
// Harapa ruins' switch object and an unseen person on it: talking to it
// sets its flag once. A barrier (r:sperre_tor, r:sperre_fels) is an object
// with collision; the area's per-frame routine moves it deep under the
// ground while its switch's flag is set, the way Ayuthay's forest puts its
// rocks back (object lookup 40+index, then the position setter).

import (
	"errors"
	"fmt"
	"math"
)

var sperreModels = map[string]string{"r:sperre_tor": "hr_ruin_door", "r:sperre_fels": "rock_lift"}

const switchModel = "hr_ruin_swith"

// switchObjects turns the plan's switches into a model and an unseen
// person, and its barriers into models that go away with their flag.
func (r *ROM) switchObjects(p *Plan) error {
	var keep []PlanObj
	for _, o := range p.Objekte {
		switch {
		case o.Typ == "r:schalter":
			if o.Merker <= 0 || !missionFlagOK(o.Merker) {
				return errors.New("Schalter ohne Merker (im Baukasten neu setzen)")
			}
			ch, err := r.chestChar() // its model draws only a shadow: unseen
			if err != nil {
				return err
			}
			done, click := "The switch has already been thrown.", "Click! Something moved somewhere."
			if ML.Code == "BO5P" {
				done, click = "Der Schalter ist schon umgelegt.", "Klick! Irgendwo hat sich etwas bewegt."
			}
			p.Raetsel = append(p.Raetsel, PlanRaetsel{Typ: switchModel, X: o.X, Z: o.Z, Rot: o.Rot})
			// the unseen talker stands on the switch plate, which hides its shadow
			rad := o.Rot * math.Pi / 180
			fx, fz := o.X+swOff*math.Sin(rad), o.Z-swOff*math.Cos(rad)
			p.Figuren = append(p.Figuren, PlanFigur{Char: ch, X: fx, Z: fz, Dir: o.Rot,
				Varianten: []FigVariante{
					{Flag: o.Merker, Gesetzt: true, Text: done},
					{Flag: o.Merker, Gesetzt: false, Text: click, Danach: []mOp{{Kind: "flag", A: o.Merker}}},
				}})
		case sperreModels[o.Typ] != "":
			if o.Schalter > 0 && !missionFlagOK(o.Schalter) {
				return fmt.Errorf("Sperre: unbekannter Schalter %#x", o.Schalter)
			}
			p.Raetsel = append(p.Raetsel, PlanRaetsel{Typ: sperreModels[o.Typ], X: o.X, Z: o.Z, Rot: o.Rot, gone: o.Schalter})
		default:
			keep = append(keep, o)
		}
	}
	p.Objekte = keep
	return nil
}

// barrierAddrs: object lookup (40+index -> object) and position setter
// ((object+0x5c, x, y, z) in fx32).
func barrierAddrs() (lookup, setPos uint32) {
	if ML.Code == "BO5E" {
		return 0x214639c, 0x2111428
	}
	return 0x2146468, 0x21114e8
}

// appendBarriers wraps the area's per-frame routine: every barrier whose
// switch flag is set goes 40 units under the ground.
// swOff: how far in front of the switch its unseen talker stands (its
// shadow is hidden under the switch plate when this is small)
var swOff = 0.0

func appendBarriers(ov []byte, e engineFns, pl *Plan, ground func(x, z float64) float64) ([]byte, error) {
	return appendBarriersAt(ov, tmplFrameSlot, nil, e, pl, ground)
}

// barrierGuard: run the barrier code only while this area is the current
// one (the u16 at Cur): Dark Dawn's overlays serve several areas, whose
// maps have other objects under the same numbers.
type barrierGuard struct {
	Cur  uint32
	Area int
}

// appendBarriersAt: appendBarriers for the frame routine pointer at file
// offset slot (built towns: tmplFrameSlot; Dark Dawn's areas: function 3 of
// their table).
func appendBarriersAt(ov []byte, slot int, guard *barrierGuard, e engineFns, pl *Plan, ground func(x, z float64) float64) ([]byte, error) {
	var bs, vines, shows []PlanRaetsel
	for _, r := range pl.Raetsel {
		if r.gone > 0 {
			bs = append(bs, r)
		}
		if r.show > 0 {
			shows = append(shows, r)
		}
		if r.Typ == "tuta_grow_4up" && r.Flag > 0 {
			vines = append(vines, r)
		}
	}
	if len(bs) == 0 && len(vines) == 0 && len(shows) == 0 {
		return ov, nil
	}
	for len(ov)%4 != 0 {
		ov = append(ov, 0)
	}
	// data for grown vines: the name of their grown pose (as Tink's start
	// routine shows it) and one "done" word per vine, cleared with each
	// entry since the overlay is loaded afresh
	strAt := ML.FieldBase + uint32(len(ov))
	ov = append(ov, []byte("ENG_LOOP1\x00\x00\x00")...)
	doneAt := ML.FieldBase + uint32(len(ov))
	ov = append(ov, make([]byte, 4*len(vines))...)
	orig := le.Uint32(ov[slot:])
	if orig < 0x2000000 || orig >= 0x2400000 {
		return nil, errors.New("Sperre: Bildroutine des Gebiets nicht gefunden")
	}
	lookup, setPos := barrierAddrs()
	at := ML.FieldBase + uint32(len(ov))
	a := &armAsm{base: at}
	a.w(0xE92D401F) // push {r0-r4, lr}
	a.bl(orig)
	a.w(0xE1A04000) // mov r4, r0
	var other int
	if guard != nil {
		a.ldr(1, guard.Cur)
		a.w(0xE1D100B0) // ldrh r0, [r1]
		a.ldr(1, uint32(guard.Area))
		a.w(0xE1500001) // cmp r0, r1
		other = a.branch(condNE)
	}
	objNr := func(idx int32) { // r0 = 40+idx
		if n := 40 + uint32(idx); n < 256 {
			a.w(0xE3A00000 + n) // mov r0, #n
		} else {
			a.ldr(0, n)
		}
	}
	for _, b := range bs {
		a.ldr(0, uint32(b.gone))
		a.bl(e.FlagGet)
		a.w(0xE3500000) // cmp r0, #0
		skip := a.branch(condEQ)
		objNr(b.idx)
		a.bl(lookup)
		a.w(0xE3500000) // cmp r0, #0
		skip2 := a.branch(condEQ)
		a.w(0xE280005C) // add r0, r0, #0x5c
		a.ldr(1, uint32(int32(b.X*4096)))
		a.ldr(2, uint32(int32((ground(b.X, b.Z)-40)*4096)))
		a.ldr(3, uint32(int32(b.Z*4096)))
		a.bl(setPos)
		a.here(skip)
		a.here(skip2)
	}
	for _, b := range shows { // under the ground until its flag is set
		a.ldr(0, uint32(b.show))
		a.bl(e.FlagGet)
		a.w(0xE58D0000) // str r0, [sp] (scratch: the saved r0)
		objNr(b.idx)
		a.bl(lookup)
		a.w(0xE3500000) // cmp r0, #0
		skip := a.branch(condEQ)
		a.w(0xE280005C) // add r0, r0, #0x5c
		a.ldr(1, uint32(int32(b.X*4096)))
		a.ldr(2, uint32(int32((ground(b.X, b.Z)-40)*4096)))
		a.w(0xE59D3000) // ldr r3, [sp]
		a.w(0xE3530000) // cmp r3, #0
		low := a.branch(condEQ)
		a.ldr(2, uint32(int32(ground(b.X, b.Z)*4096)))
		a.here(low)
		a.ldr(3, uint32(int32(b.Z*4096)))
		a.bl(setPos)
		a.here(skip)
	}
	for k, v := range vines { // a grown vine shows its grown pose once
		a.ldr(0, uint32(v.Flag))
		a.bl(e.FlagGet)
		a.w(0xE3500000) // cmp r0, #0
		skip := a.branch(condEQ)
		a.ldr(3, doneAt+4*uint32(k))
		a.w(0xE5932000) // ldr r2, [r3]
		a.w(0xE3520000) // cmp r2, #0
		skip2 := a.branch(condNE)
		a.w(0xE3A02001) // mov r2, #1
		a.w(0xE5832000) // str r2, [r3]
		objNr(v.idx)
		a.bl(lookup)
		a.w(0xE3500000) // cmp r0, #0
		skip3 := a.branch(condEQ)
		a.w(0xE5903000) // ldr r3, [r0]
		a.w(0xE5933020) // ldr r3, [r3, #0x20]
		a.ldr(1, strAt)
		a.w(0xE3A02001) // mov r2, #1
		a.w(0xE12FFF33) // blx r3
		a.here(skip)
		a.here(skip2)
		a.here(skip3)
	}
	if guard != nil {
		a.here(other)
	}
	a.w(0xE1A00004) // mov r0, r4
	a.w(0xE28DD010) // add sp, sp, #16
	a.w(0xE8BD8010) // pop {r4, pc}
	c, err := a.bytes()
	if err != nil {
		return nil, err
	}
	ov = append(ov, c...)
	le.PutUint32(ov[slot:], at)
	return ov, nil
}
