package main

// Placeholder textures for Silver Dawn's texture packs.
//
// The DS has little texture memory, and a built place runs out of it soon.
// With a texPack set on the ROM, a texture that a built place takes over is
// put into the place's textures as a small placeholder instead: the
// picture made smaller (texPackScale times each way at most), in the DS's
// direct-colour format. The full picture goes into the pack, named as
// Silver Dawn names a texture in a pack (app/texture_pack.h): the FNV-1a of
// the placeholder's size and its texels as Silver Dawn decodes them, then
// "_<width>x<height>.png". Silver Dawn draws the full picture in its place;
// elsewhere the placeholder is seen. The texture coordinates of the
// triangles drawn with it are made smaller by as much (addParts).

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"sort"
)

const (
	texPackScale   = 4  // The most a texture is made smaller each way.
	texPackSmalles = 16 // A placeholder is at least this wide and high.
)

type texPack struct {
	Files   map[string][]byte // File name -> PNG.
	byHash  map[uint64][]byte // Placeholder hash -> the full picture's pixels, to tell clashes.
	Made    int               // Placeholders made.
	Where   map[string]int    // Map folder -> placeholders made for it.
	SavedKB int               // Texture memory saved.
}

func newTexPack() *texPack {
	return &texPack{Files: map[string][]byte{}, byHash: map[uint64][]byte{}, Where: map[string]int{}}
}

// texPackHash is Silver Dawn's PolygonRenderer::texture_pack_hash.
func texPackHash(w, h int, rgba []uint32) uint64 {
	hash := uint64(0xCBF29CE484222325)
	add := func(v uint64) { hash = (hash ^ v) * 0x100000001B3 }
	add(uint64(w))
	add(uint64(h))
	for _, p := range rgba {
		add(uint64(p))
	}
	return hash
}

// directTexel is how Silver Dawn decodes a direct-colour texel: five bits a
// channel to six (doubled, and one more when not 0), six to eight.
func directTexel(v uint16) uint32 {
	eight := func(five uint32) uint32 {
		six := five * 2
		if six != 0 {
			six++
		}
		return six<<2 | six>>4
	}
	var a uint32
	if v&0x8000 != 0 {
		a = 31
	}
	return eight(uint32(v)&31) | eight(uint32(v>>5)&31)<<8 | eight(uint32(v>>10)&31)<<16 | eight(a)<<24
}

// placeholderScale: how much smaller a texture of w by h with `size` bytes
// is made (1: not at all).
func placeholderScale(w, h, size int) int {
	for k := texPackScale; k >= 2; k /= 2 {
		if w/k >= texPackSmalles && h/k >= texPackSmalles && (w/k)*(h/k)*2 < size {
			return k
		}
	}
	return 1
}

// placeholder makes the placeholder of a picture k times smaller: its
// texels (direct colour) and the pack's file for it.
func (p *texPack) placeholder(img *texImg, k int) (texels []byte, name string, err error) {
	pw, ph := img.w/k, img.h/k
	vals := make([]uint16, pw*ph)
	for y := 0; y < ph; y++ {
		for x := 0; x < pw; x++ {
			var r, g, b, n, opaque int
			for dy := 0; dy < k; dy++ {
				for dx := 0; dx < k; dx++ {
					c := img.pix[(y*k+dy)*img.w+x*k+dx]
					if c.A >= 128 {
						r, g, b = r+int(c.R), g+int(c.G), b+int(c.B)
						opaque++
					}
					n++
				}
			}
			if opaque*2 < n {
				continue // Transparent: 0.
			}
			vals[y*pw+x] = 0x8000 | uint16(r/opaque>>3) | uint16(g/opaque>>3)<<5 | uint16(b/opaque>>3)<<10
		}
	}
	full := make([]byte, 0, len(img.pix)*4)
	for _, c := range img.pix {
		full = append(full, c.R, c.G, c.B, c.A)
	}
	// One placeholder for one picture: where two pictures make the same
	// placeholder, the second is changed a little until it is its own.
	var hash uint64
	for try := 0; ; try++ {
		rgba := make([]uint32, len(vals))
		for i, v := range vals {
			rgba[i] = directTexel(v)
		}
		hash = texPackHash(pw, ph, rgba)
		have, taken := p.byHash[hash]
		if !taken || bytes.Equal(have, full) {
			break
		}
		if try > 64 {
			return nil, "", fmt.Errorf("no placeholder of its own for a texture")
		}
		i := try % len(vals)
		vals[i] = (vals[i] ^ 1) | 0x8000 // Its red changed by one step, and opaque.
	}
	p.byHash[hash] = full
	texels = make([]byte, len(vals)*2)
	for i, v := range vals {
		texels[2*i], texels[2*i+1] = byte(v), byte(v>>8)
	}
	name = fmt.Sprintf("%016x_%dx%d.png", hash, pw, ph)
	if _, ok := p.Files[name]; !ok {
		pic := image.NewNRGBA(image.Rect(0, 0, img.w, img.h))
		for i, c := range img.pix {
			pic.SetNRGBA(i%img.w, i/img.w, color.NRGBA{c.R, c.G, c.B, c.A})
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, pic); err != nil {
			return nil, "", err
		}
		p.Files[name] = buf.Bytes()
	}
	return texels, name, nil
}

// write puts the pack's pictures into `dir` (made anew).
func (p *texPack) write(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	names := make([]string, 0, len(p.Files))
	for n := range p.Files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if err := os.WriteFile(filepath.Join(dir, n), p.Files[n], 0644); err != nil {
			return err
		}
	}
	return nil
}

// importPlaceholder is importTexture for a texture made a placeholder: its
// name here and how much smaller it is (1: it was not, and was not added).
func (t *tex0) importPlaceholder(src *tex0, tex, pal string, p *texPack) (string, int, error) {
	ti := -1
	for i, n := range src.Tex.Names {
		if n == tex {
			ti = i
		}
	}
	if ti < 0 {
		return "", 1, nil
	}
	param := le.Uint32(src.Tex.Data[ti])
	w, h, fmtc, size := texSize(param)
	k := placeholderScale(w, h, size)
	if fmtc == 5 || k == 1 {
		return "", 1, nil
	}
	decs, pals := decodeTEX0(src.build())
	dec, ok := decs[tex]
	if !ok {
		return "", 1, nil
	}
	img := dec(pals[pal])
	if img == nil || img.w != w || img.h != h {
		return "", 1, nil
	}
	texels, file, err := p.placeholder(img, k)
	if err != nil {
		return "", 1, err
	}
	pw, ph := w/k, h/k
	// The same placeholder already here: used again.
	for i, n := range t.Tex.Names {
		pp := le.Uint32(t.Tex.Data[i])
		if tw, th, tf, ts := texSize(pp); tf == 7 && tw == pw && th == ph {
			o := int(pp&0xFFFF) << 3
			if o+ts <= len(t.texData) && bytes.Equal(t.texData[o:o+ts], texels) {
				t.markScaled(n, k)
				return n, k, nil
			}
		}
	}
	name := uniqueName(tex, func(s string) bool {
		for _, n := range t.Tex.Names {
			if n == s {
				return true
			}
		}
		return false
	})
	t.texData = pad8(t.texData)
	no := len(t.texData)
	if no>>3 > 0xFFFF {
		return "", 1, fmt.Errorf("texture memory of this map is full")
	}
	t.texData = append(t.texData, texels...)
	t.texData = pad8(t.texData)
	codeOf := func(n int) uint32 {
		c := uint32(0)
		for 8<<c < n {
			c++
		}
		return c
	}
	// Repeating and flipping as before; direct colour, its own size.
	np := param&0x000F0000 | 7<<26 | codeOf(pw)<<20 | codeOf(ph)<<23 | uint32(no>>3)
	e := make([]byte, 8)
	le.PutUint32(e, np)
	le.PutUint32(e[4:], 0x80000000|uint32(pw)|uint32(ph)<<11)
	t.Tex.Names = append(t.Tex.Names, name)
	t.Tex.Data = append(t.Tex.Data, e)
	t.markScaled(name, k)
	p.Made++
	p.SavedKB += (size - len(texels)) / 1024
	_ = file
	return name, k, nil
}

func (t *tex0) markScaled(name string, k int) {
	if t.scaled == nil {
		t.scaled = map[string]int{}
	}
	t.scaled[name] = k
}
