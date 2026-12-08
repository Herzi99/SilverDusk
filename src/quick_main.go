//go:build sdtools

package main

import (
	"fmt"
	"os"
)

// quickStart writes a test copy with skip-intro and fast text switched on:
// dawnlab --quickstart in.nds out.nds
func quickStart(in, out string) {
	r, err := LoadROM(in)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	g, err := LoadGame(r, 1)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := g.SetSkipIntro(true); err != nil {
		fmt.Fprintln(os.Stderr, "skip intro:", err)
	}
	if err := g.SetFastText(true); err != nil {
		fmt.Fprintln(os.Stderr, "fast text:", err)
	}
	if err := g.Save(out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("written", out)
}
