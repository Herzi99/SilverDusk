package main

// Painted ground (paths and squares drawn cell by cell) with natural,
// rounded outlines instead of the cells' steps: each kind of ground is a
// mask over the cells, softened (1-2-1 in both directions) and read
// between the cell centres; where it is over roundThr, an overlay of the
// ground lies on the cell (4×4 pieces per cell, cut along the line where
// the soft mask crosses the threshold). A straight edge stays on the cell
// border (a little outside), corners and steps become curves, and a path
// one cell wide keeps most of its width. Overlays lie only on cells next
// to a lower ground; the cells further in show the ground in the mesh
// itself (its triangles between cell centres take the lowest ground).

import "math"

const (
	roundThr   = 0.35
	roundSub   = 4
	roundNoise = 0.14
)

func softAt(soft [][]float64, W, H int, u, v float64) float64 {
	i0, j0 := int(math.Floor(u)), int(math.Floor(v))
	fu, fv := u-float64(i0), v-float64(j0)
	g := func(i, j int) float64 {
		return soft[max(0, min(H-1, j))][max(0, min(W-1, i))]
	}
	return (g(i0, j0)*(1-fu)+g(i0+1, j0)*fu)*(1-fv) + (g(i0, j0+1)*(1-fu)+g(i0+1, j0+1)*fu)*fv
}

func (t *planTerr) roundGround(cellTexOf func(byte) (int, bool), prio map[int]int) []extraTri {
	p := t.p
	W, H := p.W, p.H
	kind := make([][]int, H) // prio of each cell's ground, -1: none
	for j := range kind {
		kind[j] = make([]int, W)
		for i := range kind[j] {
			kind[j][i] = -1
			cx, cz := float64(p.X0+i)+0.5, float64(p.Z0+j)+0.5
			if ct, ok := cellTexOf(t.ground(cx, cz)); ok {
				kind[j][i] = prio[ct]
			}
		}
	}
	at := func(i, j int) int {
		i = max(0, min(W-1, i))
		j = max(0, min(H-1, j))
		return kind[j][i]
	}
	var out []extraTri
	byPrio := map[int]int{}
	for tex, pr := range prio {
		byPrio[pr] = tex
	}
	for pr := 1; pr <= 4; pr++ {
		tex, ok := byPrio[pr]
		if !ok {
			continue
		}
		present := false
		for j := range kind {
			for i := range kind[j] {
				present = present || kind[j][i] == pr
			}
		}
		if !present {
			continue
		}
		// soft mask: cells of this ground or a higher one
		soft := make([][]float64, H)
		any := false
		for j := range soft {
			soft[j] = make([]float64, W)
			for i := range soft[j] {
				s := 0.0
				for dj := -1; dj <= 1; dj++ {
					for di := -1; di <= 1; di++ {
						if at(i+di, j+dj) >= pr {
							s += float64((2 - abs(di)) * (2 - abs(dj)))
						}
					}
				}
				soft[j][i] = s / 16
				if at(i, j) >= pr {
					any = true
				}
			}
		}
		if !any {
			continue
		}
		// a second softening: wider, calmer curves
		soft2 := make([][]float64, H)
		for j := range soft2 {
			soft2[j] = make([]float64, W)
			for i := range soft2[j] {
				s := 0.0
				for dj := -1; dj <= 1; dj++ {
					for di := -1; di <= 1; di++ {
						jj, ii := max(0, min(H-1, j+dj)), max(0, min(W-1, i+di))
						s += soft[jj][ii] * float64((2-abs(di))*(2-abs(dj)))
					}
				}
				soft2[j][i] = s / 16
			}
		}
		soft = soft2
		f := func(x, z float64) float64 {
			// a little unevenness, as laid by hand
			n := (vnoise(x*1.3+7*float64(pr), z*1.3) - 0.5) * roundNoise
			return softAt(soft, W, H, x-float64(p.X0)-0.5, z-float64(p.Z0)-0.5) + n
		}

		for j := 0; j < H; j++ {
			for i := 0; i < W; i++ {
				// only where this ground meets a lower one
				edge, has := false, false
				for dj := -1; dj <= 1; dj++ {
					for di := -1; di <= 1; di++ {
						k := at(i+di, j+dj)
						if k >= pr {
							has = true
						} else {
							edge = true
						}
					}
				}
				if !edge || !has || kind[j][i] < 0 {
					continue
				}
				x0, z0 := float64(p.X0+i), float64(p.Z0+j)
				cx, cz := x0+0.5, z0+0.5
				if t.isRamp(cx, cz) || t.blocked(cx, cz) {
					continue
				}
				if _, _, fo := t.fountain(cx, cz); fo {
					continue
				}
				y := t.hcell(cx, cz) + 0.02 + 0.003*float64(pr)
				st := 1.0 / roundSub
				// wholly in or out: one quad or nothing
				in, outside := true, true
				for b := 0; b <= roundSub; b++ {
					for a := 0; a <= roundSub; a++ {
						if f(x0+float64(a)*st, z0+float64(b)*st) >= roundThr {
							outside = false
						} else {
							in = false
						}
					}
				}
				if outside {
					continue
				}
				if in {
					A, B, C, D := Vec{x0, y, z0}, Vec{x0 + 1, y, z0}, Vec{x0 + 1, y, z0 + 1}, Vec{x0, y, z0 + 1}
					out = append(out, extraTri{V: [3]Vec{A, B, C}, Tex: tex, Up: true}, extraTri{V: [3]Vec{A, C, D}, Tex: tex, Up: true})
					continue
				}
				for b := 0; b < roundSub; b++ {
					for a := 0; a < roundSub; a++ {
						xa, za := x0+float64(a)*st, z0+float64(b)*st
						// a run of pieces wholly inside: one quad
						full := func(a int) bool {
							xa := x0 + float64(a)*st
							return f(xa, za) >= roundThr && f(xa+st, za) >= roundThr && f(xa+st, za+st) >= roundThr && f(xa, za+st) >= roundThr
						}
						if full(a) {
							e := a + 1
							for e < roundSub && full(e) {
								e++
							}
							xe := x0 + float64(e)*st
							A, B, C, D := Vec{xa, y, za}, Vec{xe, y, za}, Vec{xe, y, za + st}, Vec{xa, y, za + st}
							out = append(out, extraTri{V: [3]Vec{A, B, C}, Tex: tex, Up: true}, extraTri{V: [3]Vec{A, C, D}, Tex: tex, Up: true})
							a = e - 1
							continue
						}
						q := [4][2]float64{{xa, za}, {xa + st, za}, {xa + st, za + st}, {xa, za + st}}
						for _, tri := range [2][3]int{{0, 1, 2}, {0, 2, 3}} {
							var pts [][2]float64
							for k := 0; k < 3; k++ {
								pa, pb := q[tri[k]], q[tri[(k+1)%3]]
								fa, fb := f(pa[0], pa[1])-roundThr, f(pb[0], pb[1])-roundThr
								if fa >= 0 {
									pts = append(pts, pa)
								}
								if (fa >= 0) != (fb >= 0) {
									u := fa / (fa - fb)
									pts = append(pts, [2]float64{pa[0] + (pb[0]-pa[0])*u, pa[1] + (pb[1]-pa[1])*u})
								}
							}
							for k := 1; k+1 < len(pts); k++ {
								out = append(out, extraTri{V: [3]Vec{{pts[0][0], y, pts[0][1]}, {pts[k][0], y, pts[k][1]}, {pts[k+1][0], y, pts[k+1][1]}}, Tex: tex, Up: true})
							}
						}
					}
				}
			}
		}
	}
	return out
}
