package main

// musik.go: background music of towns. The area code starts a piece with
// the engine routine "play music" (EU 0x2003598: r0 = sequence number in the
// sound archive, r1 = 0x80, r2 = r3 = 0, [sp] = 0). The town template (ovl 20)
// plays 0x11 when flag 0x827 is set, else 0x10. A built town can play any
// sequence instead.

import (
	"errors"
	"fmt"
	"sort"
)

// musicFn: address of "play music", read from the template's start routine.
func (r *ROM) musicFn() (uint32, error) {
	ov, err := r.overlay(tmplOvl)
	if err != nil {
		return 0, err
	}
	for _, o := range tmplMusicMovs {
		if o+8 > len(ov) || le.Uint32(ov[o:])&0xFFFFFF00 != 0xE3A00000 {
			return 0, errors.New("Stadtvorlage: Musikbefehl nicht gefunden")
		}
	}
	// the bl two words after the mov (mov r0; str r2,[sp]; bl)
	o := tmplMusicMovs[0] + 8
	w := le.Uint32(ov[o:])
	if w&0x0F000000 != 0x0B000000 {
		return 0, errors.New("Stadtvorlage: Musikaufruf nicht gefunden")
	}
	off := int32(w<<8) >> 6
	return uint32(int32(ML.FieldBase) + int32(o) + 8 + off), nil
}

// seqVillage: SEQ_MURA1, the village piece of Harapa, Champa and the
// woodcutters' village; a town's music when the project names none.
const seqVillage = 22

// file offsets of "mov r0, #piece" in the template's start routine
// (0x21ee330: flag 0x827 set, 0x21ee344: else)
var tmplMusicMovs = []int{0x190, 0x1a4}

// setTownMusic makes the built town overlay ov play piece seq.
func setTownMusic(ov []byte, seq int) error {
	if seq < 0 || seq > 255 {
		return fmt.Errorf("Musikstück %d gibt es nicht", seq)
	}
	for _, o := range tmplMusicMovs {
		if o+4 > len(ov) || le.Uint32(ov[o:])&0xFFFFFF00 != 0xE3A00000 {
			return errors.New("Stadtvorlage: Musikbefehl nicht gefunden")
		}
		le.PutUint32(ov[o:], 0xE3A00000|uint32(seq))
	}
	return nil
}

type musicInfo struct {
	Nr   int      `json:"nr"`
	Name string   `json:"name"`
	Orte []string `json:"orte,omitempty"` // map folders whose area code plays it
	// the piece in words and its group (namen.go)
	De     string `json:"de"`
	En     string `json:"en"`
	Gruppe string `json:"gruppe"`
}

// musicList: every sequence of the sound archive with the places that play it.
func musicList(r *ROM) ([]musicInfo, error) {
	var sdat []byte
	for n, fid := range r.ByName {
		if len(n) > 5 && n[len(n)-5:] == ".sdat" {
			sdat = r.File(fid)
		}
	}
	if len(sdat) < 0x18 || string(sdat[:4]) != "SDAT" {
		return nil, errors.New("Tonarchiv nicht gefunden")
	}
	s := int(le.Uint32(sdat[0x10:]))
	if s == 0 || s+12 > len(sdat) {
		return nil, errors.New("Tonarchiv ohne Namen")
	}
	ro := s + int(le.Uint32(sdat[s+8:]))
	n := int(le.Uint32(sdat[ro:]))
	str := func(o int) string {
		e := o
		for e < len(sdat) && sdat[e] != 0 {
			e++
		}
		return string(sdat[o:e])
	}
	list := make([]musicInfo, n)
	for k := 0; k < n; k++ {
		list[k].Nr = k
		if o := int(le.Uint32(sdat[ro+4+4*k:])); o != 0 {
			list[k].Name = str(s + o)
		}
		m := musikNameOf(k, list[k].Name)
		list[k].De, list[k].En, list[k].Gruppe = m.de, m.en, m.gruppe
	}
	// where each piece plays: area code calling "play music" with a constant
	fn, err := r.musicFn()
	if err != nil {
		return list, nil
	}
	ovlFolder := map[int]string{}
	for a := 0; a < 470; a++ {
		o, _, err := r.ddAreaRow(a)
		if err != nil || o == tmplOvl {
			continue
		}
		if _, ok := ovlFolder[o]; ok {
			continue
		}
		if f, err := r.ddAreaFolder(a); err == nil {
			ovlFolder[o] = f
		}
	}
	e := engineFns{FlagGet: fn} // wrap's search for calls: same shape
	seen := map[[2]int]bool{}
	for o, f := range ovlFolder {
		ov, err := r.overlay(o)
		if err != nil {
			continue
		}
		base := ML.FieldBase
		for p := 0; p+4 <= len(ov); p += 4 {
			w := le.Uint32(ov[p:])
			if w>>28 == 0xF || w&0x0F000000 != 0x0B000000 {
				continue
			}
			off := int32(w<<8) >> 6
			if uint32(int32(base)+int32(p)+8+off) != e.FlagGet {
				continue
			}
			if v, ok := armArgOf(ov, p); ok && int(v) < n && !seen[[2]int{int(v), o}] {
				seen[[2]int{int(v), o}] = true
				list[v].Orte = append(list[v].Orte, f)
			}
		}
		for p := 0; p+4 <= len(ov); p += 2 {
			h1, h2 := le.Uint16(ov[p:]), le.Uint16(ov[p+2:])
			if h1>>11 != 0x1E || h2>>11 != 0x1D {
				continue
			}
			off := int32(uint32(h1&0x7FF)<<21)>>9 | int32(h2&0x7FF)<<1
			if (uint32(int32(base)+int32(p)+4+off))&^3 != e.FlagGet {
				continue
			}
			if v, ok := thumbArgOf(ov, p, base); ok && int(v) < n && !seen[[2]int{int(v), o}] {
				seen[[2]int{int(v), o}] = true
				list[v].Orte = append(list[v].Orte, f)
			}
		}
	}
	for k := range list {
		sort.Strings(list[k].Orte)
	}
	return list, nil
}
