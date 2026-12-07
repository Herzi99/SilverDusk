package main

// Generator for moddata/bauset.json: houses of Dark Dawn's towns with their
// doors. Input: the door survey of tools/doorsurvey.py (JSON lines, one per
// entrance: entrance place and facing, the interior it led into and the way
// back). For every door the house around it is found in the town's
// collision: the region without floor at the entrance's height behind the
// door. Run:
//
//	BAUSET=clean.nds SURVEY=a.jsonl,b.jsonl OUT=moddata/bauset.json go test -run TestBausetGen
import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"testing"
)

type surveyRec struct {
	Area, Ent int
	At        [3]float64
	Face      int
	Inside    []int
	Back      []int
}

func TestBausetGen(t *testing.T) {
	f := os.Getenv("BAUSET")
	if f == "" {
		t.Skip()
	}
	r, err := LoadROM(f)
	if err != nil {
		t.Fatal(err)
	}
	useMapLayout(r)
	var recs []surveyRec
	for _, fn := range strings.Split(os.Getenv("SURVEY"), ",") {
		fh, err := os.Open(fn)
		if err != nil {
			t.Fatal(err)
		}
		sc := bufio.NewScanner(fh)
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		for sc.Scan() {
			var x struct {
				Area   int        `json:"area"`
				Ent    int        `json:"ent"`
				At     [3]float64 `json:"at"`
				Face   int        `json:"face"`
				Inside []int      `json:"inside"`
				Back   []int      `json:"back"`
			}
			if json.Unmarshal(sc.Bytes(), &x) == nil {
				recs = append(recs, surveyRec{x.Area, x.Ent, x.At, x.Face, x.Inside, x.Back})
			}
		}
		fh.Close()
	}
	out := bausetFromSurvey(r, recs, t.Logf)
	// checked by eye (TestBausetSheet): only pieces or no building
	off := map[string]bool{}
	for _, id := range strings.Fields(os.Getenv("OFF")) {
		off[id] = true
	}
	for i := range out {
		out[i].Off = off[out[i].ID]
	}
	b, _ := json.MarshalIndent(out, "", " ")
	os.WriteFile(os.Getenv("OUT"), b, 0644)
	t.Logf("%d houses", len(out))
}

// family: the area's folder without its story-state suffix
func townFamily(folder string) string {
	for _, suf := range []string{"_ep", "_iv", "_ym", "_a", "_b", "_c", "a", "b", "c"} {
		if strings.HasSuffix(folder, suf) && len(folder) > len(suf)+3 {
			return strings.TrimSuffix(folder, suf)
		}
	}
	return folder
}

func bausetFromSurvey(r *ROM, recs []surveyRec, logf func(string, ...any)) []bausetHouse {
	famAreas := map[string][]int{}
	for a := 0; a < 1024; a++ {
		if fo, err := r.ddAreaFolder(a); err == nil {
			fam := townFamily(fo)
			famAreas[fam] = append(famAreas[fam], a)
		}
	}
	var out []bausetHouse
	models := map[string]*MapModel{}
	count := map[string]int{}
	for _, s := range recs {
		if len(s.Inside) < 2 || len(s.Back) < 2 {
			continue
		}
		folder, err := r.ddAreaFolder(s.Area)
		if err != nil {
			continue
		}
		bf, err := r.ddAreaFolder(s.Back[0])
		if err != nil || townFamily(bf) != townFamily(folder) || s.Back[1] != s.Ent {
			continue // not a house: a road out, a gate to another map
		}
		inF, _ := r.ddAreaFolder(s.Inside[0])
		if townFamily(inF) == townFamily(folder) {
			continue // the same town (another part of it)
		}
		m := models[folder]
		if m == nil {
			if m, err = r.LoadMapModel(folder); err != nil {
				continue
			}
			models[folder] = m
		}
		a := float64(s.Face) / 65536 * 2 * math.Pi
		fx, fz := math.Sin(a), math.Cos(a) // facing; the door is behind
		ex, gy, ez := s.At[0], s.At[1], s.At[2]
		px, pz := ex-fx*0.9, ez-fz*0.9
		// top of the model over a 0.5 grid around the door
		const st = 0.5
		const R = 16.0
		gx0, gz0 := math.Floor((ex-R)/st)*st, math.Floor((ez-R)/st)*st
		n := int(2 * R / st)
		top := make([]float64, n*n)
		for i := range top {
			top[i] = -1e9
		}
		for _, tr := range m.Tris {
			w := triWorld(tr)
			minx, maxx := math.Min(w[0].X, math.Min(w[1].X, w[2].X)), math.Max(w[0].X, math.Max(w[1].X, w[2].X))
			minz, maxz := math.Min(w[0].Z, math.Min(w[1].Z, w[2].Z)), math.Max(w[0].Z, math.Max(w[1].Z, w[2].Z))
			if maxx < gx0 || minx > gx0+2*R || maxz < gz0 || minz > gz0+2*R {
				continue
			}
			i0, i1 := int(math.Max(0, math.Floor((minx-gx0)/st))), int(math.Min(float64(n-1), math.Floor((maxx-gx0)/st)))
			j0, j1 := int(math.Max(0, math.Floor((minz-gz0)/st))), int(math.Min(float64(n-1), math.Floor((maxz-gz0)/st)))
			for j := j0; j <= j1; j++ {
				for i := i0; i <= i1; i++ {
					cx, cz := gx0+(float64(i)+0.5)*st, gz0+(float64(j)+0.5)*st
					if h, in := heightOn(w, cx, cz); in && h > top[j*n+i] {
						top[j*n+i] = h
					}
				}
			}
			// vertical walls cover no cell centre: count their top at their cells
			if triNormal(w).Y < 0.3 {
				for _, v := range w {
					i, j := int((v.X-gx0)/st), int((v.Z-gz0)/st)
					if i >= 0 && j >= 0 && i < n && j < n && v.Y > top[j*n+i] {
						top[j*n+i] = v.Y
					}
				}
			}
		}
		tall := func(i, j int) bool {
			return i >= 0 && j >= 0 && i < n && j < n && top[j*n+i] > gy+1.8
		}
		// first tall spot behind the door
		si, sj, found := 0, 0, false
		for d := 0.5; d <= 4; d += 0.25 {
			x, z := ex-fx*d, ez-fz*d
			i, j := int((x-gx0)/st), int((z-gz0)/st)
			if tall(i, j) {
				si, sj, found = i, j, true
				break
			}
		}
		if !found {
			logf("%s %d: no house behind the door", folder, s.Ent)
			continue
		}
		seen := map[[2]int]bool{{si, sj}: true}
		q := [][2]int{{si, sj}}
		x0, z0, x1, z1 := 1e9, 1e9, -1e9, -1e9
		big := false
		for len(q) > 0 {
			k := q[0]
			q = q[1:]
			cx, cz := gx0+(float64(k[0])+0.5)*st, gz0+(float64(k[1])+0.5)*st
			x0, z0 = math.Min(x0, cx), math.Min(z0, cz)
			x1, z1 = math.Max(x1, cx), math.Max(z1, cz)
			if x1-x0 > 18 || z1-z0 > 18 {
				big = true
				break
			}
			for _, dd := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				nb := [2]int{k[0] + dd[0], k[1] + dd[1]}
				if !seen[nb] && tall(nb[0], nb[1]) {
					seen[nb] = true
					q = append(q, nb)
				}
			}
		}
		if big || len(seen) < 8 {
			logf("%s %d: house outline not found (%d cells, big %v)", folder, s.Ent, len(seen), big)
			continue
		}
		x0, z0, x1, z1 = x0-st/2-0.3, z0-st/2-0.3, x1+st/2+0.3, z1+st/2+0.3
		// the front reaches to the doorstep
		if fz > 0.7 {
			z1 = math.Max(z1, pz+0.2)
		}
		// one building with several doors: keep the first
		dup := false
		for _, o := range out {
			if o.Src != folder {
				continue
			}
			ix := math.Max(0, math.Min(o.X1, x1)-math.Max(o.X0, x0))
			iz := math.Max(0, math.Min(o.Z1, z1)-math.Max(o.Z0, z0))
			if ix*iz > 0.5*math.Min((o.X1-o.X0)*(o.Z1-o.Z0), (x1-x0)*(z1-z0)) {
				dup = true
			}
		}
		if dup {
			continue
		}
		fam := townFamily(folder)
		count[fam]++
		out = append(out, bausetHouse{
			ID:  fmt.Sprintf("%s_%d", fam, s.Ent),
			Src: folder, Town: fam, Nr: count[fam],
			X0: round2(x0), Z0: round2(z0), X1: round2(x1), Z1: round2(z1), GY: gy,
			Door: bausetDoor{EX: ex, EZ: ez, Dir: uint32(s.Face), PX: round2(px), PZ: round2(pz),
				In: s.Inside[0], InEnt: s.Inside[1], Back: famAreas[fam], BackEnt: s.Ent},
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// TestBausetSheet renders every house of a bauset file as it would be cut
// (seen from the south-east, like the game's camera) into one picture.
func TestBausetSheet(t *testing.T) {
	f := os.Getenv("SHEET")
	if f == "" {
		t.Skip()
	}
	r, _ := LoadROM(f)
	useMapLayout(r)
	var hs []bausetHouse
	raw, _ := os.ReadFile(os.Getenv("IN"))
	json.Unmarshal(raw, &hs)
	models := map[string]*MapModel{}
	dir := os.Getenv("OUTDIR")
	os.MkdirAll(dir, 0755)
	for _, h := range hs {
		m := models[h.Src]
		if m == nil {
			m, _ = r.LoadMapModel(h.Src)
			models[h.Src] = m
		}
		if m == nil {
			continue
		}
		skip := map[string]bool{}
		for _, x := range append(append([]string(nil), kGroundTex...), h.Ground...) {
			skip[x] = true
		}
		sel := pieceSel{h.X0, h.Z0, h.X1, h.Z1}
		sel.norm()
		var tr []tri
		for _, t := range m.Tris {
			if t.mat == nil || skip[t.mat.texName] {
				continue
			}
			w := triWorld(t)
			c := centroid(w)
			if !sel.has(c.X, c.Z) || c.Y < h.GY-0.4 || flatAt(w, h.GY) {
				continue
			}
			tr = append(tr, t)
		}
		p := 50 * math.Pi / 180
		cp, sp := math.Cos(p), math.Sin(p)
		b, _ := renderProj(tr, 220, func(v vtx) (float64, float64, float64) {
			return v.x, v.y*cp - v.z*sp, v.y*sp + v.z*cp
		}, true)
		os.WriteFile(fmt.Sprintf("%s/%s.png", dir, h.ID), b, 0644)
	}
}
