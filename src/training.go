package main

// Practice battles at the Psynergy training ground (Tüftlers Laden): once
// the party has passed the basic training, its keeper asks whether they want
// the ground again or a battle of their own. For a battle of their own he
// sets trainingSetupFlag (Silver Dawn shows its window for choosing the
// enemies, their strength and the party while that flag is set), asks
// whether they are ready, and starts the battle with trainingGroup;
// trainingFightFlag tells Silver Dawn that this battle is a practice one
// (it fills the group in when the battle starts, with a part of the
// experience, and coins and item only for a first win at double strength). Win or loss, the party comes back in front of the keeper.
//
// The keeper's own rows (area 28, overlay 33, in both releases): scripts by
// story flag; 0x843 is set once the basic training is passed. Silver Dawn
// knows the battle's memory of the European and the American release.

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

const (
	trainingArea      = 28  // et_ent: the training ground's entrance
	trainingKeeper    = 282 // the man at the gate (character number)
	trainingPassed    = 0x843
	trainingSetupFlag = 0x1df0
	trainingFightFlag = 0x1df1
	trainingGroup     = 502 // the last enemy group (Silver Dawn fills it in)
	trainingEntrance  = 250 // where the party comes back
)

// The keeper's new lines in every language of the game (Dark Dawn's own
// words where it has them: "Not now.", "On second thought..." and so on).
// A choice's second answer is the one B (cancel) gives.
var (
	trainingQuestion = langText{
		"de": "Willkommen zurück! Ihr kennt das Trainingsgelände ja schon.{F001}Wollt ihr es noch einmal versuchen, oder in einem eigenen Kampf üben?",
		"en": "Welcome back! You already know the training grounds.{F001}You can take the challenge again, or practise in a battle you put together yourselves.",
		"fr": "Bon retour! Vous connaissez déjà le parcours.{F001}Vous pouvez retenter votre chance, ou vous entraîner dans un combat que vous composez vous-mêmes.",
		"it": "Bentornati! Conoscete già il campo di addestramento.{F001}Potete riprovare le prove, oppure allenarvi in una battaglia preparata da voi.",
		"es": "¡Bienvenidos de nuevo! Ya conocéis la zona de entrenamiento.{F001}Podéis volver a intentarlo, o entrenar en un combate que preparéis vosotros mismos.",
	}
	trainingChoice = langText{
		"de": "Das Gelände!\nJetzt nicht.\nEigene Kämpfe!{F016}",
		"en": "The grounds!\nNot now.\nCustom battle!{F016}",
		"fr": "Le parcours!\nPas maintenant.\nCombat libre!{F016}",
		"it": "Il campo!\nNon ora.\nBattaglia libera!{F016}",
		"es": "La zona\nMejor luego\nCombate libre{F016}",
	}
	trainingSetup = langText{
		"de": "Dann stellt euch euren Kampf zusammen: Gegner, ihre Stärke und wer von euch kämpft.{F001}Ihr bekommt einen Teil der Erfahrung, je stärker die Gegner, desto mehr.{F001}Und wer eine Gegnerart zum ersten Mal mit doppelter Stärke besiegt, dem gebe ich ihre Belohnung!",
		"en": "Then put your battle together: the enemies, their strength and which of you fights.{F001}You get part of the experience. The stronger the enemies, the more you get.{F001}And whoever beats a kind of enemy at double strength for the first time gets its reward from me!",
		"fr": "Alors composez votre combat: les ennemis, leur force et qui d'entre vous se bat.{F001}Vous recevez une partie de l'expérience. Plus les ennemis sont forts, plus vous en gagnez.{F001}Et qui bat un type d'ennemi à force double pour la première fois recevra de moi sa récompense!",
		"it": "Allora preparate la vostra battaglia: i nemici, la loro forza e chi di voi combatte.{F001}Riceverete una parte dell'esperienza. Più forti sono i nemici, più ne otterrete.{F001}E chi sconfigge un tipo di nemico a forza doppia per la prima volta riceverà da me la sua ricompensa!",
		"es": "Entonces preparad vuestro combate: los enemigos, su fuerza y quién de vosotros lucha.{F001}Recibiréis una parte de la experiencia. Cuanto más fuertes sean los enemigos, más recibiréis.{F001}¡Y a quien venza por primera vez a un tipo de enemigo con fuerza doble, le daré su recompensa!",
	}
	trainingReady = langText{
		"de": "Los geht's!\nDoch nicht.{F016}",
		"en": "We're ready!\nOn second thought...{F016}",
		"fr": "Nous sommes prêts!\nTout compte fait...{F016}",
		"it": "Siamo pronti!\nRipensandoci...{F016}",
		"es": "¡Comencemos!\nMe lo he pensado mejor...{F016}",
	}
	trainingLater = langText{
		"de": "Kommt wieder, wenn ihr üben wollt!",
		"en": "Come back whenever you want to practise!",
		"fr": "Revenez quand vous voulez vous entraîner!",
		"it": "Tornate quando volete allenarvi!",
		"es": "¡Volved cuando queráis entrenar!",
	}
)

// trainingCases: the keeper's question (before his own rows) and the entrance
// the battle returns to. msg adds a message (per language) to the area's
// text files and gives its number.
func trainingCases(p PlanFigur, hcell func(x, z float64) float64, msg func(langText) int) ([]mCase, []areaEntrance) {
	rad := p.Dir * math.Pi / 180
	x, z := p.X+1.5*math.Sin(rad), p.Z-1.5*math.Cos(rad)
	back := planGameDir(math.Mod(p.Dir+180, 360))
	ent := areaEntrance{Nr: trainingEntrance, X: x, Y: hcell(x, z), Z: z, Dir: back}

	question := msg(trainingQuestion)
	// B (cancel) answers 1, so the harmless answer is the second
	choice := msg(trainingChoice)
	setup := msg(trainingSetup)
	ready := msg(trainingReady)
	later := msg(trainingLater)

	fight := []mCase{{Ops: []mOp{
		{Kind: "unflag", A: trainingSetupFlag},
		{Kind: "flag", A: trainingFightFlag},
		{Kind: "pos", A: trainingEntrance},
		{Kind: "fight", A: trainingGroup, B: trainingArea | trainingEntrance<<16, C: trainingArea | trainingEntrance<<16},
	}}}
	notNow := []mCase{{Ops: []mOp{{Kind: "unflag", A: trainingSetupFlag}, {Kind: "msg", A: later}}}}
	own := []mCase{{Ops: []mOp{
		{Kind: "flag", A: trainingSetupFlag},
		{Kind: "msg", A: setup},
		{Kind: "ask", A: ready, Arms: [][]mCase{fight, notNow}},
	}}}
	ask := mCase{
		Conds: []mCond{{Flag: trainingPassed, Set: true}},
		Ops: []mOp{
			{Kind: "msg", A: question},
			{Kind: "ask", A: choice, Arms: [][]mCase{nil, {{Ops: []mOp{{Kind: "msg", A: later}}}}, own}},
		},
	}
	return []mCase{ask}, []areaEntrance{ent}
}

// fillOriginal puts the person's original rows into the arms of choices
// that are left empty.
func fillOriginal(cs []mCase, orig []mCase) []mCase {
	out := make([]mCase, len(cs))
	for i, c := range cs {
		c.Ops = append([]mOp(nil), c.Ops...)
		for j, op := range c.Ops {
			if op.Kind != "ask" {
				continue
			}
			arms := make([][]mCase, len(op.Arms))
			for k, arm := range op.Arms {
				if arm == nil {
					arms[k] = orig
				} else {
					arms[k] = fillOriginal(arm, orig)
				}
			}
			c.Ops[j].Arms = arms
		}
		out[i] = c
	}
	return out
}

// On a ROM built for emulators (emulator.go) there is no Silver Dawn to
// show the window for putting a battle together. There the keeper offers
// practice battles the game runs by itself: the party chooses how strong
// the enemies are (four ranks by their level), then one of four of the
// game's own enemy groups of that rank, and fights it at once. Who fights
// is the party's order (Status in the game's menu). The groups are ones the
// game sends in random battles (no bosses, no Djinn), so a practice battle
// gives what such a battle gives; win or loss, the party comes back in
// front of the keeper. Neither of Silver Dawn's flags is set, so such a ROM
// played in Silver Dawn works the same way.
var (
	trainingSetupEmu = langText{
		"de": "Dann sucht euch Gegner aus: erst wie stark, dann welche.{F001}Es kämpft, wer in eurer Reihe vorne steht. Die Reihenfolge ändert ihr im Menü unter Status.",
		"en": "Then choose your enemies: first how strong, then which ones.{F001}Whoever is at the front of your line fights. You can change the order in the menu, under Status.",
		"fr": "Alors choisissez vos ennemis: d'abord leur force, puis lesquels.{F001}Ceux en tête de votre groupe se battent. L'ordre se change dans le menu, sous Statut.",
		"it": "Allora scegliete i nemici: prima quanto forti, poi quali.{F001}Combatte chi è in testa al gruppo. L'ordine si cambia nel menu, alla voce Stato.",
		"es": "Entonces elegid a vuestros enemigos: primero su fuerza, luego cuáles.{F001}Lucha quien va delante en vuestro grupo. El orden se cambia en el menú, en Estado.",
	}
	trainingRankEmu = langText{
		"de": "Leicht (bis St. 12)\nDoch nicht.\nMittel (St. 13-24)\nStark (St. 25-36)\nSehr stark (ab St. 37){F016}",
		"en": "Easy (up to Lv 12)\nOn second thought...\nMedium (Lv 13-24)\nHard (Lv 25-36)\nVery hard (Lv 37+){F016}",
		"fr": "Facile (jusqu'au N12)\nTout compte fait...\nMoyen (N13-24)\nDifficile (N25-36)\nTrès difficile (N37+){F016}",
		"it": "Facile (fino al Lv 12)\nRipensandoci...\nMedio (Lv 13-24)\nDifficile (Lv 25-36)\nMolto difficile (Lv 37+){F016}",
		"es": "Fácil (hasta Nv 12)\nMe lo he pensado mejor...\nMedio (Nv 13-24)\nDifícil (Nv 25-36)\nMuy difícil (Nv 37+){F016}",
	}
	trainingWhichEmu = langText{
		"de": "Gegen wen wollt ihr kämpfen?",
		"en": "Who do you want to fight?",
		"fr": "Contre qui voulez-vous vous battre?",
		"it": "Contro chi volete combattere?",
		"es": "¿Contra quién queréis luchar?",
	}
	trainingBackEmu = langText{
		"de": "Doch nicht.", "en": "On second thought...", "fr": "Tout compte fait...", "it": "Ripensandoci...", "es": "Me lo he pensado mejor...",
	}
)

// practiceRanks: the level ranks of the emulator's practice battles (the
// highest level of a group's enemies), as in trainingRankEmu.
var practiceRanks = [4][2]int{{1, 12}, {13, 24}, {25, 36}, {37, 99}}

// practiceGroup: one practice battle: the game's enemy group and its line
// in the choice, in every language of the ROM.
type practiceGroup struct {
	ID   int
	Line langText
}

// practiceGroups picks four of the game's random-battle groups for each
// rank, spread over its levels, each led by another kind of enemy.
func (r *ROM) practiceGroups() ([4][]practiceGroup, error) {
	var out [4][]practiceGroup
	langs := r.romLangs()
	games := map[string]*Game{}
	var base *Game
	for _, l := range langs {
		g, err := LoadGame(r, l.ID)
		if err != nil {
			continue
		}
		games[l.Code] = g
		if base == nil || l.Code == "en" {
			base = g
		}
	}
	if base == nil {
		return out, fmt.Errorf("Übungskämpfe: Gegner nicht gefunden")
	}
	inTables := map[int]bool{}
	for _, t := range base.Tables {
		for k, gid := range t.Groups {
			if gid > 0 && t.Weights[k] > 0 {
				inTables[gid] = true
			}
		}
	}
	type cand struct {
		id, lv, lead int
	}
	en := map[int]Enemy{}
	for _, e := range base.Enemies {
		en[e.ID] = e
	}
	var cs [4][]cand
	for _, gr := range base.Groups {
		if !inTables[gr.ID] || gr.ID == trainingGroup {
			continue
		}
		ok, lv, lead := true, 0, 0
		for _, sl := range gr.Slots {
			if sl.Enemy == 0 || sl.Max <= 0 {
				continue
			}
			e, has := en[sl.Enemy]
			if !has || e.HP >= 1500 || strings.Contains(e.Name, "Djinni") || e.Name == "" {
				ok = false
				break
			}
			if lead == 0 {
				lead = sl.Enemy
			}
			lv = max(lv, e.Level)
		}
		if !ok || lead == 0 {
			continue
		}
		for k, rk := range practiceRanks {
			if lv >= rk[0] && lv <= rk[1] {
				cs[k] = append(cs[k], cand{gr.ID, lv, lead})
			}
		}
	}
	line := func(gid int) langText {
		t := langText{}
		for code, g := range games {
			names := map[int]string{}
			for _, e := range g.Enemies {
				names[e.ID] = e.Name
			}
			var parts []string
			for _, gr := range g.Groups {
				if gr.ID != gid {
					continue
				}
				for _, sl := range gr.Slots {
					if sl.Enemy == 0 || sl.Max <= 0 {
						continue
					}
					n := names[sl.Enemy]
					if sl.Max > 1 {
						n = fmt.Sprintf("%s x%d", n, sl.Max) // plain x: every font of the game has it
					}
					parts = append(parts, n)
				}
			}
			s := strings.Join(parts, ", ")
			if len([]rune(s)) > 26 && len(parts) > 1 {
				s = parts[0] + " +"
			}
			t[code] = s
		}
		return t
	}
	for k := range cs {
		c := cs[k]
		sort.SliceStable(c, func(a, b int) bool { return c[a].lv < c[b].lv || c[a].lv == c[b].lv && c[a].id < c[b].id })
		used := map[int]bool{}
		// four picks, spread over the rank's levels, each with another lead
		for pick := 0; pick < 4 && len(c) > 0; pick++ {
			want := (2*pick + 1) * len(c) / 8
			for d := 0; d < len(c); d++ {
				for _, i := range []int{want + d, want - d} {
					if i < 0 || i >= len(c) || used[c[i].lead] {
						continue
					}
					used[c[i].lead] = true
					out[k] = append(out[k], practiceGroup{c[i].id, line(c[i].id)})
					d = len(c)
					break
				}
			}
		}
	}
	return out, nil
}

// trainingCasesEmu: the keeper's question on a ROM built for emulators.
func trainingCasesEmu(p PlanFigur, hcell func(x, z float64) float64, msg func(langText) int, groups [4][]practiceGroup) ([]mCase, []areaEntrance) {
	rad := p.Dir * math.Pi / 180
	x, z := p.X+1.5*math.Sin(rad), p.Z-1.5*math.Cos(rad)
	back := planGameDir(math.Mod(p.Dir+180, 360))
	ent := areaEntrance{Nr: trainingEntrance, X: x, Y: hcell(x, z), Z: z, Dir: back}

	question := msg(trainingQuestion)
	choice := msg(trainingChoice)
	setup := msg(trainingSetupEmu)
	rank := msg(trainingRankEmu)
	which := msg(trainingWhichEmu)
	later := msg(trainingLater)
	notNow := []mCase{{Ops: []mOp{{Kind: "msg", A: later}}}}

	fight := func(gid int) []mCase {
		return []mCase{{Ops: []mOp{
			{Kind: "pos", A: trainingEntrance},
			{Kind: "fight", A: gid, B: trainingArea | trainingEntrance<<16, C: trainingArea | trainingEntrance<<16},
		}}}
	}
	// a rank's choice: its groups, the second answer (B) going back
	rankArm := func(gs []practiceGroup) []mCase {
		if len(gs) == 0 {
			return notNow
		}
		lines := make([]langText, 0, len(gs)+1)
		arms := [][]mCase{}
		for i, g := range gs {
			if i == 1 {
				lines = append(lines, trainingBackEmu)
				arms = append(arms, notNow)
			}
			lines = append(lines, g.Line)
			arms = append(arms, fight(g.ID))
		}
		if len(gs) == 1 {
			lines = append(lines, trainingBackEmu)
			arms = append(arms, notNow)
		}
		t := langText{}
		for _, code := range []string{"de", "en", "fr", "it", "es", ""} {
			var ls []string
			for _, l := range lines {
				ls = append(ls, l.in(code))
			}
			t[code] = strings.Join(ls, "\n") + "{F016}"
		}
		return []mCase{{Ops: []mOp{{Kind: "msg", A: which}, {Kind: "ask", A: msg(t), Arms: arms}}}}
	}
	own := []mCase{{Ops: []mOp{
		{Kind: "msg", A: setup},
		{Kind: "ask", A: rank, Arms: [][]mCase{rankArm(groups[0]), notNow, rankArm(groups[1]), rankArm(groups[2]), rankArm(groups[3])}},
	}}}
	ask := mCase{
		Conds: []mCond{{Flag: trainingPassed, Set: true}},
		Ops: []mOp{
			{Kind: "msg", A: question},
			{Kind: "ask", A: choice, Arms: [][]mCase{nil, notNow, own}},
		},
	}
	return []mCase{ask}, []areaEntrance{ent}
}
