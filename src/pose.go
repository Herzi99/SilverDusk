package main

// Poses and gestures of people: a person can play another animation of its
// model while standing (in place of STAND: sitting, sleeping, praying,
// playing an instrument …) and when talked to (in place of TALK: nodding,
// clapping, thanking …).
//
// The game plays STAND and TALK by name from the model's list (mdl.mdlr,
// ANMC). Such a person gets a copy of its model in which STAND (or TALK) is
// the chosen animation: its files under the other name, and its entry in
// the list under it. The copy takes a free entry of the character table, as
// the project's own characters do (figdesign.go).

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// poseSkip: animations of the models that are not poses or gestures
var poseSkip = map[string]bool{"STAND": true, "WALK": true, "RUN": true, "TALK": true, "FACE_CONTROL": true, "FACE_CONTLOR": true, "mdl": true, "T_POSE": true}

// modelPoses: the animations of the model at path a person can take (sorted).
func modelPoses(r *ROM, path string) []string {
	fid, ok := r.ByName[path]
	if !ok {
		return nil
	}
	raw := r.File(fid)
	var mdlr []byte
	names, files := narcNames(raw), narcFiles(raw)
	for i, n := range names {
		if n == "mdl.mdlr" {
			mdlr = files[i]
		}
	}
	seen := map[string]bool{}
	var out []string
	for _, n := range names {
		i := strings.Index(n, ".")
		if i <= 0 || !strings.HasSuffix(n, ".nsbca") {
			continue
		}
		a := n[:i]
		if poseSkip[a] || seen[a] || anmcEntry(mdlr, a) == nil {
			continue
		}
		seen[a] = true
		out = append(out, a)
	}
	sort.Strings(out)
	return out
}

// posedModel: a copy of a model archive with pose as its STAND and gesture
// as its TALK ("" keeps the model's own).
func posedModel(raw []byte, pose, gesture string) ([]byte, error) {
	names, files := narcNames(raw), narcFiles(raw)
	mi := -1
	for i, n := range names {
		if n == "mdl.mdlr" {
			mi = i
		}
	}
	if mi < 0 {
		return nil, errors.New("model without its list of animations")
	}
	mdlr := files[mi]
	swaps := map[string]string{} // STAND/TALK -> the animation it becomes
	if pose != "" {
		swaps["STAND"] = pose
	}
	if gesture != "" {
		swaps["TALK"] = gesture
	}
	for to, from := range swaps {
		e := anmcEntry(mdlr, from)
		if e == nil {
			return nil, fmt.Errorf("the model has no animation %s", from)
		}
		n := int(le.Uint32(e))
		entry := make([]byte, 4+len(to)+1+16)
		le.PutUint32(entry, uint32(len(to)))
		copy(entry[4:], to)
		copy(entry[4+len(to)+1:], e[4+n+1:])
		if m, ok := anmcReplace(mdlr, to, entry); ok {
			mdlr = m
		} else if m, ok := anmcAdd(mdlr, entry); ok {
			mdlr = m
		} else {
			return nil, errors.New("the model's list of animations could not be changed")
		}
	}
	// the files: the chosen animation's under STAND's (or TALK's) name, the
	// old ones left out (an animation's parts belong together)
	var on []string
	var of [][]byte
	for i, n := range names {
		dot := strings.Index(n, ".")
		base := n
		if dot > 0 {
			base = n[:dot]
		}
		if _, ok := swaps[base]; ok && i != mi {
			continue
		}
		if i == mi {
			on, of = append(on, n), append(of, mdlr)
			continue
		}
		on, of = append(on, n), append(of, files[i])
	}
	for to, from := range swaps {
		for i, n := range names {
			if strings.HasPrefix(n, from+".") {
				on = append(on, to+n[len(from):])
				of = append(of, files[i])
			}
		}
	}
	idx := make([]int, len(on))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return strings.ToLower(on[idx[a]]) < strings.ToLower(on[idx[b]]) })
	sn, sf := make([]string, len(on)), make([][]byte, len(on))
	for k, i := range idx {
		sn[k], sf[k] = on[i], of[i]
	}
	return narcBuildNamed(sn, sf), nil
}

// buildPoses gives every person with a pose or gesture a posed copy of its
// model (one copy for the same model, pose and gesture) and its number.
// After buildDesigns: an own character is posed from its own model.
func (r *ROM) buildPoses(pr *Projekt, logf func(string, ...any)) error {
	type key struct {
		char        int
		pose, geste string
	}
	var figs []*PlanFigur
	for ci := range pr.Staedte {
		for k := range pr.Staedte[ci].Figuren {
			figs = append(figs, &pr.Staedte[ci].Figuren[k])
		}
	}
	for oi := range pr.DDOrte {
		for k := range pr.DDOrte[oi].Figuren {
			figs = append(figs, &pr.DDOrte[oi].Figuren[k])
		}
	}
	var want []key
	seen := map[key]bool{}
	for _, f := range figs {
		if f.Pose == "" && f.Geste == "" {
			continue
		}
		k := key{f.Char, f.Pose, f.Geste}
		if !seen[k] {
			seen[k] = true
			want = append(want, k)
		}
	}
	if len(want) == 0 {
		return nil
	}
	tab, err := charTable(r)
	if err != nil {
		return err
	}
	free, err := freeCharSlots(r)
	if err != nil {
		return err
	}
	// slots the own characters took are no longer free: freeCharSlots reads
	// the table as it is now
	var files []addFile
	char := map[key]int{}
	for _, k := range want {
		if k.char <= 0 || k.char >= len(tab) || tab[k.char] == mapFileFidBase {
			return fmt.Errorf("person with a pose: unknown character %d", k.char)
		}
		if len(free) == 0 {
			return errors.New("too many people with their own pose or gesture")
		}
		b, err := posedModel(r.File(tab[k.char]), k.pose, k.geste)
		if err != nil {
			return fmt.Errorf("character %d: %w", k.char, err)
		}
		char[k] = free[0]
		free = free[1:]
		r.noteCharSource(char[k], k.char)
		files = append(files, addFile{Name: fmt.Sprintf("f_sdp_%d.narc", char[k]), Data: b})
		logf("  Figur %d mit %s/%s → Figur %d", k.char, k.pose, k.geste, char[k])
	}
	fids := r.AddDir("dl_posen", files)
	for i, k := range want {
		if err := r.setCharModel(char[k], fids[i]); err != nil {
			return err
		}
	}
	for _, f := range figs {
		if n, ok := char[key{f.Char, f.Pose, f.Geste}]; ok {
			f.Char = n
		}
	}
	return nil
}
