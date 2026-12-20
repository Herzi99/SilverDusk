package main

import (
	"math"
	"os"
	"testing"
)

// the pieces that are built from all sides turn in the built town as set in
// the builder; buildings cut out of the towns keep facing south
func TestTurnedPiecesKeepTheirTurn(t *testing.T) {
	flat := func(x, z float64) float64 { return 0 }
	for _, id := range []string{"stand", "zelt", "ziehbrunnen"} {
		if !kB[id].turn {
			t.Errorf("%s may not turn", id)
		}
		ps := objProps([]PlanObj{{Typ: id, X: 3, Z: -2, Rot: 90}}, flat)
		if len(ps) != 1 || ps[0].RotDeg != 90 {
			t.Errorf("%s: built turned by %v, want 90", id, ps)
		}
	}
	ps := objProps([]PlanObj{{Typ: "hausA", X: 0, Z: 0, Rot: 90}}, flat)
	if len(ps) != 1 || ps[0].RotDeg != 0 {
		t.Errorf("hausA turned, it is only built from the front")
	}
}

// at 90 degrees the south side faces east, as the builder draws it
// (ctx.rotate(-rot)), and the door points turn along
func TestPlaceTurnsLikeTheBuilder(t *testing.T) {
	p := propSpec{Anchor: Vec{10, 1, 20}, At: Vec{0, 0, 0}, RotDeg: 90}
	south := p.place(Vec{10, 1, 22})
	if math.Abs(south.X-2) > 1e-9 || math.Abs(south.Z) > 1e-9 || math.Abs(south.Y) > 1e-9 {
		t.Errorf("south point at 90 degrees: %v, want (2,0,0)", south)
	}
	// the builder: canvas x = X, y = Z, rotated by -rot
	r := -90 * math.Pi / 180
	cx := 0*math.Cos(r) - 2*math.Sin(r)
	cy := 0*math.Sin(r) + 2*math.Cos(r)
	if math.Abs(cx-south.X) > 1e-9 || math.Abs(cy-south.Z) > 1e-9 {
		t.Errorf("builder draws it at (%v,%v), the town has it at (%v,%v)", cx, cy, south.X, south.Z)
	}
}

// ROM=...: the model of the stand, the tent and the well turned by 90
// degrees: its footprint is the one at 0 degrees turned, and its front
// (south) side faces east
func TestTurnedPiecesFootprint(t *testing.T) {
	path := os.Getenv("ROM")
	r, err := LoadROM(path)
	if err != nil {
		t.Skip("set ROM to a Dark Dawn ROM to run")
	}
	for _, id := range []string{"stand", "zelt", "ziehbrunnen"} {
		b := kB[id]
		src, err := r.LoadMapModel(b.src)
		if err != nil {
			t.Fatal(err)
		}
		ps := objProps([]PlanObj{{Typ: id, Rot: 0}}, func(x, z float64) float64 { return 0 })[0]
		sel := ps.Sel
		sel.norm()
		ok := map[string]bool{}
		for _, tx := range ps.Texs {
			ok[tx] = true
		}
		var pts []Vec
		for _, tr := range src.Tris {
			if tr.mat == nil || (len(ok) > 0 && !ok[tr.mat.texName]) {
				continue
			}
			w := triWorld(tr)
			if c := centroid(w); !sel.has(c.X, c.Z) || (ps.UseMin && c.Y < ps.MinY) {
				continue
			}
			pts = append(pts, w[:]...)
		}
		if len(pts) == 0 {
			t.Fatalf("%s: nothing picked", id)
		}
		box := func(rot float64) (x0, z0, x1, z1 float64) {
			q := ps
			q.RotDeg = rot
			x0, z0, x1, z1 = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
			for _, v := range pts {
				w := q.place(v)
				x0, z0, x1, z1 = math.Min(x0, w.X), math.Min(z0, w.Z), math.Max(x1, w.X), math.Max(z1, w.Z)
			}
			return
		}
		ax0, az0, ax1, az1 := box(0)
		bx0, bz0, bx1, bz1 := box(90)
		// turned counter-clockwise: south (z1) goes east (x1), east (x1) north (-z0)
		for _, d := range [][2]float64{{az1, bx1}, {-az0, -bx0}, {ax1, -bz0}, {-ax0, bz1}} {
			if math.Abs(d[0]-d[1]) > 1e-6 {
				t.Errorf("%s: footprint at 0 (%.2f %.2f %.2f %.2f), at 90 (%.2f %.2f %.2f %.2f)", id, ax0, az0, ax1, az1, bx0, bz0, bx1, bz1)
				break
			}
		}
	}
}
