package main

import "math"

// Cut out of a town, a house brings the barrels, jugs and sacks that stood
// around it, often cut in half by the rectangle. propTex: the textures those
// small things are drawn with; small free-standing pieces of them go.
var propTex = map[string]bool{"hrp_obj01": true, "hrp_obj02": true, "hukuro_ita": true}

// smallProps marks (true) the triangles that belong to a small thing with
// some depth (a barrel, a jug, a sack: under propMax across, deeper than
// propMinDepth): pieces of those textures joined by shared corners. Flat
// pieces of the same textures (windows, signs on a wall) stay.
func smallProps(ws [][3]Vec, texs []string) []bool {
	const propMax, propMinDepth = 1.6, 0.12
	drop := make([]bool, len(ws))
	key := func(v Vec) [3]int64 {
		return [3]int64{int64(math.Round(v.X * 64)), int64(math.Round(v.Y * 64)), int64(math.Round(v.Z * 64))}
	}
	parent := make([]int, len(ws))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	at := map[[3]int64]int{}
	for i, w := range ws {
		if !propTex[texs[i]] {
			continue
		}
		for _, v := range w {
			k := key(v)
			if j, ok := at[k]; ok {
				parent[find(i)] = find(j)
			} else {
				at[k] = i
			}
		}
	}
	type box struct{ lo, hi Vec }
	boxes := map[int]*box{}
	for i, w := range ws {
		if !propTex[texs[i]] {
			continue
		}
		r := find(i)
		b := boxes[r]
		if b == nil {
			b = &box{w[0], w[0]}
			boxes[r] = b
		}
		for _, v := range w {
			b.lo = Vec{math.Min(b.lo.X, v.X), math.Min(b.lo.Y, v.Y), math.Min(b.lo.Z, v.Z)}
			b.hi = Vec{math.Max(b.hi.X, v.X), math.Max(b.hi.Y, v.Y), math.Max(b.hi.Z, v.Z)}
		}
	}
	for i := range ws {
		if !propTex[texs[i]] {
			continue
		}
		b := boxes[find(i)]
		e := b.hi.Sub(b.lo)
		mx := math.Max(e.X, math.Max(e.Y, e.Z))
		mn := math.Min(e.X, math.Min(e.Y, e.Z))
		drop[i] = mx < propMax && mn > propMinDepth
	}
	return drop
}

// keepsProps: pieces that keep their small things (the market stand's goods,
// the tent); houses and halls leave them out.
func keepsProps(id string) bool { return id == "stand" || id == "zelt" }
