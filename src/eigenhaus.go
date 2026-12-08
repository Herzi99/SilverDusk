package main

// Houses of one's own (PlanObj typ "eigenhaus"): built in the builder from
// a size, a number of floors, a wall and a roof material, instead of being
// cut out of a Dark Dawn town. They are drawn as extra terrain triangles
// (walls, gables, a gable roof, door, windows and floor beams); the ground
// under them gets no floor, so they block like the game's houses. With
// Innen set, the door leads into a room of the project (tueren.go).

import (
	"fmt"
	"math"
)

const (
	hausStockH  = 2.5  // height of one floor
	hausRoofK   = 0.7  // roof rise per unit of half span
	hausOver    = 0.45 // roof overhang
	hausMinSide = 3.0
	hausMaxSide = 16.0
)

// hausMat: a material of houses: a texture of the game found by name, and
// how many times more often it repeats than where the game uses it.
type hausMat struct {
	artTex
	Scale float64
}

// wall and roof materials
var hausWaende = map[string]hausMat{
	"stein":  {artTex{"brdr_town", "brdr_wall06", false, false}, 1},
	"ziegel": {artTex{"hrpr_town_1a", "hrp_renga03", false, false}, 1},
	"bogen":  {artTex{"brdr_town", "brdr_wall09", false, false}, 1},
	"holz":   {artTex{"tnfn_ph_1", "tnfn_r_wood_a", false, false}, 1},
	"gruen":  {artTex{"ymti_vlg_1", "renga_01", false, true}, 1},
}

var hausDaecher = map[string]hausMat{
	"rot":      {artTex{"ymti_vlg_1", "yane", false, true}, 1},
	"stroh":    {artTex{"harn_vlg", "yane", false, true}, 1},
	"schiefer": {artTex{"tnfn_town_1", "tnfn_t_yane_b", false, true}, 2.5},
	"blech":    {artTex{"urgo_town", "urgo_roof01", false, true}, 1},
}

// door, windows and beams: dark wood
var hausHolz = hausMat{artTex{"tnfn_ph_1", "tnfn_r_wood_a", false, false}, 1}

// hausDims: the house's size with defaults and limits.
func hausDims(o PlanObj) (b, t float64, st int) {
	b, t, st = o.HausB, o.HausT, o.HausStock
	if b <= 0 {
		b = 6
	}
	if t <= 0 {
		t = 5
	}
	if st <= 0 {
		st = 1
	}
	b = math.Max(hausMinSide, math.Min(hausMaxSide, b))
	t = math.Max(hausMinSide, math.Min(hausMaxSide, t))
	if st > 3 {
		st = 3
	}
	return
}

// hausFrame: local (x along the front, z towards the front) to world.
func hausFrame(o PlanObj) func(lx, lz float64) (float64, float64) {
	sn, cs := math.Sincos(o.Rot * math.Pi / 180)
	return func(lx, lz float64) (float64, float64) {
		return o.X + lx*cs + lz*sn, o.Z - lx*sn + lz*cs
	}
}

// hausLocal: world to local.
func hausLocal(o PlanObj, x, z float64) (float64, float64) {
	sn, cs := math.Sincos(o.Rot * math.Pi / 180)
	dx, dz := x-o.X, z-o.Z
	return dx*cs - dz*sn, dx*sn + dz*cs
}

// hausBlocked: inside a house (with a little margin, so Matthew stays out
// of the walls).
func hausBlocked(o PlanObj, x, z float64) bool {
	b, t, _ := hausDims(o)
	lx, lz := hausLocal(o, x, z)
	return math.Abs(lx) < b/2+0.25 && math.Abs(lz) < t/2+0.25
}

// hausDoor: the door of a house that leads into a room of the project.
func hausDoor(o PlanObj) kDoor {
	_, t, _ := hausDims(o)
	w := hausFrame(o)
	ex, ez := w(0, t/2+1.2)
	px, pz := w(0, t/2-0.3)
	return kDoor{EX: ex, EZ: ez, Dir: planGameDir(180 - o.Rot), PX: px, PZ: pz}
}

// addHouses: the houses' triangles, appended to the terrain spec with their
// own texture slots.
func addHouses(r *ROM, p *Plan, spec *terrSpec, hcell func(x, z float64) float64) error {
	cache := map[string]*MapModel{}
	slots := map[hausMat]int{}
	slot := func(a hausMat) (int, error) {
		if k, ok := slots[a]; ok {
			return k, nil
		}
		i, err := artTri(r, cache, &a.artTex)
		if err != nil {
			return 0, err
		}
		spec.Texs = append(spec.Texs, terrTex{a.Map, i})
		k := len(spec.Texs) - 1
		if a.Scale > 0 && a.Scale != 1 {
			if spec.TexScale == nil {
				spec.TexScale = map[int]float64{}
			}
			spec.TexScale[k] = a.Scale
		}
		slots[a] = k
		return k, nil
	}
	for _, o := range p.Objekte {
		if o.Typ != "eigenhaus" {
			continue
		}
		wm, ok := hausWaende[o.HausWand]
		if !ok {
			wm = hausWaende["stein"]
		}
		rm, ok := hausDaecher[o.HausDach]
		if !ok {
			rm = hausDaecher["rot"]
		}
		tw, err := slot(wm)
		if err != nil {
			return fmt.Errorf("Haus: %w", err)
		}
		tr, err := slot(rm)
		if err != nil {
			return fmt.Errorf("Haus: %w", err)
		}
		th, err := slot(hausHolz)
		if err != nil {
			return fmt.Errorf("Haus: %w", err)
		}
		spec.Extra = append(spec.Extra, hausTris(o, hcell, tw, tr, th)...)
	}
	return nil
}

// hausTris: the geometry of one house.
func hausTris(o PlanObj, hcell func(x, z float64) float64, tw, tr, th int) []extraTri {
	B, T, st := hausDims(o)
	b, t := B/2, T/2
	w := hausFrame(o)
	base := math.Inf(1)
	for _, c := range [][2]float64{{-b, -t}, {b, -t}, {b, t}, {-b, t}, {0, 0}} {
		x, z := w(c[0], c[1])
		base = math.Min(base, hcell(x, z))
	}
	top := base + hausStockH*float64(st)
	P := func(lx, y, lz float64) Vec {
		x, z := w(lx, lz)
		return Vec{x, y, z}
	}
	var out []extraTri
	// a quad facing the local direction (nx, nz) or up (ny)
	quad := func(A, B, C, D Vec, face Vec, tex int, ao float64) {
		v := [3]Vec{A, B, C}
		n := triNormal(v)
		fx, fz := w(face.X, face.Z)
		fx, fz = fx-o.X, fz-o.Z
		if n.X*fx+n.Y*face.Y+n.Z*fz < 0 {
			A, B, C, D = D, C, B, A
		}
		out = append(out, extraTri{V: [3]Vec{A, B, C}, Tex: tex, AO: ao}, extraTri{V: [3]Vec{A, C, D}, Tex: tex, AO: ao})
	}
	tri := func(A, B, C Vec, face Vec, tex int, ao float64) {
		n := triNormal([3]Vec{A, B, C})
		fx, fz := w(face.X, face.Z)
		fx, fz = fx-o.X, fz-o.Z
		if n.X*fx+n.Y*face.Y+n.Z*fz < 0 {
			B, C = C, B
		}
		out = append(out, extraTri{V: [3]Vec{A, B, C}, Tex: tex, AO: ao})
	}
	y0 := base - 0.3
	// the four walls
	sides := []struct {
		a, c [2]float64 // corners (local x, z)
		f    Vec        // outward
	}{
		{[2]float64{-b, t}, [2]float64{b, t}, Vec{0, 0, 1}},
		{[2]float64{b, -t}, [2]float64{-b, -t}, Vec{0, 0, -1}},
		{[2]float64{b, t}, [2]float64{b, -t}, Vec{1, 0, 0}},
		{[2]float64{-b, -t}, [2]float64{-b, t}, Vec{-1, 0, 0}},
	}
	for _, s := range sides {
		quad(P(s.a[0], y0, s.a[1]), P(s.c[0], y0, s.c[1]), P(s.c[0], top, s.c[1]), P(s.a[0], top, s.a[1]), s.f, tw, 1)
	}
	// roof: the ridge along the longer side
	along := B >= T
	half := t
	if !along {
		half = b
	}
	rise := half * hausRoofK
	ridge := top + rise
	eave := top - hausOver*hausRoofK
	if along {
		// gables left and right
		for _, sx := range []float64{-b, b} {
			tri(P(sx, top, -t), P(sx, top, t), P(sx, ridge, 0), Vec{sx, 0, 0}, tw, 0.92)
		}
		for _, sz := range []float64{-1, 1} {
			quad(P(-b-hausOver, eave, sz*(t+hausOver)), P(b+hausOver, eave, sz*(t+hausOver)), P(b+hausOver, ridge, 0), P(-b-hausOver, ridge, 0), Vec{0, 1, sz}, tr, 1)
		}
	} else {
		for _, sz := range []float64{-t, t} {
			tri(P(-b, top, sz), P(b, top, sz), P(0, ridge, sz), Vec{0, 0, sz}, tw, 0.92)
		}
		for _, sx := range []float64{-1, 1} {
			quad(P(sx*(b+hausOver), eave, -t-hausOver), P(sx*(b+hausOver), eave, t+hausOver), P(0, ridge, t+hausOver), P(0, ridge, -t-hausOver), Vec{sx, 1, 0}, tr, 1)
		}
	}
	// beams between the floors and under the eaves
	const off = 0.04
	for k := 1; k <= st; k++ {
		y := base + hausStockH*float64(k)
		yb := y - 0.18
		if k == st {
			yb = y - 0.25
		}
		for _, s := range sides {
			ox, oz := s.f.X*off, s.f.Z*off
			quad(P(s.a[0]+ox+sgn(s.a[0])*off, yb, s.a[1]+oz+sgn(s.a[1])*off), P(s.c[0]+ox+sgn(s.c[0])*off, yb, s.c[1]+oz+sgn(s.c[1])*off),
				P(s.c[0]+ox+sgn(s.c[0])*off, y, s.c[1]+oz+sgn(s.c[1])*off), P(s.a[0]+ox+sgn(s.a[0])*off, y, s.a[1]+oz+sgn(s.a[1])*off), s.f, th, 0.7)
		}
	}
	// door (front, middle) and windows
	panel := func(s int, u, y, wdt, hgt float64, tex int, ao float64) {
		sd := sides[s]
		dx, dz := sd.c[0]-sd.a[0], sd.c[1]-sd.a[1]
		l := math.Hypot(dx, dz)
		ux, uz := dx/l, dz/l
		mx, mz := (sd.a[0]+sd.c[0])/2+sd.f.X*off*1.5, (sd.a[1]+sd.c[1])/2+sd.f.Z*off*1.5
		cx, cz := mx+ux*u, mz+uz*u
		a0, a1 := wdt/2, -wdt/2
		quad(P(cx+ux*a1, y, cz+uz*a1), P(cx+ux*a0, y, cz+uz*a0), P(cx+ux*a0, y+hgt, cz+uz*a0), P(cx+ux*a1, y+hgt, cz+uz*a1), sd.f, tex, ao)
	}
	panel(0, 0, base, 1.3, 2.1, th, 0.5)
	for k := 0; k < st; k++ {
		y := base + hausStockH*float64(k) + 1.0
		for s, sd := range sides {
			l := math.Hypot(sd.c[0]-sd.a[0], sd.c[1]-sd.a[1])
			n := int((l - 1.2) / 2.4)
			for i := 0; i < n; i++ {
				u := (float64(i) - float64(n-1)/2) * 2.4
				if k == 0 && s == 0 && math.Abs(u) < 1.6 {
					continue // the door
				}
				panel(s, u, y, 0.8, 0.9, th, 0.22)
			}
		}
	}
	return out
}

func sgn(v float64) float64 {
	if v < 0 {
		return -1
	}
	if v > 0 {
		return 1
	}
	return 0
}
