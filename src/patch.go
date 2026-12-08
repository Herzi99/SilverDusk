package main

// Patch export: the finished game is shared as a VCDIFF patch (.xdelta),
// never as a ROM. Players apply it with xdelta3, Delta Patcher or
// Rom Patcher JS to the backup of their own Dark Dawn (Europe) card.
//
// The encoder writes plain RFC 3284 windows with the default code table,
// one ADD/COPY instruction per run, and the xdelta3 Adler-32 extension on
// every window, so a patch applied to the wrong ROM fails instead of
// producing a broken game.

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"hash/adler32"
)

// SHA-1 of the clean Golden Sun: Dark Dawn (Europe) (En,Fr,De,Es,It) dump.
const cleanEUSHA1 = "0b60543279fcd04c437ee22906e10887475a48ea"

// SHA-1 of the clean Golden Sun: Dark Dawn (USA, Australia) (En,Es) dump.
const cleanUSSHA1 = "298541e857fff37c29f45c043e50d3ae7da00015"

func sha1Hex(b []byte) string {
	s := sha1.Sum(b)
	return hex.EncodeToString(s[:])
}

func vcdVarint(buf *bytes.Buffer, v uint64) {
	var tmp [10]byte
	n := 0
	tmp[n] = byte(v & 0x7f)
	n++
	v >>= 7
	for v > 0 {
		tmp[n] = byte(v&0x7f) | 0x80
		n++
		v >>= 7
	}
	for i := n - 1; i >= 0; i-- {
		buf.WriteByte(tmp[i])
	}
}

const (
	vcdKey    = 32
	vcdStride = 16
	vcdHBits  = 24
	vcdWindow = 8 << 20
)

func vcdHash(b []byte) uint32 {
	var h uint64 = 1469598103934665603
	for _, c := range b[:vcdKey] {
		h ^= uint64(c)
		h *= 1099511628211
	}
	return uint32(h>>20) & (1<<vcdHBits - 1)
}

// vcdiffEncode makes a patch that turns src into tgt.
func vcdiffEncode(src, tgt []byte) []byte {
	table := make([]int32, 1<<vcdHBits)
	for i := range table {
		table[i] = -1
	}
	for p := 0; p+vcdKey <= len(src); p += vcdStride {
		table[vcdHash(src[p:])] = int32(p)
	}
	var out bytes.Buffer
	out.Write([]byte{0xD6, 0xC3, 0xC4, 0x00, 0x00})
	for w0 := 0; w0 < len(tgt); w0 += vcdWindow {
		w1 := w0 + vcdWindow
		if w1 > len(tgt) {
			w1 = len(tgt)
		}
		var data, inst, addr bytes.Buffer
		addStart := -1
		flushAdd := func(end int) {
			if addStart < 0 {
				return
			}
			inst.WriteByte(1) // ADD, size follows
			vcdVarint(&inst, uint64(end-addStart))
			data.Write(tgt[addStart:end])
			addStart = -1
		}
		p := w0
		for p < w1 {
			best, bestLen := -1, 0
			// unchanged data at the same place
			if p < len(src) {
				n := 0
				for p+n < w1 && p+n < len(src) && src[p+n] == tgt[p+n] {
					n++
				}
				if n >= vcdKey {
					best, bestLen = p, n
				}
			}
			if best < 0 && p+vcdKey <= w1 {
				if c := int(table[vcdHash(tgt[p:])]); c >= 0 && bytes.Equal(src[c:c+vcdKey], tgt[p:p+vcdKey]) {
					n := vcdKey
					for p+n < w1 && c+n < len(src) && src[c+n] == tgt[p+n] {
						n++
					}
					best, bestLen = c, n
				}
			}
			if best < 0 {
				if addStart < 0 {
					addStart = p
				}
				p++
				continue
			}
			// grow the match backwards into pending added bytes
			for addStart >= 0 && p > addStart && best > 0 && src[best-1] == tgt[p-1] {
				p--
				best--
				bestLen++
			}
			if addStart >= 0 && addStart == p {
				addStart = -1
			}
			flushAdd(p)
			inst.WriteByte(19) // COPY, size follows, mode 0 (absolute)
			vcdVarint(&inst, uint64(bestLen))
			vcdVarint(&addr, uint64(best))
			p += bestLen
		}
		flushAdd(w1)
		var body bytes.Buffer
		vcdVarint(&body, uint64(w1-w0))
		body.WriteByte(0) // no secondary compression
		vcdVarint(&body, uint64(data.Len()))
		vcdVarint(&body, uint64(inst.Len()))
		vcdVarint(&body, uint64(addr.Len()))
		sum := adler32.Checksum(tgt[w0:w1])
		body.Write([]byte{byte(sum >> 24), byte(sum >> 16), byte(sum >> 8), byte(sum)})
		body.Write(data.Bytes())
		body.Write(inst.Bytes())
		body.Write(addr.Bytes())
		out.WriteByte(0x01 | 0x04) // VCD_SOURCE | xdelta3 Adler-32
		vcdVarint(&out, uint64(len(src)))
		vcdVarint(&out, 0)
		vcdVarint(&out, uint64(body.Len()))
		out.Write(body.Bytes())
	}
	return out.Bytes()
}

// vcdiffDecode applies a patch written by vcdiffEncode (and plain
// single-instruction VCDIFF files); used to check every exported patch.
func vcdiffDecode(src, patch []byte) ([]byte, error) {
	p := 0
	rd := func() (uint64, error) {
		var v uint64
		for i := 0; i < 10; i++ {
			if p >= len(patch) {
				return 0, errors.New("patch ends early")
			}
			c := patch[p]
			p++
			v = v<<7 | uint64(c&0x7f)
			if c&0x80 == 0 {
				return v, nil
			}
		}
		return 0, errors.New("bad number in patch")
	}
	if len(patch) < 5 || !bytes.Equal(patch[:4], []byte{0xD6, 0xC3, 0xC4, 0x00}) {
		return nil, errors.New("not a VCDIFF patch")
	}
	if patch[4] != 0 {
		return nil, errors.New("unsupported patch header")
	}
	p = 5
	var out []byte
	for p < len(patch) {
		ind := patch[p]
		p++
		var segLen, segPos uint64
		if ind&0x01 != 0 {
			segLen, _ = rd()
			segPos, _ = rd()
		}
		if _, err := rd(); err != nil {
			return nil, err
		}
		tlen, _ := rd()
		p++ // delta indicator
		dl, _ := rd()
		il, _ := rd()
		al, _ := rd()
		var sum uint32
		if ind&0x04 != 0 {
			sum = uint32(patch[p])<<24 | uint32(patch[p+1])<<16 | uint32(patch[p+2])<<8 | uint32(patch[p+3])
			p += 4
		}
		data := patch[p : p+int(dl)]
		ins := patch[p+int(dl) : p+int(dl+il)]
		ad := patch[p+int(dl+il) : p+int(dl+il+al)]
		p += int(dl + il + al)
		if segPos+segLen > uint64(len(src)) {
			return nil, errors.New("this patch needs a different ROM")
		}
		seg := src[segPos : segPos+segLen]
		win := make([]byte, 0, tlen)
		di, ii, ai := 0, 0, 0
		rv := func(b []byte, i *int) uint64 {
			var v uint64
			for {
				c := b[*i]
				*i++
				v = v<<7 | uint64(c&0x7f)
				if c&0x80 == 0 {
					return v
				}
			}
		}
		for ii < len(ins) {
			op := ins[ii]
			ii++
			n := int(rv(ins, &ii))
			switch op {
			case 1:
				win = append(win, data[di:di+n]...)
				di += n
			case 19:
				a := int(rv(ad, &ai))
				for k := 0; k < n; k++ {
					if a+k < len(seg) {
						win = append(win, seg[a+k])
					} else {
						win = append(win, win[a+k-len(seg)])
					}
				}
			default:
				return nil, errors.New("unsupported instruction in patch")
			}
		}
		if ind&0x04 != 0 && adler32.Checksum(win) != sum {
			return nil, errors.New("checksum mismatch: this patch needs a different ROM")
		}
		out = append(out, win...)
	}
	return out, nil
}
