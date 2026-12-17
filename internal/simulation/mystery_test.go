// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// mysteryPack is a complete mystery: both themes, three weapons, a motive
// and every narrator line.
func mysteryPack() Pack {
	return Pack{Ref: PackRef{"whodunit", 1}, Themes: []string{ThemeDeath, ThemeMystery},
		Weapons: &ListEdit[Weapon]{Entries: []Weapon{
			{"rolling-pin", "rolling pin", "a bruise at the temple", "a smear of flour on its handle", "long and round"},
			{"flat-iron", "flat iron", "a bruise at the back of the head", "a fresh scuff on its base", ""},
			{"trowel", "garden trowel", "a scrape along the arm", "fresh soil under its rim", ""},
		}},
		Motives: &ListEdit[Motive]{Entries: []Motive{{"debt", "owed {victim} money", ""}}},
		MysteryNarration: &ListEdit[NarrationLine]{Entries: []NarrationLine{
			{"found", "{victim} has been found in {place}."},
			{"wrong", "{accused} is hurt."},
			{"solved", "{culprit} did it, in {place}, with the {weapon}, to {victim}, because they {motive}."},
			{"escaped", "{culprit} got away. They {motive}."},
		}},
	}
}

// A mystery pack must bring both themes and every list; the base game has
// none of it; and a town made with it keeps the lists.
func TestMysteryLists(t *testing.T) {
	t.Parallel()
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
	if len(c.town.Content.Weapons) != 3 || !restores(t, c.town, c) {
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
		"motive too soon":    func(p *Pack) { p.MysteryNarration.Entries[0].Text = "{victim} is found; {motive}." },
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

// mysteryTown is a village made with a complete mystery pack.
func mysteryTown(t *testing.T, seed int64) *Coordinator {
	t.Helper()
	lists, err := ComposeContent([]Pack{mysteryPack()})
	if err != nil {
		t.Fatal(err)
	}
	return townWith(t, seed, TownTown, 0, -1, lists)
}

// The seed decides the mystery: a victim and a culprit among the grown-up
// townsfolk, a weapon, a motive, a place and an evening. Every weapon is a
// real thing in town; the murder weapon is kept at the culprit's home.
func TestTheMysterySetup(t *testing.T) {
	t.Parallel()
	places, victims := map[string]bool{}, map[string]bool{}
	for seed := range int64(12) {
		c := mysteryTown(t, seed)
		b := c.town
		m := b.Mystery
		if m == nil || m.Victim == m.Culprit || b.isChild(m.Victim) || b.isChild(m.Culprit) || !b.isTownsfolk(m.Victim) {
			t.Fatal(seed, m)
		}
		places[m.Place], victims[m.Victim] = true, true
		if minute := b.ClockMinute(m.Evening); minute < crimeEarliest || minute > crimeLatest || townDay(m.Evening) != 1 {
			t.Fatal(seed, "evening at", minute)
		}
		for _, w := range b.Content.Weapons {
			id := "town/" + weaponPrefix + w.ID
			e := b.Entities[id]
			pos, err := b.PositionOf(id)
			if e.Weapon != w.ID || err != nil {
				t.Fatal(seed, id, e, err)
			}
			if h := b.homeAt(pos); h != nil && h.livesIn(m.Victim) && id != m.Weapon {
				t.Fatal(seed, "a red herring kept with the victim") // The murder weapon may be, if they live with the culprit.
			}
			if (id == m.Weapon) != (b.homeAt(pos) != nil && b.homeAt(pos).livesIn(m.Culprit)) {
				t.Fatal(seed, id, "isn't where it should be")
			}
		}
		if !restores(t, b, c) {
			t.Fatal(seed, "doesn't restore")
		}
	}
	if len(places) != 2 || len(victims) < 4 {
		t.Fatal("the seed hardly varies the mystery", places, len(victims))
	}
	if b := townWith(t, 42, TownTown, 0, -1, nil).town; b.Mystery != nil {
		t.Fatal("a town without the pack has a mystery")
	}
	for name, breakIt := range map[string]func(*Town){
		"same person":   func(b *Town) { b.Mystery.Culprit = b.Mystery.Victim },
		"the baker":     func(b *Town) { b.Mystery.Victim = "town/nobody" },
		"unknown place": func(b *Town) { b.Mystery.Place = "moon" },
		"noon":          func(b *Town) { b.Mystery.Evening = 5 * 60 },
		"no motive":     func(b *Town) { b.Mystery.Motive = "boredom" },
		"not a weapon":  func(b *Town) { b.Mystery.Weapon = b.startingUtensilID() },
		"stray weapon": func(b *Town) {
			withTraits(b, b.startingUtensilID(), func(e *SpatialEntity) { e.Weapon = "rolling-pin" })
		},
		"no theme": func(b *Town) { b.Content.Themes = []string{ThemeDeath} },
	} {
		b := mysteryTown(t, 42).town
		breakIt(b)
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
}

// Knocking on a home's door brings whoever is in: they let in a neighbour, or
// someone they've been introduced to, and leave a stranger on the step.
func TestVisiting(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := townWith(t, 42, TownVillage, 0, 0, nil)
	b := c.town
	// A home whose owner is in, not out at work (staff.go), and a neighbour.
	i := slices.IndexFunc(b.Homes, func(h Home) bool { return !b.isStaffMember(h.Owner) && b.atHome(b.Entities[h.Owner].Placement.Cell) })
	h := b.Homes[i]
	host := h.Owner
	neighbour := ""
	for j, other := range b.Homes {
		if j != i && !b.isStaffMember(other.Owner) {
			neighbour = other.Owner
			break
		}
	}
	moveTo(b, player, Placement{Cell: h.Outside})
	r := c.Submit(player, spatialProposal(c, "knock", ActionKnock, ActionArgs{Target: h.Door}))
	// A stranger isn't let in; the host steps out to see who it is, and stays a few minutes to talk (talk_pause.go).
	if r.Status != "accepted" || !strings.Contains(r.Message, "opens the door and steps out to see who it is.") || c.town.atHome(c.town.Entities[player].Placement.Cell) ||
		c.town.Entities[host].Placement.Cell != h.Outside || c.town.Entities[host].PausedUntil <= c.clock.Tick() {
		t.Fatal(r)
	}
	moveTo(c.town, host, Placement{Cell: h.Entry})
	// A neighbour is let in, and goes out again the usual way.
	moveTo(c.town, neighbour, Placement{Cell: h.Outside})
	r = c.Submit(neighbour, spatialProposal(c, "visit", ActionKnock, ActionArgs{Target: h.Door}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "lets you in.") || c.town.homeAt(c.town.Entities[neighbour].Placement.Cell) == nil {
		t.Fatal(r)
	}
	if r := c.Submit(neighbour, spatialProposal(c, "leave", ActionGoOut, ActionArgs{})); r.Status != "accepted" || c.town.Entities[neighbour].Placement.Cell != h.Outside {
		t.Fatal(r)
	}
	// Introduced, the player is let in too.
	moveTo(c.town, host, Placement{Cell: h.Outside})
	if r := c.Submit(player, spatialProposal(c, "hello", ActionIntroduce, ActionArgs{Target: host})); r.Status != "accepted" {
		t.Fatal(r)
	}
	moveTo(c.town, host, Placement{Cell: h.Entry})
	if r := c.Submit(player, spatialProposal(c, "again", ActionKnock, ActionArgs{Target: h.Door})); !strings.Contains(r.Message, "lets you in.") {
		t.Fatal(r)
	}
	if !restores(t, c.town, c) {
		t.Fatal("doesn't restore")
	}
}
