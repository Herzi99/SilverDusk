package main

// More memory on a DSi or 3DS ("Mehr Speicher auf DSi/3DS", project key
// "mehrSpeicherDSi", off unless set).
//
// The game takes nearly all its memory from one expanded heap of Nintendo's
// NITRO-System ("EXPH"), made at start from the main arena: 0x02203038 to
// 0x023E0000, some 1.8 MiB. A DS has 4 MiB of main memory, mirrored over
// 0x02000000-0x02FFFFFF; a DS debugger has 8 MiB; a DSi or 3DS in DSi mode
// has 16 MiB. Where more than 4 MiB can be reached, a small routine gives
// the heap one more free block at the end of its free list, as Silver Dawn
// does on the PC (src/game/heap_extension.cpp there): the list is kept in
// the order of addresses, so the heap takes from that block only what its
// own memory cannot hold (and what it takes from the top).
//
// The routine runs right after the game has made its heap, at every start;
// after a soft reset the heap still has the block. It does nothing unless
// all of these hold:
//   - the heap is the game's ("EXPH");
//   - no loader has changed the game's card code: a sum over 16 KiB around
//     the card read routine is the one the build saw. A loader that reads
//     the game from an SD card (nds-bootstrap, as TWiLight Menu++ starts DS
//     games on a DSi or 3DS) patches that code and keeps its own cache of the
//     ROM in exactly the memory above 4 MiB;
//   - nds-bootstrap's card engine is not at 0x027FC000 (its first word is
//     its own address), a second check for the same;
//   - the memory above 4 MiB is no mirror: 16 words of the card code differ
//     at +8 MiB (16 MiB: 6 MiB at 0x02800000) or at +4 MiB only (8 MiB:
//     3 MiB at 0x02400000, below the SDK's own area from 0x02700000);
//   - two words written at the new block's start read back (after the data
//     cache line is written out and dropped), so the memory is really there.
// While it looks, the protection region of main memory (the SDK sets 4 MiB)
// is 16 MiB; if a block is added it stays as large as the memory found,
// else the game's region is put back.
// On a DS, in DS mode on a DSi or 3DS, on DraStic and on emulators with 4 MiB,
// the mirror check fails and nothing is written.
//
// The routine lives in the instruction memory (ITCM, 0x01FF8000): the
// game's ITCM block is copied there at every start; the routine is added
// behind it (its zeroed part written out as zeros) and the SDK's default
// start of the ITCM arena is moved behind the routine, so what the game
// takes from that arena never meets it. Everything is found by pattern, the
// same in the European (BO5P) and the American (BO5E) release.

import (
	"bytes"
	"errors"
	"fmt"
)

const (
	dsiMemSignature = 0x45585048 // "EXPH", as read as a word
	dsiMemEngine    = 0x027FC000 // nds-bootstrap's ARM9 card engine for DS games (retail/common/include/locations.h)
	dsiMemWindow    = 0x2000     // bytes summed before and after the card read routine
	dsiMemITCM      = 0x01FF8000
	dsiMemITCMEnd   = 0x02000000
	dsiMemRegion16  = 0x0200002F // protection region: main memory from 0x02000000, 16 MiB, on
)

// dsiMemHook finds the store of the new heap: "mov r1, r0; ldr r0, [pc, #x];
// str r1, [r7, #0x38]" right after the call that makes it.
func dsiMemHook(a9 []byte) (int, error) {
	var hits []int
	for o := 4; o+12 <= len(a9); o += 4 {
		if le.Uint32(a9[o:]) == 0xE1A01000 && le.Uint32(a9[o+4:])&0xFFFFF000 == 0xE59F0000 &&
			le.Uint32(a9[o+8:]) == 0xE5871038 && le.Uint32(a9[o-4:])>>24 == 0xEB {
			hits = append(hits, o+8)
		}
	}
	if len(hits) != 1 {
		return 0, fmt.Errorf("Stelle, an der das Spiel seinen Speicher anlegt, nicht eindeutig gefunden (%d Treffer)", len(hits))
	}
	return hits[0], nil
}

// dsiMemCardRead finds the card read routine of the SDK: its literal pool
// holds 0x040001A4 and 0x04100010 (card registers), and it begins with
// "push {r3-r11, lr}" or "push {r4, lr}" at most 0x120 bytes before.
func dsiMemCardRead(a9 []byte, end int) (int, error) {
	var sig [8]byte
	le.PutUint32(sig[0:], 0x040001A4)
	le.PutUint32(sig[4:], 0x04100010)
	starts := map[int]bool{}
	for i := 0; i+8 <= end; i += 4 {
		if !bytes.Equal(a9[i:i+8], sig[:]) {
			continue
		}
		for b := i - 4; b >= 0 && b >= i-0x120; b -= 4 {
			if w := le.Uint32(a9[b:]); w == 0xE92D4FF8 || w == 0xE92D4010 {
				starts[b] = true
				break
			}
		}
	}
	if len(starts) != 1 {
		return 0, fmt.Errorf("Leseroutine der Karte nicht eindeutig gefunden (%d Treffer)", len(starts))
	}
	for s := range starts {
		return s, nil
	}
	return 0, nil
}

// dsiMemSum is the routine's sum: each word added to the sum turned left by one.
func dsiMemSum(b []byte) uint32 {
	var s uint32
	for i := 0; i+4 <= len(b); i += 4 {
		s = le.Uint32(b[i:]) + (s>>31 | s<<1)
	}
	return s
}

// dsiMemCode assembles the routine at `at` (an ITCM address).
func dsiMemCode(at, winFrom, winTo, sum, probe uint32) ([]byte, error) {
	a := &armAsm{base: at}
	var done []int
	a.w(0xE5871038) // str r1, [r7, #0x38]: what the call replaces
	a.w(0xE92D5FFF) // push {r0-r12, lr}
	a.w(0xE1A04001) // mov r4, r1: the heap
	// the SDK has made the protection region of main memory 4 MiB: 16 MiB
	// while the routine looks (r7 keeps the game's, put back at the end)
	a.w(0xEE167F11) // mrc p15, 0, r7, c6, c1, 0
	a.ldr(0, dsiMemRegion16)
	a.w(0xEE060F11) // mcr p15, 0, r0, c6, c1, 0
	a.w(0xE5940000) // ldr r0, [r4]
	a.ldr(1, dsiMemSignature)
	a.w(0xE1500001) // cmp r0, r1
	done = append(done, a.branch(condNE))
	// the card code as built
	a.ldr(0, winFrom)
	a.ldr(1, winTo)
	a.w(0xE3A02000) // mov r2, #0
	loop := len(a.code)
	a.w(0xE4903004) // ldr r3, [r0], #4
	a.w(0xE0832FE2) // add r2, r3, r2, ror #31
	a.w(0xE1500001) // cmp r0, r1
	a.branchBack(condLO, loop)
	a.ldr(3, sum)
	a.w(0xE1520003) // cmp r2, r3
	done = append(done, a.branch(condNE))
	// no card engine of nds-bootstrap
	a.ldr(0, dsiMemEngine)
	a.w(0xE5901000) // ldr r1, [r0]
	a.w(0xE1500001) // cmp r0, r1
	done = append(done, a.branch(condEQ))
	// mirrors: r8 = differs at +4 MiB, r9 = differs at +8 MiB
	a.ldr(0, probe)
	a.w(0xE3A08000) // mov r8, #0
	a.w(0xE3A09000) // mov r9, #0
	a.w(0xE3A0C501) // mov r12, #0x400000
	a.w(0xE3A02010) // mov r2, #16
	mirror := len(a.code)
	a.w(0xE5901000) // ldr r1, [r0]
	a.w(0xE790300C) // ldr r3, [r0, r12]
	a.w(0xE1510003) // cmp r1, r3
	a.w(0x13A08001) // movne r8, #1
	a.w(0xE790308C) // ldr r3, [r0, r12, lsl #1]
	a.w(0xE1510003) // cmp r1, r3
	a.w(0x13A09001) // movne r9, #1
	a.w(0xE2800004) // add r0, r0, #4
	a.w(0xE2522001) // subs r2, r2, #1
	a.branchBack(condNE, mirror)
	a.w(0xE3590000) // cmp r9, #0
	a.w(0x13A0550A) // movne r5, #0x2800000: 16 MiB
	a.w(0x13A06606) // movne r6, #0x600000
	a.w(0x13A0C02F) // movne r12, #0x2F: the region's size, 16 MiB
	a.w(0x03A05509) // moveq r5, #0x2400000: 8 MiB
	a.w(0x03A06603) // moveq r6, #0x300000
	a.w(0x03A0C02D) // moveq r12, #0x2D: 8 MiB
	a.w(0x03580000) // cmpeq r8, #0
	done = append(done, a.branch(condEQ))
	// the memory is there: written, the cache line written out and dropped, read back
	a.w(0xE3A0A055) // mov r10, #0x55
	a.w(0xE38AACAA) // orr r10, r10, #0xAA00
	a.w(0xE1E0B00A) // mvn r11, r10
	a.w(0xE585A000) // str r10, [r5]
	a.w(0xE585B004) // str r11, [r5, #4]
	a.w(0xEE075F3E) // mcr p15, 0, r5, c7, c14, 1: clean and invalidate the data cache line
	a.w(0xE3A00000) // mov r0, #0
	a.w(0xEE070F9A) // mcr p15, 0, r0, c7, c10, 4: drain the write buffer
	a.w(0xE5952000) // ldr r2, [r5]
	a.w(0xE5953004) // ldr r3, [r5, #4]
	a.w(0xE152000A) // cmp r2, r10
	a.w(0x0153000B) // cmpeq r3, r11
	done = append(done, a.branch(condNE))
	// one free block over it, after the last free block
	a.w(0xE5940028)  // ldr r0, [r4, #0x28]: the free list's last block
	a.ldr(1, 0x4652) // "FR", no attributes
	a.w(0xE5851000)  // str r1, [r5]
	a.w(0xE2462010)  // sub r2, r6, #16: the size after the block's head
	a.w(0xE5852004)  // str r2, [r5, #4]
	a.w(0xE5850008)  // str r0, [r5, #8]: previous
	a.w(0xE3A02000)  // mov r2, #0
	a.w(0xE585200C)  // str r2, [r5, #12]: next
	a.w(0xE3500000)  // cmp r0, #0
	a.w(0x1580500C)  // strne r5, [r0, #12]
	a.w(0x05845024)  // streq r5, [r4, #0x24]: or the list's first
	a.w(0xE5845028)  // str r5, [r4, #0x28]: the list's last
	a.w(0xE0850006)  // add r0, r5, r6
	a.w(0xE584001C)  // str r0, [r4, #0x1c]: the heap's end, for checks that a block lies in the heap
	a.w(0xE38C7402)  // orr r7, r12, #0x2000000: the region stays as large as the memory
	for _, d := range done {
		a.here(d)
	}
	a.w(0xEE067F11) // mcr p15, 0, r7, c6, c1, 0
	a.w(0xE8BD9FFF) // pop {r0-r12, pc}
	return a.bytes()
}

// addDsiMemory puts the routine into the ARM9 program of a ROM being built.
func (r *ROM) addDsiMemory(logf func(string, ...any)) error {
	a9, pp, err := r.arm9Dec()
	if err != nil {
		return err
	}
	ramBase := le.Uint32(r.Data[0x28:])
	listFrom, listTo, loadFrom := le.Uint32(a9[pp:]), le.Uint32(a9[pp+4:]), le.Uint32(a9[pp+8:])
	if listFrom < loadFrom || listTo < listFrom || (listTo-listFrom)%12 != 0 || int(listTo-ramBase) > len(a9) || uint32(pp) >= loadFrom-ramBase {
		return errors.New("Ladeliste des Programms nicht wie erwartet")
	}
	static := int(loadFrom - ramBase) // code and data before the blocks copied at start
	e := a9[listFrom-ramBase:]
	itcmSize, itcmBss := le.Uint32(e[4:]), le.Uint32(e[8:])
	if le.Uint32(e[0:]) != dsiMemITCM || itcmSize%4 != 0 || itcmBss%4 != 0 {
		return errors.New("erster Block der Ladeliste ist nicht der Befehlsspeicher (ITCM)")
	}
	itcmEnd := dsiMemITCM + itcmSize + itcmBss
	// the SDK's default start of the ITCM arena: one word in the program
	var arena []int
	for o := 0; o+4 <= static; o += 4 {
		if le.Uint32(a9[o:]) == itcmEnd {
			arena = append(arena, o)
		}
	}
	if len(arena) != 1 {
		return fmt.Errorf("Beginn des ITCM-Speichers nicht eindeutig gefunden (%d Treffer)", len(arena))
	}
	hook, err := dsiMemHook(a9[:static])
	if err != nil {
		return err
	}
	card, err := dsiMemCardRead(a9, static)
	if err != nil {
		return err
	}
	winFrom, winTo := card-dsiMemWindow, card+dsiMemWindow
	if winFrom < 0 || winTo > static || (hook >= winFrom && hook < winTo) || (arena[0] >= winFrom && arena[0] < winTo) {
		return errors.New("Kartencode liegt nicht wie erwartet")
	}
	// the call (outside the window), the arena, then the sum over the window
	out := append([]byte(nil), a9...)
	from := ramBase + uint32(hook)
	le.PutUint32(out[hook:], 0xEB000000|((itcmEnd-from-8)>>2)&0xFFFFFF)
	sum := dsiMemSum(out[winFrom:winTo])
	code, err := dsiMemCode(itcmEnd, ramBase+uint32(winFrom), ramBase+uint32(winTo), sum, ramBase+uint32(card))
	if err != nil {
		return err
	}
	add := append(make([]byte, itcmBss), code...)
	for len(add)%32 != 0 {
		add = append(add, 0)
	}
	newEnd := dsiMemITCM + itcmSize + uint32(len(add))
	if newEnd > dsiMemITCMEnd-0x4000 {
		return errors.New("kein Platz im Befehlsspeicher (ITCM)")
	}
	le.PutUint32(out[arena[0]:], newEnd)
	at := int(loadFrom-ramBase) + int(itcmSize) // behind the ITCM block's data
	out = append(append(append([]byte(nil), out[:at]...), add...), out[at:]...)
	le.PutUint32(out[pp:], listFrom+uint32(len(add)))
	le.PutUint32(out[pp+4:], listTo+uint32(len(add)))
	ne := out[listFrom-ramBase+uint32(len(add)):]
	le.PutUint32(ne[4:], itcmSize+uint32(len(add)))
	le.PutUint32(ne[8:], 0)
	r.newArm9 = out
	logf("  Mehr Speicher auf DSi/3DS: Routine bei %#x (%d Bytes), aufgerufen bei %#x, Kartencode %#x", itcmEnd, len(code), from, ramBase+uint32(card))
	return nil
}
