package main

// Own characters for the Baukasten: a game figure as the body (shape and
// hair style), its colours changed group by group with the shading kept,
// optionally the face of another figure. The result is a new model file
// that takes a free entry of the character table.
//
// Townsfolk models carry one texture atlas (mostly 128x128, 256 colours)
// laid out the same way: the face at the top left, eyes and mouth below.

import (
	"bytes"
	"errors"
	"fmt"
	"image/color"
	"math"
	"sort"
	"strconv"
	"strings"
)

// FigDesign is one own character of a project.
type FigDesign struct {
	ID     string            `json:"id"`
	Name   string            `json:"name"`
	Base   int               `json:"base"`             // character whose model is the body
	Face   int               `json:"face,omitempty"`   // character whose face is used (0: own)
	Farben map[string]string `json:"farben,omitempty"` // colour group (index) -> new colour "#rrggbb"
	Augen  string            `json:"augen,omitempty"`  // eye colour "#rrggbb"
}

const figGroups = 9

// faceRect is the face area of the atlas (with eyes and mouth below it).
var faceRects = [][4]int{{0, 0, 30, 54}, {0, 54, 16, 84}}

type modelTex struct {
	files [][]byte
	fi    int  // file index of the texture block
	lz    bool // that file was compressed
	tp    int  // offset of TEX0 in it
	tx    *tex0
	name  string
	param uint32
	w, h  int
	fmt   int
	pal   []byte // palette data of the texture (copy)
	pix   []color.NRGBA
}

func loadModelTex(r *ROM, char int) (*modelTex, error) {
	tab, err := charTable(r)
	if err != nil {
		return nil, err
	}
	if char <= 0 || char >= len(tab) || tab[char] == mapFileFidBase {
		return nil, errors.New("unknown character " + strconv.Itoa(char))
	}
	raw := r.File(tab[char])
	files := narcFiles(raw)
	if files == nil {
		return nil, errors.New("character model is not a NARC")
	}
	m := &modelTex{files: files}
	for fi, f := range files {
		d := f
		if len(f) > 0 && f[0] == 0x40 {
			if d, err = lz40Decode(f); err != nil {
				continue
			}
		}
		tp := bytes.Index(d, []byte("TEX0"))
		if tp < 0 || bytes.Contains(d[:tp], []byte("MDL0")) {
			continue
		}
		tx, err := parseTEX0(d[tp:])
		if err != nil || len(tx.Tex.Names) == 0 || len(tx.Pal.Names) == 0 {
			continue
		}
		texs, pals := decodeTEX0(d[tp:])
		// the largest texture is the atlas
		best := ""
		for i, n := range tx.Tex.Names {
			p := le.Uint32(tx.Tex.Data[i])
			if best == "" || (8<<(p>>20&7))*(8<<(p>>23&7)) > m.w*m.h {
				best, m.param = n, p
				m.w, m.h = 8<<(p>>20&7), 8<<(p>>23&7)
			}
		}
		pn := tx.Pal.Names[0]
		for _, q := range tx.Pal.Names {
			if q == best+"_pl" {
				pn = q
			}
		}
		m.fi, m.tp, m.tx, m.name = fi, tp, tx, best
		m.fmt = int(m.param >> 26 & 7)
		m.pal = pals[pn]
		m.pix = texs[best](m.pal).pix
		m.lz = f[0] == 0x40
		m.files[fi] = d
		return m, nil
	}
	return nil, errors.New("no texture in character model")
}

func inFace(x, y int) bool {
	for _, f := range faceRects {
		if x >= f[0] && y >= f[1] && x < f[2] && y < f[3] {
			return true
		}
	}
	return false
}

// colourGroups splits the atlas colours into up to figGroups groups
// (k-means on colour, weighted by use) and returns their mean colours,
// ordered by how much of the figure they cover.
func colourGroups(pix []color.NRGBA) ([]color.NRGBA, []int) {
	// the atlas has at most 256 colours: work on those, weighted by use
	weight := map[color.NRGBA]float64{}
	total := 0.0
	for _, p := range pix {
		if p.A < 128 || int(p.R)+int(p.G)+int(p.B) < 24 {
			continue
		}
		weight[color.NRGBA{p.R, p.G, p.B, 255}]++
		total++
	}
	if total == 0 {
		return nil, nil
	}
	type wp struct {
		c [3]float64
		w float64
	}
	var pts []wp
	for c, w := range weight {
		pts = append(pts, wp{[3]float64{float64(c.R), float64(c.G), float64(c.B)}, w})
	}
	sort.Slice(pts, func(i, j int) bool {
		hi, hj := hueOf(pts[i].c), hueOf(pts[j].c)
		if hi != hj {
			return hi < hj
		}
		return pts[i].c[0]+pts[i].c[1]+pts[i].c[2] < pts[j].c[0]+pts[j].c[1]+pts[j].c[2]
	})
	// start from colours spread over the hue circle (weighted quantiles)
	k := figGroups
	cent := make([][3]float64, 0, k)
	acc, next := 0.0, 0
	for _, p := range pts {
		acc += p.w
		for next < k && acc >= total*float64(2*next+1)/float64(2*k) {
			cent = append(cent, p.c)
			next++
		}
	}
	for len(cent) < k {
		cent = append(cent, pts[len(pts)-1].c)
	}
	assign := make([]int, len(pts))
	for it := 0; it < 12; it++ {
		var sum [figGroups][4]float64
		for i, p := range pts {
			b, bd := 0, math.MaxFloat64
			for c := range cent {
				if d := colDist(p.c, cent[c]); d < bd {
					b, bd = c, d
				}
			}
			assign[i] = b
			sum[b][0] += p.c[0] * p.w
			sum[b][1] += p.c[1] * p.w
			sum[b][2] += p.c[2] * p.w
			sum[b][3] += p.w
		}
		for c := range cent {
			if sum[c][3] > 0 {
				cent[c] = [3]float64{sum[c][0] / sum[c][3], sum[c][1] / sum[c][3], sum[c][2] / sum[c][3]}
			}
		}
	}
	count := make([]float64, k)
	for i, a := range assign {
		count[a] += pts[i].w
	}
	idx := make([]int, k)
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(i, j int) bool { return count[idx[i]] > count[idx[j]] })
	var out []color.NRGBA
	var share []int
	for _, i := range idx {
		if count[i] == 0 {
			continue
		}
		c := cent[i]
		out = append(out, color.NRGBA{uint8(c[0]), uint8(c[1]), uint8(c[2]), 255})
		share = append(share, int(count[i]*100/total))
	}
	return out, share
}

func hueOf(c [3]float64) float64 {
	h, _, _ := rgbHSL(c)
	return h
}

// colDist weighs hue differences more than brightness, so shading of one
// cloth stays in one group.
func colDist(a, b [3]float64) float64 {
	ha, sa, la := rgbHSL(a)
	hb, sb, lb := rgbHSL(b)
	dh := math.Abs(ha - hb)
	if dh > 0.5 {
		dh = 1 - dh
	}
	s := math.Min(sa, sb)
	return (dh*s*4)*(dh*s*4) + (sa-sb)*(sa-sb) + (la-lb)*(la-lb)*0.6
}

func rgbHSL(c [3]float64) (h, s, l float64) {
	r, g, b := c[0]/255, c[1]/255, c[2]/255
	mx, mn := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	l = (mx + mn) / 2
	if mx == mn {
		return 0, 0, l
	}
	d := mx - mn
	if l > 0.5 {
		s = d / (2 - mx - mn)
	} else {
		s = d / (mx + mn)
	}
	switch mx {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return h / 6, s, l
}

func hslRGB(h, s, l float64) [3]float64 {
	if s == 0 {
		return [3]float64{l * 255, l * 255, l * 255}
	}
	q := l * (1 + s)
	if l >= 0.5 {
		q = l + s - l*s
	}
	p := 2*l - q
	f := func(t float64) float64 {
		t = math.Mod(t+1, 1)
		switch {
		case t < 1.0/6:
			return p + (q-p)*6*t
		case t < 0.5:
			return q
		case t < 2.0/3:
			return p + (q-p)*(2.0/3-t)*6
		}
		return p
	}
	return [3]float64{f(h+1.0/3) * 255, f(h) * 255, f(h-1.0/3) * 255}
}

func parseHexColor(s string) ([3]float64, bool) {
	s = strings.TrimPrefix(s, "#")
	if len(s) != 6 {
		return [3]float64{}, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return [3]float64{}, false
	}
	return [3]float64{float64(v >> 16 & 255), float64(v >> 8 & 255), float64(v & 255)}, true
}

// recolour moves every pixel of a group from the group colour to the new
// colour: hue and saturation of the new colour, brightness shifted by the
// same amount, so highlights and shadows stay.
//
// In the face only the groups that make up most of it change (skin, hair
// and beard): stray pixels there that happen to be near a cloth colour
// would otherwise show as spots.
func recolour(pix []color.NRGBA, w int, groups []color.NRGBA, to map[int][3]float64) {
	if len(to) == 0 {
		return
	}
	var g3 [][3]float64
	for _, g := range groups {
		g3 = append(g3, [3]float64{float64(g.R), float64(g.G), float64(g.B)})
	}
	group := func(p color.NRGBA) int {
		c := [3]float64{float64(p.R), float64(p.G), float64(p.B)}
		b, bd := 0, math.MaxFloat64
		for k, g := range g3 {
			if d := colDist(c, g); d < bd {
				b, bd = k, d
			}
		}
		return b
	}
	faceCount, faceAll := make([]int, len(g3)), 0
	for i, p := range pix {
		if inFace(i%w, i/w) && p.A >= 128 && int(p.R)+int(p.G)+int(p.B) >= 24 {
			faceCount[group(p)]++
			faceAll++
		}
	}
	for i, p := range pix {
		if p.A < 128 || int(p.R)+int(p.G)+int(p.B) < 24 {
			continue
		}
		c := [3]float64{float64(p.R), float64(p.G), float64(p.B)}
		b := group(p)
		if inFace(i%w, i/w) && faceCount[b]*100 < faceAll*12 {
			continue
		}
		t, ok := to[b]
		if !ok {
			continue
		}
		_, _, lg := rgbHSL(g3[b])
		_, sp, lp := rgbHSL(c)
		_, sg, _ := rgbHSL(g3[b])
		ht, st, lt := rgbHSL(t)
		s := st
		if sg > 0.05 {
			s = math.Min(1, st*sp/sg)
		}
		l := math.Max(0, math.Min(1, lt+(lp-lg)))
		n := hslRGB(ht, s, l)
		pix[i] = color.NRGBA{uint8(n[0]), uint8(n[1]), uint8(n[2]), p.A}
	}
}

// writeTex puts the pixels back into the texture. The palette stays as it
// is and every pixel takes its nearest colour: the game ignores a changed
// palette (many townsfolk share one 256-colour palette), so only the
// indices can carry new colours.
func (m *modelTex) writeTex() error {
	ncol := map[int]int{2: 4, 3: 16, 4: 256}[m.fmt]
	if ncol == 0 {
		return fmt.Errorf("texture format %d cannot be recoloured", m.fmt)
	}
	c0 := m.param>>29&1 != 0
	first := 0
	if c0 {
		first = 1
	}
	var pal [][3]float64
	for k := 0; k < ncol && 2*k+2 <= len(m.pal); k++ {
		c := rgb15(le.Uint16(m.pal[2*k:]))
		pal = append(pal, [3]float64{float64(c.R), float64(c.G), float64(c.B)})
	}
	cache := map[color.NRGBA]byte{}
	idx := make([]byte, len(m.pix))
	for i, p := range m.pix {
		if c0 && p.A < 128 {
			continue
		}
		q := color.NRGBA{p.R, p.G, p.B, 255}
		if v, ok := cache[q]; ok {
			idx[i] = v
			continue
		}
		b, bd := first, math.MaxFloat64
		for k := first; k < len(pal); k++ {
			dr, dg, db := float64(q.R)-pal[k][0], float64(q.G)-pal[k][1], float64(q.B)-pal[k][2]
			// eyes are more sensitive to green
			if d := dr*dr*0.3 + dg*dg*0.59 + db*db*0.11; d < bd {
				b, bd = k, d
			}
		}
		cache[q] = byte(b)
		idx[i] = byte(b)
	}
	off := int(m.param&0xFFFF) << 3
	td := m.tx.texData
	switch m.fmt {
	case 4:
		copy(td[off:], idx)
	case 3:
		for i := 0; i < len(idx); i += 2 {
			td[off+i/2] = idx[i] | idx[i+1]<<4
		}
	case 2:
		for i := 0; i < len(idx); i += 4 {
			td[off+i/4] = idx[i] | idx[i+1]<<2 | idx[i+2]<<4 | idx[i+3]<<6
		}
	}
	d := m.files[m.fi]
	nd := append(append([]byte(nil), d[:m.tp]...), m.tx.build()...)
	if m.tp >= 0x10 && string(nd[:4]) == "BTX0" {
		le.PutUint32(nd[8:], uint32(len(nd)))
	}
	// compressed (the game does not take it plain) without copies from one
	// byte back: textures are unpacked straight into video memory
	if m.lz {
		nd = lz40EncodeVRAM(nd)
	}
	m.files[m.fi] = nd
	return nil
}

// buildDesign returns the model file of an own character.
func buildDesign(r *ROM, d FigDesign) ([]byte, error) {
	m, err := loadModelTex(r, d.Base)
	if err != nil {
		return nil, err
	}
	// colour groups of the base figure (as the editor shows them)
	groups, _ := colourGroups(m.pix)
	if d.Face > 0 && d.Face != d.Base {
		f, err := loadModelTex(r, d.Face)
		if err != nil {
			return nil, err
		}
		if f.w == m.w && f.h == m.h {
			for y := 0; y < m.h; y++ {
				for x := 0; x < m.w; x++ {
					if inFace(x, y) {
						m.pix[y*m.w+x] = f.pix[y*f.w+x]
					}
				}
			}
		}
	}
	to := map[int][3]float64{}
	for k, v := range d.Farben {
		i, err := strconv.Atoi(k)
		c, ok := parseHexColor(v)
		if err == nil && ok && i >= 0 && i < len(groups) {
			to[i] = c
		}
	}
	recolour(m.pix, m.w, groups, to)
	if c, ok := parseHexColor(d.Augen); ok {
		recolourEyes(m.pix, m.w, m.h, c)
	}
	tab, _ := charTable(r)
	if err := m.writeTex(); err != nil {
		return nil, err
	}
	return narcBuild(r.File(tab[d.Base]), m.files), nil
}

// freeCharSlots are character numbers without a model, then those of the
// developers' test figures (akiko_test00, chibitest_02, male01 … female04,
// 252–263: no place of the game has them, in either release), and last
// 245–251, the tutorials' portraits (figurbild.go: a person there would
// show its own portrait in the tutorials too). Numbers below 100 are left
// out: below 8 is the party, and scenes read numbers below 100 as actor
// slots.
func freeCharSlots(r *ROM) ([]int, error) {
	tab, err := charTable(r)
	if err != nil {
		return nil, err
	}
	var out, test, tut []int
	for i, fid := range tab {
		switch {
		case i < 100:
		case fid == mapFileFidBase && i >= 245 && i <= 251:
			tut = append(tut, i)
		case fid == mapFileFidBase:
			out = append(out, i)
		case testFigure(r.Names[fid]):
			test = append(test, i)
		}
	}
	return append(append(out, test...), tut...), nil
}

// testFigure: a model of the developers' test figures.
func testFigure(path string) bool {
	n := strings.TrimSuffix(strings.TrimPrefix(path, "flmodel/"), ".narc")
	if n == "akiko_test00" || n == "chibitest_02" {
		return true
	}
	for _, p := range []string{"male0", "female0"} {
		if strings.HasPrefix(n, p) && len(n) == len(p)+1 && n[len(p)] >= '1' && n[len(p)] <= '9' {
			return true
		}
	}
	return false
}

// setCharModel points a character number at a model file.
func (r *ROM) setCharModel(char, fid int) error {
	ov0, err := r.overlay(0)
	if err != nil {
		return err
	}
	num := func(n string) uint16 { return uint16(r.ByName["flmodel/"+n+".narc"] - mapFileFidBase) }
	pat := make([]byte, 8)
	le.PutUint16(pat[2:], num("f_mut00"))
	le.PutUint16(pat[4:], num("f_caris00"))
	le.PutUint16(pat[6:], num("f_terry00"))
	p := bytes.Index(ov0, pat)
	if p < 0 {
		return errors.New("character table not found")
	}
	le.PutUint16(ov0[p+2+2*char:], uint16(fid-mapFileFidBase))
	r.SetFile(r.OvlFid[0], lz40Encode(ov0))
	return nil
}

// buildDesigns makes the model files of the project's own characters that
// stand in a town, gives each a free character number and enters that
// number in the towns' people.
func (r *ROM) buildDesigns(pr *Projekt, logf func(string, ...any)) error {
	used := map[string]bool{}
	for _, c := range pr.Staedte {
		for _, f := range c.Figuren {
			if f.Design != "" {
				used[f.Design] = true
			}
		}
	}
	for _, o := range pr.DDOrte {
		for _, f := range o.Figuren {
			if f.Design != "" {
				used[f.Design] = true
			}
		}
	}
	for d := range pr.storyDesigns() {
		used[d] = true
	}
	if len(used) == 0 {
		return nil
	}
	free, err := freeCharSlots(r)
	if err != nil {
		return err
	}
	char := map[string]int{}
	var files []addFile
	var ids []string
	for _, d := range pr.Figuren {
		if !used[d.ID] || char[d.ID] != 0 {
			continue
		}
		if len(free) == 0 {
			return errors.New("too many own characters")
		}
		b, err := buildDesign(r, d)
		if err != nil {
			return fmt.Errorf("%s: %w", d.Name, err)
		}
		char[d.ID] = free[0]
		free = free[1:]
		r.noteCharSource(char[d.ID], d.Base) // townsfolk: no portrait
		files = append(files, addFile{Name: fmt.Sprintf("f_sd_%d.narc", char[d.ID]), Data: b})
		ids = append(ids, d.ID)
		logf("  %s → Figur %d", d.Name, char[d.ID])
	}
	fids := r.AddDir("dl_figuren", files)
	for i, id := range ids {
		if err := r.setCharModel(char[id], fids[i]); err != nil {
			return err
		}
	}
	for ci := range pr.Staedte {
		for k, f := range pr.Staedte[ci].Figuren {
			if f.Design == "" {
				continue
			}
			n, ok := char[f.Design]
			if !ok {
				return fmt.Errorf("unknown own character %q", f.Design)
			}
			pr.Staedte[ci].Figuren[k].Char = n
		}
	}
	pr.storyDesignChars = append(pr.storyDesignChars, char) // story scenes (story.go)
	for oi := range pr.DDOrte {
		for k, f := range pr.DDOrte[oi].Figuren {
			if f.Design == "" {
				continue
			}
			n, ok := char[f.Design]
			if !ok {
				return fmt.Errorf("unknown own character %q", f.Design)
			}
			pr.DDOrte[oi].Figuren[k].Char = n
		}
	}
	return nil
}

// eyeBoxes finds the eyes in the face part of the atlas: dark pixels with
// a whitish pixel (eye white or shine) close by, in the upper face and in
// the strip of blink frames below it.
func eyeBoxes(pix []color.NRGBA, w, h int) [][4]int {
	hsl := func(x, y int) (float64, float64, float64, bool) {
		if x < 0 || y < 0 || x >= w || y >= h {
			return 0, 0, 0, false
		}
		p := pix[y*w+x]
		a, b, c := rgbHSL([3]float64{float64(p.R), float64(p.G), float64(p.B)})
		return a, b, c, p.A >= 128
	}
	var boxes [][4]int
	for wi, win := range [][4]int{{3, 8, 22, 32}, {0, 54, 16, 84}} {
		var cx, cy []int
		for y := win[1]; y < win[3] && y < h; y++ {
			for x := win[0]; x < win[2] && x < w; x++ {
				_, _, l, ok := hsl(x, y)
				if !ok || l > 0.38 || l < 0.03 {
					continue
				}
				white := false
				for dy := -2; dy <= 2 && !white; dy++ {
					for dx := -2; dx <= 2; dx++ {
						if _, s2, l2, ok2 := hsl(x+dx, y+dy); ok2 && ((l2 > 0.5 && s2 < 0.15) || (l2 > 0.58 && s2 < 0.32) || (l2 > 0.82 && s2 < 0.35)) {
							white = true
							break
						}
					}
				}
				if white {
					cx, cy = append(cx, x), append(cy, y)
				}
			}
		}
		if len(cx) == 0 {
			// blink frames not found: the open eye there sits about 40
			// pixels below the one in the face
			if wi == 1 && len(boxes) == 1 {
				b := boxes[0]
				boxes = append(boxes, [4]int{b[0], min(b[1]+40, 83), b[2], min(b[3]+40, 84)})
			}
			continue
		}
		// the eye is the bunch around the middle candidate
		sx, sy := append([]int(nil), cx...), append([]int(nil), cy...)
		sort.Ints(sx)
		sort.Ints(sy)
		mx, my := sx[len(sx)/2], sy[len(sy)/2]
		x0, y0, x1, y1 := win[2], win[3], win[0], win[1]
		for i := range cx {
			if abs(cx[i]-mx) <= 4 && abs(cy[i]-my) <= 4 {
				x0, y0, x1, y1 = min(x0, cx[i]), min(y0, cy[i]), max(x1, cx[i]), max(y1, cy[i])
			}
		}
		if x1 >= x0 && y1 >= y0 {
			boxes = append(boxes, [4]int{x0, y0, x1 + 1, y1 + 1})
		}
	}
	return boxes
}

// recolourEyes gives the irises a new colour: dark, saturated-enough
// pixels around the eye whites, the darkest outline left alone.
func recolourEyes(pix []color.NRGBA, w, h int, to [3]float64) {
	ht, st, lt := rgbHSL(to)
	for _, b := range eyeBoxes(pix, w, h) {
		var sum, n float64
		var sel []int
		for y := b[1]; y < b[3]; y++ {
			for x := b[0]; x < b[2]; x++ {
				p := pix[y*w+x]
				hh, s, l := rgbHSL([3]float64{float64(p.R), float64(p.G), float64(p.B)})
				_ = hh
				// iris: darker than skin, not the black outline, not white
				if p.A >= 128 && l > 0.03 && l < 0.42 && (s > 0.12 || l < 0.15) {
					sel = append(sel, y*w+x)
					sum += l
					n++
				}
			}
		}
		if n == 0 {
			continue
		}
		avg := sum / n
		for _, i := range sel {
			p := pix[i]
			_, _, l := rgbHSL([3]float64{float64(p.R), float64(p.G), float64(p.B)})
			c := hslRGB(ht, math.Max(st, 0.35), math.Max(0.05, math.Min(0.9, lt+(l-avg))))
			pix[i] = color.NRGBA{uint8(c[0]), uint8(c[1]), uint8(c[2]), p.A}
		}
	}
}
