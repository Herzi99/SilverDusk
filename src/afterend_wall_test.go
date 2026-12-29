package main

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"os"
	"testing"
)

// ROM=... go test -run WallAfterEnd: the Endless Wall's daylight twins.
// Only the twins change: the wall's own areas, maps and files stay as they
// are (during the story the wall keeps its eclipse sky); the twins copy the
// wall's rows and map files except the daylight model or textures; every
// way in leads to the twin only after the end; and no random battle can
// happen in the wall or its twins.
func TestWallAfterEnd(t *testing.T) {
	r, err := LoadROM(os.Getenv("ROM"))
	if err != nil {
		t.Skip("set ROM to a Dark Dawn ROM to run")
	}
	if err := useMapLayout(r); err != nil {
		t.Fatal(err)
	}
	a9c, _, _ := r.arm9Dec()
	a9 := append([]byte(nil), a9c...)
	ov0c, _ := r.overlay(0)
	ov0 := append([]byte(nil), ov0c...)
	wallOvl := map[int][]byte{}
	for _, a := range wallAreas {
		o, _, _ := r.ddAreaRow(a)
		ov, _ := r.overlay(o)
		wallOvl[o] = ov
	}
	// the wall's encounter zone has no table with battles, and no twin is in the zone list
	g, err := LoadGame(r, r.defaultLang())
	if err != nil {
		t.Fatal(err)
	}
	zoneOf := map[int]int{}
	for _, a := range g.Areas {
		for _, m := range a.Maps {
			zoneOf[m] = a.Code
		}
	}
	for _, w := range wallTwins {
		z := zoneOf[w.Area]
		for _, tb := range g.Tables {
			if tb.Area == z && tb.Rate > 0 {
				t.Errorf("%s: zone %d has random battles (table %d)", w.Folder, z, tb.ID)
			}
		}
	}
	// only the wall's own overlays lead into the wall
	ovt := le.Uint32(r.Data[0x50:])
	_ = ovt
	for a := 0; a < areaRows; a++ {
		o, _, err := r.ddAreaRow(a)
		if err != nil || o <= 3 || wallOvl[o] != nil {
			continue
		}
		d, err := r.loadDDOverlay(o)
		if err != nil {
			continue
		}
		for _, tb := range d.events {
			for _, x := range d.eventRows(tb) {
				if _, ok := wallTwinOf(int(le.Uint16(d.ov[x+12:]))); ok && le.Uint16(d.ov[x+10:]) == 9 {
					t.Errorf("overlay %d (area %d) leads into the wall: not redirected after the end", o, a)
				}
			}
		}
	}

	before, err := mapbookTable(ov0)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.wallAfterEnd(t.Logf); err != nil {
		t.Fatal(err)
	}
	// zones: every area keeps its zone (not listed = zone 0), the twins are in the wall's
	g2, err := LoadGame(r, r.defaultLang())
	if err != nil {
		t.Fatal(err)
	}
	zoneAfter := map[int]int{}
	for _, a := range g2.Areas {
		for _, m := range a.Maps {
			zoneAfter[m] = a.Code
		}
	}
	for a := 0; a < areaRows; a++ {
		tw := false
		for _, w := range wallTwins {
			tw = tw || w.Twin == a
		}
		if !tw && zoneAfter[a] != zoneOf[a] {
			t.Errorf("area %d: zone %d, was %d", a, zoneAfter[a], zoneOf[a])
		}
	}
	for _, w := range wallTwins {
		if zoneAfter[w.Twin] != 85 || zoneOf[w.Area] != 85 {
			t.Errorf("%s: twin in zone %d", w.Folder, zoneAfter[w.Twin])
		}
	}
	b9, _, _ := r.arm9Dec()
	b0, _ := r.overlay(0)
	tabs := []int{}
	for _, ext := range mapTabOrder {
		tabs = append(tabs, ML.MapTabs[ext])
	}
	tabs = append(tabs, mapTabMdlr())
	for _, w := range wallTwins {
		ro, to := ML.AreaTab+12*w.Area, ML.AreaTab+12*w.Twin
		if !bytes.Equal(b9[ro:ro+12], a9[ro:ro+12]) {
			t.Errorf("%s: the wall's own area row changed", w.Folder)
		}
		want := append([]byte(nil), a9[ro:ro+12]...)
		le.PutUint16(want[6:], uint16(w.TwinMap))
		if !bytes.Equal(b9[to:to+12], want) {
			t.Errorf("%s: twin row % x, want % x", w.Folder, b9[to:to+12], want)
		}
		mapNr := int(le.Uint16(a9[ro+6:]))
		changed := 0
		for _, tab := range tabs {
			if !bytes.Equal(b0[tab+4*mapNr:tab+4*mapNr+4], ov0[tab+4*mapNr:tab+4*mapNr+4]) {
				t.Errorf("%s: the wall's own map table changed", w.Folder)
			}
			own, twin := le.Uint32(b0[tab+4*mapNr:]), le.Uint32(b0[tab+4*w.TwinMap:])
			if own != twin {
				changed++
				fid := int(twin) + mapFileFidBase
				if n := r.Names[fid]; len(n) < len(wallAfterEndDir) || n[:len(wallAfterEndDir)] != wallAfterEndDir {
					t.Errorf("%s: twin file %s", w.Folder, n)
				}
				orig := r.File(int(own) + mapFileFidBase)
				if bytes.Equal(orig, r.File(fid)) {
					t.Errorf("%s: the daylight copy is the same as the original", w.Folder)
				}
			}
		}
		if changed != 1 {
			t.Errorf("%s: %d map files differ in the twin, want 1", w.Folder, changed)
		}
	}
	// the top screen's map: every area and entrance reads what it read
	// before, the twins read their wall's rows, and every page keeps its points
	after, err := mapbookTable(append([]byte(nil), b0...))
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before) || after[0].off != before[0].off {
		t.Fatalf("map table moved or changed size")
	}
	look := func(rows []mbRow, key, ent int16) string {
		for _, r := range rows {
			if r.key == key && (r.ent == -1 || r.ent == ent) {
				return string(r.payload)
			}
		}
		return "none"
	}
	points := func(rows []mbRow) map[string]bool {
		m := map[string]bool{}
		for _, r := range rows {
			m[string(r.payload)] = true
		}
		return m
	}
	for _, r := range before {
		if look(after, r.key, r.ent) != look(before, r.key, r.ent) {
			t.Errorf("top map of area %d entrance %d changed", r.key, r.ent)
		}
	}
	if fmt.Sprint(points(before)) != fmt.Sprint(points(after)) {
		t.Error("the points on the map pages changed")
	}
	for _, w := range wallTwins {
		if l := look(after, int16(w.Twin), -1); l == "none" || l != look(before, int16(w.Area), -1) {
			t.Errorf("%s: the twin's top map is not the wall's", w.Folder)
		}
	}
	// every exit row between the wall's maps has its after-the-end twin first
	for o := range wallOvl {
		d, err := r.loadDDOverlay(o)
		if err != nil {
			t.Fatal(err)
		}
		for _, tb := range d.events {
			rows := d.eventRows(tb)
			for i, x := range rows {
				e := d.ov[x : x+16]
				if le.Uint16(e[10:]) != 9 {
					continue
				}
				tw, ok := wallTwinOf(int(le.Uint16(e[12:])))
				if !ok || le.Uint16(e[6:]) == uint16(flagAfterDD)|flagSet {
					continue
				}
				if i == 0 {
					t.Errorf("overlay %d: exit %d to %d without a row before it", o, le.Uint16(e[4:]), le.Uint16(e[12:]))
					continue
				}
				p := d.ov[rows[i-1] : rows[i-1]+16]
				if le.Uint16(p[6:]) != uint16(flagAfterDD)|flagSet || int(le.Uint16(p[12:])) != tw || !bytes.Equal(p[:6], e[:6]) || !bytes.Equal(p[14:], e[14:]) {
					t.Errorf("overlay %d: exit %d: row before it % x", o, le.Uint16(e[4:]), p)
				}
			}
		}
	}
	// the music is chosen by the area group (arm9 table, rows by group 0x1f40): the twins keep it
	for _, w := range wallTwins {
		if le.Uint16(b9[ML.AreaTab+12*w.Twin+8:]) != le.Uint16(a9[ML.AreaTab+12*w.Area+8:]) {
			t.Errorf("%s: twin in another area group", w.Folder)
		}
	}
}

// ROM=... OUT=dir go test -run WallDaylightPictures: writes the wall's
// backdrops before and after (for a look; nothing is written without OUT).
func TestWallDaylightPictures(t *testing.T) {
	r, err := LoadROM(os.Getenv("ROM"))
	out := os.Getenv("OUT")
	if err != nil || out == "" {
		t.Skip("set ROM and OUT to run")
	}
	day, err := r.daySky()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"bnri_wall_3"} {
		data, _, err := r.plainFile("mapdata/flmap/" + f + "/" + f + ".nsbtx")
		if err != nil {
			t.Fatal(err)
		}
		after := append([]byte(nil), data...)
		if err := wallDaylight(after, f, day); err != nil {
			t.Fatal(err)
		}
		for _, ti := range listTextures(data, nil) {
			a, b := texturePNG(data, ti), texturePNG(after, ti)
			if !bytes.Equal(a, b) {
				os.WriteFile(out+"/"+f+"_"+ti.Name+"_vorher.png", a, 0644)
				os.WriteFile(out+"/"+f+"_"+ti.Name+"_nachher.png", b, 0644)
			}
		}
	}
}

// After the end the panorama's sea is free of ice: a floe on the deep blue
// sea becomes sea like the sea beside it, a single pale sparkle of the sea
// stays, and the pale violet shade of a hill stays land (no ROM needed: a
// made-up picture).
func TestWallPanoramaNoIce(t *testing.T) {
	const w, h = 64, 64
	sea := color.NRGBA{16, 16, 74, 255}   // the eclipse sea (hue 240, s 0.78)
	pale := color.NRGBA{66, 66, 99, 255}  // a floe's top (hue 240, s 0.33)
	land := color.NRGBA{60, 40, 90, 255}  // land (hue 264, not saturated enough for sky)
	shade := color.NRGBA{82, 66, 90, 255} // the pale shade of a hill on land (hue 280, s 0.27)
	sky := color.NRGBA{120, 40, 200, 255} // the eclipse sky
	px := make([]color.NRGBA, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := sea
			switch {
			case y < 8:
				c = sky
			case x >= 40:
				c = land
			}
			if y >= 30 && y < 38 && x >= 10 && x < 26 {
				c = pale
			}
			if y >= 30 && y < 38 && x >= 46 && x < 60 {
				c = shade
			}
			px[y*w+x] = c
		}
	}
	px[20*w+30] = pale // a sparkle on the sea
	day := &skyPair{}
	for i := 0; i < 16; i++ {
		v := uint8(100 + 8*i)
		day.day = append(day.day, color.NRGBA{v / 2, v, 255, 255})
		day.ecl = append(day.ecl, color.NRGBA{v / 2, 0, v, 255})
	}
	out := wallPanorama(px, w, h, 0, 1, day)
	same := func(a, b color.NRGBA) bool {
		d := func(p, q uint8) int { return max(int(p)-int(q), int(q)-int(p)) }
		return d(a.R, b.R) <= 3 && d(a.G, b.G) <= 3 && d(a.B, b.B) <= 3
	}
	for y := 28; y < 40; y++ {
		for x := 8; x < 28; x++ {
			if !same(out[y*w+x], out[y*w+2]) {
				t.Fatalf("floe at %d,%d: %v, the sea beside it %v", x, y, out[y*w+x], out[y*w+2])
			}
		}
	}
	hsv := func(x, y int) (float64, float64, float64) { return rgbToHSV(out[y*w+x]) }
	_, _, vSea := hsv(30, 50)
	if hh, s, v := hsv(30, 20); v <= vSea || s < 0.3 || hh < 190 || hh > 230 {
		t.Errorf("sparkle: h %.0f s %.2f v %.2f (sea v %.2f), want a light spot of the sea", hh, s, v, vSea)
	}
	_, _, vLand := hsv(52, 50)
	if hh, _, v := hsv(53, 34); v > vLand+0.15 || hh < 15 || hh > 50 {
		t.Errorf("hill shade on land: h %.0f v %.2f (land v %.2f), want land", hh, v, vLand)
	}

	// The big floe at the front: its middle far from the sea, its shaded side
	// with texels of the land's colour (the palette's hue jumps, and a band
	// of the land's own deeper violet), its bottom in the fade to black. All
	// of it, the fade too, becomes the sea beside it.
	const fw, fh = 96, 48
	top := color.NRGBA{90, 90, 123, 255} // hue 240, s 0.27, v 0.48
	side := color.NRGBA{58, 58, 74, 255} // hue 240, s 0.22, v 0.29
	jump := color.NRGBA{66, 58, 74, 255} // hue 270: the land's hue
	front := make([]color.NRGBA, fw*fh)
	for y := 0; y < fh; y++ {
		for x := 0; x < fw; x++ {
			c := sea
			switch {
			case y < 4:
				c = sky
			case y >= 16 && y < 36 && x >= 8 && x < 88:
				c = side
				switch {
				case y < 19:
					c = top
				case y >= 31 && y < 34 && x >= 30 && x < 70:
					c = land
				case (x+y)%3 == 0:
					c = jump
				}
			}
			if y >= 36 { // the fade at the bottom
				f := 1 - float64(y-35)/12
				c = color.NRGBA{uint8(float64(c.R) * f * 0.5), uint8(float64(c.G) * f * 0.5), uint8(float64(c.B) * f * 0.5), 255}
			}
			front[y*fw+x] = c
		}
	}
	out = wallPanorama(front, fw, fh, 0, 1, day)
	for y := 14; y < fh; y++ {
		for x := 8; x < 88; x++ {
			if !same(out[y*fw+x], out[y*fw+2]) {
				t.Fatalf("front floe at %d,%d: %v, the sea beside it %v", x, y, out[y*fw+x], out[y*fw+2])
			}
		}
	}
}

// Single texels and small clusters of the land's hue on the open sea (the
// palette's 5-bit steps make a sea texel's hue jump into the land's) become
// sea like the sea beside them, not sand-coloured specks; an island stays
// land, a pale sparkle of the sea stays a light spot (no ROM needed).
func TestWallPanoramaNoSpecks(t *testing.T) {
	const w, h = 64, 64
	sea := color.NRGBA{16, 16, 74, 255}
	land := color.NRGBA{60, 40, 90, 255}
	pale := color.NRGBA{66, 66, 99, 255}
	sky := color.NRGBA{120, 40, 200, 255}
	px := make([]color.NRGBA, w*h)
	for i := range px {
		px[i] = sea
		if i < 8*w {
			px[i] = sky
		}
	}
	for y := 14; y < 20; y++ { // an island, 10 by 6
		for x := 40; x < 50; x++ {
			px[y*w+x] = land
		}
	}
	specks := [][2]int{{20, 40}, {30, 50}, {31, 50}, {30, 51}, {31, 51}, {44, 44}, {45, 45}, {46, 44}}
	for _, p := range specks {
		px[p[1]*w+p[0]] = land
	}
	px[30*w+12] = pale // a sparkle
	day := &skyPair{}
	for i := 0; i < 16; i++ {
		v := uint8(100 + 8*i)
		day.day = append(day.day, color.NRGBA{v / 2, v, 255, 255})
		day.ecl = append(day.ecl, color.NRGBA{v / 2, 0, v, 255})
	}
	out := wallPanorama(px, w, h, 0, 1, day)
	same := func(a, b color.NRGBA) bool {
		d := func(p, q uint8) int { return max(int(p)-int(q), int(q)-int(p)) }
		return d(a.R, b.R) <= 3 && d(a.G, b.G) <= 3 && d(a.B, b.B) <= 3
	}
	ref := out[56*w+5]
	for _, p := range specks {
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				if c := out[(p[1]+dy)*w+p[0]+dx]; !same(c, ref) {
					t.Fatalf("speck at %d,%d: %v at %+d,%+d, the sea %v", p[0], p[1], c, dx, dy, ref)
				}
			}
		}
	}
	if hh, _, _ := rgbToHSV(out[17*w+45]); hh < 15 || hh > 50 {
		t.Errorf("island: hue %.0f, want land", hh)
	}
	_, _, vSea := rgbToHSV(ref)
	if hh, s, v := rgbToHSV(out[30*w+12]); v <= vSea || s < 0.3 || hh < 190 || hh > 230 {
		t.Errorf("sparkle: h %.0f s %.2f v %.2f (sea v %.2f), want a light spot of the sea", hh, s, v, vSea)
	}
}

// Where the sea takes over a floe next to the coast, the coast fades from
// land to sea as the untouched coast beside it does, not with a hard edge
// that follows the squares the floe's patch grows by (the stair-stepped
// coast). The coast is diagonal, with a band of pale shallows of a hue
// between the sea's and the land's in front of it; a floe lies one texel off
// the shallows (no ROM needed: a made-up picture).
func TestWallPanoramaSmoothCoast(t *testing.T) {
	const w, h = 96, 64
	sea := color.NRGBA{16, 16, 74, 255}
	land := color.NRGBA{60, 40, 90, 255}
	shallows := color.NRGBA{51, 45, 89, 255} // hue 248, s 0.49
	pale := color.NRGBA{66, 66, 99, 255}
	sky := color.NRGBA{120, 40, 200, 255}
	coast := func(y int) int { return 30 + (y-8)/2 }
	px := make([]color.NRGBA, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := sea
			switch {
			case y < 8:
				c = sky
			case x < coast(y):
				c = land
			case x < coast(y)+4:
				c = shallows
			case y >= 28 && y < 44 && x >= coast(y)+5 && x < 70:
				c = pale
			}
			px[y*w+x] = c
		}
	}
	day := &skyPair{}
	for i := 0; i < 16; i++ {
		v := uint8(100 + 8*i)
		day.day = append(day.day, color.NRGBA{v / 2, v, 255, 255})
		day.ecl = append(day.ecl, color.NRGBA{v / 2, 0, v, 255})
	}
	out := wallPanorama(px, w, h, 0, 1, day)
	// the biggest colour step between two texels side by side across the coast
	step := func(y int) int {
		m := 0
		for x := coast(y) - 4; x < coast(y)+8; x++ {
			a, b := out[y*w+x], out[y*w+x+1]
			m = max(m, abs(int(a.R)-int(b.R)), abs(int(a.G)-int(b.G)), abs(int(a.B)-int(b.B)))
		}
		return m
	}
	ref := 0
	for y := 10; y < 20; y++ { // the untouched coast
		ref = max(ref, step(y))
	}
	for y := 24; y < 50; y++ {
		if s := step(y); s > ref+15 {
			t.Errorf("row %d: a step of %d across the coast, the untouched coast %d", y, s, ref)
		}
	}
	if a, b := out[36*w+60], out[36*w+90]; abs(int(a.R)-int(b.R)) > 3 || abs(int(a.G)-int(b.G)) > 3 || abs(int(a.B)-int(b.B)) > 3 {
		t.Errorf("floe: %v, the sea %v", a, b)
	}
}

// The dark fade at the bottom of the panorama stays one smooth band below a
// bay: its texels are too dark to tell land from sea, and what the land holds
// above it (a pale rim with a stair-stepped edge in the bay) once went down
// it in columns, so that the fade came out in blocks of land and sea side by
// side. Below the land it stays the land's, below the open sea the sea's (no
// ROM needed: a made-up picture).
func TestWallPanoramaSmoothFade(t *testing.T) {
	const w, h = 96, 64
	sea := color.NRGBA{16, 16, 74, 255}
	land := color.NRGBA{60, 40, 90, 255}
	pale := color.NRGBA{66, 66, 99, 255}
	sky := color.NRGBA{120, 40, 200, 255}
	// the fade: from fade0 the picture goes over four rows into a dark
	// band of one colour per row, darker row by row
	const fade0 = 46
	dark := func(c color.NRGBA, y int) color.NRGBA {
		if y < fade0 {
			return c
		}
		t := math.Min(1, float64(y-fade0+1)/4)
		k := math.Max(0, 56-4*float64(y-fade0))
		d := [3]float64{k / 2, k / 2, k}
		o := [3]float64{float64(c.R), float64(c.G), float64(c.B)}
		for j := range o {
			o[j] = o[j]*(1-t) + d[j]*t
		}
		return color.NRGBA{uint8(o[0]), uint8(o[1]), uint8(o[2]), 255}
	}
	px := make([]color.NRGBA, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := sea
			switch {
			case y < 8:
				c = sky
			case x < 24:
				c = land
			case y >= 34 && x < 24+4*((y-30)/4): // the rim in the bay, in steps
				c = pale
			}
			px[y*w+x] = dark(c, y)
		}
	}
	day := &skyPair{}
	for i := 0; i < 16; i++ {
		v := uint8(100 + 8*i)
		day.day = append(day.day, color.NRGBA{v / 2, v, 255, 255})
		day.ecl = append(day.ecl, color.NRGBA{v / 2, 0, v, 255})
	}
	out := wallPanorama(px, w, h, 0, 1, day)
	for y := fade0 + 3; y < h; y++ { // the band: one colour in the picture
		for x := 0; x+1 < w; x++ {
			a, b := out[y*w+x], out[y*w+x+1]
			if s := max(abs(int(a.R)-int(b.R)), abs(int(a.G)-int(b.G)), abs(int(a.B)-int(b.B))); s > 4 {
				t.Errorf("fade row %d: a step of %d between x %d and %d", y, s, x, x+1)
			}
		}
		if l, s := out[y*w+4], out[y*w+90]; y < h-6 && !(l.R > l.B && s.B > s.R) {
			t.Errorf("fade row %d: below the land %v, below the sea %v", y, l, s)
		}
	}
}
