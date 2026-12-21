package main

// figurbild.go: the talk portrait and name tag of people on the character
// numbers a build hands out (figureSlots, buildPoses).
//
// When someone talks, the game asks two routines of arm9 by character
// number: one gives the portrait (face file − 366, e.g. 0x2ac Kraden's
// scrater_0; 0 none), the other the speaker (the name tag, an entry of the
// speakers in msg_kernel − 1; −1 none). Both read a table of u32 rows,
// the portraits right before the speakers, and both only for characters
// 0–7 and 100–251:
//
//	portrait (EU 0x201c8e4): 0 for c < 0; table[c] for c < 252; with the
//	    tutorial's flag (EU 0x2079243) set, character 245 gets the book (0x2da)
//	speaker  (EU 0x201c924): table[c] for c ≤ 7 and 100 ≤ c < 252, else −1;
//	    0 is "none" for every character but Matthew
//
// The rows 245–251 are the portraits of the tutorials (no model). Of the
// character numbers a build hands out, only 190 has a row of its own;
// the others (252 and above) lie behind the tables. So the build adds a
// short routine in front of each of the two (ITCM, after the boss
// battles' code): it looks the character up in a list of its own
// (character, portrait, speaker) and answers from it, else it does the
// routine's first two instructions and jumps back into it. A new number
// gets the portrait and name of the character it copies: Tyrell's for a
// placed Tyrell, Kraden's for a Kraden with a pose; the Masked Man the
// game's own Masked Man's (character 112). Characters without a portrait
// (townsfolk) get none.

import (
	"errors"
	"sort"
)

// faceRel: where the two routines and their tables are, per release (the
// same code at the same place; the tables lie elsewhere).
type faceRel struct {
	faceFn, speakFn uint32 // the portrait and the speaker routine
	faceTab, spkTab uint32 // their tables (252 rows each)
	tutFlag         uint32 // the byte of the tutorial's portrait
}

var faceRels = map[string]faceRel{
	"EU": {0x201c8e4, 0x201c924, 0x206b650, 0x206ba40, 0x2079243},
	"US": {0x201c8e4, 0x201c924, 0x206b590, 0x206b980, 0x2079183},
}

const faceRows = 252 // rows of the two tables

// faceSource: the character whose portrait a handed-out number shows
// (party members as they are, Matthew and Karis placed as the game's
// twins as themselves; the Masked Man as the game's, 112).
func faceSource(c int) int {
	for p, tw := range partyFieldChar {
		if c == tw {
			return p
		}
	}
	if c >= extraCharBase && c < extraCharBase+len(extraModels) && extraModels[c-extraCharBase] == "maskman" {
		return 112
	}
	return c
}

func (r *ROM) faceRel() (faceRel, []byte, error) {
	a9, _, err := r.arm9Dec()
	if err != nil {
		return faceRel{}, nil, err
	}
	rel, ok := faceRels[releaseCode(r)]
	if !ok {
		return faceRel{}, nil, errors.New("Figuren: unbekannte Fassung")
	}
	// the routines' literals must name the tables (EU 0x201c918, 0x201c968)
	lit := func(fn uint32, o int) uint32 { return le.Uint32(a9[int(fn-0x2000000)+o:]) }
	if lit(rel.faceFn, 0x34) != rel.faceTab || lit(rel.faceFn, 0x38) != rel.tutFlag || lit(rel.speakFn, 0x44) != rel.spkTab ||
		le.Uint32(a9[rel.faceFn-0x2000000:]) != 0xe3510000 || le.Uint32(a9[rel.speakFn-0x2000000:]) != 0xe3500000 {
		return faceRel{}, nil, errors.New("Figuren: Bild beim Sprechen nicht gefunden")
	}
	return rel, a9, nil
}

// releaseCode: "EU" or "US".
func releaseCode(r *ROM) string {
	if len(r.Code) == 4 && r.Code[3] == 'E' {
		return "US"
	}
	return "EU"
}

// faceOf reads a character's portrait and speaker as the game's routines
// give them.
func faceOf(a9 []byte, rel faceRel, c int) (face, speaker uint32) {
	speaker = 0xffffffff
	if c < 0 || c >= faceRows {
		return 0, speaker
	}
	face = le.Uint32(a9[int(rel.faceTab-0x2000000)+4*c:])
	if c <= 7 || c >= 100 {
		speaker = le.Uint32(a9[int(rel.spkTab-0x2000000)+4*c:])
	}
	if speaker == 0 && c != 0 {
		speaker = 0xffffffff
	}
	return face, speaker
}

// faceCode: the two routines in front of the game's, at address at, with
// the list behind them.
func faceCode(at uint32, rel faceRel, rows [][3]uint32) []byte {
	var w []uint32
	b := func(cond uint32, from, to int) uint32 { // a branch between words of the code
		return cond<<28 | 0x0a000000 | uint32((to-from-2)&0xffffff)
	}
	const list = 24 // word of the list
	// portrait (r0 the window, r1 the character)
	w = append(w,
		0xe28f2000|uint32((list-0-2)*4), // add r2, pc, #list
		0xe492300c,                      // ldr r3, [r2], #12
		0xe3730001,                      // cmn r3, #1
		b(0x0, 3, 8),                    // beq the game's
		0xe1530001,                      // cmp r3, r1
		b(0x1, 5, 1),                    // bne next
		0xe5120008,                      // ldr r0, [r2, #-8]
		0xe12fff1e,                      // bx lr
		0xe3510000,                      // cmp r1, #0  (the game's first two)
		0xe3a00000,                      // mov r0, #0
		0xe51ff004,                      // ldr pc, [pc, #-4]
		rel.faceFn+8)
	// speaker (r0 the character)
	w = append(w,
		0xe28f2000|uint32((list-12-2)*4), // add r2, pc, #list
		0xe492300c,                       // ldr r3, [r2], #12
		0xe3730001,                       // cmn r3, #1
		b(0x0, 15, 20),                   // beq the game's
		0xe1530000,                       // cmp r3, r0
		b(0x1, 17, 13),                   // bne next
		0xe5120004,                       // ldr r0, [r2, #-4]
		0xe12fff1e,                       // bx lr
		0xe3500000,                       // cmp r0, #0  (the game's first two)
		0xe3e01000,                       // mvn r1, #0
		0xe51ff004,                       // ldr pc, [pc, #-4]
		rel.speakFn+8)
	for _, row := range rows {
		w = append(w, row[0], row[1], row[2])
	}
	w = append(w, 0xffffffff)
	out := make([]byte, 4*len(w))
	for i, v := range w {
		le.PutUint32(out[4*i:], v)
	}
	return out
}

// figurePortraits gives every handed-out character number (r.charSource)
// the portrait and name of the character it copies.
func (r *ROM) figurePortraits(logf func(string, ...any)) error {
	if len(r.charSource) == 0 {
		return nil
	}
	rel, a9, err := r.faceRel()
	if err != nil {
		return err
	}
	var slots []int
	for s := range r.charSource {
		slots = append(slots, s)
	}
	sort.Ints(slots)
	var rows [][3]uint32
	for _, s := range slots {
		src := r.charSource[s]
		for i := 0; i < 8; i++ { // a posed copy of a handed-out number
			if n, ok := r.charSource[src]; ok {
				src = n
			}
		}
		face, spk := faceOf(a9, rel, faceSource(src))
		// a row of the tables cannot say "Matthew" (0 is none there for
		// every character but 0): his goes into the list
		if s >= 100 && s < faceRows && (s < 245 || s > 251) && spk != 0 {
			le.PutUint32(a9[int(rel.faceTab-0x2000000)+4*s:], face)
			le.PutUint32(a9[int(rel.spkTab-0x2000000)+4*s:], spk)
			continue
		}
		rows = append(rows, [3]uint32{uint32(s), face, spk})
	}
	if len(rows) == 0 {
		return nil
	}
	_, pp, _ := r.arm9Dec()
	first := int(le.Uint32(a9[pp:]) - 0x2000000)
	at := itcmBase + le.Uint32(a9[first+4:]) + le.Uint32(a9[first+8:])
	got, err := r.itcmAppend(faceCode(at, rel, rows))
	if err != nil {
		return err
	}
	if got != at {
		return errors.New("Figuren: ITCM-Adresse stimmt nicht")
	}
	a9, _, _ = r.arm9Dec() // itcmAppend made a new arm9
	for _, j := range [][2]uint32{{rel.faceFn, at}, {rel.speakFn, at + 12*4}} {
		o := int(j[0] - 0x2000000)
		le.PutUint32(a9[o:], 0xe51ff004) // ldr pc, [pc, #-4]
		le.PutUint32(a9[o+4:], j[1])
	}
	logf("  Bilder beim Sprechen: %d Figuren (%d Bytes im ITCM)", len(rows), 4*(25+3*len(rows)))
	return nil
}

// noteCharSource remembers that character number slot copies src.
func (r *ROM) noteCharSource(slot, src int) {
	if r.charSource == nil {
		r.charSource = map[int]int{}
	}
	r.charSource[slot] = src
}
