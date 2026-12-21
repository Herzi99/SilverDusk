package main

// The story builder (Story-Baukasten): scenes of the mod's story, each in
// one place (a town or room of the project, or one of Dark Dawn's own places),
// with the people who take part, where they stand when the scene starts, and
// a list of steps (szene.go). The build turns every story scene into what
// the places already have: a scene on entering a Dark Dawn place, a trigger
// (ausloeser.go) or the scene of a person who is talked to.
//
// A story scene starts with „Kamera-Szene Start“: the screen may fade out,
// the people of the scene who are not in the place come into it (the game's
// list of scene actors, 0x3b), everyone else of the scene is put on their
// starting spot and turned, and the screen fades in again. It ends with
// „Kamera-Szene Ende“: the camera goes back to the party (with a fade if
// chosen) and the scene's people leave the place again.
//
// Every scene has a story flag (Merker) that is set when it has played, so
// that a scene can wait for another one (Nach). A trigger or a scene on
// entering gets a second flag of its own (AusMerker), the one the trigger
// keeps while it waits.

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// StorySzene is one scene of the story.
type StorySzene struct {
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
	// Ort: "dd:<area>" for one of Dark Dawn's places, "stadt:<name>" for a
	// town or room of the project
	Ort   string     `json:"ort"`
	Start StoryStart `json:"start"`
	// Merker: set when the scene has played (for scenes that wait for it)
	Merker int `json:"merker,omitempty"`
	// AusMerker: the flag of the scene's trigger (or its scene on entering)
	AusMerker   int            `json:"ausMerker,omitempty"`
	KameraStart StoryKamera    `json:"kameraStart,omitempty"`
	KameraEnde  StoryKamera    `json:"kameraEnde,omitempty"`
	Figuren     []StoryFigur   `json:"figuren,omitempty"`
	Szene       []SzeneSchritt `json:"szene,omitempty"`
	// Zusammenfassung: the recap of the load screen once the scene has
	// played (zusammenfassung.go)
	Zusammenfassung *Zusammenfassung `json:"zusammenfassung,omitempty"`
	// Aus: the scene is not built (kept in the project)
	Aus bool `json:"aus,omitempty"`
}

// StoryStart says when a scene plays.
type StoryStart struct {
	// Art: "betreten" (when the party comes into the place), "zone" (when
	// it walks into the circle X, Z, Radius) or "figur" (when Figur, a
	// person of the project in that place, is talked to)
	Art    string  `json:"art"`
	X      float64 `json:"x,omitempty"`
	Z      float64 `json:"z,omitempty"`
	Radius float64 `json:"radius,omitempty"`
	Figur  string  `json:"figur,omitempty"`
	// Modus: "einmal" (the default) or "immer"
	Modus string `json:"modus,omitempty"`
	// Nach: the scene plays only after this one (its id)
	Nach string `json:"nach,omitempty"`
	// Bedingung: only while this story flag is set (BedingungAus: clear)
	Bedingung    int  `json:"bedingung,omitempty"`
	BedingungAus bool `json:"bedingungAus,omitempty"`
}

// StoryKamera: the start or the end of the camera scene.
type StoryKamera struct {
	Abblenden bool `json:"abblenden,omitempty"` // fade out and in around it
	Dauer     int  `json:"dauer,omitempty"`     // frames of the fade or the camera's way back (0: 20 / 30)
	// the camera's first point (start only; Kamera: whether it is set)
	Kamera bool    `json:"kamera,omitempty"`
	X      float64 `json:"x,omitempty"`
	Z      float64 `json:"z,omitempty"`
}

// StoryFigur is a person of a scene.
type StoryFigur struct {
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
	// Wer: who it is: "matthew", "gruppe1".."gruppe3", a person of the place
	// ("c354" for one of Dark Dawn's, or the id of one of the project) or ""
	// for one who comes into the place only for the scene (Char or Design)
	Wer    string  `json:"wer,omitempty"`
	Char   int     `json:"char,omitempty"`
	Design string  `json:"design,omitempty"`
	X      float64 `json:"x"`
	Z      float64 `json:"z"`
	Dir    float64 `json:"dir"`
	// Fest: the person stays where the place has them (not moved at the start)
	Fest bool `json:"fest,omitempty"`
}

func (s *StorySzene) label() string {
	if strings.TrimSpace(s.Name) != "" {
		return s.Name
	}
	return s.ID
}

// who: the name a scene step uses for the person (its Wer, or its own id
// for people who come only for the scene).
func (f *StoryFigur) who() string {
	if f.Wer != "" {
		return f.Wer
	}
	return f.ID
}

// steps: the scene's steps with its start and end.
func (s *StorySzene) steps() ([]SzeneSchritt, error) {
	var out []SzeneSchritt
	ks, ke := s.KameraStart, s.KameraEnde
	fade := func(st StoryKamera) int {
		if st.Dauer > 0 {
			return st.Dauer
		}
		return 20
	}
	if ks.Abblenden {
		out = append(out, SzeneSchritt{Art: "abblenden", Dauer: fade(ks)})
	}
	var guests []SzeneFigur
	alias := map[string]string{} // figure id -> the name steps use
	for _, f := range s.Figuren {
		alias[f.ID] = f.who()
		if f.Wer == "" {
			if f.Char < 8 {
				return nil, fmt.Errorf("Figur %q ohne Aussehen", f.Name)
			}
			guests = append(guests, SzeneFigur{ID: f.ID, Char: f.Char, X: f.X, Z: f.Z, Dir: f.Dir})
		}
	}
	if len(guests) > 0 {
		out = append(out, SzeneSchritt{Art: "erscheinen", Figuren: guests})
	}
	for _, f := range s.Figuren {
		if f.Wer == "" || f.Fest {
			continue
		}
		d := f.Dir
		out = append(out, SzeneSchritt{Art: "platz", Wer: f.Wer, X: f.X, Z: f.Z, Dir: &d})
	}
	if ks.Kamera {
		out = append(out, SzeneSchritt{Art: "kamera", X: ks.X, Z: ks.Z, Dauer: 1})
	}
	if ks.Abblenden {
		out = append(out, SzeneSchritt{Art: "aufblenden", Dauer: fade(ks)})
	}
	for _, st := range s.Szene {
		// steps name the scene's people by their figure id
		if a, ok := alias[st.Wer]; ok {
			st.Wer = a
		}
		if a, ok := alias[st.Wen]; ok {
			st.Wen = a
		}
		out = append(out, st)
	}
	back := ke.Dauer
	if back <= 0 {
		back = 30
	}
	if ke.Abblenden {
		out = append(out, SzeneSchritt{Art: "abblenden", Dauer: fade(ke)},
			SzeneSchritt{Art: "verschwinden"},
			SzeneSchritt{Art: "zurueck", Dauer: 1},
			SzeneSchritt{Art: "aufblenden", Dauer: fade(ke)})
	} else {
		out = append(out, SzeneSchritt{Art: "zurueck", Dauer: back})
	}
	if s.Merker > 0 && s.Merker < 0x2000 {
		out = append(out, SzeneSchritt{Art: "merker", Merker: s.Merker})
	}
	return out, nil
}

// applyStory puts the story's scenes into the places (before the towns and
// Dark Dawn's places are built; own characters have their numbers then).
// test: the id of a scene that plays as soon as a saved game is loaded in
// its place (szenentest.go), with mark a no-op command that keeps the test
// ROM's code apart from the mod's own.
func (pr *Projekt) applyStory(test string, logf func(string, ...any)) error {
	byID := map[string]*StorySzene{}
	for i := range pr.Story {
		byID[pr.Story[i].ID] = &pr.Story[i]
	}
	designChar := map[string]int{}
	for _, c := range pr.Staedte {
		for _, f := range c.Figuren {
			if f.Design != "" && f.Char > 0 {
				designChar[f.Design] = f.Char
			}
		}
	}
	for _, o := range pr.DDOrte {
		for _, f := range o.Figuren {
			if f.Design != "" && f.Char > 0 {
				designChar[f.Design] = f.Char
			}
		}
	}
	for _, s := range pr.storyDesignChars {
		for k, v := range s {
			designChar[k] = v
		}
	}
	n := 0
	for i := range pr.Story {
		s := &pr.Story[i]
		if s.Aus && s.ID != test {
			continue
		}
		for k := range s.Figuren {
			f := &s.Figuren[k]
			if f.Wer == "" && f.Design != "" {
				c, ok := designChar[f.Design]
				if !ok {
					return fmt.Errorf("Szene %q: eigene Figur %q nicht gebaut", s.label(), f.Design)
				}
				f.Char = c
			}
		}
		steps, err := s.steps()
		if err != nil {
			return fmt.Errorf("Szene %q: %v", s.label(), err)
		}
		st := s.Start
		cond, condAus := st.Bedingung, st.BedingungAus
		if st.Nach != "" {
			p, ok := byID[st.Nach]
			if !ok {
				return fmt.Errorf("Szene %q: die Szene davor gibt es nicht", s.label())
			}
			if p.Merker <= 0 {
				return fmt.Errorf("Szene %q: die Szene davor hat keinen Merker", s.label())
			}
			cond, condAus = p.Merker, false
		}
		if s.ID == test {
			// the test: an every-time trigger around the party's start
			x, z := storyTestSpot(pr.storyStartSpot(s))
			steps = append([]SzeneSchritt{{Art: "warten", Dauer: 1}}, steps...)
			st = StoryStart{Art: "zone", X: x, Z: z, Radius: 0.5, Modus: trigOnLoad}
			cond = 0
		}
		flag := s.AusMerker
		if flag <= 0 || flag >= 0x2000 {
			flag = s.Merker
		}
		trig := func(x, z, r float64, fig string) Ausloeser {
			a := Ausloeser{ID: s.label(), X: x, Z: z, Radius: r, Figur: fig, Modus: st.Modus, Merker: flag, Bedingung: cond, BedingungAus: condAus, Szene: steps}
			if a.Modus != "immer" && a.Modus != trigOnLoad {
				a.Modus = "einmal"
			}
			return a
		}
		switch {
		case strings.HasPrefix(s.Ort, ddPrefix):
			if _, err := strconv.Atoi(s.Ort[len(ddPrefix):]); err != nil {
				return fmt.Errorf("Szene %q: unbekannter Ort %q", s.label(), s.Ort)
			}
			o := DDOrt{Ort: s.Ort}
			switch st.Art {
			case "betreten":
				o.Szene = steps
				if st.Modus != "immer" {
					o.SzeneMerker = flag
				}
				o.SzeneNach, o.SzeneNachAus = cond, condAus
			case "zone":
				o.Ausloeser = []Ausloeser{trig(st.X, st.Z, st.Radius, "")}
			case "figur":
				if err := pr.storyTalk(s, steps, cond, condAus); err != nil {
					return err
				}
				n++
				continue
			default:
				return fmt.Errorf("Szene %q: kein Start", s.label())
			}
			pr.DDOrte = append(pr.DDOrte, o)
		case strings.HasPrefix(s.Ort, "stadt:"):
			c := pr.town(s.Ort)
			if c == nil {
				return fmt.Errorf("Szene %q: die Stadt %q gibt es nicht", s.label(), strings.TrimPrefix(s.Ort, "stadt:"))
			}
			switch st.Art {
			case "betreten":
				// a trigger on every arrival mark: the party stands in it
				// when it comes in
				k := 0
				for _, m := range c.Marken {
					if m.Typ == "eingang" {
						c.Ausloeser = append(c.Ausloeser, trig(m.X, m.Z, 0.8, ""))
						k++
					}
				}
				if k == 0 {
					return fmt.Errorf("Szene %q: %s hat keinen Eingang", s.label(), c.Name)
				}
			case "zone":
				c.Ausloeser = append(c.Ausloeser, trig(st.X, st.Z, st.Radius, ""))
			case "figur":
				if err := pr.storyTalk(s, steps, cond, condAus); err != nil {
					return err
				}
			default:
				return fmt.Errorf("Szene %q: kein Start", s.label())
			}
		default:
			return fmt.Errorf("Szene %q: kein Ort", s.label())
		}
		n++
	}
	if n > 0 {
		logf("Story: %d Szenen", n)
	}
	return nil
}

// storyTalk: a scene that plays when a person of the project is talked to.
func (pr *Projekt) storyTalk(s *StorySzene, steps []SzeneSchritt, cond int, condAus bool) error {
	if cond != 0 {
		return fmt.Errorf("Szene %q: ein Gespräch kann nicht auf eine andere Szene warten; nimm „Zone“ um die Figur", s.label())
	}
	var figs []PlanFigur
	if c := pr.town(s.Ort); c != nil {
		figs = c.Figuren
	} else {
		for i := range pr.DDOrte {
			if pr.DDOrte[i].Ort == s.Ort {
				for k := range pr.DDOrte[i].Figuren {
					if pr.DDOrte[i].Figuren[k].ID == s.Start.Figur {
						figs = pr.DDOrte[i].Figuren
					}
				}
			}
		}
	}
	for k := range figs {
		if figs[k].ID == s.Start.Figur {
			figs[k].Szene = steps
			return nil
		}
	}
	return fmt.Errorf("Szene %q: die Figur zum Ansprechen gibt es dort nicht", s.label())
}

// town: the town or room of an Ort "stadt:<name>".
func (pr *Projekt) town(ort string) *Plan {
	if !strings.HasPrefix(ort, "stadt:") {
		return nil
	}
	name := strings.TrimPrefix(ort, "stadt:")
	for i := range pr.Staedte {
		if pr.Staedte[i].Name == name {
			return &pr.Staedte[i]
		}
	}
	return nil
}

// storyStartSpot: where the party stands when the scene starts (Matthew's
// spot in the scene, else the trigger's middle).
func (pr *Projekt) storyStartSpot(s *StorySzene) (float64, float64) {
	for _, f := range s.Figuren {
		if f.Wer == "matthew" {
			return f.X, f.Z
		}
	}
	if s.Start.Art == "zone" {
		return s.Start.X, s.Start.Z
	}
	if c := pr.town(s.Ort); c != nil {
		for _, m := range c.Marken {
			if m.Typ == "eingang" {
				return m.X, m.Z
			}
		}
	}
	for _, f := range s.Figuren {
		return f.X, f.Z
	}
	return 0, 0
}

// storyTestSpot: the middle of the cell of a spot (the test's saved game
// puts the party there, its trigger is that one cell).
func storyTestSpot(x, z float64) (float64, float64) {
	return math.Floor(x) + 0.5, math.Floor(z) + 0.5
}

// storyDesigns: the own characters the story's scenes bring into places.
func (pr *Projekt) storyDesigns() map[string]bool {
	out := map[string]bool{}
	for _, s := range pr.Story {
		for _, f := range s.Figuren {
			if f.Wer == "" && f.Design != "" {
				out[f.Design] = true
			}
		}
	}
	return out
}
