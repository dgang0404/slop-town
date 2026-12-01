// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// mysteryPack is a complete mystery: both themes, three weapons, a motive
// and every narrator line.
func mysteryPack() Pack {
	return Pack{Ref: PackRef{"whodunit", 1}, Themes: []string{ThemeDeath, ThemeMystery},
		Weapons: &ListEdit[Weapon]{Entries: []Weapon{
			{"rolling-pin", "rolling pin", "a bruise at the temple", "a smear of flour on its handle"},
			{"flat-iron", "flat iron", "a bruise at the back of the head", "a fresh scuff on its base"},
			{"trowel", "garden trowel", "a scrape along the arm", "fresh soil under its rim"},
		}},
		Motives: &ListEdit[Motive]{Entries: []Motive{{"debt", "owed {victim} money"}}},
		MysteryNarration: &ListEdit[NarrationLine]{Entries: []NarrationLine{
			{"found", "{victim} has been found in {place}."},
			{"wrong", "{accused} is hurt."},
			{"solved", "{culprit} did it, in {place}, with the {weapon}, to {victim}."},
			{"escaped", "{culprit} got away."},
		}},
	}
}

// A mystery pack must bring both themes and every list; the base game has
// none of it; and a town made with it keeps the lists.
func TestMysteryLists(t *testing.T) {
	lists, err := ComposeContent([]Pack{mysteryPack()})
	if err != nil {
		t.Fatal(err)
	}
	if len(lists.Weapons) != 3 || len(lists.Motives) != 1 || len(lists.MysteryNarration) != 4 {
		t.Fatal(lists)
	}
	if base, _ := ComposeContent(nil); len(base.Weapons) != 0 || len(base.Motives) != 0 || len(base.MysteryNarration) != 0 {
		t.Fatal("the base game has mystery lists")
	}
	c := townWith(t, 42, TownVillage, 0, -1, lists)
	if len(c.bakery.Content.Weapons) != 3 || !restores(t, c.bakery, c) {
		t.Fatal("a mystery town doesn't keep its lists")
	}
	for name, change := range map[string]func(*Pack){
		"no death theme":     func(p *Pack) { p.Themes = []string{ThemeMystery} },
		"no mystery theme":   func(p *Pack) { p.Themes = []string{ThemeDeath} },
		"two weapons":        func(p *Pack) { p.Weapons.Entries = p.Weapons.Entries[:2] },
		"no motives":         func(p *Pack) { p.Motives = nil },
		"no escape line":     func(p *Pack) { p.MysteryNarration.Entries = p.MysteryNarration.Entries[:3] },
		"unknown moment":     func(p *Pack) { p.MysteryNarration.Entries[0].ID = "teatime" },
		"wrong placeholder":  func(p *Pack) { p.MysteryNarration.Entries[1].Text = "{culprit} is hurt." },
		"motive placeholder": func(p *Pack) { p.Motives.Entries[0].Text = "owed {player} money" },
		"weapon braces":      func(p *Pack) { p.Weapons.Entries[0].Trace = "flour on {victim}" },
		"empty harm":         func(p *Pack) { p.Weapons.Entries[0].Harm = "" },
	} {
		p := mysteryPack()
		p.Weapons.Entries = append([]Weapon(nil), p.Weapons.Entries...)
		p.MysteryNarration.Entries = append([]NarrationLine(nil), p.MysteryNarration.Entries...)
		p.Motives.Entries = append([]Motive(nil), p.Motives.Entries...)
		change(&p)
		if _, err := ComposeContent([]Pack{p}); err == nil {
			t.Fatal(name, "was accepted")
		} else if name == "no escape line" && !strings.Contains(err.Error(), `"escaped"`) {
			t.Fatal(err)
		}
	}
}
