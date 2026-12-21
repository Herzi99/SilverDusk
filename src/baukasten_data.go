package main

// Data for the Baukasten (town builder) made at run time from the player's
// own ROM: the building catalogue with top-view pictures, the world map
// picture, the places on the world map and the textures of the world-map
// miniatures. Nothing taken from the game is stored in DawnLab itself.

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"sort"
	"strings"
)

// ---------------------------------------------------------------------
// Catalogue

type katItem struct {
	ID    string     `json:"id"`
	Name  string     `json:"name"`
	W     float64    `json:"w"`
	D     float64    `json:"d"`
	OX    float64    `json:"ox"`
	OZ    float64    `json:"oz"`
	Tris  int        `json:"tris"`
	Icon  string     `json:"icon"`
	Box   [4]float64 `json:"box"` // icon extent relative to the anchor: x0, z0, x1, z1
	Farbe bool       `json:"farbe"`
	Fest  bool       `json:"fest,omitempty"` // keeps facing south (not turned)
	Src   string     `json:"src"`
	Texs  []string   `json:"texs"`
	Art   string     `json:"art,omitempty"`  // fits a kind of area (hoehle, ruine, innen)
	Tuer  bool       `json:"tuer,omitempty"` // has a door one can go in by
	// Ort: the place in Dark Dawn the piece comes from (bauset.go
	// placeOfMap); the builder sorts by it
	Ort string `json:"ort,omitempty"`
	// Gruppe: listed in this group instead of under its place (the signs)
	Gruppe string `json:"gruppe,omitempty"`
	// Bild: the piece seen from its front, for the list (a sign on a wall is
	// a thin line from above)
	Bild string `json:"bild,omitempty"`
}

func texBpp(m *MapModel, name string) int {
	_, _, _, _, t, err := m.texFile()
	if err != nil {
		return 8
	}
	for i, n := range t.Tex.Names {
		if n == name {
			_, _, f, _ := texSize(le.Uint32(t.Tex.Data[i]))
			return map[int]int{1: 8, 2: 2, 3: 4, 4: 8, 5: 2, 6: 8, 7: 16}[f]
		}
	}
	return 8
}

// buildCatalog renders every catalogue entry seen from above.
func buildCatalog(r *ROM) ([]katItem, map[string]int) {
	var ids []string
	for id := range kB {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	texSizes := map[string]int{}
	var items []katItem
	srcs := map[string]*MapModel{}
	for _, id := range ids {
		b := kB[id]
		src := srcs[b.src]
		if src == nil {
			var err error
			if src, err = r.LoadMapModel(b.src); err != nil {
				continue
			}
			srcs[b.src] = src
		}
		tris, farbe := catalogTris(src, id, b)
		ax, az := b.anchor()
		seen := map[string]bool{}
		var texList []string
		for _, t := range tris {
			key := b.src + "/" + t.mat.texName
			if seen[key] {
				continue
			}
			seen[key] = true
			texList = append(texList, key)
			if t.mat.tex != nil {
				texSizes[key] = t.mat.tex.w*t.mat.tex.h*texBpp(src, t.mat.texName)/8 + 64
			}
		}
		png, bd := renderTop(tris, 160)
		span := float64(bd.Size) / bd.Scale
		it := katItem{ID: id, Name: b.name, W: b.x1 - b.x0, D: b.z1 - b.z0,
			OX: ax - (b.x0+b.x1)/2, OZ: az - (b.z0+b.z1)/2, Tris: len(tris),
			Icon: "data:image/png;base64," + base64.StdEncoding.EncodeToString(png),
			Box:  [4]float64{bd.MinX, -bd.MinY, bd.MinX + span, -bd.MinY + span}, Farbe: farbe, Fest: !b.turn, Src: b.src, Texs: texList, Art: b.art, Tuer: len(kDoors[id]) > 0, Ort: placeOfMap(b.src),
			Gruppe: b.gruppe}
		if isSchild(id) {
			it.Bild = "data:image/png;base64," + base64.StdEncoding.EncodeToString(renderFront(tris, 96))
		}
		items = append(items, it)
	}
	items = append(items, raetselKat()...)
	items = append(items, vortexKat()...)
	return items, texSizes
}

// renderFront: the triangles seen from the side their faces turn to (the
// mean normal, turned to face the viewer), a little from above.
func renderFront(tris []tri, size int) []byte {
	var n Vec
	for _, t := range tris {
		n = n.Add(triNormal(triWorld(t)))
	}
	sn, cs := math.Sincos(-math.Atan2(n.X, n.Z))
	cp, sp := math.Cos(0.35), math.Sin(0.35)
	img, _ := renderProj(tris, size, func(v vtx) (float64, float64, float64) {
		x, z := v.x*cs+v.z*sn, -v.x*sn+v.z*cs
		return x, v.y*cp - z*sp, v.y*sp + z*cp
	}, false)
	return img
}

// anchor: the point of the source that is the piece's place (the middle
// of its rectangle unless given)
func (b kBuild) anchor() (float64, float64) {
	if b.ax != 0 || b.az != 0 {
		return b.ax, b.az
	}
	return (b.x0 + b.x1) / 2, (b.z0 + b.z1) / 2
}

// catalogTris: the triangles of catalogue piece id as it is built (prop.go),
// around its anchor, and whether it can be coloured.
func catalogTris(src *MapModel, id string, b kBuild) ([]tri, bool) {
	ax, az := b.anchor()
	ok := map[string]bool{}
	for _, x := range b.texs {
		ok[x] = true
	}
	skip := map[string]bool{}
	for _, x := range kGroundTex {
		skip[x] = true
	}
	for _, x := range b.ground {
		skip[x] = true
	}
	sel := pieceSel{b.x0, b.z0, b.x1, b.z1}
	sel.norm()
	var tris []tri
	farbe := false
	var trim *roofTrim
	if b.src == "hrpr_town_1a" {
		trim = newRoofTrim(src, sel, b.gy+2)
	}
	for _, tr := range src.Tris {
		if tr.mat == nil || (len(ok) > 0 && !ok[tr.mat.texName]) || skip[tr.mat.texName] || (!isSchild(id) && isSignTex(tr.mat.texName)) {
			continue
		}
		w := triWorld(tr)
		cc := centroid(w)
		if !sel.has(cc.X, cc.Z) || (b.src != "urgo_town" && cc.Y < b.gy-0.4) {
			continue
		}
		if b.flatGround && flatAt(w, b.gy) {
			continue
		}
		var keep bool
		if w, keep = trim.apply(tr.mat.texName, w); !keep {
			continue
		}
		if kWallTex[tr.mat.texName] || kRoofTex[tr.mat.texName] {
			farbe = true
		}
		n := tr
		for k := range n.v {
			n.v[k].x, n.v[k].y, n.v[k].z = w[k].X-ax, w[k].Y, w[k].Z-az
		}
		tris = append(tris, n)
	}
	if !keepsProps(id) {
		// as built (prop.go): without the barrels, jugs and sacks
		ws, tx := make([][3]Vec, len(tris)), make([]string, len(tris))
		for i, t := range tris {
			for k := range t.v {
				ws[i][k] = Vec{t.v[k].x, t.v[k].y, t.v[k].z}
			}
			tx[i] = t.mat.texName
		}
		drop := smallProps(ws, tx)
		for i, l := range looseParts(ws, isHouse(id)) {
			drop[i] = drop[i] || l
		}
		kept := tris[:0]
		for i, t := range tris {
			if !drop[i] {
				kept = append(kept, t)
			}
		}
		tris = kept
	}
	return tris, farbe
}

// ---------------------------------------------------------------------
// World map: places and entrance rows

type worldInstInfo struct {
	Idx  int     `json:"idx"`
	Name string  `json:"name"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Z    float64 `json:"z"`
	Rot  float64 `json:"rot"`
}

type worldRowInfo struct {
	Zone int `json:"zone"`
	Flag int `json:"flag"`
	Dir  int `json:"dir"`
	Area int `json:"area"`
	Ent  int `json:"ent"`
}

func worldInfo(r *ROM) ([]worldInstInfo, []worldRowInfo, error) {
	raw := r.File(r.ByName["mapdata/wldmap/worldmap.narc"])
	names, files := narcNames(raw), narcFiles(raw)
	var inst []byte
	for i, n := range names {
		if n == "worldInst.bin" {
			inst, _ = lz40Decode(files[i])
		}
	}
	if inst == nil {
		return nil, nil, fmt.Errorf("worldInst.bin fehlt")
	}
	var out []worldInstInfo
	p := 9
	n := int(le.Uint32(inst[5:]))
	fx := func(o int) float64 { return math.Round(float64(int32(le.Uint32(inst[o:])))/4096*100) / 100 }
	for e := 0; e < n && p+12 <= len(inst); e++ {
		cnt := int(le.Uint32(inst[p+4:]))
		nl := int(le.Uint32(inst[p+8:]))
		name := string(inst[p+12 : p+12+nl])
		p += 12 + nl
		for k := 0; k < cnt; k++ {
			idx := int(le.Uint32(inst[p:]))
			if idx < 1000 {
				out = append(out, worldInstInfo{idx, name, fx(p + 8), fx(p + 12), fx(p + 16),
					math.Round(float64(le.Uint32(inst[p+36:])&0xffff)/65536*3600) / 10})
			}
			p += 64
		}
		p += 4 + 5
	}
	ov, err := lz40Decode(r.File(r.OvlFid[3]))
	if err != nil {
		return out, nil, err
	}
	var rows []worldRowInfo
	for q := int(le.Uint32(ov[0x38e4:])) - int(ML.FieldBase); q >= 0 && q+20 <= len(ov); q += 20 {
		zone := int(int16(le.Uint16(ov[q:])))
		if zone == -1 {
			break
		}
		if zone == 85 {
			continue
		}
		rows = append(rows, worldRowInfo{zone, int(le.Uint16(ov[q+2:])), int(le.Uint16(ov[q+4:])), int(le.Uint16(ov[q+16:])), int(le.Uint16(ov[q+18:]))})
	}
	return out, rows, nil
}

// ---------------------------------------------------------------------
// World map picture: the tiles seen from above, 1.5 pixels per unit
// (pixel = (world + (384, 288)) * 1.5), coloured by their textures.

func worldPicture(r *ROM) ([]byte, error) {
	wmIdx, wmTex = nil, nil
	const res = 1.5
	W, H := int(16*48*res), int(12*48*res)
	hf := make([]float64, W*H)
	col := make([]color.NRGBA, W*H)
	for i := range hf {
		hf[i] = -1000
		col[i] = color.NRGBA{20, 92, 170, 255}
	}
	avg := map[*texImg]color.NRGBA{}
	avgOf := func(t *texImg) color.NRGBA {
		if c, ok := avg[t]; ok {
			return c
		}
		var R, G, B, n float64
		for _, p := range t.pix {
			if p.A < 128 {
				continue
			}
			R, G, B, n = R+float64(p.R), G+float64(p.G), B+float64(p.B), n+1
		}
		c := color.NRGBA{120, 120, 120, 255}
		if n > 0 {
			c = color.NRGBA{uint8(R / n), uint8(G / n), uint8(B / n), 255}
		}
		avg[t] = c
		return c
	}
	for x := 0; x < 16; x++ {
		for z := 0; z < 12; z++ {
			for _, tr := range wmTile(r, x, z) {
				if tr.mat == nil || tr.mat.tex == nil {
					continue
				}
				out := false
				for _, v := range tr.v {
					if math.Abs(v.x) > 24.01 || math.Abs(v.z) > 24.01 {
						out = true
					}
				}
				n := tr.mat.texName
				if out || n == "tree01" || n == "slope01" || n == "kanban" {
					continue
				}
				c := avgOf(tr.mat.tex)
				var P [3][3]float64
				for k, v := range tr.v {
					P[k] = [3]float64{(v.x + 24 + float64(x)*48) * res, v.y, (v.z + 24 + float64(z)*48) * res}
				}
				x0 := int(math.Floor(math.Min(P[0][0], math.Min(P[1][0], P[2][0]))))
				x1 := int(math.Ceil(math.Max(P[0][0], math.Max(P[1][0], P[2][0]))))
				z0 := int(math.Floor(math.Min(P[0][2], math.Min(P[1][2], P[2][2]))))
				z1 := int(math.Ceil(math.Max(P[0][2], math.Max(P[1][2], P[2][2]))))
				area := (P[1][0]-P[0][0])*(P[2][2]-P[0][2]) - (P[2][0]-P[0][0])*(P[1][2]-P[0][2])
				if math.Abs(area) < 1e-9 {
					continue
				}
				for pz := max(z0, 0); pz <= min(z1, H-1); pz++ {
					for px := max(x0, 0); px <= min(x1, W-1); px++ {
						fx, fz := float64(px)+0.5, float64(pz)+0.5
						w0 := ((P[1][0]-fx)*(P[2][2]-fz) - (P[2][0]-fx)*(P[1][2]-fz)) / area
						w1 := ((P[2][0]-fx)*(P[0][2]-fz) - (P[0][0]-fx)*(P[2][2]-fz)) / area
						w2 := 1 - w0 - w1
						if w0 < -1e-6 || w1 < -1e-6 || w2 < -1e-6 {
							continue
						}
						y := w0*P[0][1] + w1*P[1][1] + w2*P[2][1]
						if y > hf[pz*W+px] {
							hf[pz*W+px] = y
							col[pz*W+px] = c
						}
					}
				}
			}
		}
	}
	img := image.NewNRGBA(image.Rect(0, 0, W, H))
	h := func(x, z int) float64 {
		x, z = max(0, min(W-1, x)), max(0, min(H-1, z))
		if v := hf[z*W+x]; v > -999 {
			return v
		}
		return 0
	}
	for z := 0; z < H; z++ {
		for x := 0; x < W; x++ {
			gx, gz := (h(x+1, z)-h(x-1, z))/2, (h(x, z+1)-h(x, z-1))/2
			sh := math.Max(0.55, math.Min(1.35, 1+(-gx*0.6-gz*0.6)*0.45))
			c := col[z*W+x]
			k := func(v uint8) uint8 { return uint8(math.Min(255, float64(v)*sh)) }
			img.SetNRGBA(x, z, color.NRGBA{k(c.R), k(c.G), k(c.B), 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ---------------------------------------------------------------------
// Textures of the world-map miniatures: pieces of the game's own town icons,
// put together at build time (moddata holds only our geometry and this list).

type atlasPiece struct {
	src            string
	x0, y0, x1, y1 int
	ax, ay         int
	rx, ry         int
}

var miniAtlasPieces = []atlasPiece{
	{"halin", 4, 56, 36, 88, 0, 0, 1, 1},
	{"halin", 0, 0, 32, 28, 32, 0, 1, 1},
	{"china", 50, 14, 82, 30, 64, 0, 1, 2},
	{"verkhne", 0, 52, 32, 84, 96, 0, 1, 1},
	{"verkhne", 56, 92, 88, 108, 0, 32, 1, 2},
	{"verkhne", 66, 44, 90, 74, 32, 32, 1, 1},
	{"yamatai", 96, 52, 128, 84, 64, 32, 1, 1},
	{"vladivo", 64, 76, 80, 94, 96, 32, 1, 1},
	{"kaocho", 10, 92, 42, 124, 0, 64, 1, 1},
	{"china", 78, 30, 110, 62, 32, 64, 1, 1},
	{"yamatai", 70, 4, 102, 36, 64, 64, 1, 1},
}

// worldIconImage decodes the first texture of a world-map model.
func worldIconImage(r *ROM, name string) (*texImg, error) {
	d, err := worldModelFile(r, name)
	if err != nil {
		return nil, err
	}
	for _, s := range narcFiles(d) {
		if len(s) > 0 && s[0] == 0x40 {
			s, _ = lz40Decode(s)
		}
		if len(s) < 4 || string(s[:4]) != "BTX0" {
			continue
		}
		tp := bytes.Index(s, []byte("TEX0"))
		tx, err := parseTEX0(s[tp:])
		if err != nil {
			return nil, err
		}
		texs, pals := decodeTEX0(s[tp:])
		if len(tx.Tex.Names) == 0 || len(tx.Pal.Names) == 0 {
			break
		}
		return texs[tx.Tex.Names[0]](pals[tx.Pal.Names[0]]), nil
	}
	return nil, fmt.Errorf("no texture in world model %s", name)
}

// miniTexture makes the 128x128 atlas of the miniatures and reduces it to
// 63 colours (index 0 stays transparent), as 8-bit indices and BGR555 palette.
func miniTexture(r *ROM) (pix, pal []byte, err error) {
	srcs := map[string]*texImg{}
	atlas := make([]color.NRGBA, 128*128)
	for i := range atlas {
		atlas[i] = color.NRGBA{0, 0, 0, 255}
	}
	for _, p := range miniAtlasPieces {
		t := srcs[p.src]
		if t == nil {
			if t, err = worldIconImage(r, p.src); err != nil {
				return nil, nil, err
			}
			srcs[p.src] = t
		}
		w, h := p.x1-p.x0, p.y1-p.y0
		for i := 0; i < p.rx; i++ {
			for j := 0; j < p.ry; j++ {
				for y := 0; y < h; y++ {
					for x := 0; x < w; x++ {
						sx, sy := p.x0+x, p.y0+y
						dx, dy := p.ax+i*w+x, p.ay+j*h+y
						if sx >= t.w || sy >= t.h || dx >= 128 || dy >= 128 {
							continue
						}
						c := t.pix[sy*t.w+sx]
						c.A = 255
						atlas[dy*128+dx] = c
					}
				}
			}
		}
	}
	palette := medianCut(atlas, 63)
	pix = make([]byte, 128*128)
	for i, c := range atlas {
		best, bd := 0, math.MaxInt
		for k, q := range palette {
			dr, dg, db := int(c.R)-int(q.R), int(c.G)-int(q.G), int(c.B)-int(q.B)
			if d := dr*dr + dg*dg + db*db; d < bd {
				best, bd = k, d
			}
		}
		pix[i] = byte(best + 1)
	}
	pal = make([]byte, 128)
	for k, q := range palette {
		le.PutUint16(pal[2*(k+1):], uint16(q.R>>3)|uint16(q.G>>3)<<5|uint16(q.B>>3)<<10)
	}
	return pix, pal, nil
}

// medianCut returns up to n colours for the pixels.
func medianCut(px []color.NRGBA, n int) []color.NRGBA {
	boxes := [][]color.NRGBA{append([]color.NRGBA(nil), px...)}
	ch := func(c color.NRGBA, k int) uint8 { return [3]uint8{c.R, c.G, c.B}[k] }
	for len(boxes) < n {
		bi, bk, br := -1, 0, -1
		for i, b := range boxes {
			if len(b) < 2 {
				continue
			}
			for k := 0; k < 3; k++ {
				lo, hi := uint8(255), uint8(0)
				for _, c := range b {
					lo, hi = min(lo, ch(c, k)), max(hi, ch(c, k))
				}
				if int(hi-lo) > br {
					bi, bk, br = i, k, int(hi-lo)
				}
			}
		}
		if bi < 0 || br <= 0 {
			break
		}
		b := boxes[bi]
		sort.Slice(b, func(i, j int) bool { return ch(b[i], bk) < ch(b[j], bk) })
		m := len(b) / 2
		boxes[bi] = b[:m]
		boxes = append(boxes, b[m:])
	}
	var out []color.NRGBA
	for _, b := range boxes {
		var R, G, B int
		for _, c := range b {
			R, G, B = R+int(c.R), G+int(c.G), B+int(c.B)
		}
		if len(b) > 0 {
			out = append(out, color.NRGBA{uint8(R / len(b)), uint8(G / len(b)), uint8(B / len(b)), 255})
		}
	}
	return out
}

// ---------------------------------------------------------------------

// BaukastenData is everything the Baukasten needs from a ROM, as JSON.
func BaukastenData(r *ROM) ([]byte, error) {
	if err := useMapLayout(r); err != nil {
		return nil, err
	}
	items, ts := buildCatalog(r)
	inst, rows, err := worldInfo(r)
	if err != nil {
		return nil, err
	}
	pic, err := worldPicture(r)
	if err != nil {
		return nil, err
	}
	pals := &paletteSet{idx: map[string]int{}}
	people, err := townPeopleData(r, inst, rows, pals)
	if err != nil {
		return nil, err
	}
	foes, err := enemyData(r)
	if err != nil {
		return nil, err
	}
	ddp, err := ddPlacesData(r)
	if err != nil {
		return nil, err
	}
	surf, err := wmSurface(r)
	if err != nil {
		return nil, err
	}
	gitems, err := gameItemsData(r)
	if err != nil {
		gitems = nil // the builder works without the item library
	}
	pal, _ := r.itemPalette()
	var palHex []string
	for _, c := range pal {
		palHex = append(palHex, fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B))
	}
	code := "EU"
	if strings.HasSuffix(r.Code, "E") {
		code = "US"
	}
	// the game's languages and the characters its font shows (Übersetzungen)
	var langs []string
	for _, l := range r.romLangs() {
		if trLangOK(l.Code) {
			langs = append(langs, l.Code)
		}
	}
	var chars []rune
	for c := range r.gameChars() {
		chars = append(chars, c)
	}
	sort.Slice(chars, func(i, j int) bool { return chars[i] < chars[j] })
	return json.Marshal(map[string]any{
		"region":       code,
		"sprachen":     langs,
		"zeichen":      string(chars),
		"katalog":      map[string]any{"items": items, "texsize": ts},
		"orte":         placeTable(),
		"mauerstile":   wallStyleList(),
		"welt":         map[string]any{"inst": inst, "rows": rows, "frei": freeTilesWide(r), "boden": surf, "kampf": encZones(r)},
		"leute":        people,
		"paletten":     pals.list,
		"gegner":       foes,
		"ddOrte":       ddp,
		"gegenstaende": gitems,
		"gebiete":      areaNameList(r),
		"itemPalette":  palHex,
		"bg":           "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(pic),
	})
}

// ---------------------------------------------------------------------
// People: the game's character table (ovl0, u16 file numbers indexed by
// character number) gives each person's field model. Townsfolk models are
// named f_<town code>_..., the town code also starts the map folders of
// that town, which tells which world map places the people belong to.

type personInfo struct {
	Char   int      `json:"char"`
	Model  string   `json:"model"`
	Icon   string   `json:"icon"`
	Farben []string `json:"farben,omitempty"` // colour groups for own characters
	Pal    int      `json:"pal"`              // index into the palettes (-1: cannot recolour)
	Face   string   `json:"face,omitempty"`   // the face part of the texture (picture)
	Alter  string   `json:"alter,omitempty"`  // kind, jung, mittel, alt (from the model name)
	Geschl string   `json:"geschl,omitempty"` // m, w
	Haar   string   `json:"haar,omitempty"`   // hair colour class from the picture
	// Steht: the model has no walking animation (WALK), and no model with
	// the same skeleton has one to lend (walklend.go): the person can only
	// stand; walking, it would lie on the ground and turn
	Steht bool `json:"steht,omitempty"`
	// Anims: the model's own animations a person can take as pose or
	// gesture (pose.go)
	Anims []string `json:"anims,omitempty"`
	// Name: the person's name in the ROM's languages (figurnamen.go), Look:
	// a word for a second look of the same person (German), Bytes: the
	// size of the model file (the place's memory check)
	Name  map[string]string `json:"name,omitempty"`
	Look  string            `json:"look,omitempty"`
	Bytes int               `json:"bytes,omitempty"`
}

// personTags reads age and sex from model names like hrpr_old_f1.
func personTags(model string) (alter, geschl string) {
	for _, t := range strings.Split(model, "_") {
		switch {
		case t == "kid":
			alter = "kind"
		case t == "yng":
			alter = "jung"
		case t == "mid":
			alter = "mittel"
		case t == "old":
			alter = "alt"
		case len(t) >= 2 && (t[0] == 'f' || t[0] == 'm') && t[1] >= '0' && t[1] <= '9':
			geschl = map[byte]string{'f': "w", 'm': "m"}[t[0]]
		}
	}
	return
}

// hairClass looks at the top of the figure in its picture (hair or hat).
func hairClass(pngData []byte) string {
	img, err := png.Decode(bytes.NewReader(pngData))
	if err != nil {
		return ""
	}
	b := img.Bounds()
	top, bottom := -1, -1
	for y := b.Min.Y; y < b.Max.Y && top < 0; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0x8000 {
				top = y
				break
			}
		}
	}
	for y := b.Max.Y - 1; y >= b.Min.Y && bottom < 0; y-- {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0x8000 {
				bottom = y
				break
			}
		}
	}
	if top < 0 || bottom <= top {
		return ""
	}
	// the top tenth of the figure, middle half of the width
	var sr, sg, sb, n float64
	for y := top; y <= top+(bottom-top)/10; y++ {
		for x := b.Min.X + b.Dx()/4; x < b.Max.X-b.Dx()/4; x++ {
			r, g, bb, a := img.At(x, y).RGBA()
			if a < 0x8000 {
				continue
			}
			sr, sg, sb, n = sr+float64(r>>8), sg+float64(g>>8), sb+float64(bb>>8), n+1
		}
	}
	if n == 0 {
		return ""
	}
	h, sat, l := rgbHSL([3]float64{sr / n, sg / n, sb / n})
	switch {
	case l < 0.17:
		return "schwarz"
	case sat < 0.18 && l > 0.45:
		return "grau"
	case sat < 0.18:
		return "dunkel"
	case h < 0.08 || h > 0.92:
		if l < 0.35 {
			return "braun"
		}
		return "rot"
	case h < 0.15:
		if l < 0.4 {
			return "braun"
		}
		if l > 0.55 {
			return "blond"
		}
		return "rot"
	case h < 0.2:
		return "blond"
	}
	return "bunt"
}

type cultureInfo struct {
	Code  string       `json:"code"`
	Orte  []string     `json:"orte"` // world map models of the towns (e.g. harappa)
	Leute []personInfo `json:"leute"`
}

// charTable finds the character table in ovl0: characters 0-2 are Matthew,
// Karis and Tyrell (0-7 the party); an entry 0 means no model of its own.
func charTable(r *ROM) ([]int, error) {
	ov0, err := r.overlay(0)
	if err != nil {
		return nil, err
	}
	num := func(n string) (uint16, bool) {
		fid, ok := r.ByName["flmodel/"+n+".narc"]
		return uint16(fid - mapFileFidBase), ok
	}
	m, ok1 := num("f_mut00")
	c, ok2 := num("f_caris00")
	t, ok3 := num("f_terry00")
	if !ok1 || !ok2 || !ok3 {
		return nil, errors.New("party models missing")
	}
	pat := make([]byte, 8)
	le.PutUint16(pat[2:], m)
	le.PutUint16(pat[4:], c)
	le.PutUint16(pat[6:], t)
	p := bytes.Index(ov0, pat)
	if p < 0 || p%2 != 0 {
		return nil, errors.New("character table not found")
	}
	// the game indexes the table from Matthew on (character 0); the empty
	// entry in front of him belongs to the data before it
	var out []int
	for q := p + 2; q+2 <= len(ov0) && len(out) < 891; q += 2 { // the game reads up to 890
		v := int(le.Uint16(ov0[q:]))
		if v != 0 && !strings.HasPrefix(r.Names[v+mapFileFidBase], "flmodel/") {
			break
		}
		out = append(out, v+mapFileFidBase)
	}
	return out, nil
}

// paletteSet collects the distinct palettes of the people (base64 BGR555).
type paletteSet struct {
	idx  map[string]int
	list []string
}

func (p *paletteSet) add(pal []byte) int {
	k := base64.StdEncoding.EncodeToString(pal)
	if i, ok := p.idx[k]; ok {
		return i
	}
	p.idx[k] = len(p.list)
	p.list = append(p.list, k)
	return len(p.list) - 1
}

func townPeopleData(r *ROM, inst []worldInstInfo, rows []worldRowInfo, pals *paletteSet) ([]cultureInfo, error) {
	tab, err := charTable(r)
	if err != nil {
		return nil, err
	}
	// town code -> world map places, through the entrance rows and the
	// map folders of their areas
	a9, _, err := r.arm9Dec()
	if err != nil {
		return nil, err
	}
	ov0, err := r.overlay(0)
	if err != nil {
		return nil, err
	}
	folderOf := func(area int) string {
		p := ML.AreaTab + 12*area
		if area < 0 || area >= areaRows || p+12 > len(a9) {
			return ""
		}
		mp := int(le.Uint16(a9[p+6:]))
		if mp >= mapCount {
			return ""
		}
		fid := int(int32(le.Uint32(ov0[ML.MapTabs[".col"]+4*mp:]))) + mapFileFidBase
		n := strings.TrimPrefix(r.Names[fid], "mapdata/flmap/")
		if i := strings.Index(n, "/"); i > 0 {
			n = n[:i]
		}
		return n
	}
	instName := map[int]string{}
	for _, i := range inst {
		instName[i.Idx] = i.Name
	}
	places := map[string][]string{}
	for _, rw := range rows {
		f := folderOf(rw.Area)
		code := f
		if i := strings.Index(f, "_"); i > 0 {
			code = f[:i]
		}
		n := instName[rw.Zone-40] // zone = place index + 40
		if code == "" || n == "" {
			continue
		}
		dup := false
		for _, x := range places[code] {
			dup = dup || x == n
		}
		if !dup {
			places[code] = append(places[code], n)
		}
	}
	// people whose code differs from their town's map folders
	for model, maps := range map[string]string{"chan": "cmpa", "vrfn": "brfn", "sina": "tnfn", "kori": "kym", "hari": "harn", "koti": "kym"} {
		if len(places[model]) == 0 {
			places[model] = places[maps]
		}
	}
	if len(places["chan"]) == 0 {
		places["chan"] = []string{"champa"}
	}
	codeOf := func(path string) (string, string, bool) {
		b := strings.TrimSuffix(strings.TrimPrefix(path, "flmodel/f_"), ".narc")
		if !strings.HasPrefix(path, "flmodel/f_") || b == path {
			return "", "", false
		}
		code := b
		if i := strings.Index(b, "_"); i > 0 {
			code = b[:i]
		}
		code = strings.TrimRight(code, "0123456789")
		return code, b, true
	}
	count := map[string]int{}
	for _, fid := range tab {
		if c, _, ok := codeOf(r.Names[fid]); ok {
			count[c]++
		}
	}
	groups := map[string]*cultureInfo{}
	// the party, the story's people and the bosses first (figurnamen.go)
	order := []string{grpParty, grpStory, grpBoss}
	for _, k := range order {
		groups[k] = &cultureInfo{Code: k, Orte: []string{}}
	}
	names := figNameLists(r)
	seen := map[string]bool{}
	type entry struct{ ch, fid int }
	var entries []entry
	for ch, fid := range tab {
		if tw, ok := partyFieldChar[ch]; ok {
			ch, fid = tw, tab[tw] // Matthew and Karis: the game's own twins
		}
		entries = append(entries, entry{ch, fid})
	}
	for k, m := range extraModels {
		if fid, ok := r.ByName["flmodel/f_"+m+".narc"]; ok {
			entries = append(entries, entry{extraCharBase + k, fid})
		}
	}
	for _, e := range entries {
		ch, fid := e.ch, e.fid
		path := r.Names[fid]
		code, b, ok := codeOf(path)
		if !ok || seen[b] || figSkip[b] {
			continue
		}
		key := code
		if len(places[code]) == 0 && count[code] < 3 {
			key = "" // single characters
		}
		def, named := figDefs[b]
		if named {
			key = def.grp
		}
		g := groups[key]
		if g == nil {
			g = &cultureInfo{Code: key, Orte: places[key]}
			if g.Orte == nil {
				g.Orte = []string{}
			}
			groups[key] = g
			order = append(order, key)
		}
		png, err := RenderEnemyModel(r, path, 64)
		if err != nil {
			continue
		}
		seen[b] = true
		pi := personInfo{Char: ch, Model: b, Icon: "data:image/png;base64," + base64.StdEncoding.EncodeToString(png), Pal: -1}
		pi.Alter, pi.Geschl = personTags(b)
		pi.Steht = !modelWalks(r, path) && walkDonor(r, path) == ""
		pi.Anims = modelPoses(r, path)
		pi.Haar = hairClass(png)
		pi.Bytes = len(r.File(fid))
		if named {
			pi.Name, pi.Look = figName(names, def.name), def.look
		}
		if ch >= 8 && ch < len(tab) {
			if m, err := loadModelTex(r, ch); err == nil && m.fmt == 4 && len(m.pal) >= 512 {
				gs, _ := colourGroups(m.pix)
				for _, c := range gs {
					pi.Farben = append(pi.Farben, fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B))
				}
				pi.Pal = pals.add(m.pal[:512])
				pi.Face = facePicture(m)
			}
		}
		g.Leute = append(g.Leute, pi)
	}
	// the party, the story and the bosses first, then the towns, then other
	// groups, single characters last
	sort.SliceStable(order, func(i, j int) bool {
		a, b := order[i], order[j]
		rank := func(k string) int {
			switch {
			case k == grpParty || k == grpStory || k == grpBoss:
				return 0
			case k == "":
				return 3
			case len(places[k]) == 0:
				return 2
			}
			return 1
		}
		return rank(a) < rank(b)
	})
	var out []cultureInfo
	for _, c := range order {
		if len(groups[c].Leute) > 0 {
			out = append(out, *groups[c])
		}
	}
	return out, nil
}

// facePicture is the face area of a figure's texture as a small PNG.
func facePicture(m *modelTex) string {
	f := faceRects[0]
	img := image.NewNRGBA(image.Rect(0, 0, f[2]-f[0], f[3]-f[1]))
	for y := f[1]; y < f[3] && y < m.h; y++ {
		for x := f[0]; x < f[2] && x < m.w; x++ {
			img.SetNRGBA(x-f[0], y-f[1], m.pix[y*m.w+x])
		}
	}
	var b bytes.Buffer
	png.Encode(&b, img)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
}

// ---------------------------------------------------------------------
// Enemies for mission battles: the game's enemy groups with names (English
// and, where the ROM has it, German), levels and a picture of the first
// enemy. Djinn groups are left out (winning them gives a Djinni), and so are
// the unused groups with Japanese placeholder names.

type enemyGroupInfo struct {
	ID    int      `json:"id"`
	Namen []string `json:"namen"`
	DE    []string `json:"de,omitempty"`
	Lv    [2]int   `json:"lv"`
	HP    int      `json:"hp"`
	Boss  bool     `json:"boss,omitempty"`
	Bild  int      `json:"bild"`
}

// enemyTypeInfo: one kind of enemy for the builder's register.
type enemyTypeInfo struct {
	ID      int    `json:"id"`
	EN      string `json:"en"`
	DE      string `json:"de,omitempty"`
	Lv      int    `json:"lv"`
	HP      int    `json:"hp"`
	Atk     int    `json:"atk"`
	Def     int    `json:"def"`
	Agi     int    `json:"agi"`
	Element int    `json:"el"`
	Exp     int    `json:"exp"`
	Coins   int    `json:"coins"`
	Boss    bool   `json:"boss,omitempty"`
	Bild    int    `json:"bild"`
	Gruppen []int  `json:"gruppen"`
	// for placed bosses (boss.go): the values a boss battle may change
	PP   int `json:"pp"`
	Item int `json:"item,omitempty"`
	Rate int `json:"rate,omitempty"`
}

func enemyData(r *ROM) (map[string]any, error) {
	g, err := LoadGame(r, 1)
	if err != nil {
		return nil, err
	}
	en := map[int]Enemy{}
	for _, e := range g.Enemies {
		en[e.ID] = e
	}
	de := map[int]string{}
	if r.hasLang(2) && !strings.HasSuffix(r.Code, "E") {
		if gd, err := LoadGame(r, 2); err == nil {
			for _, e := range gd.Enemies {
				de[e.ID] = e.Name
			}
		}
	}
	models := defaultModels()
	pics := []string{}
	picOf := map[string]int{}
	ascii := func(s string) bool {
		for _, c := range s {
			if c > 0x7e {
				return false
			}
		}
		return s != ""
	}
	picFor := func(id int) int {
		f := models[id]
		if f == "" {
			return -1
		}
		if k, seen := picOf[f]; seen {
			return k
		}
		png, err := RenderEnemyModel(r, r.modelPath(f), 160)
		if err != nil {
			picOf[f] = -1
			return -1
		}
		png = cropPicture(png, 56)
		picOf[f] = len(pics)
		pics = append(pics, "data:image/png;base64,"+base64.StdEncoding.EncodeToString(png))
		return len(pics) - 1
	}
	types := map[int]*enemyTypeInfo{}
	var out []enemyGroupInfo
	for _, gr := range g.Groups {
		var gi enemyGroupInfo
		gi.ID, gi.Bild = gr.ID, -1
		ok := true
		for _, sl := range gr.Slots {
			e, has := en[sl.Enemy]
			if sl.Enemy == 0 || !has || sl.Max <= 0 {
				continue
			}
			// the Psynergy vortex of boss battles takes enemy 219's place
			// (boss_wirbel.go): no group or enemy of the lists may name it
			if !ascii(e.Name) || strings.Contains(e.Name, "Djinni") || sl.Enemy == wirbelEnemy {
				ok = false
				break
			}
			n := e.Name
			if sl.Max > 1 {
				n = fmt.Sprintf("%s ×%d", n, sl.Max)
			}
			gi.Namen = append(gi.Namen, n)
			if d := de[sl.Enemy]; d != "" {
				if sl.Max > 1 {
					d = fmt.Sprintf("%s ×%d", d, sl.Max)
				}
				gi.DE = append(gi.DE, d)
			}
			if gi.Lv[0] == 0 || e.Level < gi.Lv[0] {
				gi.Lv[0] = e.Level
			}
			if e.Level > gi.Lv[1] {
				gi.Lv[1] = e.Level
			}
			gi.HP += e.HP * sl.Max
			if e.HP >= 1500 {
				gi.Boss = true
			}
			if gi.Bild < 0 {
				gi.Bild = picFor(sl.Enemy)
			}
		}
		if ok && len(gi.Namen) > 0 {
			out = append(out, gi)
			for _, sl := range gr.Slots {
				e, has := en[sl.Enemy]
				if sl.Enemy == 0 || !has || sl.Max <= 0 {
					continue
				}
				t := types[e.ID]
				if t == nil {
					t = &enemyTypeInfo{ID: e.ID, EN: e.Name, DE: de[e.ID], Lv: e.Level, HP: e.HP, Atk: e.Atk, Def: e.Def, Agi: e.Agi,
						Element: e.Element, Exp: e.Exp, Coins: e.Coins, Boss: e.HP >= 1500, Bild: picFor(e.ID), PP: e.PP, Item: e.Item, Rate: e.Rate}
					types[e.ID] = t
				}
				if n := len(t.Gruppen); n == 0 || t.Gruppen[n-1] != gr.ID {
					t.Gruppen = append(t.Gruppen, gr.ID)
				}
			}
		}
	}
	var typList []enemyTypeInfo
	for _, t := range types {
		typList = append(typList, *t)
	}
	sort.Slice(typList, func(i, j int) bool { return typList[i].ID < typList[j].ID })
	// items for rewards: id, English and (EU) German name
	type itemInfo struct {
		ID int    `json:"id"`
		EN string `json:"en"`
		DE string `json:"de,omitempty"`
	}
	var items []itemInfo
	en1 := gameItems(r, 1)
	var de1 []gameItem
	if !strings.HasSuffix(r.Code, "E") {
		de1 = gameItems(r, 2)
	}
	for i, it := range en1 {
		if it.Name == "" {
			continue
		}
		ii := itemInfo{ID: i, EN: it.Name}
		if i < len(de1) {
			ii.DE = de1[i].Name
		}
		items = append(items, ii)
	}
	mus, _ := musicList(r)
	// encounter zones of the game's areas (for built caves and ruins):
	// the areas of each zone and the groups of its first table with a rate
	type zoneInfo struct {
		Zone    int   `json:"zone"`
		Areas   []int `json:"areas"`
		Gruppen []int `json:"gruppen"`
		Rate    int   `json:"rate"`
	}
	var zonen []zoneInfo
	seenZ := map[int]bool{}
	for _, ar := range g.Areas {
		if ar.Code == 0 || seenZ[ar.Code] {
			continue
		}
		seenZ[ar.Code] = true
		z := zoneInfo{Zone: ar.Code, Areas: ar.Maps}
		for _, t := range g.Tables {
			if t.Area != ar.Code || t.Rate == 0 {
				continue
			}
			z.Rate = t.Rate
			for k, gr := range t.Groups {
				if t.Weights[k] > 0 {
					z.Gruppen = append(z.Gruppen, gr)
				}
			}
			break
		}
		if len(z.Gruppen) > 0 {
			zonen = append(zonen, z)
		}
	}
	return map[string]any{"gruppen": out, "typen": typList, "bilder": pics, "items": items, "musik": mus, "zonen": zonen}, nil
}

// cropPicture cuts a rendered model picture to the drawn part (square) and
// scales it to size, so small models fill the picture too.
func cropPicture(pngData []byte, size int) []byte {
	im, err := png.Decode(bytes.NewReader(pngData))
	if err != nil {
		return pngData
	}
	b := im.Bounds()
	x0, y0, x1, y1 := b.Max.X, b.Max.Y, b.Min.X, b.Min.Y
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := im.At(x, y).RGBA(); a > 0x1000 {
				x0, y0 = min(x0, x), min(y0, y)
				x1, y1 = max(x1, x+1), max(y1, y+1)
			}
		}
	}
	if x1 <= x0 || y1 <= y0 {
		return pngData
	}
	side := max(x1-x0, y1-y0) + 2
	cx, cy := (x0+x1)/2, (y0+y1)/2
	out := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			sx := cx - side/2 + x*side/size
			sy := cy - side/2 + y*side/size
			if image.Pt(sx, sy).In(b) {
				out.Set(x, y, im.At(sx, sy))
			}
		}
	}
	var buf bytes.Buffer
	png.Encode(&buf, out)
	return buf.Bytes()
}

// modelWalks: whether a field model (flmodel/*.narc) has a walking
// animation. Some townsfolk have only STAND and TALK: set to walk, the game
// finds no WALK and they lie on the ground and turn.
func modelWalks(r *ROM, path string) bool {
	id, ok := r.ByName[path]
	if !ok {
		return true
	}
	for _, n := range narcNames(r.File(id)) {
		if n == "WALK.nsbca" {
			return true
		}
	}
	return false
}

// charWalks: whether a character can walk: its model has WALK, or gets
// the WALK of a model with the same skeleton now (lendWalk; true when
// unknown).
func charWalks(r *ROM, char int) bool {
	tab, err := charTable(r)
	if err != nil || char < 0 || char >= len(tab) {
		return true
	}
	return lendWalk(r, r.Names[tab[char]])
}
