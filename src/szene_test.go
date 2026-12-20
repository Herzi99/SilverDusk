package main

import "testing"

func TestSceneScript(t *testing.T) {
	r := &ROM{}
	who := func(id string) (int, error) { return 117, nil }
	msg := func(langText) int { return 5 }
	ops := func(b []byte) []uint32 {
		var o []uint32
		for i := 0; i+32 <= len(b); i += 32 {
			o = append(o, le.Uint32(b[i:]))
		}
		return o
	}
	// a camera step first sets the usual values; the scene brings the camera back
	b, err := r.sceneScript([]SzeneSchritt{
		{Art: "kamera", X: 1, Z: 2, Dauer: 30, Zugleich: true},
		{Art: "drehen", Wert: 30},
		{Art: "sagen", Wer: "matthew", Text: "Hallo"},
	}, 117, who, msg, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []uint32{0x33, 0x34, 0x36, 0x31, 0x34, 0x17, 0x30, 0xffffffff}
	got := ops(b)
	if len(got) != len(want) {
		t.Fatalf("ops %x, want %x", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ops %x, want %x", got, want)
		}
	}
	if w := le.Uint32(b[3*32+4:]); w != 0 { // kamera runs together with the turn
		t.Errorf("kamera wait word %x", w)
	}
	if w := le.Uint32(b[4*32+4:]); w != 0xffffffff {
		t.Errorf("drehen wait word %x", w)
	}
	if v := le.Uint32(b[4*32+8:]); v != 30*4096 {
		t.Errorf("turn %x", v)
	}
	if m := le.Uint32(b[5*32+12:]); m != 0x2000005 {
		t.Errorf("message %x", m)
	}
	// no camera, no camera commands
	b, err = r.sceneScript([]SzeneSchritt{{Art: "sagen", Text: "x"}, {Art: "zurueck"}}, 117, who, msg, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := ops(b); len(got) != 2 || got[0] != 0x17 {
		t.Errorf("ops %x", got)
	}
	if _, err := r.sceneScript([]SzeneSchritt{{Art: "fliegen"}}, 117, who, msg, nil); err == nil {
		t.Error("unknown step accepted")
	}
}
