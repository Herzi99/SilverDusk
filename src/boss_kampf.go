package main

// Boss battles put together in the builder: the battle side.
//
// The game starts a battle with a group of the enemy overlay (ovl 340 in
// both versions: 503 groups of 24 bytes, u32 layout, then five u32 slots
// enemy | min<<16 | max<<24; then 221 enemies of 88 bytes). The battle code
// (ovl 337, loaded in place of ovl 0) reads what it needs there when the
// battle starts (EU addresses, the US ones are found by the same code):
//
//   - 0x210f0f0 keeps the group at battle+0x2a0; the background is the
//     encounter zone of the place (save+0x2c5c) mod 100, at battle+0x2ac,
//     changed for a few of the game's own boss groups;
//   - 0x210ef1c and 0x210f17c call the music routine 0x210eb88 (group): a list of the
//     game's boss groups and their pieces, else the normal battle theme
//     chosen by story flags; its end 0x210ee7c plays piece r5 unless it
//     plays already (r4 = the current piece, 0x2077528);
//   - 0x210f35c calls 0x21715a4 (ovl 340 code), which lists the enemies of
//     the group; then 0x210f3dc calls 0x2170c18 (fighter, enemy, 0) for each,
//     which copies the enemy's row into its fighter (coins +0x18a, item
//     +0x18c, its chance +0x18e, experience +0x190), so a row changed only
//     around that call changes only this battle;
//   - a fighter that falls with an item drops it when (0x20000 >> chance) is
//     more than a random u16 (chance 1 always, 2 half, 3 a quarter, …), into
//     the battle's list of six (battle+0x19cd0, the cheapest one gives way);
//     coins and experience add up at battle+0x19cc4 / +0x19cc8;
//   - after a win 0x2147194 (called at 0x21470c4) gives the coins, then the
//     items of the list one by one with the battle's message „X gefunden!“
//     (battle text 82); with a full bag the item waits in save+0x2c58, as
//     the game does it.
//
// The mode of the battle (save+0x2c52, set by the battle call) says whether
// the party can flee: 0 yes (a lost battle sends it to the last sanctum),
// 1 no (lost: the same), 2 no, and a lost battle brings the party back to
// the place it came from with 1 HP (the game's own boss battles).
//
// For the project's bosses the build writes their groups into unused test
// groups of the enemy overlay (1–59, enemy families the game never fights),
// and small routines into the instruction memory (ITCM, filled from arm9
// when the game starts; the game uses 0x2d60 of its 0x8000 bytes), called
// in place of the routines above:
//
//	start  (music):  a boss of the table? its mode, background and music;
//	                 remembers the boss; else the game's music routine
//	built  (enemy list): the game's routine, then the boss's loot into
//	                 the list of drops and its coins
//	enemy  (fighter): the boss's own row of the enemy in the table around
//	                 the game's routine
//	won    (reward): the boss's story flag, then the game's reward
//
// The boss table (one record per boss, kampfRecord) lies behind the code.

import (
	"bytes"
	"errors"
	"fmt"
	"math"
)

// bossGroupPool: the groups the build may use for bosses (test lineups of
// the enemy families, kind 2, never fought in the game).
const (
	bossGroupFirst = 1
	bossGroupLast  = 59
)

// kampfEnemyMax: the most enemies of one battle (the battle's places), and
// of one kind (a group's slot).
const (
	kampfEnemyMax = 5
	kampfKindMax  = 3
	kampfLootMax  = 6 // the battle's list of drops
)

// battleHooks: where the routines are in the battle overlay (ovl 337).
type battleHooks struct {
	ovl                    int
	musicCalls             []uint32 // the calls of the music routine (two: at the battle's start and before the enemies)
	musicFn                uint32
	musicTail, musicVar    uint32 // its end (piece in r5) and the current piece
	buildCall, buildFn     uint32 // the call that lists the group's enemies
	enemyCall, enemyFn     uint32 // the call that makes one fighter of an enemy's row
	wonCall, wonFn         uint32 // the call of the reward routine
	actCall, actFn         uint32 // the call of the routine that carries out one action
	msgQueue               uint32 // queues a battle message (queue, 5, message) or its name (queue, 1, fighter)
	fighters               uint32 // the enemies' fighters (0x194 bytes each, eight)
	msgFetch, nameCopy     uint32 // a text by number; a fighter's name from a text (enemy overlay)
	enemyTab, groupTab     uint32 // RAM addresses of the tables in ovl 340
	enemyOvl, enemyGroupAt int
}

// armBL: the target of an ARM bl at addr (0 if it is none).
func armBL(w, addr uint32) uint32 {
	if w&0x0F000000 != 0x0B000000 || w>>28 != 0xE {
		return 0
	}
	off := int32(w<<8) >> 6
	return uint32(int32(addr) + 8 + off)
}

// armBLTo: the bl at addr to target.
func armBLTo(addr, target uint32) uint32 {
	off := (int32(target) - int32(addr+8)) >> 2
	return 0xEB000000 | uint32(off)&0xFFFFFF
}

// findWords: the offsets where the words ws follow each other (word aligned).
func findWords(b []byte, ws ...uint32) []int {
	pat := make([]byte, 4*len(ws))
	for i, w := range ws {
		le.PutUint32(pat[4*i:], w)
	}
	var out []int
	for o := 0; o+len(pat) <= len(b); o += 4 {
		if bytes.Equal(b[o:o+len(pat)], pat) {
			out = append(out, o)
		}
	}
	return out
}

// armLit: the value an ARM ldr rX, [pc, #imm] at offset o loads.
func armLit(b []byte, o int) (uint32, bool) {
	w := le.Uint32(b[o:])
	if w&0x0F7F0000 != 0x051F0000 || w&0x00800000 == 0 {
		return 0, false
	}
	l := o + 8 + int(w&0xFFF)
	if l+4 > len(b) {
		return 0, false
	}
	return le.Uint32(b[l:]), true
}

// findBattleHooks finds the routines in the ROM's battle overlay.
func (r *ROM) findBattleHooks() (*battleHooks, error) {
	const ovl = 337
	ov, err := r.overlay(ovl)
	if err != nil {
		return nil, err
	}
	ovt := le.Uint32(r.Data[0x50:])
	base := le.Uint32(r.Data[ovt+32*ovl+4:])
	h := &battleHooks{ovl: ovl}
	at := func(o int) uint32 { return base + uint32(o) }
	// the music routine's end: ldr r0,[r4]; cmp r0,r5; popeq {r3,r4,r5,pc};
	// cmp r5,#0xa
	t := findWords(ov, 0xE5940000, 0xE1500005, 0x08BD8038, 0xE355000A)
	if len(t) != 1 {
		return nil, errors.New("Bosskampf: Musik des Kampfs nicht gefunden")
	}
	h.musicTail = at(t[0])
	// the routine: push {r3,r4,r5,lr}; ldr r2,=0x1b5; ldr r4,=current piece
	for o := t[0] - 4; o >= 0 && o > t[0]-0x800; o -= 4 {
		if le.Uint32(ov[o:]) != 0xE92D4038 {
			continue
		}
		if v, ok := armLit(ov, o+4); ok && v == 0x1b5 {
			if p, ok := armLit(ov, o+8); ok {
				h.musicFn, h.musicVar = at(o), p
			}
		}
		break
	}
	// the enemies: ldr r2,[r7,#0x2a0]; add r1,sp,#0xb8; mov r0,r7; bl
	if b := findWords(ov, 0xE59722A0, 0xE28D10B8, 0xE1A00007); len(b) == 1 {
		o := b[0] + 12
		h.buildCall = at(o)
		h.buildFn = armBL(le.Uint32(ov[o:]), h.buildCall)
	}
	// one fighter of an enemy: mla r8,r5,r2,r0; mov r0,r8; mov r2,#0; bl
	if b := findWords(ov, 0xE0280295, 0xE1A00008, 0xE3A02000); len(b) == 1 {
		o := b[0] + 12
		h.enemyCall = at(o)
		h.enemyFn = armBL(le.Uint32(ov[o:]), h.enemyCall)
	}
	if b := findWords(ov, 0xE0280295, 0xE1A00008, 0xE3A02000); len(b) == 1 && b[0] >= 8 {
		if v, ok := armLit(ov, b[0]-8); ok {
			h.fighters = v
		}
	}
	// carrying out an action: push {r3-fp,lr}; sub sp,sp,#0x228; mov sb,r0
	if v := findWords(ov, 0xE92D4FF8, 0xE24DDF8A, 0xE1A09000); len(v) == 1 {
		h.actFn = at(v[0])
	}
	// the battle's messages: the seal of a fighter broken (ldrb r0,[r6,#0x14d];
	// cmp r0,#0; …; mov r1,#5; …; bl queue)
	for _, o := range findWords(ov, 0xE5D6014D, 0xE3500000) {
		five := false
		for k := o + 8; k < o+40 && k+4 <= len(ov); k += 4 {
			w := le.Uint32(ov[k:])
			if w == 0xE3A01005 {
				five = true
			}
			if t := armBL(w, at(k)); t != 0 && five {
				if h.msgQueue != 0 && h.msgQueue != t {
					return nil, errors.New("Bosskampf: Meldungen des Kampfs nicht eindeutig")
				}
				h.msgQueue = t
				break
			}
		}
	}
	// the reward: mov r5,#7; mov r0,r5; mov r1,#0x50 (the victory fanfare) in
	// the routine; its start is the push before
	if v := findWords(ov, 0xE3A05007, 0xE1A00005, 0xE3A01050); len(v) == 1 {
		for o := v[0]; o >= 0 && o > v[0]-0x100; o -= 4 {
			if le.Uint32(ov[o:]) == 0xE92D4FF8 {
				h.wonFn = at(o)
				break
			}
		}
	}
	for o := 0; o+4 <= len(ov); o += 4 {
		w := le.Uint32(ov[o:])
		switch armBL(w, at(o)) {
		case 0:
		case h.musicFn:
			h.musicCalls = append(h.musicCalls, at(o))
		case h.actFn:
			if h.actCall != 0 {
				return nil, errors.New("Bosskampf: Aktion zweimal gerufen")
			}
			h.actCall = at(o)
		case h.wonFn:
			if h.wonCall != 0 {
				return nil, errors.New("Bosskampf: Belohnung zweimal gerufen")
			}
			h.wonCall = at(o)
		}
	}
	if h.musicFn == 0 || len(h.musicCalls) == 0 || len(h.musicCalls) > 2 || h.buildFn == 0 || h.enemyFn == 0 || h.wonFn == 0 || h.wonCall == 0 ||
		h.actCall == 0 || h.msgQueue == 0 || h.fighters == 0 {
		return nil, errors.New("Bosskampf: Kampfcode dieser Fassung nicht erkannt")
	}
	g, err := LoadGame(r, r.defaultLang())
	if err != nil {
		return nil, err
	}
	eb := le.Uint32(r.Data[ovt+uint32(32*g.L.EnemyOvl)+4:])
	h.enemyOvl, h.enemyGroupAt = g.L.EnemyOvl, g.L.GroupOff
	h.enemyTab, h.groupTab = eb+uint32(g.L.EnemyOff), eb+uint32(g.L.GroupOff)
	// the enemy's name: ldr r0,=0x100016e (battle text 366, the first
	// enemy's name); add r0,r7,r0; bl fetch; mov r1,r0; mov r0,r5; bl copy
	eo, err := r.overlay(g.L.EnemyOvl)
	if err != nil {
		return nil, err
	}
	for o := 0; o+20 <= len(eo); o += 4 {
		if v, ok := armLit(eo, o); !ok || v != enemyNameMsg || le.Uint32(eo[o+4:]) != 0xE0870000 || le.Uint32(eo[o+12:]) != 0xE1A01000 || le.Uint32(eo[o+16:]) != 0xE1A00005 {
			continue
		}
		h.msgFetch = armBL(le.Uint32(eo[o+8:]), eb+uint32(o+8))
		h.nameCopy = armBL(le.Uint32(eo[o+20:]), eb+uint32(o+20))
	}
	if h.msgFetch == 0 || h.nameCopy == 0 {
		return nil, errors.New("Bosskampf: Namen der Gegner nicht gefunden")
	}
	return h, nil
}

// Battle texts: messages of the battle file (msg_battle) are 0x1000000 | n;
// the enemies' names start at 366 (the enemy 11). Fighters' status +0x14d:
// the low three bits are the turns their Psynergy stays sealed (the game's
// Bind sets 7; 0x213ecd8 EU breaks it with message 181).
const (
	battleMsg      = 0x1000000
	enemyNameMsg   = battleMsg | 366
	msgSealBroken  = battleMsg | 181
	fighterSealOff = 0x14d
	fighterSize    = 0x194
	fighterIDOff   = 0x134
	fighterHPOff   = 0x52
	enemyFighters  = 8
	charSize       = 0x15c // a character of the save (+0x28 the first)
	charFirst      = 0x28
	partyOrderOff  = 0x2bee // the party's characters, 0xff ends
	battleQueueOff = 0x18ef0
)

// ITCM: the game's instruction memory, filled from arm9 by its start code
// (the first autoload block: 0x2d40 bytes of code, 0x20 of zeros). What
// follows is the SDK's ITCM arena, free memory the game uses; the code goes
// in front of it and the arena starts behind the code.
const (
	itcmBase = 0x1ff8000
	itcmSize = 0x8000
)

// itcmAppend puts code at the end of the ITCM block of arm9 and returns its
// address (one append after another: the boss battles, then the portraits
// of figurbild.go). The block grows by the zeros it had (the game's variables stay
// where they are) and the code; what follows it in arm9 (the DTCM block and
// the list of blocks) moves back, and the module parameters with it.
func (r *ROM) itcmAppend(code []byte) (uint32, error) {
	a9, pp, err := r.arm9Dec()
	if err != nil {
		return 0, err
	}
	// a second append goes behind the first: the block has no zeros left
	// then, and the arena's literal names the end of the first
	ls, lend, data := le.Uint32(a9[pp:]), le.Uint32(a9[pp+4:]), le.Uint32(a9[pp+8:])
	if ls < 0x2000000 || lend < ls || int(lend-0x2000000) != len(a9) || (lend-ls)%12 != 0 {
		return 0, errors.New("ITCM: Ladeliste nicht erkannt")
	}
	first := int(ls - 0x2000000)
	if le.Uint32(a9[first:]) != itcmBase {
		return 0, errors.New("ITCM: erster Block ist nicht ITCM")
	}
	size, bss := le.Uint32(a9[first+4:]), le.Uint32(a9[first+8:])
	for len(code)%4 != 0 {
		code = append(code, 0)
	}
	at := itcmBase + size + bss
	if at+uint32(len(code)) > itcmBase+itcmSize {
		return 0, fmt.Errorf("ITCM: %d Bytes zu viel (Bosskämpfe)", int(at)+len(code)-itcmBase-itcmSize)
	}
	// the SDK's ITCM arena (free ITCM the game may use) starts at the end of
	// the block; one literal of arm9 (OS_GetArenaLo, EU 0x2054a14) says so
	var arena []int
	for o := 0; o+4 <= int(data-0x2000000); o += 4 {
		if le.Uint32(a9[o:]) == at {
			arena = append(arena, o)
		}
	}
	if len(arena) != 1 {
		return 0, errors.New("ITCM: Anfang des freien Speichers nicht gefunden")
	}
	end := int(data-0x2000000) + int(size) // end of the ITCM data in arm9
	ins := append(make([]byte, bss), code...)
	out := append(append(append([]byte(nil), a9[:end]...), ins...), a9[end:]...)
	grow := uint32(len(ins))
	nf := first + int(grow)
	le.PutUint32(out[nf+4:], size+grow)
	le.PutUint32(out[nf+8:], 0)
	le.PutUint32(out[pp:], ls+grow)
	le.PutUint32(out[pp+4:], lend+grow)
	le.PutUint32(out[arena[0]:], at+uint32(len(code)))
	r.newArm9 = out
	r.itcmUsed = true
	return at, nil
}

// kampfRecord is one boss of the table behind the routines.
//
//	+0  u16 group      +2  u16 story flag set by a win (0 none)
//	+4  u16 music      +6  u16 background (0xffff: the game's)
//	+8  u8 mode        +9  u8 loot items  +10 u8 enemy rows  +11 0
//	+12 u32 coins
//	+16 six loot items: u16 item, u16 chance (a random u16 below it; 0 always)
//	+40 u16 the enemy that is a Psynergy vortex (0: none)  +42 0
//	+44 the enemy rows (88 bytes each, as in the enemy table)
type kampfRecord struct {
	Group, Flag int
	Music, BG   int // -1: the game's
	Mode        int
	Coins       int
	Loot        [][2]int // item, chance in 1/65536 (0: always)
	Vortex      int      // the enemy that is a Psynergy vortex (0: none)
	Rows        [][]byte
}

const kampfRecHead = 44

func (k *kampfRecord) bytes() []byte {
	b := make([]byte, kampfRecHead, kampfRecHead+enemySize*len(k.Rows))
	le.PutUint16(b[0:], uint16(k.Group))
	le.PutUint16(b[2:], uint16(k.Flag))
	u16 := func(v int) uint16 {
		if v < 0 {
			return 0xffff
		}
		return uint16(v)
	}
	le.PutUint16(b[4:], u16(k.Music))
	le.PutUint16(b[6:], u16(k.BG))
	b[8] = byte(k.Mode)
	b[9] = byte(len(k.Loot))
	b[10] = byte(len(k.Rows))
	le.PutUint16(b[40:], uint16(k.Vortex))
	le.PutUint32(b[12:], uint32(k.Coins))
	for i, l := range k.Loot {
		if i >= kampfLootMax {
			break
		}
		le.PutUint16(b[16+4*i:], uint16(l[0]))
		le.PutUint16(b[18+4*i:], uint16(l[1]))
	}
	for _, row := range k.Rows {
		b = append(b, row...)
	}
	return b
}

// lootChance: the threshold of a chance in percent (0 or 100: always).
func lootChance(pct int) int {
	if pct <= 0 || pct >= 100 {
		return 0
	}
	return max(1, int(math.Round(float64(pct)*65536/100)))
}

// dropRate: the game's chance of an enemy's item (1 always, 2 half, …)
// nearest to a chance in percent.
func dropRate(pct int) int {
	if pct <= 0 {
		return 0
	}
	if pct >= 100 {
		return 1
	}
	r := 1 + int(math.Round(math.Log2(100/float64(pct))))
	return min(max(r, 1), 15)
}

// battleCode makes the three routines and the table for a code start at.
// ITCM variables behind the table: the current record, the saved rows.
func battleCode(at uint32, e engineFns, h *battleHooks, recs []kampfRecord, nameMsg uint32) ([]byte, map[string]uint32, error) {
	a := &armAsm{base: at}
	entry := map[string]uint32{}
	// the variables and the table come after the code; their addresses are
	// only known then, so the code loads them from slots patched at the end
	var table []byte
	for _, k := range recs {
		table = append(table, k.bytes()...)
	}
	table = append(table, 0xff, 0xff, 0, 0)
	const (
		varCur    = 0                    // the current record (0: none)
		varSealed = 4                    // 1 while the party is sealed by a vortex
		varSaved  = 8                    // the table's row while the boss's stands there
		varSize   = varSaved + enemySize // bytes of variables
	)
	// placeholders, replaced once the code's length is known
	const tagVars, tagTable = 0xAB000000, 0xAC000000
	saveFn := e.Save
	// --- start: r0 = group, r7 = the battle; in place of the music routine
	entry["start"] = a.pc()
	a.w(0xE92D41F0) // push {r4-r8, lr}
	a.w(0xE1A04000) // mov r4, r0
	a.ldr(5, tagTable)
	find := len(a.code)
	a.w(0xE1D510B0) // ldrh r1, [r5]
	a.ldr(2, 0xffff)
	a.w(0xE1510002) // cmp r1, r2
	none := a.branch(condEQ)
	a.w(0xE1510004) // cmp r1, r4
	found := a.branch(condEQ)
	a.w(0xE5D5100A) // ldrb r1, [r5, #10]
	a.w(0xE3A02058) // mov r2, #88
	a.w(0xE0030291) // mul r3, r1, r2
	a.w(0xE285502C) // add r5, r5, #44
	a.w(0xE0855003) // add r5, r5, r3
	a.branchBack(condAL, find)
	a.here(none)
	a.ldr(1, tagVars)
	a.w(0xE3A02000) // mov r2, #0
	a.w(0xE5812000) // str r2, [r1]  no boss
	a.w(0xE1A00004) // mov r0, r4
	a.bl(h.musicFn)
	a.w(0xE8BD81F0) // pop {r4-r8, pc}
	a.here(found)
	a.ldr(1, tagVars)
	a.w(0xE5815000) // str r5, [r1]  the boss
	a.w(0xE3A02000) // mov r2, #0
	a.w(0xE5812004) // str r2, [r1, #4]  not sealed (yet)
	a.bl(saveFn)
	a.w(0xE2800B0B) // add r0, r0, #0x2c00
	a.w(0xE5D51008) // ldrb r1, [r5, #8]
	a.w(0xE1C015B2) // strh r1, [r0, #0x52]  mode
	a.w(0xE1D510B6) // ldrh r1, [r5, #6]
	a.ldr(2, 0xffff)
	a.w(0xE1510002) // cmp r1, r2
	a.w(0x158712AC) // strne r1, [r7, #0x2ac]  background
	a.w(0xE1D510B4) // ldrh r1, [r5, #4]
	a.w(0xE1510002) // cmp r1, r2
	own := a.branch(condNE)
	a.w(0xE1A00004) // mov r0, r4
	a.bl(h.musicFn)
	a.w(0xE8BD81F0) // pop {r4-r8, pc}
	a.here(own)
	// the music routine's end with r4 = current piece, r5 = the piece; it
	// pops {r3, r4, r5, pc} and so comes back here
	a.w(0xE1A00001) // mov r0, r1
	play := a.branch(condAL)
	back := len(a.code)
	a.w(0xE8BD81F0) // pop {r4-r8, pc}
	a.here(play)
	// bl to a tiny frame: push {r3,r4,r5,lr}; ldr r4,=var; mov r5,r0; b tail
	a.w(0xEB000000) // bl +0 (to the next instruction but one)
	a.branchBack(condAL, back)
	a.w(0xE92D4038) // push {r3, r4, r5, lr}
	a.ldr(4, h.musicVar)
	a.w(0xE1A05000) // mov r5, r0
	a.ldr(12, h.musicTail)
	a.w(0xE12FFF1C) // bx ip
	// --- enemy: in place of the call that makes a fighter of an enemy's
	// row (r0 the fighter, r1 the enemy, r2 0): the boss's own row of that
	// enemy, if it has one, stands in the table during the call
	entry["enemy"] = a.pc()
	a.w(0xE92D47F0) // push {r4-r10, lr}
	a.w(0xE1A08000) // mov r8, r0
	a.w(0xE1A09001) // mov r9, r1
	a.w(0xE1A0A002) // mov r10, r2
	a.w(0xE3A06000) // mov r6, #0   the table row (0: none)
	a.ldr(0, tagVars)
	a.w(0xE5905000) // ldr r5, [r0]  the boss
	a.w(0xE3550000) // cmp r5, #0
	none2 := a.branch(condEQ)
	a.w(0xE5D5300A) // ldrb r3, [r5, #10]  its rows
	a.w(0xE285102C) // add r1, r5, #44
	look := len(a.code)
	a.w(0xE3530000) // cmp r3, #0
	notFound := a.branch(condEQ)
	a.w(0xE5912000) // ldr r2, [r1]  enemy id
	a.w(0xE1520009) // cmp r2, r9
	hit := a.branch(condEQ)
	a.w(0xE2811058) // add r1, r1, #88
	a.w(0xE2433001) // sub r3, r3, #1
	a.branchBack(condAL, look)
	a.here(hit)
	// the table's row into the saved place, the boss's into the table
	a.w(0xE249200B) // sub r2, r9, #11
	a.w(0xE3A03058) // mov r3, #88
	a.w(0xE0020392) // mul r2, r2, r3
	a.ldr(3, h.enemyTab)
	a.w(0xE0826003) // add r6, r2, r3
	a.w(0xE2804008) // add r4, r0, #8  saved
	a.w(0xE3A03058) // mov r3, #88
	a.w(0xE1A02006) // mov r2, r6
	cp := len(a.code)
	a.w(0xE592C000) // ldr ip, [r2]
	a.w(0xE484C004) // str ip, [r4], #4
	a.w(0xE491C004) // ldr ip, [r1], #4
	a.w(0xE482C004) // str ip, [r2], #4
	a.w(0xE2533004) // subs r3, r3, #4
	a.branchBack(condNE, cp)
	a.here(notFound)
	a.here(none2)
	a.w(0xE1A00008) // mov r0, r8
	a.w(0xE1A01009) // mov r1, r9
	a.w(0xE1A0200A) // mov r2, r10
	a.bl(h.enemyFn)
	a.w(0xE1A0A000) // mov r10, r0
	a.w(0xE3560000) // cmp r6, #0
	back2 := a.branch(condEQ)
	// the table's row back
	a.ldr(0, tagVars)
	a.w(0xE2804008) // add r4, r0, #8
	a.w(0xE3A03058) // mov r3, #88
	cp2 := len(a.code)
	a.w(0xE494C004) // ldr ip, [r4], #4
	a.w(0xE486C004) // str ip, [r6], #4
	a.w(0xE2533004) // subs r3, r3, #4
	a.branchBack(condNE, cp2)
	a.here(back2)
	// a vortex: its own name, and the party sealed from the start
	a.ldr(0, tagVars)
	a.w(0xE5905000) // ldr r5, [r0]  the boss
	a.w(0xE3550000) // cmp r5, #0
	novx := a.branch(condEQ)
	a.w(0xE1D502B8) // ldrh r0, [r5, #40]  its vortex
	a.w(0xE1500009) // cmp r0, r9
	novx2 := a.branch(condNE)
	if nameMsg != 0 {
		a.ldr(0, nameMsg)
		a.bl(h.msgFetch)
		a.w(0xE1A01000) // mov r1, r0
		a.w(0xE1A00008) // mov r0, r8
		a.bl(h.nameCopy)
	}
	a.w(0xE1A00007) // mov r0, r7  the battle
	a.w(0xE3A01000) // mov r1, #0
	sealCall1 := len(a.code)
	a.w(0xEB000000) // bl seal (below)
	a.here(novx)
	a.here(novx2)
	a.w(0xE1A0000A) // mov r0, r10
	a.w(0xE8BD87F0) // pop {r4-r10, pc}
	// --- act: in place of the call that carries out one action (r0 the
	// battle): the party sealed while a vortex stands, before and after
	entry["act"] = a.pc()
	a.w(0xE92D4070) // push {r4, r5, r6, lr}
	a.w(0xE1A04000) // mov r4, r0
	a.w(0xE1A05001) // mov r5, r1
	a.w(0xE1A06002) // mov r6, r2
	a.w(0xE3A01000) // mov r1, #0
	sealCall2 := len(a.code)
	a.w(0xEB000000) // bl seal
	a.w(0xE1A00004) // mov r0, r4
	a.w(0xE1A01005) // mov r1, r5
	a.w(0xE1A02006) // mov r2, r6
	a.bl(h.actFn)
	a.w(0xE1A05000) // mov r5, r0
	a.w(0xE1A00004) // mov r0, r4
	a.w(0xE3A01001) // mov r1, #1  its fall may be told
	sealCall3 := len(a.code)
	a.w(0xEB000000) // bl seal
	a.w(0xE1A00005) // mov r0, r5
	a.w(0xE8BD8070) // pop {r4, r5, r6, pc}
	// seal (r0 the battle, r1 1: tell when it is lifted): while an enemy
	// fighter of the boss's vortex has HP, the Psynergy of the front party
	// (its first four characters) stays sealed (the game's status bits);
	// once none has, the seal is lifted, with the game's message
	sealAt := len(a.code)
	a.w(0xE92D47F0) // push {r4-r10, lr}
	a.w(0xE1A07000) // mov r7, r0
	a.w(0xE1A08001) // mov r8, r1
	a.ldr(9, tagVars)
	a.w(0xE5995000) // ldr r5, [r9]  the boss
	a.w(0xE3550000) // cmp r5, #0
	sOut1 := a.branch(condEQ)
	a.w(0xE1D562B8) // ldrh r6, [r5, #40]  its vortex
	a.w(0xE3560000) // cmp r6, #0
	sOut2 := a.branch(condEQ)
	a.ldr(1, h.fighters)
	a.w(0xE3A02008) // mov r2, #8
	a.w(0xE3A04000) // mov r4, #0  alive
	alive := len(a.code)
	a.w(0xE5913134) // ldr r3, [r1, #0x134]  enemy
	a.w(0xE1530006) // cmp r3, r6
	nx := a.branch(condNE)
	a.w(0xE1D135F2) // ldrsh r3, [r1, #0x52]  HP
	a.w(0xE3530000) // cmp r3, #0
	a.w(0xC3A04001) // movgt r4, #1
	a.here(nx)
	a.w(0xE2811F65) // add r1, r1, #0x194
	a.w(0xE2522001) // subs r2, r2, #1
	a.branchBack(condNE, alive)
	a.bl(saveFn)
	a.w(0xE1A05000) // mov r5, r0  the save
	a.w(0xE285AC2B) // add r10, r5, #0x2b00
	a.w(0xE28AA0EE) // add r10, r10, #0xee  the party's order
	a.w(0xE3A06000) // mov r6, #0
	a.w(0xE3540000) // cmp r4, #0
	unseal := a.branch(condEQ)
	sl := len(a.code)
	a.w(0xE7DA3006)     // ldrb r3, [r10, r6]
	a.w(0xE3530008)     // cmp r3, #8
	sk := a.branch(0x2) // bhs: none
	a.w(0xE3A0CF57)     // mov ip, #0x15c
	a.w(0xE0030C93)     // mul r3, r3, ip
	a.w(0xE0833005)     // add r3, r3, r5
	a.w(0xE2833C01)     // add r3, r3, #0x100  (+0x28+0x14d = +0x175)
	a.w(0xE5D31075)     // ldrb r1, [r3, #0x75]
	a.w(0xE3811007)     // orr r1, r1, #7
	a.w(0xE5C31075)     // strb r1, [r3, #0x75]
	a.here(sk)
	a.w(0xE2866001) // add r6, r6, #1
	a.w(0xE3560004) // cmp r6, #4
	a.branchBack(condLT, sl)
	a.w(0xE3A01001) // mov r1, #1
	a.w(0xE5891004) // str r1, [r9, #4]  sealed
	sOut3 := a.branch(condAL)
	a.here(unseal)
	a.w(0xE5991004) // ldr r1, [r9, #4]
	a.w(0xE3510000) // cmp r1, #0
	sOut4 := a.branch(condEQ)
	a.w(0xE3A01000) // mov r1, #0
	a.w(0xE5891004) // str r1, [r9, #4]
	ul := len(a.code)
	a.w(0xE7DA3006) // ldrb r3, [r10, r6]
	a.w(0xE3530008) // cmp r3, #8
	uk := a.branch(0x2)
	a.w(0xE3A0CF57) // mov ip, #0x15c
	a.w(0xE0030C93) // mul r3, r3, ip
	a.w(0xE0833005) // add r3, r3, r5
	a.w(0xE2833C01) // add r3, r3, #0x100
	a.w(0xE5D31075) // ldrb r1, [r3, #0x75]
	a.w(0xE3110007) // tst r1, #7
	uk2 := a.branch(condEQ)
	a.w(0xE3C11007) // bic r1, r1, #7
	a.w(0xE5C31075) // strb r1, [r3, #0x75]
	a.w(0xE3580000) // cmp r8, #0
	uk3 := a.branch(condEQ)
	a.w(0xE2870B60) // add r0, r7, #0x18000
	a.w(0xE2800EEF) // add r0, r0, #0xef0  the battle's messages
	a.w(0xE3A01005) // mov r1, #5
	a.ldr(2, msgSealBroken)
	a.bl(h.msgQueue)
	a.w(0xE2870B60) // add r0, r7, #0x18000
	a.w(0xE2800EEF) // add r0, r0, #0xef0
	a.w(0xE3A01001) // mov r1, #1  whose: the party member
	a.w(0xE1A02006) // mov r2, r6
	a.bl(h.msgQueue)
	a.here(uk)
	a.here(uk2)
	a.here(uk3)
	a.w(0xE2866001) // add r6, r6, #1
	a.w(0xE3560004) // cmp r6, #4
	a.branchBack(condLT, ul)
	a.here(sOut1)
	a.here(sOut2)
	a.here(sOut3)
	a.here(sOut4)
	a.w(0xE8BD87F0) // pop {r4-r10, pc}
	for _, c := range []int{sealCall1, sealCall2, sealCall3} {
		off := (sealAt - c - 2) & 0xFFFFFF
		a.code[c] = 0xEB000000 | uint32(off)
	}
	// --- built: in place of the call that lists the group's enemies (r0–r2
	// its arguments, r7 the battle): then the boss's loot and coins
	entry["built"] = a.pc()
	a.w(0xE92D47F0) // push {r4-r10, lr}
	a.bl(h.buildFn)
	a.w(0xE1A0A000) // mov r10, r0
	a.ldr(0, tagVars)
	a.w(0xE5905000) // ldr r5, [r0]  the boss
	a.w(0xE3550000) // cmp r5, #0
	out := a.branch(condEQ)
	// a vortex: no fighter of an earlier battle counts (their HP 0; the
	// battle makes this one's fighters next)
	a.w(0xE1D502B8) // ldrh r0, [r5, #40]
	a.w(0xE3500000) // cmp r0, #0
	novx3 := a.branch(condEQ)
	a.ldr(1, h.fighters)
	a.w(0xE3A02008) // mov r2, #8
	a.w(0xE3A03000) // mov r3, #0
	clr := len(a.code)
	a.w(0xE1C135B2) // strh r3, [r1, #0x52]
	a.w(0xE2811F65) // add r1, r1, #0x194
	a.w(0xE2522001) // subs r2, r2, #1
	a.branchBack(condNE, clr)
	a.here(novx3)
	// coins
	a.w(0xE595000C) // ldr r0, [r5, #12]
	a.w(0xE2871A19) // add r1, r7, #0x19000
	a.w(0xE5912CC4) // ldr r2, [r1, #0xcc4]
	a.w(0xE0822000) // add r2, r2, r0
	a.w(0xE5812CC4) // str r2, [r1, #0xcc4]
	// loot into the list of drops (free places hold 0)
	a.w(0xE5D56009) // ldrb r6, [r5, #9]
	a.w(0xE2854010) // add r4, r5, #16
	loot := len(a.code)
	a.w(0xE3560000) // cmp r6, #0
	lootDone := a.branch(condEQ)
	a.w(0xE2466001) // sub r6, r6, #1
	a.w(0xE1D400B2) // ldrh r0, [r4, #2]  chance
	a.w(0xE3500000) // cmp r0, #0
	sure := a.branch(condEQ)
	// the battle's random numbers (battle+0x19954), as its drops use them
	a.w(0xE2871A19) // add r1, r7, #0x19000
	a.w(0xE5912954) // ldr r2, [r1, #0x954]
	a.ldr(3, 0x10dcd)
	a.w(0xE0020392) // mul r2, r2, r3
	a.w(0xE2822001) // add r2, r2, #1
	a.w(0xE5812954) // str r2, [r1, #0x954]
	a.w(0xE1A02822) // lsr r2, r2, #16
	a.w(0xE1520000) // cmp r2, r0
	skip := a.branch(condGE)
	a.here(sure)
	a.w(0xE1D400B0) // ldrh r0, [r4]      item
	a.w(0xE2871A19) // add r1, r7, #0x19000
	a.w(0xE2811D33) // add r1, r1, #0xcc0
	a.w(0xE2811010) // add r1, r1, #0x10  the list (+0x19cd0)
	a.w(0xE3A03006) // mov r3, #6
	slot := len(a.code)
	a.w(0xE5912000) // ldr r2, [r1]
	a.w(0xE3520000) // cmp r2, #0
	a.w(0x05810000) // streq r0, [r1]
	put := a.branch(condEQ)
	a.w(0xE2811004) // add r1, r1, #4
	a.w(0xE2533001) // subs r3, r3, #1
	a.branchBack(condNE, slot)
	a.here(put)
	a.here(skip)
	a.w(0xE2844004) // add r4, r4, #4
	a.branchBack(condAL, loot)
	a.here(lootDone)
	a.here(out)
	a.w(0xE1A0000A) // mov r0, r10
	a.w(0xE8BD87F0) // pop {r4-r10, pc}
	// --- won: in place of the reward routine (r0 = the battle)
	entry["won"] = a.pc()
	a.w(0xE92D4010) // push {r4, lr}
	a.w(0xE1A04000) // mov r4, r0
	a.ldr(1, tagVars)
	a.w(0xE5911000) // ldr r1, [r1]
	a.w(0xE3510000) // cmp r1, #0
	noflag := a.branch(condEQ)
	a.w(0xE1D100B2) // ldrh r0, [r1, #2]
	a.w(0xE3500000) // cmp r0, #0
	noflag2 := a.branch(condEQ)
	a.bl(e.FlagSet)
	a.here(noflag)
	a.here(noflag2)
	a.w(0xE1A00004) // mov r0, r4
	a.bl(h.wonFn)
	a.w(0xE8BD8010) // pop {r4, pc}
	code, err := a.bytes()
	if err != nil {
		return nil, nil, err
	}
	tableAt := at + uint32(len(code))
	varsAt := tableAt + uint32(len(table))
	for varsAt%4 != 0 {
		table = append(table, 0)
		varsAt++
	}
	for o := 0; o+4 <= len(code); o += 4 {
		switch le.Uint32(code[o:]) {
		case tagVars:
			le.PutUint32(code[o:], varsAt)
		case tagTable:
			le.PutUint32(code[o:], tableAt)
		}
	}
	out2 := append(append(code, table...), make([]byte, varSize)...)
	entry["table"], entry["vars"] = tableAt, varsAt
	return out2, entry, nil
}
