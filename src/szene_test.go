package main

import (
	"encoding/json"
	"testing"
)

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
	want := []uint32{0x33, 0x34, 0x36, 0x31, 0x34, 0x17, 0x30, 0}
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

// A walk along a way: one walk command to each point, waiting at all but the
// last, which keeps the step's own wait word. A step marked Zugleich before
// it starts with the first part only.
func TestSceneWalkWay(t *testing.T) {
	r := &ROM{}
	who := func(id string) (int, error) { return 117, nil }
	msg := func(langText) int { return 5 }
	floor := func(x, z float64) float64 { return x } // a slope: each point its own height
	b, err := r.sceneScript([]SzeneSchritt{
		{Art: "gehen", Wer: "gruppe1", X: 3, Z: 0, Zugleich: true},
		{Art: "gehen", Wer: "x", X: 4, Z: 5, Weg: [][2]float64{{1, 0}, {2, -1.5}}, Zugleich: true},
		{Art: "richtung", Wer: "matthew", Wert: 90},
		{Art: "gehen", Wer: "x", X: 0, Z: 0},
	}, 117, who, msg, floor)
	if err != nil {
		t.Fatal(err)
	}
	want := []uint32{0x19, 0x19, 0x19, 0x19, 0x1d, 0x19, 0}
	got := scriptOps(b)
	if len(got) != len(want) {
		t.Fatalf("ops %x, want %x", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ops %x, want %x", got, want)
		}
	}
	w := func(cmd, word int) uint32 { return le.Uint32(b[32*cmd+4*word:]) }
	fx := func(v float64) uint32 { return uint32(int32(v * 4096)) }
	// the party member goes on at once, so the way's first part starts with it
	if w(0, 1) != 0 || w(0, 2) != 1 {
		t.Errorf("first walk % x", b[:32])
	}
	pts := [][3]float64{{1, 1, 0}, {2, 2, -1.5}, {4, 4, 5}}
	for k, p := range pts {
		c := 1 + k
		if w(c, 2) != 117 || w(c, 3) != fx(p[0]) || w(c, 4) != fx(p[1]) || w(c, 5) != fx(p[2]) || w(c, 7) != 0 {
			t.Errorf("way point %d % x", k, b[32*c:32*c+32])
		}
	}
	// waits at the points; the last part keeps Zugleich, so the turn starts with it
	if w(1, 1) != 0xffffffff || w(2, 1) != 0xffffffff || w(3, 1) != 0 {
		t.Errorf("wait words %x %x %x", w(1, 1), w(2, 1), w(3, 1))
	}
	// a walk without a way stays one command
	if w(5, 1) != 0xffffffff || w(5, 3) != 0 {
		t.Errorf("plain walk % x", b[5*32:6*32])
	}
	// the way comes through the project's JSON
	var st SzeneSchritt
	if err := json.Unmarshal([]byte(`{"art":"gehen","x":1,"z":2,"weg":[[0.5,-1],[3,4.5]]}`), &st); err != nil {
		t.Fatal(err)
	}
	if len(st.Weg) != 2 || st.Weg[0] != [2]float64{0.5, -1} || st.Weg[1] != [2]float64{3, 4.5} {
		t.Errorf("weg %v", st.Weg)
	}
}
