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
	Art      string  `json:"art"` // kamera, folgen, abstand, hoehe, drehen, zurueck, sagen, blick, blase, warten, gehen, richtung, musik, ortsmusik, musikaus, merker
	X        float64 `json:"x,omitempty"`
	Y        float64 `json:"y,omitempty"`
	Z        float64 `json:"z,omitempty"`
	Wert     float64 `json:"wert,omitempty"`     // distance (1 = as usual), degrees away from the usual view, or a direction (richtung: 0 north, 90 east)
	Zugleich bool    `json:"zugleich,omitempty"` // a camera, walking or turning step: the next step starts at once
	Dauer    int     `json:"dauer,omitempty"`    // frames (60 a second); musik: fading in
	Wer      string  `json:"wer,omitempty"`      // a person of the place ("" the person talked to, "matthew", "gruppe1".."gruppe3")
	Wen      string  `json:"wen,omitempty"`      // whom (for blick)
	Blase    int     `json:"blase,omitempty"`    // bubble number
	Musik    int     `json:"musik,omitempty"`    // musik: piece of the sound archive
	Merker   int     `json:"merker,omitempty"`   // merker: the story flag
	Loeschen bool    `json:"loeschen,omitempty"` // merker: clear it instead of setting it
	Text     string  `json:"text,omitempty"`
	Tr       trMap   `json:"tr,omitempty"`
}

// sceneScript makes a scene's commands. who gives the character number of
// a step's person, msg a message's number, hcell the floor at x, z.
func (r *ROM) sceneScript(steps []SzeneSchritt, self int, who func(string) (int, error), msg func(langText) int, hcell func(x, z float64) float64) ([]byte, error) {
	var b []byte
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
			p, err := person(s.Wer)
			if err != nil {
				return nil, err
			}
			cmd(0x17, 0xffffffff, p, 0x2000000|uint32(msg(r.lt(s.Text, s.Tr["text"]))))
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
			y := s.Y
			if hcell != nil {
				y += hcell(s.X, s.Z)
			}
			cmd(0x19, wait(s), p, fx(s.X), fx(y), fx(s.Z), 0, 0)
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
	cmd(0) // the end (op 0; the game's own scripts end so)
	return b, nil
}
