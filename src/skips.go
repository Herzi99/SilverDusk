package main

import (
	"bytes"
	"encoding/hex"
	"errors"
)

var ffOrig, _ = hex.DecodeString("0d0300eb040450e10600003a0a0300eb040440e02004a0e1010080e2020050e30200a0a3004084e0")
var ffPatch, _ = hex.DecodeString("b420d6e1080015e30950c5130100021201002012005085110000a0e10000a0e10000a0e10000a0e1")

func (r *ROM) arm9Off() int {
	return int(le.Uint32(r.Data[0x20:]))
}

type SkipState struct {
	FastText    bool `json:"fastText"`
	FastTextOK  bool `json:"fastTextOk"`
	SkipIntro   bool `json:"skipIntro"`
	SkipIntroOK bool `json:"skipIntroOk"`
}

func (g *Game) Skips() SkipState {
	r := g.rom
	st := SkipState{}
	st.SkipIntroOK, st.SkipIntro = g.introState()
	if g.L.FastTextOff < 0 {
		return st
	}
	b := r.RawAt(r.arm9Off()+g.L.FastTextOff, len(ffOrig))
	switch {
	case bytes.Equal(b, ffOrig):
		st.FastTextOK = true
	case bytes.Equal(b, ffPatch):
		st.FastTextOK, st.FastText = true, true
	}
	return st
}

func (g *Game) SetFastText(on bool) error {
	st := g.Skips()
	if !st.FastTextOK {
		return errors.New("the button code in this ROM is not the one DawnLab knows")
	}
	off := g.rom.arm9Off() + g.L.FastTextOff
	p := ffOrig
	if on {
		p = ffPatch
	}
	g.rom.SetRaw(off, p)
	if g.loadArm9() == nil {
		copy(g.arm9[g.L.FastTextOff:], p)
	}
	return nil
}

func (g *Game) introState() (bool, bool) {
	d := g.narration()
	if d == nil || len(d) < g.L.NarOff+len(narOrig) {
		return false, false
	}
	cur := d[g.L.NarOff : g.L.NarOff+len(narOrig)]
	if bytes.Equal(cur, narOrig) {
		return true, false
	}
	if bytes.Equal(cur, narPatch) {
		return true, true
	}
	return false, false
}

var narOrig, _ = hex.DecodeString("1c1094e5013081e2a32fa0e1831f62e01c3084e5e11f92e0d000001a")
var narPatch, _ = hex.DecodeString("0113a0e3301191e5080011e30010a0032c1084053010840534108405")

// ensureNarration finds the intro code once. It may decode every overlay,
// so it only runs when the skip options are first needed.
func (g *Game) ensureNarration() {
	if g.narDone {
		return
	}
	g.narDone = true
	g.L.NarOvl, g.L.NarOff = detectNarration(g.rom, &g.Region.Notes)
}

func (g *Game) narration() []byte {
	g.ensureNarration()
	if g.L.NarOvl < 0 {
		return nil
	}
	if g.ovNar == nil {
		d, err := g.rom.overlay(g.L.NarOvl)
		if err != nil {
			return nil
		}
		g.ovNar = d
	}
	return g.ovNar
}

func (g *Game) SetSkipIntro(on bool) error {
	d := g.narration()
	if d == nil || len(d) < g.L.NarOff+len(narOrig) {
		return errors.New("intro code not found")
	}
	cur := d[g.L.NarOff : g.L.NarOff+len(narOrig)]
	if !bytes.Equal(cur, narOrig) && !bytes.Equal(cur, narPatch) {
		return errors.New("the intro code in this ROM is not the one DawnLab knows")
	}
	if on {
		copy(cur, narPatch)
	} else {
		copy(cur, narOrig)
	}
	g.narDirty = true
	return nil
}

// applySpeedUps puts the two speed-ups of a project into a ROM being built
// (Projekt tab: schnellerText, schnellerVorspann): the same patches the
// editors set. They only switch on; a base ROM that already has them (set
// in the editors) keeps them, and as every build starts from the base ROM,
// building again never patches twice.
func (r *ROM) applySpeedUps(fast, intro bool, logf func(string, ...any)) {
	var notes []string
	if fast {
		if off := detectFastText(r, &notes); off < 0 {
			logf("  Schneller Text: Tastencode dieser ROM nicht gefunden, übersprungen")
		} else if r.newArm9 != nil {
			copy(r.newArm9[off:], ffPatch)
			logf("  Schneller Text: an")
		} else {
			r.SetRaw(r.arm9Off()+off, ffPatch)
			logf("  Schneller Text: an")
		}
	}
	if intro {
		ovl, off := detectNarration(r, &notes)
		d, err := r.overlay(ovl)
		switch {
		case ovl < 0 || off < 0 || err != nil || off+len(narOrig) > len(d):
			logf("  Schnellerer Vorspann: Code dieser ROM nicht gefunden, übersprungen")
		case bytes.Equal(d[off:off+len(narPatch)], narPatch):
			logf("  Schnellerer Vorspann: schon an")
		case bytes.Equal(d[off:off+len(narOrig)], narOrig):
			copy(d[off:], narPatch)
			r.setOverlay(ovl, d)
			logf("  Schnellerer Vorspann: an")
		default:
			logf("  Schnellerer Vorspann: Code dieser ROM unbekannt, übersprungen")
		}
	}
}
