package main

// Inns and healers of a mod's own: a person who offers a night (or healing)
// for a price of the mod's choosing, with the mod's own words.
//
// Talking to them runs a callback (as the missions' do, mission.go): their
// greeting, a yes/no choice, and on yes the price is paid from the party's
// coins (game state +0x2be8), then everyone is healed in the game state:
// character k at +0x28+k*0x15c, max HP +0x4e, max PP +0x50, HP +0x52,
// PP +0x54 (the layout Silver Dawn's quick heal reads). An inn leaves the
// downed down unless it revives; a healer brings the downed back.

import (
	"errors"
	"strings"
)

// FigFunktion: what a person offers.
type FigFunktion struct {
	Art   string `json:"art"`   // "gasthaus" or "heiler"
	Preis int    `json:"preis"` // coins
	// Wiederbeleben: an inn brings the downed back too
	Wiederbeleben bool `json:"wiederbeleben,omitempty"`
	// the person's words; empty: Silver Dusk's own (funktionWords)
	Frage   string `json:"frage,omitempty"`   // the offer, before yes/no
	Danach  string `json:"danach,omitempty"`  // after paying
	ZuWenig string `json:"zuWenig,omitempty"` // not enough coins
	Nein    string `json:"nein,omitempty"`    // no thanks
	Tr      trMap  `json:"tr,omitempty"`
}

// the price stands where the words say {preis}
var funktionWords = map[string]map[string]langText{
	"gasthaus": {
		"frage": {
			"de": "Willkommen im Gasthaus!{F001}Eine Nacht kostet {preis} Münzen. Möchtet ihr übernachten?",
			"en": "Welcome to the inn!{F001}A night costs {preis} coins. Would you like to stay?",
			"fr": "Bienvenue à l'auberge!{F001}Une nuit coûte {preis} pièces. Voulez-vous rester?",
			"it": "Benvenuti alla locanda!{F001}Una notte costa {preis} monete. Volete pernottare?",
			"es": "¡Bienvenidos a la posada!{F001}Una noche cuesta {preis} monedas. ¿Queréis quedaros?",
		},
		"danach": {
			"de": "Guten Morgen! Ich hoffe, ihr habt gut geschlafen.{F001}Gute Reise!",
			"en": "Good morning! I hope you slept well.{F001}Safe travels!",
			"fr": "Bonjour! J'espère que vous avez bien dormi.{F001}Bon voyage!",
			"it": "Buongiorno! Spero che abbiate dormito bene.{F001}Buon viaggio!",
			"es": "¡Buenos días! Espero que hayáis dormido bien.{F001}¡Buen viaje!",
		},
	},
	"heiler": {
		"frage": {
			"de": "Seid gegrüßt. Ich heile euch und hole Gefallene zurück.{F001}Das kostet {preis} Münzen. Soll ich euch helfen?",
			"en": "Greetings. I heal the weary and bring back the fallen.{F001}It costs {preis} coins. Shall I help you?",
			"fr": "Salutations. Je soigne les blessés et ramène ceux qui sont tombés.{F001}Cela coûte {preis} pièces. Dois-je vous aider?",
			"it": "Salute a voi. Curo i feriti e riporto indietro i caduti.{F001}Costa {preis} monete. Volete il mio aiuto?",
			"es": "Saludos. Curo a los heridos y devuelvo a los caídos.{F001}Cuesta {preis} monedas. ¿Os ayudo?",
		},
		"danach": {
			"de": "Es ist vollbracht. Geht mit neuer Kraft!",
			"en": "It is done. Go with new strength!",
			"fr": "C'est fait. Allez avec de nouvelles forces!",
			"it": "È fatto. Andate con nuove forze!",
			"es": "Hecho está. ¡Id con nuevas fuerzas!",
		},
	},
	"": {
		"zuWenig": {
			"de": "Oh, dafür reichen eure Münzen leider nicht.",
			"en": "Oh, I'm afraid you don't have enough coins.",
			"fr": "Oh, vous n'avez hélas pas assez de pièces.",
			"it": "Oh, purtroppo non avete abbastanza monete.",
			"es": "Vaya, no tenéis suficientes monedas.",
		},
		"nein": {
			"de": "Kommt jederzeit wieder!",
			"en": "Come back any time!",
			"fr": "Revenez quand vous voulez!",
			"it": "Tornate quando volete!",
			"es": "¡Volved cuando queráis!",
		},
		"wahl": {
			"de": "Ja, bitte.\nNein, danke.{F016}",
			"en": "Yes, please.\nNo, thanks.{F016}",
			"fr": "Oui, merci.\nNon, merci.{F016}",
			"it": "Sì, grazie.\nNo, grazie.{F016}",
			"es": "Sí, por favor.\nNo, gracias.{F016}",
		},
	},
}

// funktionCases: the talk case of an inn or healer.
func (r *ROM) funktionCases(f PlanFigur, msg func(langText) int) ([]mCase, error) {
	fn := f.Funktion
	if fn.Art != "gasthaus" && fn.Art != "heiler" {
		return nil, errors.New("unknown function of a person")
	}
	if fn.Preis < 0 || fn.Preis > 99999 {
		return nil, errors.New("price must be 0 to 99999 coins")
	}
	price := itoa(fn.Preis)
	text := func(key, own string) int {
		var t langText
		if strings.TrimSpace(own) != "" {
			t = r.lt(own, fn.Tr[key])
		} else if d, ok := funktionWords[fn.Art][key]; ok {
			t = d
		} else {
			t = funktionWords[""][key]
		}
		out := langText{}
		for l, v := range t {
			out[l] = strings.ReplaceAll(v, "{preis}", price)
		}
		return msg(out)
	}
	revive := 0
	if fn.Art == "heiler" || fn.Wiederbeleben {
		revive = 1
	}
	paid := []mCase{{Ops: []mOp{{Kind: "rest", B: revive}, {Kind: "msg", A: text("danach", fn.Danach)}}}}
	broke := []mCase{{Ops: []mOp{{Kind: "msg", A: text("zuWenig", fn.ZuWenig)}}}}
	yes := []mCase{{Ops: []mOp{{Kind: "pay", A: fn.Preis, Arms: [][]mCase{paid, broke}}}}}
	no := []mCase{{Ops: []mOp{{Kind: "msg", A: text("nein", fn.Nein)}}}}
	return []mCase{{Ops: []mOp{
		{Kind: "msg", A: text("frage", fn.Frage)},
		{Kind: "ask", A: text("wahl", ""), Arms: [][]mCase{yes, no}},
	}}}, nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}
