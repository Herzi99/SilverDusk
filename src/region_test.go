package main

import (
	"bytes"
	"testing"
)

// fakeEnemyOverlay builds an overlay with the group table at gOff and the
// enemy table at eOff, filled with plausible values.
func fakeEnemyOverlay(size, gOff, eOff int) []byte {
	b := make([]byte, size)
	for i := range b {
		b[i] = 0xAA // junk that must not look like a table
	}
	for i := 0; i < groupCount; i++ {
		o := gOff + i*groupSize
		le.PutUint32(b[o:], uint32(i%3))
		for k := 0; k < 5; k++ {
			p := o + 4 + k*4
			le.PutUint16(b[p:], uint16(enemyFirst+1+(i+k)%(enemyCount-1)))
			b[p+2], b[p+3] = 1, 3
		}
	}
	for i := 0; i < enemyCount; i++ {
		o := eOff + i*enemySize
		for k := 0; k < enemySize; k++ {
			b[o+k] = 0
		}
		le.PutUint32(b[o:], uint32(enemyFirst+i))
		b[o+0x20] = byte(i % 5)
	}
	return b
}

func TestEnemyAndGroupScanShifted(t *testing.T) {
	// EU-like: both tables moved by the same amount
	shift := 0x120
	g := usaLayout.GroupOff + shift
	e := usaLayout.EnemyOff + shift
	b := fakeEnemyOverlay(0x14000, g, e)
	if enemyTableAt(b, usaLayout.EnemyOff) {
		t.Fatal("USA offset must not match a shifted table")
	}
	c := scan(b, 4, enemyTableAt)
	if len(c) != 1 || c[0] != e {
		t.Fatalf("enemy scan = %v, want [%#x]", c, e)
	}
	want := c[0] + (usaLayout.GroupOff - usaLayout.EnemyOff)
	if !groupTableAt(b, want) {
		t.Fatalf("group table not at expected relative offset %#x", want)
	}
}

func TestGroupScanIndependent(t *testing.T) {
	// groups moved differently from the enemies
	g, e := 0x1000, 0x8000
	b := fakeEnemyOverlay(0x14000, g, e)
	want := e + (usaLayout.GroupOff - usaLayout.EnemyOff)
	if groupTableAt(b, want) {
		t.Fatal("unexpected match at relative offset")
	}
	if got := nearest(scan(b, 4, groupTableAt), want); got != g {
		t.Fatalf("group scan = %#x, want %#x", got, g)
	}
}

func TestGroupRejectsBadEnemy(t *testing.T) {
	b := fakeEnemyOverlay(0x14000, 0x1000, 0x8000)
	le.PutUint16(b[0x1000+4+20*groupSize:], 999)
	if groupTableAt(b, 0x1000) {
		t.Fatal("table with out-of-range enemy must be rejected")
	}
}

func fakeMainOverlay(size, areaStart, encOff int) []byte {
	m := make([]byte, size)
	for i := range m {
		m[i] = 0xEE
	}
	p := areaStart
	code := 1
	for p < encOff {
		le.PutUint32(m[p:], 0x80000000|uint32(code))
		p += 4
		for k := 0; k < 3 && p < encOff; k++ {
			le.PutUint32(m[p:], uint32(code*10+k))
			p += 4
		}
		code++
	}
	for i := 0; i < encCount; i++ {
		o := encOff + i*encSize
		le.PutUint16(m[o:], 8)
		le.PutUint16(m[o+2:], uint16(i))
		for k := 0; k < 8; k++ {
			le.PutUint16(m[o+4+k*2:], uint16((i*8+k)%groupCount))
			m[o+20+k] = byte(k + 1)
		}
	}
	return m
}

func TestEncountersUSA(t *testing.T) {
	m := fakeMainOverlay(0xc0000, usaLayout.AreaListStart, usaLayout.EncOff)
	var notes []string
	e, a, err := detectEncounters(m, &notes)
	if err != nil || e != usaLayout.EncOff || a != usaLayout.AreaListStart {
		t.Fatalf("got %#x %#x %v", e, a, err)
	}
	if len(notes) != 0 {
		t.Fatalf("USA layout should not add notes: %v", notes)
	}
}

func TestEncountersShifted(t *testing.T) {
	shift := -0x2a0
	m := fakeMainOverlay(0xc0000, usaLayout.AreaListStart+shift, usaLayout.EncOff+shift)
	var notes []string
	e, a, err := detectEncounters(m, &notes)
	if err != nil {
		t.Fatal(err)
	}
	if e != usaLayout.EncOff+shift || a != usaLayout.AreaListStart+shift {
		t.Fatalf("got enc %#x areas %#x", e, a)
	}
}

func TestEncountersOtherAreaLength(t *testing.T) {
	m := fakeMainOverlay(0xc0000, 0xb0000, 0xb0200)
	var notes []string
	e, a, err := detectEncounters(m, &notes)
	if err != nil || e != 0xb0200 || a != 0xb0000 {
		t.Fatalf("got %#x %#x %v", e, a, err)
	}
}

func TestItemsAndAbilities(t *testing.T) {
	arm9 := make([]byte, 0x70000)
	off := usaLayout.ItemTable + 0x40
	for i := 0; i < itemCount; i++ {
		le.PutUint16(arm9[off+i*itemSize:], uint16(i))
	}
	var notes []string
	it, ab := detectItems(arm9, &notes)
	if it != off {
		t.Fatalf("item table %#x, want %#x", it, off)
	}
	if ab != off-abilCount*abilSize {
		t.Fatalf("ability table %#x, want directly before items", ab)
	}
	if usaLayout.ItemTable-usaLayout.AbilTable != abilCount*abilSize {
		t.Fatal("USA layout: abilities are expected right before items")
	}
}

func TestFindOneUnique(t *testing.T) {
	b := make([]byte, 0x400)
	copy(b[0x100:], narOrig)
	if i, _ := findOne(b, narOrig, narPatch); i != 0x100 {
		t.Fatalf("got %#x", i)
	}
	copy(b[0x300:], narOrig)
	if i, _ := findOne(b, narOrig, narPatch); i != -1 {
		t.Fatal("two copies must count as not found")
	}
}

func TestCameraShiftedAndPatched(t *testing.T) {
	m := make([]byte, 0x40000)
	copy(m[0x30010:], camOrig)
	var notes []string
	if got := detectCamera(m, &notes); got != 0x30010 {
		t.Fatalf("orig: %#x", got)
	}
	m2 := make([]byte, 0x40000)
	copy(m2[0x30010:], camPatch)
	if got := detectCamera(m2, &notes); got != 0x30010 {
		t.Fatalf("patched: %#x", got)
	}
	if got := detectCamera(make([]byte, 0x40000), &notes); got != -1 {
		t.Fatal("empty overlay must not match")
	}
}

func TestRegionName(t *testing.T) {
	for code, ok := range map[string]bool{"BO5E": true, "BO5P": true, "BO5J": false, "ABCD": false} {
		_, _, err := regionName(code)
		if (err == nil) != ok {
			t.Errorf("%s: err=%v", code, err)
		}
	}
	if _, v, _ := regionName("BO5P"); v {
		t.Error("EU must not be marked as verified")
	}
}

func TestLangNames(t *testing.T) {
	if langByID(3).Code != "de" || langByID(5).Code != "es" || langByID(1).Code != "en" {
		t.Fatal("DS language order")
	}
	if !bytes.Equal([]byte(msgPath("kernel", 3)), []byte("data/msg/msg_kernel.dat3")) {
		t.Fatal(msgPath("kernel", 3))
	}
}

func TestColRoundTripSynthetic(t *testing.T) {
	c := &ColFile{triSize: 52}
	c.Tris = []ColTri{
		{V: [3]Vec{{-15, 0, 15}, {15, 0, 15}, {15, 0, -15}}, N: Vec{0, 1, 0}, Attr: 0x78650000},
		{V: [3]Vec{{15, 0, -15}, {-15, 0, -15}, {-15, 0, 15}}, N: Vec{0, 1, 0}},
	}
	c.RecalcBounds()
	c.Edges = c.OpenEdges(nil)
	c.Extra = []byte{0, 0, 0, 0, 0, 0, 0, 0}
	if len(c.Edges) != 4 {
		t.Fatalf("square should have 4 rim edges, got %d", len(c.Edges))
	}
	for _, e := range c.Edges {
		// inward normal: start point plus normal must move towards the centre
		in := e.P.Add(e.N)
		if in.Len() >= e.P.Len() {
			t.Fatalf("edge normal points outward: %+v", e)
		}
	}
	b := c.Build()
	c2, err := ParseCol(b)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(c2.Build(), b) || c2.Tris[0].Attr != 0x78650000 || len(c2.Edges) != 4 {
		t.Fatal("round trip changed the file")
	}
}
