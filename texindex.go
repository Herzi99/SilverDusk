package main

// Texture palette: every floor texture of every field map, with a source
// triangle that shows how densely it is tiled.

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"math"
	"sort"
)

type TexEntry struct {
	Map   string  `json:"map"`
	Tex   string  `json:"tex"`
	Pal   string  `json:"pal"`
	Tri   int     `json:"tri"`
	Uses  int     `json:"uses"`
	W     int     `json:"w"`
	H     int     `json:"h"`
	Area  float64 `json:"-"`
}

func (a *App) textureIndex() []TexEntry {
	if a.texIndex != nil {
		return a.texIndex
	}
	var out []TexEntry
	for _, folder := range a.mapFolders() {
		m, err := a.rom.LoadMapModel(folder)
		if err != nil {
			continue
		}
		best := map[string]*TexEntry{}
		for i, t := range m.Tris {
			if t.mat == nil || t.mat.texName == "" || t.mat.tex == nil {
				continue
			}
			w := triWorld(t)
			n := w[1].Sub(w[0]).Cross(w[2].Sub(w[0]))
			area := n.Len() / 2
			if area < 1e-6 || math.Abs(n.Y)/n.Len() < 0.9 {
				continue
			}
			e := best[t.mat.texName]
			if e == nil {
				e = &TexEntry{Map: folder, Tex: t.mat.texName, Pal: t.mat.palName, Tri: i, W: t.mat.tex.w, H: t.mat.tex.h}
				best[t.mat.texName] = e
			}
			e.Uses++
			if area > e.Area {
				e.Tri, e.Area = i, area
			}
		}
		for _, e := range best {
			out = append(out, *e)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Tex != out[j].Tex {
			return out[i].Tex < out[j].Tex
		}
		return out[i].Uses > out[j].Uses
	})
	// one entry per texture name: the map that uses it most
	var uniq []TexEntry
	for _, e := range out {
		if len(uniq) > 0 && uniq[len(uniq)-1].Tex == e.Tex {
			continue
		}
		uniq = append(uniq, e)
	}
	a.texIndex = uniq
	return uniq
}

// texturePNGOf renders one texture of a map (as the material shows it).
func (a *App) texturePNGOf(folder, texName string) ([]byte, error) {
	m, err := a.rom.LoadMapModel(folder)
	if err != nil {
		return nil, err
	}
	for _, t := range m.Tris {
		if t.mat != nil && t.mat.texName == texName && t.mat.tex != nil {
			im := image.NewNRGBA(image.Rect(0, 0, t.mat.tex.w, t.mat.tex.h))
			for i, c := range t.mat.tex.pix {
				im.Set(i%t.mat.tex.w, i/t.mat.tex.w, c)
			}
			var b bytes.Buffer
			png.Encode(&b, im)
			return b.Bytes(), nil
		}
	}
	return nil, errors.New("texture not found")
}
