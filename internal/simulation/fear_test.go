// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"testing"
)

// waitUntil has the player wait a minute at a time until done says so, for at most a day.
func waitUntil(t *testing.T, c *Coordinator, name string, done func() bool) bool {
	t.Helper()
	for minute := range minutesPerDay {
		if done() {
			return true
		}
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint(name, "-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(name, minute, r)
		}
	}
	return done()
}

// Nobody asked, the culprit keeps the weapon at home; and an older town's
// culprit fears nobody.
func TestNoFearUnasked(t *testing.T) {
	t.Parallel()
	c, found := untilFound(t, 1)
	if !found {
		t.Skip("no crime in seed 1")
	}
	waitUntil(t, c, "night", func() bool { return false })
	if c.town.Mystery.Disposed || c.town.disposing(c.clock.Tick()) {
		t.Fatal("the weapon was got rid of with nobody asking")
	}
}

// nearerTheEnd seats the guest and the clerk as far from the street's end as
// the table was before the street cast's flats lengthened the street
// (cast_homes.go): from the table itself, the far end is now too far to see
// clearly in the evening.
func nearerTheEnd(c *Coordinator) {
	b := c.town
	for _, id := range b.castIDs() {
		h := b.homeOf(id)
		if h == nil || (h.Post == CellPosition{}) {
			continue
		}
		seat := b.streetPlan(b.streetStations()).stationSquare(1) // Down the street a little (street_plan.go).
		h.Post = seat
		moveTo(b, id, Placement{Cell: seat})
		e := b.Entities[id]
		e.Seated = true
		b.Entities[id] = e
	}
}

// Whoever sees the victim struck down remembers seeing them fall, with the
// culprit if they saw them too, tells it when asked about last night, and
// it's a moment of their story.
func TestSeeingTheFall(t *testing.T) {
	t.Parallel()
	saw := 0
	for seed := range int64(30) {
		c := mysteryTown(t, seed)
		awayFromIt(c)
		nearerTheEnd(c)
		if !waitUntil(t, c, "evening", func() bool { return c.clock.Tick() >= c.town.Mystery.Evening }) {
			continue
		}
		waitUntil(t, c, "crime", func() bool { return c.town.Mystery.Done })
		if !c.town.Mystery.Done {
			continue
		}
		m := c.town.Mystery
		for id, notes := range c.town.Notebooks {
			i := slices.IndexFunc(notes, func(n NotebookEntry) bool { return n.Action == SightFall })
			if i < 0 {
				continue
			}
			if id == m.Culprit || id == m.Victim || notes[i].Subject != m.Victim || notes[i].Tick != m.CrimeTick {
				t.Fatal(seed, id, notes[i])
			}
			saw++
			beats, err := c.town.Beats(id, historyVisit(c))
			if err != nil {
				t.Fatal(err)
			}
			if !slices.ContainsFunc(beats, func(bt Beat) bool { return bt.Kind == BeatSawFall && bt.With == m.Victim }) {
				t.Fatal(seed, id, "seeing the fall isn't a moment of their story")
			}
			want := c.town.Entities[m.Victim].Name + " fall"
			if notes[i].Target == m.Culprit {
				want += ", with " + c.town.Entities[m.Culprit].Name + " beside " + c.town.pronounObject(m.Victim)
			}
			if got := c.town.observedAct(notes[i], "", ""); got != want {
				t.Fatal(seed, got, want)
			}
		}
		if !restores(t, c.town, c) {
			t.Fatal(seed, "doesn't restore", c.town.Validate())
		}
	}
	if saw == 0 {
		t.Fatal("nobody saw a fall in 30 towns")
	}
	t.Log(saw, "saw a fall")
}

func TestBrokenFearIsRejected(t *testing.T) {
	t.Parallel()
	c, found := untilFound(t, 1)
	if !found {
		t.Skip("no crime in seed 1")
	}
	for name, breakIt := range map[string]func(m *Mystery){
		"the culprit fears themselves": func(m *Mystery) { m.Feared = []string{m.Culprit} },
		"fears a thing":                func(m *Mystery) { m.Feared = []string{m.Weapon} },
		"disposed fearing nobody":      func(m *Mystery) { m.Disposed = true },
	} {
		m := *c.town.Mystery
		breakIt(&m)
		was := c.town.Mystery
		c.town.Mystery = &m
		if c.town.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
		c.town.Mystery = was
	}
}
