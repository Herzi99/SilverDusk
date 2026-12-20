package main

import (
	"bytes"
	"regexp"
	"sort"
	"strings"
)

// Some townsfolk models have no walking animation (WALK): only STAND and
// TALK. Set to walk, such a person lay on the ground and turned. Another
// model with the same skeleton (the same bone names) lends its WALK: its
// animation files go into the model's archive, and WALK into its list of
// animations (mdl.mdlr, section ANMC).

var boneName = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]{2,30}`)

// bonesSeen: modelBones per ROM and path (the catalogue asks for many).
var bonesSeen = map[*ROM]map[string]string{}

// modelBones: the bone names of a field model, as one string to compare.
func modelBones(r *ROM, path string) string {
	if m := bonesSeen[r]; m != nil {
		if s, ok := m[path]; ok {
			return s
		}
	} else {
		bonesSeen[r] = map[string]string{}
	}
	s := readBones(r, path)
	bonesSeen[r][path] = s
	return s
}

func readBones(r *ROM, path string) string {
	id, ok := r.ByName[path]
	if !ok {
		return ""
	}
	raw := r.File(id)
	names, files := narcNames(raw), narcFiles(raw)
	var bones []string
	for i, n := range names {
		if n != "mdl.nsbmdbin" {
			continue
		}
		d := files[i]
		if dd, err := lz40Decode(d); err == nil {
			d = dd
		}
		for _, s := range boneName.FindAllString(string(d), -1) {
			if strings.Contains(s, "_") && !strings.HasPrefix(s, "f_") {
				bones = append(bones, s)
			}
		}
	}
	sort.Strings(bones)
	return strings.Join(bones, ",")
}

// walkDonor: a field model with WALK and the same skeleton as path, ""
// when there is none. Models of the same town (name prefix) first.
func walkDonor(r *ROM, path string) string {
	want := modelBones(r, path)
	if want == "" {
		return ""
	}
	base := strings.TrimSuffix(strings.TrimPrefix(path, "flmodel/f_"), ".narc")
	town := base
	if i := strings.Index(base, "_"); i > 0 {
		town = base[:i]
	}
	var same, other []string
	for _, p := range r.Names {
		if !strings.HasPrefix(p, "flmodel/f_") || p == path || !modelWalks(r, p) {
			continue
		}
		if strings.HasPrefix(p, "flmodel/f_"+town+"_") {
			same = append(same, p)
		} else {
			other = append(other, p)
		}
	}
	sort.Strings(same)
	sort.Strings(other)
	for _, p := range append(same, other...) {
		if modelBones(r, p) == want {
			return p
		}
	}
	return ""
}

// lendWalk gives the model at path the WALK of a model with the same
// skeleton. It returns false when there is no such model (the person then
// only stands); true when the model walks (now or already).
func lendWalk(r *ROM, path string) bool {
	if modelWalks(r, path) {
		return true
	}
	donor := walkDonor(r, path)
	if donor == "" {
		return false
	}
	raw := r.File(r.ByName[donor])
	dn, df := narcNames(raw), narcFiles(raw)
	var walkFiles []string
	var walkData [][]byte
	var entry, mdlr []byte
	for i, n := range dn {
		if strings.HasPrefix(n, "WALK.") {
			walkFiles = append(walkFiles, n)
			walkData = append(walkData, df[i])
		}
		if n == "mdl.mdlr" {
			mdlr = df[i]
			entry = anmcEntry(mdlr, "WALK")
		}
	}
	if len(walkFiles) == 0 || entry == nil {
		return false
	}
	id := r.ByName[path]
	own := r.File(id)
	names, files := narcNames(own), narcFiles(own)
	// A model without WALK is often one that sits or lies: its STAND and
	// its TALK are that pose. Walking, it would lie down whenever it stops,
	// and talked to, it lay down and got up again. Both come from the same
	// look-alike (lentPoses), so it stands and talks upright.
	lent := map[string][]byte{}
	posed := map[string]bool{}
	for i, n := range names {
		if n != "mdl.mdlr" {
			continue
		}
		m, ok := anmcAdd(files[i], entry)
		if !ok {
			return false
		}
		for _, pose := range lentPoses {
			e := anmcEntry(mdlr, pose)
			if e == nil {
				continue
			}
			m2, ok := anmcReplace(m, pose, e)
			if !ok {
				continue
			}
			for k, dname := range dn {
				if strings.HasPrefix(dname, pose+".") {
					lent[dname] = df[k]
				}
			}
			m = m2
			posed[pose] = true
		}
		files[i] = m
	}
	// the pose's files: the look-alike's in place of the model's own
	// (those the look-alike has not are left out: an animation's parts
	// belong together)
	keep := names[:0:0]
	var keepData [][]byte
	for i, n := range names {
		if d, ok := lent[n]; ok {
			files[i] = d
			delete(lent, n)
		} else if posed[poseOf(n)] {
			continue
		}
		keep = append(keep, n)
		keepData = append(keepData, files[i])
	}
	names, files = keep, keepData
	for n, d := range lent {
		names = append(names, n)
		files = append(files, d)
	}
	names = append(names, walkFiles...)
	files = append(files, walkData...)
	// the archive lists its files by name, as the game's own: case ignored
	idx := make([]int, len(names))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return strings.ToLower(names[idx[a]]) < strings.ToLower(names[idx[b]]) })
	sn, sf := make([]string, len(names)), make([][]byte, len(names))
	for k, i := range idx {
		sn[k], sf[k] = names[i], files[i]
	}
	r.SetFile(id, narcBuildNamed(sn, sf))
	return true
}

// lentPoses: the animations a person who borrows WALK also takes from the
// look-alike: STAND (standing still) and TALK (talked to, the game plays it
// by name from the model's list).
var lentPoses = []string{"STAND", "TALK"}

// poseOf: the lent pose an animation file belongs to ("TALK.nsbca":
// "TALK"), "" for any other file.
func poseOf(file string) string {
	for _, p := range lentPoses {
		if strings.HasPrefix(file, p+".") {
			return p
		}
	}
	return ""
}

// anmcEntry: the bytes of one animation's entry in a mdl.mdlr (u32 name
// length, the name, 0, four u32), nil when it has none.
func anmcEntry(mdlr []byte, name string) []byte {
	start, end, ok := anmcSpan(mdlr)
	if !ok {
		return nil
	}
	for p := start + 4; p+4 <= end; {
		n := int(le.Uint32(mdlr[p:]))
		size := 4 + n + 1 + 16
		if n <= 0 || p+size > end {
			return nil
		}
		if string(mdlr[p+4:p+4+n]) == name {
			return append([]byte(nil), mdlr[p:p+size]...)
		}
		p += size
	}
	return nil
}

// anmcReplace puts entry in place of the animation called name.
func anmcReplace(mdlr []byte, name string, entry []byte) ([]byte, bool) {
	start, end, ok := anmcSpan(mdlr)
	if !ok {
		return nil, false
	}
	for p := start + 4; p+4 <= end; {
		n := int(le.Uint32(mdlr[p:]))
		size := 4 + n + 1 + 16
		if n <= 0 || p+size > end {
			return nil, false
		}
		if string(mdlr[p+4:p+4+n]) == name {
			var b bytes.Buffer
			b.Write(mdlr[:start-4])
			var u [4]byte
			le.PutUint32(u[:], uint32(int(le.Uint32(mdlr[start-4:]))-size+len(entry)))
			b.Write(u[:])
			b.Write(mdlr[start:p])
			b.Write(entry)
			b.Write(mdlr[p+size:])
			return b.Bytes(), true
		}
		p += size
	}
	return nil, false
}

// anmcAdd puts an entry at the end of the ANMC section and counts it.
func anmcAdd(mdlr, entry []byte) ([]byte, bool) {
	start, end, ok := anmcSpan(mdlr)
	if !ok {
		return nil, false
	}
	var b bytes.Buffer
	b.Write(mdlr[:start-4])
	size := le.Uint32(mdlr[start-4:]) + uint32(len(entry))
	var u [4]byte
	le.PutUint32(u[:], size)
	b.Write(u[:])
	le.PutUint32(u[:], le.Uint32(mdlr[start:])+1)
	b.Write(u[:])
	b.Write(mdlr[start+4 : end])
	b.Write(entry)
	b.Write(mdlr[end:])
	return b.Bytes(), true
}

// anmcSpan: where the ANMC section's content lies (from its count to its
// end); its size (u32) stands just before start.
func anmcSpan(mdlr []byte) (start, end int, ok bool) {
	i := bytes.Index(mdlr, []byte("ANMC\x00"))
	if i < 0 || i+13 > len(mdlr) {
		return 0, 0, false
	}
	start = i + 9
	end = start + int(le.Uint32(mdlr[i+5:]))
	if end > len(mdlr) {
		return 0, 0, false
	}
	return start, end, true
}
