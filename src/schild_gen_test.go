package main

// Generator for moddata/schilder.json: the shop, inn and sanctum signs of
// all of Dark Dawn's maps as pieces of their own (propclean.go isSignTex,
// schild.go). Every sign is found by its texture; of the boards that show
// the same symbol standing the same way one is kept. Run:
//
//	SCHILD=clean.nds OUT=moddata/schilder.json go test -run TestSchildGen
import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"testing"
)

// signSymbols: what the four quarters of each sign atlas show (left top,
// right top, left bottom, right bottom), looked at one by one. Textures with
// one picture have one entry.
var signSymbols = map[string][]string{
	"kanban":         {"Gasthaus", "Rüstung", "Waffen", "Gegenstände"},
	"kanban_def":     {"Waffen und Rüstung", "Gegenstände", "Heiligtum", "Gasthaus"},
	"kanban_all":     {"Gasthaus", "Waffen und Rüstung", "Heiligtum", "Gegenstände"},
	"kanban_knj02":   {"Heiligtum", "Gasthaus", "Waffen und Rüstung", "Gegenstände"},
	"br_kanban":      {"Gasthaus", "Gegenstände", "Waffen und Rüstung", ""},
	"ccho_kanban":    {"Gasthaus", "Waffen", "Flamme", "Gegenstände"},
	"sinden_kanban":  {"Heiligtum"},
	"sinden_kanban_": {"Heiligtum"},
	"kanban_bugu":    {"Waffen und Rüstung"},
	"kanban_yrz":     {"Krämer"},
	"yadoya_kanban":  {"Gasthaus"},
	// maps whose texture of the same name is drawn otherwise: the border
	// town's own atlas, Te Rya's own order, and inside maps where the
	// texture is one picture (the inn's)
	"brdr_town/br_kanban":   {"Gegenstände", "Waffen und Rüstung", "", ""},
	"trya_vlg/kanban_knj02": {"Gasthaus", "Heiligtum", "Waffen und Rüstung", "Gegenstände"},
	"tnfn_ph_2/kanban":      {"Gasthaus"},
	"cmpa_camp_ph/kanban":   {"Gasthaus"},
	"trya_ph_1/kanban":      {"Gasthaus"},
	"trya_ph_2/kanban":      {"Gasthaus"},
}

// signSpecial: carved signs of their own (several triangles), by the
// candidate's id (looked at one by one)
var signSpecial = map[string]string{
	"s_ccho_1_1":        "Schild mit Schrift",
	"s_ayty_center_a_6": "Zeichen Gegenstände",
	"s_ayty_center_a_8": "Zeichen Rüstung",
	"s_ayty_center_a_9": "Zeichen Rundschild",
	"s_urgo_town_1":     "Hafenschild",
}

type schildCand struct {
	dekoEntry
	tris    []tri
	light   float64 // mean brightness of the vertex colours
	nrm     Vec     // mean normal (world)
	symbol  string  // what it shows ("" unknown)
	quarter int     // the quarter of the atlas it shows
}

// schildCands: every sign of every map, one entry per board (triangles of
// sign textures joined by shared corners or overlapping), the same board of
// a map's story states (folders _a, _b …) once.
func schildCands(r *ROM) []schildCand {
	var maps []string
	for n := range r.ByName {
		if strings.HasPrefix(n, "mapdata/flmap/") && strings.HasSuffix(n, ".nsbmd") {
			maps = append(maps, strings.Split(strings.TrimPrefix(n, "mapdata/flmap/"), "/")[0])
		}
	}
	sort.Strings(maps)
	var out []schildCand
	seen := map[string]bool{}
	for _, f := range maps {
		m, err := r.LoadMapModel(f)
		if err != nil {
			continue
		}
		var idx []int
		for i, tr := range m.Tris {
			if tr.mat != nil && isSignTex(tr.mat.texName) {
				idx = append(idx, i)
			}
		}
		par := map[int]int{}
		for _, i := range idx {
			par[i] = i
		}
		var find func(int) int
		find = func(i int) int {
			if par[i] == i {
				return i
			}
			par[i] = find(par[i])
			return par[i]
		}
		key := func(v Vec) [3]int64 {
			return [3]int64{int64(math.Round(v.X * 32)), int64(math.Round(v.Y * 32)), int64(math.Round(v.Z * 32))}
		}
		at := map[[3]int64]int{}
		for _, i := range idx {
			for _, v := range triWorld(m.Tris[i]) {
				k := key(v)
				if j, ok := at[k]; ok {
					par[find(i)] = find(j)
				} else {
					at[k] = i
				}
			}
		}
		type grp struct {
			lo, hi Vec
			tris   []int
		}
		var gl []*grp
		gm := map[int]*grp{}
		for _, i := range idx {
			g := gm[find(i)]
			w := triWorld(m.Tris[i])
			if g == nil {
				g = &grp{lo: w[0], hi: w[0]}
				gm[find(i)] = g
				gl = append(gl, g)
			}
			g.tris = append(g.tris, i)
			for _, v := range w {
				g.lo = Vec{math.Min(g.lo.X, v.X), math.Min(g.lo.Y, v.Y), math.Min(g.lo.Z, v.Z)}
				g.hi = Vec{math.Max(g.hi.X, v.X), math.Max(g.hi.Y, v.Y), math.Max(g.hi.Z, v.Z)}
			}
		}
		// parts of one carved sign that only overlap (no shared corner)
		for merged := true; merged; {
			merged = false
			for i := 0; i < len(gl) && !merged; i++ {
				for j := i + 1; j < len(gl); j++ {
					a, b := gl[i], gl[j]
					const e = 0.05
					if a.lo.X > b.hi.X+e || b.lo.X > a.hi.X+e || a.lo.Y > b.hi.Y+e || b.lo.Y > a.hi.Y+e || a.lo.Z > b.hi.Z+e || b.lo.Z > a.hi.Z+e {
						continue
					}
					a.tris = append(a.tris, b.tris...)
					a.lo = Vec{math.Min(a.lo.X, b.lo.X), math.Min(a.lo.Y, b.lo.Y), math.Min(a.lo.Z, b.lo.Z)}
					a.hi = Vec{math.Max(a.hi.X, b.hi.X), math.Max(a.hi.Y, b.hi.Y), math.Max(a.hi.Z, b.hi.Z)}
					gl = append(gl[:j], gl[j+1:]...)
					merged = true
					break
				}
			}
		}
		for _, g := range gl {
			ts := map[string]bool{}
			var st []string
			var tris []tri
			var light, ns, ss, tt float64
			var nrm Vec
			for _, i := range g.tris {
				tr := m.Tris[i]
				ts[tr.mat.texName] = true
				var s, t float64
				for _, v := range tr.v {
					s += v.s / 3
					t += v.t / 3
					light += float64(int(v.c.R)+int(v.c.G)+int(v.c.B)) / 3
					ns++
				}
				ss += s / float64(len(g.tris))
				tt += t / float64(len(g.tris))
				nrm = nrm.Add(triNormal(triWorld(tr)))
				st = append(st, fmt.Sprintf("%s:%d:%d", tr.mat.texName, int(math.Floor(s/32)), int(math.Floor(t/32))))
				tris = append(tris, tr)
			}
			sort.Strings(st)
			var texs []string
			for k := range ts {
				texs = append(texs, k)
			}
			sort.Strings(texs)
			e := g.hi.Sub(g.lo)
			k := fmt.Sprintf("%s|%s|%.1f|%.1f", townFamily(f), strings.Join(st, ","), math.Max(e.X, e.Z), e.Y)
			if seen[k] {
				continue
			}
			seen[k] = true
			c := schildCand{dekoEntry: dekoEntry{Src: f, X0: g.lo.X - 0.05, Z0: g.lo.Z - 0.05, X1: g.hi.X + 0.05, Z1: g.hi.Z + 0.05, GY: g.lo.Y, Texs: texs, From: f},
				tris: tris, light: light / ns, nrm: nrm}
			// the symbol: the quarter of the atlas the board's middle shows
			if len(texs) == 1 && len(tris) == 2 {
				syms := signSymbols[texs[0]]
				mat := tris[0].mat
				if mat.tex != nil {
					qx := wrap(ss, mat.tex.w, mat.repS, mat.flipS) * 2 / mat.tex.w
					qy := wrap(tt, mat.tex.h, mat.repT, mat.flipT) * 2 / mat.tex.h
					c.quarter = qx + 2*qy
				}
				if s, ok := signSymbols[townFamily(f)+"/"+texs[0]]; ok {
					syms = s
				}
				if len(syms) == 1 {
					c.symbol = syms[0]
				} else if len(syms) == 4 {
					c.symbol = syms[c.quarter]
				}
			}
			out = append(out, c)
		}
	}
	nr := map[string]int{}
	for i := range out {
		nr[out[i].Src]++
		out[i].ID = fmt.Sprintf("s_%s_%d", out[i].Src, nr[out[i].Src])
	}
	return out
}

// schildPick: the pieces for the catalogue. Boards: one per symbol and way
// of standing (upright on a wall, or tilted on a counter), the brightest
// (the towns' boards look alike); carved signs: those of signSpecial.
func schildPick(cs []schildCand) []dekoEntry {
	best := map[string]int{}
	var keys []string
	for i, c := range cs {
		if a, ok := signSpecial[c.ID]; ok {
			k := a
			best[k] = i
			keys = append(keys, k)
			continue
		}
		if c.symbol == "" || math.Max(c.X1-c.X0, c.Z1-c.Z0) > 1.8 {
			continue
		}
		way := "Wandschild"
		if l := c.nrm.Len(); l > 0 && math.Abs(c.nrm.Y/l) > 0.2 {
			way = "Aufsteller"
		}
		k := way + " " + c.symbol
		// bright, and facing south as the towns' fronts do (turned less)
		score := func(c schildCand) float64 { return c.light - 100*math.Abs(c.nrm.X)/c.nrm.Len() }
		if j, ok := best[k]; !ok {
			best[k] = i
			keys = append(keys, k)
		} else if score(c) > score(cs[j])+1 {
			best[k] = i
		}
	}
	var out []dekoEntry
	for _, k := range keys {
		d := cs[best[k]].dekoEntry
		d.Art = k
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Art != out[j].Art {
			return out[i].Art < out[j].Art
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func TestSchildGen(t *testing.T) {
	f := os.Getenv("SCHILD")
	if f == "" {
		t.Skip()
	}
	r, err := LoadROM(f)
	if err != nil {
		t.Fatal(err)
	}
	cs := schildCands(r)
	out := schildPick(cs)
	// the box of each takes its own triangles and no other sign's
	for _, d := range out {
		m, _ := r.LoadMapModel(d.Src)
		var c schildCand
		for _, x := range cs {
			if x.ID == d.ID {
				c = x
			}
		}
		b := kBuild{src: d.Src, x0: d.X0, z0: d.Z0, x1: d.X1, z1: d.Z1, gy: d.GY, texs: d.Texs}
		if tris, _ := catalogTris(m, d.ID, b); len(tris) != len(c.tris) {
			t.Errorf("%s: the box takes %d triangles, the sign has %d", d.ID, len(tris), len(c.tris))
		}
	}
	b, _ := json.MarshalIndent(out, "", " ")
	os.WriteFile(os.Getenv("OUT"), b, 0o644)
	for _, d := range out {
		t.Logf("%s %s %v", d.ID, d.Art, d.Texs)
	}
	t.Logf("%d signs", len(out))
}
