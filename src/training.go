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

import "math"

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
