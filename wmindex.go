package main

// The spatial index at the end of a world-map collision file (bridge.go):
//
//	u32 0; u32 np; np x point (3 x fx32); u32 size (bytes of the tree);
//	tree node: u32 count (triangles in the node), box (min xyz, max xyz,
//	fx32), u32 inner, u32 inner (1,1 for an inner node, 0,0 for a leaf);
//	an inner node is followed by its two children, a leaf by count triangle
//	numbers. Leaves are cells of the tile; a triangle is listed in every
//	cell its footprint touches.

import (
	"errors"
	"math"
)

type wmNode struct {
	count    uint32
	min, max Vec
	kids     [2]*wmNode
	tris     []uint32
}

type wmIndex struct {
	head []byte // u32 0, u32 np, points
	root *wmNode
	tail []byte // what follows the tree, kept as it is
}

func parseWMIndex(b []byte) (*wmIndex, error) {
	if len(b) < 8 {
		return nil, errors.New("index too short")
	}
	np := int(le.Uint32(b[4:]))
	h := 8 + 12*np
	if h+4 > len(b) {
		return nil, errors.New("index head too short")
	}
	size := int(le.Uint32(b[h:]))
	if h+4+size > len(b) {
		return nil, errors.New("index size too big")
	}
	o := h + 4
	var node func() (*wmNode, error)
	node = func() (*wmNode, error) {
		if o+36 > len(b) {
			return nil, errors.New("index node cut off")
		}
		n := &wmNode{count: le.Uint32(b[o:])}
		n.min = Vec{fx32(b, o+4), fx32(b, o+8), fx32(b, o+12)}
		n.max = Vec{fx32(b, o+16), fx32(b, o+20), fx32(b, o+24)}
		a, c := le.Uint32(b[o+28:]), le.Uint32(b[o+32:])
		o += 36
		switch {
		case a == 1 && c == 1:
			for i := range n.kids {
				k, err := node()
				if err != nil {
					return nil, err
				}
				n.kids[i] = k
			}
		case a == 0 && c == 0:
			if o+4*int(n.count) > len(b) {
				return nil, errors.New("index leaf cut off")
			}
			for i := 0; i < int(n.count); i++ {
				n.tris = append(n.tris, le.Uint32(b[o+4*i:]))
			}
			o += 4 * int(n.count)
		default:
			return nil, errors.New("unknown index node")
		}
		return n, nil
	}
	root, err := node()
	if err != nil {
		return nil, err
	}
	if o != h+4+size {
		return nil, errors.New("index size does not match its tree")
	}
	return &wmIndex{head: append([]byte(nil), b[:h]...), root: root, tail: append([]byte(nil), b[o:]...)}, nil
}

func (x *wmIndex) bytes() []byte {
	var t []byte
	put := func(v uint32) { var w [4]byte; le.PutUint32(w[:], v); t = append(t, w[:]...) }
	putf := func(f float64) { put(uint32(int32(math.Round(f * 4096)))) }
	var node func(n *wmNode)
	node = func(n *wmNode) {
		put(n.count)
		putf(n.min.X)
		putf(n.min.Y)
		putf(n.min.Z)
		putf(n.max.X)
		putf(n.max.Y)
		putf(n.max.Z)
		if n.kids[0] != nil {
			put(1)
			put(1)
			node(n.kids[0])
			node(n.kids[1])
			return
		}
		put(0)
		put(0)
		for _, id := range n.tris {
			put(id)
		}
	}
	node(x.root)
	out := append([]byte(nil), x.head...)
	var w [4]byte
	le.PutUint32(w[:], uint32(len(t)))
	out = append(out, w[:]...)
	out = append(out, t...)
	return append(out, x.tail...)
}

// add lists triangle id (footprint P) in every leaf its box touches and
// widens the boxes on the way for its height. Returns the number of leaves.
func (x *wmIndex) add(id uint32, P [3]Vec) int {
	lo := Vec{math.Min(P[0].X, math.Min(P[1].X, P[2].X)), math.Min(P[0].Y, math.Min(P[1].Y, P[2].Y)), math.Min(P[0].Z, math.Min(P[1].Z, P[2].Z))}
	hi := Vec{math.Max(P[0].X, math.Max(P[1].X, P[2].X)), math.Max(P[0].Y, math.Max(P[1].Y, P[2].Y)), math.Max(P[0].Z, math.Max(P[1].Z, P[2].Z))}
	var walk func(n *wmNode) int
	walk = func(n *wmNode) int {
		if hi.X < n.min.X || lo.X > n.max.X || hi.Z < n.min.Z || lo.Z > n.max.Z {
			return 0
		}
		got := 0
		if n.kids[0] != nil {
			got = walk(n.kids[0]) + walk(n.kids[1])
		} else {
			n.tris = append(n.tris, id)
			got = 1
		}
		if got > 0 {
			n.min.Y, n.max.Y = math.Min(n.min.Y, lo.Y), math.Max(n.max.Y, hi.Y)
		}
		return got
	}
	got := walk(x.root)
	x.recount(x.root)
	return got
}

// recount sets every node's count: a leaf's list length, an inner node's
// number of different triangles below it.
func (x *wmIndex) recount(n *wmNode) map[uint32]bool {
	if n.kids[0] == nil {
		n.count = uint32(len(n.tris))
		s := map[uint32]bool{}
		for _, t := range n.tris {
			s[t] = true
		}
		return s
	}
	a, b := x.recount(n.kids[0]), x.recount(n.kids[1])
	for k := range b {
		a[k] = true
	}
	n.count = uint32(len(a))
	return a
}
