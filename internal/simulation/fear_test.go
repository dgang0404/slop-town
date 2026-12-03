// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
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

// Asked about last night, the culprit fears the asker: that night they take
// the weapon from home and leave it at the far end of the street, its trace
// still on it, and they won't let the asker in again. Someone they don't
// fear is let in as before.
// The universal response remains the rule in version-112 saves.
func TestTheCulpritFears(t *testing.T) {
	disposed, shut := 0, 0
	for seed := range int64(12) {
		c, found := untilFoundLegacy(t, seed)
		if !found || !c.bakery.Entities[c.bakery.Mystery.Culprit].aware() {
			continue
		}
		c.bakery.ContentVersion = fearWaysVersion - 1
		m := *c.bakery.Mystery
		if len(m.Feared) != 0 {
			t.Fatal(seed, "feared before anyone asked", m.Feared)
		}
		r := ask(t, c, m.Culprit, "ask-culprit", LastNightLine)
		if r.Status != "accepted" {
			t.Fatal(seed, r)
		}
		if !slices.Equal(c.bakery.Mystery.Feared, []string{player}) {
			t.Fatal(seed, "the culprit doesn't fear the asker", c.bakery.Mystery.Feared, r.Message)
		}
		if !restores(t, c.bakery, c) {
			t.Fatal(seed, "doesn't restore", c.bakery.Validate())
		}
		awayFromIt(c)
		if !waitUntil(t, c, "night", func() bool { return c.bakery.Mystery.Disposed }) {
			continue
		}
		disposed++
		w := c.bakery.Entities[m.Weapon]
		kind, _ := c.bakery.weaponKind(w)
		if w.Placement.HolderID != "" || w.Placement.Cell != c.bakery.streetEnd() || w.CloseDetail != kind.Trace {
			t.Fatal(seed, "the weapon isn't left at the far end of the street", w)
		}
		if c.bakery.disposing(c.clock.Tick()) {
			t.Fatal(seed, "the culprit goes on getting rid of it")
		}
		// The door: by day, with the culprit at home.
		home := c.bakery.homeOf(m.Culprit)
		if !waitUntil(t, c, "home", func() bool {
			at := c.bakery.Entities[m.Culprit].Placement.Cell
			return c.bakery.homeAt(at) == home && c.bakery.ClockMinute(c.clock.Tick()) >= 8*60 && slices.Equal(home.household(), []string{m.Culprit})
		}) {
			continue
		}
		moveTo(c.bakery, player, Placement{Cell: home.Outside})
		r = c.Submit(player, spatialProposal(c, "knock", ActionKnock, ActionArgs{Target: home.Door}))
		if !strings.Contains(r.Message, "opens the door a crack, sees it's you, and shuts it again.") || c.bakery.homeAt(c.bakery.Entities[player].Placement.Cell) == home {
			t.Fatal(seed, "the culprit let in someone they fear", r.Message)
		}
		shut++
	}
	if disposed < 6 || shut < 2 {
		t.Fatal("the weapon was got rid of in", disposed, "towns and the door shut in", shut)
	}
}

// Nobody asked, the culprit keeps the weapon at home; and an older town's
// culprit fears nobody.
func TestNoFearUnasked(t *testing.T) {
	c, found := untilFound(t, 1)
	if !found {
		t.Skip("no crime in seed 1")
	}
	waitUntil(t, c, "night", func() bool { return false })
	if c.bakery.Mystery.Disposed || c.bakery.disposing(c.clock.Tick()) {
		t.Fatal("the weapon was got rid of with nobody asking")
	}
	c.bakery.ContentVersion = fearVersion - 1
	if r := ask(t, c, c.bakery.Mystery.Culprit, "ask-culprit", LastNightLine); r.Status != "accepted" || len(c.bakery.Mystery.Feared) != 0 {
		t.Fatal("an older town's culprit fears the asker", r, c.bakery.Mystery.Feared)
	}
}

// Whoever sees the victim struck down remembers seeing them fall, with the
// culprit if they saw them too, tells it when asked about last night, and
// it's a moment of their story.
func TestSeeingTheFall(t *testing.T) {
	saw := 0
	for seed := range int64(30) {
		c := mysteryTown(t, seed)
		awayFromIt(c)
		if !waitUntil(t, c, "evening", func() bool { return c.clock.Tick() >= c.bakery.Mystery.Evening }) {
			continue
		}
		waitUntil(t, c, "crime", func() bool { return c.bakery.Mystery.Done })
		if !c.bakery.Mystery.Done {
			continue
		}
		m := c.bakery.Mystery
		for id, notes := range c.bakery.Notebooks {
			i := slices.IndexFunc(notes, func(n NotebookEntry) bool { return n.Action == SightFall })
			if i < 0 {
				continue
			}
			if id == m.Culprit || id == m.Victim || notes[i].Subject != m.Victim || notes[i].Tick != m.CrimeTick {
				t.Fatal(seed, id, notes[i])
			}
			saw++
			beats, err := c.bakery.Beats(id, historyVisit(c))
			if err != nil {
				t.Fatal(err)
			}
			if !slices.ContainsFunc(beats, func(bt Beat) bool { return bt.Kind == BeatSawFall && bt.With == m.Victim }) {
				t.Fatal(seed, id, "seeing the fall isn't a moment of their story")
			}
			want := c.bakery.Entities[m.Victim].Name + " fall"
			if notes[i].Target == m.Culprit {
				want += ", with " + c.bakery.Entities[m.Culprit].Name + " beside them"
			}
			if got := c.bakery.observedAct(notes[i], "", ""); got != want {
				t.Fatal(seed, got, want)
			}
		}
		if !restores(t, c.bakery, c) {
			t.Fatal(seed, "doesn't restore", c.bakery.Validate())
		}
	}
	if saw == 0 {
		t.Fatal("nobody saw a fall in 30 towns")
	}
	t.Log(saw, "saw a fall")
}

func TestBrokenFearIsRejected(t *testing.T) {
	c, found := untilFound(t, 1)
	if !found {
		t.Skip("no crime in seed 1")
	}
	for name, breakIt := range map[string]func(m *Mystery){
		"the culprit fears themselves": func(m *Mystery) { m.Feared = []string{m.Culprit} },
		"fears a thing":                func(m *Mystery) { m.Feared = []string{m.Weapon} },
		"disposed fearing nobody":      func(m *Mystery) { m.Disposed = true },
	} {
		m := *c.bakery.Mystery
		breakIt(&m)
		was := c.bakery.Mystery
		c.bakery.Mystery = &m
		if c.bakery.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
		c.bakery.Mystery = was
	}
}
