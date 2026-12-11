package main

// flagwrap.go: make an overlay's code read some story flags as "clear" after
// the end of the game (flag 0x711). Every call of the flag getter whose
// argument is one of those flags goes to a small helper behind the overlay:
// get(f) && !get(0x711). ARM and Thumb code.

import "fmt"

// armWrites reports whether an ARM instruction writes register reg, and
// whether the backwards search has to stop at it (calls, branches).
func armWrites(w uint32, reg int) (writes, stop bool) {
	if w>>28 == 0xF {
		return false, true
	}
	rd := int((w >> 12) & 0xF)
	switch (w >> 25) & 7 {
	case 5: // b, bl
		return false, true
	case 4: // ldm/stm
		return w&(1<<20) != 0 && w&(1<<uint(reg)) != 0, false
	case 2, 3: // ldr/str
		return w&(1<<20) != 0 && rd == reg, false
	case 0, 1:
		if w&0x0FFFFFD0 == 0x012FFF10 { // bx, blx reg
			return false, true
		}
		if w&0x0E000090 == 0x00000090 && w&(1<<25) == 0 { // multiply / extra loads
			return int((w>>16)&0xF) == reg || rd == reg, false
		}
		op := (w >> 21) & 0xF
		if op >= 8 && op <= 11 { // tst teq cmp cmn
			return false, false
		}
		return rd == reg, false
	}
	return false, false
}

func armRotImm(w uint32) uint32 {
	v, rot := w&0xFF, ((w>>8)&0xF)*2
	return v>>rot | v<<(32-rot)
}

// armArgOf: the value r0 holds at the ARM call at file offset o (ok=false
// when it cannot be told).
func armArgOf(ov []byte, o int) (uint32, bool) {
	want := 0 // register whose value is wanted
	for k := 1; k <= 10 && o-4*k >= 0; k++ {
		p := o - 4*k
		w := le.Uint32(ov[p:])
		if w>>28 == 0xE {
			rd := int((w >> 12) & 0xF)
			if w&0x0FFF0000 == 0x059F0000 && rd == want { // ldr rd, [pc, #+imm]
				lit := p + 8 + int(w&0xFFF)
				if lit+4 > len(ov) {
					return 0, false
				}
				return le.Uint32(ov[lit:]), true
			}
			if w&0x0FEF0000 == 0x03A00000 && rd == want { // mov rd, #imm
				return armRotImm(w), true
			}
			if w&0x0FEF0FF0 == 0x01A00000 && rd == want { // mov rd, rm
				want = int(w & 0xF)
				continue
			}
		}
		wr, stop := armWrites(w, want)
		if stop || wr {
			return 0, false
		}
	}
	return 0, false
}

// thumbWrites: the low register a Thumb instruction writes (-1 none),
// stop for control flow.
func thumbWrites(h uint16) (rd int, stop bool) {
	switch {
	case h < 0x2000: // shifts, add/sub
		return int(h & 7), false
	case h < 0x2800, h >= 0x3000 && h < 0x4000: // mov/add/sub imm8
		return int(h>>8) & 7, false
	case h < 0x3000: // cmp imm
		return -1, false
	case h < 0x4400:
		op := (h >> 6) & 0xF
		if op == 8 || op == 0xA || op == 0xB {
			return -1, false
		}
		return int(h & 7), false
	case h < 0x4800:
		op := (h >> 8) & 3
		if op == 0 || op == 2 {
			return int(h&7 | (h>>4)&8), false
		}
		if op == 3 {
			return -1, true
		}
		return -1, false
	case h < 0x5000:
		return int(h>>8) & 7, false
	case h < 0x9000:
		if h&0x0800 != 0 {
			return int(h & 7), false
		}
		return -1, false
	case h < 0xA000:
		if h&0x0800 != 0 {
			return int(h>>8) & 7, false
		}
		return -1, false
	case h < 0xB000:
		return int(h>>8) & 7, false
	case h < 0xC000:
		if h&0xFE00 == 0xBC00 && h&1 != 0 { // pop with r0
			return 0, false
		}
		if h&0xFF00 == 0xBD00 {
			return -1, true
		}
		return -1, false
	case h < 0xD000:
		if h&0x0800 != 0 && h&1 != 0 {
			return 0, false
		}
		return -1, false
	}
	return -1, true
}

// thumbArgOf: the value r0 holds at the Thumb call at file offset o.
func thumbArgOf(ov []byte, o int, base uint32) (uint32, bool) {
	want := 0
	for k := 1; k <= 12 && o-2*k >= 0; k++ {
		p := o - 2*k
		h := le.Uint16(ov[p:])
		if p >= 2 && le.Uint16(ov[p-2:])>>11 == 0x1E { // second half of a bl/blx
			return 0, false
		}
		if h&0xF800 == 0x4800 && int(h>>8)&7 == want { // ldr rd, [pc, #imm]
			lit := int(((base+uint32(p)+4)&^3)-base) + int(h&0xFF)*4
			if lit+4 > len(ov) {
				return 0, false
			}
			return le.Uint32(ov[lit:]), true
		}
		if h&0xF800 == 0x2000 && int(h>>8)&7 == want { // movs rd, #imm8
			return uint32(h & 0xFF), true
		}
		if (h&0xFFC0 == 0x1C00 || h&0xFFC0 == 0x0000) && int(h&7) == want { // adds rd, rm, #0 / lsls rd, rm, #0
			want = int(h>>3) & 7
			continue
		}
		if h&0xFF00 == 0x4600 && int(h&7|(h>>4)&8) == want { // mov rd, rm
			want = int(h>>3) & 0xF
			if want > 7 {
				return 0, false
			}
			continue
		}
		rd, stop := thumbWrites(h)
		if stop || rd == want {
			return 0, false
		}
	}
	return 0, false
}

// wrapFlagGets changes the overlay ovl; returns the number of calls changed.
func (r *ROM) wrapFlagGets(e engineFns, ovl int, flags []uint32) (int, error) {
	return r.wrapFlagGetsMode(e, ovl, flags, false)
}

// wrapFlagGetsInPlace wraps FlagGet(flag) calls in a resident overlay that
// cannot grow (its bss already reaches the next overlay's load address). The
// wrap stub is written into a run of free (zero) bytes inside the overlay
// instead of appended, so the overlay keeps its size. gapOff is a 4-aligned
// file offset of a zero region at least 64 bytes long. The flags read as
// clear after the end (0x711 set); the normal game is unchanged.
func (r *ROM) wrapFlagGetsInPlace(e engineFns, ovl int, flags []uint32, gapOff int) (int, error) {
	ov, err := r.overlay(ovl)
	if err != nil {
		return 0, err
	}
	ovt := le.Uint32(r.Data[0x50:])
	ent := r.Data[ovt+uint32(32*ovl):]
	base := le.Uint32(ent[4:])
	if gapOff%4 != 0 || gapOff+64 > len(ov) {
		return 0, fmt.Errorf("wrapInPlace: Lücke %#x ungeeignet", gapOff)
	}
	want := map[uint32]bool{}
	for _, f := range flags {
		want[f] = true
	}
	type site struct {
		o     int
		thumb bool
	}
	var sites []site
	for o := 0; o+4 <= len(ov); o += 4 { // ARM bl FlagGet
		w := le.Uint32(ov[o:])
		if w>>28 == 0xF || w&0x0F000000 != 0x0B000000 {
			continue
		}
		off := int32(w<<8) >> 6
		if uint32(int32(base)+int32(o)+8+off) != e.FlagGet {
			continue
		}
		if v, ok := armArgOf(ov, o); ok && want[v] {
			sites = append(sites, site{o, false})
		}
	}
	for o := 0; o+4 <= len(ov); o += 2 { // Thumb bl FlagGet
		h1, h2 := le.Uint16(ov[o:]), le.Uint16(ov[o+2:])
		if h1>>11 != 0x1E || h2>>11 != 0x1D {
			continue
		}
		off := int32(uint32(h1&0x7FF)<<21) >> 9
		off |= int32(h2&0x7FF) << 1
		if (uint32(int32(base)+int32(o)+4+off))&^3 != e.FlagGet {
			continue
		}
		if v, ok := thumbArgOf(ov, o, base); ok && want[v] {
			sites = append(sites, site{o, true})
		}
	}
	if len(sites) == 0 {
		return 0, nil
	}
	at := base + uint32(gapOff)
	a := &armAsm{base: at}
	a.w(0xE92D4010) // push {r4, lr}
	a.bl(e.FlagGet) // r0 still holds the wrapped flag
	a.w(0xE3500000) // cmp r0, #0
	a.w(0x08BD8010) // popeq {r4, pc}: flag clear -> return 0
	a.ldr(0, flagAfterDD)
	a.bl(e.FlagGet) // after the end?
	a.w(0xE3500000) // cmp r0, #0
	a.w(0x03A00001) // moveq r0, #1: not after the end -> flag reads set
	a.w(0x13A00000) // movne r0, #0: after the end -> flag reads clear
	a.w(0xE8BD8010) // pop {r4, pc}
	code, err := a.bytes()
	if err != nil {
		return 0, err
	}
	for i := 0; i < len(code); i++ { // the gap must really be free
		if ov[gapOff+i] != 0 {
			return 0, fmt.Errorf("wrapInPlace: Lücke %#x nicht frei", gapOff)
		}
	}
	copy(ov[gapOff:], code)
	for _, s := range sites {
		pc := base + uint32(s.o)
		if !s.thumb {
			w := le.Uint32(ov[s.o:])
			no := (int32(at) - int32(pc+8)) >> 2
			le.PutUint32(ov[s.o:], w&0xFF000000|uint32(no)&0xFFFFFF)
			continue
		}
		off := int32(at) - int32((pc+4)&^3)
		le.PutUint16(ov[s.o:], 0xF000|uint16(off>>12)&0x7FF)
		le.PutUint16(ov[s.o+2:], 0xE800|uint16(off>>1)&0x7FE)
	}
	if err := r.setOverlay(ovl, ov); err != nil {
		return 0, err
	}
	return len(sites), nil
}

// wrapFlagGetsMode: setAfter false reads the flags as clear after the end,
// true reads them as set after the end.
func (r *ROM) wrapFlagGetsMode(e engineFns, ovl int, flags []uint32, setAfter bool) (int, error) {
	ov, err := r.overlay(ovl)
	if err != nil {
		return 0, err
	}
	ovt := le.Uint32(r.Data[0x50:])
	ent := r.Data[ovt+uint32(32*ovl):]
	base := le.Uint32(ent[4:])
	ram := int(le.Uint32(ent[8:]) + le.Uint32(ent[12:]))
	if f, ok := r.ovlFixes[ovl]; ok {
		ram = int(f.ram + f.bss)
	}
	want := map[uint32]bool{}
	for _, f := range flags {
		want[f] = true
	}
	type site struct {
		o     int
		thumb bool
	}
	var sites []site
	for o := 0; o+4 <= len(ov); o += 4 {
		w := le.Uint32(ov[o:])
		if w>>28 == 0xF || w&0x0F000000 != 0x0B000000 {
			continue
		}
		off := int32(w<<8) >> 6
		if uint32(int32(base)+int32(o)+8+off) != e.FlagGet {
			continue
		}
		if v, ok := armArgOf(ov, o); ok && want[v] {
			sites = append(sites, site{o, false})
		}
	}
	for o := 0; o+4 <= len(ov); o += 2 {
		h1, h2 := le.Uint16(ov[o:]), le.Uint16(ov[o+2:])
		if h1>>11 != 0x1E || h2>>11 != 0x1D {
			continue
		}
		off := int32(uint32(h1&0x7FF)<<21) >> 9
		off |= int32(h2&0x7FF) << 1
		t := (uint32(int32(base) + int32(o) + 4 + off)) &^ 3
		if t != e.FlagGet {
			continue
		}
		if v, ok := thumbArgOf(ov, o, base); ok && want[v] {
			sites = append(sites, site{o, true})
		}
	}
	if len(sites) == 0 {
		return 0, nil
	}
	for len(ov) < ram {
		ov = append(ov, 0)
	}
	for len(ov)%4 != 0 {
		ov = append(ov, 0)
	}
	at := base + uint32(len(ov))
	a := &armAsm{base: at}
	a.w(0xE92D4010) // push {r4, lr}
	a.bl(e.FlagGet)
	a.w(0xE3500000) // cmp r0, #0
	if setAfter {
		a.w(0x18BD8010) // popne {r4, pc}: set anyway
		a.ldr(0, flagAfterDD)
		a.bl(e.FlagGet) // else: set after the end
		a.w(0xE8BD8010) // pop {r4, pc}
	} else {
		a.w(0x08BD8010) // popeq {r4, pc}
		a.ldr(0, flagAfterDD)
		a.bl(e.FlagGet)
		a.w(0xE3500000) // cmp r0, #0
		a.w(0x03A00001) // moveq r0, #1
		a.w(0x13A00000) // movne r0, #0
		a.w(0xE8BD8010) // pop {r4, pc} (returns to Thumb callers too)
	}
	code, err := a.bytes()
	if err != nil {
		return 0, err
	}
	ov = append(ov, code...)
	for _, s := range sites {
		pc := base + uint32(s.o)
		if !s.thumb {
			w := le.Uint32(ov[s.o:])
			no := (int32(at) - int32(pc+8)) >> 2
			le.PutUint32(ov[s.o:], w&0xFF000000|uint32(no)&0xFFFFFF)
			continue
		}
		off := int32(at) - int32((pc+4)&^3)
		le.PutUint16(ov[s.o:], 0xF000|uint16(off>>12)&0x7FF)
		le.PutUint16(ov[s.o+2:], 0xE800|uint16(off>>1)&0x7FE)
	}
	if err := r.setOverlay(ovl, ov); err != nil {
		return 0, err
	}
	return len(sites), nil
}

// wrapFlagsIn applies wrapFlagGets to several overlays.
func (r *ROM) wrapFlagsIn(ovls []int, flags []uint32, logf func(string, ...any)) error {
	e, err := r.engine()
	if err != nil {
		return err
	}
	total := 0
	for _, o := range ovls {
		n, err := r.wrapFlagGets(e, o, flags)
		if err != nil {
			return fmt.Errorf("Overlay %d: %v", o, err)
		}
		total += n
	}
	logf("  %d Abfragen in %d Overlays", total, len(ovls))
	return nil
}
