package main

import (
	"math"
	"testing"
)

// shop, inn and sanctum signs are found by their textures; the notice
// boards of Passaj's road and the ruins are no shop signs
func TestSignTextures(t *testing.T) {
	for _, n := range []string{"kanban", "kanban_def", "sinden_kanban", "kanban_bugu", "kanban_yrz", "yadoya_kanban", "ccho_kanban03", "br_kanban", "urgo_kanban01", "ayty_shop_a"} {
		if !isSignTex(n) {
			t.Errorf("%s is a sign", n)
		}
	}
	for _, n := range []string{"crid_kanban", "gnp_r_kanban", "hrp_obj01", "ie01", "brhn_mark01", "ccho_r_yado"} {
		if isSignTex(n) {
			t.Errorf("%s is no sign", n)
		}
	}
}

// the signs are catalogue pieces of their own: listed together, turnable,
// keeping all of themselves, without blocking
func TestSignPieces(t *testing.T) {
	n := 0
	for id, b := range kB {
		if !isSchild(id) {
			for _, x := range b.texs {
				if isSignTex(x) && id != "stand" {
					t.Errorf("%s takes the sign texture %s", id, x)
				}
			}
			continue
		}
		n++
		if !b.turn || b.block != 0 || b.gruppe != schildGruppe || !isDeko(id) || !keepsProps(id) || b.name == "" {
			t.Errorf("%s: %+v", id, b)
		}
		sign := false
		for _, x := range b.texs {
			sign = sign || isSignTex(x)
		}
		if !sign {
			t.Errorf("%s has no sign texture: %v", id, b.texs)
		}
	}
	if n < 10 {
		t.Errorf("%d signs in the catalogue", n)
	}
}

// a sign is built with its sign textures, every other piece without them;
// a piece set higher stands that much above the ground and cuts no floor
func TestRaisedPieces(t *testing.T) {
	ground := func(x, z float64) float64 { return 2 }
	var sign string
	for id := range kB {
		if isSchild(id) {
			sign = id
			break
		}
	}
	ps := objProps([]PlanObj{
		{Typ: "hausB", X: 0, Z: 0},
		{Typ: sign, X: 1, Z: 1, Hoehe: 1.5},
		{Typ: sign, X: 1, Z: 1, AufDach: true, Hoehe: 0.25},
		{Typ: "krug", X: 4, Z: 4},
		{Typ: "krug", X: 4, Z: 4, Hoehe: 0.7},
	}, ground)
	if len(ps) != 5 {
		t.Fatalf("%d pieces", len(ps))
	}
	if ps[0].KeepSigns || !ps[1].KeepSigns || ps[0].OnTop {
		t.Errorf("signs: house keeps them %v, sign keeps them %v", ps[0].KeepSigns, ps[1].KeepSigns)
	}
	if ps[1].At.Y != 3.5 || ps[1].Hull || ps[1].OnTop {
		t.Errorf("sign on a wall: at %v, hull %v", ps[1].At, ps[1].Hull)
	}
	if !ps[2].OnTop || ps[2].Lift != 0.25 {
		t.Errorf("sign on a roof: on top %v, lift %v", ps[2].OnTop, ps[2].Lift)
	}
	if !ps[3].Hull || ps[4].Hull || ps[4].At.Y != 2.7 {
		t.Errorf("jug: on the ground hull %v; raised hull %v at %v", ps[3].Hull, ps[4].Hull, ps[4].At)
	}
	if !(PlanObj{AufDach: true}).raised() || (PlanObj{}).raised() {
		t.Error("raised")
	}
}

// topAt: the highest upward surface under a point (a roof over the ground),
// walls do not count
func TestTopAt(t *testing.T) {
	ws := [][3]Vec{
		{{-5, 0, -5}, {5, 0, -5}, {0, 0, 5}},   // ground
		{{-2, 4, -2}, {2, 3, -2}, {0, 3.5, 2}}, // a sloped roof
		{{-1, 0, 0}, {1, 0, 0}, {0, 9, 0}},     // a wall standing up
		{{3, 6, 3}, {4, 6, 3}, {3.5, 6, 4}},    // somewhere else
	}
	h, ok := topAt(ws, 0, 0)
	if !ok || h < 3 || h > 4 {
		t.Errorf("roof: %v %v", h, ok)
	}
	if h, ok := topAt(ws, -4, -4.5); !ok || math.Abs(h) > 1e-9 {
		t.Errorf("ground: %v %v", h, ok)
	}
	if _, ok := topAt(ws, 20, 20); ok {
		t.Error("nothing there")
	}
}
