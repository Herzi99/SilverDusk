package main

// Scenes: what the game's cutscenes do, made from the mod's own steps. A
// scene is a script of the game's 32-byte commands (u32 opcode, seven u32
// words), as the game's own scenes are (711 of them, read from the area
// overlays): the camera moves, people walk, turn and speak. The person's
// talk callback hands it to the game's script routine (engineFns.RunScript,
// what an event row's action 3 does with the overlay's script).
//
// The camera commands, as the game's scenes use them (seen in the game in
// Tüftlers Laden, area 23): the first word says whether the script waits
// until the move is done (-1) or goes on at once (0), so moves that should
// run together are written with 0 and the last of them with -1.
//
//	0x31 (w, x, y, z, 0, frames, 1)   camera looks at a point (fx32)
//	0x32 (w, who, 0, 0, 0, frames, 1) camera follows a person
//	0x33 (w, v, frames, 1)            how steeply it looks down (0x2000 the
//	                                  usual; 0x3555 almost straight down,
//	                                  0x1000 a turn of about 22.5 degrees)
//	0x34 (w, v, frames, 1)            turn round the point (fx32 degrees,
//	                                  0 the usual)
//	0x36 (w, v, frames, 1)            distance (0x11e9f the usual, what the
//	                                  game's scenes go back to)
//	0x30 (w, frames, 1)               camera back to the area's own
//	0x17 (-1, who, 0x2000000|msg)     who says a message of the area
//	0x1e (-1, who, whom)              who turns to whom
//	0x16 (-1, who, bubble)            a bubble over who (1 !, 2 ?, 3 heart,
//	                                  4 angry, 5 idea, 6 furious, 7 …, 8 happy,
//	                                  9 sad, 10 grumpy, 11 worried, 12 laughs,
//	                                  13 embarrassed, 14 grins)
//	0x01 (frames)                     wait
//	0x00                              the end (a command of zeros: the
//	                                  routine finishes the scene there;
//	                                  other words run on into what follows)
//	0x27 (-1, 0, frames)              fade the screen in (a scene on entering
//	                                  starts with it, as the game's do)
//	0x19 (w, who, x, y, z, 0, 0)      who walks to a point (fx32; the last
//	                                  word 0x10 makes it an offset, else an
//	                                  actor number to walk to)
//	0x1d (w, who, dir)                who turns to a direction (0 south,
//	                                  0x4000 east)
//	0x61 (0, piece, volume, 0, frames) music: a piece of the sound archive
//	                                  (-1 the area's own), volume 0x7f the
//	                                  usual, faded in over frames
//	0x66 (0, frames)                  the music fades out
//	0x5f (0, flag) / 0x60 (0, flag)   a story flag is set / cleared
//
// (The script routine is ovl0 0x216504c (EU): a jump table of 0x6d commands
// at 0x21658e6; music 0x61 calls arm9 0x20034d4, and with -1 it plays what
// the save's area and entrance call for.)
//
// Who: 0–7 are the party in walking order (0 the leader, Matthew), 8–31
// the actor slots of the people tables, 100 and more a character number.
//
// A camera step that comes first sets the other values to the usual ones,
// since the game's camera has none of its own in a script; a scene that
// moved the camera and does not bring it back ends with 0x30.

import (
	"errors"
	"math"
	"strings"
)

// SzeneSchritt is one step of a scene.
type SzeneSchritt struct {
	Art      string   `json:"art"` // kamera, folgen, abstand, hoehe, drehen, zurueck, sagen, blick, blase, warten, gehen, richtung, musik, ortsmusik, musikaus, merker, wirbel
	X        float64  `json:"x,omitempty"`
	Y        float64  `json:"y,omitempty"`
	Z        float64  `json:"z,omitempty"`
	Wert     float64  `json:"wert,omitempty"`     // distance (1 = as usual), degrees away from the usual view, or a direction (richtung: 0 north, 90 east)
	Zugleich bool     `json:"zugleich,omitempty"` // a camera, walking or turning step: the next step starts at once
	Dauer    int      `json:"dauer,omitempty"`    // frames (60 a second); musik: fading in
	Wer      string   `json:"wer,omitempty"`      // a person of the place ("" the person talked to, "matthew", "gruppe1".."gruppe3")
	Wen      string   `json:"wen,omitempty"`      // whom (for blick)
	Blase    int      `json:"blase,omitempty"`    // bubble number
	Musik    int      `json:"musik,omitempty"`    // musik: piece of the sound archive
	Merker   int      `json:"merker,omitempty"`   // merker: the story flag
	Loeschen bool     `json:"loeschen,omitempty"` // merker: clear it instead of setting it
	Stil     string   `json:"stil,omitempty"`     // sagen: the speech window (sceneStyles)
	Lage     string   `json:"lage,omitempty"`     // sagen: where the window stands ("" by the speaker, oben, links, rechts)
	Anim     string   `json:"anim,omitempty"`     // anim: the animation's name in the person's model (STAND, YES, NO, BOW, …)
	Modus    string   `json:"modus,omitempty"`    // anim: "" once, then standing again; "halten" stays at the last picture; "wiederholen" over and over
	Dir      *float64 `json:"dir,omitempty"`      // platz: facing afterwards (degrees, 0 north)
	Farbe    string   `json:"farbe,omitempty"`    // blitz: "weiss" (default), "rot", "schwarz"
	Wirbel   string   `json:"wirbel,omitempty"`   // wirbel: the vortex's id (the builder's; the build uses Merker and Loeschen)
	// gegenstand: the item the party gets (the game's number; with
	// GegenstandNeu one of the project's own items, by its id)
	Gegenstand    int    `json:"gegenstand,omitempty"`
	GegenstandNeu string `json:"gegenstandNeu,omitempty"`
	// gehen: the points of a way the person walks through before X, Z
	// (x, z each), in order
	Weg [][2]float64 `json:"weg,omitempty"`
	// erscheinen: people who come into the place for the scene (they
	// replace those of an earlier erscheinen); verschwinden takes them away
	Figuren []SzeneFigur `json:"figuren,omitempty"`
	Text    string       `json:"text,omitempty"`
	Tr      trMap        `json:"tr,omitempty"`
	// kampf: the boss whose battle starts (boss.go); kampf is filled in by
	// the build
	Boss  string      `json:"boss,omitempty"`
	kampf *szeneKampf `json:"-"`
}

// SzeneFigur is a person who appears for a scene (erscheinen): the game's
// list of scene actors (0x3b), one 24-byte row of a people table each.
type SzeneFigur struct {
	ID   string  `json:"id"`
	Char int     `json:"char"`
	X    float64 `json:"x"`
	Z    float64 `json:"z"`
	Dir  float64 `json:"dir"`
}

// sceneAnims: the animations the script command 0x14 knows by number (ovl0
// 0x21660a8 EU: a table of names, 0 for none); every other one is given by
// the address of its name.
var sceneAnims = []string{"", "STAND", "YES", "NO", "ENG_STAND", "ENG_ACT_PUSH", "ENG_ACT_PULL", "KI", "DO", "AI", "RAKU", "BIKU",
	"EVMOT_SPC1", "EVMOT_SPC2", "EVMOT_SPC3", "EVMOT_SPC4", "EVMOT_SPC5", "EVMOT_SPC6", "EVMOT_SPC7", "EVMOT_SPC8"}

// sceneRelTag marks a word of a scene that is an address in the data behind
// the scene's end (names of animations, lists of scene actors): the low 24
// bits are the offset behind the end command. sceneReloc writes the
// addresses once the scene's place in memory is known.
const sceneRelTag = 0xF5000000

// sceneReloc: the scene with its data addresses for a scene that starts at
// at. Only words of commands that take an address are looked at (0x14 the
// fourth, 0x3b the third).
func sceneReloc(sc []byte, at uint32) []byte {
	out := append([]byte(nil), sc...)
	end := -1
	for o := 0; o+32 <= len(out); o += 32 {
		if le.Uint32(out[o:]) == 0 {
			end = o + 32
			break
		}
	}
	if end < 0 {
		return out
	}
	for o := 0; o+32 <= end; o += 32 {
		var w int
		switch le.Uint32(out[o:]) {
		case 0x14:
			w = 12
		case 0x3b:
			w = 8
		default:
			continue
		}
		if v := le.Uint32(out[o+w:]); v&0xff000000 == sceneRelTag {
			le.PutUint32(out[o+w:], at+uint32(end)+v&0xffffff)
		}
	}
	return out
}

// sceneScript makes a scene's commands. who gives the character number of
// a step's person, msg a message's number, hcell the floor at x, z.
func (r *ROM) sceneScript(steps []SzeneSchritt, self int, who func(string) (int, error), msg func(langText) int, hcell func(x, z float64) float64) ([]byte, error) {
	var b, tail []byte
	actors := map[string]int{} // people who appeared for the scene (erscheinen)
	spawned := false
	data := func(d []byte) uint32 { // data behind the end; its tagged offset
		for len(tail)%4 != 0 {
			tail = append(tail, 0)
		}
		o := len(tail)
		tail = append(tail, d...)
		return sceneRelTag | uint32(o)
	}
	cmd := func(op uint32, args ...uint32) {
		c := make([]byte, 32)
		le.PutUint32(c, op)
		for i, a := range args {
			le.PutUint32(c[4+4*i:], a)
		}
		b = append(b, c...)
	}
	fx := func(v float64) uint32 { return uint32(int32(math.Round(v * 4096))) }
	frames := func(s SzeneSchritt) uint32 {
		if s.Dauer <= 0 {
			return 60
		}
		return uint32(s.Dauer)
	}
	person := func(name string) (uint32, error) {
		if strings.TrimSpace(name) == "" {
			return uint32(self), nil
		}
		if name == "matthew" {
			return 0, nil
		}
		// the party behind the leader, in walking order (actors 1–3)
		if strings.HasPrefix(name, "gruppe") {
			if k := name[len("gruppe"):]; len(k) == 1 && k[0] >= '1' && k[0] <= '3' {
				return uint32(k[0] - '0'), nil
			}
		}
		if c, ok := actors[name]; ok {
			return uint32(c), nil
		}
		n, err := who(name)
		return uint32(n), err
	}
	const (
		usualDist  = 0x11e9f // 0x36
		usualSteep = 0x2000  // 0x33
	)
	deg := func(v float64) uint32 { return uint32(int32(math.Round(v * 4096))) }
	// wait: the first word of a step that may run together with the next
	wait := func(s SzeneSchritt) uint32 {
		if s.Zugleich {
			return 0
		}
		return 0xffffffff
	}
	camUsed, camBack := false, false
	camera := func(s SzeneSchritt) uint32 { // the wait word; the usual values first
		if !camUsed {
			camUsed = true
			if s.Art != "kamera" && s.Art != "folgen" && s.Art != "zurueck" {
				cmd(0x32, 0, 0, 0, 0, 0, 0, 1) // looks at Matthew
			}
			if s.Art != "hoehe" {
				cmd(0x33, 0, usualSteep, 0, 1)
			}
			if s.Art != "drehen" {
				cmd(0x34, 0, 0, 0, 1)
			}
			if s.Art != "abstand" {
				cmd(0x36, 0, usualDist, 0, 1)
			}
		}
		camBack = s.Art == "zurueck"
		if s.Zugleich {
			return 0
		}
		return 0xffffffff
	}
	for _, s := range steps {
		switch s.Art {
		case "kamera":
			y := s.Y
			if hcell != nil {
				y += hcell(s.X, s.Z)
			}
			w := camera(s)
			cmd(0x31, w, fx(s.X), fx(y), fx(s.Z), 0, frames(s), 1)
		case "folgen":
			p, err := person(s.Wer)
			if err != nil {
				return nil, err
			}
			w := camera(s)
			cmd(0x32, w, p, 0, 0, 0, frames(s), 1)
		case "abstand":
			v := s.Wert
			if v <= 0 {
				v = 1
			}
			w := camera(s)
			cmd(0x36, w, uint32(math.Round(v*usualDist)), frames(s), 1)
		case "hoehe":
			v := s.Wert
			if v <= 0 {
				v = 45
			}
			w := camera(s)
			cmd(0x33, w, uint32(math.Round(math.Min(v, 85)/22.5*0x1000)), frames(s), 1)
		case "drehen":
			w := camera(s)
			cmd(0x34, w, deg(s.Wert), frames(s), 1)
		case "zurueck":
			if !camUsed {
				continue
			}
			w := camera(s)
			cmd(0x30, w, frames(s), 1)
		case "sagen":
			if strings.TrimSpace(s.Text) == "" {
				continue
			}
			p := uint32(0xffffffff) // the narrator: no one speaks (window style 9)
			if s.Wer != "erzaehler" {
				var err error
				if p, err = person(s.Wer); err != nil {
					return nil, err
				}
			}
			fl, err := sceneLage(s.Lage)
			if err != nil {
				return nil, err
			}
			t, err := styled(r.lt(s.Text, s.Tr["text"]), s.Stil)
			if err != nil {
				return nil, err
			}
			cmd(0x17, 0xffffffff, p, 0x2000000|uint32(msg(t)), fl)
		case "blick":
			p, err := person(s.Wer)
			if err != nil {
				return nil, err
			}
			q, err := person(s.Wen)
			if err != nil {
				return nil, err
			}
			cmd(0x1e, 0xffffffff, p, q)
		case "blase":
			p, err := person(s.Wer)
			if err != nil {
				return nil, err
			}
			cmd(0x16, 0xffffffff, p, uint32(s.Blase))
		case "warten":
			cmd(0x01, frames(s))
		case "gehen":
			p, err := person(s.Wer)
			if err != nil {
				return nil, err
			}
			at := func(x, z float64) uint32 {
				y := s.Y
				if hcell != nil {
					y += hcell(x, z)
				}
				return fx(y)
			}
			// a way: one walk to each of its points, and the script waits
			// at each until the person is there, so the walks follow one
			// another. Only the first part starts together with a step
			// before that goes on at once (Zugleich), and the step after a
			// way marked Zugleich starts with its last part, from the last
			// point to the target.
			for _, q := range s.Weg {
				cmd(0x19, 0xffffffff, p, fx(q[0]), at(q[0], q[1]), fx(q[1]), 0, 0)
			}
			cmd(0x19, wait(s), p, fx(s.X), at(s.X, s.Z), fx(s.Z), 0, 0)
		case "richtung":
			p, err := person(s.Wer)
			if err != nil {
				return nil, err
			}
			cmd(0x1d, wait(s), p, planGameDir(s.Wert))
		case "musik", "ortsmusik":
			piece := uint32(0xffffffff) // the area's own
			if s.Art == "musik" {
				if s.Musik < 0 || s.Musik > 0xffff {
					return nil, errors.New("scene: no such piece of music")
				}
				piece = uint32(s.Musik)
			}
			cmd(0x61, 0, piece, 0x7f, 0, uint32(max(s.Dauer, 0)))
		case "musikaus":
			cmd(0x66, 0, frames(s))
		case "merker":
			if s.Merker <= 0 || s.Merker >= 0x2000 {
				return nil, errors.New("scene: bad story flag")
			}
			op := uint32(0x5f)
			if s.Loeschen {
				op = 0x60
			}
			cmd(op, 0, uint32(s.Merker))
		case "anim":
			p, err := person(s.Wer)
			if err != nil {
				return nil, err
			}
			a := strings.ToUpper(strings.TrimSpace(s.Anim))
			if a == "" || len(a) > 31 {
				return nil, errors.New("scene: an animation without a name")
			}
			name := uint32(0)
			for i, n := range sceneAnims {
				if n == a && i > 0 {
					name = uint32(i)
				}
			}
			if name == 0 {
				name = data(append([]byte(a), 0))
			}
			fl := uint32(0) // once, then STAND again
			switch s.Modus {
			case "wiederholen":
				fl = 1
			case "halten":
				fl = 2
			}
			cmd(0x14, wait(s), p, name, fl)
		case "platz":
			p, err := person(s.Wer)
			if err != nil {
				return nil, err
			}
			y := s.Y
			if hcell != nil {
				y += hcell(s.X, s.Z)
			}
			cmd(0x1c, 0, p, fx(s.X), fx(y), fx(s.Z), 0, 0)
			if s.Dir != nil {
				cmd(0x1d, 0, p, planGameDir(*s.Dir))
			}
		case "abblenden":
			cmd(0x28, wait(s), 0, frames(s))
		case "aufblenden":
			cmd(0x27, wait(s), 0, frames(s))
		case "gegenstand":
			// the game's command for an item someone gives or the party
			// finds: "Matthew erhält …" with the item held up (0x56: -1,
			// -1, item, story flag, 0 for an item, 1 for coins)
			if s.Gegenstand <= 0 || s.Gegenstand >= itemCount {
				return nil, errors.New("scene: no such item")
			}
			if s.Merker < 0 || s.Merker >= 0x2000 {
				return nil, errors.New("scene: bad story flag")
			}
			cmd(0x56, 0xffffffff, 0xffffffff, uint32(s.Gegenstand), uint32(s.Merker), 0)
		case "muenzen":
			if s.Wert <= 0 || s.Wert > 99999 {
				return nil, errors.New("scene: bad number of coins")
			}
			cmd(0x56, 0xffffffff, 0xffffffff, uint32(s.Wert), uint32(s.Merker), 1)
		case "wirbel": // a Psynergy Vortex comes or goes (wirbel.go)
			cs, err := vortexStepCmds(s)
			if err != nil {
				return nil, err
			}
			for _, c := range cs {
				cmd(c[0], c[1:]...)
			}
		case "erscheinen", "verschwinden":
			// one list of scene actors at a time: a new one takes the
			// people of the one before away (0x3b, ovl0 0x2166bae)
			var rows []byte
			for k := range actors {
				delete(actors, k)
			}
			if s.Art == "erscheinen" {
				for _, f := range s.Figuren {
					if f.Char < 8 || f.Char >= 0xffff || f.ID == "" {
						return nil, errors.New("scene: a person without a character")
					}
					y := 0.0
					if hcell != nil {
						y = hcell(f.X, f.Z)
					}
					row := make([]byte, 24)
					le.PutUint32(row[0:], uint32(f.Char))
					le.PutUint32(row[8:], fx(f.X))
					le.PutUint32(row[12:], fx(y))
					le.PutUint32(row[16:], fx(f.Z))
					le.PutUint32(row[20:], planGameDir(f.Dir)|0x10000)
					rows = append(rows, row...)
					actors[f.ID] = f.Char
				}
			}
			if s.Art == "verschwinden" && !spawned {
				continue
			}
			spawned = len(rows) > 0
			term := make([]byte, 24)
			le.PutUint32(term, 0xffff)
			cmd(0x3b, 0, data(append(rows, term...)))
		case "kampf": // a boss battle (boss.go)
			if s.kampf == nil {
				return nil, errors.New("scene: a battle against a boss that is not there")
			}
			b = append(b, kampfScript(s.kampf)...)
		default:
			return nil, errors.New("unknown step of a scene: " + s.Art)
		}
	}
	if len(b) == 0 {
		return nil, errors.New("an empty scene")
	}
	if camUsed && !camBack {
		cmd(0x30, 0xffffffff, 30, 1)
	}
	if spawned { // the people of the scene go again
		term := make([]byte, 24)
		le.PutUint32(term, 0xffff)
		cmd(0x3b, 0, data(term))
	}
	cmd(0) // the end (op 0; the game's own scripts end so)
	for len(tail)%4 != 0 {
		tail = append(tail, 0)
	}
	return append(b, tail...), nil
}

// sceneStyles: the speech windows of the game, chosen by the code {F015}
// and one character at the start of a message (seen in the game, Tüftlers
// Laden; the style holds for the boxes after {F001} too).
var sceneStyles = map[string]string{
	"":          "",
	"normal":    "0",
	"schreien":  "1", // jagged: shouting, anger, fright
	"stein":     "2", // a stone tablet
	"schild":    "3", // a wooden sign
	"dunkel":    "4", // a dark bubble (night, mystery)
	"stimme":    "5", // no window, the text on the upper screen (a voice from above)
	"kasten":    "7", // a teal box (descriptions)
	"leise":     "8", // a pale bubble (whispering, memories)
	"pergament": "9", // a big sheet of parchment (stories, chronicles)
	"gold":      "<", // a gold framed box (messages of the game)
	"brief":     "=", // a letter
	"geist":     ">", // a glowing bubble with purple writing (spirits, thoughts)
	"gross":     "@", // a big window with the speaker's picture
	"band":      "A", // the text on a dark band (telepathy)
}

// sceneLage: the window's place, the speech command's fourth word.
func sceneLage(l string) (uint32, error) {
	switch l {
	case "":
		return 0, nil
	case "oben":
		return 2, nil
	case "links":
		return 4, nil
	case "rechts":
		return 6, nil
	}
	return 0, errors.New("scene: unknown place of the speech window")
}

// styled: the text with the code of its window style in front.
func styled(t langText, stil string) (langText, error) {
	c, ok := sceneStyles[stil]
	if !ok {
		return nil, errors.New("scene: unknown speech window " + stil)
	}
	if c == "" || c == "0" {
		return t, nil
	}
	out := langText{}
	for k, v := range t {
		out[k] = "{F015}" + c + v
	}
	return out, nil
}
