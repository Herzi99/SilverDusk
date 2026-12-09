package main

// Tests without a ROM: the file formats and the small ARM assembler, with
// data made up here. They run on every push (.github/workflows/test.yml).

import (
	"bytes"
	"math"
	"math/rand"
	"testing"
)

func TestLZ40RoundTrip(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	random := make([]byte, 3000)
	rng.Read(random)
	pattern := bytes.Repeat([]byte("Silver Dusk "), 400)
	mixed := append(append(append([]byte{}, pattern[:700]...), random[:500]...), make([]byte, 900)...)
	for name, src := range map[string][]byte{
		"one":     {42},
		"zeros":   make([]byte, 5000),
		"random":  random,
		"pattern": pattern,
		"mixed":   mixed,
	} {
		for _, enc := range []func([]byte) []byte{lz40Encode, lz40EncodeVRAM} {
			got, err := lz40Decode(enc(src))
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if !bytes.Equal(got, src) {
				t.Fatalf("%s: round trip differs (%d bytes back, %d in)", name, len(got), len(src))
			}
		}
	}
}

// square: two floor triangles over (0,0)-(2,2) at height h.
func square(h float64) []ColTri {
	a, b, c, d := Vec{0, h, 0}, Vec{2, h, 0}, Vec{2, h, 2}, Vec{0, h, 2}
	t1 := [3]Vec{a, d, c}
	t2 := [3]Vec{a, c, b}
	return []ColTri{{V: t1, N: triNormal(t1), Attr: 7}, {V: t2, N: triNormal(t2), Attr: 7}}
}

func TestColRoundTrip(t *testing.T) {
	c := &ColFile{Tris: square(1.5), Extra: make([]byte, 8)}
	c.RecalcBounds()
	c.Edges = c.OpenEdges(nil)
	if len(c.Edges) != 4 {
		t.Fatalf("a square has 4 open edges, got %d", len(c.Edges))
	}
	d := c.Build()
	c2, err := ParseCol(d)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(c2.Build(), d) {
		t.Fatal("parse and build again changes the file")
	}
	if len(c2.Tris) != 2 || len(c2.Edges) != 4 || c2.Tris[1].Attr != 7 {
		t.Fatalf("read back %d triangles, %d edges", len(c2.Tris), len(c2.Edges))
	}
	for i := 1; i < len(c2.Edges); i++ {
		if c2.Edges[i].Tri < c2.Edges[i-1].Tri {
			t.Fatal("edges must be sorted by triangle (the game expects it)")
		}
	}
	if y, _, ok := floorAt(c2, 0.5, 9, 1.5); !ok || y != 1.5 {
		t.Fatalf("floor at (0.5, 1.5): %v %v", y, ok)
	}
	if _, _, ok := floorAt(c2, 3, 9, 1); ok {
		t.Fatal("floor found outside the square")
	}
}

func TestInstRoundTrip(t *testing.T) {
	f := &InstFile{Header: []byte{1, 2, 3, 4, 5},
		Kinds: []InstKind{{Type: 0, Name: "takarabako"}, {Type: 1, Name: "rock_move"}},
		Recs: []InstRec{
			{Kind: 0, Index: 5, Flag: 1, X: -2, Y: 0, Z: 15.5, SX: 1, SY: 1, SZ: 1},
			{Kind: 1, Index: 0, Flag: 1, X: 0.5, Y: 0.25, Z: 13.5, SX: 1, SY: 1, SZ: 1, RotY: 90},
		}}
	d := f.Build()
	g, err := ParseInst(d)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(g.Build(), d) {
		t.Fatal("parse and build again changes the file")
	}
	if len(g.Kinds) != 2 || g.Kinds[1].Name != "rock_move" || len(g.Recs) != 2 {
		t.Fatalf("read back %+v", g.Kinds)
	}
	if r := g.Recs[1]; r.Z != 13.5 || r.Y != 0.25 || r.RotY != 90 {
		t.Fatalf("record read back as %+v", r)
	}
}

func TestArmAsm(t *testing.T) {
	a := &armAsm{base: 0x2000000}
	a.bl(0x2000010) // pc+8 = 0x2000008, 2 words on
	i := a.branch(condEQ)
	a.ldr(1, 0x12345678)
	a.ldr(2, 0x12345678) // the same literal once
	a.here(i)
	a.w(0xE12FFF1E)         // bx lr
	a.bl(0x2000001 | 0x100) // a Thumb routine: blx
	b, err := a.bytes()
	if err != nil {
		t.Fatal(err)
	}
	w := func(k int) uint32 { return le.Uint32(b[4*k:]) }
	if w(0) != 0xEB000002 {
		t.Errorf("bl: %08x", w(0))
	}
	// the branch at word 1 lands on word 4 (bx lr): offset (4-1-2) = 1
	if w(1) != 0x0A000001 {
		t.Errorf("beq: %08x", w(1))
	}
	if len(b) != 4*(6+1) {
		t.Fatalf("code and one literal: %d bytes", len(b))
	}
	// both loads point at the literal behind the code (word 6)
	for _, k := range []int{2, 3} {
		off := w(k) & 0xFFF
		if at := 0x2000000 + 4*uint32(k) + 8 + off; at != 0x2000000+4*6 {
			t.Errorf("ldr %d reads %08x", k, at)
		}
	}
	if w(6) != 0x12345678 {
		t.Errorf("literal %08x", w(6))
	}
	if w(5)>>25 != 0x7D { // 1111 101H: blx with an immediate
		t.Errorf("blx: %08x", w(5))
	}
}

func TestColCutHole(t *testing.T) {
	c := &ColFile{Tris: square(0), Extra: make([]byte, 8)}
	c.Edges = c.OpenEdges(nil)
	hole := []Vec{{0.5, 0, 0.5}, {1.5, 0, 0.5}, {1.5, 0, 1.5}, {0.5, 0, 1.5}}
	if n := c.CutHole(hole, 0, 1); n != 2 {
		t.Fatalf("both triangles are cut, got %d", n)
	}
	area := 0.0
	for _, tr := range c.Tris {
		a, b, d := tr.V[0], tr.V[1], tr.V[2]
		area += math.Abs((b.X-a.X)*(d.Z-a.Z)-(d.X-a.X)*(b.Z-a.Z)) / 2
		if tr.Attr != 7 || tr.N.Y < 0.99 {
			t.Fatalf("piece lost attribute or normal: %+v", tr)
		}
	}
	if math.Abs(area-3) > 1e-6 {
		t.Fatalf("floor left: %v, want 3", area)
	}
	if _, _, ok := floorAt(c, 1, 9, 1); ok {
		t.Fatal("floor left in the hole")
	}
	if _, _, ok := floorAt(c, 0.25, 9, 1.75); !ok {
		t.Fatal("floor gone outside the hole")
	}
	// walls: the square's rim (4 sides, maybe split) and the hole's rim
	rim, inner := 0.0, 0.0
	for _, e := range c.Edges {
		l := math.Hypot(e.D.X, e.D.Z)
		m := Vec{e.P.X + e.D.X/2, 0, e.P.Z + e.D.Z/2}
		if m.X > 0.4 && m.X < 1.6 && m.Z > 0.4 && m.Z < 1.6 {
			inner += l
			// the wall's normal points away from the hole (into the floor)
			if (m.X-1)*e.N.X+(m.Z-1)*e.N.Z <= 0 {
				t.Fatalf("hole wall faces into the hole: %+v", e)
			}
		} else {
			rim += l
		}
	}
	if math.Abs(rim-8) > 1e-3 || math.Abs(inner-4) > 1e-3 {
		t.Fatalf("wall lengths: rim %v (want 8), hole %v (want 4)", rim, inner)
	}
	if _, err := ParseCol(c.Build()); err != nil {
		t.Fatal(err)
	}
}
