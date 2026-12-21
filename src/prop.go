package main

// Props: copy only the triangles with given textures from a rectangle of
// another map (a barrel, a fence, scaffolding) and set them down anywhere,
// turned by any angle. Optional blocking boxes keep the player out.

import (
	"errors"
	"image/color"
	"math"
	"strings"
)

type propSpec struct {
	Src    string
	Sel    pieceSel
	Texs   []string // empty: all textures
	Anchor Vec      // point of the source that lands on At
	At     Vec
	RotDeg float64
	Block  float64 // half size of a blocking square around At (0: none)
	MinY   float64 // only triangles whose centre lies above this (source y); 0 = all
	UseMin bool
	Skip   []string // textures left out
	Scale  float64  // uniform scale (0 = 1)
	// BlockW, BlockD: half sizes of a turned blocking rectangle
	BlockW, BlockD float64
	Tint           []texTint // multiply vertex colours of these textures
	// RoofY > 0: trim roof parts above this source height to the walls
	RoofY float64
	// Close: a house cut out of a town (houseclose.go): wall pieces of the
	// neighbours go, missing back and side walls are mirrored from the front
	Close bool
	// FlatGround: leave out flat triangles at GroundY (source height): the
	// town's floor around a house
	FlatGround bool
	GroundY    float64
	// DropProps: leave out the barrels, jugs and sacks around a house (propclean.go)
	DropProps bool
	// Hull: the floor under the piece is cut out along its outline where a
	// body would touch it (propcol.go), the rim made a wall. Doors (source
	// coordinates: the entrance in front, then where Matthew is when the
	// door takes him in) keep a way in.
	Hull     bool
	HullKind hullKind
	Doors    [][4]float64
	// Loose: a house: also the things standing loose around it go
	// (propclean.go looseParts)
	Loose bool
	// KeepSigns: a sign piece; every other piece leaves the shop and inn
	// signs of its source out (propclean.go isSignTex)
	KeepSigns bool
	// OnTop: set At on the highest surface under it (the roof of a house
	// set before, a counter, the map's own roofs), Lift above it
	OnTop bool
	Lift  float64
}

// flatAt: a flat, upward triangle lying at height y (the floor of a town)
func flatAt(w [3]Vec, y float64) bool {
	n := triNormal(w)
	if n.Y < 0.95 {
		return false
	}
	for _, v := range w {
		if math.Abs(v.Y-y) > 0.15 {
			return false
		}
	}
	return true
}

// place: where a point of the source lands, turned by RotDeg about the
// anchor (seen from above counter-clockwise: at 90 degrees the side that
// faced south faces east, as the builder draws it) and scaled.
func (p propSpec) place(v Vec) Vec {
	sc := p.Scale
	if sc == 0 {
		sc = 1
	}
	sn, cs := math.Sincos(p.RotDeg * math.Pi / 180)
	dx, dz := (v.X-p.Anchor.X)*sc, (v.Z-p.Anchor.Z)*sc
	return Vec{p.At.X + dx*cs + dz*sn, p.At.Y + (v.Y-p.Anchor.Y)*sc, p.At.Z - dx*sn + dz*cs}
}

func (a *App) pasteProps(folder string, props []propSpec) error {
	dst, err := a.rom.LoadMapModel(folder)
	if err != nil {
		return err
	}
	c, err := a.rom.LoadCol(folder)
	if err != nil {
		return err
	}
	bySrc := map[string][]meshPart{}
	srcs := map[string]*MapModel{}
	var order []string
	// pieces set on top of others come after them; placed: the triangles
	// set so far and the map's own, to find what lies under them
	var under, onTop []propSpec
	for _, p := range props {
		if p.OnTop {
			onTop = append(onTop, p)
		} else {
			under = append(under, p)
		}
	}
	props = append(under, onTop...)
	var placed [][3]Vec
	if len(onTop) > 0 {
		for _, t := range dst.Tris {
			placed = append(placed, triWorld(t))
		}
	}
	for _, p := range props {
		if p.OnTop {
			if h, ok := topAt(placed, p.At.X, p.At.Z); ok {
				p.At.Y = h + p.Lift
			}
		}
		src := srcs[p.Src]
		if src == nil {
			if src, err = a.rom.LoadMapModel(p.Src); err != nil {
				return err
			}
			srcs[p.Src] = src
			order = append(order, p.Src)
		}
		p.Sel.norm()
		ok := map[string]bool{}
		for _, t := range p.Texs {
			ok[t] = true
		}
		skip := map[string]bool{}
		for _, t := range p.Skip {
			skip[t] = true
		}
		sn, cs := math.Sincos(p.RotDeg * math.Pi / 180)
		xf := p.place
		var trim *roofTrim
		if p.RoofY > 0 {
			trim = newRoofTrim(src, p.Sel, p.RoofY)
		}
		byMat := map[int]*meshPart{}
		var mats []int
		var picked []pickedTri
		for _, t := range src.Tris {
			if t.mat == nil || (len(ok) > 0 && !ok[t.mat.texName]) || skip[t.mat.texName] || (!p.KeepSigns && isSignTex(t.mat.texName)) {
				continue
			}
			w := triWorld(t)
			if cc := centroid(w); !p.Sel.has(cc.X, cc.Z) || (p.UseMin && cc.Y < p.MinY) {
				continue
			}
			if p.FlatGround && flatAt(w, p.GroundY) {
				continue
			}
			var keep bool
			if w, keep = trim.apply(t.mat.texName, w); !keep {
				continue
			}
			picked = append(picked, pickedTri{t: t, w: w})
		}
		if p.DropProps {
			ws, texs := make([][3]Vec, len(picked)), make([]string, len(picked))
			for i, pt := range picked {
				ws[i], texs[i] = pt.w, pt.t.mat.texName
			}
			drop := smallProps(ws, texs)
			for i, l := range looseParts(ws, p.Loose) {
				drop[i] = drop[i] || l
			}
			kept := picked[:0]
			for i, pt := range picked {
				if !drop[i] {
					kept = append(kept, pt)
				}
			}
			picked = kept
		}
		if p.Close {
			picked = closeHouse(picked, p.Sel)
		}
		if p.Hull {
			var ws [][3]Vec
			for _, pt := range picked {
				ws = append(ws, [3]Vec{xf(pt.w[0]), xf(pt.w[1]), xf(pt.w[2])})
			}
			var doors [][2]Vec
			for _, d := range p.Doors {
				e := xf(Vec{d[0], p.Anchor.Y, d[1]})
				in := xf(Vec{d[2], p.Anchor.Y, d[3]})
				doors = append(doors, [2]Vec{e, in})
			}
			for _, poly := range hullPieces(ws, p.At.Y, doors, p.HullKind) {
				c.CutHole(poly, p.At.Y, 1)
			}
		}
		for _, pt := range picked {
			t, w := pt.t, pt.w
			if len(onTop) > 0 {
				placed = append(placed, [3]Vec{xf(w[0]), xf(w[1]), xf(w[2])})
			}
			mp := byMat[t.matID]
			if mp == nil {
				mp = &meshPart{MatID: t.matID, Tex: t.mat.texName, Pal: t.mat.palName}
				byMat[t.matID] = mp
				mats = append(mats, t.matID)
			}
			var mt [3]meshVert
			for k, v := range t.v {
				vc := color.NRGBA{v.c.R, v.c.G, v.c.B, 255}
				for _, tt := range p.Tint {
					if tt.texs[t.mat.texName] {
						vc = tint555(vc, tt.c)
					}
				}
				mt[k] = meshVert{P: xf(w[k]), S: v.s, T: v.t, C: to555(vc)}
			}
			if pt.flip { // mirrored: the other winding keeps it facing outwards
				mt[1], mt[2] = mt[2], mt[1]
			}
			mp.Tris = append(mp.Tris, mt)
		}
		if len(mats) == 0 {
			return errors.New("prop: nothing selected in " + p.Src)
		}
		// one part per source material for all props together (the map
		// allows only 255 shapes)
		for _, id := range mats {
			merged := false
			for k := range bySrc[p.Src] {
				if bySrc[p.Src][k].MatID == id {
					bySrc[p.Src][k].Tris = append(bySrc[p.Src][k].Tris, byMat[id].Tris...)
					merged = true
					break
				}
			}
			if !merged {
				bySrc[p.Src] = append(bySrc[p.Src], *byMat[id])
			}
		}
		if p.BlockW > 0 && p.BlockD > 0 {
			var q []Vec
			for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
				dx, dz := d[0]*p.BlockW, d[1]*p.BlockD
				q = append(q, Vec{p.At.X + dx*cs + dz*sn, p.At.Y, p.At.Z - dx*sn + dz*cs})
			}
			for k := range q {
				c.AddEdgeWall(q[k], q[(k+1)%4])
			}
		}
		if p.Block > 0 {
			b := p.Block
			// counter-clockwise seen from above: each wall's triangles face
			// outward (AddWall: to the right of a to b). Clockwise, they faced
			// inward, and one walked into a fountain and could not get out.
			q := []Vec{{p.At.X - b, p.At.Y, p.At.Z - b}, {p.At.X - b, p.At.Y, p.At.Z + b}, {p.At.X + b, p.At.Y, p.At.Z + b}, {p.At.X + b, p.At.Y, p.At.Z - b}}
			for k := range q {
				c.AddWall(q[k], q[(k+1)%4], 1.5)
			}
		}
	}
	for _, s := range order {
		if err := dst.addParts(srcs[s], bySrc[s]); err != nil {
			return err
		}
	}
	if err := dst.Save(); err != nil {
		return err
	}
	a.rom.SaveCol(folder, c)
	return nil
}

// Roof trim for the Kalay houses: in the source town the roof terraces
// (ledges, roof floor, roof jars) reach about two units over to the next
// building. Cut out alone, those parts hang in the air, so above roofY they
// are kept only over the house's own walls (and squeezed onto them).
var roofTrimTex = map[string]bool{"hrp_dansa01": true, "hrp_jimen05": true, "hrp_obj02": true}

func isHouseWallTex(t string) bool {
	for _, p := range []string{"hrp_wall", "hrp_tile", "hrp_arch", "hrp_ph_gate"} {
		if strings.HasPrefix(t, p) {
			return true
		}
	}
	return false
}

type roofTrim struct {
	box   pieceSel // footprint of the walls (source xz)
	roofY float64  // source height from which the trim applies
}

// newRoofTrim finds the wall footprint of the piece sel in src.
func newRoofTrim(src *MapModel, sel pieceSel, roofY float64) *roofTrim {
	t := &roofTrim{box: pieceSel{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}, roofY: roofY}
	for _, tr := range src.Tris {
		if tr.mat == nil || !isHouseWallTex(tr.mat.texName) {
			continue
		}
		w := triWorld(tr)
		if cc := centroid(w); !sel.has(cc.X, cc.Z) || cc.Y < roofY-3 {
			continue
		}
		for _, v := range w {
			t.box.X0, t.box.Z0 = math.Min(t.box.X0, v.X), math.Min(t.box.Z0, v.Z)
			t.box.X1, t.box.Z1 = math.Max(t.box.X1, v.X), math.Max(t.box.Z1, v.Z)
		}
	}
	if t.box.X0 > t.box.X1 {
		return nil
	}
	return t
}

// apply returns the triangle to use (false: leave it out).
func (t *roofTrim) apply(tex string, w [3]Vec) ([3]Vec, bool) {
	if t == nil || !roofTrimTex[tex] {
		return w, true
	}
	cc := centroid(w)
	if cc.Y < t.roofY {
		return w, true
	}
	const m = 0.15
	if cc.X < t.box.X0-m || cc.X > t.box.X1+m || cc.Z < t.box.Z0-m || cc.Z > t.box.Z1+m {
		return w, false
	}
	for k := range w {
		w[k].X = math.Min(math.Max(w[k].X, t.box.X0), t.box.X1)
		w[k].Z = math.Min(math.Max(w[k].Z, t.box.Z0), t.box.Z1)
	}
	return w, true
}
