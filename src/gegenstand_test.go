package main

import (
	"image/color"
	"testing"
)

func TestStoryItemSlots(t *testing.T) {
	s, err := storyItemSlotsOf([]Gegenstand{{Name: "a"}, {Name: "b", Slot: 269}, {Name: "c"}})
	if err != nil {
		t.Fatal(err)
	}
	if s[1] != 269 || s[0] != 270 || s[2] != 271 {
		t.Errorf("slots %v", s)
	}
	if _, err := storyItemSlotsOf(make([]Gegenstand, len(storyItemSlots)+1)); err == nil {
		t.Error("too many items accepted")
	}
	if _, err := storyItemSlotsOf([]Gegenstand{{Slot: 12}}); err == nil {
		t.Error("a used row accepted")
	}
}

func TestRecolourIcon(t *testing.T) {
	pal := make([]color.NRGBA, 256)
	for i := range pal {
		pal[i] = color.NRGBA{uint8(i), uint8(255 - i), uint8(i * 3), 255}
	}
	pal[10] = color.NRGBA{200, 40, 40, 255} // red
	pal[20] = color.NRGBA{40, 200, 40, 255} // green
	pix := []byte{0, 10, 10, 0}
	out := recolourIcon(pix, pal, GegenstandFarbe{Ton: 120})
	if out[0] != 0 || out[3] != 0 {
		t.Error("see-through pixels changed")
	}
	if out[1] != 20 || out[2] != 20 {
		t.Errorf("red turned to %d, not green", out[1])
	}
	if same := recolourIcon(pix, pal, GegenstandFarbe{}); same[1] != 10 {
		t.Errorf("no change gave %d", same[1])
	}
}

func TestLetterOverlay(t *testing.T) {
	// a small overlay with the game's pattern: mov r0, r7; bl row; ldrh
	// r0, [r0, #0xe]; …; cmp r4, #0; and ldr r1, =0x10000b1; mov r0, r8;
	// bl show
	base := uint32(0x21fa340)
	ov := make([]byte, 0x100)
	w := func(o int, v uint32) { le.PutUint32(ov[o:], v) }
	blTo := func(o int, t uint32) uint32 {
		return 0xEB000000 | uint32((int32(t)-int32(base)-int32(o)-8)>>2)&0xffffff
	}
	w(0x10, 0xe1a00007)
	w(0x14, blTo(0x14, 0x2005404))
	w(0x18, 0xe1d000be)
	w(0x30, 0xe3540000)
	w(0x40, 0xe59f1000|uint32(0x80-0x40-8)) // ldr r1, [pc, #…] -> 0x80
	w(0x44, 0xe1a00008)
	w(0x48, blTo(0x48, 0x21facf4))
	w(0x80, fieldMsgBase|177)
	out, err := letterOverlay(ov, base, 0x21ff160, [][2]uint32{{269, fieldMsgBase | 900}})
	if err != nil {
		t.Fatal(err)
	}
	call := le.Uint32(out[0x14:])
	stub := uint32(int32(base) + 0x14 + 8 + int32(call<<8)>>6)
	if stub < base+uint32(len(ov)) || stub >= base+uint32(len(out)) {
		t.Fatalf("call goes to %x", stub)
	}
	if le.Uint32(out[len(ov):]) != 269 || le.Uint32(out[len(ov)+4:]) != fieldMsgBase|900 {
		t.Error("letter table")
	}
	if _, err := letterOverlay(make([]byte, 0x100), base, 0x21ff160, nil); err == nil {
		t.Error("an overlay without the pattern accepted")
	}
	// the room ends where the next overlays begin (US: 0x1a0 lower than EU)
	if _, err := letterOverlay(ov, base, base+uint32(len(ov))+8, [][2]uint32{{269, fieldMsgBase | 900}}); err == nil {
		t.Error("a routine past the end of the room accepted")
	}
}

func TestSceneGiveItem(t *testing.T) {
	r := &ROM{}
	b, err := r.sceneScript([]SzeneSchritt{{Art: "gegenstand", Gegenstand: 248, Merker: 0x1100}}, 0, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if le.Uint32(b) != 0x56 || le.Uint32(b[12:]) != 248 || le.Uint32(b[16:]) != 0x1100 || le.Uint32(b[20:]) != 0 {
		t.Errorf("command %x", b[:32])
	}
	if _, err := r.sceneScript([]SzeneSchritt{{Art: "gegenstand"}}, 0, nil, nil, nil); err == nil {
		t.Error("no item accepted")
	}
	pr := Projekt{Gegenstaende: []Gegenstand{{ID: "g", Basis: 248}}, Story: []StorySzene{{Szene: []SzeneSchritt{{Art: "gegenstand", GegenstandNeu: "g"}}}}}
	if err := pr.resolveItems(); err != nil || pr.Story[0].Szene[0].Gegenstand != 269 {
		t.Errorf("resolve %v %d", err, pr.Story[0].Szene[0].Gegenstand)
	}
}
