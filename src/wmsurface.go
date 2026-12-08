package main

import (
	"fmt"
	"math"
)

// wmSurface: what lies on top at each 2 x 2 cell of the old world map
// (x -384..384, z -288..288), for the builder's checks: 's' sea, 'l' land,
// 'c' cliff, '.' nothing. Row by row (z), 384 cells a row.
func wmSurface(r *ROM) (string, error) {
	const step, w, h = 2.0, 384, 288
	cols, err := worldCols(r)
	if err != nil {
		return "", err
	}
	byName := map[string]*wmCol{}
	for _, c := range cols {
		byName[c.name] = c
	}
	top := make([]float64, w*h)
	kind := make([]byte, w*h)
	for i := range top {
		top[i], kind[i] = math.Inf(-1), '.'
	}
	for tx := 0; tx < wmGridX; tx++ {
		for tz := 0; tz < wmGridZ; tz++ {
			c := byName[fmt.Sprintf("wm%dx_%dz.bin", tx, tz)]
			if c == nil {
				c = byName[fmt.Sprintf("wm%02dx_%02dz.bin", tx, tz)]
			}
			if c == nil {
				continue
			}
			n := int(le.Uint32(c.data))
			for k := 0; k < n; k++ {
				P, typ := c.tri(k)
				var ch byte
				switch typ {
				case 7:
					ch = 's'
				case 13:
					continue // under the sea
				case 15:
					ch = 'c'
				default:
					ch = 'l'
				}
				x0 := math.Min(P[0].X, math.Min(P[1].X, P[2].X))
				x1 := math.Max(P[0].X, math.Max(P[1].X, P[2].X))
				z0 := math.Min(P[0].Z, math.Min(P[1].Z, P[2].Z))
				z1 := math.Max(P[0].Z, math.Max(P[1].Z, P[2].Z))
				i0, i1 := int(math.Floor((x0+384)/step)), int(math.Floor((x1+384)/step))
				j0, j1 := int(math.Floor((z0+288)/step)), int(math.Floor((z1+288)/step))
				for j := max(j0, 0); j <= min(j1, h-1); j++ {
					for i := max(i0, 0); i <= min(i1, w-1); i++ {
						x, z := -384+(float64(i)+0.5)*step, -288+(float64(j)+0.5)*step
						y, in := triHeight(P, x, z)
						if in && y > top[j*w+i] {
							top[j*w+i], kind[j*w+i] = y, ch
						}
					}
				}
			}
		}
	}
	return string(kind), nil
}
