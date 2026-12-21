package main

import "testing"

func TestSceneFile(t *testing.T) {
	r := &ROM{}
	sc, err := r.sceneScript([]SzeneSchritt{
		{Art: "erscheinen", Figuren: []SzeneFigur{{ID: "a", Char: 300}}},
		{Art: "anim", Wer: "matthew", Anim: "BYEBYE"},
	}, 0, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	f := sceneFile(sc)
	n := int(le.Uint32(f))
	if n != 3 { // the actor list, the animation's name, the empty list at the end
		t.Fatalf("%d relocations", n)
	}
	script := f[4+4*n:]
	// relocated as the loader does: the offsets become addresses
	base := uint32(0x2300000)
	for i := 0; i < n; i++ {
		o := le.Uint32(f[4+4*i:])
		le.PutUint32(script[o:], le.Uint32(script[o:])+base)
	}
	want := sceneReloc(sc, base)
	if string(want) != string(script) {
		t.Error("the file's script differs from the one relocated in place")
	}
}

func TestFindFileFns(t *testing.T) {
	a9 := make([]byte, 0x200)
	w := func(o int, v uint32) { le.PutUint32(a9[o:], v) }
	bl := func(o int, to uint32) { w(o, 0xEB000000|uint32((int32(to)-int32(0x2000000+o)-8)>>2)&0xffffff) }
	// the alloc stub at 0x100: mov r1, r0; ldr r0, =heap
	w(0x100, 0xE1A01000)
	w(0x104, 0xE59F0004) // ldr r0, [pc, #4] -> 0x110
	w(0x110, 0x20792b4)
	// vtable at 0x180: +4 delete (bl free at +8), +12 open (ldr r3, =0x16d)
	w(0x184, 0x2000140)
	bl(0x148, 0x2000170)
	w(0x18c, 0x2000150)
	w(0x150, 0xE59F3000) // ldr r3, [pc, #0] -> 0x158
	w(0x158, 0x16d)
	// the routine at 0x20: push; mov r4, r0; mov r0, #0x4c; bl alloc; cmp; ldrne r1, =vt
	w(0x20, 0xE92D4010)
	w(0x28, 0xE3A0004C)
	bl(0x2c, 0x2000100)
	w(0x30, 0xE3500000)
	w(0x34, 0x159F1000) // ldrne r1, [pc, #0] -> 0x3c
	w(0x3c, 0x2000180)
	f, err := findFileFns(a9)
	if err != nil {
		t.Fatal(err)
	}
	if f.NewFile != 0x2000020 || f.Heap != 0x20792b4 || f.Free != 0x2000170 || f.IDBase != 0x16e {
		t.Errorf("%+x", f)
	}
}
