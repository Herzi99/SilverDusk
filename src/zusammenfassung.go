package main

// The story so far (Zusammenfassung): the recap the game shows on the upper
// screen when a saved game is chosen, and in the save menu.
//
// The game picks it by the story flags (arm9 EU 0x2002498): for k from 59
// down to 1 the first k whose condition holds (0x200224c: for most k one
// flag of a table of 60 u32 at EU 0x20619c8, for a few k several flags) is
// the recap; its title is message 497 + k, its text 557 + k of
// msg_buputil.dat<lang> (ovl0 EU 0x2192814 and 0x2192844 add k to
// 0x40001f1 and 0x400022d; 0x4000000 is that file).
//
// The project's recaps come after the game's. The build writes a new check
// routine in the place of the game's (0x200224c up to the loop's routine):
// a table of 120 u16, the game's flags and the project's, and the game's
// checks of several flags as lists of terms; the loop starts at 59 + N.
// The messages move to the end of msg_buputil: all titles (the game's 60,
// then the project's) and all texts after them; the two bases in ovl0
// point there. Only main missions (their steps) and story scenes give
// recaps; an entry counts once its story flag is set (a step's flag when it
// is done, a scene's when it has played). Later entries win: story scenes
// in their order, then the main missions' steps.

import (
	"errors"
	"fmt"
	"strings"
)

// recapEntry is one recap of the project.
type recapEntry struct {
	Flag  int
	Title langText
	Text  langText
}

const (
	recapGame    = 60  // the game's entries (k 0–59)
	recapMax     = 120 // room in the old table (u16)
	recapTitle   = 497
	recapText    = 557
	recapMsgFile = "data/msg/msg_buputil.dat"
)

// Zusammenfassung: a recap of a main mission step or a story scene.
type Zusammenfassung struct {
	Titel string `json:"titel"`
	Text  string `json:"text"`
	Tr    trMap  `json:"tr,omitempty"`
}

// recapEntries: the project's recaps in the order they come in the game.
func (pr *Projekt) recapEntries(r *ROM) []recapEntry {
	var out []recapEntry
	add := func(z *Zusammenfassung, flag int) {
		if z == nil || flag <= 0 || flag >= 0x2000 || strings.TrimSpace(z.Text) == "" {
			return
		}
		out = append(out, recapEntry{Flag: flag, Title: r.lt(z.Titel, z.Tr["titel"]), Text: r.lt(z.Text, z.Tr["text"])})
	}
	for i := range pr.Story {
		s := &pr.Story[i]
		if !s.Aus {
			add(s.Zusammenfassung, s.Merker)
		}
	}
	for _, m := range pr.Missionen {
		if !m.Haupt {
			continue
		}
		for _, s := range m.Schritte {
			add(s.Zusammenfassung, s.Merker)
		}
	}
	return out
}

// recapWrap: a recap's text in the lines of the upper screen (36
// characters, the game's own are 3–4 lines).
func recapWrap(s string) string {
	var lines []string
	for _, para := range strings.Split(strings.ReplaceAll(strings.TrimSpace(s), "\r", ""), "\n") {
		line := ""
		for _, w := range strings.Fields(para) {
			if line != "" && len([]rune(line))+1+len([]rune(w)) > 36 {
				lines = append(lines, line)
				line = w
				continue
			}
			if line != "" {
				line += " "
			}
			line += w
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

// recapCode: where the game picks the recap (found by its code, EU and US).
type recapCode struct {
	loop  int // file offset in arm9 of "mov r5, #0x3b"
	check int // of the check routine 0x200224c (its space up to the loop's routine)
	end   int
	title int // in ovl0: the literal 0x40001f1
	text  int // the literal 0x400022d
}

// recapGameTerms: the game's checks (0x200224c) as terms: for most k the
// flag of the table, for these k several flags that must all be set (0x4000:
// clear). Read from the game's code (EU and US have the same).
var recapGameTerms = map[int][]uint16{
	0x08: {0x873, 0x865, 0x848 | 0x4000},
	0x14: {0x901, 0x8c9},
	0x28: {0xaaf, 0x24c | 0x4000},
	0x29: {0xaaf, 0x24c},
	0x2e: {0xa75 | 0x4000, 0xabb, 0x9fc},
	0x38: {0xc69, 0x2f1, 0x2de, 0x2dc, 0x23e, 0x254},
	0x39: {0xc69 | 0x4000, 0x2f1, 0x2de, 0x2dc, 0x23e, 0x254},
	0x3a: {0xc24, 0x2f1, 0x2de, 0x2dc, 0x23e, 0x254},
}

// the literals of the check routine's pool, to know it is the routine the
// terms were read from
var recapGamePool = []uint32{0x873, 0x901, 0xaaf, 0xa75, 0xabb, 0xc69, 0x2f1, 0xc24}

func findRecapCode(a9, ov0 []byte) (recapCode, error) {
	c := recapCode{loop: -1, title: -1, text: -1}
	for o := 12; o+16 <= len(a9); o += 4 {
		// push {r4, r5, r6, lr}; mov r6, r0; mov r4, #0; mov r5, #0x3b
		if le.Uint32(a9[o-12:]) == 0xe92d4070 && le.Uint32(a9[o-8:]) == 0xe1a06000 && le.Uint32(a9[o-4:]) == 0xe3a04000 && le.Uint32(a9[o:]) == 0xe3a0503b {
			c.loop = o
		}
	}
	if c.loop < 0 {
		return c, errors.New("Zusammenfassung: die Stelle im Spiel wurde nicht gefunden")
	}
	c.end = c.loop - 12
	// the check routine: the call in the loop
	w := le.Uint32(a9[c.loop+12:])
	if w&0xff000000 != 0xeb000000 {
		return c, errors.New("Zusammenfassung: unerwarteter Code im Spiel")
	}
	c.check = c.loop + 12 + 8 + int(int32(w<<8)>>6)
	if c.check <= 0 || c.check >= c.end || le.Uint32(a9[c.check:]) != 0xe92d47f0 {
		return c, errors.New("Zusammenfassung: Prüfroutine nicht gefunden")
	}
	// its pool (in front of the loop's routine) holds the game's flags
	seen := map[uint32]bool{}
	for p := c.check; p < c.end; p += 4 {
		seen[le.Uint32(a9[p:])] = true
	}
	k := 0
	for _, v := range recapGamePool {
		if seen[v] {
			k++
		}
	}
	if k != len(recapGamePool) {
		return c, errors.New("Zusammenfassung: die Prüfroutine des Spiels ist anders als erwartet")
	}
	for o := 0; o+4 <= len(ov0); o += 4 {
		switch le.Uint32(ov0[o:]) {
		case 0x4000000 | recapTitle:
			c.title = o
		case 0x4000000 | recapText:
			c.text = o
		}
	}
	if c.title < 0 || c.text < 0 {
		return c, errors.New("Zusammenfassung: Texte im Spiel nicht gefunden")
	}
	return c, nil
}

// recapTable: the flag table (u32 by k) the check routine reads for the
// other k (its literal "ldr r2, =table; ldr r0, [r2, r0, lsl #2]").
func recapTable(a9 []byte, c recapCode) (int, error) {
	for o := c.check; o+8 <= c.end; o += 4 {
		if w := le.Uint32(a9[o:]); w&0xfffff000 == 0xe59f2000 && le.Uint32(a9[o+4:]) == 0xe7920100 {
			lit := o + 8 + int(w&0xfff)
			t := int(le.Uint32(a9[lit:])) - 0x2000000
			if t > 0 && t+4*recapGame <= len(a9) {
				return t, nil
			}
		}
	}
	return 0, errors.New("Zusammenfassung: Tabelle nicht gefunden")
}

// recapCheckCode: a new check routine (k in r0, the save in r1 as the
// game's: 0 the game being played): T[k] is a flag, or with 0x8000 the
// place in C of terms (0x4000: must be clear) ending with 0.
func recapCheckCode(at, get, tab, terms uint32) ([]byte, error) {
	a := &armAsm{base: at}
	a.w(0xE92D4070)            // push {r4, r5, r6, lr}
	a.w(0xE1A05001)            // mov r5, r1
	a.w(0xE3500000 | recapMax) // cmp r0, #recapMax
	zero1 := a.branch(0x2)     // bhs zero
	a.ldr(2, tab)
	a.w(0xE0822080) // add r2, r2, r0, lsl #1
	a.w(0xE1D240B0) // ldrh r4, [r2]
	a.w(0xE3140902) // tst r4, #0x8000
	comp := a.branch(condNE)
	a.w(0xE3540000) // cmp r4, #0
	zero2 := a.branch(condEQ)
	a.w(0xE1A00004) // mov r0, r4
	a.w(0xE1A01005) // mov r1, r5
	a.bl(get)
	a.w(0xE3500000) // cmp r0, #0
	a.w(0x13A00001) // movne r0, #1
	a.w(0xE8BD8070) // pop {r4, r5, r6, pc}
	a.here(comp)
	a.w(0xE3C44902) // bic r4, r4, #0x8000
	a.ldr(6, terms)
	a.w(0xE0866084) // add r6, r6, r4, lsl #1
	loop := len(a.code)
	a.w(0xE0D640B2) // ldrh r4, [r6], #2
	a.w(0xE3540000) // cmp r4, #0
	one := a.branch(condEQ)
	a.w(0xE3C40901) // bic r0, r4, #0x4000
	a.w(0xE1A01005) // mov r1, r5
	a.bl(get)
	a.w(0xE3500000) // cmp r0, #0
	a.w(0x13A00001) // movne r0, #1
	a.w(0xE3140901) // tst r4, #0x4000
	a.w(0x12200001) // eorne r0, r0, #1
	a.w(0xE3500000) // cmp r0, #0
	zero3 := a.branch(condEQ)
	a.branchBack(condAL, loop)
	a.here(one)
	a.w(0xE3A00001) // mov r0, #1
	a.w(0xE8BD8070) // pop {r4, r5, r6, pc}
	a.here(zero1)
	a.here(zero2)
	a.here(zero3)
	a.w(0xE3A00000) // mov r0, #0
	a.w(0xE8BD8070) // pop {r4, r5, r6, pc}
	return a.bytes()
}

// buildRecaps writes the project's recaps into the game.
func (r *ROM) buildRecaps(pr *Projekt, logf func(string, ...any)) error {
	es := pr.recapEntries(r)
	if len(es) == 0 {
		return nil
	}
	if recapGame+len(es) > recapMax {
		return fmt.Errorf("zu viele Zusammenfassungen: höchstens %d", recapMax-recapGame)
	}
	a9, _, err := r.arm9Dec()
	if err != nil {
		return err
	}
	ov0, err := r.overlay(0)
	if err != nil {
		return err
	}
	ov0 = append([]byte(nil), ov0...)
	c, err := findRecapCode(a9, ov0)
	if err != nil {
		return err
	}
	tab, err := recapTable(a9, c)
	if err != nil {
		return err
	}
	// the flag getter the game's routine calls (its first bl)
	get := uint32(0)
	for o := c.check; o < c.end && get == 0; o += 4 {
		if w := le.Uint32(a9[o:]); w&0xff000000 == 0xeb000000 {
			get = uint32(0x2000000 + o + 8 + int(int32(w<<8)>>6))
		}
	}
	// T: the game's table (its own k), our flags behind it; C: the terms
	T := make([]uint16, recapMax)
	var C []uint16
	for k := 0; k < recapGame; k++ {
		if ts, ok := recapGameTerms[k]; ok {
			T[k] = 0x8000 | uint16(len(C))
			C = append(append(C, ts...), 0)
			continue
		}
		T[k] = uint16(le.Uint32(a9[tab+4*k:]))
	}
	for i, e := range es {
		T[recapGame+i] = uint16(e.Flag)
	}
	at := uint32(0x2000000 + c.check)
	code, err := recapCheckCode(at, get, 0, 0)
	if err != nil {
		return err
	}
	cAt := at + uint32(len(code))
	tAt := cAt + uint32(2*len(C))
	tAt = (tAt + 3) &^ 3
	if code, err = recapCheckCode(at, get, tAt, cAt); err != nil {
		return err
	}
	end := int(tAt-0x2000000) + 2*recapMax
	if end > c.end {
		return errors.New("Zusammenfassung: kein Platz im Spiel")
	}
	buf := make([]byte, c.end-c.check)
	copy(buf, code)
	for i, v := range C {
		le.PutUint16(buf[int(cAt-at)+2*i:], v)
	}
	for k, v := range T {
		le.PutUint16(buf[int(tAt-at)+2*k:], v)
	}
	copy(a9[c.check:c.end], buf)
	n := recapGame - 1 + len(es)
	v, ok := armImm(uint32(n))
	if !ok {
		return errors.New("Zusammenfassung: zu viele Einträge")
	}
	le.PutUint32(a9[c.loop:], 0xe3a05000|v)
	// messages: every title, then every text, behind the file's own
	base, err := r.textBase(recapMsgFile)
	if err != nil {
		return err
	}
	if r.areaTexts == nil {
		r.areaTexts = map[string][]langText{}
	}
	if len(r.areaTexts[recapMsgFile]) != 0 {
		return errors.New("Zusammenfassung: die Texte der Datei sind schon belegt")
	}
	orig, err := r.msgAllLangs(recapMsgFile)
	if err != nil {
		return err
	}
	var add []langText
	for k := 0; k < recapGame; k++ {
		add = append(add, orig(recapTitle+k))
	}
	for _, e := range es {
		add = append(add, e.Title)
	}
	for k := 0; k < recapGame; k++ {
		add = append(add, orig(recapText+k))
	}
	for _, e := range es {
		t := langText{}
		for l, s := range e.Text {
			t[l] = recapWrap(s)
		}
		add = append(add, t)
	}
	r.areaTexts[recapMsgFile] = add
	all := recapGame + len(es)
	le.PutUint32(ov0[c.title:], 0x4000000|uint32(base))
	le.PutUint32(ov0[c.text:], 0x4000000|uint32(base+all))
	if err := r.setOverlay(0, ov0); err != nil {
		return err
	}
	logf("Zusammenfassungen: %d eigene (Einträge %d–%d)", len(es), recapGame, all-1)
	return nil
}

// msgAllLangs: a message of a text file in every language of the ROM.
func (r *ROM) msgAllLangs(first string) (func(int) langText, error) {
	byLang := map[string][]*string{}
	for lang := 0; lang < 8; lang++ {
		fid, ok := r.ByName[textFileName(first, lang)]
		if !ok {
			continue
		}
		t, err := parseMsg(r.File(fid))
		if err != nil {
			return nil, err
		}
		byLang[r.fileLangCode(lang)] = t.texts()
	}
	return func(i int) langText {
		out := langText{}
		for code, ts := range byLang {
			if i < len(ts) && ts[i] != nil {
				out[code] = *ts[i]
			}
		}
		return out
	}, nil
}
