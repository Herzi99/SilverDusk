package main

// Empty animation files (.nsbca, .nsbta, .nsbma, .nsbva) for maps that have
// none, made from another map's file with all entries removed, so objects
// with animations can be brought in (see RelocateDir).

import "errors"

func (r *ROM) emptyAnimFile(fromMap, ext string) ([]byte, error) {
	_, d, _, ok := r.loadPlain("mapdata/flmap/" + fromMap + "/" + fromMap + ext)
	if !ok {
		return nil, errors.New("no " + ext + " in " + fromMap)
	}
	f, err := parseNFile(d)
	if err != nil || len(f.Blocks) == 0 {
		return nil, errors.New("cannot read " + ext)
	}
	b, err := parseNBlock(f.Blocks[0], 0)
	if err != nil {
		return nil, err
	}
	b.Dict.Names = nil
	b.Dict.Data = nil
	b.Items = nil
	b.Of = nil
	f.Blocks[0] = b.build()
	return lz40Encode(f.build()), nil
}

// Map file tables: ovl0 holds, per file type, a table of file IDs (minus
// 366) indexed by map number; the field loader reads a map's files through
// them, not by name. A missing animation file is 0.

// mapNumber finds a map folder's number through its .col table entry.
func (r *ROM) mapNumber(ov0 []byte, folder string) int {
	fid, ok := r.ByName["mapdata/flmap/"+folder+"/"+folder+".col"]
	if !ok {
		return -1
	}
	base := ML.MapTabs[".col"]
	for i := 0; i < 445; i++ {
		if int(int32(le.Uint32(ov0[base+4*i:])))+mapFileFidBase == fid {
			return i
		}
	}
	return -1
}

// giveAnimFiles adds the animation files a map lacks (as new files, entered
// in ovl0's tables and reachable under the usual names for the editors).
func (r *ROM) giveAnimFiles(folder, fromMap string) error {
	ov0, err := r.overlay(0)
	if err != nil {
		return err
	}
	mi := r.mapNumber(ov0, folder)
	if mi < 0 {
		return errors.New("map number of " + folder + " not found")
	}
	var extra []addFile
	var exts []string
	for _, ext := range []string{".nsbca", ".nsbta", ".nsbma", ".nsbva"} {
		if _, ok := r.ByName["mapdata/flmap/"+folder+"/"+folder+ext]; ok {
			continue
		}
		d, err := r.emptyAnimFile(fromMap, ext)
		if err != nil {
			return err
		}
		extra = append(extra, addFile{Name: folder + ext, Data: d})
		exts = append(exts, ext)
	}
	if len(extra) == 0 {
		return nil
	}
	ids := r.AddDir("dl_"+folder, extra)
	for i, ext := range exts {
		r.ByName["mapdata/flmap/"+folder+"/"+folder+ext] = ids[i]
		le.PutUint32(ov0[ML.MapTabs[ext]+4*mi:], uint32(ids[i]-mapFileFidBase))
	}
	r.SetFile(r.OvlFid[0], lz40Encode(ov0))
	return nil
}
