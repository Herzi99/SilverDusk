package main

// Building a built ROM again with a newer builder, for Silver Dawn.
//
// A ROM the builder writes carries its project (sdmark.go) and, in it, the
// builder's revision (builtWith). When a change to the builder changes what
// it builds (a fix of fountains, walls, figures ...), buildRevision is
// raised. Silver Dawn starts the builder with --rebuild-if-old ROM before it
// plays a built ROM: a ROM of an older revision is built again from its own
// project and the ROM it was built from, in place, with its placeholder
// textures beside it, so that the player's towns get the fixes without
// building them again by hand.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// buildRevision: raise it with every change that changes what is built.
const buildRevision = 11 // 2: the market stand and the tent without the wall behind them; 3: set houses without the loose things around them; 4: people without a walk of their own stand as their look-alike; 5: walls along the real outline of houses, trees and things, the fountain with flowing water, houses without loose things; 6: houses block under their eaves, trees under their crown, the fountain's spray see-through; 7: no floor cells taken away around houses (only their outline); 8: softer, hand-laid path outlines, outlines with fewer corners; 9: talk animations (another branch); 10: paths with a curb as Harapa's, the fountain's water moving, its jet without the flat top and the crown; 11: the fountain's jet without its flat top and crown

// withRevision puts the builder's revision into a project.
func withRevision(proj []byte) []byte {
	var m map[string]any
	if len(proj) == 0 || json.Unmarshal(proj, &m) != nil || m == nil {
		return proj
	}
	m["builtWith"] = buildRevision
	b, err := json.Marshal(m)
	if err != nil {
		return proj
	}
	return b
}

// revisionOf: the builder's revision a project was built with (0: older
// than revisions).
func revisionOf(proj []byte) int {
	var p struct {
		BuiltWith int `json:"builtWith"`
	}
	_ = json.Unmarshal(proj, &p)
	return p.BuiltWith
}

// baseFor finds the ROM a built ROM was built from: the one the builder
// remembers, or one beside it with the same SHA-1.
func baseFor(rom, sha string) (string, []byte) {
	a := &App{}
	a.loadConfig()
	if p := a.cfg.BaseROMs[sha]; p != "" {
		if d, err := os.ReadFile(p); err == nil && sha1Hex(d) == sha {
			return p, d
		}
	}
	entries, _ := os.ReadDir(filepath.Dir(rom))
	for _, e := range entries {
		p := filepath.Join(filepath.Dir(rom), e.Name())
		if e.IsDir() || !strings.EqualFold(filepath.Ext(p), ".nds") || p == rom {
			continue
		}
		if info, err := os.Stat(p); err != nil || info.Size() < 64<<20 {
			continue
		}
		if d, err := os.ReadFile(p); err == nil && sha1Hex(d) == sha {
			return p, d
		}
	}
	return "", nil
}

// rebuildIfOld is the command line's --rebuild-if-old ROM. It prints what
// it did, the last line one of "REBUILD current", "REBUILD rebuilt",
// "REBUILD nobase" (the ROM it was built from is not found) or
// "REBUILD error ...", and returns the exit code: 0, or 2 for no base, 1 for
// an error.
func rebuildIfOld(rom string) int {
	fail := func(err error) int {
		fmt.Println("REBUILD error", err)
		return 1
	}
	d, err := os.ReadFile(rom)
	if err != nil {
		return fail(err)
	}
	sha, proj, ok := sdMarkRead(d)
	if !ok || len(proj) == 0 {
		fmt.Println("Diese ROM wurde nicht mit dem Baukasten gebaut oder enthält ihr Projekt nicht.")
		fmt.Println("REBUILD current")
		return 0
	}
	if revisionOf(proj) >= buildRevision {
		fmt.Println("REBUILD current")
		return 0
	}
	basePath, clean := baseFor(rom, sha)
	if clean == nil {
		fmt.Println("Die ROM, aus der diese gebaut wurde, ist nicht zu finden; öffne sie einmal im Baukasten.")
		fmt.Println("REBUILD nobase")
		return 2
	}
	fmt.Println("Neu bauen mit dem Baukasten (Stand", buildRevision, ") aus", filepath.Base(basePath), "…")
	var pack *texPack
	if usesPlaceholders(proj) && buildTargetOf(proj) != targetEmulator {
		pack = newTexPack()
	}
	out, err := buildAllSafePack(clean, proj, func(f string, x ...any) { fmt.Printf(f+"\n", x...) }, pack)
	if err != nil {
		return fail(err)
	}
	// In place, the old one kept until the new one is whole.
	tmp := rom + ".neu"
	if err := os.WriteFile(tmp, out, 0644); err != nil {
		return fail(err)
	}
	// Windows refuses while another program still has the old one open
	// (a virus scanner, a moment after the player's launcher read it):
	// tried a few times.
	err = os.Rename(tmp, rom)
	for try := 0; err != nil && try < 10; try++ {
		time.Sleep(500 * time.Millisecond)
		err = os.Rename(tmp, rom)
	}
	if err != nil {
		os.Remove(tmp)
		return fail(err)
	}
	base := strings.TrimSuffix(rom, filepath.Ext(rom))
	if err := os.WriteFile(base+".xdelta", vcdiffEncode(clean, out), 0644); err != nil {
		return fail(err)
	}
	_ = os.RemoveAll(base + ".textures")
	if pack != nil && len(pack.Files) > 0 {
		if err := pack.write(base + ".textures"); err != nil {
			return fail(err)
		}
		fmt.Printf("Texturen für Silver Dawn: %d Platzhalter, %d KB gespart\n", pack.Made, pack.SavedKB)
	}
	fmt.Println("REBUILD rebuilt")
	return 0
}
