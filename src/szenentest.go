package main

// Playing a scene at once (Story-Baukasten → „▶ Abspielen“): a test ROM and
// a saved game that starts in the scene's place.
//
// The test ROM is the project as it is built, with the scene as an
// every-time trigger (ausloeser.go) around the spot where the party stands
// when the scene starts. The game runs a step-on trigger also for the cell
// Matthew stands on when a saved game is loaded, so the scene plays as soon
// as the field is up (seen in the game: the training ground, area 28).
//
// The saved game is a copy of one of the player's own, with the place,
// entrance and position of the party changed. A save file of the game is a
// ring of sixteen 0x4000-byte blocks (two copies of each save, eight saves):
//
//	+0x00 "TLMC" "DDSG"                    magic (the game's checks, ovl 328)
//	+0x0c u32                              how often the file was saved
//	+0x10 u32                              the file (1–3) it belongs to
//	+0x14 u32                              a running number: the newest wins
//	+0x18 u32 CRC(+0x20, 0x2dac) + CRC(+0x2dcc, 0xf04)
//	+0x1c u32 CRC(+0x00, 0x18)
//	+0x20 the save block (in memory at 0x207b204 EU, arm9 0x2004318 clears it)
//
// The CRC is the game's (arm9 0x20523cc with the table of 0x4c11db7): most
// significant bit first, starting at 0, inverted at the end. In the block
// (offsets of the file, +0x20 already counted):
//
//	+0x2c20 u16 area, +0x2c22 u16 entrance (+0x2c24/+0x2c26 the ones before)
//	+0x2df8 s16 x, y, z (1/512 map unit) of Matthew, then a word; the same
//	        again at +0x2e00
//
// Silver Dawn keeps one save file for each program code (CRC-32 over arm9
// and every overlay's number, load address and bytes, app/build_tools.cpp):
// BO5P.sav for the release, BO5P-<code>.sav for a changed one. The test ROM
// carries a mark in the scene place's overlay, so its code (and so its save)
// is never that of the mod's own build.

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

const (
	saveBlockSize  = 0x4000
	saveAreaOff    = 0x2c20
	saveEntOff     = 0x2c22
	savePosOff     = 0x2df8
	saveCRCTabPoly = 0x04c11db7
)

// saveCRC: the game's CRC of its save blocks.
func saveCRC(b []byte) uint32 {
	c := uint32(0)
	for _, x := range b {
		c ^= uint32(x) << 24
		for k := 0; k < 8; k++ {
			if c&0x80000000 != 0 {
				c = c<<1 ^ saveCRCTabPoly
			} else {
				c <<= 1
			}
		}
	}
	return ^c
}

// saveFixCRC writes the two checks of the block at o.
func saveFixCRC(s []byte, o int) {
	d := s[o : o+saveBlockSize]
	le.PutUint32(d[0x18:], saveCRC(d[0x20:0x20+0x2dac])+saveCRC(d[0x2dcc:0x2dcc+0xf04]))
	le.PutUint32(d[0x1c:], saveCRC(d[:0x18]))
}

func saveBlockOK(s []byte, o int) bool {
	d := s[o : o+saveBlockSize]
	if string(d[:8]) != "TLMCDDSG" {
		return false
	}
	return le.Uint32(d[0x18:]) == saveCRC(d[0x20:0x20+0x2dac])+saveCRC(d[0x2dcc:0x2dcc+0xf04]) && le.Uint32(d[0x1c:]) == saveCRC(d[:0x18])
}

// saveNewest: the blocks of the newest save (its two copies).
func saveNewest(s []byte) ([]int, error) {
	best, n := -1, uint32(0)
	for o := 0; o+saveBlockSize <= len(s); o += saveBlockSize {
		if saveBlockOK(s, o) && (best < 0 || le.Uint32(s[o+0x14:]) > n) {
			best, n = o, le.Uint32(s[o+0x14:])
		}
	}
	if best < 0 {
		return nil, errors.New("im Spielstand ist kein gültiger Speicherstand")
	}
	var out []int
	for o := 0; o+saveBlockSize <= len(s); o += saveBlockSize {
		if saveBlockOK(s, o) && le.Uint32(s[o+0x14:]) == n {
			out = append(out, o)
		}
	}
	return out, nil
}

// saveWarp: a copy of the save file whose newest save stands in area at
// entrance, the party at x, y, z.
func saveWarp(save []byte, area, ent int, x, y, z float64) ([]byte, error) {
	if len(save) < saveBlockSize || len(save)%saveBlockSize != 0 {
		return nil, errors.New("das ist kein Spielstand von Dark Dawn")
	}
	if area <= 0 || area > 0xffff || ent < 0 || ent > 0xffff {
		return nil, errors.New("falscher Ort für den Spielstand")
	}
	s := append([]byte(nil), save...)
	blocks, err := saveNewest(s)
	if err != nil {
		return nil, err
	}
	p := func(v float64) uint16 { return uint16(int16(math.Max(-32768, math.Min(32767, math.Round(v*512))))) }
	for _, o := range blocks {
		d := s[o:]
		le.PutUint16(d[saveAreaOff:], uint16(area))
		le.PutUint16(d[saveEntOff:], uint16(ent))
		for _, q := range []int{savePosOff, savePosOff + 8} {
			le.PutUint16(d[q:], p(x))
			le.PutUint16(d[q+2:], p(y))
			le.PutUint16(d[q+4:], p(z))
		}
		saveFixCRC(s, o)
	}
	return s, nil
}

// programCodeID is Silver Dawn's program_code_id of a ROM.
func programCodeID(rom []byte) (uint32, error) {
	r, err := loadROMData(rom, "")
	if err != nil {
		return 0, err
	}
	raw, pp, err := r.arm9Params()
	if err != nil {
		return 0, err
	}
	a9 := raw
	ramBase := le.Uint32(r.Data[0x28:])
	if cend := le.Uint32(raw[pp+0x14:]); cend != 0 {
		if a9, err = blzDecode(raw[:cend-ramBase]); err != nil {
			return 0, err
		}
	}
	h := crc32.NewIEEE()
	h.Write(a9)
	ovtOff := le.Uint32(r.Data[0x50:])
	ovtLen := le.Uint32(r.Data[0x54:])
	for i := uint32(0); i+32 <= ovtLen; i += 32 {
		e := r.Data[ovtOff+i:]
		id := int(le.Uint32(e[0:]))
		img, err := r.overlay(id)
		if err != nil {
			return 0, err
		}
		var head [8]byte
		le.PutUint32(head[0:], uint32(id))
		le.PutUint32(head[4:], le.Uint32(e[4:]))
		h.Write(head[:])
		h.Write(img)
	}
	return h.Sum32(), nil
}

// saveFileName: the name of the save Silver Dawn keeps for a ROM.
func saveFileName(rom []byte) (string, error) {
	id, err := programCodeID(rom)
	if err != nil {
		return "", err
	}
	code := string(rom[0xc:0x10])
	if id == 0xa7765a6a && code == "BO5P" {
		return code + ".sav", nil
	}
	return fmt.Sprintf("%s-%08x.sav", code, id), nil
}

// SzenenTest is a test ROM and saved game for one story scene.
type SzenenTest struct {
	ROM      []byte
	Save     []byte
	SaveName string
	Area     int
	Ent      int
	Log      []string
}

// szenenTest builds the project with the scene id as the one that plays
// when a game is loaded, and a copy of the save file base that stands in
// the scene's place at the party's starting spot.
func szenenTest(clean, proj []byte, id string, base []byte) (*SzenenTest, error) {
	var pr Projekt
	if err := json.Unmarshal(proj, &pr); err != nil {
		return nil, fmt.Errorf("Projektdatei: %w", err)
	}
	var sc *StorySzene
	for i := range pr.Story {
		if pr.Story[i].ID == id {
			sc = &pr.Story[i]
		}
	}
	if sc == nil {
		return nil, errors.New("Diese Szene gibt es im Projekt nicht")
	}
	if len(base) == 0 {
		return nil, errors.New("Für den Test fehlt ein Spielstand von Dark Dawn")
	}
	x, z := storyTestSpot(pr.storyStartSpot(sc))
	r, err := LoadROMBytes(clean)
	if err != nil {
		return nil, err
	}
	if err := useMapLayout(r); err != nil {
		return nil, err
	}
	out := &SzenenTest{}
	var y float64
	switch {
	case strings.HasPrefix(sc.Ort, ddPrefix):
		area, err := strconv.Atoi(sc.Ort[len(ddPrefix):])
		if err != nil {
			return nil, fmt.Errorf("unbekannter Ort %q", sc.Ort)
		}
		ovl, _, err := r.ddAreaRow(area)
		if err != nil {
			return nil, err
		}
		d, err := r.loadDDOverlay(ovl)
		if err != nil {
			return nil, err
		}
		floor, err := r.ddFloor(d, area)
		if err != nil {
			return nil, err
		}
		y = floor(x, z)
		out.Area, out.Ent = area, 0
		for _, t := range d.ents {
			if o := d.at(t); o+32 <= len(d.ov) && le.Uint32(d.ov[o:]) != 0xffff {
				out.Ent = int(le.Uint32(d.ov[o:]))
				break
			}
		}
	case strings.HasPrefix(sc.Ort, "stadt:"):
		c := pr.town(sc.Ort)
		if c == nil {
			return nil, fmt.Errorf("die Stadt %q gibt es nicht", strings.TrimPrefix(sc.Ort, "stadt:"))
		}
		slots := pr.slotOf()
		for i := range pr.Staedte {
			if &pr.Staedte[i] == c && slots[i] >= 0 {
				out.Area = townSlots[slots[i]].Area
			}
		}
		if out.Area == 0 {
			return nil, errors.New("die Stadt hat noch keinen Kartenplatz")
		}
		for _, m := range c.Marken {
			if m.Typ == "eingang" {
				out.Ent = m.ID
				break
			}
		}
		t := &planTerr{p: c, hs: c.heights()}
		y = t.hcell(x, z)
	default:
		return nil, errors.New("die Szene hat keinen Ort")
	}
	pr.StoryTest = id
	pr.OhneProjektInRom = true // a test ROM opened later must not bring the test back into the project
	pj, err := json.Marshal(pr)
	if err != nil {
		return nil, err
	}
	logf := func(f string, a ...any) { out.Log = append(out.Log, fmt.Sprintf(f, a...)) }
	if out.ROM, err = buildAllSafe(clean, pj, logf); err != nil {
		return out, err
	}
	if out.Save, err = saveWarp(base, out.Area, out.Ent, x, y, z); err != nil {
		return out, err
	}
	out.SaveName, err = saveFileName(out.ROM)
	return out, err
}

// silverDawnData: Silver Dawn's folder of user data (platform/paths.cpp).
func silverDawnData() string {
	switch runtime.GOOS {
	case "windows":
		if b := os.Getenv("LOCALAPPDATA"); b != "" {
			return filepath.Join(b, "SilverDawn")
		}
	case "darwin":
		if h := os.Getenv("HOME"); h != "" {
			return filepath.Join(h, "Library", "Application Support", "SilverDawn")
		}
	default:
		if x := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(x) {
			return filepath.Join(x, "silver-dawn")
		}
		if h := os.Getenv("HOME"); h != "" {
			return filepath.Join(h, ".local", "share", "silver-dawn")
		}
	}
	return ""
}

// silverDawnProgram: Silver Dawn's program: the one set in the settings,
// else the one next to Silver Dusk (its launcher looks for Silver Dusk
// there too).
func silverDawnProgram(cfg Config) string {
	if cfg.SilverDawn != "" {
		if st, err := os.Stat(cfg.SilverDawn); err == nil && !st.IsDir() {
			return cfg.SilverDawn
		}
	}
	self, err := os.Executable()
	if err != nil {
		return ""
	}
	for _, n := range []string{"silver-dawn.exe", "SilverDawn.exe", "silver-dawn", "SilverDawn"} {
		p := filepath.Join(filepath.Dir(self), n)
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

// savedGame: a save file of Silver Dawn for the play button's list.
type savedGame struct {
	Path string `json:"path"`
	Name string `json:"name"`
	Time string `json:"time"`
	Test bool   `json:"test,omitempty"`
}

// silverDawnSaves: Silver Dawn's save files, the newest first.
func silverDawnSaves(cfg Config) []savedGame {
	dir := filepath.Join(silverDawnData(), "saves")
	ents, _ := os.ReadDir(dir)
	type tg struct {
		g savedGame
		t int64
	}
	var all []tg
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sav") {
			continue
		}
		info, err := e.Info()
		if err != nil || info.Size() < saveBlockSize {
			continue
		}
		g := savedGame{Path: filepath.Join(dir, e.Name()), Name: e.Name(), Time: info.ModTime().Format("2006-01-02 15:04")}
		for _, t := range cfg.TestSaves {
			g.Test = g.Test || t == g.Path
		}
		all = append(all, tg{g, info.ModTime().UnixNano()})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].t > all[j].t })
	out := []savedGame{}
	for _, x := range all {
		out = append(out, x.g)
	}
	return out
}

// playScene: the play button in the app: the test ROM next to the opened
// ROM, its save in Silver Dawn's folder, and Silver Dawn started on it.
func (a *App) playScene(cfg Config, romPath string, clean, proj []byte, id, savePath string) (map[string]any, error) {
	res := map[string]any{}
	if savePath == "" {
		for _, g := range silverDawnSaves(cfg) {
			if !g.Test {
				savePath = g.Path
				break
			}
		}
	}
	if savePath == "" {
		return res, errors.New("Kein Spielstand gefunden: spiele einmal in Silver Dawn und speichere, oder wähle einen Spielstand")
	}
	base, err := os.ReadFile(savePath)
	if err != nil {
		return res, err
	}
	st, err := szenenTest(clean, proj, id, base)
	if st != nil {
		res["log"] = st.Log
	}
	if err != nil {
		return res, err
	}
	region, _, _ := romBase(clean)
	out := filepath.Join(filepath.Dir(romPath), "SilverDusk_"+region+"_Szenentest.nds")
	if err := os.WriteFile(out, st.ROM, 0644); err != nil {
		return res, err
	}
	dir := filepath.Join(silverDawnData(), "saves")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return res, err
	}
	sp := filepath.Join(dir, st.SaveName)
	ours := false
	for _, t := range cfg.TestSaves {
		ours = ours || t == sp
	}
	if _, err := os.Stat(sp); err == nil && !ours {
		// never write over a save of the player's own: keep it aside
		if err := os.Rename(sp, sp+".vor-szenentest"); err != nil {
			return res, err
		}
	}
	if err := os.WriteFile(sp, st.Save, 0644); err != nil {
		return res, err
	}
	if !ours {
		a.mu.Lock()
		a.cfg.TestSaves = append(a.cfg.TestSaves, sp)
		a.saveConfig()
		a.mu.Unlock()
	}
	res["rom"], res["save"], res["from"] = out, sp, savePath
	prog := silverDawnProgram(cfg)
	res["silverDawn"] = prog
	if prog != "" {
		cmd := exec.Command(prog, out)
		cmd.Dir = filepath.Dir(prog)
		if err := cmd.Start(); err != nil {
			return res, fmt.Errorf("Silver Dawn ließ sich nicht starten: %v", err)
		}
		go cmd.Wait()
		res["started"] = true
	}
	return res, nil
}

// saveFlagOff: the story flags in a save block (the game's 0x207bd0c, the
// block at 0x207b204 behind the file's 0x20 bytes of head).
const saveFlagOff = 0x20 + 0xb08

// saveSetFlag: a copy of the save file whose newest save has story flag f
// set (for tests of what depends on the story).
func saveSetFlag(save []byte, f int) ([]byte, error) {
	if f <= 0 || f >= 0x2000 {
		return nil, errors.New("falscher Merker")
	}
	s := append([]byte(nil), save...)
	blocks, err := saveNewest(s)
	if err != nil {
		return nil, err
	}
	for _, o := range blocks {
		s[o+saveFlagOff+f>>3] |= 1 << (f & 7)
		saveFixCRC(s, o)
	}
	return s, nil
}
