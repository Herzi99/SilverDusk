package main

// namen.go: readable names for the editor's lists of Dark Dawn's places
// and of the game's music.
//
// Places. The game names its places in msg_scenename (a list of about 80
// names, one per place, in story order: "Tüftlers Laden", "Schloss
// Belinsk", "Höhlen von Konpa"). Many of them hold a word of the game's
// glossary as {F01C}<c>: entry 684 + c of msg_field in the same language
// (the glossary is sorted per language, so c differs between languages).
// Floors are msg_field 638 (outside), 639–648 (ground floor, first floor …
// as the game writes them: "EG", "1. Etg." / "1F", "2F") and 649–658
// (basements "U1" / "B1"). All of this is read from the player's ROM when
// the page starts; the repository holds only the table below that ties a
// map folder to its entry of the list, the words for the parts of a place
// the game has no name for (houses, entrances, sections) and short German
// and English names for ROMs without those languages.
//
// Music. The sound archive names its pieces (SEQ_MURA1, SEQ_SEN_TAKE); the
// table musikNamen says in words what each one is, as far as the game shows
// it by where it plays (the places' area code, see musicList) and by the
// Japanese words of the names (mura: village, sen: battle, kinpaku: tension).

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// sceneGlossBase: msg_field entry of glossary word 0 ({F01C} codes).
const sceneGlossBase = 684

// msg_field entries of the floor words: outside, floors 1–10, basements 1–10.
const (
	floorOutside = 638
	floorFirst   = 639
	floorBase1   = 649
)

// ortDef: a map folder prefix (the longest that matches wins) and the place
// it belongs to: the entry of msg_scenename (-1: none) with German and
// English names for ROMs without that language, and the part of the place
// it is, if any. ord orders places without an entry (story order).
type ortDef struct {
	prefix         string
	scene          int
	de, en         string
	teilDe, teilEn string
	ord            int
}

// ortDefs: every place of the area table, in the game's story order.
var ortDefs = []ortDef{
	{prefix: "world", scene: 3, de: "Weltkarte", en: "World Map"},
	{prefix: "world_iv", scene: 3, de: "Weltkarte", en: "World Map", teilDe: "Ereignis", teilEn: "Event"},
	{prefix: "goma_room", scene: 4, de: "Aussichtshütte", en: "Lookout Cabin"},
	{prefix: "goma_pict", scene: 4, de: "Aussichtshütte", en: "Lookout Cabin", teilDe: "Bilderbuch", teilEn: "Picture book"},
	{prefix: "goma_ep", scene: 4, de: "Aussichtshütte", en: "Lookout Cabin", teilDe: "Epilog", teilEn: "Epilogue"},
	{prefix: "goma_gake", scene: 6, de: "Goma-Hochebene", en: "Goma Plateau", teilDe: "Klippe", teilEn: "Cliff"},
	{prefix: "goma_cave", scene: 6, de: "Goma-Hochebene", en: "Goma Plateau", teilDe: "Höhle", teilEn: "Cave"},
	{prefix: "ayks_frst", scene: 7, de: "Trugwald", en: "Tanglewood"},
	{prefix: "kym_cave", scene: 8, de: "Verlassene Mine", en: "Abandoned Mine"},
	{prefix: "tink", scene: 9, de: "Tüftlers Laden", en: "Patcher's Place"},
	{prefix: "tink_shop", scene: 9, de: "Tüftlers Laden", en: "Patcher's Place", teilDe: "Laden", teilEn: "Shop"},
	{prefix: "et_", scene: 11, de: "Psynergy-Trainingsgelände", en: "Psynergy Training Grounds", teilDe: "Bereich", teilEn: "Area"},
	{prefix: "et_ent", scene: 11, de: "Psynergy-Trainingsgelände", en: "Psynergy Training Grounds", teilDe: "Eingang", teilEn: "Entrance"},
	{prefix: "wdmn_valy", scene: 16, de: "Platz der Holzfäller", en: "Carver's Lumberyard"},
	{prefix: "goma_road", scene: 17, de: "Goma-Hochland", en: "Goma Highlands Road"},
	{prefix: "wdmn_vlg", scene: 18, de: "Holzfällerdorf", en: "Carver's Camp"},
	{prefix: "gate", scene: 19, de: "Konpa-Tor", en: "Konpa Gate"},
	{prefix: "gnp_ruin", scene: 20, de: "Ruinen von Konpa", en: "Konpa Ruins"},
	{prefix: "gnp_cave", scene: 21, de: "Höhlen von Konpa", en: "Konpa Cave"},
	{prefix: "gnp_cave_sec", scene: 22, de: "Schrein von Konpa", en: "Konpa Shrine"},
	{prefix: "hrpr", scene: 23, de: "Harapa", en: "Harapa"},
	{prefix: "hrpr_ruin", scene: 24, de: "Ruinen von Harapa", en: "Harapa Ruins"},
	{prefix: "crid_road", scene: 25, de: "Passaj-Bergpfad", en: "Passaj Mountain Climb"},
	{prefix: "alcm_pod", scene: 26, de: "Alchemieschmiede", en: "Alchemy Forge"},
	{prefix: "crid", scene: 27, de: "Passaj", en: "Passaj"},
	{prefix: "ton_road", scene: 28, de: "Wolkenpfad", en: "Clouds of Passaj"},
	{prefix: "alcm_wel", scene: 29, de: "Alchemiequelle", en: "Alchemy Well"},
	{prefix: "ayty", scene: 30, de: "Ayuthay", en: "Ayuthay"},
	{prefix: "ccho_cas", scene: 31, de: "Palast von Kaocho", en: "Kaocho Palace"},
	{prefix: "ccho", scene: 32, de: "Kaocho", en: "Kaocho"},
	{prefix: "ccho_arm_tool", scene: 32, de: "Kaocho", en: "Kaocho", teilDe: "Waffen und Werkzeug", teilEn: "Arms and tools"},
	{prefix: "ccho_eat_camp", scene: 32, de: "Kaocho", en: "Kaocho", teilDe: "Feldküche", teilEn: "Mess camp"},
	{prefix: "barai", scene: 33, de: "Tempel von Barai", en: "Barai Temple"},
	{prefix: "urbrs", scene: 34, de: "Ouroboros", en: "The Ouroboros"},
	{prefix: "ton_ruin", scene: 35, de: "Ruinen am Schroffgipfel", en: "Craggy Peak Ruins"},
	{prefix: "nw_cave", scene: 36, de: "Schrein am Nordwall", en: "North Wall Shrine"},
	{prefix: "trya", scene: 37, de: "Te Rya", en: "Te Rya Village"},
	{prefix: "tepe", scene: 38, de: "Ruinen von Tepe", en: "Teppe Ruins"},
	{prefix: "tepe_ruin", scene: 38, de: "Ruinen von Tepe", en: "Teppe Ruins", teilDe: "Untergrund", teilEn: "Underground"},
	{prefix: "brfn_cas", scene: 39, de: "Schloss Belinsk", en: "Belinsk Castle"},
	{prefix: "brfn_opr", scene: 40, de: "Opernhaus von Belinsk", en: "Belinsk Opera House"},
	{prefix: "brfn_ruin", scene: 41, de: "Ruinen von Belinsk", en: "Belinsk Ruins"},
	{prefix: "brfn", scene: 42, de: "Belinsk", en: "Belinsk"},
	{prefix: "brdr", scene: 43, de: "Grenzstadt", en: "Border Town"},
	{prefix: "brdr_cave", scene: 44, de: "Grenzstadt-Mine", en: "Border Town Mine"},
	{prefix: "urgo_dock", scene: 46, de: "Docks von Rago", en: "Port Rago Docks"},
	{prefix: "urgo", scene: 47, de: "Hafen von Rago", en: "Port Rago"},
	{prefix: "saha_1b1", scene: 48, de: "Kanalisation von Saha", en: "Saha Cistern"},
	{prefix: "saha", scene: 49, de: "Saha", en: "Saha Town"},
	{prefix: "crma", scene: 50, de: "Dorf Kolima", en: "Kolima Village"},
	{prefix: "crma_yume", scene: 50, de: "Dorf Kolima", en: "Kolima Village", teilDe: "Baum der Träume", teilEn: "Dream Tree"},
	{prefix: "crma_yane", scene: 50, de: "Dorf Kolima", en: "Kolima Village", teilDe: "Dächer", teilEn: "Rooftops"},
	{prefix: "yume_dun", scene: 51, de: "Albtraumsumpf", en: "Phantasmal Bog"},
	{prefix: "crma_frst", scene: 53, de: "Wald von Kolima", en: "Kolima Forest"},
	{prefix: "rock_mt", scene: 54, de: "Felsenhort", en: "Talon Peak"},
	{prefix: "mrgr_sea_ship", scene: -1, de: "Schiff auf See", en: "Ship at sea", ord: 57},
	{prefix: "harn", scene: 58, de: "Harin", en: "Harun Village"},
	{prefix: "irie_cave", scene: 59, de: "Untergrundpfad", en: "Harun Channel"},
	{prefix: "oha", scene: 60, de: "Oka-Ruinen", en: "Warrior's Hill"},
	{prefix: "ymti_rp", scene: 61, de: "Palast von Yamata", en: "Yamata Palace"},
	{prefix: "ymti", scene: 62, de: "Yamata", en: "Yamata City"},
	{prefix: "tnfn_cas", scene: 63, de: "Palast von Sana", en: "Sana Palace"},
	{prefix: "tnfn_villa", scene: 64, de: "Minh Chos Gemächer", en: "Lady Hinechou's Room"},
	{prefix: "tnfn", scene: 65, de: "Tonfan", en: "Tonfon"},
	{prefix: "ryu_", scene: -1, de: "Ryu-Insel", en: "Ryu Island", ord: 65},
	{prefix: "cmpa_camp", scene: 67, de: "Champa-Piratenlager", en: "Champa Camp"},
	{prefix: "cmpa", scene: 68, de: "Champa", en: "Champa"},
	{prefix: "hksi_srin", scene: 70, de: "Schneewehen-Schrein", en: "Snowdrift Shrine"},
	{prefix: "gaia_cave", scene: 71, de: "Gaia-Fälle (Kleine Insel)", en: "Gaia Falls Islet"},
	{prefix: "kazan_cave", scene: 72, de: "Vulkanhöhlen", en: "Burning Island Cave"},
	{prefix: "ymti_ruin", scene: 73, de: "Ruinen von Yamata", en: "Yamata Ruins"},
	{prefix: "bnri_wall", scene: 74, de: "Endloser Wall", en: "Endless Wall"},
	{prefix: "apl_s", scene: 75, de: "Apollo-Stufen", en: "Apollo Ascent"},
	{prefix: "apl_g", scene: 76, de: "Apollo-Tor", en: "Apollo Sanctum Gate"},
	{prefix: "apl_t", scene: 77, de: "Apollo-Tempel", en: "Apollo Sanctum"},
	{prefix: "ghost_ship", scene: 78, de: "Geisterschiff", en: "Lost Ship"},
	{prefix: "oht_isl", scene: 79, de: "Verlassene Insel", en: "Otka Island"},
	{prefix: "trea_isl", scene: 80, de: "Pirateninsel", en: "Crossbone Isle"},
}

// teilWords: words of a map folder after its prefix, as parts of a place.
var teilWords = map[string][2]string{
	"ent": {"Eingang", "Entrance"}, "exit": {"Ausgang", "Exit"}, "top": {"Spitze", "Top"},
	"secret": {"Geheimraum", "Secret room"}, "sec": {"Geheimraum", "Secret room"},
	"iv": {"Ereignis", "Event"}, "ivnt": {"Ereignis", "Event"}, "ep": {"Epilog", "Epilogue"},
	"ym": {"Finsternis", "Eclipse"}, "cave": {"Höhle", "Cave"}, "ship": {"Schiff", "Ship"},
	"road": {"Weg", "Road"}, "center": {"Mitte", "Centre"}, "skull": {"Totenkopf", "Skull"},
	"ph": {"Haus", "House"}, "room": {"Haus", "House"}, "camp": {"Lager", "Camp"},
	// elements (Apollo-Tor: hi fire, kz wind, mz water, ti earth)
	"hi": {"Feuer", "Fire"}, "kz": {"Wind", "Wind"}, "mz": {"Wasser", "Water"}, "ti": {"Erde", "Earth"},
	"jup": {"Jupiter", "Jupiter"}, "mar": {"Mars", "Mars"}, "mrc": {"Merkur", "Mercury"}, "ven": {"Venus", "Venus"},
	// the zodiac rooms of the ruins on Craggy Peak
	"aqu": {"Wassermann", "Aquarius"}, "ari": {"Widder", "Aries"}, "can": {"Krebs", "Cancer"},
	"cap": {"Steinbock", "Capricorn"}, "gem": {"Zwillinge", "Gemini"}, "leo": {"Löwe", "Leo"},
	"lib": {"Waage", "Libra"}, "pis": {"Fische", "Pisces"}, "sag": {"Schütze", "Sagittarius"},
	"sco": {"Skorpion", "Scorpio"}, "tau": {"Stier", "Taurus"}, "vir": {"Jungfrau", "Virgo"},
}

// words of folders that name the place itself, not a part
var teilSilent = map[string]bool{"town": true, "vlg": true, "isl": true, "dun": true, "wall": true, "frst": true,
	"ruin": true, "cas": true, "opr": true, "dock": true, "rp": true, "villa": true, "srin": true, "mt": true,
	"pm": true, "fla": true}

var (
	reFloor    = regexp.MustCompile(`^([0-9]+)([fb])([0-9]+)?([a-z])?$`)
	reBFloor   = regexp.MustCompile(`^b([0-9]+)f([0-9]+)$`)
	reWordNum  = regexp.MustCompile(`^([a-z]+?)([0-9]+)$`)
	reNumAlpha = regexp.MustCompile(`^([0-9]+)([a-z])$`)
)

// gameNames: what the ROM says in one language (scene names with the
// glossary words filled in, the floor words); empty where it says nothing.
type gameNames struct {
	scene []string
	floor [21]string // 0 outside, 1–10 floors (1 = ground floor), 11–20 basements
}

// sceneText fills the glossary words ({F01C}<c>) into a scene name; ""
// when a code does not lead to a short word.
func sceneText(s string, field []string) string {
	rs := []rune(s)
	var b strings.Builder
	for i := 0; i < len(rs); i++ {
		if i+6 < len(rs) && string(rs[i:i+6]) == "{F01C}" {
			k := sceneGlossBase + int(rs[i+6])
			if k >= len(field) || !shortName(field[k]) {
				return ""
			}
			b.WriteString(field[k])
			i += 6
			continue
		}
		b.WriteRune(rs[i])
	}
	if !shortName(b.String()) {
		return ""
	}
	return b.String()
}

// shortName: a name, not a sentence or a code.
func shortName(s string) bool {
	return s != "" && len([]rune(s)) <= 40 && !strings.ContainsAny(s, "{}\n")
}

// readGameNames reads the place and floor names of one language (the
// ROM's language number, see romLangs).
func (r *ROM) readGameNames(id int) *gameNames {
	suf := ""
	if id > 0 {
		suf = strconv.Itoa(id)
	}
	fid, ok1 := r.ByName["data/msg/msg_scenename.dat"+suf]
	ffid, ok2 := r.ByName["data/msg/msg_field.dat"+suf]
	if !ok1 || !ok2 {
		return nil
	}
	sn, err1 := msgRaw(r.File(fid))
	field, err2 := msgRaw(r.File(ffid))
	if err1 != nil || err2 != nil || len(field) <= floorBase1+10 {
		return nil
	}
	g := &gameNames{}
	for _, s := range sn {
		g.scene = append(g.scene, sceneText(s, field))
	}
	for k := 0; k <= 20; k++ {
		if s := field[floorOutside+k]; shortName(s) && len([]rune(s)) <= 12 {
			g.floor[k] = s
		}
	}
	return g
}

// fallback floor words, written as the game writes them
func floorWord(lang string, base bool, n int) string {
	if lang == "de" {
		switch {
		case base:
			return fmt.Sprintf("U%d", n)
		case n == 1:
			return "EG"
		}
		return fmt.Sprintf("%d. Etg.", n-1)
	}
	if base {
		return fmt.Sprintf("B%d", n)
	}
	return fmt.Sprintf("%dF", n)
}

// ortName: the name of a place in one language: the game's own, else the
// table's.
func (d *ortDef) name(lang string, g *gameNames) string {
	if g != nil && d.scene >= 0 && d.scene < len(g.scene) && g.scene[d.scene] != "" {
		return g.scene[d.scene]
	}
	if lang == "de" {
		return d.de
	}
	return d.en
}

// findOrt: the table row of a map folder (longest prefix), nil if none.
func findOrt(folder string) *ortDef {
	var best *ortDef
	for i := range ortDefs {
		d := &ortDefs[i]
		if strings.HasPrefix(folder, d.prefix) && (best == nil || len(d.prefix) > len(best.prefix)) {
			best = d
		}
	}
	return best
}

// folderParts: the parts of a folder after its prefix.
type folderParts struct {
	words   []string // part words, already in the language
	floor   int      // 1… floor, 0 none
	base    bool     // floor is a basement
	room    int      // room on that floor (0 none)
	section int      // a numbered section (0 none)
	sub     int      // a numbered part of the section (0 none)
	variant string   // a letter: another state of the same map
	house   int      // house number (-1: a house without number, 0: none)
}

// parseFolder reads the part of a folder after its prefix. bare: "3b"
// without a room number is a floor (the place has floors with rooms, as
// tepe_ruin_3b), else a section with a variant (hrpr_town_1b).
func parseFolder(rest string, lang string, bare bool) folderParts {
	li := 1
	if lang == "de" {
		li = 0
	}
	var p folderParts
	toks := strings.FieldsFunc(rest, func(c rune) bool { return c == '_' })
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if m := reBFloor.FindStringSubmatch(t); m != nil {
			p.floor, _ = strconv.Atoi(m[1])
			p.base = true
			p.room, _ = strconv.Atoi(m[2])
			continue
		}
		if m := reFloor.FindStringSubmatch(t); m != nil && (m[3] != "" || bare) {
			p.floor, _ = strconv.Atoi(m[1])
			p.base = m[2] == "b"
			if m[3] != "" {
				p.room, _ = strconv.Atoi(m[3])
			}
			if m[4] != "" {
				p.variant = strings.ToUpper(m[4])
			}
			continue
		}
		if t == "ph" || t == "room" || strings.HasPrefix(t, "ph") && len(t) == 3 {
			p.house = -1
			if len(t) == 3 { // ph2
				p.house = int(t[2] - '0')
			}
			if i+1 < len(toks) {
				if n, err := strconv.Atoi(toks[i+1]); err == nil {
					p.house = n
					i++
				}
			}
			continue
		}
		if n, err := strconv.Atoi(t); err == nil {
			if p.section == 0 {
				p.section = n
			} else {
				p.sub = n
			}
			continue
		}
		if m := reNumAlpha.FindStringSubmatch(t); m != nil {
			p.section, _ = strconv.Atoi(m[1])
			p.variant = strings.ToUpper(m[2])
			continue
		}
		if len(t) == 1 {
			p.variant = strings.ToUpper(t)
			continue
		}
		if w, ok := teilWords[t]; ok {
			p.words = append(p.words, w[li])
			continue
		}
		if m := reWordNum.FindStringSubmatch(t); m != nil {
			if w, ok := teilWords[m[1]]; ok {
				p.words = append(p.words, w[li]+" "+m[2])
				continue
			}
		}
		if teilSilent[t] {
			continue
		}
		// unknown: the folder's own word
		p.words = append(p.words, strings.ToUpper(t[:1])+t[1:])
	}
	return p
}

// areaName: an area of the game for the editor's lists.
type areaName struct {
	Area int               `json:"area"`
	Map  string            `json:"map"`
	Ort  map[string]string `json:"ort"`  // the place ("Schloss Belinsk")
	Teil map[string]string `json:"teil"` // the part ("1. Etg., Raum 2"), may be ""
	Ord  int               `json:"ord"`  // story order of the place
	Key  string            `json:"key"`  // the place's table key: areas of one place share it
}

// nameLangs: the editor's languages.
var nameLangs = []string{"de", "en"}

// teilText writes a folder's part in one language. multiRoom: other areas
// of the place have more rooms on the same floor; multiSec: other areas of
// the place have other sections.
func teilText(d *ortDef, folder, lang string, g *gameNames, multiRoom, bare bool) string {
	rest := strings.TrimPrefix(folder, d.prefix)
	p := parseFolder(rest, lang, bare)
	var parts []string
	if lang == "de" && d.teilDe != "" {
		parts = append(parts, d.teilDe)
	} else if lang != "de" && d.teilEn != "" {
		parts = append(parts, d.teilEn)
	}
	for _, w := range p.words {
		if len(parts) == 0 || parts[len(parts)-1] != w {
			parts = append(parts, w)
		}
	}
	if p.house != 0 {
		h := teilWords["ph"][1]
		if lang == "de" {
			h = teilWords["ph"][0]
		}
		if p.house > 0 {
			h += " " + strconv.Itoa(p.house)
		}
		parts = append(parts, h)
	}
	sec := ""
	if p.section > 0 {
		n := strconv.Itoa(p.section)
		if p.sub > 0 {
			n += "-" + strconv.Itoa(p.sub)
		}
		if lang == "de" {
			sec = "Abschnitt " + n
		} else {
			sec = "Part " + n
		}
		if len(parts) > 0 && d.teilDe != "" && len(p.words) == 0 && p.house == 0 {
			// "Bereich 2" rather than "Bereich, Abschnitt 2"
			parts[len(parts)-1] += " " + n
			sec = ""
		}
	}
	if sec != "" {
		parts = append(parts, sec)
	}
	if p.floor > 0 && p.floor <= 10 {
		k := p.floor
		if p.base {
			k += 10
		}
		f := ""
		if g != nil {
			f = g.floor[k]
		}
		if f == "" {
			f = floorWord(lang, p.base, p.floor)
		}
		if p.room > 0 && (multiRoom || p.room > 1) {
			if lang == "de" {
				f += ", Raum " + strconv.Itoa(p.room)
			} else {
				f += ", room " + strconv.Itoa(p.room)
			}
		}
		parts = append(parts, f)
	}
	s := strings.Join(parts, ", ")
	if p.variant != "" && s != "" { // a letter alone says nothing
		s += " (" + p.variant + ")"
	}
	return s
}

// areaNames names every area with a map, in the editor's languages.
// folders: area -> map folder; names: language -> what the ROM says (nil
// entries: not in the ROM).
func areaNames(folders map[int]string, names map[string]*gameNames) []areaName {
	type fk struct {
		key   string
		floor string
	}
	// which places have floors with rooms (then "3b" is a floor too)
	reRoomFloor := regexp.MustCompile(`(^|_)b?[0-9]+[fb][0-9]+`)
	bare := map[string]bool{}
	for _, f := range folders {
		if d := findOrt(f); d != nil && reRoomFloor.MatchString(strings.TrimPrefix(f, d.prefix)) {
			bare[d.prefix] = true
		}
	}
	// which places have several rooms on one floor
	rooms := map[fk]int{}
	for _, f := range folders {
		d := findOrt(f)
		if d == nil {
			continue
		}
		p := parseFolder(strings.TrimPrefix(f, d.prefix), "en", bare[d.prefix])
		if p.floor > 0 {
			k := fk{d.prefix + strings.Join(p.words, "/") + strconv.Itoa(p.house), fmt.Sprint(p.floor, p.base)}
			rooms[k] = max(rooms[k], p.room)
		}
	}
	var out []areaName
	for a, f := range folders {
		n := areaName{Area: a, Map: f, Ort: map[string]string{}, Teil: map[string]string{}}
		d := findOrt(f)
		if d == nil {
			for _, l := range nameLangs {
				n.Ort[l] = f
				n.Teil[l] = ""
			}
			n.Ord = 1 << 20
			n.Key = f
			out = append(out, n)
			continue
		}
		p := parseFolder(strings.TrimPrefix(f, d.prefix), "en", bare[d.prefix])
		multi := rooms[fk{d.prefix + strings.Join(p.words, "/") + strconv.Itoa(p.house), fmt.Sprint(p.floor, p.base)}] > 1
		for _, l := range nameLangs {
			n.Ort[l] = d.name(l, names[l])
			n.Teil[l] = teilText(d, f, l, names[l], multi, bare[d.prefix])
		}
		n.Ord = d.scene
		if d.scene < 0 {
			n.Ord = d.ord
		}
		n.Key = d.en
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Area < out[j].Area })
	return out
}

// areaNameList: the names of every area of this ROM for the page.
func areaNameList(r *ROM) []areaName {
	names := map[string]*gameNames{}
	for _, l := range r.romLangs() {
		for _, nl := range nameLangs {
			if l.Code == nl {
				names[nl] = r.readGameNames(l.ID)
			}
		}
	}
	// area 3 is the world map (overlay 3), which has no field map
	folders := map[int]string{3: "world"}
	for a := 0; a < areaRows; a++ {
		if f, err := r.ddAreaFolder(a); err == nil && f != "" && !strings.Contains(f, ".") {
			folders[a] = f
		}
	}
	return areaNames(folders, names)
}

// areaLabels: an area's name in words as the builder shows it ("Ort – Teil")
// in lang, for messages of the build; "" for an area without a name.
func areaLabels(r *ROM, lang string) func(area int) string {
	by := map[int]areaName{}
	for _, n := range areaNameList(r) {
		by[n.Area] = n
	}
	return func(area int) string {
		n, ok := by[area]
		if !ok {
			return ""
		}
		if t := n.Teil[lang]; t != "" {
			return n.Ort[lang] + " – " + t
		}
		return n.Ort[lang]
	}
}

// ---------------------------------------------------------------------
// Music

// musikName: a piece in words and its group (stadt: towns and villages,
// dungeon: caves, ruins, forests, kampf: battles, story: moods and events,
// jingle: short tunes, welt: world map, title and opening).
type musikName struct {
	de, en, gruppe string
}

var musikNamen = map[string]musikName{
	// battles (sen: battle)
	"SEQ_SEN_P":     {"Kampf", "Battle", "kampf"},
	"SEQ_SEN_RAN":   {"Kampf (Zufallskampf)", "Battle (random encounter)", "kampf"},
	"SEQ_SEN_UME1":  {"Bosskampf 1", "Boss battle 1", "kampf"},
	"SEQ_SEN_UME2":  {"Bosskampf 2", "Boss battle 2", "kampf"},
	"SEQ_SEN_TAKE":  {"Bosskampf 3", "Boss battle 3", "kampf"},
	"SEQ_SEN_MAT":   {"Bosskampf 4", "Boss battle 4", "kampf"},
	"SEQ_SENSP1":    {"Besonderer Kampf", "Special battle", "kampf"},
	"SEQ_SENLASBOS": {"Endkampf", "Final battle", "kampf"},
	// world map, title, opening, end
	"SEQ_THEME1": {"Hauptthema", "Main theme", "welt"},
	"SEQ_MAP1":   {"Weltkarte", "World map", "welt"},
	"SEQ_OP1S":   {"Vorspann 1", "Opening 1", "welt"},
	"SEQ_OP2":    {"Vorspann 2", "Opening 2", "welt"},
	"SEQ_OP2S":   {"Vorspann 2 (kurz)", "Opening 2 (short)", "welt"},
	"SEQ_OP2SSP": {"Vorspann 2 (Sonderfassung)", "Opening 2 (special)", "welt"},
	"SEQ_TITLE2": {"Titelbild", "Title screen", "welt"},
	"SEQ_EHON":   {"Bilderbuch (Vorgeschichte)", "Picture book (prologue)", "welt"},
	"SEQ_UMI":    {"Meer", "Sea", "welt"},
	// towns and villages
	"SEQ_MURA1":          {"Dorf", "Village", "stadt"},
	"SEQ_KAOCHO":         {"Kaocho", "Kaocho", "stadt"},
	"SEQ_KANA_MACHI":     {"Traurige Stadt", "Sad town", "stadt"},
	"SEQ_KNASHII_MACHI":  {"Bedrückte Stadt", "Gloomy town", "stadt"},
	"SEQ_KAPPATSU_MACHI": {"Lebhafte Stadt", "Lively town", "stadt"},
	"SEQ_NOROI_MACHI":    {"Verfluchte Stadt", "Cursed town", "stadt"},
	"SEQ_YOROZU":         {"Gemischtwarenladen", "General store", "stadt"},
	"SEQ_CRID1":          {"Passaj 1", "Passaj 1", "stadt"},
	"SEQ_CRID2":          {"Passaj 2", "Passaj 2", "stadt"},
	"SEQ_CRMA1":          {"Kolima 1", "Kolima 1", "stadt"},
	"SEQ_CRMA2":          {"Kolima 2", "Kolima 2", "stadt"},
	"SEQ_MORGOL":         {"Morgal", "Morgal", "stadt"},
	"SEQ_BELFUNE":        {"Belinsk", "Belinsk", "stadt"},
	"SEQ_AYATAYU":        {"Ayuthay", "Ayuthay", "stadt"},
	"SEQ_YMATAI":         {"Yamata", "Yamata", "stadt"},
	"SEQ_CHOIKIN":        {"Holzfällerdorf", "Carver's Camp", "stadt"},
	"SEQ_OPERA":          {"Oper", "Opera", "stadt"},
	"SEQ_ARAN":           {"Spielleute 1", "Minstrels 1", "stadt"},
	"SEQ_BICAL":          {"Spielleute 2", "Minstrels 2", "stadt"},
	"SEQ_GOBI3":          {"Spielleute 3", "Minstrels 3", "stadt"},
	"SEQ_ROCK":           {"Spielleute 4", "Minstrels 4", "stadt"},
	"SEQ_ASIA":           {"Fernöstlich", "Far Eastern", "stadt"},
	"SEQ_SEIYOU":         {"Westlich", "Western", "stadt"},
	"SEQ_TOYO":           {"Östlich", "Eastern", "dungeon"},
	"SEQ_YADO":           {"Gasthaus", "Inn", "stadt"},
	// caves, ruins, forests
	"SEQ_FIRST_DAN": {"Erste Höhle", "First dungeon", "dungeon"},
	"SEQ_AYAKASHI1": {"Spuk 1 (Verlassene Mine)", "Haunting 1 (Abandoned Mine)", "dungeon"},
	"SEQ_AYAKASHI2": {"Spuk 2 (Verlassene Mine)", "Haunting 2 (Abandoned Mine)", "dungeon"},
	"SEQ_JINKOU":    {"Uralte Anlage", "Ancient machine", "dungeon"},
	"SEQ_ISEKI":     {"Ruinen", "Ruins", "dungeon"},
	"SEQ_KAKUSHIN":  {"Herz der Ruinen", "Heart of the ruins", "dungeon"},
	"SEQ_MORI":      {"Wald", "Forest", "dungeon"},
	"SEQ_YUKIYAMA":  {"Schneeberg", "Snowy mountain", "dungeon"},
	"SEQ_BANRI":     {"Endloser Wall", "Endless Wall", "dungeon"},
	"SEQ_APOLO":     {"Apollo", "Apollo", "dungeon"},
	"SEQ_TOAPOLO":   {"Weg zum Apollo", "Road to Apollo", "dungeon"},
	"SEQ_TRANING":   {"Trainingsgelände", "Training grounds", "dungeon"},
	"SEQ_SPADE":     {"Pik", "Spade", "dungeon"},
	// moods and events
	"SEQ_KAIWA":    {"Gespräch", "Conversation", "story"},
	"SEQ_IKARI":    {"Zorn", "Anger", "story"},
	"SEQ_KANASHII": {"Trauer", "Sorrow", "story"},
	"SEQ_HONOBONO": {"Gemütlich", "Cosy", "story"},
	"SEQ_KINPAKU1": {"Spannung 1", "Tension 1", "story"},
	"SEQ_KINPAKU2": {"Spannung 2", "Tension 2", "story"},
	"SEQ_KINPAKU3": {"Spannung 3", "Tension 3", "story"},
	"SEQ_IKUZO":    {"Aufbruch", "Setting out", "story"},
	"SEQ_ECLIPSE":  {"Tiefe Finsternis", "Grave Eclipse", "story"},
	"SEQ_HART":     {"Herz", "Heart", "story"},
	"SEQ_YUUHI":    {"Abendrot", "Sunset", "story"},
	"SEQ_UTIL":     {"Kurzes Stück", "Short piece", "story"},
	// jingles
	"SEQ_SHORI":      {"Sieg", "Victory", "jingle"},
	"SEQ_MAKE":       {"Niederlage", "Defeat", "jingle"},
	"SEQ_DJINN_SETS": {"Dschinn verbündet", "Djinni set", "jingle"},
	"SEQ_NAKAMA":     {"Neuer Gefährte", "New companion", "jingle"},
	"SEQ_CLEAR":      {"Geschafft", "Cleared", "jingle"},
	"SEQ_DAIJI":      {"Wichtiges Item", "Important item", "jingle"},
	"SEQ_DOKUKESHI":  {"Heilung", "Healing", "jingle"},
	"SEQ_GETJIN":     {"Dschinn erhalten", "Djinni obtained", "jingle"},
	"SEQ_SAVE":       {"Speichern", "Saving", "jingle"},
	"SEQ_AKUMA":      {"Fluch", "Curse", "jingle"},
	"SEQ_LEVEL":      {"Stufenaufstieg", "Level up", "jingle"},
	"SEQ_FAN1":       {"Fanfare 1", "Fanfare 1", "jingle"},
	"SEQ_FAN2":       {"Fanfare 2", "Fanfare 2", "jingle"},
	"SEQ_FAN3":       {"Fanfare 3", "Fanfare 3", "jingle"},
	"SEQ_MAINJ":      {"Hauptthema (kurz)", "Main theme (short)", "jingle"},
	"SEQ_MAINJ2":     {"Hauptthema (kurz) 2", "Main theme (short) 2", "jingle"},
	"SEQ_ENDJ":       {"Schluss", "Ending", "jingle"},
	"SEQ_YUMEYADO":   {"Traumblatt (Nacht im Gasthaus)", "Dream Leaf (night at the inn)", "jingle"},
}

// musikNameOf: a piece's name in words; unknown pieces "Stück <nr>" in the
// group "andere".
func musikNameOf(nr int, seq string) musikName {
	if m, ok := musikNamen[seq]; ok {
		return m
	}
	return musikName{fmt.Sprintf("Stück %d", nr), fmt.Sprintf("Piece %d", nr), "andere"}
}
