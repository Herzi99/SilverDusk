package main

import (
	"strings"
	"testing"
)

func TestRecapEntries(t *testing.T) {
	r := &ROM{}
	z := func(s string) *Zusammenfassung { return &Zusammenfassung{Titel: "T " + s, Text: s} }
	pr := Projekt{
		Story: []StorySzene{{ID: "a", Merker: 0x1100, Zusammenfassung: z("Szene")}, {ID: "b", Merker: 0x1101, Aus: true, Zusammenfassung: z("aus")}},
		Missionen: []Mission{
			{Haupt: true, Schritte: []MSchritt{{Merker: 0x1200, Zusammenfassung: z("Haupt")}, {Merker: 0x1201}}},
			{Haupt: false, Schritte: []MSchritt{{Merker: 0x1300, Zusammenfassung: z("Neben")}}},
		},
	}
	es := pr.recapEntries(r)
	if len(es) != 2 || es[0].Flag != 0x1100 || es[1].Flag != 0x1200 {
		t.Fatalf("entries %+v", es)
	}
	if es[1].Text["de"] != "Haupt" {
		t.Errorf("text %v", es[1].Text)
	}
}

func TestRecapWrap(t *testing.T) {
	w := recapWrap("Ein Bote hat Matthew im Laden von Tüftler gefunden. Er bringt Neuigkeiten.")
	for _, l := range strings.Split(w, "\n") {
		if len([]rune(l)) > 36 {
			t.Errorf("line %q too long", l)
		}
	}
	if !strings.Contains(w, "\n") {
		t.Error("not wrapped")
	}
}

func TestFindRecapCode(t *testing.T) {
	a9 := make([]byte, 0x400)
	w := func(o int, v uint32) { le.PutUint32(a9[o:], v) }
	// check routine at 0x100 with its pool, loop routine at 0x300
	w(0x100, 0xe92d47f0)
	for i, v := range recapGamePool {
		w(0x200+4*i, v)
	}
	w(0x300, 0xe92d4070)
	w(0x304, 0xe1a06000)
	w(0x308, 0xe3a04000)
	w(0x30c, 0xe3a0503b)
	off := int32(0x100-0x318-8) >> 2
	w(0x318, 0xEB000000|uint32(off)&0xffffff)
	ov0 := make([]byte, 0x20)
	le.PutUint32(ov0[4:], 0x4000000|recapTitle)
	le.PutUint32(ov0[12:], 0x4000000|recapText)
	c, err := findRecapCode(a9, ov0)
	if err != nil {
		t.Fatal(err)
	}
	if c.check != 0x100 || c.end != 0x300 || c.loop != 0x30c || c.title != 4 || c.text != 12 {
		t.Errorf("%+v", c)
	}
	code, err := recapCheckCode(0x2000100, 0x2000000, 0x2000200, 0x20001c0)
	if err != nil || len(code) > 0xc0 {
		t.Errorf("check routine: %d bytes, %v", len(code), err)
	}
}
