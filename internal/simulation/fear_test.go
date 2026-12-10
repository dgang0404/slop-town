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
		if !found || !c.town.Entities[c.town.Mystery.Culprit].aware() {
			continue
		}
		c.town.ContentVersion = fearWaysVersion - 1
		m := *c.town.Mystery
		if len(m.Feared) != 0 {
			t.Fatal(seed, "feared before anyone asked", m.Feared)
		}
		r := ask(t, c, m.Culprit, "ask-culprit", LastNightLine)
		if r.Status != "accepted" {
			t.Fatal(seed, r)
		}
		if !slices.Equal(c.town.Mystery.Feared, []string{player}) {
			t.Fatal(seed, "the culprit doesn't fear the asker", c.town.Mystery.Feared, r.Message)
		}
		if !restores(t, c.town, c) {
			t.Fatal(seed, "doesn't restore", c.town.Validate())
		}
		awayFromIt(c)
		if !waitUntil(t, c, "night", func() bool { return c.town.Mystery.Disposed }) {
			continue
		}
		disposed++
		w := c.town.Entities[m.Weapon]
		kind, _ := c.town.weaponKind(w)
		if w.Placement.HolderID != "" || w.Placement.Cell != c.town.streetEnd() || w.CloseDetail != c.town.weaponTraceText(kind) {
			t.Fatal(seed, "the weapon isn't left at the far end of the street", w)
		}
		if c.town.disposing(c.clock.Tick()) {
			t.Fatal(seed, "the culprit goes on getting rid of it")
		}
		// The door: by day, with the culprit at home.
		home := c.town.homeOf(m.Culprit)
		if !waitUntil(t, c, "home", func() bool {
			at := c.town.Entities[m.Culprit].Placement.Cell
			return c.town.homeAt(at) == home && c.town.ClockMinute(c.clock.Tick()) >= 8*60 && slices.Equal(home.household(), []string{m.Culprit})
		}) {
			continue
		}
		moveTo(c.town, player, Placement{Cell: home.Outside})
		r = c.Submit(player, spatialProposal(c, "knock", ActionKnock, ActionArgs{Target: home.Door}))
		if !strings.Contains(r.Message, "opens the door a crack, sees it's you, and shuts it again.") || c.town.homeAt(c.town.Entities[player].Placement.Cell) == home {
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
	if c.town.Mystery.Disposed || c.town.disposing(c.clock.Tick()) {
		t.Fatal("the weapon was got rid of with nobody asking")
	}
	c.town.ContentVersion = fearVersion - 1
	if r := ask(t, c, c.town.Mystery.Culprit, "ask-culprit", LastNightLine); r.Status != "accepted" || len(c.town.Mystery.Feared) != 0 {
		t.Fatal("an older town's culprit fears the asker", r, c.town.Mystery.Feared)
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
		seat := h.Post
		seat.X, seat.Y = streetWalk, seat.Y+2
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
				want += ", with " + c.town.Entities[m.Culprit].Name + " beside " + c.town.objectFrom(narrationPronounVersion, m.Victim)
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
