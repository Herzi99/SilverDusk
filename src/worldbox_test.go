package main

import (
	"math"
	"os"
	"testing"
)

func TestTurnedBoxHoldsTheGamesBoxTurned(t *testing.T) {
	b := placeBox{X: 2, Z: 3, Rot: 0}
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	if x, z := turnedBox(b, 0); !near(x, 2) || !near(z, 3) {
		t.Fatalf("not turned: %v x %v", x, z)
	}
	if x, z := turnedBox(b, 90); !near(x, 3) || !near(z, 2) {
		t.Fatalf("a quarter turn: %v x %v", x, z)
	}
	if x, z := turnedBox(b, 180); !near(x, 2) || !near(z, 3) {
		t.Fatalf("half a turn: %v x %v", x, z)
	}
	// turned by 45 degrees: the box that holds it is wider both ways
	x, z := turnedBox(b, 45)
	if want := 5 / math.Sqrt2; !near(x, want) || !near(z, want) {
		t.Fatalf("45 degrees: %v x %v, want %v", x, z, want)
	}
	// the game's place already turned: only the difference counts
	if x, z := turnedBox(placeBox{X: 2, Z: 3, Rot: 90}, 90); !near(x, 2) || !near(z, 3) {
		t.Fatalf("same turn as the game's: %v x %v", x, z)
	}
}

func TestGameBoxesComeFromTheEntranceTable(t *testing.T) {
	if os.Getenv("ROM") == "" {
		t.Skip("set ROM to a Dark Dawn ROM")
	}
	r, err := LoadROM(os.Getenv("ROM"))
	if err != nil {
		t.Fatal(err)
	}
	// as a build does: the release's own field address
	if err := useMapLayout(r); err != nil {
		t.Fatal(err)
	}
	b := gameBoxes(r)
	if tk, ok := b["tinker"]; !ok || tk.X != 2 || tk.Z != 3 {
		t.Fatalf("tinker: %+v", b["tinker"])
	}
	if _, ok := b["bridge"]; ok {
		t.Fatal("a bridge is no place")
	}
}
