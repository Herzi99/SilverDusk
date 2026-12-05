package main

// Named Nitro blocks (MDL0 models, JNT0/VIS0/SRT0/PAT0/MAT0 animations):
// "MAGC", u32 size, dictionary (entry: u32 offset of the item from the
// block start), item data. Items are self-contained and can be moved.
// Files (BMD0, BCA0, …): 16-byte header, u32 offsets of their blocks.

import (
	"errors"
	"sort"
)

type nblock struct {
	Magic string
	Dict  *NDict   // names; entry data rebuilt on build
	Items [][]byte // in the order they are stored
	Of    []int    // dict entry -> item
}

func parseNBlock(b []byte, o int) (*nblock, error) {
	if o+16 > len(b) {
		return nil, errors.New("block out of range")
	}
	size := int(le.Uint32(b[o+4:]))
	if o+size > len(b) {
		return nil, errors.New("block size out of range")
	}
	d, dsize, err := ParseNDict(b, o+8)
	if err != nil {
		return nil, err
	}
	if d.Unit != 4 && len(d.Names) > 0 {
		return nil, errors.New("unexpected dictionary entry size")
	}
	nb := &nblock{Magic: string(b[o : o+4]), Dict: d}
	offs := make([]int, len(d.Names))
	uniq := map[int]bool{}
	for i := range d.Names {
		offs[i] = int(le.Uint32(d.Data[i]))
		if offs[i] < 8+dsize || offs[i] > size {
			return nil, errors.New("item offset out of range")
		}
		uniq[offs[i]] = true
	}
	var sorted []int
	for v := range uniq {
		sorted = append(sorted, v)
	}
	sort.Ints(sorted)
	idx := map[int]int{}
	for k, v := range sorted {
		end := size
		if k+1 < len(sorted) {
			end = sorted[k+1]
		}
		idx[v] = k
		nb.Items = append(nb.Items, append([]byte(nil), b[o+v:o+end]...))
	}
	for i := range d.Names {
		nb.Of = append(nb.Of, idx[offs[i]])
	}
	// the first item must follow the dictionary directly (no gap we would lose)
	if len(sorted) > 0 && sorted[0] != 8+dsize {
		return nil, errors.New("gap after dictionary")
	}
	return nb, nil
}

func (nb *nblock) build() []byte {
	d := &NDict{Unit: 4, Names: nb.Dict.Names}
	d.Data = make([][]byte, len(nb.Of))
	for i := range d.Data {
		d.Data[i] = make([]byte, 4)
	}
	dl := len(d.Build())
	pos := 8 + dl
	start := make([]int, len(nb.Items))
	for k, it := range nb.Items {
		start[k] = pos
		pos += len(it)
	}
	for i, k := range nb.Of {
		le.PutUint32(d.Data[i], uint32(start[k]))
	}
	out := make([]byte, 8, pos)
	copy(out, nb.Magic)
	le.PutUint32(out[4:], uint32(pos))
	out = append(out, d.Build()...)
	for _, it := range nb.Items {
		out = append(out, it...)
	}
	return out
}

func (nb *nblock) item(name string) []byte {
	for i, n := range nb.Dict.Names {
		if n == name {
			return nb.Items[nb.Of[i]]
		}
	}
	return nil
}

// itemToEnd returns an item together with everything stored after it in
// the block: animation items keep their keyframe data behind all item
// headers, at offsets relative to the item, so copying the item alone
// loses it.
func (nb *nblock) itemToEnd(name string) []byte {
	for i, n := range nb.Dict.Names {
		if n == name {
			var out []byte
			for _, it := range nb.Items[nb.Of[i]:] {
				out = append(out, it...)
			}
			return out
		}
	}
	return nil
}

func (nb *nblock) add(name string, data []byte) {
	for len(data)%4 != 0 {
		data = append(data, 0)
	}
	nb.Items = append(nb.Items, data)
	nb.Dict.Names = append(nb.Dict.Names, name)
	nb.Dict.Data = append(nb.Dict.Data, make([]byte, 4))
	nb.Of = append(nb.Of, len(nb.Items)-1)
}

// replaceItem swaps the data of an item (by name).
func (nb *nblock) replaceItem(name string, data []byte) {
	for i, n := range nb.Dict.Names {
		if n == name {
			nb.Items[nb.Of[i]] = data
		}
	}
}

// nfile is a Nitro file: header and blocks.
type nfile struct {
	Head   []byte // 16-byte header (size and offsets are rewritten)
	Blocks [][]byte
}

func parseNFile(b []byte) (*nfile, error) {
	if len(b) < 16 {
		return nil, errors.New("file too small")
	}
	hs := int(le.Uint16(b[12:]))
	n := int(le.Uint16(b[14:]))
	if hs < 16 || 16+n*4 > len(b) {
		return nil, errors.New("bad file header")
	}
	f := &nfile{Head: append([]byte(nil), b[:hs+n*4]...)}
	for i := 0; i < n; i++ {
		o := int(le.Uint32(b[16+i*4:]))
		if o+8 > len(b) {
			return nil, errors.New("block out of range")
		}
		size := int(le.Uint32(b[o+4:]))
		if o+size > len(b) {
			return nil, errors.New("block size out of range")
		}
		f.Blocks = append(f.Blocks, append([]byte(nil), b[o:o+size]...))
	}
	return f, nil
}

func (f *nfile) build() []byte {
	out := append([]byte(nil), f.Head...)
	for i, bl := range f.Blocks {
		for len(out)%4 != 0 {
			out = append(out, 0)
		}
		le.PutUint32(out[16+i*4:], uint32(len(out)))
		out = append(out, bl...)
	}
	le.PutUint32(out[8:], uint32(len(out)))
	return out
}
