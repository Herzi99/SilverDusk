package main

// Map building tools for the Maps tab: collision overlay, extending floor
// from a wall edge, free floor rectangles, and undo.

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
)

// buildSnapshot holds the files of one map as they were before an edit.
// A nil entry means the file was unpatched (original ROM data).
type buildSnapshot map[int][]byte

func (a *App) mapFids(folder string) []int {
	var out []int
	for _, ext := range []string{".col", ".nsbmd", ".nbb", ".nsbtx", ".nsbca", ".nsbta", ".nsbma", ".nsbva", ".nsbtp"} {
		if fid, ok := a.rom.ByName["mapdata/flmap/"+folder+"/"+folder+ext]; ok {
			out = append(out, fid)
		}
	}
	return out
}

func (a *App) snapshotMap(folder string) {
	s := buildSnapshot{}
	for _, fid := range a.mapFids(folder) {
		if p, ok := a.rom.patched[fid]; ok {
			s[fid] = p
		} else {
			s[fid] = nil
		}
	}
	if a.buildUndo == nil {
		a.buildUndo = map[string][]buildSnapshot{}
	}
	a.buildUndo[folder] = append(a.buildUndo[folder], s)
}

func (a *App) undoMap(folder string) error {
	st := a.buildUndo[folder]
	if len(st) == 0 {
		return errors.New("nothing to undo on this map")
	}
	s := st[len(st)-1]
	a.buildUndo[folder] = st[:len(st)-1]
	for fid, b := range s {
		if b == nil {
			delete(a.rom.patched, fid)
		} else {
			a.rom.patched[fid] = b
		}
	}
	delete(a.mapViews, folder)
	return nil
}

type colView struct {
	Floors [][7]float64 `json:"floors"` // x0 z0 x1 z1 x2 z2 avgY
	Walls  [][7]float64 `json:"walls"`  // x0 z0 x1 z1 y nx nz (inward)
	Min    Vec          `json:"min"`
	Max    Vec          `json:"max"`
	Undo   int          `json:"undo"`
}

func r2(v float64) float64 { return math.Round(v*100) / 100 }

func (a *App) colView(folder string) (*colView, error) {
	c, err := a.rom.LoadCol(folder)
	if err != nil {
		return nil, err
	}
	v := &colView{Min: c.Min, Max: c.Max, Undo: len(a.buildUndo[folder])}
	for _, t := range c.Tris {
		if math.Abs(t.N.Y) < 0.5 {
			continue
		}
		v.Floors = append(v.Floors, [7]float64{r2(t.V[0].X), r2(t.V[0].Z), r2(t.V[1].X), r2(t.V[1].Z), r2(t.V[2].X), r2(t.V[2].Z), r2((t.V[0].Y + t.V[1].Y + t.V[2].Y) / 3)})
	}
	for _, e := range c.Edges {
		q := e.P.Add(e.D)
		v.Walls = append(v.Walls, [7]float64{r2(e.P.X), r2(e.P.Z), r2(q.X), r2(q.Z), r2(e.P.Y), r2(e.N.X), r2(e.N.Z)})
	}
	return v, nil
}

// floorAt is the collision floor height under (x, z) closest to y (or the
// highest one when y is NaN), and that triangle's attribute.
func floorAt(c *ColFile, x, y, z float64) (float64, uint32, bool) {
	best, bestD, attr, ok := 0.0, math.Inf(1), uint32(0), false
	for _, t := range c.Tris {
		if t.N.Y < 0.5 {
			continue
		}
		h, in := heightOn(t.V, x, z)
		if !in {
			continue
		}
		d := math.Abs(h - y)
		if math.IsNaN(y) {
			d = -h
		}
		if d < bestD {
			best, bestD, attr, ok = h, d, t.Attr, true
		}
	}
	return best, attr, ok
}

func (a *App) extendEdge(folder string, edge int, length float64) error {
	if length <= 0 || length > 64 {
		return errors.New("length must be between 0 and 64")
	}
	c, err := a.rom.LoadCol(folder)
	if err != nil {
		return err
	}
	if edge < 0 || edge >= len(c.Edges) {
		return errors.New("no such wall")
	}
	e := c.Edges[edge]
	m, err := a.rom.LoadMapModel(folder)
	if err != nil {
		return err
	}
	mid := e.P.Add(Vec{e.D.X / 2, e.D.Y / 2, e.D.Z / 2})
	seed := m.FloorTriAt(mid.X+e.N.X*0.4, mid.Y, mid.Z+e.N.Z*0.4)
	if seed < 0 {
		return errors.New("no visible floor next to this wall to take the texture from")
	}
	q, err := c.ExtendFromEdge(edge, length)
	if err != nil {
		return err
	}
	lift := func(v Vec) Vec { return Vec{v.X, v.Y + 0.02, v.Z} }
	if err := m.AddSurface(seed, [][3]Vec{{lift(q[0]), lift(q[1]), lift(q[2])}, {lift(q[0]), lift(q[2]), lift(q[3])}}); err != nil {
		return err
	}
	a.snapshotMap(folder)
	if err := m.Save(); err != nil {
		a.undoMap(folder)
		return err
	}
	a.rom.SaveCol(folder, c)
	return nil
}

// addFloor adds a free rectangle of floor at height y, textured like the
// floor at the seed point, walled on all four sides.
func (a *App) addFloor(folder string, x0, z0, x1, z1, y float64, seed Vec, srcMap string, srcTri int) error {
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	if z0 > z1 {
		z0, z1 = z1, z0
	}
	if x1-x0 < 0.25 || z1-z0 < 0.25 {
		return errors.New("the area is too small")
	}
	c, err := a.rom.LoadCol(folder)
	if err != nil {
		return err
	}
	m, err := a.rom.LoadMapModel(folder)
	if err != nil {
		return err
	}
	st := -1
	var src *MapModel
	if srcMap != "" {
		if src, err = a.rom.LoadMapModel(srcMap); err != nil {
			return err
		}
	} else if st = m.FloorTriAt(seed.X, seed.Y, seed.Z); st < 0 {
		return errors.New("pick a texture by clicking a visible floor first")
	}
	_, attr, okA := floorAt(c, seed.X, seed.Y, seed.Z)
	if !okA {
		_, attr, _ = floorAt(c, (x0+x1)/2, math.NaN(), (z0+z1)/2)
	}
	q := [4]Vec{{x0, y, z0}, {x1, y, z0}, {x1, y, z1}, {x0, y, z1}}
	tris := [][3]Vec{{q[0], q[1], q[2]}, {q[0], q[2], q[3]}}
	lift := func(t [3]Vec) [3]Vec {
		for i := range t {
			t[i].Y += 0.02
		}
		return t
	}
	if src != nil {
		a.snapshotMap(folder)
		if err := m.AddForeignSurface(src, srcTri, [][3]Vec{lift(tris[0]), lift(tris[1])}); err != nil {
			a.undoMap(folder)
			return err
		}
	} else if err := m.AddSurface(st, [][3]Vec{lift(tris[0]), lift(tris[1])}); err != nil {
		return err
	}
	base := len(c.Tris)
	for _, t := range tris {
		if triNormal(t).Y < 0 {
			t[1], t[2] = t[2], t[1]
		}
		c.Tris = append(c.Tris, ColTri{V: t, N: triNormal(t), Attr: attr})
	}
	set := map[int]bool{base: true, base + 1: true}
	first := len(c.Edges)
	c.Edges = append(c.Edges, c.OpenEdges(set)...)
	c.MergeSeams(first)
	c.RecalcBounds()
	if src == nil {
		a.snapshotMap(folder)
	}
	if err := m.Save(); err != nil {
		a.undoMap(folder)
		return err
	}
	a.rom.SaveCol(folder, c)
	return nil
}

func (a *App) routesBuild(mux *http.ServeMux) {
	need := func(w http.ResponseWriter) bool {
		if a.rom == nil {
			fail(w, errors.New("open a ROM first"))
			return false
		}
		return true
	}
	mux.HandleFunc("/api/map/col", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if !need(w) {
			return
		}
		v, err := a.colView(r.URL.Query().Get("folder"))
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, v)
	})
	mux.HandleFunc("/api/map/piece", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if !need(w) {
			return
		}
		q := r.URL.Query()
		var s pieceSel
		fmt.Sscan(q.Get("x0"), &s.X0)
		fmt.Sscan(q.Get("z0"), &s.Z0)
		fmt.Sscan(q.Get("x1"), &s.X1)
		fmt.Sscan(q.Get("z1"), &s.Z1)
		info, err := a.pieceInfo(q.Get("folder"), s)
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, info)
	})
	mux.HandleFunc("/api/map/objminy", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if !need(w) {
			return
		}
		writeJSON(w, map[string]float64{"minY": a.objectMinY(r.URL.Query().Get("folder"), r.URL.Query().Get("name"))})
	})
	mux.HandleFunc("/api/map/importobj", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Folder string `json:"folder"`
			Name   string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			fail(w, err)
			return
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if !need(w) {
			return
		}
		res, err := a.importObject(req.Folder, req.Name)
		if err != nil {
			fail(w, err)
			return
		}
		a.extraDirty = true
		writeJSON(w, res)
	})
	mux.HandleFunc("/api/map/budget", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if !need(w) {
			return
		}
		writeJSON(w, a.budgetFor(r.URL.Query().Get("folder")))
	})
	mux.HandleFunc("/api/textures", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if !need(w) {
			return
		}
		writeJSON(w, a.textureIndex())
	})
	mux.HandleFunc("/api/textures/png", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if !need(w) {
			return
		}
		q := r.URL.Query()
		key := q.Get("map") + "/" + q.Get("tex")
		if a.texPNG == nil {
			a.texPNG = map[string][]byte{}
		}
		b, ok := a.texPNG[key]
		if !ok {
			var err error
			if b, err = a.texturePNGOf(q.Get("map"), q.Get("tex")); err != nil {
				fail(w, err)
				return
			}
			a.texPNG[key] = b
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "max-age=86400")
		w.Write(b)
	})
	mux.HandleFunc("/api/map/seed", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if !need(w) {
			return
		}
		q := r.URL.Query()
		folder := q.Get("folder")
		var x, z float64
		fmt.Sscan(q.Get("x"), &x)
		fmt.Sscan(q.Get("z"), &z)
		c, err := a.rom.LoadCol(folder)
		if err != nil {
			fail(w, err)
			return
		}
		y, _, ok := floorAt(c, x, math.NaN(), z)
		if !ok {
			// no walkable floor right here: take the nearest one
			bd := math.Inf(1)
			for _, t := range c.Tris {
				if t.N.Y < 0.5 {
					continue
				}
				for _, v := range t.V {
					if d := math.Hypot(v.X-x, v.Z-z); d < bd {
						bd, y = d, v.Y
					}
				}
			}
			ok = !math.IsInf(bd, 1)
		}
		m, err := a.rom.LoadMapModel(folder)
		if err != nil {
			fail(w, err)
			return
		}
		probeY := y
		if math.IsNaN(probeY) {
			probeY = 0
		}
		t := m.FloorTriAt(x, probeY, z)
		if t < 0 {
			fail(w, errors.New("no floor here"))
			return
		}
		tv := triWorld(m.Tris[t])
		h, _ := heightOn(tv, x, z)
		if !ok {
			y = h
		}
		if math.IsNaN(y) {
			y = h
		}
		writeJSON(w, map[string]interface{}{"x": r2(x), "y": r2(h), "z": r2(z), "floorY": r2(y), "texture": m.Tris[t].mat.texName})
	})
	post := func(path string, do func(req map[string]float64, folder, src string) error) {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Folder string             `json:"folder"`
				Args   map[string]float64 `json:"args"`
				Src    string             `json:"src"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				fail(w, err)
				return
			}
			a.mu.Lock()
			defer a.mu.Unlock()
			if !need(w) {
				return
			}
			if err := do(req.Args, req.Folder, req.Src); err != nil {
				fail(w, err)
				return
			}
			delete(a.mapViews, req.Folder)
			a.extraDirty = true
			v, err := a.colView(req.Folder)
			if err != nil {
				fail(w, err)
				return
			}
			writeJSON(w, v)
		})
	}
	post("/api/map/extend", func(p map[string]float64, f, _ string) error {
		return a.extendEdge(f, int(p["edge"]), p["length"])
	})
	post("/api/map/floor", func(p map[string]float64, f, src string) error {
		return a.addFloor(f, p["x0"], p["z0"], p["x1"], p["z1"], p["y"], Vec{p["sx"], p["sy"], p["sz"]}, src, int(p["tri"]))
	})
	post("/api/map/wall", func(p map[string]float64, f, src string) error {
		var pts [][2]float64
		for i := 0; i < int(p["n"]) && i < 64; i++ {
			pts = append(pts, [2]float64{p[fmt.Sprintf("x%d", i)], p[fmt.Sprintf("z%d", i)]})
		}
		return a.addWall(f, pts, p["y"], p["h"], src, int(p["tri"]))
	})
	post("/api/map/ramp", func(p map[string]float64, f, src string) error {
		return a.addRamp(f, p["x0"], p["z0"], p["x1"], p["z1"], p["y0"], p["y1"], int(p["axis"]), p["stairs"] == 1, src, int(p["tri"]))
	})
	post("/api/map/paste", func(p map[string]float64, f, src string) error {
		return a.pastePiece(f, src, pieceSel{p["x0"], p["z0"], p["x1"], p["z1"]}, p["x"], p["y"], p["z"], int(p["rot"]), p["walls"] == 1)
	})
	post("/api/map/undo", func(p map[string]float64, f, _ string) error {
		return a.undoMap(f)
	})
}

// addWall builds a wall along the points (x,z pairs) standing at height y,
// h high, with the texture of triangle srcTri of map srcMap.
func (a *App) addWall(folder string, pts [][2]float64, y, h float64, srcMap string, srcTri int) error {
	if len(pts) < 2 {
		return errors.New("click at least two points")
	}
	if h <= 0 || h > 32 {
		return errors.New("the wall height must be between 0 and 32")
	}
	if srcMap == "" {
		return errors.New("pick a wall texture from the palette first")
	}
	c, err := a.rom.LoadCol(folder)
	if err != nil {
		return err
	}
	m, err := a.rom.LoadMapModel(folder)
	if err != nil {
		return err
	}
	src, err := a.rom.LoadMapModel(srcMap)
	if err != nil {
		return err
	}
	var tris [][3]Vec
	for i := 0; i+1 < len(pts); i++ {
		p, q := Vec{pts[i][0], y, pts[i][1]}, Vec{pts[i+1][0], y, pts[i+1][1]}
		if q.Sub(p).Len() < 0.05 {
			continue
		}
		p2, q2 := Vec{p.X, y + h, p.Z}, Vec{q.X, y + h, q.Z}
		tris = append(tris, [3]Vec{p, q, q2}, [3]Vec{p, q2, p2})
		c.AddWall(p, q, h)
	}
	if len(tris) == 0 {
		return errors.New("the wall is too short")
	}
	a.snapshotMap(folder)
	if err := m.addForeign(src, srcTri, tris, true); err != nil {
		a.undoMap(folder)
		return err
	}
	if err := m.Save(); err != nil {
		a.undoMap(folder)
		return err
	}
	a.rom.SaveCol(folder, c)
	return nil
}

// addRamp builds a ramp (or stairs that walk like a ramp) over a rectangle.
func (a *App) addRamp(folder string, x0, z0, x1, z1, y0, y1 float64, axis int, stairs bool, srcMap string, srcTri int) error {
	if math.Abs(x1-x0) < 0.25 || math.Abs(z1-z0) < 0.25 {
		return errors.New("the area is too small")
	}
	if srcMap == "" {
		return errors.New("pick a texture from the palette first")
	}
	c, err := a.rom.LoadCol(folder)
	if err != nil {
		return err
	}
	m, err := a.rom.LoadMapModel(folder)
	if err != nil {
		return err
	}
	src, err := a.rom.LoadMapModel(srcMap)
	if err != nil {
		return err
	}
	q := c.AddRamp(x0, z0, x1, z1, y0, y1, axis)
	lift := func(v Vec) Vec { return Vec{v.X, v.Y + 0.02, v.Z} }
	a.snapshotMap(folder)
	if !stairs {
		if err := m.addForeign(src, srcTri, [][3]Vec{{lift(q[0]), lift(q[1]), lift(q[2])}, {lift(q[0]), lift(q[2]), lift(q[3])}}, false); err != nil {
			a.undoMap(folder)
			return err
		}
	} else {
		if x0 > x1 {
			x0, x1 = x1, x0
		}
		if z0 > z1 {
			z0, z1 = z1, z0
		}
		n := int(math.Ceil(math.Abs(y1-y0) / 0.3))
		if n < 1 {
			n = 1
		}
		if n > 24 {
			n = 24
		}
		var treads, risers [][3]Vec
		// step i spans fraction [i/n, (i+1)/n] along the axis from the low end
		span := func(f0, f1 float64) (ax0, az0, ax1, az1 float64) {
			switch axis {
			case 0:
				return x0 + (x1-x0)*f0, z0, x0 + (x1-x0)*f1, z1
			case 1:
				return x1 - (x1-x0)*f1, z0, x1 - (x1-x0)*f0, z1
			case 2:
				return x0, z0 + (z1-z0)*f0, x1, z0 + (z1-z0)*f1
			default:
				return x0, z1 - (z1-z0)*f1, x1, z1 - (z1-z0)*f0
			}
		}
		prev := y0
		for i := 0; i < n; i++ {
			f0, f1 := float64(i)/float64(n), float64(i+1)/float64(n)
			yy := y0 + (y1-y0)*f1
			ax0, az0, ax1, az1 := span(f0, f1)
			a1, b1, c1, d1 := Vec{ax0, yy + 0.02, az0}, Vec{ax1, yy + 0.02, az0}, Vec{ax1, yy + 0.02, az1}, Vec{ax0, yy + 0.02, az1}
			treads = append(treads, [3]Vec{a1, b1, c1}, [3]Vec{a1, c1, d1})
			// riser at the low edge of this step
			var p, r Vec
			switch axis {
			case 0:
				p, r = Vec{ax0, 0, az0}, Vec{ax0, 0, az1}
			case 1:
				p, r = Vec{ax1, 0, az0}, Vec{ax1, 0, az1}
			case 2:
				p, r = Vec{ax0, 0, az0}, Vec{ax1, 0, az0}
			default:
				p, r = Vec{ax0, 0, az1}, Vec{ax1, 0, az1}
			}
			lo, hi := math.Min(prev, yy), math.Max(prev, yy)
			if hi-lo > 0.01 {
				risers = append(risers, [3]Vec{{p.X, lo, p.Z}, {r.X, lo, r.Z}, {r.X, hi + 0.02, r.Z}}, [3]Vec{{p.X, lo, p.Z}, {r.X, hi + 0.02, r.Z}, {p.X, hi + 0.02, p.Z}})
			}
			prev = yy
		}
		if err := m.addForeign(src, srcTri, treads, false); err != nil {
			a.undoMap(folder)
			return err
		}
		if len(risers) > 0 {
			if err := m.addForeign(src, srcTri, risers, true); err != nil {
				a.undoMap(folder)
				return err
			}
		}
	}
	if err := m.Save(); err != nil {
		a.undoMap(folder)
		return err
	}
	a.rom.SaveCol(folder, c)
	return nil
}

type budget struct {
	Tris     int    `json:"tris"`
	TexBytes int    `json:"texBytes"`
	MaxTris  int    `json:"maxTris"`
	MaxTex   int    `json:"maxTex"`
	MaxTrisM string `json:"maxTrisMap"`
	MaxTexM  string `json:"maxTexMap"`
}

func (a *App) mapUsage(folder string) (tris, tex int) {
	if m, err := a.rom.LoadMapModel(folder); err == nil {
		tris = len(m.Tris)
		if _, _, _, _, t, err := m.texFile(); err == nil {
			tb, pb := t.usage()
			tex = tb + pb
		}
	}
	return
}

// budgetFor compares a map with the largest original maps of the game.
func (a *App) budgetFor(folder string) budget {
	if a.maxBudget == nil {
		b := &budget{}
		for _, f := range a.mapFolders() {
			if fid, ok := a.rom.ByName[a.rom.mapModelPath(f)]; ok {
				if _, patched := a.rom.patched[fid]; patched {
					continue // only original maps count as reference
				}
			}
			t, x := a.mapUsage(f)
			if t > b.MaxTris {
				b.MaxTris, b.MaxTrisM = t, f
			}
			if x > b.MaxTex {
				b.MaxTex, b.MaxTexM = x, f
			}
		}
		a.maxBudget = b
	}
	b := *a.maxBudget
	b.Tris, b.TexBytes = a.mapUsage(folder)
	return b
}
