package main

// Area looks other than a town (Plan.Art): the town terrain's twelve
// texture slots (planSpec: sand, ground, paving, wall face, sea, bank,
// water, quay wall, earth, planks, battlement wall, its top) taken from a
// cave or a ruin of the game. Each texture is found by its name in that
// map, on a floor (facing up) or a wall triangle, so no triangle numbers
// are built in.

import (
	"fmt"
	"math"
)

type artTex struct {
	Map, Tex string
	Up       bool // a floor triangle (else a wall)
	Any      bool // any facing (roofs)
}

var artStyles = map[string]struct {
	Slots [12]*artTex // nil: keep the town's
	Dim   float64
	Light Vec
}{
	"hoehle": {
		Slots: [12]*artTex{
			{"goma_cave", "d_yuka02", true, false},    // sand
			{"goma_cave", "d_yuka01", true, false},    // ground
			{"goma_cave", "d_yuka02", true, false},    // paving
			{"goma_cave", "d_kabe02", false, false},   // wall face
			nil,                                       // sea
			{"goma_cave", "d_kabe01_a", false, false}, // bank
			nil,                                     // water
			{"goma_cave", "d_kabe02", false, false}, // quay wall
			{"goma_cave", "d_yuka01", true, false},  // earth
			nil,                                     // planks
			{"goma_cave", "d_kabe02_a", false, false}, // battlement wall
			{"goma_cave", "d_yuka02", true, false},    // its top
		},
		Dim:   0.62,
		Light: Vec{-0.2, 0.95, 0.3},
	},
	"innen": { // rooms: a house of Tonfon (and the woodcutters' carpet)
		Slots: [12]*artTex{
			{"tnfn_ph_1", "tnfn_r_yuka_a", true, false},  // sand
			{"wdmn_vlg_ph_1", "carpet", true, false},     // ground
			{"tnfn_ph_1", "tnfn_r_edge_a", true, false},  // paving
			{"tnfn_ph_1", "tnfn_r_wall_a", false, false}, // wall face
			nil, // sea
			{"tnfn_ph_1", "tnfn_r_wood_a", false, false}, // bank
			nil, // water
			{"tnfn_ph_1", "tnfn_r_wall_b", false, false}, // quay wall
			{"tnfn_ph_1", "tnfn_r_yuka_a", true, false},  // earth
			nil, // planks
			{"tnfn_ph_1", "tnfn_r_wall_a", false, false}, // battlement wall
			{"tnfn_ph_1", "tnfn_r_wood_a", true, false},  // its top
		},
		Dim: 0.95,
	},
	"ruine": {
		Slots: [12]*artTex{
			{"hrpr_ruin_1", "hrp_wjimen08", true, false}, // sand
			{"hrpr_ruin_1", "hr_jimen", true, false},     // ground
			{"hrpr_ruin_1", "hr_floor_a", true, false},   // paving
			{"hrpr_ruin_1", "hr_wall_g", false, false},   // wall face
			nil, // sea
			{"hrpr_ruin_1", "hrp_rwall03b", false, false}, // bank
			nil, // water
			{"hrpr_ruin_1", "hr_wall_a", false, false},    // quay wall
			{"hrpr_ruin_1", "hrp_rjimen01b", true, false}, // earth
			nil, // planks
			{"hrpr_ruin_1", "hr_wall_g", false, false}, // battlement wall
			{"hrpr_ruin_1", "hr_floor_a", true, false}, // its top
		},
		Dim: 0.85,
	},
}

// artTri finds a triangle of map m with texture tex, facing up or a wall,
// with a usable texture mapping (the biggest such).
func artTri(r *ROM, cache map[string]*MapModel, t *artTex) (int, error) {
	m := cache[t.Map]
	if m == nil {
		var err error
		if m, err = r.LoadMapModel(t.Map); err != nil {
			return 0, err
		}
		cache[t.Map] = m
	}
	best, bestA := -1, 0.0
	for i, tr := range m.Tris {
		if tr.mat == nil || tr.mat.tex == nil || tr.mat.texName != t.Tex {
			continue
		}
		w := triWorld(tr)
		n := triNormal(w)
		if !t.Any && (t.Up && n.Y < 0.9 || !t.Up && math.Abs(n.Y) > 0.2) {
			continue
		}
		var suv [3][2]float64
		for q := range w {
			suv[q][0], suv[q][1] = planeUV(w[q], n)
		}
		if _, _, ok := fitUV(suv, [3]float64{tr.v[0].s, tr.v[1].s, tr.v[2].s}); !ok {
			continue
		}
		if _, _, ok := fitUV(suv, [3]float64{tr.v[0].t, tr.v[1].t, tr.v[2].t}); !ok {
			continue
		}
		ab, ac := w[1].Sub(w[0]), w[2].Sub(w[0])
		a := Vec{ab.Y*ac.Z - ab.Z*ac.Y, ab.Z*ac.X - ab.X*ac.Z, ab.X*ac.Y - ab.Y*ac.X}.Len()
		if a > bestA {
			best, bestA = i, a
		}
	}
	if best < 0 {
		return 0, fmt.Errorf("Gebietsart: %s in %s nicht gefunden", t.Tex, t.Map)
	}
	return best, nil
}

// applyArt changes a town's terrain spec to the plan's look.
func applyArt(r *ROM, p *Plan, spec *terrSpec) error {
	st, ok := artStyles[p.Art]
	if !ok {
		return nil
	}
	cache := map[string]*MapModel{}
	for k, t := range st.Slots {
		if t == nil || k >= len(spec.Texs) {
			continue
		}
		i, err := artTri(r, cache, t)
		if err != nil {
			return err
		}
		spec.Texs[k] = terrTex{t.Map, i}
	}
	spec.Dim = st.Dim
	if st.Light != (Vec{}) {
		spec.Light = st.Light
	}
	return nil
}
