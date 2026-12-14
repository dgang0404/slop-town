// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// fightUntilTaken has the player attack a townsperson beside an officer, then
// wait until they're taken to the cell. It reports the townsperson.
func fightUntilTaken(t *testing.T, c *Coordinator, submit func(ActionKind, ActionArgs) Result) string {
	t.Helper()
	const player = "town/player"
	b := c.town
	officers := staffOf(b.station())
	victim := ""
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); b.Entities[id].aware() && !slices.Contains(officers, id) {
			victim = id
			break
		}
	}
	moveTo(b, player, Placement{Cell: b.Entities[victim].Placement.Cell})
	moveTo(b, officers[0], Placement{Cell: b.Entities[victim].Placement.Cell})
	submit(ActionAttack, ActionArgs{Target: victim})
	for range 60 {
		if c.town.Entities[player].HeldUntil > 0 {
			return victim
		}
		submit(ActionWait, ActionArgs{})
	}
	t.Fatal("never taken away")
	return ""
}

// Turning back time: the town goes back to just before the blow, the player
// keeps their experience and a note that counts, and the keepsake differs
// each time. Refusing means serving the time.
func TestTurnBackTime(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := townWith(t, 42, TownTown, 0, -1, nil)
	turn := 0
	submit := func(action ActionKind, args ActionArgs) Result {
		turn++
		return c.Submit(player, spatialProposal(c, fmt.Sprint("turn-", turn), action, args))
	}
	for range 2*60 + 20 {
		submit(ActionWait, ActionArgs{})
	}
	if r := submit(ActionTurnBack, ActionArgs{}); r.Status == "accepted" {
		t.Fatal("turned back time with nothing done")
	}
	var seen []string
	for round := 1; round <= 2; round++ {
		before := c.town.Entities[player].Placement
		events := len(c.kept())
		victim := fightUntilTaken(t, c, submit)
		if c.town.Deed == nil || c.town.Keepsake == "" || slices.Contains(seen, c.town.Keepsake) {
			t.Fatal("no fresh keepsake", round, c.town.Keepsake, seen)
		}
		seen = append(seen, c.town.Keepsake)
		p := c.town.Entities[player]
		p.Charm++ // Something learned in the cell.
		c.town.Entities[player] = p
		charm := p.Charm
		r := submit(ActionTurnBack, ActionArgs{})
		if r.Status != "accepted" || !strings.Contains(r.Message, "from the shelf") {
			t.Fatal(round, r.Status, r.Message)
		}
		b := c.town
		me := b.Entities[player]
		if me.HeldUntil != 0 || me.Hurt != 0 || len(b.Record) != 0 || b.Deed != nil || b.Keepsake != "" || me.Charm != charm {
			t.Fatal("not turned back", me.HeldUntil, me.Hurt, b.Record, me.Charm, charm)
		}
		if b.Note == nil || b.Note.Count != round || b.Entities[b.rewindNoteID()].Placement.HolderID != player {
			t.Fatal("no note", b.Note)
		}
		if b.Entities[victim].Hurt != 0 {
			t.Fatal("the townsperson is still hurt")
		}
		if got := len(c.kept()); got != events+2 {
			t.Fatal("history not undone", events, got)
		}
		if err := b.Validate(); err != nil {
			t.Fatal(err)
		}
		if !restores(t, b, c) {
			t.Fatal("doesn't restore")
		}
		moveTo(b, player, before) // Back where the next round starts.
	}
	if r := submit(ActionRead, ActionArgs{Target: c.town.rewindNoteID()}); !strings.Contains(r.Message, "Time turned back twice.") {
		t.Fatal(r.Status, r.Message)
	}
	// Refusing: the offer goes, and the time is served.
	fightUntilTaken(t, c, submit)
	if r := submit(ActionRefuse, ActionArgs{}); r.Status != "accepted" || c.town.Deed != nil || c.town.Keepsake != "" {
		t.Fatal("refused", r.Status, r.Message)
	}
	if r := submit(ActionTurnBack, ActionArgs{}); r.Status == "accepted" || c.town.Entities[player].HeldUntil == 0 {
		t.Fatal("turned back after refusing")
	}
}
