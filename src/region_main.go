//go:build sdtools

package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// regionProbe prints what DawnLab found in a ROM: dawnlab --region game.nds
func regionProbe(path string) {
	r, err := LoadROM(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	g, err := LoadGame(r, 1)
	if err != nil {
		fmt.Fprintln(os.Stderr, "not supported:", err)
		os.Exit(1)
	}
	rep := g.Report()
	b, _ := json.MarshalIndent(rep, "", "  ")
	fmt.Println(string(b))
	fmt.Printf("\n%d enemies, %d groups, %d encounter tables, %d areas\n", len(g.Enemies), len(g.Groups), len(g.Tables), len(g.Areas))
	for _, i := range []int{1, 2, 3, 50, 100, 200} {
		if i < len(g.Enemies) {
			fmt.Printf("  enemy %d: %q HP %d lv %d\n", g.Enemies[i].ID, g.Enemies[i].Name, g.Enemies[i].HP, g.Enemies[i].Level)
		}
	}
	if items, err := g.ItemList(); err == nil {
		for _, i := range []int{1, 2, 100} {
			fmt.Printf("  item %d: %q price %d\n", i, items[i].Name, items[i].Price)
		}
	}
	if ab, err := g.Abilities2(); err == nil {
		for _, i := range []int{1, 2, 3} {
			fmt.Printf("  psynergy %d: %q PP %d power %d\n", i, ab[i].Name, ab[i].PP, ab[i].Power)
		}
	}
	st := g.Skips()
	fmt.Printf("  fast text ok=%v  skip intro ok=%v  camera ok=%v\n", st.FastTextOK, st.SkipIntroOK, g.Camera().Supported)
}
