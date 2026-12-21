package main

// Scenes as files of their own (Szenendateien): long scenes in Dark Dawn's
// places, whose overlays have little room left (the overlay must end before
// the shop overlays, ddFieldLimit). The scene's script lies in a file of the
// ROM; the overlay keeps only a small routine that loads it when the scene
// starts, runs it and gives the memory back.
//
// The game loads its files through a file object (arm9 EU 0x2008738 makes
// one on the heap, vtable 0x2077e64): +0x0c opens a file by its number
// (counted from file 0x16e, the icons' and maps' first), +0x14 reads the
// whole file into a new block of the given heap (the game's main heap,
// 0x20792b4 EU) and returns it, +0x10 closes the file, +0x04 frees the
// object. A block is given back with arm9 0x2002178.
//
// The script routine runs a scene to its end before it returns (an event
// row's action 3: ovl0 EU 0x2147b14 asks the overlay's function 11 for the
// script and calls the routine at once), so the loader frees the block
// right after. For a trigger the overlay's function 11 runs the loaded
// scene itself (the field is in r6 there, as in the event routine) and gives
// the game an empty script; for a scene on entering or when talked to the
// callback does the same.
//
// A scene file: u32 n, n u32 offsets of words that are offsets into the
// script (names of animations, lists of scene actors: szene.go
// sceneReloc), then the script. The loader adds the script's address to
// those words.

import (
	"errors"
	"fmt"
)

// fileFns: the game's routines for reading a file into memory.
type fileFns struct {
	NewFile uint32 // makes a file object (holder)
	Heap    uint32 // the main heap
	Free    uint32 // gives a block of the main heap back
	IDBase  int    // file number of the objects' file 0
}

// findFileFns finds them by the code that makes a file object: mov r0,
// #0x4c; bl alloc; cmp r0, #0; ldrne r1, =vtable.
func findFileFns(a9 []byte) (fileFns, error) {
	var f fileFns
	const base = 0x2000000
	word := func(a uint32) uint32 {
		o := int(a - base)
		if o < 0 || o+4 > len(a9) {
			return 0
		}
		return le.Uint32(a9[o:])
	}
	blT := func(a uint32) uint32 {
		w := word(a)
		if w&0x0f000000 != 0x0b000000 {
			return 0
		}
		return uint32(int32(a) + 8 + int32(w<<8)>>6)
	}
	lit := func(a uint32) uint32 { // ldr rX, [pc, #imm]
		w := word(a)
		if w&0x0f7f0000 != 0x051f0000 {
			return 0
		}
		imm := w & 0xfff
		if w&0x800000 == 0 {
			return word(a + 8 - imm)
		}
		return word(a + 8 + imm)
	}
	for o := 0; o+24 <= len(a9); o += 4 {
		if le.Uint32(a9[o:]) != 0xe3a0004c || le.Uint32(a9[o+8:]) != 0xe3500000 {
			continue
		}
		at := uint32(base + o)
		alloc := blT(at + 4)
		vt := lit(at + 12)
		if alloc == 0 || vt < base || vt >= base+uint32(len(a9)) {
			continue
		}
		heap := lit(alloc + 4)
		del := word(vt + 4)
		free := blT(del + 8)
		open := word(vt + 12)
		idb := 0
		for k := uint32(0); k < 16; k++ {
			if v := lit(open + 4*k); v > 0 && v < 0x1000 {
				idb = int(v) + 1
				break
			}
		}
		if heap == 0 || free == 0 || idb == 0 {
			continue
		}
		f = fileFns{NewFile: at - 8, Heap: heap, Free: free, IDBase: idb}
		// the routine starts two words before (push; mov r4, r0)
		if word(at-8)&0xffff0000 != 0xe92d0000 {
			continue
		}
		return f, nil
	}
	return f, errors.New("Szenendateien: die Dateiroutinen des Spiels wurden nicht gefunden")
}

// sceneFile: the file of a scene (its relocations in front).
func sceneFile(sc []byte) []byte {
	end := scriptEndAt(sc)
	var offs []uint32
	if end >= 0 {
		for o := 0; o+32 <= end; o += 32 {
			var w int
			switch le.Uint32(sc[o:]) {
			case 0x14:
				w = 12
			case 0x3b:
				w = 8
			default:
				continue
			}
			if v := le.Uint32(sc[o+w:]); v&0xff000000 == sceneRelTag {
				offs = append(offs, uint32(o+w))
			}
		}
	}
	out := make([]byte, 4+4*len(offs))
	le.PutUint32(out, uint32(len(offs)))
	for i, o := range offs {
		le.PutUint32(out[4+4*i:], o)
	}
	sc = append([]byte(nil), sc...)
	for _, o := range offs {
		v := le.Uint32(sc[o:])
		le.PutUint32(sc[o:], uint32(end+32)+v&0xffffff)
	}
	return append(out, sc...)
}

// loaderCode: the routine (field in r0, file number of the object in r1)
// that loads a scene file, runs it and frees it.
func loaderCode(e engineFns, f fileFns, at uint32) ([]byte, error) {
	a := &armAsm{base: at}
	a.w(0xE92D40F0) // push {r4-r7, lr}
	a.w(0xE24DD008) // sub sp, sp, #8
	a.w(0xE1A04000) // mov r4, r0  (field)
	a.w(0xE1A05001) // mov r5, r1  (file)
	a.w(0xE1A0000D) // mov r0, sp
	a.bl(f.NewFile)
	a.w(0xE59D6000) // ldr r6, [sp]
	a.w(0xE3560000) // cmp r6, #0
	out := a.branch(condEQ)
	a.w(0xE1A00006) // mov r0, r6
	a.w(0xE1A01005) // mov r1, r5
	a.w(0xE5962000) // ldr r2, [r6]
	a.w(0xE592200C) // ldr r2, [r2, #0xc]  open
	a.w(0xE12FFF32) // blx r2
	a.w(0xE3500000) // cmp r0, #0
	del := a.branch(condEQ)
	a.w(0xE1A00006) // mov r0, r6
	a.ldr(1, f.Heap)
	a.w(0xE5962000) // ldr r2, [r6]
	a.w(0xE5922014) // ldr r2, [r2, #0x14]  read it all
	a.w(0xE12FFF32) // blx r2
	a.w(0xE1A07000) // mov r7, r0
	a.w(0xE1A00006) // mov r0, r6
	a.w(0xE5962000) // ldr r2, [r6]
	a.w(0xE5922010) // ldr r2, [r2, #0x10]  close
	a.w(0xE12FFF32) // blx r2
	a.w(0xE3570000) // cmp r7, #0
	del2 := a.branch(condEQ)
	a.w(0xE5970000) // ldr r0, [r7]       n
	a.w(0xE2871004) // add r1, r7, #4     offsets
	a.w(0xE0812100) // add r2, r1, r0, lsl #2  script
	loop := len(a.code)
	a.w(0xE2500001)       // subs r0, r0, #1
	done := a.branch(0x4) // bmi
	a.w(0xE4913004)       // ldr r3, [r1], #4
	a.w(0xE792C003)       // ldr ip, [r2, r3]
	a.w(0xE08CC002)       // add ip, ip, r2
	a.w(0xE782C003)       // str ip, [r2, r3]
	a.branchBack(condAL, loop)
	a.here(done)
	a.w(0xE1A00004) // mov r0, r4
	a.w(0xE1A01002) // mov r1, r2
	a.bl(e.RunScript)
	a.w(0xE1A00007) // mov r0, r7
	a.bl(f.Free)
	a.here(del)
	a.here(del2)
	a.w(0xE1A00006) // mov r0, r6
	a.w(0xE5961000) // ldr r1, [r6]
	a.w(0xE5911004) // ldr r1, [r1, #4]  free the object
	a.w(0xE12FFF31) // blx r1
	a.here(out)
	a.w(0xE28DD008) // add sp, sp, #8
	a.w(0xE8BD80F0) // pop {r4-r7, pc}
	return a.bytes()
}

// sceneFileThreshold: scenes from this size on go into files (smaller ones
// stay in the overlay, which costs less than the loader's call).
const sceneFileThreshold = 160

func (r *ROM) fileFns() (fileFns, error) {
	if r.fileFnsCache != nil {
		return *r.fileFnsCache, nil
	}
	a9, _, err := r.arm9Dec()
	if err != nil {
		return fileFns{}, err
	}
	f, err := findFileFns(a9)
	if err != nil {
		return f, err
	}
	r.fileFnsCache = &f
	return f, nil
}

// addSceneFile puts a scene into a file of the ROM and returns the number
// the game's file object opens it by.
func (r *ROM) addSceneFile(sc []byte) (int, error) {
	f, err := r.fileFns()
	if err != nil {
		return 0, err
	}
	n := r.sceneFileCount
	r.sceneFileCount++
	// one folder for each (a new folder starts at the end of the files)
	fids := r.AddDir(fmt.Sprintf("sd_szene%d", n), []addFile{{Name: "szene.bin", Data: sceneFile(sc)}})
	id := fids[0] - f.IDBase
	if id < 0 || id > 0xffff {
		return 0, errors.New("Szenendateien: Dateinummer außerhalb des Bereichs")
	}
	return id, nil
}
