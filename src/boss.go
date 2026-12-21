package main

// Bosses placed in the world (Bosse): a figure on the map of a place (an own
// town or room, or one of Dark Dawn's places) and a battle against it.
//
// The fight starts when the boss is talked to, when the party walks into a
// circle around it, or from a step „Kampf beginnen“ (art "kampf", boss: the
// boss's id) of a scene. In every case it is the game's own script command
// for boss battles, 0x5d (0, group, win area, win entrance, loss area, loss
// entrance; ovl0 0x2167076 EU), which calls the battle routine as the
// game's story bosses do (mode 2). The battle side (boss_kampf.go) then sets
// the boss's mode (flee or not, game over or retry), music, background,
// changed enemies and loot, and sets the boss's story flag (Merker) when
// the battle is won.
//
// After the battle the party comes back in front of the boss (an entrance of
// its own in the place). The boss's figure carries its flag in the people
// row (shown only while it is clear), so after a win it is gone, also after
// saving and loading. A scene of the story can follow the win: its start
// "nach" is "boss:<id>" (in the boss's place it plays on the spot the party
// comes back to).

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Boss is a boss of the project.
type Boss struct {
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
	// Ort: "dd:<area>" or "stadt:<name>"
	Ort string  `json:"ort"`
	X   float64 `json:"x"`
	Z   float64 `json:"z"`
	Dir float64 `json:"dir"`
	// the figure: a character of the game, or an own one (Design)
	Char   int    `json:"char,omitempty"`
	Design string `json:"design,omitempty"`
	// Start: "reden" (talked to, the default), "zone" (the party walks into
	// the circle Radius around the boss) or "szene" (a scene's step
	// „Kampf beginnen“)
	Start  string  `json:"start,omitempty"`
	Radius float64 `json:"radius,omitempty"`
	// Text: what the boss says before the battle; TextVorher: what it says
	// while Bedingung does not hold yet (and, for "szene", when talked to)
	Text       string `json:"text,omitempty"`
	TextVorher string `json:"textVorher,omitempty"`
	// Bedingung: the fight starts only while this story flag is set
	// (BedingungAus: clear)
	Bedingung    int  `json:"bedingung,omitempty"`
	BedingungAus bool `json:"bedingungAus,omitempty"`
	// the battle: one of the game's enemy groups (Gruppe), or enemies of
	// one's own (Gegner, then Gruppe is not used)
	Gruppe int          `json:"gruppe,omitempty"`
	Gegner []BossGegner `json:"gegner,omitempty"`
	// Musik: a piece of the sound archive (nil: the game's battle music);
	// Hintergrund: the battle background (0: the place's)
	Musik       *int `json:"musik,omitempty"`
	Hintergrund int  `json:"hintergrund,omitempty"`
	// Flucht: the party can flee; Nochmal: a lost battle brings the party
	// back in front of the boss (else: game over, the last sanctum)
	Flucht  bool `json:"flucht,omitempty"`
	Nochmal bool `json:"nochmal,omitempty"`
	// Beute: what the party gets after a win (in the battle, with the
	// game's message); Muenzen: coins on top
	Beute   []BossBeute `json:"beute,omitempty"`
	Muenzen int         `json:"muenzen,omitempty"`
	// Merker: set by a win (the boss is gone afterwards); ZoneMerker: the
	// flag of the circle's trigger (start "zone")
	Merker     int  `json:"merker,omitempty"`
	ZoneMerker int  `json:"zoneMerker,omitempty"`
	Aus        bool `json:"aus,omitempty"`
	// Tr: texts in the game's other languages (text, textVorher)
	Tr trMap `json:"tr,omitempty"`
}

// BossGegner is one kind of enemy of a boss battle: Anzahl of the game's
// enemy Gegner, with changed values (nil: as in the game). The changes hold
// only in this battle.
type BossGegner struct {
	Gegner    int  `json:"gegner"`
	Anzahl    int  `json:"anzahl,omitempty"`
	HP        *int `json:"hp,omitempty"`
	PP        *int `json:"pp,omitempty"`
	Angriff   *int `json:"angriff,omitempty"`
	Abwehr    *int `json:"abwehr,omitempty"`
	Tempo     *int `json:"tempo,omitempty"`
	Stufe     *int `json:"stufe,omitempty"`
	Erfahrung *int `json:"erfahrung,omitempty"`
	Muenzen   *int `json:"muenzen,omitempty"`
	// Gegenstand: the item the enemy drops when it falls (0: none), with
	// Chance in percent (rounded to the game's halves: 100, 50, 25, …)
	Gegenstand *int `json:"gegenstand,omitempty"`
	Chance     int  `json:"chance,omitempty"`
	// Wirbel: the enemy is a Psynergy vortex: it takes no turns, and as long
	// as it stands the party cannot use Psynergy (boss_kampf.go); its name in
	// the battle is „Psynergie-Vortex“. ("versiegeln"; older projects: "pp")
	Wirbel        string `json:"wirbel,omitempty"`
	WirbelStaerke int    `json:"wirbelStaerke,omitempty"` // no longer used
}

// A vortex's row: no turns (byte +0x11 of an enemy row is its turns in a
// round), no moves.
const enemyTurnsOff = 0x11

// wirbelNames: the vortex's name in the battle, per text language (a
// fighter's name has room for 20 characters).
var wirbelNames = map[string]string{
	"de": "Psynergie-Vortex",
	"en": "Psynergy Vortex",
	"fr": "Vortex de psynergie",
	"it": "Vortice psinergico",
	"es": "Vórtice psinérgico",
}

// BossBeute is an item of a boss's loot: Anzahl of it, each with Chance in
// percent (0: always).
type BossBeute struct {
	Gegenstand int `json:"gegenstand"`
	Anzahl     int `json:"anzahl,omitempty"`
	Chance     int `json:"chance,omitempty"`
}

// bossEntFirst: the return entrances of bosses (missions use 60–250, random
// battles 251); scene steps that start a fight elsewhere follow them.
const (
	bossEntFirst  = 0x180
	bossStepFirst = 0x1c0
	bossEntLast   = 0x1ff
)

func (b *Boss) label() string {
	if strings.TrimSpace(b.Name) != "" {
		return b.Name
	}
	return b.ID
}

// figID: the id of the boss's figure in its place.
func (b *Boss) figID() string { return "boss:" + b.ID }

// mode: the battle's mode (boss_kampf.go).
func (b *Boss) mode() int {
	switch {
	case b.Nochmal:
		return 2
	case b.Flucht:
		return 0
	}
	return 1
}

// back: where the party comes back after the battle, facing the boss (in
// front of it; for a circle, outside it).
func (b *Boss) back() (x, z float64, dir uint32) {
	d := 1.5
	if b.Start == "zone" {
		d = b.radius() + 1
	}
	rad := b.Dir * math.Pi / 180
	x, z = b.X+d*math.Sin(rad), b.Z-d*math.Cos(rad)
	return x, z, planGameDir(math.Mod(b.Dir+180, 360))
}

func (b *Boss) radius() float64 {
	if b.Radius <= 0 {
		return 2
	}
	return math.Min(b.Radius, 8)
}

// szeneKampf: a scene step „Kampf beginnen“ once its boss is known.
type szeneKampf struct {
	Group, Area, Ent int
}

// kampfScript: the step's script command (0x5d).
func kampfScript(k *szeneKampf) []byte {
	c := make([]byte, 32)
	le.PutUint32(c, 0x5d)
	le.PutUint32(c[8:], uint32(k.Group))
	le.PutUint32(c[12:], uint32(k.Area))
	le.PutUint32(c[16:], uint32(k.Ent))
	le.PutUint32(c[20:], uint32(k.Area))
	le.PutUint32(c[24:], uint32(k.Ent))
	return c
}

// bossBuilt is a boss as the build places it.
type bossBuilt struct {
	b     *Boss
	area  int
	group int
	ent   areaEntrance
}

// bossBuild: what the places' builds need of the bosses.
type bossBuild struct {
	bosses []bossBuilt
	ents   map[int][]areaEntrance // return entrances by area
	starts map[int][]mCase        // start routine cases by area
}

// placeArea: the area number of a place ("dd:69", "stadt:<name>").
func (pr *Projekt) placeArea(ort string) (int, error) {
	if strings.HasPrefix(ort, ddPrefix) {
		return strconv.Atoi(ort[len(ddPrefix):])
	}
	slots := pr.slotOf()
	for i := range pr.Staedte {
		if "stadt:"+pr.Staedte[i].Name == ort {
			if slots[i] < 0 {
				return 0, fmt.Errorf("%s: noch kein Kartenplatz", pr.Staedte[i].Name)
			}
			return townSlots[slots[i]].Area, nil
		}
	}
	return 0, fmt.Errorf("Ort %q gibt es nicht", ort)
}

// bossGroups: the groups of the pool the bosses get (the project's
// missions' groups stay as they are).
func (pr *Projekt) bossGroups() []int {
	used := map[int]bool{trainingGroup: true}
	for _, m := range pr.Missionen {
		for _, s := range m.Schritte {
			used[s.Gruppe] = true
		}
	}
	var out []int
	for g := bossGroupLast; g >= bossGroupFirst; g-- {
		if !used[g] {
			out = append(out, g)
		}
	}
	return out
}

// applyBosses puts the bosses into their places (before the own characters
// are made: a boss may be one) and the battle side into the ROM.
func (pr *Projekt) applyBosses(r *ROM, logf func(string, ...any)) error {
	var list []*Boss
	for i := range pr.Bosse {
		if !pr.Bosse[i].Aus {
			list = append(list, &pr.Bosse[i])
		}
	}
	if len(list) == 0 && !pr.hasKampfSteps() {
		return nil
	}
	bb := &bossBuild{ents: map[int][]areaEntrance{}, starts: map[int][]mCase{}}
	r.bosse = bb
	pool := pr.bossGroups()
	byID := map[string]*bossBuilt{}
	for i, b := range list {
		if b.ID == "" || byID[b.ID] != nil {
			return fmt.Errorf("Boss %q: keine oder doppelte Kennung", b.label())
		}
		if b.Merker <= 0 || b.Merker >= 0x2000 {
			return fmt.Errorf("Boss %q: kein Merker (Projekt einmal im Baukasten öffnen)", b.label())
		}
		if b.Start == "zone" && (b.ZoneMerker <= 0 || b.ZoneMerker >= 0x2000) {
			return fmt.Errorf("Boss %q: kein Merker für die Zone", b.label())
		}
		if i >= len(pool) {
			return fmt.Errorf("zu viele Bosse (höchstens %d)", len(pool))
		}
		area, err := pr.placeArea(b.Ort)
		if err != nil {
			return fmt.Errorf("Boss %q: %v", b.label(), err)
		}
		if bossEntFirst+i >= bossStepFirst {
			return errors.New("zu viele Bosse")
		}
		x, z, dir := b.back()
		bt := &bossBuilt{b: b, area: area, group: pool[i], ent: areaEntrance{Nr: bossEntFirst + i, X: x, Z: z, Dir: dir}}
		byID[b.ID] = bt
		bb.bosses = append(bb.bosses, *bt)
		// the figure
		fig := PlanFigur{ID: b.figID(), Char: b.Char, Design: b.Design, X: b.X, Z: b.Z, Dir: b.Dir, Verschwindet: b.Merker}
		if fig.Design == "" && (fig.Char < 8 || fig.Char >= 0xffff) {
			return fmt.Errorf("Boss %q: keine Figur gewählt", b.label())
		}
		var trig []Ausloeser
		if b.Start == "zone" {
			steps := []SzeneSchritt{}
			if t := strings.TrimSpace(b.Text); t != "" {
				steps = append(steps, SzeneSchritt{Art: "sagen", Wer: b.figID(), Text: t, Tr: trMap{"text": b.Tr["text"]}})
			}
			steps = append(steps, SzeneSchritt{Art: "kampf", Boss: b.ID, kampf: &szeneKampf{Group: bt.group, Area: area, Ent: bt.ent.Nr}})
			trig = append(trig, Ausloeser{ID: "Boss " + b.label(), X: b.X, Z: b.Z, Radius: b.radius(), Modus: "einmal", Merker: b.ZoneMerker, Bedingung: b.Bedingung, BedingungAus: b.BedingungAus, Szene: steps})
			// back without a win: the circle again
			bb.starts[area] = append(bb.starts[area], mCase{Conds: []mCond{{Ent: bt.ent.Nr}, {Flag: b.Merker}}, Ops: []mOp{{Kind: "unflag", A: b.ZoneMerker}}, Cont: true})
		}
		if c := pr.town(b.Ort); c != nil {
			c.Figuren = append(c.Figuren, fig)
			c.Ausloeser = append(c.Ausloeser, trig...)
		} else {
			pr.DDOrte = append(pr.DDOrte, DDOrt{Ort: b.Ort, Figuren: []PlanFigur{fig}, Ausloeser: trig})
		}
		bb.ents[area] = append(bb.ents[area], bt.ent)
	}
	// scene steps „Kampf beginnen“
	nStep := 0
	resolve := func(ort string, steps []SzeneSchritt, spot func() (float64, float64)) error {
		for i := range steps {
			s := &steps[i]
			if s.Art != "kampf" || s.kampf != nil {
				continue
			}
			bt := byID[s.Boss]
			if bt == nil {
				return fmt.Errorf("Szene: Kampf gegen einen Boss, den es nicht gibt (%q)", s.Boss)
			}
			area, err := pr.placeArea(ort)
			if err != nil {
				return err
			}
			k := &szeneKampf{Group: bt.group, Area: area, Ent: bt.ent.Nr}
			if bt.b.Ort != ort {
				// a fight away from the boss's place: back to the step's spot
				// (else where Matthew stands at the scene's start)
				if bossStepFirst+nStep > bossEntLast {
					return errors.New("zu viele Kämpfe in Szenen")
				}
				x, z := s.X, s.Z
				if x == 0 && z == 0 && spot != nil {
					x, z = spot()
				}
				d := 0.0
				if s.Dir != nil {
					d = *s.Dir
				}
				en := areaEntrance{Nr: bossStepFirst + nStep, X: x, Z: z, Dir: planGameDir(d)}
				nStep++
				bb.ents[area] = append(bb.ents[area], en)
				k.Ent = en.Nr
			}
			s.kampf = k
		}
		return nil
	}
	for i := range pr.Story {
		s := &pr.Story[i]
		if err := resolve(s.Ort, s.Szene, func() (float64, float64) { return pr.storyStartSpot(s) }); err != nil {
			return fmt.Errorf("Szene %q: %v", s.label(), err)
		}
		// a scene after a boss's win
		if strings.HasPrefix(s.Start.Nach, "boss:") {
			bt := byID[strings.TrimPrefix(s.Start.Nach, "boss:")]
			if bt == nil {
				return fmt.Errorf("Szene %q: der Boss davor ist nicht da", s.label())
			}
			s.Start.Nach = ""
			s.Start.Bedingung, s.Start.BedingungAus = bt.b.Merker, false
			if s.Ort == bt.b.Ort && s.Start.Art != "figur" {
				// right where the party comes back after the battle
				s.Start.Art, s.Start.X, s.Start.Z, s.Start.Radius = "zone", bt.ent.X, bt.ent.Z, 0.5
				if s.Start.Modus == "immer" {
					s.Start.Modus = "einmal"
				}
			}
		}
	}
	for ci := range pr.Staedte {
		c := &pr.Staedte[ci]
		ort := "stadt:" + c.Name
		for k := range c.Figuren {
			if err := resolve(ort, c.Figuren[k].Szene, nil); err != nil {
				return err
			}
		}
		for k := range c.Ausloeser {
			if err := resolve(ort, c.Ausloeser[k].Szene, nil); err != nil {
				return err
			}
		}
	}
	for oi := range pr.DDOrte {
		o := &pr.DDOrte[oi]
		for _, sc := range [][]SzeneSchritt{o.Szene} {
			if err := resolve(o.Ort, sc, nil); err != nil {
				return err
			}
		}
		for k := range o.Figuren {
			if err := resolve(o.Ort, o.Figuren[k].Szene, nil); err != nil {
				return err
			}
		}
		for k := range o.Ausloeser {
			if err := resolve(o.Ort, o.Ausloeser[k].Szene, nil); err != nil {
				return err
			}
		}
	}
	if len(bb.bosses) == 0 {
		return nil
	}
	if err := r.buildBossBattles(bb, logf); err != nil {
		return err
	}
	logf("Bosse: %d", len(bb.bosses))
	return nil
}

// hasKampfSteps: whether any scene has a step „Kampf beginnen“.
func (pr *Projekt) hasKampfSteps() bool {
	has := func(st []SzeneSchritt) bool {
		for _, s := range st {
			if s.Art == "kampf" {
				return true
			}
		}
		return false
	}
	for _, s := range pr.Story {
		if has(s.Szene) {
			return true
		}
	}
	for _, c := range pr.Staedte {
		for _, f := range c.Figuren {
			if has(f.Szene) {
				return true
			}
		}
		for _, a := range c.Ausloeser {
			if has(a.Szene) {
				return true
			}
		}
	}
	for _, o := range pr.DDOrte {
		if has(o.Szene) {
			return true
		}
		for _, f := range o.Figuren {
			if has(f.Szene) {
				return true
			}
		}
		for _, a := range o.Ausloeser {
			if has(a.Szene) {
				return true
			}
		}
	}
	return false
}

// bossGroupRow: the group row of a boss (layout 3: around the middle, as the
// game's boss groups).
func bossGroupRow(gs []BossGegner) ([]byte, error) {
	row := make([]byte, groupSize)
	le.PutUint32(row, 3)
	total := 0
	for i := 0; i < 5; i++ {
		le.PutUint32(row[4+4*i:], 11) // an empty slot
	}
	if len(gs) > 5 {
		return nil, errors.New("mehr als fünf Gegnerarten")
	}
	for i, g := range gs {
		if g.Gegner < 12 || g.Gegner >= enemyFirst+enemyCount {
			return nil, fmt.Errorf("unbekannter Gegner %d", g.Gegner)
		}
		n := min(max(g.Anzahl, 1), kampfKindMax)
		total += n
		le.PutUint32(row[4+4*i:], uint32(g.Gegner)|uint32(n)<<16|uint32(n)<<24)
	}
	if total == 0 {
		return nil, errors.New("keine Gegner")
	}
	if total > kampfEnemyMax {
		return nil, fmt.Errorf("%d Gegner (höchstens %d in einem Kampf)", total, kampfEnemyMax)
	}
	return row, nil
}

// bossEnemyRow: an enemy's row with the boss's changes (nil: no changes).
func bossEnemyRow(orig []byte, g BossGegner) []byte {
	row := append([]byte(nil), orig...)
	changed := false
	set16 := func(o int, v *int, lo, hi int) {
		if v != nil {
			le.PutUint16(row[o:], uint16(min(max(*v, lo), hi)))
			changed = true
		}
	}
	if g.Stufe != nil {
		row[4] = byte(min(max(*g.Stufe, 1), 99))
		changed = true
	}
	set16(6, g.HP, 1, 65535)
	set16(8, g.PP, 0, 65535)
	set16(10, g.Angriff, 0, 65535)
	set16(12, g.Abwehr, 0, 65535)
	set16(14, g.Tempo, 0, 65535)
	set16(0x4e, g.Muenzen, 0, 65535)
	if g.Erfahrung != nil {
		le.PutUint32(row[0x54:], uint32(min(max(*g.Erfahrung, 0), 9999999)))
		changed = true
	}
	if g.Gegenstand != nil {
		le.PutUint16(row[0x50:], uint16(min(max(*g.Gegenstand, 0), 0x1ff)))
		rate := 0
		if *g.Gegenstand > 0 {
			rate = dropRate(max(g.Chance, 0))
			if g.Chance == 0 {
				rate = 1
			}
		}
		le.PutUint16(row[0x52:], uint16(rate))
		changed = true
	}
	if g.Wirbel != "" {
		row[enemyTurnsOff] = 0
		for k := 0; k < 8; k++ {
			le.PutUint16(row[0x3a+2*k:], 0)
		}
		changed = true
	}
	if !changed {
		return nil
	}
	return row
}

// buildBossBattles writes the bosses' groups and the battle side.
func (r *ROM) buildBossBattles(bb *bossBuild, logf func(string, ...any)) error {
	e, err := r.engine()
	if err != nil {
		return err
	}
	h, err := r.findBattleHooks()
	if err != nil {
		return err
	}
	eov, err := r.overlay(h.enemyOvl)
	if err != nil {
		return err
	}
	ebase := int(h.enemyTab - (h.groupTab - uint32(h.enemyGroupAt)))
	row := func(id int) []byte {
		o := ebase + (id-enemyFirst)*enemySize
		return eov[o : o+enemySize]
	}
	items := r.missionItems()
	var recs []kampfRecord
	vortex := false
	for _, bt := range bb.bosses {
		b := bt.b
		gs := b.Gegner
		if len(gs) == 0 {
			// one of the game's groups, copied (its own uses stay as they are)
			if b.Gruppe <= 0 || b.Gruppe >= groupCount {
				return fmt.Errorf("Boss %q: keine Gegner gewählt", b.label())
			}
			o := h.enemyGroupAt + b.Gruppe*groupSize
			copy(eov[h.enemyGroupAt+bt.group*groupSize:], eov[o:o+groupSize])
		} else {
			// a vortex stands in the group as wirbelEnemy (its look), with
			// the row of the enemy chosen for it
			gg := append([]BossGegner(nil), gs...)
			for i := range gg {
				if gg[i].Wirbel != "" {
					gg[i].Gegner = wirbelEnemy
				}
			}
			gr, err := bossGroupRow(gg)
			if err != nil {
				return fmt.Errorf("Boss %q: %v", b.label(), err)
			}
			copy(eov[h.enemyGroupAt+bt.group*groupSize:], gr)
		}
		k := kampfRecord{Group: bt.group, Flag: b.Merker, Music: -1, BG: -1, Mode: b.mode(), Coins: min(max(b.Muenzen, 0), 999999)}
		if b.Musik != nil {
			if *b.Musik < 0 || *b.Musik > 0xfffe {
				return fmt.Errorf("Boss %q: unbekannte Musik", b.label())
			}
			k.Music = *b.Musik
		}
		if b.Hintergrund > 0 {
			k.BG = min(b.Hintergrund, 0xfffe)
		}
		for _, l := range b.Beute {
			if l.Gegenstand <= 0 || l.Gegenstand >= len(items) || items[l.Gegenstand].Name == "" {
				return fmt.Errorf("Boss %q: unbekannter Gegenstand %d in der Beute", b.label(), l.Gegenstand)
			}
			for n := 0; n < max(l.Anzahl, 1); n++ {
				k.Loot = append(k.Loot, [2]int{l.Gegenstand, lootChance(l.Chance)})
			}
		}
		if len(k.Loot) > kampfLootMax {
			return fmt.Errorf("Boss %q: %d Gegenstände Beute (der Kampf gibt höchstens %d)", b.label(), len(k.Loot), kampfLootMax)
		}
		seen := map[int]bool{}
		for _, g := range gs {
			if seen[g.Gegner] {
				return fmt.Errorf("Boss %q: Gegner %d zweimal (eine Art mit Anzahl wählen)", b.label(), g.Gegner)
			}
			seen[g.Gegner] = true
			if g.Gegner == wirbelEnemy && g.Wirbel == "" {
				return fmt.Errorf("Boss %q: Gegner %d ist dem Psynergie-Vortex vorbehalten", b.label(), g.Gegner)
			}
			if g.Gegenstand != nil && *g.Gegenstand > 0 && (*g.Gegenstand >= len(items) || items[*g.Gegenstand].Name == "") {
				return fmt.Errorf("Boss %q: unbekannter Gegenstand %d", b.label(), *g.Gegenstand)
			}
			if g.Wirbel != "" {
				if k.Vortex != 0 {
					return fmt.Errorf("Boss %q: nur eine Art Psynergie-Vortex in einem Kampf", b.label())
				}
				k.Vortex = wirbelEnemy
				vortex = true
				nr := bossEnemyRow(row(g.Gegner), g)
				le.PutUint32(nr, wirbelEnemy)
				k.Rows = append(k.Rows, nr)
				continue
			}
			if nr := bossEnemyRow(row(g.Gegner), g); nr != nil {
				k.Rows = append(k.Rows, nr)
			}
		}
		recs = append(recs, k)
	}
	if err := r.setOverlay(h.enemyOvl, eov); err != nil {
		return err
	}
	if vortex {
		// the vortex's look: the field vortex as wirbelEnemy's battle model
		c, err := r.wirbelCbarc()
		if err != nil {
			return err
		}
		r.SetFile(r.ByName[wirbelModel], c)
		logf("  Psynergie-Vortex: Feldmodell als Kampfmodell (%d Bytes)", len(c))
	}
	// the routines in ITCM, at an address known only once arm9 is read
	a9, pp, err := r.arm9Dec()
	if err != nil {
		return err
	}
	first := int(le.Uint32(a9[pp:]) - 0x2000000)
	at := itcmBase + le.Uint32(a9[first+4:]) + le.Uint32(a9[first+8:])
	nameMsg := uint32(0)
	if vortex {
		n, err := r.addBattleText(wirbelNames)
		if err != nil {
			return err
		}
		nameMsg = battleMsg | uint32(n)
	}
	code, entry, err := battleCode(at, e, h, recs, nameMsg)
	if err != nil {
		return err
	}
	got, err := r.itcmAppend(code)
	if err != nil {
		return err
	}
	if got != at {
		return errors.New("Bosskampf: ITCM-Adresse stimmt nicht")
	}
	ov, err := r.overlay(h.ovl)
	if err != nil {
		return err
	}
	ovt := le.Uint32(r.Data[0x50:])
	base := le.Uint32(r.Data[ovt+uint32(32*h.ovl)+4:])
	type hook struct {
		call, fn uint32
		to       string
	}
	hooks := []hook{{h.buildCall, h.buildFn, "built"}, {h.enemyCall, h.enemyFn, "enemy"}, {h.wonCall, h.wonFn, "won"}, {h.actCall, h.actFn, "act"}}
	for _, c := range h.musicCalls {
		hooks = append(hooks, hook{c, h.musicFn, "start"})
	}
	for _, p := range hooks {
		o := int(p.call - base)
		if armBL(le.Uint32(ov[o:]), p.call) != p.fn {
			return errors.New("Bosskampf: Aufruf im Kampfcode nicht gefunden")
		}
		le.PutUint32(ov[o:], armBLTo(p.call, entry[p.to]))
	}
	if err := r.setOverlay(h.ovl, ov); err != nil {
		return err
	}
	logf("  Kampfcode: %d Bytes im ITCM (%#x)", len(code), at)
	return nil
}

// bossPlan: what a place's build adds for the bosses (people: the place's
// persons; msg adds a text): talk cases by person index, return entrances,
// start routine cases.
func (r *ROM) bossPlan(area int, people []PlanFigur, hcell func(x, z float64) float64, msg func(langText) int) (map[int][]mCase, []areaEntrance, []mCase, error) {
	bb := r.bosse
	if bb == nil {
		return nil, nil, nil, nil
	}
	cases := map[int][]mCase{}
	idx := map[string]int{}
	for i, p := range people {
		if p.ID != "" {
			idx[p.ID] = i
		}
	}
	text := func(t string, tr trField) int { return msg(r.lt(t, tr)) }
	for _, bt := range bb.bosses {
		b := bt.b
		if bt.area != area {
			continue
		}
		k, ok := idx[b.figID()]
		if !ok {
			continue // another map of the same area
		}
		var cs []mCase
		var cond []mCond
		if b.Bedingung > 0 && b.Bedingung < 0x2000 {
			cond = []mCond{{Flag: b.Bedingung, Set: !b.BedingungAus}}
		}
		if b.Start == "" || b.Start == "reden" {
			var ops []mOp
			if t := strings.TrimSpace(b.Text); t != "" {
				ops = append(ops, mOp{Kind: "msg", A: text(t, b.Tr["text"])})
			}
			sc := append(kampfScript(&szeneKampf{Group: bt.group, Area: area, Ent: bt.ent.Nr}), scriptEnd...)
			ops = append(ops, mOp{Kind: "scene", Data: sc})
			cs = append(cs, mCase{Conds: cond, Ops: ops})
		}
		t := strings.TrimSpace(b.TextVorher)
		tr := b.Tr["textVorher"]
		if t == "" && b.Start == "szene" {
			t, tr = strings.TrimSpace(b.Text), b.Tr["text"]
		}
		if t == "" {
			t = "…"
		}
		cs = append(cs, mCase{Ops: []mOp{{Kind: "msg", A: text(t, tr)}}})
		cases[k] = cs
	}
	ents := append([]areaEntrance(nil), bb.ents[area]...)
	for i := range ents {
		ents[i].Y = hcell(ents[i].X, ents[i].Z)
	}
	return cases, ents, bb.starts[area], nil
}

// addBossPlan adds the bosses of a place to its mission plan (their talk
// cases first).
func (r *ROM) addBossPlan(mp *missionPlan, area int, people []PlanFigur, hcell func(x, z float64) float64, msg func(langText) int) error {
	cs, ents, start, err := r.bossPlan(area, people, hcell, msg)
	if err != nil {
		return err
	}
	for k, c := range cs {
		mp.cases[k] = append(c, mp.cases[k]...)
	}
	mp.ents = append(mp.ents, ents...)
	mp.start = append(start, mp.start...)
	return nil
}

// figFlag: the flag of a person's people row (shown only while it is clear).
func figFlag(f PlanFigur) uint32 {
	if f.Verschwindet <= 0 || f.Verschwindet >= 0x2000 {
		return 0
	}
	return uint32(f.Verschwindet)
}

// bossTextRefs: the bosses' texts for the translations (written language w).
func (pr *Projekt) bossTextRefs(w string) []textRef {
	var out []textRef
	for i := range pr.Bosse {
		b := &pr.Bosse[i]
		for _, f := range []struct{ key, de, en, src string }{
			{"text", "vor dem Kampf", "before the battle", b.Text},
			{"textVorher", "noch nicht bereit", "not yet ready", b.TextVorher},
		} {
			if strings.TrimSpace(f.src) == "" {
				continue
			}
			out = append(out, textRef{ID: fmt.Sprintf("bosse/%d/%s", i, f.key), Kind: "boss",
				Where: "Boss „" + b.label() + "“ · " + f.de, WhereEN: "Boss “" + b.label() + "” · " + f.en,
				Lang: w, Src: f.src, tr: objTr(&b.Tr, f.key)})
		}
	}
	return out
}

// addBattleText adds a message behind the battle text file's own, in every
// language of the ROM (English where a language has none), and returns its
// number in that file.
func (r *ROM) addBattleText(t map[string]string) (int, error) {
	n := 0
	type file struct {
		fid  int
		code string
		strs []*string
	}
	var fs []file
	for _, l := range r.romLangs() {
		fid, ok := r.ByName[msgPath("battle", l.ID)]
		if !ok {
			continue
		}
		mt, err := parseMsg(r.File(fid))
		if err != nil {
			return 0, err
		}
		strs := ownMessages(mt.texts())
		n = max(n, len(strs))
		fs = append(fs, file{fid, l.Code, strs})
	}
	if len(fs) == 0 {
		return 0, errors.New("Kampftexte nicht gefunden")
	}
	for _, f := range fs {
		strs := f.strs
		for len(strs) < n {
			sp := " "
			strs = append(strs, &sp)
		}
		s, ok := t[f.code]
		if !ok {
			s = t["en"]
		}
		strs = append(strs, &s, nil)
		d, err := msgRebuild(r.File(f.fid), strs)
		if err != nil {
			return 0, err
		}
		r.SetFile(f.fid, d)
	}
	return n, nil
}
