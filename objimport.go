package main

// Bringing object types (doors, flags, gates, tables, decorations …) from
// another map: the object's model, its textures and its animations are
// copied; its behaviour and collision come from the global
// mapdata/mdlr/release/<name>.mdlr, found by name.

import (
	"errors"
	"fmt"
	"strings"
)

var animExts = []string{".nsbca", ".nsbta", ".nsbma", ".nsbva", ".nsbtp"}

func (r *ROM) loadPlain(path string) (fid int, data []byte, comp bool, ok bool) {
	fid, ok = r.ByName[path]
	if !ok {
		return
	}
	data = r.File(fid)
	if len(data) > 0 && data[0] == 0x40 {
		if d, err := lz40Decode(data); err == nil {
			return fid, d, true, true
		}
	}
	return fid, append([]byte(nil), data...), false, true
}

func (r *ROM) storePlain(fid int, data []byte, comp bool) {
	if comp {
		r.SetFile(fid, lz40Encode(data))
	} else {
		r.SetFile(fid, data)
	}
}

// objectSource finds a map whose model file contains a model with this name.
func (a *App) objectSource(name string) (string, error) {
	if a.objSrc == nil {
		a.objSrc = map[string]string{}
		for _, f := range a.mapFolders() {
			_, d, _, ok := a.rom.loadPlain(a.rom.mapModelPath(f))
			if !ok {
				continue
			}
			nf, err := parseNFile(d)
			if err != nil || len(nf.Blocks) == 0 {
				continue
			}
			nb, err := parseNBlock(nf.Blocks[0], 0)
			if err != nil {
				continue
			}
			for i, n := range nb.Dict.Names {
				if i == 0 {
					continue // model 0 is the map itself
				}
				if _, seen := a.objSrc[n]; !seen {
					a.objSrc[n] = f
				}
			}
		}
	}
	if f, ok := a.objSrc[name]; ok {
		return f, nil
	}
	return "", fmt.Errorf("no map has a model called %q", name)
}

type importResult struct {
	MinY     float64  `json:"minY"` // lowest point of the model above its origin
	From     string   `json:"from"`
	Model    bool     `json:"model"`
	Textures int      `json:"textures"`
	Anims    []string `json:"anims"`
	Missing  []string `json:"missing"`
}

// importObject copies object model name into folder.
func (a *App) importObject(folder, name string) (*importResult, error) {
	srcMap, err := a.objectSource(name)
	if err != nil {
		return nil, err
	}
	res := &importResult{From: srcMap}
	// model file of the target
	dfid, dd, dcomp, ok := a.rom.loadPlain(a.rom.mapModelPath(folder))
	if !ok {
		return nil, errors.New("this map has no model")
	}
	df, err := parseNFile(dd)
	if err != nil {
		return nil, err
	}
	dmdl, err := parseNBlock(df.Blocks[0], 0)
	if err != nil {
		return nil, err
	}
	if dmdl.item(name) == nil {
		_, sd, _, _ := a.rom.loadPlain(a.rom.mapModelPath(srcMap))
		sf, err := parseNFile(sd)
		if err != nil {
			return nil, err
		}
		smdl, err := parseNBlock(sf.Blocks[0], 0)
		if err != nil {
			return nil, err
		}
		blob := append([]byte(nil), smdl.item(name)...)
		if len(blob) < 0x40 {
			return nil, errors.New("model not found")
		}
		blob = blob[:min(len(blob), int(le.Uint32(blob)))]
		// textures used by the model
		dm, err := a.rom.LoadMapModel(folder)
		if err != nil {
			return nil, err
		}
		sm, err := a.rom.LoadMapModel(srcMap)
		if err != nil {
			return nil, err
		}
		tfid, tfile, tcomp, tat, dt, err := dm.texFile()
		if err != nil {
			return nil, err
		}
		_, _, _, _, st, err := sm.texFile()
		if err != nil {
			return nil, err
		}
		matB := int(le.Uint32(blob[8:]))
		shpB := int(le.Uint32(blob[12:]))
		mb, err := parseMatBlock(blob, matB)
		if err != nil {
			return nil, err
		}
		texOf, palOf := map[int]string{}, map[int]string{}
		for _, b := range mb.TexBinds {
			for _, id := range b.IDs {
				texOf[int(id)] = b.Name
			}
		}
		for _, b := range mb.PalBinds {
			for _, id := range b.IDs {
				palOf[int(id)] = b.Name
			}
		}
		renameT, renameP := map[string]string{}, map[string]string{}
		for id := range mb.Records {
			tn, pn := texOf[id], palOf[id]
			if tn == "" {
				continue
			}
			if _, done := renameT[tn]; done {
				continue
			}
			nt, np, err := dt.importTexture(st, tn, pn)
			if err != nil {
				return nil, fmt.Errorf("texture %s: %w", tn, err)
			}
			renameT[tn] = nt
			if pn != "" {
				renameP[pn] = np
			}
			res.Textures++
		}
		for i := range mb.TexBinds {
			if n, ok := renameT[mb.TexBinds[i].Name]; ok {
				mb.TexBinds[i].Name = n
			}
		}
		for i := range mb.PalBinds {
			if n, ok := renameP[mb.PalBinds[i].Name]; ok {
				mb.PalBinds[i].Name = n
			}
		}
		nm := mb.build()
		if len(nm) != shpB-matB {
			return nil, errors.New("unexpected material block size")
		}
		copy(blob[matB:], nm)
		a.snapshotMap(folder)
		dmdl.add(name, blob)
		df.Blocks[0] = dmdl.build()
		a.rom.storePlain(dfid, df.build(), dcomp)
		nt := dt.build()
		nf := append(append([]byte(nil), tfile[:tat]...), nt...)
		le.PutUint32(nf[8:], uint32(len(nf)))
		a.rom.storePlain(tfid, nf, tcomp)
		res.Model = true
	} else {
		a.snapshotMap(folder)
	}
	// animations under the object's name
	for _, ext := range animExts {
		_, sd, _, ok := a.rom.loadPlain("mapdata/flmap/" + srcMap + "/" + srcMap + ext)
		if !ok || len(sd) < 16 || sd[0] < 'A' {
			continue
		}
		sf, err := parseNFile(sd)
		if err != nil || len(sf.Blocks) == 0 {
			continue
		}
		sb, err := parseNBlock(sf.Blocks[0], 0)
		if err != nil || sb.item(name) == nil {
			continue
		}
		kind := strings.TrimPrefix(ext, ".nsb")
		fid, dd, comp, ok := a.rom.loadPlain("mapdata/flmap/" + folder + "/" + folder + ext)
		if !ok || len(dd) < 16 || dd[0] < 'A' {
			res.Missing = append(res.Missing, kind)
			continue
		}
		f, err := parseNFile(dd)
		if err != nil || len(f.Blocks) == 0 {
			res.Missing = append(res.Missing, kind)
			continue
		}
		b, err := parseNBlock(f.Blocks[0], 0)
		if err != nil || b.Magic != sb.Magic {
			res.Missing = append(res.Missing, kind)
			continue
		}
		if b.item(name) == nil {
			b.add(name, append([]byte(nil), sb.item(name)...))
			f.Blocks[0] = b.build()
			a.rom.storePlain(fid, f.build(), comp)
		}
		res.Anims = append(res.Anims, kind)
	}
	delete(a.mapViews, folder)
	res.MinY = a.objectMinY(folder, name)
	return res, nil
}

// objectMinY is how far the object's model reaches below its origin
// (negative) or starts above it, so it can be stood on the floor.
func (a *App) objectMinY(folder, name string) float64 {
	_, d, _, ok := a.rom.loadPlain(a.rom.mapModelPath(folder))
	if !ok {
		return 0
	}
	nf, err := parseNFile(d)
	if err != nil {
		return 0
	}
	nb, err := parseNBlock(nf.Blocks[0], 0)
	if err != nil {
		return 0
	}
	blob := nb.item(name)
	if blob == nil {
		return 0
	}
	one := &nblock{Magic: "MDL0", Dict: &NDict{Unit: 4, Names: []string{name}, Data: [][]byte{make([]byte, 4)}}, Items: [][]byte{blob}, Of: []int{0}}
	file := &nfile{Head: append([]byte(nil), d[:20]...), Blocks: [][]byte{one.build()}}
	le.PutUint16(file.Head[14:], 1)
	tris, err := buildModelEx(file.build())
	if err != nil || len(tris) == 0 {
		return 0
	}
	mn := tris[0].v[0].y
	for _, t := range tris {
		for _, v := range t.v {
			if v.y < mn {
				mn = v.y
			}
		}
	}
	return r2(mn)
}

// kindGap builds the 9 bytes that follow an object type's records in the
// .inst file: u32 model index (position in the model file minus one, model
// 0 being the map), then the item index of the object in the map's
// .nsbca, .nsbma, .nsbta, .nsbtp and .nsbva (0xFF: none).
func (a *App) kindGap(folder, name string) ([]byte, error) {
	idx := func(ext string) int {
		_, d, _, ok := a.rom.loadPlain("mapdata/flmap/" + folder + "/" + folder + ext)
		if !ok || len(d) < 16 || d[0] < 'A' {
			return -1
		}
		f, err := parseNFile(d)
		if err != nil || len(f.Blocks) == 0 {
			return -1
		}
		b, err := parseNBlock(f.Blocks[0], 0)
		if err != nil {
			return -1
		}
		for i, n := range b.Dict.Names {
			if n == name {
				return i
			}
		}
		return -1
	}
	mi := idx(".nsbmd")
	if mi < 1 {
		return nil, fmt.Errorf("the model of %q is not in this map; add the type through “Bring in an object type” so it is copied", name)
	}
	g := make([]byte, 9)
	le.PutUint32(g, uint32(mi-1))
	for k, ext := range []string{".nsbca", ".nsbma", ".nsbta", ".nsbtp", ".nsbva"} {
		v := idx(ext)
		if v < 0 || v > 254 {
			g[4+k] = 0xFF
		} else {
			g[4+k] = byte(v)
		}
	}
	return g, nil
}
