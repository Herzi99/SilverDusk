package main

import "testing"

// A stage set (a town of a helper's scene package) builds even when its
// exits lead into towns the package does not have; an own town does not.
func TestKulisseExits(t *testing.T) {
	mk := func(k *PlanKulisse) *Projekt {
		return &Projekt{Staedte: []Plan{{
			Name: "Hafen", Kulisse: k,
			Marken: []PlanMark{{Typ: "eingang", ID: 2}, {Typ: "ausgang", ID: 0, Ziel: &PlanZiel{Typ: "stadt", Stadt: "Fehlt"}},
				{Typ: "ausgang", ID: 1, Ziel: &PlanZiel{Typ: "welt"}}},
			Objekte: []PlanObj{{Innen: &PlanZiel{Typ: "stadt", Stadt: "Raum"}}},
		}}}
	}
	if err := mk(nil).resolve(); err == nil {
		t.Fatal("an own town with a missing goal must stop the build")
	}
	pr := mk(&PlanKulisse{Von: "prOwner"})
	if err := pr.resolve(); err != nil {
		t.Fatal(err)
	}
	c := pr.Staedte[0]
	for _, m := range c.Marken[1:] {
		if m.Area != townSlots[0].Area || m.Ent != 2 {
			t.Fatalf("exit %d: area %d ent %d", m.ID, m.Area, m.Ent)
		}
	}
	if c.Objekte[0].Innen.Gebiet != townSlots[0].Area {
		t.Fatal("door of a missing room")
	}
}
