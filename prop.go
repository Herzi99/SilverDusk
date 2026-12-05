package main

// Props: copy only the triangles with given textures from a rectangle of
// another map (a barrel, a fence, scaffolding) and set them down anywhere,
// turned by any angle. Optional blocking boxes keep the player out.

import (
	"errors"
	"image/color"
	"math"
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
	for _, p := range props {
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
		sc := p.Scale
		if sc == 0 {
			sc = 1
		}
		sn, cs := math.Sincos(p.RotDeg * math.Pi / 180)
		xf := func(v Vec) Vec {
			dx, dz := (v.X-p.Anchor.X)*sc, (v.Z-p.Anchor.Z)*sc
			return Vec{p.At.X + dx*cs + dz*sn, p.At.Y + (v.Y-p.Anchor.Y)*sc, p.At.Z - dx*sn + dz*cs}
		}
		byMat := map[int]*meshPart{}
		var mats []int
		for _, t := range src.Tris {
			if t.mat == nil || (len(ok) > 0 && !ok[t.mat.texName]) || skip[t.mat.texName] {
				continue
			}
			w := triWorld(t)
			if cc := centroid(w); !p.Sel.has(cc.X, cc.Z) || (p.UseMin && cc.Y < p.MinY) {
				continue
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
			q := []Vec{{p.At.X - b, p.At.Y, p.At.Z - b}, {p.At.X + b, p.At.Y, p.At.Z - b}, {p.At.X + b, p.At.Y, p.At.Z + b}, {p.At.X - b, p.At.Y, p.At.Z + b}}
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
