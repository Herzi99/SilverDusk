package main

// Signs of shops, inns and sanctums for the catalogue: moddata/schilder.json
// (made by schild_gen_test.go from all of Dark Dawn's maps). The houses cut
// out of the towns and the furniture of the inside maps leave their signs
// out (propclean.go isSignTex); each kind of sign is a piece of its own
// here, to hang on a wall, set on a roof or stand on a counter. Each is a
// box of a map with the sign's textures, like the decoration (deko.go).

import (
	"encoding/json"
	"math"
)

// schildGruppe: the catalogue group of the signs (the builder lists them
// together, not under the places they come from)
const schildGruppe = "Schilder"

func init() {
	raw, err := modData.ReadFile("moddata/schilder.json")
	if err != nil {
		return
	}
	var l []dekoEntry
	if err := json.Unmarshal(raw, &l); err != nil {
		panic("moddata/schilder.json: " + err.Error())
	}
	for _, d := range l {
		// no blocking: a sign hangs on a wall or stands on a roof or a
		// counter; one walks under it or beside it
		kB[d.ID] = kBuild{
			name: d.Art, src: d.Src, x0: d.X0, z0: d.Z0, x1: d.X1, z1: d.Z1, gy: d.GY,
			texs: d.Texs, turn: true, gruppe: schildGruppe,
		}
	}
}

// isSchild: a sign piece (moddata/schilder.json)
func isSchild(id string) bool { return len(id) > 2 && id[:2] == "s_" }

// raised: a piece set above the ground (on a roof, on a counter, on a wall):
// it gets no blocking and cuts no floor.
func (o PlanObj) raised() bool { return o.Hoehe > 0 || o.AufDach }

// topAt: the height of the highest upward surface among ws over (x, z)
// (roofs, terraces, counters, the ground); false when there is none.
func topAt(ws [][3]Vec, x, z float64) (float64, bool) {
	best, found := math.Inf(-1), false
	for _, w := range ws {
		if n := triNormal(w); math.Abs(n.Y) < 0.3 {
			continue // walls
		}
		if h, ok := heightOn(w, x, z); ok && h > best {
			best, found = h, true
		}
	}
	return best, found
}
