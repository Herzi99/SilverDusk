package main

// Stadtbaukasten: a town plan made in the browser editor (baukasten.html)
// becomes a field map. The plan is a grid of 1x1 cells (ground type and
// height level per cell), objects from a catalogue (buildings, stalls,
// palms ... with wall and roof colour), fountains, and entrance/exit marks.

import (
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Plan struct {
	Name string `json:"name"`
	// Platz: the town's map slot (1 = townSlots[0]); fixed once given, so
	// saved games stay in the same town when others are added or deleted
	Platz   int         `json:"platz,omitempty"`
	X0      int         `json:"x0"`
	Z0      int         `json:"z0"`
	W       int         `json:"w"`
	H       int         `json:"h"`
	Boden   []string    `json:"boden"` // one char per cell, see planGround
	Hoehe   []string    `json:"hoehe"` // '0'..'8' level (4 = 0), 'r' ramp
	Objekte []PlanObj   `json:"objekte"`
	Linien  []PlanLine  `json:"linien,omitempty"`
	Marken  []PlanMark  `json:"marken"`
	Figuren []PlanFigur `json:"figuren,omitempty"`
	// Ausloeser: scenes that play when the party walks into a place of the
	// map (ausloeser.go)
	Ausloeser []Ausloeser `json:"ausloeser,omitempty"`
	// Musik: background music, number of the piece in the sound archive
	// (none: the town template's own); musik.go
	Musik *int `json:"musik,omitempty"`
	// Art: what the area looks like: "" or "stadt" (town), "hoehle" (cave:
	// rock floors and walls, darker), "ruine" (ruin stones); artstyle.go
	Art string `json:"art,omitempty"`
	// Kampf: random battles in the area: an encounter zone of the game
	// (the codes in front of the encounter tables), 0 = none; areaenc.go
	Kampf int `json:"kampf,omitempty"`
	// Raetsel: puzzle objects (raetsel.go)
	Raetsel []PlanRaetsel `json:"raetsel,omitempty"`
	// Kulisse: a stage set, a town that came with a helper's scene package
	// (builder/teilen.js): exits and doors into places the package does not
	// have lead back into the town instead of stopping the build
	Kulisse *PlanKulisse `json:"kulisse,omitempty"`
	// doorCells: cells in front of house doors that keep their floor (tueren.go)
	doorCells map[[2]int]bool
}

// PlanFigur: a person standing in the town. Char is the game's character
// number (ovl0 character table -> field model); talking shows Text.
type PlanFigur struct {
	// ID: stable name of the person (missions refer to it)
	ID   string  `json:"id,omitempty"`
	Char int     `json:"char"`
	X    float64 `json:"x"`
	Z    float64 `json:"z"`
	Dir  float64 `json:"dir"` // facing in degrees, 0 = north (−z), 90 = east
	Text string  `json:"text,omitempty"`
	// Design: id of an own character of the project (then Char is ignored)
	Design string `json:"design,omitempty"`
	// Laeuft: walks around near its place instead of standing
	Laeuft bool `json:"laeuft,omitempty"`
	// Weg: walks from point to point (starting at its place) and around
	// again, waiting Warte frames at each point (0: one second)
	Weg   [][2]float64 `json:"weg,omitempty"`
	Warte int          `json:"warte,omitempty"`
	// Varianten: other texts that replace Text while a story flag is set
	// (or clear); the first matching one is shown
	Varianten []FigVariante `json:"varianten,omitempty"`
	// Laden: the person runs one of the game's shops (0..35); Text is the
	// greeting before the shop opens
	Laden *int `json:"laden,omitempty"`
	// Waren: the person runs a shop of their own with these goods (item
	// numbers, up to 24; shops.go)
	Waren []int `json:"waren,omitempty"`
	// Pose: an animation of the model the person plays while standing (in
	// place of STAND, e.g. SIT_STAND, SLEEP, PRAY); Geste: one played when
	// talked to (in place of TALK, e.g. YES, CLAP, THANKS) (pose.go)
	Pose  string `json:"pose,omitempty"`
	Geste string `json:"geste,omitempty"`
	// Szene: a scene played when the person is talked to (szene.go)
	Szene []SzeneSchritt `json:"szene,omitempty"`
	// Funktion: an inn or a healer of the person's own (funktion.go)
	Funktion *FigFunktion `json:"funktion,omitempty"`
	// Tr: Text in the game's other languages (uebersetzung.go)
	Tr trMap `json:"tr,omitempty"`
	// Verschwindet: the person is gone while this story flag is set (the
	// people row's flag; a placed boss after its win, boss.go)
	Verschwindet int `json:"verschwindet,omitempty"`
}

// FigVariante is a text shown while Flag is set (Gesetzt) or clear.
type FigVariante struct {
	Flag    int    `json:"flag"`
	Gesetzt bool   `json:"gesetzt"`
	Text    string `json:"text"`
	// Danach: steps after the text (set flags, start a battle …)
	Danach []mOp `json:"danach,omitempty"`
	Tr     trMap `json:"tr,omitempty"` // Text in other languages
}

// PlanLine: a path or a wall drawn as a line through points; smoothed.
type PlanLine struct {
	Typ    string  `json:"typ"`   // "weg" | "mauer"
	Belag  string  `json:"belag"` // path: ground char (p, e, g, h, .)
	Breite float64 `json:"breite"`
	Hoehe  float64 `json:"hoehe,omitempty"` // wall height (0: 2.5)
	// Stil: a wall's masonry, one of a town of the game (mauerstil.go;
	// "": Harapa's sandstone)
	Stil   string       `json:"stil,omitempty"`
	Punkte [][2]float64 `json:"punkte"`
}

// smoothLine: Catmull-Rom through the points. Bends get a sample about
// every 8 degrees (at most every 0.5 units), straight stretches none. The
// editor uses the same rule, so what you draw is what you get.
func smoothLine(pts [][2]float64) [][2]float64 {
	if len(pts) < 2 {
		return pts
	}
	var out [][2]float64
	get := func(i int) [2]float64 {
		if i < 0 {
			i = 0
		}
		if i >= len(pts) {
			i = len(pts) - 1
		}
		return pts[i]
	}
	ang := func(a, b, c [2]float64) float64 {
		u, v := math.Atan2(b[1]-a[1], b[0]-a[0]), math.Atan2(c[1]-b[1], c[0]-b[0])
		if a == b || b == c {
			return 0
		}
		d := math.Abs(v - u)
		if d > math.Pi {
			d = 2*math.Pi - d
		}
		return d
	}
	for i := 0; i+1 < len(pts); i++ {
		p0, p1, p2, p3 := get(i-1), get(i), get(i+1), get(i+2)
		l := math.Hypot(p2[0]-p1[0], p2[1]-p1[1])
		bend := math.Max(ang(p0, p1, p2), ang(p1, p2, p3))
		n := int(math.Ceil(bend / (8 * math.Pi / 180)))
		n = max(1, min(n, int(math.Ceil(l/0.5))))
		for k := 0; k < n; k++ {
			t := float64(k) / float64(n)
			t2, t3 := t*t, t*t*t
			f := func(a, b, c, d float64) float64 {
				return 0.5 * (2*b + (-a+c)*t + (2*a-5*b+4*c-d)*t2 + (-a+3*b-3*c+d)*t3)
			}
			out = append(out, [2]float64{f(p0[0], p1[0], p2[0], p3[0]), f(p0[1], p1[1], p2[1], p3[1])})
		}
	}
	return append(out, pts[len(pts)-1])
}

// densify: extra samples so no piece is longer than step (paths follow
// the ground and leave out water exactly)
func densify(q [][2]float64, step float64) [][2]float64 {
	if len(q) < 2 {
		return q
	}
	out := [][2]float64{q[0]}
	for i := 0; i+1 < len(q); i++ {
		a, b := q[i], q[i+1]
		n := int(math.Ceil(math.Hypot(b[0]-a[0], b[1]-a[1]) / step))
		for k := 1; k <= n; k++ {
			t := float64(k) / float64(n)
			out = append(out, [2]float64{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t})
		}
	}
	return out
}

// lineSides: left and right offsets of a smoothed line, half width w.
func lineSides(q [][2]float64, w float64) (l, r [][2]float64) {
	for i := range q {
		a, b := q[max(0, i-1)], q[min(len(q)-1, i+1)]
		dx, dz := b[0]-a[0], b[1]-a[1]
		d := math.Hypot(dx, dz)
		if d < 1e-9 {
			dx, dz, d = 1, 0, 1
		}
		nx, nz := -dz/d, dx/d
		l = append(l, [2]float64{q[i][0] + nx*w, q[i][1] + nz*w})
		r = append(r, [2]float64{q[i][0] - nx*w, q[i][1] - nz*w})
	}
	return
}

type PlanObj struct {
	Typ  string  `json:"typ"`
	X    float64 `json:"x"`
	Z    float64 `json:"z"`
	Rot  float64 `json:"rot"`
	Wand string  `json:"wand,omitempty"` // "#rrggbb" or ""
	Dach string  `json:"dach,omitempty"`
	R    float64 `json:"r,omitempty"` // fountain radius
	// Hoehe: set this much above the ground (a sign on a wall, a jug on a
	// counter); AufDach: set on top of what is under it (the roof of a
	// house, a terrace, a counter), Hoehe above that (schild.go)
	Hoehe   float64 `json:"hoehe,omitempty"`
	AufDach bool    `json:"aufDach,omitempty"`
	// a chest (r:truhe): what is in it, and its story flag (given once by
	// the builder, so save games stay right)
	Inhalt  int `json:"inhalt,omitempty"` // item number
	Muenzen int `json:"muenzen,omitempty"`
	Merker  int `json:"merker,omitempty"`
	// a barrier (r:sperre_…): the switch flag that makes it go away
	Schalter int `json:"schalter,omitempty"`
	// a building's door: into a room built in the builder (typ "stadt":
	// the room's name and entrance) instead of the game's own interior
	Innen *PlanZiel `json:"innen,omitempty"`
	// a house of one's own (typ "eigenhaus"): size, floors, materials
	HausB     float64 `json:"hausB,omitempty"`
	HausT     float64 `json:"hausT,omitempty"`
	HausStock int     `json:"hausStock,omitempty"`
	HausWand  string  `json:"hausWand,omitempty"`
	HausDach  string  `json:"hausDach,omitempty"`
	// a Psynergy Vortex (r:wirbel): size, story flag, drain (wirbel.go)
	Wirbel *PlanWirbel `json:"wirbel,omitempty"`
}

type PlanMark struct {
	Typ string  `json:"typ"` // "eingang" | "ausgang"
	ID  int     `json:"id"`
	X   float64 `json:"x"`
	Z   float64 `json:"z"`
	Dir float64 `json:"dir"` // facing in degrees, 0 = north (−z), 90 = east
	W   float64 `json:"w,omitempty"`
	D   float64 `json:"d,omitempty"`
	// exit target: area and entrance (0: world map, area 3)
	Area   int       `json:"area,omitempty"`
	Ent    int       `json:"ent,omitempty"`
	Ziel   *PlanZiel `json:"ziel,omitempty"`
	Schiff bool      `json:"schiff,omitempty"`
}

// PlanZiel: where an exit (or a world-map place) leads.
type PlanZiel struct {
	Typ     string          `json:"typ"` // welt | stadt | gebiet | tuer (back out through the door that leads in)
	Ort     json.RawMessage `json:"ort,omitempty"`
	Stadt   string          `json:"stadt,omitempty"`
	Eingang int             `json:"eingang,omitempty"`
	Gebiet  int             `json:"gebiet,omitempty"`
}

// Projekt: the editor's save file.
type Projekt struct {
	Staedte []Plan      `json:"staedte"`
	Figuren []FigDesign `json:"figurDesigns,omitempty"` // own characters
	// Missionen: main and side missions (mission.go)
	Missionen []Mission `json:"missionen,omitempty"`
	// DDBewegungen: how people in Dark Dawn's own places move (ddplaces.go)
	DDBewegungen []DDBewegung `json:"ddBewegungen,omitempty"`
	// DDOrte: new people (and later objects) in Dark Dawn's own places
	DDOrte []DDOrt `json:"ddOrte,omitempty"`
	// NachEndeOffen: after the end of the game the places cut off by the
	// story's points of no return can be reached again (afterend.go)
	NachEndeOffen bool `json:"nachEndeOffen,omitempty"`
	// NachEndeTexte: changes to what people say after the end (map folder ->
	// character -> text; empty text: the game's own words), afterend.go
	NachEndeTexte map[string]map[string]string `json:"nachEndeTexte,omitempty"`
	// NachEndeTr: those texts (and Silver Dusk's own) in the game's other
	// languages (folder -> person -> language), uebersetzung.go
	NachEndeTr map[string]map[string]trField `json:"nachEndeTr,omitempty"`
	// TextSprache: the language the project's texts are written in (""
	// = "de"); the others are in the fields' "tr" (uebersetzung.go)
	TextSprache string `json:"textSprache,omitempty"`
	// ModSprachen: who the mod is for: "eigene" (only the written language:
	// no missing translations named) or "alle" (every game language, for
	// mods shared with others); "" = "alle" when the project already has
	// translations of its own texts, else "eigene" (uebersetzung.go)
	ModSprachen string `json:"modSprachen,omitempty"`
	// Story: the scenes of the story builder (story.go); StoryTest: the id
	// of the scene a test ROM plays as soon as a game is loaded (szenentest.go)
	Story []StorySzene `json:"story,omitempty"`
	// Gegenstaende: new items of the story (gegenstand.go)
	Gegenstaende []Gegenstand `json:"gegenstaende,omitempty"`
	StoryTest    string       `json:"storyTest,omitempty"`
	// Bosse: bosses placed in the world (boss.go)
	Bosse []Boss `json:"bosse,omitempty"`
	// storyDesignChars: the character numbers of own characters that come
	// into places only for a story scene (buildDesigns)
	storyDesignChars []map[string]int
	// OhneProjektInRom: do not put the project into the built ROM (sdmark.go)
	OhneProjektInRom bool `json:"ohneProjektInRom,omitempty"`
	Welt             struct {
		Orte     map[string]*WeltOrt `json:"orte"`
		Neu      []*WeltOrt          `json:"neu"`
		Bruecken []WeltBruecke       `json:"bruecken,omitempty"`
		// new tiles of the grid and the ways to them (wmgen.go, sealinks.go)
		Kacheln      []WeltKachel      `json:"kacheln,omitempty"`
		Uebergaenge  []WeltUebergang   `json:"uebergaenge,omitempty"`
		Landestellen []WeltLandestelle `json:"landestellen,omitempty"`
	} `json:"welt"`
}

type WeltOrt struct {
	Label  string    `json:"label,omitempty"`
	X      *float64  `json:"x,omitempty"`
	Z      *float64  `json:"z,omitempty"`
	Rot    float64   `json:"rot,omitempty"`
	Modell string    `json:"modell,omitempty"`
	Ziel   *PlanZiel `json:"ziel,omitempty"`
	Hafen  bool      `json:"hafen,omitempty"`
	// Geloescht: a deleted place keeps its number (saved games remember
	// world map places by number); it is built as an invisible stand-in
	Geloescht bool `json:"geloescht,omitempty"`
}

// town slots: area, overlay, map number, map folder
type townSlot struct {
	Area, Ovl, Map int
	Folder         string
}

// Town slots: unused test areas of Dark Dawn with their own area overlay
// (-1: the area shares one, the build adds a new overlay), each given an
// unused test map (folder files are rewritten by the build).
var townSlots = []townSlot{
	{463, 308, 412, "sato_test"},
	{462, 307, 368, "move_test"},
	{461, 305, 394, "lift_test"},
	{449, 303, 84, "ray01_test"},
	{448, 306, 158, "chara_test"},
	{450, -1, 101, "chilled_test"},
	{451, -1, 108, "catch_test"},
	{452, -1, 180, "checker_test"},
	{453, -1, 196, "spiral_test"},
	{454, -1, 264, "press_test"},
	{455, -1, 383, "goma_day_1"},
	{456, -1, 349, "horie001"},
}

// firstNewPlace: instance index of the first new world map place (baseWorld
// adds 80–83 before them).
const firstNewPlace = 84

// slotOf gives every town its map slot (index into townSlots, -1 when none
// is left): the slot stored in the project, else the lowest free one.
func (pr *Projekt) slotOf() []int {
	out := make([]int, len(pr.Staedte))
	used := map[int]bool{}
	for i, c := range pr.Staedte {
		out[i] = -1
		if s := c.Platz - 1; s >= 0 && s < len(townSlots) && !used[s] {
			out[i], used[s] = s, true
		}
	}
	for i := range pr.Staedte {
		if out[i] >= 0 {
			continue
		}
		for s := range townSlots {
			if !used[s] {
				out[i], used[s] = s, true
				break
			}
		}
	}
	return out
}

// resolve fills area/entrance of every exit and returns the world changes.
func (pr *Projekt) resolve() error {
	areaOf := map[string]int{}
	slots := pr.slotOf()
	for i := range pr.Staedte {
		if slots[i] < 0 {
			fmt.Printf("HINWEIS Stadt %q wird noch nicht gebaut: es gibt erst %d freien Kartenplatz\n", pr.Staedte[i].Name, len(townSlots))
			continue
		}
		areaOf[pr.Staedte[i].Name] = townSlots[slots[i]].Area
	}
	worldOf := func(city string) int {
		for k, o := range pr.Welt.Orte {
			if o.Ziel != nil && o.Ziel.Typ == "stadt" && o.Ziel.Stadt == city {
				if v, err := strconv.Atoi(k); err == nil {
					return v
				}
			}
		}
		for k, o := range pr.Welt.Neu {
			if !o.Geloescht && o.Ziel != nil && o.Ziel.Typ == "stadt" && o.Ziel.Stadt == city {
				return firstNewPlace + k
			}
		}
		return -1
	}
	for ci := range pr.Staedte {
		if slots[ci] < 0 {
			continue
		}
		c := &pr.Staedte[ci]
		for mi := range c.Marken {
			m := &c.Marken[mi]
			if m.Typ != "ausgang" || m.Ziel == nil {
				continue
			}
			switch m.Ziel.Typ {
			case "welt":
				idx := -1
				if len(m.Ziel.Ort) > 0 {
					var key string
					if json.Unmarshal(m.Ziel.Ort, &key) == nil && strings.HasPrefix(key, "neu") {
						if k, err := strconv.Atoi(key[3:]); err == nil && k < len(pr.Welt.Neu) {
							idx = firstNewPlace + k
						}
					} else {
						json.Unmarshal(m.Ziel.Ort, &idx)
					}
				}
				if idx < 0 {
					idx = worldOf(c.Name)
				}
				if idx < 0 && c.Kulisse != nil {
					kulisseExit(c, m, areaOf[c.Name], "kein Ort auf der Weltkarte")
					continue
				}
				if idx < 0 {
					return fmt.Errorf("Stadt %q, Ausgang %d: kein Ort auf der Weltkarte führt in diese Stadt", c.Name, m.ID)
				}
				m.Area, m.Ent = 3, idx+40
			case "stadt":
				a, ok := areaOf[m.Ziel.Stadt]
				if !ok && c.Kulisse != nil {
					kulisseExit(c, m, areaOf[c.Name], fmt.Sprintf("Stadt %q ist nicht im Paket", m.Ziel.Stadt))
					continue
				}
				if !ok {
					return fmt.Errorf("Ausgang %d: Stadt %q gibt es nicht", m.ID, m.Ziel.Stadt)
				}
				m.Area, m.Ent = a, m.Ziel.Eingang
			case "gebiet":
				m.Area, m.Ent = m.Ziel.Gebiet, m.Ziel.Eingang
			case "tuer":
				a, ent, ok := pr.doorInto(c.Name, areaOf)
				if !ok && c.Kulisse != nil {
					kulisseExit(c, m, areaOf[c.Name], "keine Tür führt in diesen Raum")
					continue
				}
				if !ok {
					return fmt.Errorf("Raum %q, Ausgang %d: keine Tür eines Hauses führt in diesen Raum", c.Name, m.ID)
				}
				m.Area, m.Ent = a, ent
			}
		}
		for oi := range c.Objekte {
			o := &c.Objekte[oi]
			if o.Innen == nil || o.Innen.Typ != "stadt" {
				continue
			}
			a, ok := areaOf[o.Innen.Stadt]
			if !ok && c.Kulisse != nil {
				fmt.Printf("HINWEIS Kulisse %q: der Raum %q ist nicht im Paket – die Tür führt im Test zurück in die Stadt\n", c.Name, o.Innen.Stadt)
				a = areaOf[c.Name]
				ok = true
			}
			if !ok {
				return fmt.Errorf("Stadt %q: der Raum %q für ein Haus fehlt", c.Name, o.Innen.Stadt)
			}
			o.Innen.Gebiet = a
		}
	}
	for _, o := range append(append([]*WeltOrt(nil), pr.Welt.Neu...), mapValues(pr.Welt.Orte)...) {
		if o.Ziel != nil && o.Ziel.Typ == "stadt" {
			a, ok := areaOf[o.Ziel.Stadt]
			if !ok {
				return fmt.Errorf("Weltkarte: Stadt %q gibt es nicht", o.Ziel.Stadt)
			}
			o.Ziel.Gebiet = a
		}
	}
	return nil
}

// PlanKulisse: where a stage set comes from (the project that made the town).
type PlanKulisse struct {
	Von string `json:"von,omitempty"`
}

// kulisseExit: an exit of a stage set whose goal the project does not have
// leads to the town's own first entrance (a placeholder for the test build).
func kulisseExit(c *Plan, m *PlanMark, area int, why string) {
	ent := 0
	for _, k := range c.Marken {
		if k.Typ == "eingang" {
			ent = k.ID
			break
		}
	}
	m.Area, m.Ent = area, ent
	fmt.Printf("HINWEIS Kulisse %q, Ausgang %d: %s – führt im Test zurück in die Stadt\n", c.Name, m.ID, why)
}

// ground types
const (
	gSand   = '.'
	gBoden  = 'g'
	gPflast = 'p'
	gErde   = 'e'
	gMauer  = 'm'
	gKanal  = 'k'
	gMeer   = 's'
	gSteg   = 'h'
)

const levelStep = 1.25

func LoadPlan(path string) (*Plan, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var p Plan
	if err := json.Unmarshal(b, &p); err != nil {
		return nil, err
	}
	if p.W <= 0 || p.H <= 0 || len(p.Boden) != p.H || len(p.Hoehe) != p.H {
		return nil, errors.New("plan: grid size does not match")
	}
	for _, o := range p.Objekte {
		if _, ok := kB[o.Typ]; !ok && o.Typ != "brunnen" && o.Typ != "eigenhaus" && !(strings.HasPrefix(o.Typ, "r:") && (raetselOK(o.Typ[2:]) || o.Typ == "r:truhe" || o.Typ == "r:schalter" || sperreModels[o.Typ] != "")) {
			return nil, fmt.Errorf("plan: unknown object %q", o.Typ)
		}
	}
	return &p, nil
}

func (p *Plan) cell(x, z float64) (byte, byte) {
	i, j := int(math.Floor(x))-p.X0, int(math.Floor(z))-p.Z0
	if i < 0 || j < 0 || i >= p.W || j >= p.H {
		return gSand, '4'
	}
	return p.Boden[j][i], p.Hoehe[j][i]
}

func levelOf(h byte) float64 {
	if h >= '0' && h <= '8' {
		return float64(int(h)-'4') * levelStep
	}
	return 0
}

// planHeights: one height per cell; ramps are relaxed between their
// non-ramp neighbours (a smooth slope).
func (p *Plan) heights() [][]float64 {
	hs := make([][]float64, p.H)
	ramp := make([][]bool, p.H)
	for j := range hs {
		hs[j] = make([]float64, p.W)
		ramp[j] = make([]bool, p.W)
		for i := 0; i < p.W; i++ {
			g, h := p.Boden[j][i], p.Hoehe[j][i]
			base := levelOf(h)
			ramp[j][i] = h == 'r'
			switch g {
			case gMeer:
				hs[j][i] = -6.25
				ramp[j][i] = false
			case gMauer:
				hs[j][i] = base + 2.5
			case gKanal:
				// shallow: a canal, not a row of pits between the bridges
				hs[j][i] = base - 0.3
			default:
				hs[j][i] = base
			}
		}
	}
	for it := 0; it < 400; it++ {
		for j := 0; j < p.H; j++ {
			for i := 0; i < p.W; i++ {
				if !ramp[j][i] {
					continue
				}
				s, n := 0.0, 0
				for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					ii, jj := i+d[0], j+d[1]
					if ii < 0 || jj < 0 || ii >= p.W || jj >= p.H {
						continue
					}
					s += hs[jj][ii]
					n++
				}
				if n > 0 {
					hs[j][i] = s / float64(n)
				}
			}
		}
	}
	return hs
}

type planTerr struct {
	p     *Plan
	hs    [][]float64
	fs    []PlanObj // fountains
	walls [][][2]float64
	wallW []float64
}

// blocked: under a wall drawn as a line or a building (no floor there, so
// the floor's border is the wall the game checks).
func (t *planTerr) blocked(x, z float64) bool {
	if t.p.doorCells[[2]int{int(math.Round(x)), int(math.Round(z))}] {
		return false
	}
	for k, q := range t.walls {
		hw := t.wallW[k] / 2
		for i := 0; i+1 < len(q); i++ {
			if distSeg(x, z, q[i][0], q[i][1], q[i+1][0], q[i+1][1]) < hw+0.72 {
				return true
			}
		}
		for _, e := range [][2]float64{q[0], q[len(q)-1]} {
			if math.Abs(x-e[0]) < t.wallW[k]*0.75+0.35 && math.Abs(z-e[1]) < t.wallW[k]*0.75+0.35 {
				return true
			}
		}
	}
	for _, o := range t.p.Objekte {
		if o.Typ == "eigenhaus" {
			if hausBlocked(o, x, z) {
				return true
			}
			continue
		}
		// catalogue pieces cut the floor along their own outline
		// (propcol.go), not by cells
	}
	return false
}

func (t *planTerr) idx(x, z float64) (int, int, bool) {
	i, j := int(math.Floor(x))-t.p.X0, int(math.Floor(z))-t.p.Z0
	return i, j, i >= 0 && j >= 0 && i < t.p.W && j < t.p.H
}

func (t *planTerr) hcell(x, z float64) float64 {
	i, j, ok := t.idx(x, z)
	if !ok {
		// outside the plan: continue the edge cell
		i = int(math.Max(0, math.Min(float64(t.p.W-1), float64(i))))
		j = int(math.Max(0, math.Min(float64(t.p.H-1), float64(j))))
	}
	return t.hs[j][i]
}

func (t *planTerr) fountain(x, z float64) (PlanObj, float64, bool) {
	if os.Getenv("OLDFOUNTAIN") == "" {
		return PlanObj{}, 0, false // fountains are Ayuthay's basin (objProps), not ground
	}
	for _, f := range t.fs {
		if d := math.Hypot(x-f.X, z-f.Z); d < f.R+1.5 {
			return f, d, true
		}
	}
	return PlanObj{}, 0, false
}

func (t *planTerr) height(x, z float64) float64 {
	h := t.hcell(x, z)
	if f, d, ok := t.fountain(x, z); ok {
		g := t.hcell(f.X, f.Z)
		switch {
		case d < f.R-0.8:
			return g + 0.5
		case d < f.R:
			return g + 0.75
		}
	}
	return h
}

func (t *planTerr) ground(x, z float64) byte {
	g, _ := t.p.cell(x, z)
	return g
}

func (t *planTerr) isRamp(x, z float64) bool {
	_, h := t.p.cell(x, z)
	return h == 'r'
}

// warp: vertices sit at cell centres; at a step both sides move to the
// cell border so the step becomes a vertical wall. Fountains are round.
func (t *planTerr) warp(x, z float64, p Vec) Vec {
	if f, d, ok := t.fountain(x, z); ok && d > 1e-6 {
		to := -1.0
		switch {
		case d >= f.R && d < f.R+1:
			to = f.R + 0.05
		case d >= f.R-0.8 && d < f.R-0.4:
			to = f.R - 0.78
		case d >= f.R-0.4 && d < f.R:
			to = f.R
		case d >= f.R-1.8 && d < f.R-0.8:
			to = f.R - 0.83
		}
		if to > 0 {
			k := to / d
			return Vec{f.X + (x-f.X)*k, p.Y, f.Z + (z-f.Z)*k}
		}
		return p
	}
	if t.isRamp(x, z) {
		return p
	}
	h := t.hcell(x, z)
	dx, dz := 0.0, 0.0
	for _, d := range [][2]float64{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if t.isRamp(x+d[0], z+d[1]) {
			continue
		}
		if math.Abs(t.hcell(x+d[0], z+d[1])-h) > 0.3 {
			dx += d[0]
			dz += d[1]
		}
	}
	p.X += dx * 0.47
	p.Z += dz * 0.47
	return p
}

func parseHex(s string) ([3]float64, bool) {
	s = strings.TrimPrefix(s, "#")
	if len(s) != 6 {
		return [3]float64{}, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return [3]float64{}, false
	}
	return [3]float64{float64(v>>16&255) / 255, float64(v>>8&255) / 255, float64(v&255) / 255}, true
}

func planSpec(r *ROM, p *Plan) (terrSpec, *planTerr) {
	t := &planTerr{p: p, hs: p.heights()}
	for _, ln := range p.Linien {
		if ln.Typ == "mauer" && len(ln.Punkte) >= 2 {
			w := ln.Breite
			if w <= 0 {
				w = 1
			}
			t.walls = append(t.walls, smoothLine(ln.Punkte))
			t.wallW = append(t.wallW, w)
		}
	}
	for _, o := range p.Objekte {
		if o.Typ == "brunnen" {
			if o.R < 1.5 {
				o.R = 3.4
			}
			t.fs = append(t.fs, o)
		}
	}
	const (
		tSand = iota
		tGround
		tPave
		tWall
		tSea
		tBank
		tWater
		tQuay
		tEarth
		tPlank
		tLWall
		tLTop
		tCurb
	)
	attr := uint32(0)
	if c, err := r.LoadCol("hrpr_town_1a"); err == nil {
		cnt := map[uint32]int{}
		for _, tr := range c.Tris {
			if tr.N.Y > 0.9 {
				cnt[tr.Attr]++
			}
		}
		for a, v := range cnt {
			if v > cnt[attr] {
				attr = a
			}
		}
	}
	waterAt := func(x, z, y float64) bool {
		if f, d, ok := t.fountain(x, z); ok && d < f.R-0.75 && y > t.hcell(f.X, f.Z)+0.3 {
			return true
		}
		return t.ground(x, z) == gKanal && y < t.hcell(x, z)+0.1
	}
	near := func(x, z float64, g byte) bool {
		for _, d := range [][2]float64{{0, 0}, {0.6, 0}, {-0.6, 0}, {0, 0.6}, {0, -0.6}} {
			if t.ground(x+d[0], z+d[1]) == g {
				return true
			}
		}
		return false
	}
	x0, z0 := float64(p.X0)+0.5, float64(p.Z0)+0.5
	spec := terrSpec{
		X0: x0, Z0: z0, X1: x0 + float64(p.W-1), Z1: z0 + float64(p.H-1), Step: 1,
		H:     t.height,
		Warp:  t.warp,
		Block: t.blocked,
		Attr:  attr,
		Light: Vec{-0.45, 0.9, 0.55},
		Texs: []terrTex{
			{"hrpr_town_1a", 5122}, // sand
			{"hrpr_town_1a", 255},  // town ground
			{"hrpr_town_1a", 255},  // paving: Harapa's roads (as its town ground)
			{"hrpr_town_1a", 5735}, // wall face
			{"urgo_town", 114},     // sea
			{"hrpr_town_1a", 6126}, // bank
			{"urgo_town", 114},     // water (tinted)
			{"urgo_town", 2481},    // quay wall
			{"hrpr_town_1a", 4116}, // earth
			{"urgo_town", 2990},    // planks
			{"hrpr_town_1a", 3829}, // sandstone wall with battlements (walls drawn as lines)
			{"hrpr_town_1a", 4772}, // its top: cream stones
			{"hrpr_town_1a", 216},  // curb of the paths: Harapa's row of orange stones
		},
		Tex: func(c, n Vec) int {
			x, z := c.X, c.Z
			g := t.ground(x, z)
			switch {
			case c.Y < -5.5:
				return tSea
			case n.Y > 0.7 && waterAt(x, z, c.Y):
				return tWater
			case n.Y < 0.7 && (near(x, z, gMeer) || near(x, z, gKanal)):
				return tQuay
			case n.Y < 0.7 && near(x, z, gMauer):
				return tWall
			case n.Y < 0.7:
				if _, _, ok := t.fountain(x, z); ok {
					return tPave
				}
				return tBank
			}
			if f, d, ok := t.fountain(x, z); ok && d < f.R+0.1 {
				return tPave
			}
			switch g {
			case gPflast, gMauer:
				return tPave
			case gBoden:
				return tGround
			case gErde:
				return tEarth
			case gSteg:
				return tPlank
			}
			return tSand
		},
		Walk: func(c, n Vec) bool {
			if waterAt(c.X, c.Z, c.Y) {
				return false
			}
			if f, d, ok := t.fountain(c.X, c.Z); ok && d < f.R+0.05 && c.Y > t.hcell(f.X, f.Z)+0.3 {
				return false
			}
			switch t.ground(c.X, c.Z) {
			case gMauer, gMeer, gKanal:
				return false
			}
			return n.Y > 0.8
		},
		Tint: func(q Vec, sh float64) [3]float64 {
			if q.Y < -5 {
				return [3]float64{sh * 0.42, sh * 0.5, sh * 0.85}
			}
			if waterAt(q.X, q.Z, q.Y) {
				return [3]float64{sh * 0.55, sh * 0.95, sh * 1.0}
			}
			return [3]float64{sh, sh, sh}
		},
	}
	// Ground by cells: a triangle between cells of different ground takes
	// the lowest of them; the cells of a higher ground at such a border get
	// a flat overlay exactly on the cell (straight borders, no zigzag)
	prio := map[int]int{tSand: 0, tGround: 1, tEarth: 2, tPlank: 3, tPave: 4}
	cellTexOf := func(g byte) (int, bool) {
		switch g {
		case gPflast:
			return tPave, true
		case gBoden:
			return tGround, true
		case gErde:
			return tEarth, true
		case gSteg:
			return tPlank, true
		case gSand:
			return tSand, true
		}
		return 0, false
	}
	spec.TexAt = func(g [3]Vec, c, n Vec) int {
		k := spec.Tex(c, n)
		if _, ok := prio[k]; !ok || n.Y < 0.7 {
			return k
		}
		best := -1
		ramp := false
		for _, v := range g {
			if t.isRamp(v.X, v.Z) {
				ramp = true
			}
		}
		for _, v := range g {
			if _, _, ok := t.fountain(v.X, v.Z); ok {
				return k
			}
			vt, ok := cellTexOf(t.ground(v.X, v.Z))
			if !ok {
				return k
			}
			// flat: the lowest ground (the higher one is laid on as an
			// overlay); slopes get no overlay: the highest one (a path
			// keeps going up a ramp)
			if best < 0 || (!ramp && prio[vt] < prio[best]) || (ramp && prio[vt] > prio[best]) {
				best = vt
			}
		}
		if best < 0 {
			return k
		}
		return best
	}
	// paths get a curb as Harapa's roads (in towns; caves and ruins keep
	// their floors plain)
	curb := map[int]int{}
	if p.Art == "" || p.Art == "stadt" {
		curb[tPave] = tCurb
	}
	spec.Extra = append(spec.Extra, t.roundGround(cellTexOf, prio, curb)...)
	ground := map[string]int{"p": tPave, "e": tEarth, "g": tGround, "h": tPlank, ".": tSand}
	// paths and squares leave out water, walls and fountains under them
	wet := func(v [3]Vec) bool {
		c := centroid(v)
		switch t.ground(c.X, c.Z) {
		case gKanal, gMeer, gMauer:
			return true
		}
		if f, d, ok := t.fountain(c.X, c.Z); ok && d < f.R+0.05 {
			return true
		}
		return false
	}
	nExtra := len(spec.Extra)
	for _, ln := range p.Linien {
		q := smoothLine(ln.Punkte)
		if len(q) < 2 && !(ln.Typ == "platz" && len(q) == 1) {
			continue
		}
		w := ln.Breite
		switch ln.Typ {
		case "platz":
			r := ln.Breite / 2
			if r <= 0 {
				r = 4
			}
			tex, ok := ground[ln.Belag]
			if !ok {
				tex = tPave
			}
			c := ln.Punkte[0]
			y := func(c [2]float64) float64 { return t.height(c[0], c[1]) + 0.05 }
			// rings around the centre; a fountain in the middle stays free
			r0 := 0.0
			for _, f := range t.fs {
				if math.Hypot(f.X-c[0], f.Z-c[1]) < 0.6 {
					r0 = f.R * 0.9 // inside the octagon's sides (its corners are at R)
				}
			}
			// a paved square gets a curb round it, open where a path comes in
			cb, hasCurb := curb[tex]
			hasCurb = hasCurb && r-r0 > 2*roundCurb
			rc := r
			if hasCurb {
				rc = r - roundCurb
			}
			nr := int(math.Max(1, math.Ceil((rc-r0)/2.5)))
			seg := 48
			pt := func(rr, a float64) Vec {
				q := [2]float64{c[0] + math.Cos(a)*rr, c[1] + math.Sin(a)*rr}
				return Vec{q[0], y(q), q[1]}
			}
			for k := 0; k < seg; k++ {
				a1, a2 := 2*math.Pi*float64(k)/float64(seg), 2*math.Pi*float64(k+1)/float64(seg)
				for ri := 0; ri < nr; ri++ {
					ra, rb := r0+(rc-r0)*float64(ri)/float64(nr), r0+(rc-r0)*float64(ri+1)/float64(nr)
					if ra < 1e-6 {
						spec.Extra = append(spec.Extra, extraTri{V: [3]Vec{pt(0, 0), pt(rb, a1), pt(rb, a2)}, Tex: tex, Up: true})
						continue
					}
					A, B, C, D := pt(ra, a1), pt(rb, a1), pt(rb, a2), pt(ra, a2)
					spec.Extra = append(spec.Extra, extraTri{V: [3]Vec{A, B, C}, Tex: tex, Up: true}, extraTri{V: [3]Vec{A, C, D}, Tex: tex, Up: true})
				}
				if hasCurb {
					am := (a1 + a2) / 2
					o := pt(r+0.35, am)
					s1, s2 := a1*(r-roundCurb/2)*curbTexel/roundCurb, a2*(r-roundCurb/2)*curbTexel/roundCurb
					spec.Extra = append(spec.Extra, curbQuad(pt(r, a1), pt(r, a2), pt(rc, a2), pt(rc, a1), s1, s2, tex, cb, t.ground(o.X, o.Z) == gPflast)...)
				}
			}
		case "weg":
			if w <= 0 {
				w = 2
			}
			q = densify(q, 1)
			tex, ok := ground[ln.Belag]
			if !ok {
				tex = tPave
			}
			// a paved path gets a curb on both sides (open where it meets
			// paving of the ground)
			cb, hasCurb := curb[tex]
			hasCurb = hasCurb && w > 4*roundCurb
			wc := w
			if hasCurb {
				wc = w - 2*roundCurb
			}
			l, r := lineSides(q, wc/2)
			lo, ro := lineSides(q, w/2)
			y := func(c [2]float64) float64 { return t.height(c[0], c[1]) + 0.06 }
			v := func(c [2]float64) Vec { return Vec{c[0], y(c), c[1]} }
			sc := curbTexel / roundCurb
			along := 0.0
			for i := 0; i+1 < len(q); i++ {
				a, b, c, d := l[i], r[i], r[i+1], l[i+1]
				A, B, C, D := v(a), v(b), v(c), v(d)
				spec.Extra = append(spec.Extra, extraTri{V: [3]Vec{A, B, C}, Tex: tex, Up: true}, extraTri{V: [3]Vec{A, C, D}, Tex: tex, Up: true})
				n := along + math.Hypot(q[i+1][0]-q[i][0], q[i+1][1]-q[i][1])
				if hasCurb {
					for _, sd := range [][4][2]float64{{lo[i], lo[i+1], l[i+1], l[i]}, {ro[i], ro[i+1], r[i+1], r[i]}} {
						m := [2]float64{(sd[0][0]+sd[1][0])/2*1.8 - (sd[2][0]+sd[3][0])/2*0.8, (sd[0][1]+sd[1][1])/2*1.8 - (sd[2][1]+sd[3][1])/2*0.8}
						spec.Extra = append(spec.Extra, curbQuad(v(sd[0]), v(sd[1]), v(sd[2]), v(sd[3]), along*sc, n*sc, tex, cb, t.ground(m[0], m[1]) == gPflast)...)
					}
				}
				along = n
			}
			// round ends
			for _, e := range [][2]int{{0, 1}, {len(q) - 1, len(q) - 2}} {
				c, o := q[e[0]], q[e[1]]
				dx, dz := c[0]-o[0], c[1]-o[1]
				a0 := math.Atan2(dz, dx) - math.Pi/2
				C := Vec{c[0], y(c), c[1]}
				at := func(a, rr float64) Vec {
					return v([2]float64{c[0] + math.Cos(a)*rr, c[1] + math.Sin(a)*rr})
				}
				for k := 0; k < 6; k++ {
					a1, a2 := a0+math.Pi*float64(k)/6, a0+math.Pi*float64(k+1)/6
					spec.Extra = append(spec.Extra, extraTri{V: [3]Vec{C, at(a1, wc/2), at(a2, wc/2)}, Tex: tex, Up: true})
					if hasCurb {
						rm := (w - roundCurb) / 2
						spec.Extra = append(spec.Extra, curbQuad(at(a1, w/2), at(a2, w/2), at(a2, wc/2), at(a1, wc/2), a1*rm*sc, a2*rm*sc, tex, cb, false)...)
					}
				}
			}
		case "mauer":
			if w <= 0 {
				w = 1
			}
			tLWall, tLTop := tLWall, tLTop
			if st, ok := wallStyleByID(ln.Stil); ok {
				tLWall, tLTop = styleTex(&spec, st)
			}
			q = densify(q, 3)
			h := ln.Hoehe
			if h <= 0 {
				h = 2.5
			}
			l, r := lineSides(q, w/2)
			base := func(c [2]float64) float64 { return t.height(c[0], c[1]) }
			top := make([]float64, len(q))
			for i := range q {
				top[i] = math.Max(base(l[i]), base(r[i])) + h
			}
			quad := func(A, B, C, D Vec, tex int, ao float64) {
				spec.Extra = append(spec.Extra, extraTri{V: [3]Vec{A, B, C}, Tex: tex, AO: ao}, extraTri{V: [3]Vec{A, C, D}, Tex: tex, AO: ao})
			}
			// a side faces outward (away from the wall's middle, out): seen
			// from inside, it would be dropped, and the wall look hollow
			side := func(A, B, C, D Vec, out Vec, tex int, ao float64) {
				n := triNormal([3]Vec{A, B, C})
				if n.X*out.X+n.Y*out.Y+n.Z*out.Z < 0 {
					A, B, C, D = B, A, D, C
				}
				quad(A, B, C, D, tex, ao)
			}
			for i := 0; i+1 < len(q); i++ {
				for _, edge := range [][][2]float64{l, r} {
					a, b := edge[i], edge[i+1]
					A, B := Vec{a[0], base(a) - 0.3, a[1]}, Vec{b[0], base(b) - 0.3, b[1]}
					C, D := Vec{b[0], top[i+1], b[1]}, Vec{a[0], top[i], a[1]}
					// out: from the middle line to this side
					mid := [2]float64{(q[i][0] + q[i+1][0]) / 2, (q[i][1] + q[i+1][1]) / 2}
					out := Vec{(a[0]+b[0])/2 - mid[0], 0, (a[1]+b[1])/2 - mid[1]}
					side(A, B, C, D, out, tLWall, 0.95)
				}
				quad(Vec{l[i][0], top[i], l[i][1]}, Vec{l[i+1][0], top[i+1], l[i+1][1]}, Vec{r[i+1][0], top[i+1], r[i+1][1]}, Vec{r[i][0], top[i], r[i][1]}, tLTop, 1.05)
			}
			// pillars at both ends (a wall never just stops)
			for _, i := range []int{0, len(q) - 1} {
				c := q[i]
				hw := w * 0.75
				y0, y1 := base(c)-0.3, top[i]+0.4
				cs := [][2]float64{{c[0] - hw, c[1] - hw}, {c[0] + hw, c[1] - hw}, {c[0] + hw, c[1] + hw}, {c[0] - hw, c[1] + hw}}
				for k := 0; k < 4; k++ {
					a, b := cs[k], cs[(k+1)%4]
					out := Vec{(a[0]+b[0])/2 - c[0], 0, (a[1]+b[1])/2 - c[1]}
					side(Vec{a[0], y0, a[1]}, Vec{b[0], y0, b[1]}, Vec{b[0], y1, b[1]}, Vec{a[0], y1, a[1]}, out, tLWall, 0.95)
				}
				quad(Vec{cs[0][0], y1, cs[0][1]}, Vec{cs[3][0], y1, cs[3][1]}, Vec{cs[2][0], y1, cs[2][1]}, Vec{cs[1][0], y1, cs[1][1]}, tLTop, 1.05)
			}
		}
	}
	// drop path triangles over water
	keep := spec.Extra[:nExtra]
	for _, e := range spec.Extra[nExtra:] {
		if e.Tex != tLWall && e.Tex != tLTop && (e.Tex <= tLTop || e.Tex == tCurb) && wet(e.V) {
			continue
		}
		keep = append(keep, e)
	}
	spec.Extra = keep
	return spec, t
}

// lineWalls: collision for the walls drawn as lines (both sides and the
// end pillars).
func (t *planTerr) lineWalls(c *ColFile) {
	for _, ln := range t.p.Linien {
		if ln.Typ != "mauer" {
			continue
		}
		q := smoothLine(ln.Punkte)
		if len(q) < 2 {
			continue
		}
		w := ln.Breite
		if w <= 0 {
			w = 1
		}
		l, r := lineSides(q, w/2)
		at := func(p [2]float64) Vec { return Vec{p[0], t.height(p[0], p[1]), p[1]} }
		for i := 0; i+1 < len(q); i++ {
			c.AddEdgeWall(at(l[i]), at(l[i+1]))
			c.AddEdgeWall(at(r[i]), at(r[i+1]))
		}
		for _, i := range []int{0, len(q) - 1} {
			hw := w * 0.75
			p := q[i]
			cs := [][2]float64{{p[0] - hw, p[1] - hw}, {p[0] + hw, p[1] - hw}, {p[0] + hw, p[1] + hw}, {p[0] - hw, p[1] + hw}}
			for k := 0; k < 4; k++ {
				c.AddEdgeWall(at(cs[k]), at(cs[(k+1)%4]))
			}
		}
	}
}

// texture roles for recolouring
var kWallTex = map[string]bool{"hrp_wall01": true, "hrp_wall02": true, "hrp_wall06": true,
	"hrp_wall_komado": true, "hrp_pillar01": true, "hrp_pillar02": true, "hrp_arch01": true,
	"hrp_ph_gate01": true}
var kRoofTex = map[string]bool{"hrp_dansa01": true, "hrp_jimen05": true, "hrp_tile01": true,
	"hrp_tile02": true, "hrp_tento01": true, "hrp_uranai_tento": true}

func (t *planTerr) planProps() []propSpec { return objProps(t.p.Objekte, t.hcell) }

// objProps: catalogue objects as pieces to paste into a map; hcell gives
// the ground height at a point.
func objProps(objs []PlanObj, hcell func(x, z float64) float64) []propSpec {
	var ps []propSpec
	for _, o := range objs {
		if o.Typ == "brunnen" {
			if os.Getenv("OLDFOUNTAIN") != "" {
				continue
			}
			// Ayuthay's octagonal basin, scaled to the fountain's radius
			r := o.R
			if r < 1.5 {
				r = 3.4
			}
			sc := r / fountainR
			ps = append(ps, propSpec{
				Src: "ayty_center_a", Sel: pieceSel{-1.4, 2.6, 2.4, 6.2},
				Texs:   []string{"ayty_hunsui01", "ayty_wall05"}, // its water: fountainobj.go
				Anchor: Vec{fountainX, fountainY, fountainZ}, At: Vec{o.X, hcell(o.X, o.Z), o.Z},
				Scale: sc, Hull: true, HullKind: hullRound,
			})
			continue
		}
		b, ok := kB[o.Typ]
		if !ok { // houses of one's own are terrain (eigenhaus.go)
			continue
		}
		cx, cz := (b.x0+b.x1)/2, (b.z0+b.z1)/2
		if b.ax != 0 || b.az != 0 {
			cx, cz = b.ax, b.az
		}
		y := hcell(o.X, o.Z)
		if b.src == "urgo_town" && y < -3 {
			y = 0 // piers and boats: at the quay level over the water
		}
		y += o.Hoehe
		ps2 := propSpec{
			Src: b.src, Sel: pieceSel{b.x0, b.z0, b.x1, b.z1},
			Anchor: Vec{cx, b.gy, cz}, At: Vec{o.X, y, o.Z}, RotDeg: o.Rot,
			MinY: b.gy - 0.4, UseMin: b.src != "urgo_town", Skip: append(append(append([]string(nil), kGroundTex...), b.ground...), strings.Fields(os.Getenv("KSKIP"))...), Texs: b.texs,
			FlatGround: b.flatGround, GroundY: b.gy, DropProps: !keepsProps(o.Typ),
			Hull: b.block > 0 && !o.raised(), Loose: isHouse(o.Typ), HullKind: hullKindOf(o.Typ, b),
			KeepSigns: isSchild(o.Typ), OnTop: o.AufDach, Lift: o.Hoehe,
		}
		for _, d := range kDoors[o.Typ] {
			ps2.Doors = append(ps2.Doors, [4]float64{d.EX, d.EZ, d.PX, d.PZ})
		}
		if b.src == "hrpr_town_1a" {
			ps2.RoofY = b.gy + 2
		}
		ps2.Close = b.close
		if !b.turn {
			// cut out of a town made for a camera from the south: only the
			// front is built, so it keeps facing south
			ps2.RotDeg = 0
		}

		if c, ok := parseHex(o.Wand); ok {
			ps2.Tint = append(ps2.Tint, texTint{kWallTex, c})
		}
		if c, ok := parseHex(o.Dach); ok {
			ps2.Tint = append(ps2.Tint, texTint{kRoofTex, c})
		}
		ps = append(ps, ps2)
	}
	return ps
}

// curbQuad: a piece of curb, outer edge A–B, inner edge C–D (C at B's
// end); s1, s2: the texture along it at A and B. open: a path comes in
// there, so it is paving (tex) instead.
func curbQuad(A, B, C, D Vec, s1, s2 float64, tex, cb int, open bool) []extraTri {
	if open {
		return []extraTri{{V: [3]Vec{A, B, C}, Tex: tex, Up: true}, {V: [3]Vec{A, C, D}, Tex: tex, Up: true}}
	}
	sa, sb, sc, sd := [2]float64{s1, 0}, [2]float64{s2, 0}, [2]float64{s2, curbTexel}, [2]float64{s1, curbTexel}
	return []extraTri{{V: [3]Vec{A, B, C}, Tex: cb, Up: true, ST: &[3][2]float64{sa, sb, sc}},
		{V: [3]Vec{A, C, D}, Tex: cb, Up: true, ST: &[3][2]float64{sa, sc, sd}}}
}

// Ayuthay's fountain basin in ayty_center_a: centre, ground height, radius
const (
	fountainX, fountainY, fountainZ = 0.5, 4.0, 4.4
	fountainR                       = 1.6
)

type texTint struct {
	texs map[string]bool
	c    [3]float64
}

func tint555(c color.NRGBA, k [3]float64) color.NRGBA {
	return color.NRGBA{uint8(float64(c.R) * k[0]), uint8(float64(c.G) * k[1]), uint8(float64(c.B) * k[2]), 255}
}

// planGameDir: plan degrees (0 north, 90 east) to the game's angle.
func planGameDir(deg float64) uint32 {
	g := math.Mod(180-deg+720, 360)
	return uint32(math.Round(g/360*65536)) & 0xffff
}

func (t *planTerr) exitsEntrances() ([]areaExit, []areaEntrance) {
	var ex []areaExit
	var en []areaEntrance
	for _, m := range t.p.Marken {
		switch m.Typ {
		case "eingang":
			en = append(en, areaEntrance{m.ID, m.X, t.hcell(m.X, m.Z), m.Z, planGameDir(m.Dir)})
		case "ausgang":
			area, ent := m.Area, m.Ent
			if area == 0 {
				area, ent = 3, 120
			}
			w, d := math.Max(m.W, 1), math.Max(m.D, 1)
			var cells [][3]float64
			for x := math.Floor(m.X-w/2) + 0.5; x < m.X+w/2; x++ {
				for z := math.Floor(m.Z-d/2) + 0.5; z < m.Z+d/2; z++ {
					cells = append(cells, [3]float64{x, t.hcell(x, z), z})
				}
			}
			ex = append(ex, areaExit{ID: m.ID, Area: area, Ent: ent, Cells: cells})
		}
	}
	return ex, en
}

// kalay2Plan writes the hand-made Kalay layout as a plan (editor template).
func kalay2Plan() *Plan {
	k := kalay2{}
	p := &Plan{Name: "Kalay", X0: -40, Z0: -40, W: 80, H: 80}
	road := func(x, z float64) bool {
		return math.Hypot(x-kPlazaX, z-kPlazaZ) < 9 ||
			distSeg(x, z, 31, -6, 8, -6) < 1.6 ||
			distSeg(x, z, 6, 0, 22, 19) < 1.6 ||
			distSeg(x, z, 0, -14, 0, -20) < 1.6 ||
			distSeg(x, z, -16, -24, -16, 11) < 1.3 ||
			(z > 11 && z < 13.5 && x > -18 && x < 10)
	}
	for j := 0; j < p.H; j++ {
		var g, h []byte
		for i := 0; i < p.W; i++ {
			x, z := float64(p.X0+i)+0.5, float64(p.Z0+j)+0.5
			d := k.inner(x, z)
			c, l := byte(gSand), byte('4')
			switch {
			case k.basin(x, z) || math.Max(z-27, -x-36) > 0:
				c = gMeer
			case d >= 0 && d < 1.4 && !k.gate(x, z):
				c = gMauer
			case k.canal(x, z): // paved, no basins south of the fountain
				c = gPflast
			case d < 0 && road(x, z):
				c = gPflast
			case d < 0 || k.gate(x, z):
				c = gBoden
			}
			if d < 0 && k.lower(x, z) {
				l = '3'
				if road(x, z) && (x < 16 || z < 5) {
					l = 'r'
				}
			}
			if c == gSand && math.Max(z-27, -x-36) > -5 {
				l = 'r'
			}
			g, h = append(g, c), append(h, l)
		}
		p.Boden, p.Hoehe = append(p.Boden, string(g)), append(p.Hoehe, string(h))
	}
	p.Objekte = append(p.Objekte, PlanObj{Typ: "brunnen", X: kPlazaX, Z: kPlazaZ, R: 3.4})
	for _, q := range kalay2Places() {
		p.Objekte = append(p.Objekte, PlanObj{Typ: q.b, X: q.x, Z: q.z, Rot: q.rot})
	}
	p.Objekte = append(p.Objekte, PlanObj{Typ: "hafen", X: -4, Z: 20.5})
	p.Marken = []PlanMark{
		{Typ: "eingang", ID: 1, X: 24, Z: -6, Dir: 270},
		{Typ: "eingang", ID: 2, X: -4, Z: 12, Dir: 0},
		{Typ: "eingang", ID: 3, X: 22, Z: 17, Dir: 0},
		{Typ: "ausgang", ID: 100, X: 30.5, Z: -6, W: 1, D: 4},
		{Typ: "ausgang", ID: 101, X: 22, Z: 20.5, W: 4, D: 1},
	}
	return p
}

// applyWelt moves world-map places and sets where they lead.
func (pr *Projekt) applyWelt(r *ROM) ([]string, error) {
	var log []string
	wfid := r.ByName["mapdata/wldmap/worldmap.narc"]
	raw := r.File(wfid)
	names, files := narcNames(raw), narcFiles(raw)
	wi := -1
	for i, n := range names {
		if n == "worldInst.bin" {
			wi = i
		}
	}
	if wi < 0 {
		return nil, errors.New("worldInst.bin not found")
	}
	inst, err := lz40Decode(files[wi])
	if err != nil {
		return nil, err
	}
	// walk the entries: u32 0, u32 count, u32 namelen, name, count x 64 bytes, u32 model, 5 x 0xff
	pos := map[int]int{} // instance index -> offset of its record
	p := 9
	n := int(le.Uint32(inst[5:]))
	for e := 0; e < n && p+12 <= len(inst); e++ {
		cnt := int(le.Uint32(inst[p+4:]))
		nl := int(le.Uint32(inst[p+8:]))
		p += 12 + nl
		for k := 0; k < cnt; k++ {
			pos[int(le.Uint32(inst[p:]))] = p
			p += 64
		}
		p += 4 + 5
	}
	moved := false
	for k, o := range pr.Welt.Orte {
		idx, err := strconv.Atoi(k)
		if err != nil {
			continue
		}
		if o.X != nil && o.Z != nil {
			q, ok := pos[idx]
			if !ok {
				return nil, fmt.Errorf("Weltkarte: Ort %d nicht gefunden", idx)
			}
			fxw(inst[q+8:], *o.X)
			fxw(inst[q+16:], *o.Z)
			moved = true
			log = append(log, fmt.Sprintf("Ort %d (%s) verschoben nach %.1f, %.1f", idx, o.Label, *o.X, *o.Z))
		}
		if o.Ziel != nil && (o.Ziel.Typ == "stadt" || o.Ziel.Typ == "gebiet") {
			if err := setWorldEntrance(r, idx+40, o.Ziel.Gebiet, o.Ziel.Eingang); err != nil {
				return nil, fmt.Errorf("Weltkarte: Ort %d: %v", idx, err)
			}
			log = append(log, fmt.Sprintf("Ort %d (%s) führt in Gebiet %d, Eingang %d", idx, o.Label, o.Ziel.Gebiet, o.Ziel.Eingang))
		}
	}
	if moved {
		files[wi] = lz40Encode(inst)
		r.SetFile(wfid, narcBuild(raw, files))
	}
	return log, nil
}

func mapValues(m map[string]*WeltOrt) []*WeltOrt {
	var out []*WeltOrt
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

// addNewPlaces puts the project's new world map places in (instances from
// firstNewPlace on): an existing place model, standing on the ground there;
// Matthew arrives next to it on walkable land.
func (pr *Projekt) addNewPlaces(r *ROM, logf func(string, ...any)) error {
	if len(pr.Welt.Neu) == 0 {
		return nil
	}
	cols, err := worldCols(r)
	if err != nil {
		return err
	}
	// every place that can be entered (to keep arrivals out of their boxes)
	others := worldPlacePositions(r)
	boxes := gameBoxes(r)
	for _, o := range pr.Welt.Neu {
		if o.X != nil && o.Z != nil && !o.Geloescht {
			others = append(others, [2]float64{*o.X, *o.Z})
		}
	}
	var places []*WorldPlace
	for k, o := range pr.Welt.Neu {
		if o.Geloescht { // keeps its number: a tiny decoration far below the map
			places = append(places, &WorldPlace{Name: "bridge", Share: true, Decor: true, X: 0, Y: -200, Z: 0, ScaleX: 0.01})
			logf("  Ort %d: gelöscht (Platzhalter)", firstNewPlace+k)
			continue
		}
		name := o.Label
		if name == "" {
			name = fmt.Sprintf("Neuer Ort %d", k+1)
		}
		if o.X == nil || o.Z == nil {
			return fmt.Errorf("Weltkarte: %s hat keine Lage", name)
		}
		x, z := *o.X, *o.Z
		y, ok := groundAt(cols, x, z)
		if !ok {
			return fmt.Errorf("Weltkarte: %s steht nicht auf begehbarem Land", name)
		}
		model := o.Modell
		if model == "" {
			model = "harappa"
		}
		pl := &WorldPlace{Name: model, Share: true, X: x, Y: y, Z: z, RotY: o.Rot}
		// the trigger box: the game's own for this model, turned with it,
		// and a unit more each way (never less than 3), so the place is
		// entered where Matthew reaches its edge, from every side, also
		// from a shore next to it
		pl.Box, pl.BoxZ = 3, 3
		if b, ok := boxes[model]; ok {
			bx, bz := turnedBox(b, o.Rot)
			pl.Box, pl.BoxZ = math.Max(bx+placeMargin, 3), math.Max(bz+placeMargin, 3)
		}
		if o.Ziel != nil && (o.Ziel.Typ == "stadt" || o.Ziel.Typ == "gebiet") && o.Ziel.Gebiet > 0 {
			pl.Area, pl.Ent = o.Ziel.Gebiet, o.Ziel.Eingang
		} else {
			return fmt.Errorf("Weltkarte: %s führt nirgendwohin", name)
		}
		// arrival: the first side with walkable land, outside the place's
		// trigger box, or Matthew walks straight back in
		found := false
		ox, oz := pl.Box+2, pl.BoxZ+2
		dx, dz := pl.Box+0.5, pl.BoxZ+0.5
		cands := [][2]float64{{0, oz}, {0, -oz}, {ox, 0}, {-ox, 0}, {dx, dz}, {-dx, dz}, {dx, -dz}, {-dx, -dz}, {0, oz + 1.5}, {0, -oz - 1.5}}
		// on the side where the town is left (a town left to the south
		// lets Matthew out south of the place): nearest sides first
		if ux, uz, ok := pr.exitSide(k); ok {
			sort.SliceStable(cands, func(i, j int) bool {
				ai := cands[i][0]*ux + cands[i][1]*uz
				aj := cands[j][0]*ux + cands[j][1]*uz
				li, lj := math.Hypot(cands[i][0], cands[i][1]), math.Hypot(cands[j][0], cands[j][1])
				return ai/li > aj/lj+1e-9
			})
		}
		for _, d := range cands {
			ax, az := x+d[0], z+d[1]
			free := true
			for _, q := range others {
				if (q[0] != x || q[1] != z) && math.Abs(ax-q[0]) < 3.8 && math.Abs(az-q[1]) < 3.8 {
					free = false
				}
			}
			if _, ok := groundAt(cols, ax, az); ok && free {
				pl.ArrDX, pl.ArrDZ, found = d[0], d[1], true
				break
			}
		}
		if !found {
			return fmt.Errorf("Weltkarte: neben %s ist kein Platz zum Ankommen (Land, nicht zu nah an einem anderen Ort)", name)
		}
		places = append(places, pl)
		logf("  %s: Ort %d (Modell %s) führt in Gebiet %d, Eingang %d; betreten wird er %.1f × %.1f um seine Mitte", name, firstNewPlace+k, model, pl.Area, pl.Ent, 2*pl.Box, 2*pl.BoxZ)
		logf("  %s: Ankunft %.1f / %.1f neben dem Ort", name, pl.ArrDX, pl.ArrDZ)
	}
	return addWorldPlaces(r, places)
}

// exitSide: the direction (unit, x/z) in which the towns leading to new
// world place k are left onto the world map: from the town's middle to its
// world exits (exits without a place of their own go to the place leading
// into their town).
func (pr *Projekt) exitSide(k int) (float64, float64, bool) {
	o := pr.Welt.Neu[k]
	sx, sz := 0.0, 0.0
	for _, c := range pr.Staedte {
		mx, mz := float64(c.X0)+float64(c.W)/2, float64(c.Z0)+float64(c.H)/2
		for _, m := range c.Marken {
			if m.Typ != "ausgang" || m.Ziel == nil || m.Ziel.Typ != "welt" {
				continue
			}
			mine := false
			var key string
			if len(m.Ziel.Ort) > 0 && json.Unmarshal(m.Ziel.Ort, &key) == nil && strings.HasPrefix(key, "neu") {
				n, err := strconv.Atoi(key[3:])
				mine = err == nil && n == k
			} else if len(m.Ziel.Ort) == 0 {
				mine = o.Ziel != nil && o.Ziel.Typ == "stadt" && o.Ziel.Stadt == c.Name
			}
			if !mine {
				continue
			}
			dx, dz := m.X-mx, m.Z-mz
			if l := math.Hypot(dx, dz); l > 1e-6 {
				sx, sz = sx+dx/l, sz+dz/l
			}
		}
	}
	l := math.Hypot(sx, sz)
	if l < 1e-6 {
		return 0, 0, false
	}
	return sx / l, sz / l, true
}

// placeMargin: how much further out than the game's own box a new place
// is entered (in map units, each way).
const placeMargin = 1.0

// placeBox: the trigger box of one of the game's own places: half sizes
// along x and z, as the model stands there (turned by rot degrees).
type placeBox struct{ X, Z, Rot float64 }

// gameBoxes: for each world map model the game uses for a place, the
// largest of the trigger boxes the game gives it (each row of the entrance
// table behind overlay 3 is a box around the place's middle, in x and z,
// not turned). Only the game's own places (instances below 80).
func gameBoxes(r *ROM) map[string]placeBox {
	out := map[string]placeBox{}
	ov, err := lz40Decode(r.File(r.OvlFid[3]))
	if err != nil || len(ov) < 0x38e8 {
		return out
	}
	tab := int(le.Uint32(ov[0x38e4:])) - int(ML.FieldBase)
	size := map[int][2]float64{}
	for q := tab; q >= 0 && q+20 <= len(ov); q += 20 {
		z := int(int16(le.Uint16(ov[q:])))
		if z == -1 {
			break
		}
		bx, bz := fx32(ov, q+8), fx32(ov, q+12)
		if bx <= 0 || bz <= 0 {
			continue
		}
		s := size[z]
		size[z] = [2]float64{math.Max(s[0], bx), math.Max(s[1], bz)}
	}
	raw := r.File(r.ByName["mapdata/wldmap/worldmap.narc"])
	names, files := narcNames(raw), narcFiles(raw)
	for i, n := range names {
		if n != "worldInst.bin" {
			continue
		}
		inst, err := lz40Decode(files[i])
		if err != nil {
			return out
		}
		p := 9
		nEnt := int(le.Uint32(inst[5:]))
		for e := 0; e < nEnt && p+12 <= len(inst); e++ {
			cnt := int(le.Uint32(inst[p+4:]))
			nl := int(le.Uint32(inst[p+8:]))
			name := string(inst[p+12 : p+12+nl])
			p += 12 + nl
			for k := 0; k < cnt && p+64 <= len(inst); k++ {
				idx := int(int32(le.Uint32(inst[p:])))
				if s, ok := size[idx+40]; ok && idx >= 0 && idx < 80 {
					rot := float64(le.Uint32(inst[p+36:])&0xffff) / 65536 * 360
					if b, had := out[name]; !had || s[0]*s[1] > b.X*b.Z {
						out[name] = placeBox{s[0], s[1], rot}
					}
				}
				p += 64
			}
			p += 4 + 5
		}
	}
	return out
}

// turnedBox: a game box for its model turned to rot degrees: the box that
// holds the game's box turned by the difference (the check is never
// turned).
func turnedBox(b placeBox, rot float64) (float64, float64) {
	a := (rot - b.Rot) * math.Pi / 180
	c, s := math.Abs(math.Cos(a)), math.Abs(math.Sin(a))
	return c*b.X + s*b.Z, s*b.X + c*b.Z
}

// worldPlacePositions: x, z of every world map instance.
func worldPlacePositions(r *ROM) [][2]float64 {
	raw := r.File(r.ByName["mapdata/wldmap/worldmap.narc"])
	names, files := narcNames(raw), narcFiles(raw)
	var out [][2]float64
	for i, n := range names {
		if n != "worldInst.bin" {
			continue
		}
		inst, err := lz40Decode(files[i])
		if err != nil {
			return nil
		}
		p := 9
		nEnt := int(le.Uint32(inst[5:]))
		for e := 0; e < nEnt && p+12 <= len(inst); e++ {
			cnt := int(le.Uint32(inst[p+4:]))
			nl := int(le.Uint32(inst[p+8:]))
			name := string(inst[p+12 : p+12+nl])
			p += 12 + nl
			for k := 0; k < cnt; k++ {
				if name != "bridge" && !strings.HasPrefix(name, "drift_ice") {
					out = append(out, [2]float64{fx32(inst, p+8), fx32(inst, p+16)})
				}
				p += 64
			}
			p += 4 + 5
		}
	}
	return out
}

// doorInto: the town area and the entrance in front of the first house
// door that leads into room (Objekte[].Innen): where the room's way out
// ("tuer") goes.
func (pr *Projekt) doorInto(room string, areaOf map[string]int) (int, int, bool) {
	for ci := range pr.Staedte {
		c := &pr.Staedte[ci]
		a, ok := areaOf[c.Name]
		if !ok {
			continue
		}
		for k, d := range planDoors(c) {
			o := c.Objekte[d.ObjIndex]
			if o.Innen != nil && o.Innen.Typ == "stadt" && o.Innen.Stadt == room {
				return a, townDoorEnt + k, true
			}
		}
	}
	return 0, 0, false
}
