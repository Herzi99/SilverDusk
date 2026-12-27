package main

// Building for emulators and handhelds: the target "Für Emulatoren / Handy".
//
// A ROM built for Silver Dawn (the default target) may use what Silver
// Dawn gives the game beyond a real DS: a fourth texture slot of 128 KB, 6
// MB more heap, more polygons a frame, the full pictures of placeholder
// textures from a pack beside the ROM, and its window for putting a
// practice battle together. A ROM built for emulators (DeSmuME, melonDS,
// DraStic and the like) and real hardware has none of that: it is built
// without placeholder textures, the training ground's keeper offers
// practice battles the game itself can run, and every built place is
// measured against what the DS has. A place that needs too much texture
// memory has its largest textures packed tighter (256 colours to 16, the
// same size and look otherwise); what cannot be made to fit is named in
// the build's notes with the reason, so it can be changed before the mod
// is shared. docs/EMULATOREN.md has the whole list.
//
// The target is a field of the project as it is sent to the build,
// "buildTarget" ("emulator"; Silver Dawn when not set). It stays in the
// copy of the project kept in the ROM, so a built ROM opened or built
// again keeps its target.

import (
	"encoding/json"
	"fmt"
	"image/color"
	"math"
	"sort"
	"strconv"
	"strings"
)

const (
	targetSilverDawn = "silverdawn"
	targetEmulator   = "emulator"
)

// buildTargetOf: the target a project is built for.
func buildTargetOf(proj []byte) string {
	var p struct {
		Target string `json:"buildTarget"`
	}
	_ = json.Unmarshal(proj, &p)
	if p.Target == targetEmulator {
		return targetEmulator
	}
	return targetSilverDawn
}

// withBuildTarget: the project with its target set (Silver Dawn: the field
// taken out, so such a project stays as before).
func withBuildTarget(proj []byte, target string) []byte {
	var m map[string]any
	if len(proj) == 0 || json.Unmarshal(proj, &m) != nil || m == nil {
		return proj
	}
	if target == targetEmulator {
		m["buildTarget"] = targetEmulator
	} else {
		delete(m, "buildTarget")
	}
	b, err := json.Marshal(m)
	if err != nil {
		return proj
	}
	return b
}

// targetFileBase: the name of a built ROM and its patch without the
// extension. Silver Dawn's stays as it always was (SilverDusk_EU), so
// saves and launchers that know it go on finding it.
func targetFileBase(region, target string) string {
	if target == targetEmulator {
		return "SilverDusk_" + region + "_Emulator"
	}
	return "SilverDusk_" + region
}

// What a real DS has for one place, measured in the original game with an
// accurate emulator (DeSmuME: the game's texture manager and heap read in
// the places named) and kept with a margin:
//   - dsTexBudget: texture memory for the map's textures and palettes and
//     the people's. The game's own towns use up to about 190 KB for these
//     (Harapa: 178 KB map, the rest people) and leave 10 KB of its three
//     slots free; the party, effects and menus take the rest.
//   - dsHeapBudget: heap for the map's model, collision and animations and
//     the people's models (each different one once). The game's busiest
//     places leave 400 KB of the heap free; a built town with 680 KB of
//     these left 350 KB, enough for battles, menus and saving. Up to
//     dsHeapBudget, at least 300 KB stay free.
//   - dsPeopleBudget: different people's models in one place, as many as
//     the game's busiest towns have in one story state.
//   - dsTrisBudget: triangles of a map model, as many as the largest of the
//     game (Tonfan); the DS draws at most 2048 polygons a frame, and the
//     game's maps stay below that on screen at this size.
//   - dsOverlayBudget: an area's code and tables, up to the shop overlays
//     behind them (both releases).
//   - dsRomBudget: the cartridge's size (the header's capacity, 256 MB).
const (
	dsTexBudget     = 190 * 1024
	dsHeapBudget    = 730 * 1024
	dsPeopleBudget  = 16
	dsTrisBudget    = 10232
	dsOverlayBudget = ddFieldLimit
	dsRomBudget     = 256 << 20
)

// emuNote is one finding of the emulator check: "fix" (the build changed
// something so that it fits), "warn" (it will not work as on Silver Dawn:
// change the project) or "info" (how the target differs).
type emuNote struct {
	Level string `json:"lvl"`
	Place string `json:"ort,omitempty"`
	DE    string `json:"de"`
	EN    string `json:"en"`
}

func (r *ROM) note(level, place, de, en string) {
	r.emuNotes = append(r.emuNotes, emuNote{Level: level, Place: place, DE: de, EN: en})
}

// builtPlace: a place the build made or changed, for the emulator check.
type builtPlace struct {
	Name   string
	Area   int
	Folder string
	Ovl    int   // its area overlay (-1: not changed)
	Chars  []int // a built town's people (character numbers); nil: read from its overlay
}

func (r *ROM) addBuiltPlace(p builtPlace) {
	for _, q := range r.builtPlaces {
		if q.Folder == p.Folder {
			return
		}
	}
	r.builtPlaces = append(r.builtPlaces, p)
}

// placeCost: what a place needs of the DS's memory.
type placeCost struct {
	MapTex, PeopleTex int // texture memory (bytes)
	MapHeap, People   int // heap: map files, people's models (bytes)
	PeopleCount       int // different people's models
	Tris              int
	OvlLen            int
}

func (c placeCost) tex() int  { return c.MapTex + c.PeopleTex }
func (c placeCost) heap() int { return c.MapHeap + c.People }

// heapExts: the map files the field keeps in the heap while the place is
// shown (the texture file goes to video memory and is let go).
var heapExts = []string{".nsbmd", ".col", ".nbb", ".inst", ".nsbca", ".nsbta", ".nsbma", ".nsbva", ".nsbtp"}

// modelCost: a figure model's files as the game holds them (heap) and its
// textures and palettes (video memory).
func (r *ROM) modelCost(fid int) (heap, tex int) {
	for _, f := range narcFiles(r.File(fid)) {
		d := f
		if len(f) > 0 && f[0] == 0x40 {
			x, err := lz40Decode(f)
			if err != nil {
				continue
			}
			d = x
		}
		heap += len(d)
		if tp := strings.Index(string(d), "TEX0"); tp >= 0 {
			if t, err := parseTEX0(d[tp:]); err == nil {
				a, b := t.usage()
				tex += a + b
			}
		}
	}
	return
}

// charModels: the model file of a character number (-1: none), as the
// game reads its table in overlay 0, own characters (added files) too.
func (r *ROM) charModels() func(ch int) int {
	ov0, err := r.overlay(0)
	if err != nil {
		return func(int) int { return -1 }
	}
	num := func(n string) uint16 { return uint16(r.ByName["flmodel/"+n+".narc"] - mapFileFidBase) }
	pat := make([]byte, 8)
	le.PutUint16(pat[2:], num("f_mut00"))
	le.PutUint16(pat[4:], num("f_caris00"))
	le.PutUint16(pat[6:], num("f_terry00"))
	p := strings.Index(string(ov0), string(pat))
	return func(ch int) int {
		q := p + 2 + 2*ch
		if p < 0 || ch < 0 || ch > 890 || q+2 > len(ov0) {
			return -1
		}
		v := int(le.Uint16(ov0[q:]))
		if v == 0 {
			return -1
		}
		return v + mapFileFidBase
	}
}

// cost measures a place as the build left it.
func (r *ROM) cost(p builtPlace) placeCost {
	var c placeCost
	for _, ext := range heapExts {
		if _, d, _, ok := r.loadPlain("mapdata/flmap/" + p.Folder + "/" + p.Folder + ext); ok {
			c.MapHeap += len(d)
		}
	}
	if m, err := r.LoadMapModel(p.Folder); err == nil {
		c.Tris = len(m.Tris)
		if _, _, _, _, t, err := m.texFile(); err == nil {
			a, b := t.usage()
			c.MapTex = a + b
		}
	}
	if p.Ovl < 0 {
		return c
	}
	d, err := r.loadDDOverlay(p.Ovl)
	if err != nil {
		return c
	}
	c.OvlLen = len(d.ov)
	model := r.charModels()
	tables := [][]int{p.Chars}
	if p.Chars == nil {
		tables = nil
		for _, t := range d.people {
			var cs []int
			for _, q := range d.peopleRows(t) {
				cs = append(cs, q.Char)
			}
			tables = append(tables, cs)
		}
	}
	// the most different people of one people table (one story state)
	for _, t := range tables {
		seen := map[int]bool{}
		var heap, tex int
		for _, ch := range t {
			fid := model(ch)
			if seen[ch] || ch < 8 || fid < 0 {
				continue
			}
			seen[ch] = true
			h, x := r.modelCost(fid)
			heap, tex = heap+h, tex+x
		}
		if heap > c.People {
			c.People, c.PeopleTex, c.PeopleCount = heap, tex, len(seen)
		}
	}
	return c
}

// emulatorCheck measures every built place against the DS, packs the
// textures of a place that needs too much texture memory tighter and notes
// what still does not fit. Runs at the end of an emulator build, before the
// ROM is put together.
func (r *ROM) emulatorCheck(logf func(string, ...any)) {
	r.note("info", "", "Ohne Platzhalter-Texturen gebaut: alle Bilder in voller Größe in der ROM.",
		"Built without placeholder textures: every picture at full size in the ROM.")
	a := &App{rom: r, buildUndo: map[string][]buildSnapshot{}}
	for _, p := range r.builtPlaces {
		c := r.cost(p)
		logf("  %s: Texturspeicher %d KB (Karte %d, Leute %d), Speicher %d KB (Karte %d, %d Leute %d), %d Dreiecke, Code %d KB",
			p.Name, c.tex()>>10, c.MapTex>>10, c.PeopleTex>>10, c.heap()>>10, c.MapHeap>>10, c.PeopleCount, c.People>>10, c.Tris, c.OvlLen>>10)
		if c.tex() > dsTexBudget {
			before := c.MapTex
			saved, err := a.packMapTextures(p.Folder, c.tex()-dsTexBudget)
			if err != nil {
				logf("  %s: Texturen nicht gepackt: %v", p.Name, err)
			}
			if saved > 0 {
				c = r.cost(p)
				r.note("fix", p.Name,
					fmt.Sprintf("Texturen dichter gepackt (die größten mit 16 statt 256 Farben): %d KB statt %d KB, damit der Ort in den Texturspeicher des DS passt.", c.MapTex>>10, before>>10),
					fmt.Sprintf("Textures packed tighter (the largest with 16 instead of 256 colours): %d KB instead of %d KB, so the place fits the DS's texture memory.", c.MapTex>>10, before>>10))
			}
			if c.tex() > dsTexBudget {
				r.note("warn", p.Name,
					fmt.Sprintf("Braucht %d KB Texturspeicher, der DS hat für einen Ort etwa %d KB. Was nicht passt, zeigt das Spiel nicht (fehlende Texturen). Weniger verschiedene Gebäude, Deko oder Leute in diesem Ort.", c.tex()>>10, dsTexBudget>>10),
					fmt.Sprintf("Needs %d KB of texture memory; the DS has about %d KB for a place. What does not fit is not shown (missing textures). Use fewer different buildings, decorations or people in this place.", c.tex()>>10, dsTexBudget>>10))
			}
		}
		if c.heap() > dsHeapBudget {
			r.note("warn", p.Name,
				fmt.Sprintf("Braucht etwa %d KB Arbeitsspeicher für Karte und Leute, auf dem DS sind höchstens etwa %d KB sicher. Sonst können Kämpfe, Menüs oder das Speichern hängen. Den Ort kleiner machen oder weniger Bauteile und verschiedene Leute.", c.heap()>>10, dsHeapBudget>>10),
				fmt.Sprintf("Needs about %d KB of memory for its map and people; on the DS at most about %d KB are safe. Otherwise battles, menus or saving can hang. Make the place smaller or use fewer pieces and different people.", c.heap()>>10, dsHeapBudget>>10))
		}
		if c.PeopleCount > dsPeopleBudget {
			r.note("warn", p.Name,
				fmt.Sprintf("%d verschiedene Figuren gleichzeitig, die Orte des Spiels haben höchstens %d. Auf dem DS reicht der Speicher dafür nicht sicher: Figuren mit gleichem Aussehen zählen nur einmal.", c.PeopleCount, dsPeopleBudget),
				fmt.Sprintf("%d different figures at once; the game's places have at most %d. The DS's memory may not hold them: figures that look the same count once.", c.PeopleCount, dsPeopleBudget))
		}
		if c.Tris > dsTrisBudget {
			r.note("warn", p.Name,
				fmt.Sprintf("Die Karte hat %d Dreiecke, die größte des Spiels %d. Der DS zeichnet höchstens 2048 Vielecke je Bild: Teile der Karte können fehlen oder flackern. Weniger Bauteile oder Wege.", c.Tris, dsTrisBudget),
				fmt.Sprintf("The map has %d triangles, the game's largest %d. The DS draws at most 2048 polygons a frame: parts of the map may be missing or flicker. Use fewer pieces or paths.", c.Tris, dsTrisBudget))
		}
		if c.OvlLen > dsOverlayBudget {
			r.note("warn", p.Name,
				fmt.Sprintf("Code und Tabellen des Orts sind %d KB groß, Platz ist für %d KB: zu viele Leute, Gespräche, Missionen oder Truhen in diesem Ort.", c.OvlLen>>10, dsOverlayBudget>>10),
				fmt.Sprintf("The place's code and tables take %d KB, there is room for %d KB: too many people, talks, missions or chests in this place.", c.OvlLen>>10, dsOverlayBudget>>10))
		}
	}
}

// emulatorCheckROM: the checks of the finished ROM (its size).
func (r *ROM) emulatorCheckROM(out []byte) {
	if len(out) > dsRomBudget {
		r.note("warn", "",
			fmt.Sprintf("Die ROM ist %d MB groß, eine DS-Karte fasst %d MB. Viele Emulatoren und Flashkarten laden sie so nicht.", len(out)>>20, dsRomBudget>>20),
			fmt.Sprintf("The ROM is %d MB, a DS card holds %d MB. Many emulators and flash cards will not load it.", len(out)>>20, dsRomBudget>>20))
	}
}

// packMapTextures packs a map's largest 256-colour textures as 16-colour
// ones (same size, same texture coordinates, half the memory) until `need`
// bytes are saved or none is left. A texture is packed only when it has a
// palette of its own; that palette keeps its place, its first 16 colours
// becoming the new ones.
func (a *App) packMapTextures(folder string, need int) (saved int, err error) {
	m, err := a.rom.LoadMapModel(folder)
	if err != nil {
		return 0, err
	}
	palsOf, texOf := map[string]map[string]bool{}, map[string]map[string]bool{}
	for _, t := range m.Tris {
		if t.mat == nil {
			continue
		}
		if palsOf[t.mat.texName] == nil {
			palsOf[t.mat.texName] = map[string]bool{}
		}
		if texOf[t.mat.palName] == nil {
			texOf[t.mat.palName] = map[string]bool{}
		}
		palsOf[t.mat.texName][t.mat.palName] = true
		texOf[t.mat.palName][t.mat.texName] = true
	}
	fid, file, comp, at, t, err := m.texFile()
	if err != nil {
		return 0, err
	}
	type cand struct {
		i       int
		pal     string
		size    int
		palIdx  int
		texName string
	}
	var cs []cand
	for i, n := range t.Tex.Names {
		param := le.Uint32(t.Tex.Data[i])
		_, _, fmtc, size := texSize(param)
		if fmtc != 4 || len(palsOf[n]) != 1 {
			continue
		}
		var pal string
		for p := range palsOf[n] {
			pal = p
		}
		if len(texOf[pal]) != 1 {
			continue
		}
		pi := -1
		for j, pn := range t.Pal.Names {
			if pn == pal {
				pi = j
			}
		}
		if pi < 0 {
			continue
		}
		cs = append(cs, cand{i, pal, size, pi, n})
	}
	sort.Slice(cs, func(x, y int) bool { return cs[x].size > cs[y].size })
	if len(cs) == 0 {
		return 0, nil
	}
	decs, pals := decodeTEX0(t.build())
	for _, c := range cs {
		if saved >= need {
			break
		}
		dec, ok := decs[c.texName]
		if !ok {
			continue
		}
		img := dec(pals[c.pal])
		if img == nil {
			continue
		}
		param := le.Uint32(t.Tex.Data[c.i])
		transparent0 := param>>29&1 != 0
		palette, idx := quantize16(img.pix, transparent0)
		off := int(param&0xFFFF) << 3
		packed := make([]byte, (len(idx)+1)/2)
		for k := 0; k < len(idx); k += 2 {
			v := idx[k]
			if k+1 < len(idx) {
				v |= idx[k+1] << 4
			}
			packed[k/2] = v
		}
		copy(t.texData[off:], packed)
		le.PutUint32(t.Tex.Data[c.i], param&^(7<<26)|3<<26)
		po := int(le.Uint16(t.Pal.Data[c.palIdx])) << 3
		for k, col := range palette {
			if po+2*k+2 <= len(t.palData) {
				le.PutUint16(t.palData[po+2*k:], col)
			}
		}
		saved += c.size - len(packed)
	}
	// The halves freed stay where they are: the textures behind them keep
	// their places. Moved together, the file gets smaller as well.
	t.compactTexels()
	nf := append(append([]byte(nil), file[:at]...), t.build()...)
	le.PutUint32(nf[8:], uint32(len(nf)))
	if comp {
		a.rom.SetFile(fid, lz40Encode(nf))
	} else {
		a.rom.SetFile(fid, nf)
	}
	return saved, nil
}

// compactTexels lays the plain textures out anew, one after the other,
// without the room no texture uses any more.
func (t *tex0) compactTexels() {
	type ent struct {
		i, off, size int
	}
	var es []ent
	for i := range t.Tex.Names {
		param := le.Uint32(t.Tex.Data[i])
		_, _, fmtc, size := texSize(param)
		if fmtc == 5 {
			return // 4x4-compressed textures have their own layout: left as they are
		}
		es = append(es, ent{i, int(param&0xFFFF) << 3, size})
	}
	sort.Slice(es, func(a, b int) bool { return es[a].off < es[b].off })
	var nd []byte
	moved := map[int]int{} // old offset -> new (textures sharing texels)
	for _, e := range es {
		no, ok := moved[e.off]
		if !ok {
			nd = pad8(nd)
			no = len(nd)
			end := e.off + e.size
			if end > len(t.texData) {
				end = len(t.texData)
			}
			nd = append(nd, t.texData[e.off:end]...)
			moved[e.off] = no
		}
		param := le.Uint32(t.Tex.Data[e.i])
		le.PutUint32(t.Tex.Data[e.i], param&^0xFFFF|uint32(no>>3))
	}
	t.texData = pad8(nd)
}

// quantize16: a palette of 16 colours (DS colours, 15 bits; with
// transparent0 colour 0 is the transparent one) for the pixels, and each
// pixel's colour number. Median cut over the opaque pixels.
func quantize16(pix []color.NRGBA, transparent0 bool) ([]uint16, []byte) {
	n := 16
	first := 0
	if transparent0 {
		first, n = 1, 15
	}
	type px struct{ c [3]int }
	var all []px
	for _, p := range pix {
		if transparent0 && p.A < 128 {
			continue
		}
		all = append(all, px{[3]int{int(p.R), int(p.G), int(p.B)}})
	}
	boxes := [][]px{all}
	for len(boxes) < n {
		// the box with the widest channel is cut at its median
		bi, bc, bw := -1, 0, -1
		for i, b := range boxes {
			if len(b) < 2 {
				continue
			}
			for ch := 0; ch < 3; ch++ {
				lo, hi := 255, 0
				for _, q := range b {
					lo, hi = min(lo, q.c[ch]), max(hi, q.c[ch])
				}
				if hi-lo > bw {
					bi, bc, bw = i, ch, hi-lo
				}
			}
		}
		if bi < 0 || bw == 0 {
			break
		}
		b := boxes[bi]
		sort.Slice(b, func(x, y int) bool { return b[x].c[bc] < b[y].c[bc] })
		mid := len(b) / 2
		boxes[bi] = b[:mid]
		boxes = append(boxes, b[mid:])
	}
	pal := make([]uint16, 16)
	var cols [][3]float64
	for _, b := range boxes {
		if len(b) == 0 {
			continue
		}
		var s [3]int
		for _, q := range b {
			s[0], s[1], s[2] = s[0]+q.c[0], s[1]+q.c[1], s[2]+q.c[2]
		}
		c := [3]float64{float64(s[0]) / float64(len(b)), float64(s[1]) / float64(len(b)), float64(s[2]) / float64(len(b))}
		cols = append(cols, c)
	}
	for k, c := range cols {
		pal[first+k] = uint16(c[0])>>3 | uint16(c[1])>>3<<5 | uint16(c[2])>>3<<10
	}
	idx := make([]byte, len(pix))
	cache := map[color.NRGBA]byte{}
	for i, p := range pix {
		if transparent0 && p.A < 128 {
			continue
		}
		q := color.NRGBA{p.R, p.G, p.B, 255}
		if v, ok := cache[q]; ok {
			idx[i] = v
			continue
		}
		best, bd := 0, math.MaxFloat64
		for k, c := range cols {
			dr, dg, db := float64(q.R)-c[0], float64(q.G)-c[1], float64(q.B)-c[2]
			if d := dr*dr*0.3 + dg*dg*0.59 + db*db*0.11; d < bd {
				best, bd = k, d
			}
		}
		cache[q] = byte(first + best)
		idx[i] = byte(first + best)
	}
	return pal, idx
}

// placeLabel: a place's name for the notes ("Gebiet 69" for Dark Dawn's).
func placeLabel(area int) string { return "Gebiet " + strconv.Itoa(area) }
