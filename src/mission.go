package main

// Missions.
//
// A mission is a list of steps (talk to someone, win a battle). Every step
// has a story flag of its own (missionFlag), set when the step is done; a
// step is open while the step before it is done and it is not.
//
// People in a town who take part in a mission get one talk row with action 2:
// the game's event thread then calls code in the area overlay (callbackCode),
// which checks flags and shows the matching text, sets flags or starts a
// battle. The event thread may wait inside the callback (the message routine
// returns when the text is closed).
//
// Battles are started the way the game's bosses start them: the battle
// routine gets a place to come back to after a win and one after a loss. A
// mission battle comes back to an entrance of its own in front of the person
// (win) or to another one (loss); the area's start routine (initCode) sees
// the win entrance and sets the step's flag.
//
// Engine routines (EU / US):
//
//	flag get/set/clear  arm9, r0 = flag
//	message             ovl0, the routine of a talk row (action 1)
//	battle              ovl0 Thumb, (field, group, mode, win area|ent<<16, [sp] loss area|ent<<16)
//	save data           arm9, returns the save block; +0x2c00 area, +0x2c02 entrance

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// Mission is a main or side quest of the project.
type Mission struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Haupt: main mission (else side mission)
	Haupt bool `json:"haupt,omitempty"`
	// Ab: when it can start: "" right away, "dd" after Dark Dawn is
	// finished, "m:<id>" after another mission
	Ab       string     `json:"ab,omitempty"`
	Schritte []MSchritt `json:"schritte"`
}

// MSchritt is a step: the person Figur (index in the town's people) of town
// Stadt says Text; for "reden" that finishes the step, for "kampf" a battle
// against enemy group Gruppe follows and a win finishes it. For "raten" the
// person asks a riddle: talking to the right person (Ziel, same town) says
// ZielText and finishes the step, the wrong ones (Falsche) say FalschText.
// Danach is what the person says once the step is done (empty: their normal
// text). Muenzen and Gegenstand are the reward for the step.
type MSchritt struct {
	Art   string `json:"art"`
	Stadt string `json:"stadt"`
	// FigurID: the person's id in the town (if empty: Figur, the index)
	FigurID string `json:"figurId,omitempty"`
	Figur   int    `json:"figur"`
	Text    string `json:"text"`
	Danach  string `json:"danach,omitempty"`
	Gruppe  int    `json:"gruppe,omitempty"`
	// riddle
	Ziel       string   `json:"ziel,omitempty"`
	ZielText   string   `json:"zielText,omitempty"`
	Falsche    []string `json:"falsche,omitempty"`
	FalschText string   `json:"falschText,omitempty"`
	// reward
	Muenzen    int `json:"muenzen,omitempty"`
	Gegenstand int `json:"gegenstand,omitempty"`
	// story flags (see stepFlags)
	Merker  int `json:"merker,omitempty"`
	MerkerB int `json:"merkerB,omitempty"`
	// Zusammenfassung: the recap of the load screen once the step is done
	// (main missions only, zusammenfassung.go)
	Zusammenfassung *Zusammenfassung `json:"zusammenfassung,omitempty"`
	// Tr: the texts in the game's other languages (uebersetzung.go)
	Tr trMap `json:"tr,omitempty"`
}

// Story flags: every step has a flag of its own (Merker), set when it is
// done, and a battle step with a reward a second one (MerkerB: reward handed
// over). The editor gives them out once and never reuses them, so save games
// stay right when the project changes. Dark Dawn sets flags in 0x1400–0x1bff
// and from 0x1e00 on (seen in save games, though no code names them
// directly); 0x1000–0x13ff and 0x1c00–0x1dff stay clear (0x1d7f: harbor.go) even after the end of
// the game. Projects from before Merker used 32 flags per mission from 0x1000
// (missionFlag).
const (
	missionFlagBase = 0x1000
	missionSteps    = 16
	// flagAfterDD: set when Dark Dawn is finished (the world map shows the
	// post-game places with it; set in a save after the end, clear before)
	flagAfterDD = 0x711
)

func missionFlag(m, step int) int { return missionFlagBase + 32*m + step }

// missionFlagOK: a flag missions may use.
func missionFlagOK(f int) bool {
	return (f >= 0x1000 && f < 0x1400) || (f >= 0x1c00 && f < shipUsedFlag)
}

// stepFlags: the step's flag and its reward flag.
func stepFlags(mi, si int, s MSchritt) (done, claimed int) {
	done, claimed = s.Merker, s.MerkerB
	if done == 0 {
		done = missionFlag(mi, si)
	}
	if claimed == 0 {
		claimed = missionFlag(mi, missionSteps+si)
	}
	return
}

// codeMark marks an event row's param as an offset into the area's mission
// code; appendCode replaces it with the address.
const codeMark = 0xC0000000

// engine addresses per version
type engineFns struct {
	FlagSet, FlagClear, FlagGet uint32
	Msg                         uint32 // (field, actor, 0x2000000|n, 0, [sp] 0), waits until closed
	Battle                      uint32 // Thumb: (field, group, mode, win area|ent<<16, [sp] loss area|ent<<16)
	Save                        uint32 // returns the save block (+0x2be8 coins, +0xda Matthew's 15 item slots)
	Dispatch                    uint32 // runs one event row: (field, row)
	RunScript                   uint32 // Thumb: starts a script of commands (field, script), as an event row's action 3 does
	Player                      uint32 // returns Matthew's actor (+0x5c position, +0x112 facing)
	Encounter                   uint32 // Thumb: random battle request (field, 10, group, -1, [sp] 0)
	// EntRows: addresses of the area's entrance rows by number (filled in
	// by the build before the callbacks are made)
	EntRows  map[int][]uint32
	AreaInit uint32 // the template overlay's start routine (music)
	// Loader: the overlay's routine that loads and runs a scene file
	// (field, file; szenendatei.go), 0 when the overlay has none
	Loader uint32
}

func (r *ROM) engine() (engineFns, error) {
	switch ML.Code {
	case "BO5P":
		return engineFns{FlagSet: 0x2007964, FlagClear: 0x200797c, FlagGet: 0x200793c, Msg: 0x2161984, Battle: 0x2167495, Save: 0x2003fc4, Dispatch: 0x2147900, RunScript: 0x216504d, Player: 0x21462c8, Encounter: 0x21673b9, AreaInit: 0x21ee2f0}, nil
	case "BO5E":
		return engineFns{FlagSet: 0x2007928, FlagClear: 0x2007940, FlagGet: 0x2007900, Msg: 0x21618b8, Battle: 0x21673c9, Save: 0x2003f88, Dispatch: 0x2147834, RunScript: 0x2164f81, Player: 0x21461fc, Encounter: 0x21672ed, AreaInit: 0x21ee150}, nil
	}
	return engineFns{}, errors.New("unknown game version")
}

// mOp is one thing a callback does.
type mOp struct {
	Kind string `json:"art"` // "msg" (A message), "flag"/"unflag" (A flag), "fight" (A group, B win, C loss: area|ent<<16), "coins" (A), "item" (A)
	A    int    `json:"wert"`
	B    int    `json:"b,omitempty"`
	C    int    `json:"c,omitempty"`
	// "ask": message A is a choice; Arms[i] runs for answer i (nil: the
	// person's original rows)
	Arms [][]mCase `json:"-"`
	// "scene": a script of the game's own commands, run by the game's script
	// routine (szene.go)
	Data []byte `json:"-"`
}

// mCond: a flag that must be set (or clear), or Ent > 0: the entrance the
// player came in by (start routine only).
type mCond struct {
	Flag int
	Set  bool
	Ent  int
}

// mCase: the first case whose conditions hold runs its ops (with Cont, the
// cases after it are tried as well).
type mCase struct {
	Conds []mCond
	Ops   []mOp
	Cont  bool
}

// armAsm is a tiny ARM assembler with a literal pool behind the code.
type armAsm struct {
	base uint32
	code []uint32
	lits []uint32
	fix  []int // code index of ldr rX,[pc,#lit] -> literal number in low bits
}

func (a *armAsm) pc() uint32 { return a.base + 4*uint32(len(a.code)) }
func (a *armAsm) w(v uint32) { a.code = append(a.code, v) }

func (a *armAsm) bl(target uint32) {
	if target&1 != 0 { // Thumb routine: blx
		off := int32(target&^1) - int32(a.pc()+8)
		a.w(0xFA000000 | uint32(off>>1&1)<<24 | uint32(off>>2)&0xFFFFFF)
		return
	}
	off := (int32(target) - int32(a.pc()+8)) >> 2
	a.w(0xEB000000 | uint32(off)&0xFFFFFF)
}

// branch adds a conditional branch (cond in the top 4 bits) to be patched.
func (a *armAsm) branch(cond uint32) int {
	a.w(cond<<28 | 0x0A000000)
	return len(a.code) - 1
}

// branchBack adds a conditional branch to code index i.
func (a *armAsm) branchBack(cond uint32, i int) {
	off := int32(i-len(a.code)-2) & 0xFFFFFF
	a.w(cond<<28 | 0x0A000000 | uint32(off))
}

// here points the branch at index i to the current position.
func (a *armAsm) here(i int) {
	off := int32(len(a.code)-i-2) & 0xFFFFFF
	a.code[i] = a.code[i]&0xFF000000 | uint32(off)
}

// ldr loads a 32-bit value into register rd from the pool.
func (a *armAsm) ldr(rd int, v uint32) {
	k := len(a.lits)
	for i, l := range a.lits {
		if l == v {
			k = i
		}
	}
	if k == len(a.lits) {
		a.lits = append(a.lits, v)
	}
	a.fix = append(a.fix, len(a.code))
	a.w(0xE59F0000 | uint32(rd)<<12 | uint32(k))
}

func (a *armAsm) bytes() ([]byte, error) {
	poolAt := uint32(len(a.code))
	for _, i := range a.fix {
		k := a.code[i] & 0xFFF
		at := a.base + 4*uint32(i) + 8
		lit := a.base + 4*(poolAt+k)
		if lit-at > 0xFFF {
			return nil, errors.New("mission code too long")
		}
		a.code[i] = a.code[i]&^0xFFF | (lit - at)
	}
	out := make([]byte, 4*(len(a.code)+len(a.lits)))
	for i, v := range append(a.code, a.lits...) {
		le.PutUint32(out[4*i:], v)
	}
	return out, nil
}

const (
	condEQ = 0x0
	condLO = 0x3
	condHI = 0x8
	condNE = 0x1
	condGE = 0xA
	condLT = 0xB
	condAL = 0xE
)

// cases emits "first matching case runs"; r4 = field, r5 = actor; for the
// start routine Ent conditions compare r6 (the entrance).
func (a *armAsm) cases(e engineFns, cs []mCase) error {
	var ends []int
	for _, c := range cs {
		var next []int
		for _, k := range c.Conds {
			if k.Ent > 0 {
				a.ldr(0, uint32(k.Ent))
				a.w(0xE1560000) // cmp r6, r0
				next = append(next, a.branch(condNE))
				continue
			}
			if k.Flag <= 0 || k.Flag >= 0x2000 {
				return errors.New("bad flag")
			}
			a.ldr(0, uint32(k.Flag))
			a.bl(e.FlagGet)
			a.w(0xE3500000) // cmp r0, #0
			if k.Set {
				next = append(next, a.branch(condEQ))
			} else {
				next = append(next, a.branch(condNE))
			}
		}
		for _, op := range c.Ops {
			if err := a.op(e, op); err != nil {
				return err
			}
		}
		if !c.Cont {
			ends = append(ends, a.branch(condAL))
		}
		for _, n := range next {
			a.here(n)
		}
	}
	for _, n := range ends {
		a.here(n)
	}
	return nil
}

func (a *armAsm) op(e engineFns, op mOp) error {
	switch op.Kind {
	case "msg":
		if e.Msg == 0 {
			return errors.New("missions are not known for this game version yet")
		}
		a.w(0xE1A00004) // mov r0, r4
		a.w(0xE1A01005) // mov r1, r5
		a.ldr(2, 0x2000000|uint32(op.A))
		a.w(0xE3A03000) // mov r3, #0
		a.w(0xE58D3000) // str r3, [sp]
		a.bl(e.Msg)
	case "ask":
		if e.Msg == 0 {
			return errors.New("missions are not known for this game version yet")
		}
		a.w(0xE1A00004) // mov r0, r4
		a.w(0xE1A01005) // mov r1, r5
		a.ldr(2, 0x2000000|uint32(op.A))
		a.w(0xE3A03000) // mov r3, #0
		a.w(0xE58D3000) // str r3, [sp]
		a.bl(e.Msg)
		a.w(0xE58D0004) // str r0, [sp, #4]  (the answer; cancel is 1)
		var ends []int
		for i, arm := range op.Arms {
			if i > 255 {
				return errors.New("too many answers")
			}
			a.w(0xE59D0004)             // ldr r0, [sp, #4]
			a.w(0xE3500000 | uint32(i)) // cmp r0, #i
			next := a.branch(condNE)
			if err := a.cases(e, arm); err != nil {
				return err
			}
			ends = append(ends, a.branch(condAL))
			a.here(next)
		}
		for _, n := range ends {
			a.here(n)
		}
	case "flag", "unflag":
		if op.A <= 0 || op.A >= 0x2000 {
			return errors.New("bad flag")
		}
		a.ldr(0, uint32(op.A))
		if op.Kind == "flag" {
			a.bl(e.FlagSet)
		} else {
			a.bl(e.FlagClear)
		}
	case "fight":
		if e.Battle == 0 {
			return errors.New("missions are not known for this game version yet")
		}
		if op.A <= 0 || op.A > 0xffff {
			return errors.New("bad enemy group")
		}
		// mode 2: as for story bosses, a lost battle does not send the
		// party back to the last sanctum
		a.w(0xE1A00004) // mov r0, r4
		a.ldr(1, uint32(op.A))
		a.w(0xE3A02002) // mov r2, #2
		a.ldr(3, uint32(op.B))
		a.ldr(12, uint32(op.C))
		a.w(0xE58DC000) // str ip, [sp]
		a.bl(e.Battle)
	case "pos":
		// the entrance a battle comes back to: where Matthew stands now
		for _, row := range e.EntRows[op.A] {
			a.bl(e.Player)
			a.ldr(1, row)
			for k := 0; k < 3; k++ {
				a.w(0xE5902000 | uint32(0x5c+4*k)) // ldr r2, [r0, #0x5c+4k]
				a.w(0xE5812000 | uint32(4+4*k))    // str r2, [r1, #4+4k]
			}
			a.w(0xE2803C01) // add r3, r0, #0x100
			a.w(0xE1D321B2) // ldrh r2, [r3, #0x12]
			a.w(0xE5812010) // str r2, [r1, #16]
		}
	case "row":
		// an original event row of the area, as if the game had found it
		if e.Dispatch == 0 {
			return errors.New("missions in Dark Dawn's places are not known for this game version yet")
		}
		a.w(0xE1A00004) // mov r0, r4
		a.ldr(1, uint32(op.A))
		a.bl(e.Dispatch)
	case "scene":
		// the script lies in the code, the routine gets its address:
		// b over it, then r1 = its start (pc-relative)
		if e.RunScript == 0 {
			return errors.New("scenes are not known for this game version yet")
		}
		if len(op.Data) == 0 || len(op.Data)%4 != 0 || len(op.Data) > 0x3000 {
			return errors.New("bad scene")
		}
		skip := a.branch(condAL)
		start := len(a.code)
		data := sceneReloc(op.Data, a.base+uint32(4*start)) // its names and lists (szene.go)
		for o := 0; o < len(data); o += 4 {
			a.w(le.Uint32(data[o:]))
		}
		a.here(skip)
		// pc reads 8 ahead: back from here+8 to the start
		back := uint32(4*(len(a.code)-start) + 8)
		a.w(0xE1A0100F) // mov r1, pc
		for back > 0 {
			step := back
			if step > 0x3FC {
				step = 0x3FC
			}
			a.w(0xE2411F00 | step>>2) // sub r1, r1, #step (rotated by 30: step/4 << 2)
			back -= step
		}
		a.w(0xE1A00004) // mov r0, r4
		a.bl(e.RunScript)
	case "scenefile":
		// a scene in a file of its own (szenendatei.go)
		if e.Loader == 0 {
			return errors.New("scene file without its loader")
		}
		a.w(0xE1A00004) // mov r0, r4
		a.ldr(1, uint32(op.A))
		a.bl(e.Loader)
	case "pay":
		// pay A coins: Arms[0] when the party has them (they are taken),
		// else Arms[1] (funktion.go)
		if op.A < 0 || op.A > 99999 || len(op.Arms) != 2 {
			return errors.New("bad price")
		}
		a.bl(e.Save)
		a.w(0xE2800A02) // add r0, r0, #0x2000
		a.w(0xE5901BE8) // ldr r1, [r0, #0xbe8]
		a.ldr(2, uint32(op.A))
		a.w(0xE1510002) // cmp r1, r2
		broke := a.branch(condLT)
		a.w(0xE0411002) // sub r1, r1, r2
		a.w(0xE5801BE8) // str r1, [r0, #0xbe8]
		if err := a.cases(e, op.Arms[0]); err != nil {
			return err
		}
		end := a.branch(condAL)
		a.here(broke)
		if err := a.cases(e, op.Arms[1]); err != nil {
			return err
		}
		a.here(end)
	case "rest":
		// everyone's HP and PP full; B = 1: the downed come back too
		a.bl(e.Save)
		for k := 0; k < 8; k++ {
			a.ldr(3, uint32(0x28+k*0x15c))
			a.w(0xE0803003) // add r3, r0, r3
			a.w(0xE1D314BE) // ldrh r1, [r3, #0x4e]  max HP
			if op.B != 1 {
				a.w(0xE1D325B2) // ldrh r2, [r3, #0x52]  HP
				a.w(0xE3520000) // cmp r2, #0
				a.w(0x11C315B2) // strhne r1, [r3, #0x52]
			} else {
				a.w(0xE1C315B2) // strh r1, [r3, #0x52]
			}
			a.w(0xE1D315B0) // ldrh r1, [r3, #0x50]  max PP
			a.w(0xE1C315B4) // strh r1, [r3, #0x54]
		}
	case "coins":
		if op.A <= 0 || op.A > 999999 {
			return errors.New("bad number of coins")
		}
		a.bl(e.Save)
		a.w(0xE2800A02) // add r0, r0, #0x2000
		a.w(0xE5901BE8) // ldr r1, [r0, #0xbe8]
		a.ldr(2, uint32(op.A))
		a.w(0xE0811002) // add r1, r1, r2
		a.ldr(2, 999999)
		a.w(0xE1510002) // cmp r1, r2
		a.w(0xC1A01002) // movgt r1, r2
		a.w(0xE5801BE8) // str r1, [r0, #0xbe8]
	case "item":
		if op.A <= 0 || op.A > 0x1ff {
			return errors.New("bad item")
		}
		// Matthew's 15 slots (u16: item | 0x200 equipped | (count-1)<<11);
		// B = 1: the item stacks (up to 30), add to its slot if there is one
		var dones []int
		if op.B == 1 {
			a.bl(e.Save)
			a.w(0xE28010DA) // add r1, r0, #0xda
			a.ldr(0, uint32(op.A))
			a.w(0xE3A0300F) // mov r3, #15
			loop := len(a.code)
			a.w(0xE1D120B0) // ldrh r2, [r1]
			a.w(0xE1A0CB82) // lsl ip, r2, #23
			a.w(0xE1A0CBAC) // lsr ip, ip, #23
			a.w(0xE15C0000) // cmp ip, r0
			nx := a.branch(condNE)
			a.w(0xE1A0C5A2)      // lsr ip, r2, #11
			a.w(0xE35C001D)      // cmp ip, #29
			nx2 := a.branch(0xA) // bge
			a.w(0xE2822B02)      // add r2, r2, #0x800
			a.w(0xE1C120B0)      // strh r2, [r1]
			dones = append(dones, a.branch(condAL))
			a.here(nx)
			a.here(nx2)
			a.w(0xE2811002) // add r1, r1, #2
			a.w(0xE2533001) // subs r3, r3, #1
			a.branchBack(condNE, loop)
		}
		// else the first free slot
		a.bl(e.Save)
		a.w(0xE28010DA) // add r1, r0, #0xda
		a.w(0xE3A0300F) // mov r3, #15
		loop := len(a.code)
		a.w(0xE1D120B0) // ldrh r2, [r1]
		a.w(0xE3520000) // cmp r2, #0
		found := a.branch(condEQ)
		a.w(0xE2811002) // add r1, r1, #2
		a.w(0xE2533001) // subs r3, r3, #1
		a.branchBack(condNE, loop)
		dones = append(dones, a.branch(condAL))
		a.here(found)
		a.ldr(2, uint32(op.A))
		a.w(0xE1C120B0) // strh r2, [r1]
		for _, d := range dones {
			a.here(d)
		}
	default:
		return errors.New("unknown mission step " + op.Kind)
	}
	return nil
}

// callbackCode: a talk callback. The event thread calls it with r0 = the
// event id (the person's actor slot) and the field object in r6 (the
// dispatcher keeps it there across the call).
func callbackCode(e engineFns, addr uint32, cs []mCase) ([]byte, error) {
	a := &armAsm{base: addr}
	a.w(0xE92D4070) // push {r4, r5, r6, lr}
	a.w(0xE1A04006) // mov r4, r6  (field)
	a.w(0xE1A05000) // mov r5, r0  (actor)
	a.w(0xE24DD008) // sub sp, sp, #8
	if err := a.cases(e, cs); err != nil {
		return nil, err
	}
	a.w(0xE28DD008) // add sp, sp, #8
	a.w(0xE3A00000) // mov r0, #0
	a.w(0xE8BD8070) // pop {r4, r5, r6, pc}
	return a.bytes()
}

// initCode: the area's start routine (this, field): the template's own
// routine first (music), then the entrance cases.
func initCode(e engineFns, addr, orig uint32, cs []mCase) ([]byte, error) {
	a := &armAsm{base: addr}
	a.w(0xE92D4070) // push {r4, r5, r6, lr}
	a.w(0xE24DD008) // sub sp, sp, #8
	a.w(0xE1A04001) // mov r4, r1  (field)
	a.w(0xE3A05000) // mov r5, #0
	a.bl(orig)
	a.bl(e.Save)
	a.w(0xE2800B0B) // add r0, r0, #0x2c00
	a.w(0xE1D060F2) // ldrsh r6, [r0, #2]  (entrance)
	if err := a.cases(e, cs); err != nil {
		return nil, err
	}
	a.w(0xE28DD008) // add sp, sp, #8
	a.w(0xE8BD8070) // pop {r4, r5, r6, pc}
	return a.bytes()
}

// tmplInitSlot: file offset of the start routine's pointer in the template
// overlay's function table.
const tmplInitSlot = 0x3f8

// appendCode adds the callbacks behind the overlay, points the event rows
// whose param is codeMark|n at callback n, and puts in a start routine if
// there are entrance cases.
func appendCode(ov []byte, e engineFns, cbs [][]mCase, start []mCase) ([]byte, error) {
	if len(cbs) == 0 && len(start) == 0 {
		return ov, nil
	}
	for len(ov)%4 != 0 {
		ov = append(ov, 0)
	}
	e.EntRows = map[int][]uint32{}
	if et := le.Uint32(ov[litEntrance:]); et >= ML.FieldBase {
		for o := int(et - ML.FieldBase); o+32 <= len(ov) && le.Uint32(ov[o:]) != 0xffff; o += 32 {
			n := int(le.Uint32(ov[o:]))
			e.EntRows[n] = append(e.EntRows[n], ML.FieldBase+uint32(o))
		}
	}
	addrs := make([]uint32, len(cbs))
	for i, cs := range cbs {
		addrs[i] = ML.FieldBase + uint32(len(ov))
		c, err := callbackCode(e, addrs[i], cs)
		if err != nil {
			return nil, err
		}
		ov = append(ov, c...)
	}
	evAt := int(le.Uint32(ov[litEvents:]) - ML.FieldBase)
	for o := evAt; o+16 <= len(ov) && le.Uint32(ov[o:]) != 0xffffffff; o += 16 {
		if p := le.Uint32(ov[o+12:]); p&0xF0000000 == codeMark && le.Uint16(ov[o+10:])&0xf == 2 {
			n := int(p &^ codeMark)
			if n < len(addrs) {
				le.PutUint32(ov[o+12:], addrs[n])
			}
		}
	}
	if len(start) > 0 {
		if le.Uint32(ov[tmplInitSlot:]) != e.AreaInit {
			return nil, errors.New("area template: start routine not found")
		}
		at := ML.FieldBase + uint32(len(ov))
		c, err := initCode(e, at, e.AreaInit, start)
		if err != nil {
			return nil, err
		}
		ov = append(ov, c...)
		le.PutUint32(ov[tmplInitSlot:], at)
	}
	return ov, nil
}

// missionPlan is what one town gets from the project's missions.
type missionPlan struct {
	cases map[int][]mCase // person index -> talk cases before their own texts
	ents  []areaEntrance  // battle return entrances
	start []mCase         // start routine: win entrance -> step flag
	shops []townShop      // shop scripts (talk rows with action 3)
	trig  trigBuilt       // triggers: rows, scripts, cells (ausloeser.go)
}

// rewardWords: "You receive: X and N coins." in the game's languages.
var rewardWords = map[string][4]string{
	"de": {"Du erhältst: ", "%d Münzen", " und ", "."},
	"en": {"You receive: ", "%d coins", " and ", "."},
	"fr": {"Vous recevez: ", "%d pièces", " et ", "."},
	"it": {"Ricevi: ", "%d monete", " e ", "."},
	"es": {"Recibes: ", "%d monedas", " y ", "."},
}

// rewardText says what the player gets, in language code lang (item: the
// item's name in that language).
func rewardText(lang string, coins int, item string) string {
	w, ok := rewardWords[lang]
	if !ok {
		w = rewardWords["en"]
	}
	var parts []string
	if item != "" {
		// a leading grammar code ({F1xx}) stays in front of the capital
		pre, rest := "", item
		for _, t := range msgTokens(item) {
			if t.code == "" {
				break
			}
			pre += t.s
		}
		rest = item[len(pre):]
		r := []rune(rest)
		if len(r) > 0 {
			rest = strings.ToUpper(string(r[:1])) + string(r[1:])
		}
		parts = append(parts, pre+rest)
	}
	if coins > 0 {
		parts = append(parts, fmt.Sprintf(w[1], coins))
	}
	if len(parts) == 0 {
		return ""
	}
	return w[0] + strings.Join(parts, w[2]) + w[3]
}

// mTexts: what planMissions needs for texts: the game's items (by
// number), a project text in every language, the reward text in every
// language ("" in all: none).
type mTexts struct {
	items  []gameItem
	lt     func(src string, tr trField) langText
	reward func(coins, item int) langText
}

// missionTexts: mTexts of this ROM and project.
func (r *ROM) missionTexts() mTexts {
	return mTexts{items: r.missionItems(), lt: r.lt, reward: r.rewardLT}
}

// rewardLT: the reward text in each language of the ROM (item names from
// that language's item list).
func (r *ROM) rewardLT(coins, item int) langText {
	t := langText{}
	for _, l := range r.romLangs() {
		name := ""
		if item > 0 {
			its := r.itemsIn(l.ID)
			if item < len(its) {
				name = its[item].Name
			}
		}
		s := rewardText(l.Code, coins, name)
		if s == "" {
			return nil
		}
		t[l.Code] = s
		if l.Code == "en" || t[""] == "" {
			t[""] = s
		}
	}
	if len(t) == 0 {
		return nil
	}
	return t
}

// itemsIn: the item list in a language of the ROM (read once).
func (r *ROM) itemsIn(lang int) []gameItem {
	if r.itemsByLang == nil {
		r.itemsByLang = map[int][]gameItem{}
	}
	if its, ok := r.itemsByLang[lang]; ok {
		return its
	}
	keep := r.Lang
	its := gameItems(r, lang)
	r.Lang = keep
	r.itemsByLang[lang] = its
	return its
}

// planMissions collects the steps that take place in town (area number area).
// msg adds a text to the town's text file and returns its number; items
// names the game's items (for the reward text).
func planMissions(ms []Mission, town string, area int, people []PlanFigur, hcell func(x, z float64) float64, msg func(langText) int, tx mTexts) (*missionPlan, error) {
	items := tx.items
	// every flag once, all in the free ranges
	used := map[int]string{}
	for mi, m := range ms {
		for si, s := range m.Schritte {
			if s.Merker == 0 && (mi >= 32 || si >= missionSteps) {
				return nil, fmt.Errorf("mission %q step %d: no story flag (open the project in the editor once)", m.Name, si+1)
			}
			d, c := stepFlags(mi, si, s)
			fs := []int{d}
			if s.Art == "kampf" && (s.Muenzen > 0 || s.Gegenstand > 0) {
				fs = append(fs, c)
			}
			for _, f := range fs {
				if !missionFlagOK(f) {
					return nil, fmt.Errorf("mission %q step %d: story flag %#x outside the free range", m.Name, si+1, f)
				}
				if o, dup := used[f]; dup {
					return nil, fmt.Errorf("mission %q step %d: story flag %#x also used by %s", m.Name, si+1, f, o)
				}
				used[f] = fmt.Sprintf("%q step %d", m.Name, si+1)
			}
		}
	}
	byID := map[string]int{}
	for i, m := range ms {
		byID[m.ID] = i
	}
	figIdx := func(id string) int {
		for i, p := range people {
			if id != "" && p.ID == id {
				return i
			}
		}
		return -1
	}
	mp := &missionPlan{cases: map[int][]mCase{}}
	type after struct {
		fig   int
		conds []mCond
		ops   []mOp
	}
	var claims, afters []after
	nextEnt := 60
	text := func(t string) string {
		if t = strings.TrimSpace(t); t == "" {
			return "…"
		}
		return t
	}
	for mi, m := range ms {
		var pre []mCond
		switch {
		case m.Ab == "dd":
			pre = []mCond{{Flag: flagAfterDD, Set: true}}
		case strings.HasPrefix(m.Ab, "m:"):
			oi, ok := byID[m.Ab[2:]]
			if !ok || oi == mi || len(ms[oi].Schritte) == 0 {
				return nil, fmt.Errorf("mission %q: unknown mission before it", m.Name)
			}
			last, _ := stepFlags(oi, len(ms[oi].Schritte)-1, ms[oi].Schritte[len(ms[oi].Schritte)-1])
			pre = []mCond{{Flag: last, Set: true}}
		}
		for si, s := range m.Schritte {
			if s.Stadt != town {
				continue
			}
			where := fmt.Sprintf("mission %q step %d", m.Name, si+1)
			fig := s.Figur
			if s.FigurID != "" {
				fig = figIdx(s.FigurID)
			}
			if fig < 0 || fig >= len(people) {
				return nil, fmt.Errorf("%s: person not in %s", where, town)
			}
			done, claimed := stepFlags(mi, si, s)
			open := append([]mCond(nil), pre...)
			if si > 0 {
				prev, _ := stepFlags(mi, si-1, m.Schritte[si-1])
				open = append(open, mCond{Flag: prev, Set: true})
			}
			open = append(open, mCond{Flag: done})
			// reward ops and text
			var reward []mOp
			if s.Muenzen > 0 {
				reward = append(reward, mOp{Kind: "coins", A: min(s.Muenzen, 999999)})
			}
			if s.Gegenstand > 0 {
				if s.Gegenstand >= len(items) || items[s.Gegenstand].Name == "" {
					return nil, fmt.Errorf("%s: unknown item", where)
				}
				it := items[s.Gegenstand]
				st := 0
				if it.Stacks {
					st = 1
				}
				reward = append(reward, mOp{Kind: "item", A: s.Gegenstand, B: st})
			}
			if rt := tx.reward(s.Muenzen, s.Gegenstand); rt != nil {
				reward = append(reward, mOp{Kind: "msg", A: msg(rt)})
			}
			ops := []mOp{{Kind: "msg", A: msg(tx.lt(text(s.Text), s.Tr["text"]))}}
			switch s.Art {
			case "reden":
				ops = append(ops, mOp{Kind: "flag", A: done})
				ops = append(ops, reward...)
			case "kampf":
				if s.Gruppe <= 0 {
					return nil, fmt.Errorf("%s: no enemies chosen", where)
				}
				if nextEnt > 250 {
					return nil, errors.New("too many battles in " + town)
				}
				p := people[fig]
				win, lose := nextEnt, nextEnt+1
				nextEnt += 2
				// come back in front of the person, facing them
				rad := p.Dir * math.Pi / 180
				x, z := p.X+1.5*math.Sin(rad), p.Z-1.5*math.Cos(rad)
				back := planGameDir(math.Mod(p.Dir+180, 360))
				for _, n := range []int{win, lose} {
					mp.ents = append(mp.ents, areaEntrance{Nr: n, X: x, Y: hcell(x, z), Z: z, Dir: back})
				}
				ops = append(ops, mOp{Kind: "pos", A: win}, mOp{Kind: "pos", A: lose}, mOp{Kind: "fight", A: s.Gruppe, B: area | win<<16, C: area | lose<<16})
				mp.start = append(mp.start, mCase{Conds: []mCond{{Ent: win}}, Ops: []mOp{{Kind: "flag", A: done}}})
				if len(reward) > 0 {
					// handed over when talking to the person after the win
					first := []mOp{}
					if t := strings.TrimSpace(s.Danach); t != "" {
						first = append(first, mOp{Kind: "msg", A: msg(tx.lt(t, s.Tr["danach"]))})
					}
					first = append(first, mOp{Kind: "flag", A: claimed})
					claims = append(claims, after{fig, []mCond{{Flag: done, Set: true}, {Flag: claimed}}, append(first, reward...)})
				}
			case "raten":
				zi := figIdx(s.Ziel)
				if zi < 0 {
					return nil, fmt.Errorf("%s: the right person is not in %s", where, town)
				}
				// the asker repeats the riddle while it is open
				mp.cases[fig] = append(mp.cases[fig], mCase{Conds: open, Ops: ops})
				fig = zi
				ops = append([]mOp{{Kind: "msg", A: msg(tx.lt(text(s.ZielText), s.Tr["zielText"]))}, {Kind: "flag", A: done}}, reward...)
				if strings.TrimSpace(s.FalschText) != "" {
					n := msg(tx.lt(s.FalschText, s.Tr["falschText"]))
					for _, w := range s.Falsche {
						if wi := figIdx(w); wi >= 0 && wi != zi {
							mp.cases[wi] = append(mp.cases[wi], mCase{Conds: open, Ops: []mOp{{Kind: "msg", A: n}}})
						}
					}
				}
			default:
				return nil, fmt.Errorf("%s: unknown kind %q", where, s.Art)
			}
			mp.cases[fig] = append(mp.cases[fig], mCase{Conds: open, Ops: ops})
			if t := strings.TrimSpace(s.Danach); t != "" {
				who := fig
				if s.Art == "raten" {
					who = s.Figur
					if s.FigurID != "" {
						who = figIdx(s.FigurID)
					}
				}
				afters = append(afters, after{who, []mCond{{Flag: done, Set: true}}, []mOp{{Kind: "msg", A: msg(tx.lt(t, s.Tr["danach"]))}}})
			}
		}
	}
	// rewards still to hand over, then texts for done steps (latest first)
	// (rewards first: they wait only for the win, whatever else is open)
	for i := len(claims) - 1; i >= 0; i-- {
		c := claims[i]
		mp.cases[c.fig] = append([]mCase{{Conds: c.conds, Ops: c.ops}}, mp.cases[c.fig]...)
	}
	for i := len(afters) - 1; i >= 0; i-- {
		a := afters[i]
		mp.cases[a.fig] = append(mp.cases[a.fig], mCase{Conds: a.conds, Ops: a.ops})
	}
	return mp, nil
}

// gameItem: an item's name in the given text language ("" for unused items:
// empty or Japanese placeholder names) and whether it stacks (flag 0x10:
// up to 30 in one slot).
type gameItem struct {
	Name   string
	Stacks bool
}

func gameItems(r *ROM, lang int) []gameItem {
	g, err := LoadGame(r, lang)
	if err != nil {
		return nil
	}
	list, err := g.ItemList()
	if err != nil {
		return nil
	}
	out := make([]gameItem, len(list))
	for i, it := range list {
		n := strings.TrimSpace(it.Name)
		for _, c := range n {
			if c >= 0x3000 {
				n = ""
				break
			}
		}
		if i == 0 {
			n = ""
		}
		out[i] = gameItem{n, it.Flags&0x10 != 0}
	}
	return out
}

// textLang: the language the build writes its own texts in (EU: German).
func textLang() int {
	if ML.Code == "BO5P" {
		return 2
	}
	return 1
}

// missionItems: the item list for reward texts, read once per build.
func (r *ROM) missionItems() []gameItem {
	if r.items == nil {
		lang := r.Lang
		r.items = gameItems(r, textLang())
		r.Lang = lang
	}
	return r.items
}
