package main

// People in Baukasten towns.
//
// An area overlay lists the people standing in it through a getter (the
// template's literal at 0x12c, empty list at first): 24-byte rows
// (u32 character, u32 0, fx32 x, y, z, u32 facing), end u32 0xffff.
// Talking to one is an event row of type 4 with the person's actor slot
// (8 + place in the list) as id,
// action 1 and parameter 0x2000000|n: message n of the area's text file
// (area row field "msg" = file number of the first of 8 language files).
//
// All towns share one text file set: the one of the test map sato_test,
// whose slot the first town takes. (Text files added to the file system
// did not load in the game.)

import (
	"errors"
	"fmt"
	"strings"
)

const litActors = 300

// appendActors puts the list of people behind the overlay and lets the
// getter return it. Walking scripts go behind it; their rows hold the
// script's offset from the end of the list until then.
// flagSet in an event row's flag: active only while the flag is set
const flagSet = 0x4000

func appendActors(ov []byte, rows []byte, scripts []byte) []byte {
	addr := ML.FieldBase + uint32(len(ov))
	term := make([]byte, 24)
	le.PutUint32(term, 0xffff)
	sbase := addr + uint32(len(rows)+len(term))
	for o := 0; o+24 <= len(rows); o += 24 {
		if v := le.Uint32(rows[o+4:]); v >= scriptMark {
			le.PutUint32(rows[o+4:], sbase+v-scriptMark)
		}
	}
	ov = append(append(append(ov, rows...), term...), scripts...)
	le.PutUint32(ov[litActors:], addr)
	return ov
}

const scriptMark = 0x80000000

// townWho names a town's people in scripts: by character number, or for
// characters below 100 (which scripts read as actor slots) by their slot,
// 8 + place in the list, as their talk rows do.
func townWho(people []PlanFigur) func(string) (int, error) {
	return func(id string) (int, error) {
		for k, q := range people {
			if q.ID == id {
				return sceneWho(people, k), nil
			}
		}
		return 0, errors.New("scene: no person " + id + " in the town")
	}
}

// sceneWho: the script number of the k-th person of a town.
func sceneWho(people []PlanFigur, k int) int {
	if c := people[k].Char; c < 100 && k < 24 {
		return 8 + k
	}
	return people[k].Char
}

// walkScript is a person's movement script: 32-byte commands (u32 op, then
// words), as the game's own walkers use them: 7 walk to x,y,z at a speed,
// 2 wait until there, 4 stand, 1 wait n frames, 0x19 start again.
func walkScript(pts [][3]float64, wait int) []byte {
	cmd := func(op uint32, w ...uint32) []byte {
		b := make([]byte, 32)
		le.PutUint32(b, op)
		for i, v := range w {
			le.PutUint32(b[4+4*i:], v)
		}
		return b
	}
	fx := func(v float64) uint32 { return uint32(int32(v * 4096)) }
	var out []byte
	for _, p := range pts {
		out = append(out, cmd(7, fx(p[0]), fx(p[1]), fx(p[2]), 256, 0, 0, 2)...)
		out = append(out, cmd(2)...)
		out = append(out, cmd(4)...)
		out = append(out, cmd(1, uint32(wait))...)
	}
	return append(out, cmd(0x19)...)
}

// wrapMsg breaks a text into lines of at most msgWidth characters and boxes
// of msgLines lines; an empty line or {F001} in the text starts a new box.
// Control codes count as wide as they show (a name as about 8 letters) and
// are never split from their parameters. A choice ({F016}) stays as it is:
// its lines are the answers.
func wrapMsg(text string) string {
	text = strings.ReplaceAll(text, "\r", "")
	if isChoice(text) {
		return strings.TrimSpace(text)
	}
	// each code (with its parameters) becomes one private-use character
	var codes []msgTok
	var sb strings.Builder
	for _, t := range msgTokens(text) {
		switch {
		case t.code == "F001":
			sb.WriteString("\n\n")
		case t.code != "":
			sb.WriteRune(rune(0xE000 + len(codes)))
			codes = append(codes, t)
		default:
			sb.WriteString(t.s)
		}
	}
	width := func(s string) int {
		n := 0
		for _, c := range s {
			if i := int(c) - 0xE000; i >= 0 && i < len(codes) {
				n += msgCodeWidth(codes[i].code)
			} else {
				n++
			}
		}
		return n
	}
	var boxes []string
	for _, para := range strings.Split(strings.TrimSpace(sb.String()), "\n\n") {
		var ls []string
		for _, src := range strings.Split(para, "\n") {
			cur := ""
			for _, w := range strings.Fields(src) {
				if cur != "" && width(cur)+1+width(w) > msgWidth {
					ls = append(ls, cur)
					cur = w
				} else if cur == "" {
					cur = w
				} else {
					cur += " " + w
				}
			}
			if cur != "" {
				ls = append(ls, cur)
			}
		}
		for i := 0; i < len(ls); i += msgLines {
			boxes = append(boxes, strings.Join(ls[i:min(i+msgLines, len(ls))], "\n"))
		}
	}
	out := strings.Join(boxes, "{F001}")
	if len(codes) == 0 {
		return out
	}
	var ob strings.Builder
	for _, c := range out {
		if i := int(c) - 0xE000; i >= 0 && i < len(codes) {
			ob.WriteString(codes[i].s)
		} else {
			ob.WriteRune(c)
		}
	}
	return ob.String()
}

// msgFile builds a text file of the game from plain strings.
func msgFile(strs []string) []byte {
	out := make([]byte, 4*len(strs))
	for i, s := range strs {
		le.PutUint32(out[4*i:], uint32(len(out)))
		for _, c := range encodeText(s) {
			out = append(out, byte(c), byte(c>>8))
		}
		out = append(out, 0, 0)
	}
	return lz40Encode(out)
}

const townTextFile = "data/msg/msg_sato_test.dat"

// A text file's offset table ends with 0xffffffff; the game counts the
// messages up to there, so new ones go in front of it.

func townTextName(lang int) string {
	if lang == 0 {
		return townTextFile
	}
	return townTextFile + string(rune('0'+lang))
}

// townTextBase is where our messages start: behind the file's own messages
// in every language version (the shorter ones get filled up with spaces).
func (r *ROM) townTextBase() (int, error) {
	base := 0
	for i := 0; i < 8; i++ {
		fid, ok := r.ByName[townTextName(i)]
		if !ok {
			return 0, errors.New("text file for towns missing: " + townTextName(i))
		}
		t, err := parseMsg(r.File(fid))
		if err != nil {
			return 0, err
		}
		base = max(base, len(ownMessages(t.texts())))
	}
	return base, nil
}

// ownMessages drops the end marker (and anything after it).
func ownMessages(strs []*string) []*string {
	for i, s := range strs {
		if s == nil && i == len(strs)-1 {
			return strs[:i]
		}
	}
	return strs
}

// townPeople builds the people list and their talk events; the texts go to
// r.townTexts. It returns the text file number for the area row (0: nobody
// talks). People taking part in a mission (r.missions) or with steps after a
// text get a talk callback instead of plain talk rows; mp holds the code
// cases, the battle return entrances and the start routine.
func (r *ROM) townPeople(pt *planTerr, area int) (rows []byte, scripts []byte, talk []areaEvent, cbs [][]mCase, mp *missionPlan, msgNr int, err error) {
	fail := func(e error) ([]byte, []byte, []areaEvent, [][]mCase, *missionPlan, int, error) {
		return nil, nil, nil, nil, nil, 0, e
	}
	if len(pt.p.Figuren) > 80 {
		return fail(errors.New("more than 80 people in one town"))
	}
	base := -1
	msg := func(text langText) int {
		if base < 0 {
			if base, err = r.townTextBase(); err != nil {
				base = -2
			}
		}
		n := base + len(r.townTexts)
		r.townTexts = append(r.townTexts, text.wrapped())
		return n
	}
	mp, err = planMissions(r.missions, pt.p.Name, area, pt.p.Figuren, pt.hcell, msg, r.missionTexts())
	if err != nil {
		return fail(err)
	}
	if err = r.addBossPlan(mp, area, pt.p.Figuren, pt.hcell, msg); err != nil { // placed bosses (boss.go)
		return fail(err)
	}
	for k, f := range pt.p.Figuren {
		if f.Char < 8 || f.Char >= 0xffff {
			return fail(errors.New("unknown person"))
		}
		row := make([]byte, 24)
		le.PutUint32(row[0:], uint32(f.Char)|figFlag(f)<<16)
		walks := charWalks(r, f.Char) // walks, or gets the WALK of a look-alike (walklend.go)
		switch {
		case !walks:
		case len(f.Weg) > 0:
			pts := [][3]float64{{f.X, pt.hcell(f.X, f.Z), f.Z}}
			for _, q := range f.Weg {
				pts = append(pts, [3]float64{q[0], pt.hcell(q[0], q[1]), q[1]})
			}
			wait := f.Warte
			if wait <= 0 {
				wait = 60
			}
			le.PutUint32(row[4:], scriptMark+uint32(len(scripts)))
			scripts = append(scripts, walkScript(pts, wait)...)
		case f.Laeuft:
			le.PutUint32(row[4:], 2) // 2: walks around (as in Harapa)
		}
		fxw(row[8:], f.X)
		fxw(row[12:], pt.hcell(f.X, f.Z))
		fxw(row[16:], f.Z)
		// 0x10000: stands and turns to whoever talks to them;
		// 0x2000000: can be talked to from a little farther away (the
		// game's own reach of 2.0 is about where Matthew bumps into them)
		le.PutUint32(row[20:], planGameDir(f.Dir)|0x10000|0x2000000)
		rows = append(rows, row...)

		// talk to the k-th person: people take the actor slots from 8 on in
		// list order, and an event id below 100 means a slot
		id := uint16(8 + k)
		if sh, ok := r.figScript(f); ok { // a merchant, innkeeper or healer: the game greets and opens (own texts are not used)
			talk = append(talk, areaEvent{Type: 4, ID: id, Facing: -1, Action: 3, Param: uint32(shopScriptFirst + len(mp.shops))})
			mp.shops = append(mp.shops, sh)
			continue
		}
		cases := mp.cases[k]
		if len(f.Szene) > 0 { // a scene when talked to (szene.go)
			sc, err := r.sceneScript(f.Szene, sceneWho(pt.p.Figuren, k), townWho(pt.p.Figuren), msg, pt.hcell)
			if err != nil {
				return fail(err)
			}
			cases = append(cases, mCase{Ops: []mOp{{Kind: "scene", Data: sc}}})
		}
		if f.Funktion != nil { // an inn or healer: their offer before everything else they say
			fc, err := r.funktionCases(f, msg)
			if err != nil {
				return fail(err)
			}
			cases = append(cases, fc...)
		}
		code := len(cases) > 0
		for _, v := range f.Varianten {
			if len(v.Danach) > 0 {
				code = true
			}
		}
		for _, v := range f.Varianten {
			if strings.TrimSpace(v.Text) == "" || v.Flag <= 0 || v.Flag >= 0x2000 {
				continue
			}
			n := msg(r.lt(v.Text, v.Tr["text"]))
			if code {
				cases = append(cases, mCase{Conds: []mCond{{Flag: v.Flag, Set: v.Gesetzt}}, Ops: append([]mOp{{Kind: "msg", A: n}}, v.Danach...)})
				continue
			}
			fl := uint16(v.Flag)
			if v.Gesetzt {
				fl |= flagSet
			}
			talk = append(talk, areaEvent{Type: 4, ID: id, Flag: fl, Facing: -1, Action: 1, Param: 0x2000000 | uint32(n)})
		}
		if strings.TrimSpace(f.Text) != "" {
			n := msg(r.lt(f.Text, f.Tr["text"]))
			if code {
				cases = append(cases, mCase{Ops: []mOp{{Kind: "msg", A: n}}})
			} else {
				talk = append(talk, areaEvent{Type: 4, ID: id, Facing: -1, Action: 1, Param: 0x2000000 | uint32(n)})
			}
		}
		if code {
			talk = append(talk, areaEvent{Type: 4, ID: id, Facing: -1, Action: 2, Param: codeMark | uint32(len(cbs))})
			cbs = append(cbs, cases)
		}
		if base == -2 {
			return fail(err)
		}
	}
	// triggers: step-on cells and their rows (ausloeser.go)
	tb, _, err := r.buildTriggers(pt.p.Ausloeser, trigFirstID, pt.p.Figuren, townWho(pt.p.Figuren), msg, pt.hcell)
	if err != nil {
		return fail(err)
	}
	if base == -2 {
		return fail(err)
	}
	talk = append(talk, tb.rows...)
	mp.trig = tb
	mp.start = append(tb.start, mp.start...) // first: they let the others run too
	if len(talk) == 0 {
		return rows, scripts, nil, nil, mp, 0, nil
	}
	fid, ok := r.ByName[townTextFile]
	if !ok {
		return fail(errors.New("text file for towns missing"))
	}
	return rows, scripts, talk, cbs, mp, fid - mapFileFidBase, nil
}

// writeTownTexts puts the towns' texts (and those of missions in Dark Dawn's
// own places, r.areaTexts) into all language versions of their text files,
// behind the files' own messages and before the end marker.
func (r *ROM) writeTownTexts() error {
	if len(r.townTexts) > 0 {
		if err := r.appendTexts(townTextFile, r.townTexts); err != nil {
			return err
		}
	}
	for name, ts := range r.areaTexts {
		if err := r.appendTexts(name, ts); err != nil {
			return err
		}
	}
	return nil
}

// langText: one message in several languages, by language code ("en", "de",
// "fr", "it", "es"); the key "" holds a text for every language (what users
// write comes in one language only and goes into every file, so the numbers
// stay the same in all of them).
type langText map[string]string

func anyLang(s string) langText { return langText{"": s} }

// in: the text for language code; English if that language has none.
func (t langText) in(code string) string {
	if s, ok := t[code]; ok {
		return s
	}
	if s, ok := t["en"]; ok {
		return s
	}
	return t[""]
}

// wrapped: every language's text wrapped into boxes (wrapMsg).
func (t langText) wrapped() langText {
	out := langText{}
	for k, s := range t {
		out[k] = wrapMsg(s)
	}
	return out
}

// fileLangCode: the language of the text files .dat<lang> ("" for the empty
// stubs, which then get the English text).
func (r *ROM) fileLangCode(lang int) string {
	if l, ok := r.langInfo(lang); ok {
		return l.Code
	}
	return ""
}

// textFileName: language version lang of a text file (.dat, .dat1 …).
func textFileName(first string, lang int) string {
	if lang == 0 {
		return first
	}
	return first + string(rune('0'+lang))
}

// textBase: where added messages of a text file start (behind its own
// messages in every language).
func (r *ROM) textBase(first string) (int, error) {
	base := 0
	for i := 0; i < 8; i++ {
		fid, ok := r.ByName[textFileName(first, i)]
		if !ok {
			return 0, errors.New("text file missing: " + textFileName(first, i))
		}
		t, err := parseMsg(r.File(fid))
		if err != nil {
			return 0, err
		}
		base = max(base, len(ownMessages(t.texts())))
	}
	return base, nil
}

func (r *ROM) appendTexts(first string, add []langText) error {
	base, err := r.textBase(first)
	if err != nil {
		return err
	}
	for i := 0; i < 8; i++ {
		fid := r.ByName[textFileName(first, i)]
		raw := r.File(fid)
		t, err := parseMsg(raw)
		if err != nil {
			return err
		}
		strs := ownMessages(t.texts())
		for len(strs) < base {
			sp := " "
			strs = append(strs, &sp)
		}
		code := r.fileLangCode(i)
		for _, t := range add {
			s := t.in(code)
			strs = append(strs, &s)
		}
		strs = append(strs, nil) // end marker
		d, err := msgRebuild(raw, strs)
		if err != nil {
			return err
		}
		r.SetFile(fid, d)
	}
	return nil
}

// figScript: the script of a person with a function (shop, own goods, inn,
// healer), if they have one
func (r *ROM) figScript(f PlanFigur) (townShop, bool) {
	switch {
	case len(f.Waren) > 0:
		return townShop{Shop: ownShopID(r.ownGoods[goodsKey(f.Waren)]), Char: f.Char}, true
	case f.Laden != nil:
		return townShop{Shop: *f.Laden, Char: f.Char}, true
	}
	return townShop{}, false
}

func goodsKey(goods []int) string { return fmt.Sprint(goods) }

// collectOwnGoods gives every different own goods list of the project's
// towns a shop (the same list twice shares one) and writes them.
func (r *ROM) collectOwnGoods(pr *Projekt) error {
	r.ownGoods = map[string]int{}
	var lists [][]int
	add := func(figs []PlanFigur) {
		for _, f := range figs {
			if len(f.Waren) == 0 {
				continue
			}
			k := goodsKey(f.Waren)
			if _, ok := r.ownGoods[k]; !ok {
				r.ownGoods[k] = len(lists)
				lists = append(lists, f.Waren)
			}
		}
	}
	for _, c := range pr.Staedte {
		add(c.Figuren)
	}
	// and new merchants in Dark Dawn's own places (ddplaces.go)
	for _, o := range pr.DDOrte {
		add(o.Figuren)
	}
	return r.setOwnGoods(lists)
}
