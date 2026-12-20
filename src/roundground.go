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
// Paving gets a curb as the roads of Harapa: a row of stones along its
// edge, as wide everywhere (cut by the distance in from the edge, the mask
// over its slope), the stones laid along it.

import "math"

const (
	roundThr  = 0.35
	roundSub  = 4
	roundCurb = 0.45 // a curb's width (world units), as Harapa's roads have
	curbTexel = 8.0  // texels across a curb: the upper row of stones of its texture
)

// clipLevel: the part of a polygon where the field (given at its corners,
// linear between them) is at or over level (above) or under it.
func clipLevel(pts [][2]float64, fv []float64, level float64, above bool) ([][2]float64, []float64) {
	var out [][2]float64
	var ov []float64
	in := func(v float64) bool { return (v >= level) == above }
	for k := range pts {
		a, b := pts[k], pts[(k+1)%len(pts)]
		fa, fb := fv[k], fv[(k+1)%len(pts)]
		if in(fa) {
			out = append(out, a)
			ov = append(ov, fa)
		}
		if in(fa) != in(fb) {
			u := (fa - level) / (fa - fb)
			out = append(out, [2]float64{a[0] + (b[0]-a[0])*u, a[1] + (b[1]-a[1])*u})
			ov = append(ov, level)
		}
	}
	return out, ov
}

func softAt(soft [][]float64, W, H int, u, v float64) float64 {
	i0, j0 := int(math.Floor(u)), int(math.Floor(v))
	fu, fv := u-float64(i0), v-float64(j0)
	g := func(i, j int) float64 {
		return soft[max(0, min(H-1, j))][max(0, min(W-1, i))]
	}
	return (g(i0, j0)*(1-fu)+g(i0+1, j0)*fu)*(1-fv) + (g(i0, j0+1)*(1-fu)+g(i0+1, j0+1)*fu)*fv
}

// curb: for a ground, the texture of a row of stones along its edge (as the
// paths of the game's own towns have); its stones are laid along the edge
// (texture coordinates of their own), one row across.
func (t *planTerr) roundGround(cellTexOf func(byte) (int, bool), prio map[int]int, curb map[int]int) []extraTri {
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
			return softAt(soft, W, H, x-float64(p.X0)-0.5, z-float64(p.Z0)-0.5)
		}
		grad := func(x, z float64) (float64, float64) {
			const h = 0.05
			return (f(x+h, z) - f(x-h, z)) / (2 * h), (f(x, z+h) - f(x, z-h)) / (2 * h)
		}
		// the distance in from the edge (about: the mask over its slope), so
		// that a curb is as wide on curves as on straight runs
		dist := func(x, z float64) float64 {
			gx, gz := grad(x, z)
			return (f(x, z) - roundThr) / math.Max(0.05, math.Hypot(gx, gz))
		}
		curbTex, hasCurb := curb[tex]
		lv := func(x, z float64) float64 { return f(x, z) - roundThr }
		inner := 0.0
		if hasCurb {
			lv = dist
			inner = roundCurb
		}
		// a curb piece's texture: along the edge (its direction to the
		// nearest eighth of a turn, so straight runs have no seams), across
		// from the outer edge in
		curbST := func(pts [][2]float64, dv []float64) [][2]float64 {
			var cx, cz float64
			for _, q := range pts {
				cx += q[0] / float64(len(pts))
				cz += q[1] / float64(len(pts))
			}
			gx, gz := grad(cx, cz)
			a := math.Round(math.Atan2(gz, gx)/(math.Pi/4)) * math.Pi / 4
			tx, tz := -math.Sin(a), math.Cos(a)
			sc := curbTexel / roundCurb
			st := make([][2]float64, len(pts))
			for k, q := range pts {
				st[k] = [2]float64{(q[0]*tx + q[1]*tz) * sc, math.Max(0, math.Min(1, dv[k]/roundCurb)) * curbTexel}
			}
			return st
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
						v := lv(x0+float64(a)*st, z0+float64(b)*st)
						if v >= 0 {
							outside = false
						}
						if v < inner {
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
							return lv(xa, za) >= inner && lv(xa+st, za) >= inner && lv(xa+st, za+st) >= inner && lv(xa, za+st) >= inner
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
						q := [][2]float64{{xa, za}, {xa + st, za}, {xa + st, za + st}, {xa, za + st}}
						fv := []float64{lv(q[0][0], q[0][1]), lv(q[1][0], q[1][1]), lv(q[2][0], q[2][1]), lv(q[3][0], q[3][1])}
						emit := func(pts [][2]float64, tx int, uv [][2]float64) {
							for k := 1; k+1 < len(pts); k++ {
								e := extraTri{V: [3]Vec{{pts[0][0], y, pts[0][1]}, {pts[k][0], y, pts[k][1]}, {pts[k+1][0], y, pts[k+1][1]}}, Tex: tx, Up: true}
								if uv != nil {
									e.ST = &[3][2]float64{uv[0], uv[k], uv[k+1]}
								}
								out = append(out, e)
							}
						}
						pin, vin := clipLevel(q, fv, 0, true)
						if len(pin) < 3 {
							continue
						}
						if !hasCurb {
							emit(pin, tex, nil)
							continue
						}
						band, bv := clipLevel(pin, vin, inner, false)
						if len(band) >= 3 {
							emit(band, curbTex, curbST(band, bv))
						}
						core, _ := clipLevel(pin, vin, inner, true)
						emit(core, tex, nil)
					}
				}
			}
		}
	}
	return out
}
