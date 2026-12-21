package main

import (
	"bytes"
	"testing"
)

func TestBossGroupRow(t *testing.T) {
	row, err := bossGroupRow([]BossGegner{{Gegner: 12, Anzahl: 2}, {Gegner: 22}})
	if err != nil {
		t.Fatal(err)
	}
	if le.Uint32(row) != 3 {
		t.Errorf("layout %d, want 3 (around the middle)", le.Uint32(row))
	}
	if got := le.Uint32(row[4:]); got != 12|2<<16|2<<24 {
		t.Errorf("slot 1 %#x", got)
	}
	if got := le.Uint32(row[8:]); got != 22|1<<16|1<<24 {
		t.Errorf("slot 2 %#x", got)
	}
	for i := 2; i < 5; i++ {
		if got := le.Uint32(row[4+4*i:]); got != 11 {
			t.Errorf("empty slot %d holds %#x", i+1, got)
		}
	}
	if _, err := bossGroupRow([]BossGegner{{Gegner: 12, Anzahl: 3}, {Gegner: 22, Anzahl: 3}}); err == nil {
		t.Error("six enemies in one battle accepted")
	}
	if _, err := bossGroupRow(nil); err == nil {
		t.Error("a battle without enemies accepted")
	}
	if _, err := bossGroupRow([]BossGegner{{Gegner: 999}}); err == nil {
		t.Error("an unknown enemy accepted")
	}
}

func TestBossEnemyRow(t *testing.T) {
	orig := make([]byte, enemySize)
	le.PutUint32(orig, 12)
	orig[4] = 1
	le.PutUint16(orig[6:], 18)
	if bossEnemyRow(orig, BossGegner{Gegner: 12, Anzahl: 2}) != nil {
		t.Error("a row without changes")
	}
	hp, pp, lv, exp, item := 500, 0, 120, 1234, 206
	row := bossEnemyRow(orig, BossGegner{Gegner: 12, HP: &hp, PP: &pp, Stufe: &lv, Erfahrung: &exp, Gegenstand: &item, Chance: 25})
	if row == nil {
		t.Fatal("no row")
	}
	if le.Uint32(row) != 12 || le.Uint16(row[6:]) != 500 || le.Uint16(row[8:]) != 0 || row[4] != 99 || le.Uint32(row[0x54:]) != 1234 {
		t.Errorf("values % x", row[:16])
	}
	if le.Uint16(row[0x50:]) != 206 || le.Uint16(row[0x52:]) != 3 {
		t.Errorf("drop %d rate %d, want 206 and 3 (a quarter)", le.Uint16(row[0x50:]), le.Uint16(row[0x52:]))
	}
	if !bytes.Equal(orig[:8], []byte{12, 0, 0, 0, 1, 0, 18, 0}) {
		t.Error("the original row changed")
	}
}

func TestBossWirbel(t *testing.T) {
	orig := make([]byte, enemySize)
	le.PutUint32(orig, 18)
	orig[enemyTurnsOff] = 1
	for k := 0; k < 8; k++ {
		le.PutUint16(orig[0x3a+2*k:], 1)
	}
	hp := 150
	row := bossEnemyRow(orig, BossGegner{Gegner: 18, HP: &hp, Wirbel: "versiegeln"})
	if row == nil || row[enemyTurnsOff] != 0 || le.Uint16(row[6:]) != 150 {
		t.Fatal("a vortex takes turns")
	}
	for k := 0; k < 8; k++ {
		if le.Uint16(row[0x3a+2*k:]) != 0 {
			t.Errorf("move %d", k)
		}
	}
	for _, n := range wirbelNames {
		if len([]rune(n)) > 20 {
			t.Errorf("%q is longer than a fighter's name", n)
		}
	}
}

func TestBossChances(t *testing.T) {
	for _, c := range []struct{ pct, rate int }{{100, 1}, {0, 0}, {50, 2}, {25, 3}, {12, 4}, {6, 5}, {3, 6}} {
		if got := dropRate(c.pct); got != c.rate {
			t.Errorf("dropRate(%d) = %d, want %d", c.pct, got, c.rate)
		}
	}
	if lootChance(100) != 0 || lootChance(0) != 0 || lootChance(50) != 32768 || lootChance(1) != 655 {
		t.Errorf("lootChance %d %d %d", lootChance(100), lootChance(50), lootChance(1))
	}
}

func TestKampfScript(t *testing.T) {
	c := kampfScript(&szeneKampf{Group: 59, Area: 23, Ent: 0x180})
	want := []uint32{0x5d, 0, 59, 23, 0x180, 23, 0x180, 0}
	for i, w := range want {
		if got := le.Uint32(c[4*i:]); got != w {
			t.Errorf("word %d = %#x, want %#x", i, got, w)
		}
	}
	// the scene step
	r := &ROM{}
	sc, err := r.sceneScript([]SzeneSchritt{{Art: "kampf", Boss: "b1", kampf: &szeneKampf{Group: 59, Area: 23, Ent: 0x180}}}, 0, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(sc[:32], c) || le.Uint32(sc[32:]) != 0 {
		t.Errorf("scene % x", sc)
	}
	if _, err := r.sceneScript([]SzeneSchritt{{Art: "kampf", Boss: "x"}}, 0, nil, nil, nil); err == nil {
		t.Error("a battle against a boss that is not there")
	}
}

func TestKampfRecord(t *testing.T) {
	row := make([]byte, enemySize)
	le.PutUint32(row, 22)
	k := kampfRecord{Group: 59, Flag: 0x1100, Music: 62, BG: -1, Mode: 2, Coins: 123, Loot: [][2]int{{206, 0}, {206, lootChance(50)}}, Rows: [][]byte{row}}
	b := k.bytes()
	if len(b) != kampfRecHead+enemySize {
		t.Fatalf("length %d", len(b))
	}
	if le.Uint16(b) != 59 || le.Uint16(b[2:]) != 0x1100 || le.Uint16(b[4:]) != 62 || le.Uint16(b[6:]) != 0xffff || b[8] != 2 || b[9] != 2 || b[10] != 1 || le.Uint32(b[12:]) != 123 {
		t.Errorf("head % x", b[:16])
	}
	if le.Uint16(b[16:]) != 206 || le.Uint16(b[18:]) != 0 || le.Uint16(b[22:]) != 32768 {
		t.Errorf("loot % x", b[16:28])
	}
	if le.Uint32(b[kampfRecHead:]) != 22 {
		t.Error("the enemy row")
	}
}

// TestBattleCode: the routines call the game's routines they stand in for,
// and their table and variables lie behind them.
func TestBattleCode(t *testing.T) {
	e := engineFns{FlagSet: 0x2007964, Save: 0x2003fc4}
	h := &battleHooks{musicFn: 0x210eb88, musicTail: 0x210ee7c, musicVar: 0x2077528, buildFn: 0x21715a4, enemyFn: 0x2170c18, wonFn: 0x2147194, enemyTab: 0x217734c,
		actFn: 0x213cfdc, msgQueue: 0x2140148, fighters: 0x2160f34, msgFetch: 0x201e8d8, nameCopy: 0x2005874}
	at := uint32(0x1ffad60)
	recs := []kampfRecord{{Group: 59, Flag: 0x1100, Music: -1, BG: -1, Mode: 1, Vortex: 18}}
	code, entry, err := battleCode(at, e, h, recs, battleMsg|900)
	if err != nil {
		t.Fatal(err)
	}
	calls := map[uint32]int{}
	lits := map[uint32]bool{}
	for o := 0; o+4 <= int(entry["table"]-at); o += 4 {
		w := le.Uint32(code[o:])
		if tg := armBL(w, at+uint32(o)); tg != 0 {
			calls[tg]++
		}
		lits[w] = true
	}
	for _, fn := range []uint32{h.musicFn, h.buildFn, h.enemyFn, h.wonFn, h.actFn, h.msgQueue, h.msgFetch, h.nameCopy, e.FlagSet, e.Save} {
		if calls[fn] == 0 {
			t.Errorf("no call of %#x", fn)
		}
	}
	for _, v := range []uint32{entry["table"], entry["vars"], h.musicTail, h.musicVar, h.enemyTab, h.fighters, battleMsg | 900, msgSealBroken} {
		if !lits[v] {
			t.Errorf("%#x not loaded", v)
		}
	}
	if lits[0xAB000000] || lits[0xAC000000] {
		t.Error("a placeholder left in the code")
	}
	tb := int(entry["table"] - at)
	if le.Uint16(code[tb:]) != 59 || le.Uint16(code[tb+40:]) != 18 || le.Uint16(code[tb+kampfRecHead:]) != 0xffff {
		t.Errorf("table % x", code[tb:tb+8])
	}
	for _, k := range []string{"start", "built", "enemy", "won", "act"} {
		if entry[k] < at || entry[k] >= entry["table"] || entry[k]%4 != 0 {
			t.Errorf("entry %s at %#x", k, entry[k])
		}
	}
	if int(entry["vars"]-at)+8+enemySize != len(code) {
		t.Errorf("variables: %d bytes after %#x", len(code)-int(entry["vars"]-at), entry["vars"])
	}
	if armBLTo(0x210f17c, entry["start"])>>24 != 0xEB || armBL(armBLTo(0x210f17c, entry["start"]), 0x210f17c) != entry["start"] {
		t.Error("bl to ITCM")
	}
}

func TestBossBack(t *testing.T) {
	b := Boss{X: 2, Z: 3, Dir: 180}
	x, z, dir := b.back()
	if x < 1.99 || x > 2.01 || z < 4.49 || z > 4.51 {
		t.Errorf("back at %.2f %.2f", x, z)
	}
	if dir != planGameDir(0) {
		t.Errorf("facing %#x", dir)
	}
	b.Start, b.Radius = "zone", 3
	_, z, _ = b.back()
	if z < 6.99 || z > 7.01 {
		t.Errorf("outside the circle: z %.2f", z)
	}
	if (&Boss{Nochmal: true, Flucht: true}).mode() != 2 || (&Boss{Flucht: true}).mode() != 0 || (&Boss{}).mode() != 1 {
		t.Error("modes")
	}
}

func TestBossWirbelModelParts(t *testing.T) {
	names := []string{"T_POSE", "WAIT_L", "DAMAGE", "ALL"}
	tab := frameTable(names, wirbelMotions(names, 481), 0)
	if got := motionNames(tab); len(got) != 4 || got[1] != "WAIT_L" || got[3] != "ALL" {
		t.Fatalf("motions %v", got)
	}
	// WAIT_L plays the whole swirl, the others its start
	if le.Uint16(tab[12+8:]) != 1 || le.Uint16(tab[12+10:]) != 481 || le.Uint16(tab[24+10:]) != 30 {
		t.Fatalf("frames % x", tab[:48])
	}
	// a joint animation with one joint: one translation curve, constant rotation
	it := make([]byte, 64)
	copy(it, "J\x00AC")
	le.PutUint16(it[4:], 10) // frames
	le.PutUint16(it[6:], 1)  // joints
	le.PutUint32(it[12:], 200)
	le.PutUint32(it[16:], 300)
	le.PutUint16(it[20:], 24)
	le.PutUint16(it[24:], 0x0030|0x0200|0x0100) // y, z constant; rotation constant; no scale
	le.PutUint32(it[28:], 10<<16)               // x: frames 0..10, 4 bytes each
	le.PutUint32(it[32:], 1000)
	it = append(it, make([]byte, 2000)...)
	le.PutUint16(it[44:], 0x8002) // pivot 2
	out, err := jntAlone(it)
	if err != nil {
		t.Fatal(err)
	}
	if o := int(le.Uint32(out[32:])); o < 48 || o+40 > len(out) || len(out) > 200 {
		t.Fatalf("curve at %d of %d", o, len(out))
	}
}
