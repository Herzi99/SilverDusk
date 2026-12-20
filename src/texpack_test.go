package main

import (
	"image/color"
	"strings"
	"testing"
)

func TestDirectTexelIsSilverDawnsDecoding(t *testing.T) {
	// White and opaque; black and transparent; one step of red.
	if got := directTexel(0xFFFF); got != 0xFFFFFFFF {
		t.Fatalf("white: %#x", got)
	}
	if got := directTexel(0); got != 0 {
		t.Fatalf("clear: %#x", got)
	}
	// 1 -> six bits 3 -> eight bits 12.
	if got := directTexel(0x8001); got != 0xFF00000C {
		t.Fatalf("red 1: %#x", got)
	}
}

func TestPlaceholderScale(t *testing.T) {
	if k := placeholderScale(64, 64, 64*64); k != 4 { // 256 colours, 4 KB: 16 by 16 direct is 512 bytes
		t.Fatalf("64x64: %d", k)
	}
	if k := placeholderScale(32, 32, 32*32/2); k != 1 { // 16 by 16 direct is no smaller than 512 bytes
		t.Fatalf("32x32 16 colours: %d", k)
	}
	if k := placeholderScale(128, 32, 128*32); k != 2 {
		t.Fatalf("128x32: %d", k)
	}
}

func TestPlaceholdersAreTheirOwn(t *testing.T) {
	p := newTexPack()
	img := func(c color.NRGBA) *texImg {
		i := &texImg{w: 64, h: 64, pix: make([]color.NRGBA, 64*64)}
		for k := range i.pix {
			i.pix[k] = c
		}
		// Two pictures alike in the small, unlike in the full.
		i.pix[0] = color.NRGBA{c.R ^ 4, c.G, c.B, 255}
		return i
	}
	a, an, err := p.placeholder(img(color.NRGBA{200, 100, 50, 255}), 4)
	if err != nil {
		t.Fatal(err)
	}
	b, bn, err := p.placeholder(img(color.NRGBA{200, 100, 51, 255}), 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(a) != 16*16*2 || len(b) != len(a) || an == bn {
		t.Fatalf("%d bytes, names %s %s", len(a), an, bn)
	}
	if !strings.HasSuffix(an, "_16x16.png") || len(p.Files) != 2 {
		t.Fatalf("%s, %d files", an, len(p.Files))
	}
	// The same picture again: the same placeholder.
	_, cn, _ := p.placeholder(img(color.NRGBA{200, 100, 50, 255}), 4)
	if cn != an || len(p.Files) != 2 {
		t.Fatal("the same picture gave another placeholder")
	}
}
