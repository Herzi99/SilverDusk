package main

// afterend_wall.go: the Endless Wall in daylight after the end.
//
// The Endless Wall (bnri_wall_1-3, areas 366-368) is only ever seen during
// the Grave Eclipse, so its maps carry the eclipse in their own data: a
// purple sky dome with mountains (bnri_wall_1), a purple cloud backdrop
// behind the tower windows (model bnri_wall2_bg in bnri_wall_2, by its
// vertex colours) and a panorama of the land under a purple sky with
// purple lightning (bnri_wall_3). No flag switches them, and during the
// story the wall must stay as it is.
//
// After the end each of the three areas gets a twin: a spare test area of
// the game whose row is a copy of the wall's (same area code, texts, area
// group, so the same music and light), on a spare map number whose file
// tables point at the wall's own files, except for the model or textures,
// which are daylight copies added to the file system. Every way in after
// the end (the world map's rows and the exits between the three maps) has
// a row with flag 0x711|0x4000 in front that leads to the twin, the same
// data-only way the other after-the-end rows do. Nothing is code.
//
// Random battles: the wall is encounter zone 85, where none happen, during
// the eclipse or after (checked by walking it for minutes). The twins are
// put into zone 85 too (zoneTwins). The music is picked by the area group
// (55: SEQ_KINPAKU3), which the twins keep.

import (
	"bytes"
	"errors"
	"fmt"
	"image/color"
	"math"
	"sort"
)

// wallTwin: a wall area and its after-the-end twin.
type wallTwin struct {
	Area    int    // the wall's area
	Folder  string // its map folder
	Twin    int    // spare test area that becomes the twin
	TwinMap int    // spare map number of the twin
}

// The spare areas are test rows of the game no place leads to (457: a
// "test" row of overlay 304; 460: a copy of Tüftlers Laden on overlay 303),
// not used by the town slots (stadtplan.go) or the quarry (459). Area 458 is
// not spare: the game loads it for every battle. The spare maps are test
// maps no area uses (spin_test, release_test).
//
// bnri_wall_1 (366) needs no twin: its sky dome lies below and around the
// cliffs where the camera never looks (captures with its daylight dome are
// the same as without), and its light already follows the eclipse flags.
var wallTwins = []wallTwin{
	{367, "bnri_wall_2", 457, 250},
	{368, "bnri_wall_3", 460, 425},
}

// wallAreas: the Endless Wall's areas; their exits to an area with a
// twin are redirected after the end.
var wallAreas = []int{366, 367, 368}

// wallAfterEndDir: where the daylight copies go in the file system.
const wallAfterEndDir = "sd_nachende"

// wallTwinOf: area -> its twin (and twin -> twin, for rows already moved).
func wallTwinOf(area int) (int, bool) {
	for _, w := range wallTwins {
		if w.Area == area {
			return w.Twin, true
		}
	}
	return 0, false
}

// mapTabMdlr: the eleventh table of map files (.mdlr), right after .nsbva.
func mapTabMdlr() int { return ML.MapTabs[".nsbva"] + mapTabOrderSize }

// wallAfterEnd builds the twins.
func (r *ROM) wallAfterEnd(logf func(string, ...any)) error {
	a9, _, err := r.arm9Dec()
	if err != nil {
		return err
	}
	ov0, err := r.overlay(0)
	if err != nil {
		return err
	}
	ov0 = append([]byte(nil), ov0...)
	day, err := r.daySky()
	if err != nil {
		return err
	}
	tabs := []int{}
	for _, ext := range mapTabOrder {
		tabs = append(tabs, ML.MapTabs[ext])
	}
	tabs = append(tabs, mapTabMdlr())
	var files []addFile
	type fix struct {
		tab, mapNr int
	}
	var fixes []fix
	for _, w := range wallTwins {
		if f, err := r.ddAreaFolder(w.Area); err != nil || f != w.Folder {
			return fmt.Errorf("Endlose Mauer: Gebiet %d ist nicht %s", w.Area, w.Folder)
		}
		ro, to := ML.AreaTab+12*w.Area, ML.AreaTab+12*w.Twin
		// the twin's row is still a test row of the game (test overlays 303, 304)
		if o := le.Uint32(a9[to:]); o != 303 && o != 304 {
			return fmt.Errorf("Endlose Mauer: Gebiet %d ist kein freies Testgebiet", w.Twin)
		}
		for _, used := range wallMapUsers(a9, w.TwinMap) {
			if used != w.Twin {
				return fmt.Errorf("Endlose Mauer: Karte %d wird von Gebiet %d benutzt", w.TwinMap, used)
			}
		}
		mapNr := int(le.Uint16(a9[ro+6:]))
		ovl, msg := int(le.Uint32(a9[ro:])), int(le.Uint16(a9[ro+4:]))
		if err := r.setAreaRow(w.Twin, ovl, msg, w.TwinMap, int(le.Uint16(a9[ro+8:])), int(le.Uint16(a9[ro+10:]))); err != nil {
			return err
		}
		for _, t := range tabs {
			copy(ov0[t+4*w.TwinMap:], ov0[t+4*mapNr:t+4*mapNr+4])
		}
		base := "mapdata/flmap/" + w.Folder + "/" + w.Folder
		switch w.Folder {
		case "bnri_wall_3":
			data, comp, err := r.plainFile(base + ".nsbtx")
			if err != nil {
				return err
			}
			if err := wallDaylight(data, w.Folder, day); err != nil {
				return fmt.Errorf("%s: %v", w.Folder, err)
			}
			if comp {
				data = lz40Encode(data)
			}
			files = append(files, addFile{Name: w.Folder + ".nsbtx", Data: data})
			fixes = append(fixes, fix{ML.MapTabs[".nsbtx"], w.TwinMap})
		case "bnri_wall_2":
			data, comp, err := r.plainFile(base + ".nsbmd")
			if err != nil {
				return err
			}
			n, err := wallDayVertexColors(data, "bnri_wall2_bg", day)
			if err != nil {
				return fmt.Errorf("%s: %v", w.Folder, err)
			}
			if n == 0 {
				return fmt.Errorf("%s: keine Farben im Hintergrund", w.Folder)
			}
			if comp {
				data = lz40Encode(data)
			}
			files = append(files, addFile{Name: w.Folder + ".nsbmd", Data: data})
			fixes = append(fixes, fix{ML.MapTabs[".nsbmd"], w.TwinMap})
		}
	}
	ids := r.AddDir(wallAfterEndDir, files)
	for i, f := range fixes {
		le.PutUint32(ov0[f.tab+4*f.mapNr:], uint32(ids[i]-mapFileFidBase))
	}
	if err := mapbookTwins(ov0); err != nil {
		return err
	}
	if err := zoneTwins(ov0); err != nil {
		return err
	}
	if err := r.setOverlay(0, ov0); err != nil {
		return err
	}
	// the ways between the three maps lead to the twins after the end
	// (the overlays are shared by a wall area and its twin)
	for _, a := range wallAreas {
		ovl, _, err := r.ddAreaRow(a)
		if err != nil {
			return err
		}
		n, err := r.redirectAfterEnd(ovl, wallTwinOf)
		if err != nil {
			return fmt.Errorf("Gebiet %d: %v", a, err)
		}
		logf("Endlose Mauer: Gebiet %d, %d Ausgänge führen nach dem Ende zu den Gebieten bei Tag", a, n)
	}
	for _, w := range wallTwins {
		logf("Endlose Mauer: %s bei Tag nach dem Ende (Gebiet %d, Karte %d)", w.Folder, w.Twin, w.TwinMap)
	}
	return nil
}

// The top screen's map of an area comes from a table in overlay 0 (EU
// 0x21cf718, US 0x21cf570; 16-byte rows: area, entrance or -1, map page,
// kind, x, z; end: area 0x1d0). It is read in two ways: by area (the first
// row of the area whose entrance is -1 or the one asked for) and by page
// (every row of a page, its points on the map). An area without a row shows
// the world map. The twins get the rows of their wall areas. The table has
// no room to grow, so they go where a row changes neither way of reading:
// a copy of an earlier row (unreachable by area, the same point again on
// its page), or a row for one entrance whose next row for the same area
// catches it with the same page and point.
type mbRow struct {
	off      int
	key, ent int16
	payload  []byte // page, kind, x, z
	raw      []byte
}

func mapbookTable(ov0 []byte) ([]mbRow, error) {
	ok := func(o int) bool {
		if o < 0 || o+16 > len(ov0) {
			return false
		}
		key, ent := int16(le.Uint16(ov0[o:])), int16(le.Uint16(ov0[o+2:]))
		page, kind := int16(le.Uint16(ov0[o+4:])), int16(le.Uint16(ov0[o+6:]))
		return key >= 0 && key < areaRows && ent >= -1 && page >= 0 && page <= 0x1da && kind >= 0 && kind <= 3
	}
	// a row of the first wall area (366, any entrance)
	i := -1
	for o := 0; o+16 <= len(ov0); o += 4 {
		if le.Uint16(ov0[o:]) == uint16(wallTwins[0].Area) && le.Uint16(ov0[o+2:]) == 0xffff && ok(o) && ok(o+16) && ok(o-16) {
			i = o
			break
		}
	}
	if i < 0 {
		return nil, errors.New("Oberkarten-Tabelle nicht gefunden")
	}
	// the start: the furthest row back that the code points at
	start := -1
	for o := i; ok(o); o -= 16 {
		addr := ML.Ov0Base + uint32(o)
		for p := 0; p+4 <= len(ov0); p += 4 {
			if le.Uint32(ov0[p:]) == addr {
				start = o
				break
			}
		}
	}
	if start < 0 {
		return nil, errors.New("Anfang der Oberkarten-Tabelle nicht gefunden")
	}
	var rows []mbRow
	for o := start; ; o += 16 {
		if o+16 > len(ov0) {
			return nil, errors.New("Ende der Oberkarten-Tabelle nicht gefunden")
		}
		key := int16(le.Uint16(ov0[o:]))
		if key == areaRows { // 0x1d0
			break
		}
		rows = append(rows, mbRow{o, key, int16(le.Uint16(ov0[o+2:])), ov0[o+4 : o+16], ov0[o : o+16]})
	}
	return rows, nil
}

// mapbookFree: rows that can be given away (see above), dead copies first.
func mapbookFree(rows []mbRow) []int {
	var dead, spare []int
	for i, r := range rows {
		for j := 0; j < i; j++ {
			q := rows[j]
			if q.key == r.key && (q.ent == -1 || q.ent == r.ent) {
				if bytes.Equal(q.raw, r.raw) {
					dead = append(dead, i)
				}
				goto next
			}
		}
		if r.ent != -1 {
			for j := i + 1; j < len(rows); j++ {
				q := rows[j]
				if q.key == r.key && (q.ent == -1 || q.ent == r.ent) {
					if bytes.Equal(q.payload, r.payload) {
						spare = append(spare, i)
					}
					break
				}
			}
		}
	next:
	}
	return append(dead, spare...)
}

func mapbookTwins(ov0 []byte) error {
	rows, err := mapbookTable(ov0)
	if err != nil {
		return err
	}
	free := mapbookFree(rows)
	if len(free) < len(wallTwins) {
		return errors.New("Oberkarten-Tabelle: kein Platz für die Mauer")
	}
	for k, w := range wallTwins {
		var src []byte
		for _, r := range rows {
			if int(r.key) == w.Area && r.ent == -1 {
				src = append([]byte(nil), r.raw...)
				break
			}
		}
		if src == nil {
			return fmt.Errorf("Oberkarte von Gebiet %d nicht gefunden", w.Area)
		}
		le.PutUint16(src[0:], uint16(w.Twin))
		copy(ov0[rows[free[k]].off:], src)
	}
	return nil
}

// wallMapUsers: the areas whose row names map mapNr.
func wallMapUsers(a9 []byte, mapNr int) []int {
	var out []int
	for a := 0; a < areaRows; a++ {
		if int(le.Uint16(a9[ML.AreaTab+12*a+6:])) == mapNr {
			out = append(out, a)
		}
	}
	return out
}

// plainFile: a file of the ROM, decompressed, and whether it was compressed.
func (r *ROM) plainFile(path string) ([]byte, bool, error) {
	_, data, comp, ok := r.loadPlain(path)
	if !ok {
		return nil, false, fmt.Errorf("%s fehlt", path)
	}
	return data, comp, nil
}

// redirectAfterEnd: in the area overlay ovl, every exit row (action 9) to
// an area that has a twin gets a row in front of it that leads to the twin
// after the end (flag 0x711|0x4000), the rest of the row the same.
func (r *ROM) redirectAfterEnd(ovl int, twin func(int) (int, bool)) (int, error) {
	d, err := r.loadDDOverlay(ovl)
	if err != nil {
		return 0, err
	}
	ov := append([]byte(nil), d.ov...)
	for len(ov) < d.ram {
		ov = append(ov, 0)
	}
	for len(ov)%4 != 0 {
		ov = append(ov, 0)
	}
	g := int(d.getters[0]&^1 - ML.FieldBase)
	total := 0
	for _, t := range d.events {
		var rows []byte
		added := 0
		for _, o := range d.eventRows(t) {
			e := d.ov[o : o+16]
			if le.Uint16(e[10:]) == 9 {
				if tw, ok := twin(int(le.Uint16(e[12:]))); ok {
					if fl := le.Uint16(e[6:]); fl != 0 && fl != 0xffff {
						return 0, fmt.Errorf("Ausgang %d hat schon Merker %#x", le.Uint16(e[4:]), fl)
					}
					row := append([]byte(nil), e...)
					le.PutUint16(row[6:], uint16(flagAfterDD)|flagSet)
					le.PutUint16(row[12:], uint16(tw))
					rows = append(rows, row...)
					added++
				}
			}
			rows = append(rows, e...)
		}
		if added == 0 {
			continue
		}
		nt := ML.FieldBase + uint32(len(ov))
		ov = append(ov, rows...)
		ov = append(ov, 0xff, 0xff, 0xff, 0xff, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
		done := 0
		for o := g &^ 3; o+4 <= len(d.ov) && o < g+0x240; o += 4 {
			if le.Uint32(ov[o:]) == t {
				le.PutUint32(ov[o:], nt)
				done++
			}
		}
		if done == 0 {
			return 0, errors.New("Tabelle der Ausgänge nicht gefunden")
		}
		total += added
	}
	if total == 0 {
		return 0, nil
	}
	return total, r.setOverlay(ovl, ov)
}

// skyPair: the game's own sky of Belinsk (brfn_town_2_b) in daylight
// (sky01) and under the eclipse (sky02), one colour per row (top to
// horizon). The same gradient in both: it is how the game itself turns its
// eclipse sky into the normal one.
type skyPair struct {
	day, ecl []color.NRGBA
}

func (r *ROM) daySky() (*skyPair, error) {
	data, _, err := r.plainFile("mapdata/flmap/brfn_town_2_b/brfn_town_2_b.nsbtx")
	if err != nil {
		return nil, err
	}
	t0 := bytes.Index(data, []byte("TEX0"))
	if t0 < 0 {
		return nil, errors.New("Himmel von Belinsk: keine Texturen")
	}
	texs, pals := decodeTEX0(data[t0:])
	col := func(name string) ([]color.NRGBA, error) {
		f := texs[name]
		var pal []byte
		for _, p := range []string{name + "_pl", name} {
			if pals[p] != nil {
				pal = pals[p]
			}
		}
		if f == nil || pal == nil {
			return nil, fmt.Errorf("Himmel von Belinsk: %s fehlt", name)
		}
		im := f(pal)
		out := make([]color.NRGBA, im.h)
		for y := range out {
			out[y] = im.pix[y*im.w+im.w/2]
		}
		return out, nil
	}
	p := &skyPair{}
	if p.day, err = col("sky01"); err != nil {
		return nil, err
	}
	if p.ecl, err = col("sky02"); err != nil {
		return nil, err
	}
	if len(p.day) != len(p.ecl) || len(p.day) < 8 {
		return nil, errors.New("Himmel von Belinsk: Verläufe passen nicht")
	}
	return p, nil
}

// at: the daylight sky at t (0 = top, 1 = horizon).
func (p *skyPair) at(t float64) color.NRGBA {
	i := int(math.Round(clampf01(t) * float64(len(p.day)-1)))
	return p.day[i]
}

// dayOf: the daylight colour of an eclipse sky colour: the row of the
// eclipse gradient closest in brightness, read in the daylight gradient.
func (p *skyPair) dayOf(c color.NRGBA) color.NRGBA {
	l := lum(c)
	best, bd := 0, math.Inf(1)
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, e := range p.ecl {
		lo, hi = math.Min(lo, lum(e)), math.Max(hi, lum(e))
	}
	l = math.Max(lo, math.Min(hi, l))
	for i, e := range p.ecl {
		if d := math.Abs(lum(e) - l); d < bd {
			best, bd = i, d
		}
	}
	return p.day[best]
}

func lum(c color.NRGBA) float64 { return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B) }

func clampf01(v float64) float64 { return math.Max(0, math.Min(1, v)) }

func smoothstep(a, b, x float64) float64 {
	t := clampf01((x - a) / (b - a))
	return t * t * (3 - 2*t)
}

func rgbToHSV(c color.NRGBA) (h, s, v float64) {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	mx, mn := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	v = mx
	if mx == 0 {
		return 0, 0, 0
	}
	s = (mx - mn) / mx
	if mx == mn {
		return 0, s, v
	}
	switch mx {
	case r:
		h = (g - b) / (mx - mn)
	case g:
		h = 2 + (b-r)/(mx-mn)
	default:
		h = 4 + (r-g)/(mx-mn)
	}
	h *= 60
	if h < 0 {
		h += 360
	}
	return h, s, v
}

func hsvToRGB(h, s, v float64) [3]float64 {
	h = math.Mod(h, 360) / 60
	i := math.Floor(h)
	f := h - i
	p, q, t := v*(1-s), v*(1-s*f), v*(1-s*(1-f))
	var r, g, b float64
	switch int(i) {
	case 0:
		r, g, b = v, t, p
	case 1:
		r, g, b = q, v, p
	case 2:
		r, g, b = p, v, t
	case 3:
		r, g, b = p, q, v
	case 4:
		r, g, b = t, p, v
	default:
		r, g, b = v, p, q
	}
	return [3]float64{r * 255, g * 255, b * 255}
}

// The ground of the backdrops in daylight: the brightness of the eclipse
// picture lifted (v0 + vg·v), land in a light earth tone, the sea blue
// (wallLand, wallSea: hue in degrees, saturation).
const (
	wallV0, wallVG       = 0.15, 1.55
	wallLandH, wallLandS = 32.0, 0.28
	wallSeaH, wallSeaS   = 212.0, 0.55
	wallSeaV             = 1.05
)

// wallDaylight turns the eclipse backdrops of a wall map's textures (an
// uncompressed .nsbtx) into daylight. Each picture is worked on pixel by
// pixel and then put back into its own palette size and format.
//   - bnri_wall_3, bg1a-bg2b: the panorama, its four pictures side by side
//     (in this order) and worked on as one, so they meet without seams. Its
//     sky (violet, saturated) becomes Belinsk's daylight gradient by
//     brightness; the land becomes earth, the sea blue (told apart by hue,
//     softened over a few pixels), and the ice of the eclipse on the sea is
//     gone (see wallIceGone).
//   - bnri_wall_3, bolt: the eclipse's purple lightning, made transparent.
func wallDaylight(data []byte, folder string, day *skyPair) error {
	infos := listTextures(data, nil)
	byName := map[string]TexInfo{}
	for _, ti := range infos {
		byName[ti.Name] = ti
	}
	t0 := bytes.Index(data, []byte("TEX0"))
	if t0 < 0 {
		return errors.New("keine Texturen")
	}
	load := func(name string) (TexInfo, []color.NRGBA, error) {
		ti, ok := byName[name]
		if !ok {
			return ti, nil, fmt.Errorf("Textur %s fehlt", name)
		}
		texs, pals := decodeTEX0(data[t0:])
		im := texs[name](pals[ti.Palette])
		if im == nil || im.w != ti.W || im.h != ti.H {
			return ti, nil, fmt.Errorf("Textur %s nicht lesbar", name)
		}
		return ti, append([]color.NRGBA(nil), im.pix...), nil
	}
	store := func(ti TexInfo, px []color.NRGBA) error {
		return putTexturePixels(data, ti, px)
	}
	switch folder {
	case "bnri_wall_3":
		names := []string{"bg1a", "bg1b", "bg2a", "bg2b"}
		var tis []TexInfo
		var pxs [][]color.NRGBA
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, n := range names {
			ti, px, err := load(n)
			if err != nil {
				return err
			}
			tis, pxs = append(tis, ti), append(pxs, px)
			for _, c := range px {
				h, s, v := rgbToHSV(c)
				if panoSky(h, s, v) > 0.5 {
					lo, hi = math.Min(lo, v), math.Max(hi, v)
				}
			}
		}
		if !(hi > lo) {
			return errors.New("kein Himmel im Panorama")
		}
		// the four pictures side by side, as the panorama shows them, so that
		// nothing changes at a picture's edge
		w, h := 0, tis[0].H
		for _, ti := range tis {
			if ti.H != h {
				return errors.New("Panorama-Bilder verschieden hoch")
			}
			w += ti.W
		}
		strip := make([]color.NRGBA, w*h)
		for i, x0 := 0, 0; i < len(tis); x0, i = x0+tis[i].W, i+1 {
			for y := 0; y < h; y++ {
				copy(strip[y*w+x0:], pxs[i][y*tis[i].W:(y+1)*tis[i].W])
			}
		}
		strip = wallPanorama(strip, w, h, lo, hi, day)
		for i, x0 := 0, 0; i < len(tis); x0, i = x0+tis[i].W, i+1 {
			px := make([]color.NRGBA, tis[i].W*h)
			for y := 0; y < h; y++ {
				copy(px[y*tis[i].W:], strip[y*w+x0:y*w+x0+tis[i].W])
			}
			if err := store(tis[i], px); err != nil {
				return err
			}
		}
		// the lightning: every texel transparent (A3I5: alpha in the top 3 bits)
		ti, ok := byName["bolt"]
		if !ok || ti.Format != 1 {
			return errors.New("Blitz-Textur fehlt")
		}
		off := t0 + int(le.Uint32(data[t0+0x14:])) + int(ti.param&0xFFFF)<<3
		for i := 0; i < ti.W*ti.H; i++ {
			data[off+i] &= 0x1F
		}
		return nil
	}
	return fmt.Errorf("keine Tageskarte für %s", folder)
}

func panoSky(h, s, v float64) float64 {
	return smoothstep(258, 268, h) * smoothstep(0.6, 0.8, s) * smoothstep(0.35, 0.5, v)
}

// wallGround: the daylight colour of a ground pixel (land weight wl, 1 =
// land, 0 = sea).
func wallGround(s, v, wl float64) [3]float64 {
	V := clampf01(wallV0 + wallVG*v)
	land := hsvToRGB(wallLandH, wallLandS*(1-0.3*(1-s)), V)
	sea := hsvToRGB(wallSeaH, wallSeaS, clampf01(V*wallSeaV))
	var out [3]float64
	for k := range out {
		out[k] = land[k]*wl + sea[k]*(1-wl)
	}
	return out
}

func rgbOf(c color.NRGBA) [3]float64 {
	return [3]float64{float64(c.R), float64(c.G), float64(c.B)}
}

func mix(a [3]float64, b color.NRGBA, w float64) color.NRGBA {
	c := [3]float64{float64(b.R), float64(b.G), float64(b.B)}
	var o [3]uint8
	for k := range o {
		o[k] = uint8(math.Round(math.Max(0, math.Min(255, a[k]*(1-w)+c[k]*w))))
	}
	return color.NRGBA{o[0], o[1], o[2], 255}
}

// The ice of the eclipse: after the end the sea of the panorama is free of
// it. In the eclipse picture the floes on the sea (and the pale rims around
// them) are grey-blue: much less saturated than the deep blue sea around
// them, of the same hue. In daylight they are gone: their texels, with the
// rims and shaded sides around them, take the open sea beside them
// (wallSeaFill), so the waves and the shading by distance go on without a
// patch. The land stays land: pale patches held by the land (the rims of its
// coasts, the headland's shore) and the pale shade of the hills become
// earth. A single pale sparkle of the sea stays. Specks of the land's hue on
// the sea go too (wallLandSpecks), and the coast where the sea takes over
// fades from land to sea as the rest of it does (wallCoastFill).
//
// A pale texel is ice when it has sea around it (within wallIceSeaR texels)
// or when the floes' own colour (pale, of the sea's hue, lit; see wallFloeV)
// is common among the solid texels around it (not sky, not the deep blue
// sea; within wallFloeR): in the ROM's pictures 25 to 80 in 100 of a floe's
// texels, at most 4 of the land's. That finds the big floes too, whose
// middles are far from the sea and whose shaded parts have, texel by texel,
// the very colours of the land (its deeper violet, and the palette's 5-bit
// steps make a pale texel's hue jump into the land's). The dark texels of
// the fade at the bottom (darker than wallFadeV1) tell nothing; they go with
// the texel above them, and in daylight the fade is one smooth band
// (wallFadeGround). The rims the land holds blend into the sea over two
// texels, so the squares their parts are made of do not show (the
// headland's inner bay).
const (
	wallIceSeaR                   = 8
	wallFloeR                     = 6
	wallFloeV                     = 0.2        // the floes' colour: lit enough for its hue to tell
	wallFloeSolid                 = 0.3        // and enough solid texels around
	wallFloeLo, wallFloeHi        = 0.08, 0.18 // share of the floes' colour: land below, ice above
	wallFadeV1                    = 0.16
	wallIceHeld, wallIceHeldMin   = 0.1, 3  // see wallIceParts
	wallIceWeak                   = 0.15    // ice at a floe's edge, which goes with it
	wallFloeGrow, wallFloeSide    = 2, 4    // what goes around a floe, and below it (its side)
	wallLandOff                   = 3       // open sea: this far from the land
	wallSpeckMax, wallSpeckSea    = 24, 0.3 // see wallLandSpecks
	wallFillSoft, wallCoastR      = 2, 3    // see wallCoastFill
	wallCoastNear                 = 0.1
	wallOpenR, wallPaleS          = 4, 0.56 // open water around, and pale, for the faint floes
	wallOpenShare                 = 0.2
	wallFadeSmooth, wallFadeBlend = 8, 0.08 // see wallFadeGround
)

func wallPanorama(px []color.NRGBA, w, h int, lo, hi float64, day *skyPair) []color.NRGBA {
	n := len(px)
	H, S, V := make([]float64, n), make([]float64, n), make([]float64, n)
	for i, c := range px {
		H[i], S[i], V[i] = rgbToHSV(c)
	}
	floe := wallFloes(H, S, V, w, h)
	land := make([]float64, n)
	for i := range px {
		land[i] = smoothstep(244, 254, H[i]) * (1 - floe[i])
	}
	specks := wallLandSpecks(land, H, S, V, w, h)
	land = boxBlur(land, w, h, 2)
	// pale (floe, rim or shade) and deep blue (sea) texels off the land
	pale, sea := make([]float64, n), make([]float64, n)
	for i := range px {
		pale[i] = math.Max((1-land[i])*(1-smoothstep(0.44, 0.62, S[i])), floe[i])
		sea[i] = (1 - land[i]) * smoothstep(0.55, 0.65, S[i])
	}
	patch, near := boxBlur(pale, w, h, 2), boxBlur(sea, w, h, wallIceSeaR)
	ice, shade := make([]float64, n), make([]float64, n)
	for i := range px {
		p := math.Max(smoothstep(0.3, 0.6, patch[i])*pale[i], floe[i])
		q := math.Max(smoothstep(0.08, 0.22, near[i]), floe[i])
		ice[i], shade[i] = p*q, p*(1-q)
	}
	free, held := wallIceParts(ice, land, H, S, V, w, h)
	gone, open := wallIceGone(free, held, ice, land, sea, shade, specks, H, S, V, w, h)
	shade, held = boxBlur(shade, w, h, 1), boxBlur(held, w, h, 2)
	out, eff := make([]color.NRGBA, n), make([]float64, n)
	for i, c := range px {
		ws := panoSky(H[i], S[i], V[i])
		sky := day.at((V[i] - lo) / (hi - lo))
		o := mix(wallGround(S[i], V[i], land[i]), sky, ws)
		lift := math.Max(shade[i], held[i]) * (1 - ws)
		o = mix(wallGround(S[i], V[i], 1), o, 1-lift)
		o.A = c.A
		out[i] = o
		eff[i] = land[i] + (1-land[i])*lift
	}
	out, fill := wallCoastFill(out, gone, specks, land, held, open, w, h)
	for i := range eff {
		eff[i] *= 1 - fill.w[i]
	}
	return wallFadeGround(out, fill, eff, S, V, w, h)
}

// wallFadeGround draws the dark fade at the bottom of the panorama as one
// smooth band. Its texels are too dark for their hue to tell land from sea,
// and what goes with the texel above them (the floes, the rims the land
// holds) went down in columns: in daylight the fade below the headland's
// inner bay came out in blocks of land and sea side by side. The fade of a
// column is the run of texels at its bottom darker than wallFadeV1 +
// wallFadeBlend. Its texels keep their own darkness and take the land weight
// (eff: how much of the land's colour a texel got, 0 = sea, 1 = land) of the
// last texel above the run, smoothed along the row over wallFadeSmooth
// texels on either side. Their sea is the open sea the floes' fill gave
// them, where it found some, so a floe's fade stays sea. The darker the
// texel, the more of the band it takes, all of it below wallFadeV1: the
// run's top, which differs from column to column, shows no edge.
func wallFadeGround(out []color.NRGBA, fill wallFill, eff, S, V []float64, w, h int) []color.NRGBA {
	top := make([]int, w) // the first row of the fade in each column
	for x := 0; x < w; x++ {
		top[x] = h
		for y := h - 1; y >= 0 && V[y*w+x] < wallFadeV1+wallFadeBlend; y-- {
			top[x] = y
		}
	}
	mid := append([]int(nil), top...)
	sort.Ints(mid)
	edge := make([]float64, w) // the land weight just above it
	for x := 0; x < w; x++ {
		// a bright texel in the fade (the lightning's streak) ends a
		// column's run early: there the fade starts where it starts in
		// most columns (the streak, bright, keeps its own colour)
		top[x] = min(top[x], mid[w/2])
		edge[x] = eff[max(top[x]-1, 0)*w+x]
	}
	for x := 0; x < w; x++ {
		sum, k := 0.0, 0.0
		for d := -wallFadeSmooth; d <= wallFadeSmooth; d++ {
			if xx := x + d; xx >= 0 && xx < w {
				sum += edge[xx]
				k++
			}
		}
		lw := sum / k
		for y := top[x]; y < h; y++ {
			i := y*w + x
			sea := wallGround(S[i], V[i], 0)
			if fill.took[i] {
				sea = rgbOf(mix(sea, fill.sea[i], fill.w[i]))
			}
			land, band := wallGround(S[i], V[i], 1), [3]float64{}
			for k := range band {
				band[k] = sea[k]*(1-lw) + land[k]*lw
			}
			a := 1 - smoothstep(wallFadeV1, wallFadeV1+wallFadeBlend, V[i])
			c := out[i]
			out[i] = mix(band, c, 1-a)
			out[i].A = c.A
		}
	}
	return out
}

// wallCoastFill paints the gone texels and the specks with the open sea
// beside them (wallSeaFill). Where that sea meets the land (its land weight
// or the pale shallows the land holds within wallCoastR texels), the fill
// fades in over wallFillSoft texels on either side of its edge, as the
// untouched coast fades from land to sea: a hard edge there followed the
// squares that gone grows by, and the coast came out stair-stepped. Out on
// the open sea the fill stays as it is, so nothing of a floe shows through.
// A speck takes the sea out there only; near the coast (a narrow channel
// between the land) it is no land any more and fades with the coast.
// Besides the picture it returns the fill (see wallFill).
func wallCoastFill(out []color.NRGBA, gone, specks, land, held []float64, open []bool, w, h int) ([]color.NRGBA, wallFill) {
	n := len(out)
	solid := make([]float64, n)
	for i := range solid {
		solid[i] = math.Max(land[i], held[i])
	}
	fw, coast := boxBlur(gone, w, h, wallFillSoft), boxBlur(solid, w, h, wallCoastR)
	region := make([]float64, n)
	for i := range fw {
		near := smoothstep(0, wallCoastNear, coast[i])
		fw[i] = gone[i] + (fw[i]-gone[i])*near
		fw[i] = math.Max(fw[i], specks[i]*(1-near))
		region[i] = math.Ceil(fw[i])
	}
	filled := append([]color.NRGBA(nil), out...)
	took := wallSeaFill(filled, region, open, w, h)
	tookSpeck := wallSeaFill(filled, specks, open, w, h) // on their own: a speck joins no patch
	for i, c := range out {
		if fw[i] > 0 {
			out[i] = mix([3]float64{float64(c.R), float64(c.G), float64(c.B)}, filled[i], fw[i])
			out[i].A = c.A
		}
	}
	for i := range took {
		took[i] = took[i] || tookSpeck[i]
	}
	return out, wallFill{sea: filled, took: took, w: fw}
}

// wallFill: what wallCoastFill gave each texel: the open sea it took (sea,
// where took is set) and how much of it (w, 0 to 1).
type wallFill struct {
	sea  []color.NRGBA
	took []bool
	w    []float64
}

// wallLandSpecks: the specks of the land's hue on the sea. The palette's
// 5-bit steps make single texels of the sea (and of its pale floes) jump into
// the land's hue; in daylight they came out as sand-coloured specks in the
// water. A connected part of land texels (raw land above one half, 8
// neighbours) is a speck when it has at most wallSpeckMax texels and the
// texels around it are sea: none is sky, the fade or off the picture, and at
// least wallSpeckSea of them are the deep blue sea. An island or a rock is
// bigger, and the land's own shades of other hues have no deep sea around
// them. The specks' raw land becomes 0 (it is changed in place); the result
// marks them, for the sea to take them over.
func wallLandSpecks(raw, H, S, V []float64, w, h int) []float64 {
	n := len(raw)
	speck := make([]float64, n)
	seen := make([]bool, n)
	for start := range n {
		if seen[start] || raw[start] <= 0.5 {
			continue
		}
		part := []int{start}
		seen[start] = true
		closed := true
		ring := map[int]bool{}
		nSea := 0
		for k := 0; k < len(part); k++ {
			i := part[k]
			x, y := i%w, i/w
			for _, d := range [8][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
				xx, yy := x+d[0], y+d[1]
				if xx < 0 || yy < 0 || xx >= w || yy >= h {
					closed = false
					continue
				}
				j := yy*w + xx
				if raw[j] > 0.5 {
					if !seen[j] {
						seen[j] = true
						part = append(part, j)
					}
					continue
				}
				if ring[j] {
					continue
				}
				ring[j] = true
				if S[j] >= 0.55 && H[j] < 248 {
					nSea++
				}
				if V[j] < wallFadeV1 || panoSky(H[j], S[j], V[j]) > 0.5 {
					closed = false
				}
			}
		}
		if !closed || len(part) > wallSpeckMax || float64(nSea) < wallSpeckSea*float64(len(ring)) {
			continue
		}
		for _, i := range part {
			raw[i], speck[i] = 0, 1
		}
	}
	return speck
}

// wallIceGone: the texels the sea takes over (gone) and those it is taken
// from (open). Gone are the floes (free), the ice at their edges, the faint
// floes of the far sea (pale texels in open water: wallOpenShare of the
// texels within wallOpenR are deep blue sea; of a hue
// between the sea's and the land's: their violet, 249 to 251, is below the
// land's, hence land2, where a speck of the land's hue on the sea, see
// wallLandSpecks, is no land), and around them wallFloeGrow texels and their
// shaded sides below, but never a texel next to the land, and the fade below
// them. Open is the deep blue sea at least wallLandOff texels from the land
// and from what the land holds.
func wallIceGone(free, held, ice, land, sea, shade, specks, H, S, V []float64, w, h int) (gone []float64, open []bool) {
	n := len(free)
	sky := func(i int) bool { return panoSky(H[i], S[i], V[i]) > 0.5 }
	solidLand, land2, other, deep := make([]float64, n), make([]float64, n), make([]float64, n), make([]float64, n)
	for i := range n {
		if sea[i] > 0.5 {
			deep[i] = 1
		}
		if V[i] < wallFadeV1 || sky(i) {
			continue
		}
		if land[i] > 0.8 || H[i] >= 250 && S[i] >= 0.4 {
			solidLand[i] = 1
		}
		if specks[i] == 0 && (land[i] > 0.8 || H[i] >= 253 && S[i] >= 0.4) {
			land2[i] = 1
		}
		if sea[i] <= 0.5 && S[i] < wallPaleS {
			other[i] = 1
		}
	}
	nearHeld, nearFree := boxBlur(held, w, h, wallFloeGrow), boxBlur(free, w, h, 2*wallFloeGrow)
	nearLand, nearLand2 := boxBlur(solidLand, w, h, wallLandOff), boxBlur(land2, w, h, wallLandOff)
	nextToLand := boxBlur(solidLand, w, h, 1)
	blob, water := boxBlur(other, w, h, 1), boxBlur(deep, w, h, wallOpenR)
	core := append([]float64(nil), free...)
	for i := range n {
		if nearHeld[i] > 0 || V[i] < wallFadeV1 {
			continue
		}
		edge := ice[i] > wallIceWeak && nearFree[i] > 0
		faint := other[i] > 0 && blob[i] >= 3.0/9 && nearLand2[i] == 0 && water[i] >= wallOpenShare // not a lone sparkle
		if edge || faint {
			core[i] = 1
		}
	}
	gone = boxBlur(core, w, h, wallFloeGrow)
	for i := range gone {
		gone[i] = math.Ceil(gone[i])
	}
	for y := h - 1; y >= 0; y-- { // the shaded side below a floe
		for x := 0; x < w; x++ {
			for k := 1; k <= wallFloeSide && gone[y*w+x] == 0; k++ {
				if y-k >= 0 && gone[(y-k)*w+x] == 1 && ice[(y-k)*w+x] > 0 {
					gone[y*w+x] = 2
				}
			}
		}
	}
	for i := range gone {
		gone[i] = math.Min(gone[i], 1)
		if core[i] == 0 && nextToLand[i] > 0 {
			gone[i] = 0
		}
	}
	for i := w; i < n; i++ {
		if V[i] < wallFadeV1 && gone[i-w] > 0 {
			gone[i] = 1
		}
	}
	open = make([]bool, n)
	for i := range n {
		open[i] = gone[i] == 0 && sea[i] > 0.5 && land[i] < 0.1 && shade[i] < 0.3 &&
			nearHeld[i] == 0 && nearLand[i] == 0 && !sky(i)
	}
	return gone, open
}

// wallFloes: how much each texel of the panorama is part of a floe, 0 to 1
// (see wallFloeR). The deep blue sea is saturated and below the land's hue
// (248).
func wallFloes(H, S, V []float64, w, h int) []float64 {
	n := len(H)
	solid, own := make([]float64, n), make([]float64, n)
	for i := range n {
		if V[i] >= wallFadeV1 && panoSky(H[i], S[i], V[i]) <= 0.5 && !(S[i] >= 0.5 && H[i] < 248) {
			solid[i] = 1
			if S[i] < 0.5 && H[i] < 248 && V[i] >= wallFloeV {
				own[i] = 1
			}
		}
	}
	ns, no := boxBlur(solid, w, h, wallFloeR), boxBlur(own, w, h, wallFloeR)
	floe := make([]float64, n)
	for i := range n {
		if solid[i] > 0 && ns[i] >= wallFloeSolid {
			floe[i] = smoothstep(wallFloeLo, wallFloeHi, no[i]/ns[i])
		}
	}
	// the fade below a floe
	for i := w; i < n; i++ {
		if V[i] < wallFadeV1 {
			floe[i] = floe[i-w]
		}
	}
	return floe
}

// wallIceParts splits the panorama's ice (weight above one half) into its
// connected parts (4 neighbours) and tells them apart by what is around them:
// a part with sea around it is a floe and goes (free, 1 for its texels and
// the texel around them), a part held by the land (a rim of the coast, the
// headland's shore) becomes land (held). Around a part, the texels brighter
// than the fade and not sky count, each as land (the land's hue, 250 and
// above, saturated) or as sea; a part is held when its land is at least
// wallIceHeld of its sea.
func wallIceParts(ice, land, H, S, V []float64, w, h int) (free, held []float64) {
	n := len(ice)
	free, held = make([]float64, n), make([]float64, n)
	seen := make([]bool, n)
	in := func(i int) bool { return ice[i] > 0.5 && V[i] >= wallFadeV1 }
	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for start := range n {
		if seen[start] || !in(start) {
			continue
		}
		part := []int{start}
		seen[start] = true
		edge := map[int]bool{}
		landN, seaN := 0, 0
		for k := 0; k < len(part); k++ {
			i := part[k]
			x, y := i%w, i/w
			for _, d := range dirs {
				xx, yy := x+d[0], y+d[1]
				if xx < 0 || yy < 0 || xx >= w || yy >= h {
					continue
				}
				j := yy*w + xx
				if in(j) {
					if !seen[j] {
						seen[j] = true
						part = append(part, j)
					}
					continue
				}
				if edge[j] {
					continue
				}
				edge[j] = true
				if V[j] < wallFadeV1 || panoSky(H[j], S[j], V[j]) > 0.5 {
					continue
				}
				if land[j] > 0.8 || H[j] >= 250 && S[j] >= 0.4 {
					landN++
				} else {
					seaN++
				}
			}
		}
		if landN >= wallIceHeldMin && float64(landN) >= wallIceHeld*float64(seaN) {
			for _, i := range part {
				held[i] = 1
			}
			continue
		}
		for _, i := range part {
			free[i] = 1
		}
		for j := range edge {
			free[j] = 1
		}
	}
	// the fade below goes with the texel above it
	for i := w; i < n; i++ {
		if V[i] < wallFadeV1 {
			free[i] = math.Max(free[i], free[i-w])
			held[i] = math.Max(held[i], held[i-w])
		}
	}
	return free, held
}

// wallSeaFill paints the texels marked in fill with the open sea beside
// them, as a stamp: each connected patch of them takes the sea in the same
// rows, one patch's width to its left (or right, or further), the same shift
// for all its rows, so the sea's waves and its shading by distance go on
// through it as they are; where no open sea is found that way, the nearest
// open sea of the row. It returns the texels that found open sea.
func wallSeaFill(out []color.NRGBA, fill []float64, open []bool, w, h int) []bool {
	src := append([]color.NRGBA(nil), out...)
	took := make([]bool, len(out))
	good := func(x, y int) bool { return x >= 0 && x < w && open[y*w+x] }
	seen := make([]bool, len(fill))
	for start := range fill {
		if seen[start] || fill[start] == 0 {
			continue
		}
		patch := []int{start}
		seen[start] = true
		x0, x1 := w, -1
		for k := 0; k < len(patch); k++ {
			i := patch[k]
			x, y := i%w, i/w
			x0, x1 = min(x0, x), max(x1, x)
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				xx, yy := x+d[0], y+d[1]
				if xx < 0 || yy < 0 || xx >= w || yy >= h {
					continue
				}
				if j := yy*w + xx; !seen[j] && fill[j] != 0 {
					seen[j] = true
					patch = append(patch, j)
				}
			}
		}
		shift := x1 - x0 + 1
		for _, i := range patch {
			x, y := i%w, i/w
			from := -1
			for k := 1; k*shift < w && from < 0; k++ {
				if good(x-k*shift, y) {
					from = x - k*shift
				} else if good(x+k*shift, y) {
					from = x + k*shift
				}
			}
			for k := 1; k < w && from < 0; k++ {
				if good(x-k, y) {
					from = x - k
				} else if good(x+k, y) {
					from = x + k
				}
			}
			if from >= 0 {
				a := out[i].A
				out[i] = src[y*w+from]
				out[i].A = a
				took[i] = true
			}
		}
	}
	return took
}

func boxBlur(m []float64, w, h, r int) []float64 {
	out := make([]float64, len(m))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sum, n := 0.0, 0.0
			for dy := -r; dy <= r; dy++ {
				for dx := -r; dx <= r; dx++ {
					xx, yy := min(max(x+dx, 0), w-1), min(max(y+dy, 0), h-1)
					sum += m[yy*w+xx]
					n++
				}
			}
			out[y*w+x] = sum / n
		}
	}
	return out
}

const texPaletteRounds = 8

// refinePalette moves each palette colour to the mean of the opaque texels
// that use it and gives every texel its nearest colour again, rounds times.
func refinePalette(px, pal []color.NRGBA, idx []int, rounds int) ([]color.NRGBA, []int) {
	pal = append([]color.NRGBA(nil), pal...)
	nearest := func(c color.NRGBA) int {
		best, bd := 0, math.MaxInt32
		for j, p := range pal {
			dr, dg, db := int(c.R)-int(p.R), int(c.G)-int(p.G), int(c.B)-int(p.B)
			if d := dr*dr + dg*dg + db*db; d < bd {
				best, bd = j, d
			}
		}
		return best
	}
	for ; rounds > 0; rounds-- {
		sum := make([][4]int, len(pal))
		for i, c := range px {
			if c.A >= 128 {
				s := &sum[idx[i]]
				s[0], s[1], s[2], s[3] = s[0]+int(c.R), s[1]+int(c.G), s[2]+int(c.B), s[3]+1
			}
		}
		for j, s := range sum {
			if s[3] > 0 {
				pal[j] = color.NRGBA{uint8((s[0] + s[3]/2) / s[3]), uint8((s[1] + s[3]/2) / s[3]), uint8((s[2] + s[3]/2) / s[3]), 255}
			}
		}
		for i, c := range px {
			idx[i] = nearest(c)
		}
	}
	return pal, idx
}

// putTexturePixels writes px into the texture ti of data (palette formats:
// a new palette of the texture's own size and new indices). The median cut's
// palette is refined by a few rounds of moving each colour to the mean of
// its texels (k-means): the cut gives a small area of its own colours, like
// the ice floes' shades of blue, too few entries and greys them.
func putTexturePixels(data []byte, ti TexInfo, px []color.NRGBA) error {
	if ti.Format != 3 && ti.Format != 4 {
		return fmt.Errorf("Textur %s: Format %d", ti.Name, ti.Format)
	}
	c0 := ti.param>>29&1 != 0
	reserve := 0
	if c0 {
		reserve = 1
	}
	pal, idx := quantize(px, ti.Colors-reserve)
	pal, idx = refinePalette(px, pal, idx, texPaletteRounds)
	po := ti.palOff + ti.tex0
	for i := 0; i < ti.Colors && i < ti.palLen; i++ {
		var v uint16
		if i >= reserve && i-reserve < len(pal) {
			v = to15(pal[i-reserve])
		}
		le.PutUint16(data[po+i*2:], v)
	}
	tb := data[ti.tex0:]
	off := ti.tex0 + int(le.Uint32(tb[0x14:])) + int(ti.param&0xFFFF)<<3
	n := ti.W * ti.H
	for i := 0; i < n; i++ {
		v := idx[i] + reserve
		if c0 && px[i].A < 128 {
			v = 0
		}
		if ti.Format == 4 {
			data[off+i] = byte(v)
		} else {
			if i%2 == 0 {
				data[off+i/2] = 0
			}
			data[off+i/2] |= byte(v&15) << uint(i%2*4)
		}
	}
	return nil
}

// wallDayVertexColors: the vertex colours of model name in an uncompressed
// .nsbmd, from the eclipse sky to daylight (Belinsk's pair); white stays.
// Returns how many colour commands changed.
func wallDayVertexColors(data []byte, name string, day *skyPair) (int, error) {
	bmd := findBMD(data)
	if bmd == nil {
		return 0, errors.New("kein Modell")
	}
	mdl := int(le.Uint32(bmd[0x10:]))
	var M = -1
	for _, m := range readDict(bmd, mdl+8) {
		if m.name == name {
			M = mdl + int(le.Uint32(m.data))
		}
	}
	if M < 0 {
		return 0, fmt.Errorf("Modell %s fehlt", name)
	}
	shpB := M + int(le.Uint32(bmd[M+12:]))
	pcount := map[byte]int{0x10: 1, 0x11: 0, 0x12: 1, 0x13: 1, 0x14: 1, 0x15: 0, 0x16: 16, 0x17: 12, 0x18: 16, 0x19: 12, 0x1A: 9, 0x1B: 3, 0x1C: 3, 0x20: 1, 0x21: 1, 0x22: 1, 0x23: 2, 0x24: 1, 0x25: 1, 0x26: 1, 0x27: 1, 0x28: 1, 0x29: 1, 0x2A: 1, 0x2B: 1, 0x30: 1, 0x31: 1, 0x32: 1, 0x33: 1, 0x34: 32, 0x40: 1, 0x41: 0, 0x50: 1, 0x60: 1, 0x70: 3, 0x71: 2, 0x72: 1}
	n := 0
	for _, s := range readDict(bmd, shpB) {
		so := shpB + int(le.Uint32(s.data))
		dl := so + int(le.Uint32(bmd[so+8:]))
		end := dl + int(le.Uint32(bmd[so+12:]))
		for p := dl; p+4 <= end; {
			cmds := bmd[p : p+4]
			p += 4
			for _, c := range cmds {
				if c == 0 {
					continue
				}
				k, ok := pcount[c]
				if !ok || p+4*k > end {
					return n, fmt.Errorf("Befehl %#x in %s", c, name)
				}
				if c == 0x20 {
					v := uint16(le.Uint32(bmd[p:]) & 0x7FFF)
					if v != 0x7FFF {
						d := day.dayOf(rgb15(v))
						le.PutUint32(bmd[p:], uint32(to15(d)))
						n++
					}
				}
				p += 4 * k
			}
		}
	}
	return n, nil
}

// zoneTwins puts the twins into their wall's encounter zone (85, where no
// random battle happens). The game finds an area's zone in a list in overlay
// 0 (in front of the encounter tables: a word 0x80000000|zone, then the
// areas of that zone; end 0). An area not in it gets the zone of the last
// marker, zone 0, which may roll battles. The list cannot grow, but the
// game's own group of zone 0 at its start (area 11) can go: area 11 then
// gets zone 0 as an area not in the list, the same as before. The freed
// words take the twins, after the wall's areas.
func zoneTwins(ov0 []byte) error {
	var notes []string
	encOff, start, err := detectEncounters(ov0, &notes)
	if err != nil {
		return err
	}
	var ents []uint32
	for p := start; p < encOff; p += 4 {
		ents = append(ents, le.Uint32(ov0[p:]))
	}
	n := len(ents)
	if n < 4 || ents[n-1] != 0 || ents[n-2] != 0x80000000 {
		return errors.New("Gebietsliste: Ende nicht wie erwartet")
	}
	var out []uint32
	dropped := 0
	for i := 0; i < n; i++ {
		v := ents[i]
		if v == 0x80000000 && i < n-2 {
			// a group of zone 0 before the end: its areas are in zone 0 anyway
			dropped++
			for i+1 < n && ents[i+1]&0x80000000 == 0 && ents[i+1] != 0 {
				i++
				dropped++
			}
			continue
		}
		out = append(out, v)
		if v == uint32(wallTwins[len(wallTwins)-1].Area) {
			for _, w := range wallTwins {
				out = append(out, uint32(w.Twin))
			}
		}
	}
	for len(out) < n { // spare words: the end word again
		out = append(out, 0)
	}
	if len(out) != n || dropped < len(wallTwins) {
		return fmt.Errorf("Gebietsliste: kein Platz (%d Einträge frei)", dropped)
	}
	zone := uint32(0)
	for _, v := range ents {
		if v&0x80000000 != 0 {
			zone = v &^ 0x80000000
		} else if v == uint32(wallTwins[0].Area) {
			break
		}
	}
	if zone != 85 {
		return fmt.Errorf("Endlose Mauer in Kampfgebiet %d, nicht 85", zone)
	}
	for i, v := range out {
		le.PutUint32(ov0[start+4*i:], v)
	}
	return nil
}
