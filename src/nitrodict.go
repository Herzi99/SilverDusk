package main

// Nitro resource dictionaries (used throughout NSBMD/NSBTX): a header, a
// Patricia tree for lookups by name, fixed-size data entries and 16-byte
// names. The game finds textures and palettes by name through the tree, so
// rebuilt dictionaries must carry a correct tree.
//
//	u8  0, u8 count, u16 total size, u16 8, u16 offset of the data section
//	tree: (count+1) nodes of 4 bytes: refBit, left, right, entry
//	data: u16 entry size, u16 offset of names (from data section), entries, names

import "errors"

type NDict struct {
	Names []string
	Data  [][]byte // one per entry, all the same length
	Unit  int      // entry size (kept for empty dictionaries)
}

// ParseNDict reads the dictionary at base and returns it with its total size.
func ParseNDict(b []byte, base int) (*NDict, int, error) {
	if base+8 > len(b) {
		return nil, 0, errors.New("dictionary out of range")
	}
	d := &NDict{}
	if info := base + int(le.Uint16(b[base+6:])); info+2 <= len(b) {
		d.Unit = int(le.Uint16(b[info:]))
	}
	for _, e := range readDict(b, base) {
		d.Names = append(d.Names, e.name)
		d.Data = append(d.Data, append([]byte(nil), e.data...))
	}
	return d, int(le.Uint16(b[base+2:])), nil
}

func nameBits(s string) [16]byte {
	var n [16]byte
	copy(n[:], s)
	return n
}

func dictBit(n [16]byte, bit int) int {
	return int(n[bit>>3]>>(uint(bit)&7)) & 1
}

type ptNode struct {
	ref         int
	left, right int
	entry       int
	name        [16]byte
}

// patricia builds the lookup tree for the names, in insertion order.
func patricia(names []string) []ptNode {
	nodes := []ptNode{{ref: 127, left: 0, right: 0, entry: 0}}
	for i, s := range names {
		nn := ptNode{name: nameBits(s), entry: i}
		cur := 0
		next := nodes[0].left
		for nodes[next].ref < nodes[cur].ref {
			cur = next
			if dictBit(nn.name, nodes[next].ref) == 1 {
				next = nodes[next].right
			} else {
				next = nodes[next].left
			}
		}
		bit := 127
		for bit > 0 && dictBit(nodes[next].name, bit) == dictBit(nn.name, bit) {
			bit--
		}
		cur = 0
		next = nodes[0].left
		for nodes[next].ref < nodes[cur].ref && nodes[next].ref > bit {
			cur = next
			if dictBit(nn.name, nodes[next].ref) == 1 {
				next = nodes[next].right
			} else {
				next = nodes[next].left
			}
		}
		idx := len(nodes)
		nn.ref = bit
		if dictBit(nn.name, bit) == 1 {
			nn.left, nn.right = next, idx
		} else {
			nn.left, nn.right = idx, next
		}
		if dictBit(nn.name, nodes[cur].ref) == 1 {
			nodes[cur].right = idx
		} else {
			nodes[cur].left = idx
		}
		nodes = append(nodes, nn)
	}
	return nodes
}

// preorder renumbers the tree the way Nintendo's tools store it: depth
// first, left before right, following only edges that go down the tree.
func preorder(nodes []ptNode) []ptNode {
	id := make([]int, len(nodes))
	for i := range id {
		id[i] = -1
	}
	var order []int
	var visit func(n int)
	visit = func(n int) {
		id[n] = len(order)
		order = append(order, n)
		for _, c := range []int{nodes[n].left, nodes[n].right} {
			if nodes[c].ref < nodes[n].ref && id[c] < 0 {
				visit(c)
			}
		}
	}
	visit(0)
	for i := range nodes { // unreachable nodes (should not happen)
		if id[i] < 0 {
			id[i] = len(order)
			order = append(order, i)
		}
	}
	out := make([]ptNode, len(nodes))
	for newI, old := range order {
		n := nodes[old]
		n.left, n.right = id[n.left], id[n.right]
		out[newI] = n
	}
	return out
}

// Build serialises the dictionary.
func (d *NDict) Build() []byte {
	n := len(d.Names)
	unit := d.Unit
	if n > 0 {
		unit = len(d.Data[0])
	}
	tree := preorder(patricia(d.Names))
	dataOff := 8 + len(tree)*4
	size := dataOff + 4 + n*unit + n*16
	out := make([]byte, size)
	out[1] = byte(n)
	le.PutUint16(out[2:], uint16(size))
	le.PutUint16(out[4:], 8)
	le.PutUint16(out[6:], uint16(dataOff))
	for i, t := range tree {
		p := 8 + i*4
		out[p], out[p+1], out[p+2], out[p+3] = byte(t.ref), byte(t.left), byte(t.right), byte(t.entry)
	}
	le.PutUint16(out[dataOff:], uint16(unit))
	le.PutUint16(out[dataOff+2:], uint16(4+n*unit))
	for i := range d.Names {
		copy(out[dataOff+4+i*unit:], d.Data[i])
		copy(out[dataOff+4+n*unit+i*16:], d.Names[i])
	}
	return out
}
