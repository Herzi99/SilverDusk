package main

// Adding new files to the NitroFS without shifting existing file IDs:
// new files go into a new top-level directory whose first file ID is the
// current end of the FAT. FNT and FAT are rebuilt and appended to the ROM.

import (
	"sort"
	"strings"
)

type addFile struct {
	Name string
	Data []byte
	From int // >0: content is that (older) file's, read at build time
}

type fntDir struct {
	name    string
	parent  int // dir index
	first   int
	entries []fntEnt
}
type fntEnt struct {
	name  string
	isDir bool
	dir   int // dir index if isDir
}

// AddDir registers new files under a new root directory and returns their file IDs.
func (r *ROM) AddDir(dir string, files []addFile) []int {
	if r.added == nil {
		r.addedDirs = map[string]int{}
	}
	ids := make([]int, len(files))
	base := r.NumFiles + len(r.added)
	for i, f := range files {
		ids[i] = base + i
		r.added = append(r.added, f)
		r.Names[ids[i]] = dir + "/" + f.Name
		r.ByName[dir+"/"+f.Name] = ids[i]
	}
	r.addedDirOrder = append(r.addedDirOrder, addedDir{dir, base, len(files)})
	return ids
}

type addedDir struct {
	name  string
	first int
	n     int
}

func (r *ROM) parseFNT() []fntDir {
	d := r.Data
	fntOff := le.Uint32(d[0x40:])
	nd := int(le.Uint16(d[fntOff+6:]))
	dirs := make([]fntDir, nd)
	for i := 0; i < nd; i++ {
		ent := fntOff + uint32(i)*8
		sub := fntOff + le.Uint32(d[ent:])
		dirs[i].first = int(le.Uint16(d[ent+4:]))
		if i > 0 {
			dirs[i].parent = int(le.Uint16(d[ent+6:]) & 0xFFF)
		}
		p := sub
		for {
			l := d[p]
			p++
			if l == 0 {
				break
			}
			nl := int(l & 0x7F)
			name := string(d[p : p+uint32(nl)])
			p += uint32(nl)
			if l&0x80 != 0 {
				id := int(le.Uint16(d[p:]) & 0xFFF)
				p += 2
				dirs[i].entries = append(dirs[i].entries, fntEnt{name, true, id})
			} else {
				dirs[i].entries = append(dirs[i].entries, fntEnt{name: name})
			}
		}
	}
	return dirs
}

func buildFNT(dirs []fntDir) []byte {
	nd := len(dirs)
	subs := make([][]byte, nd)
	for i, dd := range dirs {
		var b []byte
		for _, e := range dd.entries {
			if e.isDir {
				b = append(b, byte(len(e.name))|0x80)
				b = append(b, e.name...)
				b = append(b, byte(e.dir), byte(0xF0|(e.dir>>8)))
			} else {
				b = append(b, byte(len(e.name)))
				b = append(b, e.name...)
			}
		}
		subs[i] = append(b, 0)
	}
	out := make([]byte, nd*8)
	for i, dd := range dirs {
		le.PutUint32(out[i*8:], uint32(len(out)))
		le.PutUint16(out[i*8+4:], uint16(dd.first))
		if i == 0 {
			le.PutUint16(out[6:], uint16(nd))
		} else {
			le.PutUint16(out[i*8+6:], uint16(0xF000|dd.parent))
		}
		out = append(out, subs[i]...)
	}
	return out
}

// buildAdded is called from Build(): appends new data, FNT and FAT.
func (r *ROM) buildAdded(out []byte, used uint32) ([]byte, uint32) {
	if len(r.added) == 0 && r.fntDirs == nil {
		return out, used
	}
	app := func(b []byte) uint32 {
		ns := (used + 0x1FF) &^ 0x1FF
		ne := ns + uint32(len(b))
		if int(ne) > len(out) {
			g := make([]byte, int(ne)-len(out))
			for i := range g {
				g[i] = 0xFF
			}
			out = append(out, g...)
		}
		copy(out[ns:], b)
		used = ne
		return ns
	}
	fatOff := le.Uint32(out[0x48:])
	fatLen := le.Uint32(out[0x4C:])
	fat := append([]byte(nil), out[fatOff:fatOff+fatLen]...)
	for i := range r.added {
		data := r.File(r.NumFiles + i)
		s := app(data)
		var e [8]byte
		le.PutUint32(e[:], s)
		le.PutUint32(e[4:], s+uint32(len(data)))
		fat = append(fat, e[:]...)
	}
	dirs := r.parseFNT()
	if r.fntDirs != nil { // the directories as an export gives them (export.go)
		dirs = r.fntDirs
	}
	for _, ad := range r.addedDirOrder {
		idx := len(dirs)
		nd := fntDir{name: ad.name, parent: 0, first: ad.first}
		for i := 0; i < ad.n; i++ {
			nd.entries = append(nd.entries, fntEnt{name: r.added[ad.first-r.NumFiles+i].Name})
		}
		dirs = append(dirs, nd)
		dirs[0].entries = append(dirs[0].entries, fntEnt{ad.name, true, 0xF000 | idx})
	}
	for _, rd := range r.relocDirs {
		di := dirIndex(dirs, rd.path)
		if di < 0 {
			continue
		}
		dirs[di].first = rd.first
		var ents []fntEnt
		for _, e := range dirs[di].entries {
			if e.isDir {
				ents = append(ents, e)
			}
		}
		for i := 0; i < rd.n; i++ {
			ents = append(ents, fntEnt{name: r.added[rd.first-r.NumFiles+i].Name})
		}
		dirs[di].entries = ents
	}
	for i := range dirs[0].entries {
		e := &dirs[0].entries[i]
		if e.isDir {
			e.dir &= 0xFFF
		}
	}
	_ = sort.Ints
	fnt := buildFNT(dirs)
	fo := app(fnt)
	le.PutUint32(out[0x40:], fo)
	le.PutUint32(out[0x44:], uint32(len(fnt)))
	ft := app(fat)
	le.PutUint32(out[0x48:], ft)
	le.PutUint32(out[0x4C:], uint32(len(fat)))
	return out, used
}

type relocDir struct {
	path  string
	first int
	n     int
}

// dirIndex finds a directory by its path ("a/b/c").
func dirIndex(dirs []fntDir, path string) int {
	cur := 0
	for _, part := range strings.Split(path, "/") {
		found := -1
		for _, e := range dirs[cur].entries {
			if e.isDir && e.name == part {
				found = e.dir & 0xFFF
			}
		}
		if found < 0 {
			return -1
		}
		cur = found
	}
	return cur
}

// RelocateDir gives directory path new, consecutive file IDs at the end of
// the FAT, so new files can join it without shifting any existing ID. The
// old files keep their IDs and contents (edits through ByName still reach
// them and are copied to the new IDs at build time); new files are listed
// in extra.
func (r *ROM) RelocateDir(path string, extra []addFile) map[string]int {
	if r.addedDirs == nil {
		r.addedDirs = map[string]int{}
	}
	type ent struct {
		name string
		from int
		data []byte
	}
	var all []ent
	for _, n := range r.FilesUnder(path + "/") {
		rest := strings.TrimPrefix(n, path+"/")
		if strings.Contains(rest, "/") {
			continue
		}
		all = append(all, ent{rest, r.ByName[n], nil})
	}
	for _, f := range extra {
		all = append(all, ent{f.Name, 0, f.Data})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].name < all[j].name })
	base := r.NumFiles + len(r.added)
	ids := map[string]int{}
	for i, e := range all {
		id := base + i
		r.added = append(r.added, addFile{Name: e.name, Data: e.data, From: e.from})
		if e.from == 0 {
			r.Names[id] = path + "/" + e.name
			r.ByName[path+"/"+e.name] = id
		}
		ids[e.name] = id
	}
	r.relocDirs = append(r.relocDirs, relocDir{path, base, len(all)})
	return ids
}
