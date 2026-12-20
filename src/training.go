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
// The keeper's own rows (European release, area 28, overlay 33): scripts by
// story flag; 0x843 is set once the basic training is passed.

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

// trainingCases: the keeper's question (before his own rows) and the entrance
// the battle returns to.
func trainingCases(p PlanFigur, hcell func(x, z float64) float64, msg func(string) int) ([]mCase, []areaEntrance) {
	rad := p.Dir * math.Pi / 180
	x, z := p.X+1.5*math.Sin(rad), p.Z-1.5*math.Cos(rad)
	back := planGameDir(math.Mod(p.Dir+180, 360))
	ent := areaEntrance{Nr: trainingEntrance, X: x, Y: hcell(x, z), Z: z, Dir: back}

	question := msg("Willkommen zurück! Ihr kennt das\nTrainingsgelände ja schon.{F001}Ihr könnt es noch einmal versuchen,\noder ihr übt in einem Kampf, den ihr\neuch selbst zusammenstellt.")
	// B (cancel) answers 1, so the harmless answer is the second
	choice := msg("Das Gelände!\nJetzt nicht.\nEigene Kämpfe!{F016}")
	setup := msg("Dann stellt euch euren Kampf\nzusammen: Gegner, ihre Stärke und\nwer von euch kämpft.{F001}Ihr bekommt einen Teil der Erfahrung,\nje stärker die Gegner, desto mehr.{F001}Und wer eine Gegnerart zum ersten Mal\nmit doppelter Stärke besiegt, dem\ngebe ich ihre Belohnung!")
	ready := msg("Los geht's!\nDoch nicht.{F016}")
	later := msg("Kommt wieder, wenn ihr üben wollt!")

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
