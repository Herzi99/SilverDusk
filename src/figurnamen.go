package main

// figurnamen.go: the party, the story's people and the bosses' field forms
// as figures of the editor, with their names from the game.
//
// Names. msg_kernel holds the game's list of speakers (entries 1–53: the
// party, Isaac, Garet, Kraden, Nowell, Patcher … Masked Man), msg_battle the
// enemies (entry 366 + enemy − 11) and msg_field a list of the people of the
// encyclopedia (entries 862–910: Ivan, Felix, Sheba …). All three lists are
// in the same order in every language of both releases (Blados is entry 15
// of the speakers in English, Truco in German), so one number names a
// figure in every language the ROM has. The table below only ties a model
// to such a number; the names are read from the player's ROM.
//
// The party. Characters 0–7 are the party: a people row with one of them
// is taken as that party member (the game moves and hides it with the
// party), so a party member placed as an ordinary person gets a character
// number of its own with the same field model (a "twin", partyTwins). The
// game has such twins already for Matthew (153) and Karis (103); the others
// get a free character number when the mod is built. Models of the game
// that no character number names (the Masked Man) get one the same way;
// the editor names them by a number behind the table (extraCharBase + k).

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// figure groups of the editor's people lists (cultureInfo.Code)
const (
	grpParty = "_gruppe"
	grpStory = "_story"
	grpBoss  = "_bosse"
)

// figSource: where a figure's name is: the speaker list (msg_kernel n),
// the enemies (msg_battle n) or none.
type figSource struct {
	list string // "kernel", "battle" or ""
	n    int
}

func kName(n int) figSource { return figSource{"kernel", n} }
func bName(n int) figSource { return figSource{"battle", n} }

// figDef: a model's group, name and, for a second look of the same person,
// a word for it (German, translated by the editor).
type figDef struct {
	grp  string
	name figSource
	look string
}

// figDefs: models (without f_ and .narc) of the party, the story and the
// bosses. The names were matched by where the game places each model and
// by its Japanese name (sclater: Kraden, spade: Blados, uou: King Wo).
var figDefs = map[string]figDef{
	// the party
	"mut00":       {grpParty, kName(1), ""},
	"caris00":     {grpParty, kName(2), ""},
	"terry00":     {grpParty, kName(3), ""},
	"crown00":     {grpParty, kName(4), ""},
	"harumani00":  {grpParty, kName(5), ""},
	"stera00":     {grpParty, kName(6), ""},
	"leoleo00":    {grpParty, kName(7), ""},
	"himi00":      {grpParty, kName(8), ""},
	"mut_bag":     {grpParty, kName(1), "zweite Form"},
	"terry_wing":  {grpParty, kName(3), "mit Flügeln"},
	"harumani_pr": {grpParty, kName(5), "als Prinz"},
	"stera_sha":   {grpParty, kName(6), "im Schatten"},
	"leoleo_get":  {grpParty, kName(7), "im Käfig"},
	"himi_eye":    {grpParty, kName(8), "zweite Form"},
	// people of the story
	"robin00":    {grpStory, kName(9), ""},
	"robin_bag":  {grpStory, kName(9), "zweite Form"},
	"gerald00":   {grpStory, kName(10), ""},
	"sclater":    {grpStory, kName(11), ""},
	"noble":      {grpStory, kName(12), ""},
	"tinker00":   {grpStory, kName(13), ""},
	"woodman":    {grpStory, kName(14), ""},
	"spade":      {grpStory, kName(15), ""},
	"heart":      {grpStory, kName(16), ""},
	"uou":        {grpStory, kName(19), ""},
	"kouton":     {grpStory, kName(20), ""},
	"kouton_mk":  {grpStory, kName(20), "zweite Form"},
	"kouton_get": {grpStory, kName(20), "gefangen"},
	"kouton_g":   {grpStory, kName(20), "in der Finsternis"},
	"kouen":      {grpStory, kName(21), ""},
	"kouen_sw":   {grpStory, kName(21), "mit Schwert"},
	"kouen_get":  {grpStory, kName(21), "gefangen"},
	"kouen_g":    {grpStory, kName(21), "in der Finsternis"},
	"kanshuku":   {grpStory, kName(22), ""},
	"meisa":      {grpStory, kName(23), ""},
	"meisa_mk":   {grpStory, kName(23), "zweite Form"},
	"putos":      {grpStory, kName(24), ""},
	"putos_b":    {grpStory, kName(24), "zweite Form"},
	"bocco":      {grpStory, kName(25), ""},
	"bacco":      {grpStory, kName(26), ""},
	"alex":       {grpStory, kName(27), ""},
	"nyunpa":     {grpStory, kName(28), ""},
	"nyunpa_rc":  {grpStory, kName(28), "aus Stein"},
	"ryukou":     {grpStory, kName(29), ""},
	"houzan":     {grpStory, kName(30), ""},
	"payaya":     {grpStory, kName(31), ""},
	"wanda":      {grpStory, kName(32), ""},
	"wanda_go":   {grpStory, kName(32), "zweite Form"},
	"bortechino": {grpStory, kName(35), ""},
	"houjyu":     {grpStory, kName(36), ""},
	"ikaru":      {grpStory, kName(37), ""},
	"kaburu":     {grpStory, kName(38), ""},
	"susa":       {grpStory, kName(39), ""},
	"kushi":      {grpStory, kName(40), ""},
	"ukan":       {grpStory, kName(41), ""},
	"hicyou":     {grpStory, kName(42), ""},
	"obaba":      {grpStory, kName(43), ""},
	"namu":       {grpStory, kName(44), ""},
	"nimo":       {grpStory, kName(45), ""},
	"maskman":    {grpStory, kName(50), ""},
	"trea_cap_g": {grpStory, figSource{}, "Geisterkapitän"},
	"ghost_skl1": {grpStory, figSource{}, "Geist"},
	"ghost1":     {grpStory, figSource{}, "Irrlicht"},
	"odoru":      {grpStory, figSource{}, "tanzende Statue"},
	// field forms of bosses and monsters
	"borte_bst":  {grpBoss, kName(51), ""},
	"borte_bstb": {grpBoss, kName(52), ""},
	"sludge":     {grpBoss, bName(548), ""},
	"sludge_s":   {grpBoss, bName(548), "klein"},
	"sludge_m":   {grpBoss, bName(548), "mittel"},
	"sd_titan":   {grpBoss, bName(566), ""},
	"sd_devil":   {grpBoss, bName(571), ""},
	"sd_stamigi": {grpBoss, bName(572), ""},
	"sd_dulahn":  {grpBoss, bName(579), ""},
	"mimick":     {grpBoss, bName(503), ""},
	"d_lobster":  {grpBoss, bName(366 + 137 - enemyFirst), ""},
	"d_horn":     {grpBoss, bName(366 + 140 - enemyFirst), ""},
	"d_eater":    {grpBoss, figSource{}, "Ungeheuer"},
}

// figSkip: entries of the character table that are no figure to place:
// markers of the trees Tret and Laurel (a letter T or Y).
var figSkip = map[string]bool{"toreto": true, "rento": true}

// partyFieldChar: the game's own twins of party members (same model,
// character number of an ordinary person); the editor offers these.
var partyFieldChar = map[int]int{0: 153, 1: 103}

// extraCharBase: the editor's numbers of the models in extraModels
// (behind the character table, which ends at 890).
const extraCharBase = 2000

// extraModels: person models of the game without a character number. Only
// ever append: projects keep the numbers.
var extraModels = []string{"maskman"}

// isFigureSlot: a character the build gives a number of its own: a party
// member (2–7, and Matthew and Karis as the editor offers them: the game's
// twins 153 and 103, which have no portrait and which the game uses itself)
// or a model of extraModels.
func isFigureSlot(char int) bool {
	for _, tw := range partyFieldChar {
		if char == tw {
			return true
		}
	}
	return (char >= 2 && char < 8) || (char >= extraCharBase && char < extraCharBase+len(extraModels))
}

// figNameLists reads the speakers and enemies of every text language:
// list -> language -> names.
func figNameLists(r *ROM) map[string]map[string][]string {
	out := map[string]map[string][]string{"kernel": {}, "battle": {}}
	for _, l := range r.romLangs() {
		if l.Code == "" {
			continue
		}
		for list := range out {
			fid, ok := r.ByName[msgPath(list, l.ID)]
			if !ok {
				continue
			}
			if ss, err := msgStrings(r.File(fid)); err == nil {
				out[list][l.Code] = ss
			}
		}
	}
	return out
}

// figName: a figure's name in each language of the ROM (nil: none).
func figName(lists map[string]map[string][]string, src figSource) map[string]string {
	if src.list == "" {
		return nil
	}
	out := map[string]string{}
	for lang, ss := range lists[src.list] {
		n := strings.TrimSpace(at(ss, src.n))
		if n == "" || strings.ContainsAny(n, "{}\n") || !shortName(n) {
			continue
		}
		out[lang] = n
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// figureSlots gives the placed party members and the models without a
// character number (isFigureSlot) a free character number each with that
// model, and puts the number into the towns, Dark Dawn's places, the
// bosses and the scenes. Before the bosses and the own characters are
// built: they check and use the numbers.
func (r *ROM) figureSlots(pr *Projekt, logf func(string, ...any)) error {
	var refs []*int
	for ci := range pr.Staedte {
		for k := range pr.Staedte[ci].Figuren {
			refs = append(refs, &pr.Staedte[ci].Figuren[k].Char)
		}
	}
	for oi := range pr.DDOrte {
		for k := range pr.DDOrte[oi].Figuren {
			refs = append(refs, &pr.DDOrte[oi].Figuren[k].Char)
		}
	}
	for i := range pr.Bosse {
		if pr.Bosse[i].Design == "" {
			refs = append(refs, &pr.Bosse[i].Char)
		}
	}
	for si := range pr.Story {
		for k := range pr.Story[si].Figuren {
			if f := &pr.Story[si].Figuren[k]; f.Wer == "" && f.Design == "" {
				refs = append(refs, &f.Char)
			}
		}
	}
	var want []int
	seen := map[int]bool{}
	for _, c := range refs {
		if isFigureSlot(*c) && !seen[*c] {
			seen[*c] = true
			want = append(want, *c)
		}
	}
	if len(want) == 0 {
		return nil
	}
	sort.Ints(want)
	tab, err := charTable(r)
	if err != nil {
		return err
	}
	free, err := freeCharSlots(r)
	if err != nil {
		return err
	}
	slot := map[int]int{}
	for _, c := range want {
		fid := 0
		if c < len(tab) {
			fid = tab[c]
		} else if id, ok := r.ByName["flmodel/f_"+extraModels[c-extraCharBase]+".narc"]; ok {
			fid = id
		}
		if fid == 0 || fid == mapFileFidBase {
			return fmt.Errorf("Figur %d: kein Modell in dieser ROM", c)
		}
		if len(free) == 0 {
			return errors.New("zu viele verschiedene Figuren aus der Gruppe und der Story (das Spiel hat nicht genug freie Figurennummern)")
		}
		slot[c] = free[0]
		free = free[1:]
		r.noteCharSource(slot[c], c)
		if err := r.setCharModel(slot[c], fid); err != nil {
			return err
		}
		logf("  %s → Figur %d", strings.TrimSuffix(strings.TrimPrefix(r.Names[fid], "flmodel/"), ".narc"), slot[c])
	}
	for _, c := range refs {
		if n, ok := slot[*c]; ok {
			*c = n
		}
	}
	return nil
}
