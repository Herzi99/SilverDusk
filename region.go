package main

// Region support.
//
// DawnLab was written against Golden Sun: Dark Dawn (USA), game code BO5E.
// The European release (BO5P) is the same game built from a slightly
// different binary: overlays and the ARM9 can be shifted, overlay numbers can
// differ, and it ships five text languages instead of two.
//
// Instead of hard-coding a second set of addresses we describe every table by
// its structure and find it in the ROM. For the USA ROM the known addresses are
// tried first (and still verified), so nothing changes there. For any other ROM
// the same checks are run as a scan.

import (
	"bytes"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Layout holds every region-dependent position DawnLab edits.
// An offset of -1 means "not found": the feature that needs it is switched off.
type Layout struct {
	EnemyOvl      int `json:"enemyOvl"`
	EnemyOff      int `json:"enemyOff"`
	GroupOff      int `json:"groupOff"`
	EncOff        int `json:"encOff"`
	AreaListStart int `json:"areaListStart"`
	ItemTable     int `json:"itemTable"`
	AbilTable     int `json:"abilTable"`
	FastTextOff   int `json:"fastTextOff"`
	NarOvl        int `json:"narOvl"`
	NarOff        int `json:"narOff"`
	CamOff        int `json:"camOff"`
}

// usaLayout is the layout DawnLab was originally built and tested with.
var usaLayout = Layout{
	EnemyOvl:      340,
	EnemyOff:      0x67ac,
	GroupOff:      0x386c,
	EncOff:        0xba180,
	AreaListStart: 0xb9d38,
	ItemTable:     0x64a4c,
	AbilTable:     0x62d54,
	FastTextOff:   0x1178,
	NarOvl:        345,
	NarOff:        0x2180138 - 0x2170ac0,
	CamOff:        0x21422d8 - 0x210a1c0,
}

type Lang struct {
	ID   int    `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// Nintendo's DS language order, also used for the .datN message files.
var dsLangs = []Lang{
	{0, "jp", "日本語"},
	{1, "en", "English"},
	{2, "fr", "Français"},
	{3, "de", "Deutsch"},
	{4, "it", "Italiano"},
	{5, "es", "Español"},
}

func langByID(id int) Lang {
	for _, l := range dsLangs {
		if l.ID == id {
			return l
		}
	}
	return Lang{id, strconv.Itoa(id), "Language " + strconv.Itoa(id)}
}

type Region struct {
	Code     string   `json:"code"`
	Name     string   `json:"name"`
	Verified bool     `json:"verified"`
	Langs    []Lang   `json:"languages"`
	Notes    []string `json:"notes"`
}

func regionName(code string) (string, bool, error) {
	if len(code) != 4 || code[:3] != "BO5" {
		return "", false, fmt.Errorf("this ROM is %q, DawnLab needs Golden Sun Dark Dawn (USA BO5E or Europe BO5P)", code)
	}
	switch code[3] {
	case 'E':
		return "USA", true, nil
	case 'P':
		return "Europe", false, nil
	case 'J':
		return "", false, errors.New("Golden Sun Dark Dawn (Japan, BO5J) uses a different text system and is not supported")
	default:
		return "Region " + string(code[3]), false, nil
	}
}

// Word for "Attack" (kernel text 1016) in each language. The EU ROM does not
// use Nintendo's usual file numbering (.dat2 is German, .dat6 English, and
// .dat1/.dat5 are empty stubs), so languages are recognised by their text.
var attackWord = map[string]string{
	"Attack":  "en",
	"Attacke": "de",
	"Attaque": "fr",
	"Pugno":   "it",
	"Ataque":  "es",
}

// romLangs lists the text languages in a ROM, judged by msg_kernel.datN.
// Empty stub files are skipped.
func (r *ROM) romLangs() []Lang {
	if r.langs != nil {
		return r.langs
	}
	out := []Lang{}
	for _, n := range r.FilesUnder("data/msg/msg_kernel.dat") {
		id, err := strconv.Atoi(strings.TrimPrefix(n, "data/msg/msg_kernel.dat"))
		if err != nil {
			continue
		}
		k, err := msgStrings(r.File(r.ByName[n]))
		if err != nil || len(k) < 1634 {
			continue
		}
		l := langByID(id)
		if code, ok := attackWord[k[1016]]; ok {
			for _, d := range dsLangs {
				if d.Code == code {
					l = Lang{id, d.Code, d.Name}
				}
			}
		}
		out = append(out, l)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	r.langs = out
	return out
}

func (r *ROM) langInfo(id int) (Lang, bool) {
	for _, l := range r.romLangs() {
		if l.ID == id {
			return l, true
		}
	}
	return langByID(id), false
}

func (r *ROM) hasLang(id int) bool {
	_, ok := r.langInfo(id)
	return ok
}

// defaultLang is English if the ROM has it, else its first language.
func (r *ROM) defaultLang() int {
	ls := r.romLangs()
	for _, l := range ls {
		if l.Code == "en" {
			return l.ID
		}
	}
	if len(ls) > 0 {
		return ls[0].ID
	}
	return 1
}

func msgPath(name string, lang int) string {
	return "data/msg/msg_" + name + ".dat" + strconv.Itoa(lang)
}

// ModelDir is the folder with the battle models (cbarc) used by the editor.
// The USA ROM only has model/btlchr/en/. If a ROM has one folder per language,
// the folder of the current text language is used, falling back to English.
func (r *ROM) ModelDir() string {
	has := func(d string) bool {
		for _, n := range r.FilesUnder(d) {
			if strings.HasSuffix(n, ".cbarc") {
				return true
			}
		}
		return false
	}
	if l, _ := r.langInfo(r.Lang); l.Code != "en" && has("model/btlchr/"+l.Code+"/") {
		return "model/btlchr/" + l.Code + "/"
	}
	if has("model/btlchr/en/") {
		return "model/btlchr/en/"
	}
	seen := map[string]bool{}
	var dirs []string
	for _, n := range r.FilesUnder("model/btlchr/") {
		p := strings.Split(n, "/")
		if len(p) > 3 && p[2] != "pc" && strings.HasSuffix(n, ".cbarc") && !seen[p[2]] {
			seen[p[2]] = true
			dirs = append(dirs, p[2])
		}
	}
	sort.Strings(dirs)
	if len(dirs) > 0 {
		return "model/btlchr/" + dirs[0] + "/"
	}
	return "model/btlchr/en/"
}

func (r *ROM) modelPath(folder string) string {
	d := r.ModelDir()
	return d + folder + "/" + folder + ".cbarc"
}

func (r *ROM) modelPathOK(p string) bool {
	return strings.HasPrefix(p, r.ModelDir())
}

// ---------------------------------------------------------------------------
// Structural checks. Each returns true when a table of the expected shape
// starts at off.

func enemyTableAt(b []byte, off int) bool {
	if off < 0 || off+enemyCount*enemySize > len(b) {
		return false
	}
	for i := 0; i < enemyCount; i++ {
		o := off + i*enemySize
		if le.Uint32(b[o:]) != uint32(enemyFirst+i) {
			return false
		}
	}
	return true
}

func groupTableAt(b []byte, off int) bool {
	if off < 0 || off&3 != 0 || off+groupCount*groupSize > len(b) {
		return false
	}
	real := 0
	for i := 0; i < groupCount; i++ {
		o := off + i*groupSize
		if le.Uint32(b[o:]) > 255 {
			return false
		}
		for k := 0; k < 5; k++ {
			p := o + 4 + k*4
			en := int(le.Uint16(b[p:]))
			if en != 0 && (en < enemyFirst || en >= enemyFirst+enemyCount) {
				return false
			}
			if b[p+2] > 9 || b[p+3] > 9 {
				return false
			}
			if en > enemyFirst {
				real++
			}
		}
	}
	return real >= groupCount
}

func encTableAt(b []byte, off int) bool {
	if off < 0 || off&1 != 0 || off+encCount*encSize > len(b) {
		return false
	}
	used := 0
	for i := 0; i < encCount; i++ {
		o := off + i*encSize
		if le.Uint16(b[o:]) > 255 || le.Uint16(b[o+2:]) > 999 {
			return false
		}
		for k := 0; k < 8; k++ {
			if le.Uint16(b[o+4+k*2:]) >= groupCount {
				return false
			}
			if b[o+20+k] != 0 {
				used++
			}
		}
	}
	return used >= encCount
}

func areaWordOK(v uint32) bool {
	if v&0x80000000 != 0 {
		return v&0x7fffffff < 0x10000
	}
	return v < 0x10000
}

// areaListStartFor finds where the area list in front of the encounter tables
// begins. It tries the USA length first, then walks back word by word.
func areaListStartFor(m []byte, encOff int) int {
	usaLen := usaLayout.EncOff - usaLayout.AreaListStart
	if s := encOff - usaLen; s >= 0 && le.Uint32(m[s:])&0x80000000 != 0 && areaRunOK(m, s, encOff) {
		return s
	}
	start := -1
	for p := encOff - 4; p >= 0 && encOff-p <= 0x4000; p -= 4 {
		v := le.Uint32(m[p:])
		if !areaWordOK(v) {
			break
		}
		if v&0x80000000 != 0 {
			start = p
		}
	}
	return start
}

func areaRunOK(m []byte, s, e int) bool {
	for p := s; p < e; p += 4 {
		if !areaWordOK(le.Uint32(m[p:])) {
			return false
		}
	}
	return true
}

func itemTableAt(b []byte, off int) bool {
	if off < 0 || off+itemCount*itemSize > len(b) {
		return false
	}
	for i := 0; i < itemCount; i++ {
		if le.Uint16(b[off+i*itemSize:]) != uint16(i) {
			return false
		}
	}
	return true
}

// scan returns every offset (step apart) where ok holds.
func scan(b []byte, step int, ok func([]byte, int) bool) []int {
	var out []int
	for o := 0; o < len(b); o += step {
		if ok(b, o) {
			out = append(out, o)
		}
	}
	return out
}

// nearest picks the candidate closest to want, or -1.
func nearest(c []int, want int) int {
	best := -1
	for _, v := range c {
		if best < 0 || abs(v-want) < abs(best-want) {
			best = v
		}
	}
	return best
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// findOne returns the single offset of any of the patterns (or -1) and which
// pattern matched. More than one hit for a pattern counts as "not found":
// patching the wrong copy would break the game.
func findOne(b []byte, pats ...[]byte) (int, int) {
	for pi, p := range pats {
		i := bytes.Index(b, p)
		if i < 0 {
			continue
		}
		if bytes.Contains(b[i+1:], p) {
			return -1, -1
		}
		return i, pi
	}
	return -1, -1
}

// ---------------------------------------------------------------------------
// Detection

// detectEnemyOverlay finds the overlay holding the enemy and group tables.
func detectEnemyOverlay(r *ROM, notes *[]string) (ovl int, data []byte, enemyOff, groupOff int, err error) {
	try := func(id int) bool {
		d, e := r.overlay(id)
		if e != nil {
			return false
		}
		off := -1
		if enemyTableAt(d, usaLayout.EnemyOff) {
			off = usaLayout.EnemyOff
		} else if c := scan(d, 4, enemyTableAt); len(c) == 1 {
			off = c[0]
		}
		if off < 0 {
			return false
		}
		ovl, data, enemyOff = id, d, off
		return true
	}
	if !try(usaLayout.EnemyOvl) {
		ids := make([]int, 0, len(r.OvlFid))
		for id := range r.OvlFid {
			if id != usaLayout.EnemyOvl {
				ids = append(ids, id)
			}
		}
		sort.Ints(ids)
		found := false
		for _, id := range ids {
			if try(id) {
				found = true
				break
			}
		}
		if !found {
			return 0, nil, 0, 0, errors.New("enemy table not found in this ROM")
		}
	}
	if ovl != usaLayout.EnemyOvl || enemyOff != usaLayout.EnemyOff {
		*notes = append(*notes, fmt.Sprintf("enemy table found in overlay %d at 0x%x", ovl, enemyOff))
	}
	want := enemyOff + (usaLayout.GroupOff - usaLayout.EnemyOff)
	if groupTableAt(data, want) {
		groupOff = want
	} else if g := nearest(scan(data, 4, groupTableAt), want); g >= 0 {
		groupOff = g
		*notes = append(*notes, fmt.Sprintf("enemy groups found at 0x%x", g))
	} else {
		return 0, nil, 0, 0, errors.New("enemy group table not found in this ROM")
	}
	return
}

func detectEncounters(m []byte, notes *[]string) (encOff, areaStart int, err error) {
	if encTableAt(m, usaLayout.EncOff) && areaRunOK(m, usaLayout.AreaListStart, usaLayout.EncOff) {
		return usaLayout.EncOff, usaLayout.AreaListStart, nil
	}
	var good []int
	for _, c := range scan(m, 4, encTableAt) {
		if areaListStartFor(m, c) >= 0 {
			good = append(good, c)
		}
	}
	if len(good) == 0 {
		return -1, -1, errors.New("encounter tables not found in this ROM")
	}
	encOff = nearest(good, usaLayout.EncOff)
	areaStart = areaListStartFor(m, encOff)
	*notes = append(*notes, fmt.Sprintf("encounter tables found at 0x%x (areas from 0x%x)", encOff, areaStart))
	return encOff, areaStart, nil
}

func detectCamera(m []byte, notes *[]string) int {
	if usaLayout.CamOff+len(camOrig) <= len(m) {
		b := m[usaLayout.CamOff:]
		if bytes.HasPrefix(b, camOrig) || (bytes.HasPrefix(b, camPatch[:12]) && bytes.Equal(b[20:40], camPatch[20:40])) {
			return usaLayout.CamOff
		}
	}
	if i, _ := findOne(m, camOrig); i >= 0 {
		*notes = append(*notes, fmt.Sprintf("camera code found at 0x%x", i))
		return i
	}
	// already patched: look for the fixed parts of the patch
	i := -1
	for p := 0; p+len(camPatch) <= len(m); p += 4 {
		if bytes.Equal(m[p:p+12], camPatch[:12]) && bytes.Equal(m[p+20:p+40], camPatch[20:40]) {
			if i >= 0 {
				return -1
			}
			i = p
		}
	}
	if i < 0 {
		*notes = append(*notes, "camera code not found: camera option disabled")
	}
	return i
}

func detectFastText(r *ROM, notes *[]string) int {
	off := r.arm9Off()
	size := int(le.Uint32(r.Data[0x2C:]))
	if off+size > len(r.Data) {
		return -1
	}
	raw := r.Data[off : off+size]
	if p := usaLayout.FastTextOff; p+len(ffOrig) <= len(raw) && (bytes.Equal(raw[p:p+len(ffOrig)], ffOrig) || bytes.Equal(raw[p:p+len(ffOrig)], ffPatch)) {
		return p
	}
	i, _ := findOne(raw, ffOrig, ffPatch)
	if i >= 0 {
		// the patch is applied to the decompressed ARM9 at the same offset,
		// so it must sit in the part BLZ leaves uncompressed
		if _, po, err := r.arm9Params(); err == nil {
			ramBase := le.Uint32(r.Data[0x28:])
			if cend := le.Uint32(raw[po+0x14:]); cend != 0 {
				enc := le.Uint32(raw[int(cend-ramBase)-8:]) & 0xFFFFFF
				if uint32(i+len(ffOrig)) > cend-ramBase-enc {
					i = -1
				}
			}
		}
	}
	if i < 0 {
		*notes = append(*notes, "button code not found: fast text disabled")
	} else if i != usaLayout.FastTextOff {
		*notes = append(*notes, fmt.Sprintf("button code found at ARM9+0x%x", i))
	}
	return i
}

func detectNarration(r *ROM, notes *[]string) (int, int) {
	look := func(id int) int {
		d, err := r.overlay(id)
		if err != nil {
			return -1
		}
		if p := usaLayout.NarOff; p+len(narOrig) <= len(d) && (bytes.Equal(d[p:p+len(narOrig)], narOrig) || bytes.Equal(d[p:p+len(narOrig)], narPatch)) {
			return p
		}
		i, _ := findOne(d, narOrig, narPatch)
		return i
	}
	if o := look(usaLayout.NarOvl); o >= 0 {
		if o != usaLayout.NarOff {
			*notes = append(*notes, fmt.Sprintf("intro code found in overlay %d at 0x%x", usaLayout.NarOvl, o))
		}
		return usaLayout.NarOvl, o
	}
	ids := make([]int, 0, len(r.OvlFid))
	for id := range r.OvlFid {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	for _, id := range ids {
		if id == usaLayout.NarOvl {
			continue
		}
		if o := look(id); o >= 0 {
			*notes = append(*notes, fmt.Sprintf("intro code found in overlay %d at 0x%x", id, o))
			return id, o
		}
	}
	*notes = append(*notes, "intro code not found: skip-intro disabled")
	return -1, -1
}

func detectItems(arm9 []byte, notes *[]string) (int, int) {
	it := -1
	if itemTableAt(arm9, usaLayout.ItemTable) {
		it = usaLayout.ItemTable
	} else if c := scan(arm9, 4, itemTableAt); len(c) > 0 {
		it = nearest(c, usaLayout.ItemTable)
		*notes = append(*notes, fmt.Sprintf("item table found at ARM9+0x%x", it))
	} else {
		*notes = append(*notes, "item table not found: item and Psynergy editor disabled")
		return -1, -1
	}
	// the ability table sits directly in front of the item table
	ab := it - (usaLayout.ItemTable - usaLayout.AbilTable)
	if ab < 0 {
		return it, -1
	}
	return it, ab
}

// ---------------------------------------------------------------------------

// RegionReport is what --region prints and what the UI shows.
type RegionReport struct {
	Code    string   `json:"code"`
	Title   string   `json:"title"`
	Region  Region   `json:"region"`
	Layout  Layout   `json:"layout"`
	Lang    int      `json:"lang"`
	Missing []string `json:"missing"`
}

func (g *Game) Report() RegionReport {
	g.loadArm9()
	g.ensureNarration()
	rep := RegionReport{Code: g.rom.Code, Title: strings.TrimRight(string(g.rom.Data[0:12]), "\x00"), Region: g.Region, Layout: g.L, Lang: g.Lang}
	rep.Region.Notes = append([]string(nil), g.Region.Notes...)
	if g.L.ItemTable < 0 {
		rep.Missing = append(rep.Missing, "items")
	}
	if g.L.FastTextOff < 0 {
		rep.Missing = append(rep.Missing, "fastText")
	}
	if g.L.NarOvl < 0 {
		rep.Missing = append(rep.Missing, "skipIntro")
	}
	if g.L.CamOff < 0 {
		rep.Missing = append(rep.Missing, "camera")
	}
	return rep
}
