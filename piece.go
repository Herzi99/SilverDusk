package main

// Pieces: copy part of a map (model and collision inside a rectangle) and
// paste it into the same or another map, moved, turned in 90° steps and
// raised or lowered.

import (
	"encoding/base64"
	"errors"
	"image/color"
	"math"
)

type pieceSel struct {
	X0, Z0, X1, Z1 float64
}

func (s *pieceSel) norm() {
	if s.X0 > s.X1 {
		s.X0, s.X1 = s.X1, s.X0
	}
	if s.Z0 > s.Z1 {
		s.Z0, s.Z1 = s.Z1, s.Z0
	}
}

func (s pieceSel) has(x, z float64) bool {
	return x >= s.X0 && x <= s.X1 && z >= s.Z0 && z <= s.Z1
}

func (s pieceSel) center() (float64, float64) { return (s.X0 + s.X1) / 2, (s.Z0 + s.Z1) / 2 }

func centroid(v [3]Vec) Vec {
	return Vec{(v[0].X + v[1].X + v[2].X) / 3, (v[0].Y + v[1].Y + v[2].Y) / 3, (v[0].Z + v[1].Z + v[2].Z) / 3}
}

// backdrop tells sky domes and far scenery apart from level geometry.
func backdrop(v [3]Vec) bool {
	for k := range v {
		w := v[(k+1)%3]
		if math.Hypot(v[k].X-w.X, v[k].Z-w.Z) > 40 {
			return true
		}
	}
	area := math.Abs((v[1].X-v[0].X)*(v[2].Z-v[0].Z)-(v[2].X-v[0].X)*(v[1].Z-v[0].Z)) / 2
	return area > 250
}

// pieceTris returns the model triangles of the piece.
func (m *MapModel) pieceTris(sel pieceSel) []int {
	var out []int
	for i, t := range m.Tris {
		w := triWorld(t)
		if backdrop(w) {
			continue
		}
		if c := centroid(w); sel.has(c.X, c.Z) {
			out = append(out, i)
		}
	}
	return out
}

func (c *ColFile) pieceTris(sel pieceSel) []int {
	var out []int
	for i, t := range c.Tris {
		if cc := centroid(t.V); sel.has(cc.X, cc.Z) {
			out = append(out, i)
		}
	}
	return out
}

// pieceXF moves a point of the piece: turned rot×90° around the piece's
// centre, centre moved to (dx, dz), raised by dy.
func pieceXF(sel pieceSel, rot int, dx, dy, dz float64) (func(Vec) Vec, func(Vec) Vec) {
	cx, cz := sel.center()
	turn := func(u, w float64) (float64, float64) {
		for k := 0; k < ((rot%4)+4)%4; k++ {
			u, w = -w, u
		}
		return u, w
	}
	pos := func(p Vec) Vec {
		u, w := turn(p.X-cx, p.Z-cz)
		return Vec{dx + u, p.Y + dy, dz + w}
	}
	dir := func(d Vec) Vec {
		u, w := turn(d.X, d.Z)
		return Vec{u, d.Y, w}
	}
	return pos, dir
}

type pieceInfo struct {
	Tris   int     `json:"tris"`
	Col    int     `json:"col"`
	FloorY float64 `json:"floorY"`
	PNG    string  `json:"png"`
	B      Bounds  `json:"b"`
}

func (a *App) pieceInfo(folder string, sel pieceSel) (*pieceInfo, error) {
	sel.norm()
	m, err := a.rom.LoadMapModel(folder)
	if err != nil {
		return nil, err
	}
	idx := m.pieceTris(sel)
	info := &pieceInfo{Tris: len(idx)}
	if c, err := a.rom.LoadCol(folder); err == nil {
		info.Col = len(c.pieceTris(sel))
		cx, cz := sel.center()
		if y, _, ok := floorAt(c, cx, math.NaN(), cz); ok {
			info.FloorY = r2(y)
		} else {
			// lowest floor inside the piece
			lo := math.Inf(1)
			for _, i := range c.pieceTris(sel) {
				if c.Tris[i].N.Y >= 0.5 {
					lo = math.Min(lo, centroid(c.Tris[i].V).Y)
				}
			}
			if !math.IsInf(lo, 1) {
				info.FloorY = r2(lo)
			}
		}
	}
	if len(idx) > 0 {
		var tris []tri
		for _, i := range idx {
			tris = append(tris, m.Tris[i])
		}
		png, b := renderTop(tris, 256)
		info.PNG = base64.StdEncoding.EncodeToString(png)
		info.B = b
	}
	return info, nil
}

// pastePiece copies the piece sel of map srcMap into folder. The piece's
// floor height srcY ends up at height y, its centre at (x, z).
func (a *App) pastePiece(folder, srcMap string, sel pieceSel, x, y, z float64, rot int, walls bool) error {
	sel.norm()
	if sel.X1-sel.X0 < 0.25 || sel.Z1-sel.Z0 < 0.25 {
		return errors.New("the area is too small")
	}
	src, err := a.rom.LoadMapModel(srcMap)
	if err != nil {
		return err
	}
	scol, err := a.rom.LoadCol(srcMap)
	if err != nil {
		return err
	}
	info, err := a.pieceInfo(srcMap, sel)
	if err != nil {
		return err
	}
	idx := src.pieceTris(sel)
	if len(idx) == 0 {
		return errors.New("there is nothing to copy in this rectangle")
	}
	pos, dir := pieceXF(sel, rot, x, y-info.FloorY, z)
	// model: one part per source material, original UVs and lighting
	byMat := map[int]*meshPart{}
	var order []int
	for _, i := range idx {
		t := src.Tris[i]
		p := byMat[t.matID]
		if p == nil {
			p = &meshPart{MatID: t.matID}
			if t.mat != nil {
				p.Tex, p.Pal = t.mat.texName, t.mat.palName
			}
			byMat[t.matID] = p
			order = append(order, t.matID)
		}
		var mt [3]meshVert
		for k, v := range t.v {
			mt[k] = meshVert{P: pos(Vec{v.x, v.y, v.z}), S: v.s, T: v.t, C: to555(color.NRGBA{v.c.R, v.c.G, v.c.B, 255})}
		}
		p.Tris = append(p.Tris, mt)
	}
	var parts []meshPart
	for _, id := range order {
		parts = append(parts, *byMat[id])
	}
	dst := src
	if srcMap != folder {
		if dst, err = a.rom.LoadMapModel(folder); err != nil {
			return err
		}
	}
	c, err := a.rom.LoadCol(folder)
	if err != nil {
		return err
	}
	// collision: triangles and their original walls
	cidx := scol.pieceTris(sel)
	remap := map[int]int{}
	base := len(c.Tris)
	for _, i := range cidx {
		t := scol.Tris[i]
		var nt ColTri
		for k := range t.V {
			nt.V[k] = pos(t.V[k])
		}
		nt.N, nt.Attr = dir(t.N), t.Attr
		remap[i] = len(c.Tris)
		c.Tris = append(c.Tris, nt)
	}
	first := len(c.Edges)
	had := map[[2]int]bool{}
	for _, e := range scol.Edges {
		ni, ok := remap[e.Tri]
		if !ok {
			continue
		}
		had[[2]int{ni, e.Edge}] = true
		c.Edges = append(c.Edges, ColEdge{Tri: ni, Edge: e.Edge, P: pos(e.P), D: dir(e.D), N: dir(e.N)})
	}
	if walls {
		// walls where the cut left floor open
		set := map[int]bool{}
		for i := base; i < len(c.Tris); i++ {
			if c.Tris[i].N.Y >= 0.5 && c.Tris[i].Attr&0xffff != 2 {
				set[i] = true
			}
		}
		for _, e := range c.OpenEdges(set) {
			if !had[[2]int{e.Tri, e.Edge}] {
				c.Edges = append(c.Edges, e)
			}
		}
		c.MergeSeams(first)
	}
	c.RecalcBounds()
	a.snapshotMap(folder)
	if err := dst.addParts(src, parts); err != nil {
		a.undoMap(folder)
		return err
	}
	if err := dst.Save(); err != nil {
		a.undoMap(folder)
		return err
	}
	a.rom.SaveCol(folder, c)
	return nil
}

