package main

// The notes of a file package's conflicts.json (export.go): for every file
// of the game the package replaces, a short line on what Silver Dusk changed
// in it, so that another tool sees where both touch the same file. The kind
// of change follows from the file (its folder and ending, or the areas whose
// code an overlay is), the details from comparing it with the base ROM.

import (
	"bytes"
	"fmt"
	"sort"
	"strings"
)

type exportNotes struct {
	base, built *ROM
	ovlAreas    map[int][]int // overlay -> areas whose field code it is (base ROM's area table)
	folderOf    func(area int) string
	baseA9      []byte
	builtA9     []byte
	areaTab     int
}

func newExportNotes(b, n *ROM) *exportNotes {
	e := &exportNotes{base: b, built: n, ovlAreas: map[int][]int{}, folderOf: func(int) string { return "" }}
	l, err := detectMapLayout(b)
	if err != nil {
		return e
	}
	a9, _, err := b.arm9Dec()
	if err != nil {
		return e
	}
	e.baseA9, e.areaTab = a9, l.AreaTab
	if na, _, err := n.arm9Dec(); err == nil {
		e.builtA9 = na
	}
	ov0, _ := b.overlay(0)
	for area := 0; area < areaRows; area++ {
		p := l.AreaTab + 12*area
		if p+12 > len(a9) {
			break
		}
		ovl := int(le.Uint32(a9[p:]))
		e.ovlAreas[ovl] = append(e.ovlAreas[ovl], area)
	}
	e.folderOf = func(area int) string {
		p := l.AreaTab + 12*area
		if area < 0 || area >= areaRows || p+12 > len(a9) || ov0 == nil {
			return ""
		}
		mp := int(le.Uint16(a9[p+6:]))
		q := l.MapTabs[".col"] + 4*mp
		if mp >= mapCount || q+4 > len(ov0) {
			return ""
		}
		fid := int(int32(le.Uint32(ov0[q:]))) + mapFileFidBase
		n := strings.TrimPrefix(b.Names[fid], "mapdata/flmap/")
		if i := strings.Index(n, "/"); i > 0 {
			return n[:i]
		}
		return ""
	}
	return e
}

// the map file endings and what they hold
var exportMapParts = map[string]string{
	".col": "collision", ".inst": "objects placed in the map", ".nbb": "map blocks",
	".nsbmd": "3D model", ".nsbtx": "textures", ".nsbca": "joint animations", ".nsbta": "texture animations",
	".nsbma": "material animations", ".nsbtp": "texture pattern animations", ".nsbva": "visibility animations",
}

// reusedFolder: map folders of unused test areas that Silver Dusk builds its
// places into (town slots, and the quarry in sudo_test).
func reusedFolder(f string) bool {
	if f == "sudo_test" {
		return true
	}
	for _, s := range townSlots {
		if s.Folder == f {
			return true
		}
	}
	return false
}

func (e *exportNotes) areasText(ovl int) string {
	as := e.ovlAreas[ovl]
	if len(as) == 0 {
		return ""
	}
	var parts []string
	for i, a := range as {
		if i == 4 {
			parts = append(parts, fmt.Sprintf("and %d more", len(as)-4))
			break
		}
		if f := e.folderOf(a); f != "" {
			parts = append(parts, fmt.Sprintf("%d (%s)", a, f))
		} else {
			parts = append(parts, fmt.Sprint(a))
		}
	}
	return strings.Join(parts, ", ")
}

func (e *exportNotes) file(f ExportFile) ExportConflict {
	c := ExportConflict{Path: f.Path, Fid: f.Fid}
	switch {
	case f.Overlay != nil:
		id := f.Overlay.ID
		c.Kind = "overlay"
		if c.Path == "" {
			c.Path = fmt.Sprintf("overlay %d", id)
		}
		switch {
		case id == 0:
			c.Note = "overlay 0, the field program: its tables of which files each map number loads, the entrance and encounter lists"
		case id == 3:
			c.Note = "overlay 3, the world map: its places, where they lead and the entrance table"
		case e.areasText(id) != "":
			slot := false
			for _, s := range townSlots {
				if s.Ovl == id {
					slot = true
				}
			}
			for _, a := range e.ovlAreas[id] {
				slot = slot || reusedFolder(e.folderOf(a))
			}
			if slot {
				c.Note = fmt.Sprintf("overlay %d: the code and event script of the unused test area %s, which Silver Dusk replaces with a built place", id, e.areasText(id))
			} else {
				c.Note = fmt.Sprintf("overlay %d: code and event script of area %s (doors, events, people, story flags)", id, e.areasText(id))
			}
		default:
			c.Note = fmt.Sprintf("overlay %d: its code", id)
		}
	case strings.HasPrefix(f.Path, "data/msg/msg_"):
		c.Kind = "text"
		n := strings.TrimPrefix(f.Path, "data/msg/msg_")
		bank, lang := n, ""
		if i := strings.LastIndex(n, ".dat"); i >= 0 {
			bank, lang = n[:i], n[i+4:]
		}
		if lang == "" {
			lang = "0"
		}
		c.Note = fmt.Sprintf("text bank %s, language file %s: texts added or changed (what people say, events, missions)", bank, lang)
		if bank == "sato_test" {
			c.Note = "text bank of the unused test map sato_test, language file " + lang + ": the texts of all built towns"
		}
	case strings.HasPrefix(f.Path, "mapdata/flmap/"):
		c.Kind = "map"
		rest := strings.TrimPrefix(f.Path, "mapdata/flmap/")
		folder := rest
		if i := strings.Index(rest, "/"); i > 0 {
			folder = rest[:i]
		}
		part := "map file"
		for ext, what := range exportMapParts {
			if strings.HasSuffix(f.Path, ext) {
				part = what
			}
		}
		if reusedFolder(folder) {
			c.Note = fmt.Sprintf("map %s (%s): an unused test map of the game, replaced by a place Silver Dusk built", folder, part)
		} else {
			c.Note = fmt.Sprintf("map %s (%s) changed", folder, part)
		}
	case f.Path == "mapdata/wldmap/worldmap.narc":
		c.Kind = "worldmap"
		c.Note = "the world map archive: " + narcNote(f.Narc)
	case f.Narc != nil:
		c.Kind = "archive"
		c.Note = "archive: " + narcNote(f.Narc)
	default:
		c.Kind = "file"
		c.Note = "file replaced"
	}
	return c
}

func narcNote(n *ExportNarc) string {
	if n == nil {
		return "replaced"
	}
	var ch, ad, rm []string
	for _, m := range n.Members {
		s := m.Name
		if s == "" {
			s = fmt.Sprint("#", m.Index)
		}
		switch m.Change {
		case "added":
			ad = append(ad, s)
		case "removed":
			rm = append(rm, s)
		default:
			ch = append(ch, s)
		}
	}
	short := func(l []string) string {
		if len(l) > 6 {
			return strings.Join(l[:6], ", ") + fmt.Sprintf(" and %d more", len(l)-6)
		}
		return strings.Join(l, ", ")
	}
	var parts []string
	if len(ch) > 0 {
		parts = append(parts, fmt.Sprintf("%d members changed (%s)", len(ch), short(ch)))
	}
	if len(ad) > 0 {
		parts = append(parts, fmt.Sprintf("%d added (%s)", len(ad), short(ad)))
	}
	if len(rm) > 0 {
		parts = append(parts, fmt.Sprintf("%d removed", len(rm)))
	}
	if len(parts) == 0 {
		return "replaced as a whole (the members are the same)"
	}
	return strings.Join(parts, ", ")
}

func (e *exportNotes) arm9() ExportConflict {
	c := ExportConflict{Path: "arm9", Fid: -1, Kind: "arm9", Note: "the main program, written uncompressed"}
	a, b := e.baseA9, e.builtA9
	if a == nil || b == nil || len(a) != len(b) {
		return c
	}
	var rows []int
	other := 0
	for i := range a {
		if a[i] == b[i] {
			continue
		}
		if i >= e.areaTab && i < e.areaTab+12*areaRows {
			r := (i - e.areaTab) / 12
			if len(rows) == 0 || rows[len(rows)-1] != r {
				rows = append(rows, r)
			}
		} else {
			other++
		}
	}
	sort.Ints(rows)
	if len(rows) > 0 {
		var rs []string
		for _, r := range rows {
			rs = append(rs, fmt.Sprint(r))
		}
		c.Note += fmt.Sprintf("; area table rows %s (which overlay, text bank and map an area loads)", strings.Join(rs, ", "))
	}
	if other > 0 {
		c.Note += fmt.Sprintf("; %d other bytes (code patches)", other)
	}
	return c
}

func (e *exportNotes) ovlEntry(id int, o, n []byte) ExportConflict {
	c := ExportConflict{Path: fmt.Sprintf("overlay table row %d", id), Fid: -1, Kind: "overlayTable"}
	var f []string
	names := []string{"id", "RAM address", "RAM size", "bss size", "static init start", "static init end", "file id", "compression"}
	for i := 0; i < 8; i++ {
		if !bytes.Equal(o[i*4:i*4+4], n[i*4:i*4+4]) {
			f = append(f, names[i])
		}
	}
	c.Note = fmt.Sprintf("overlay %d: %s changed (the overlay grew or now loads like another)", id, strings.Join(f, ", "))
	return c
}
