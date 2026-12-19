// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// The law comes: an officer who sees a fight sends every officer after
// whoever started it, and they're held in the cell for a time that follows
// the harm done, then let out onto the street.
func TestTheLawComes(t *testing.T) {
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
	moveTo(b, officers[0], Placement{Cell: b.Entities[victim].Placement.Cell}) // Standing right there.
	for range 10 {
		if r := submit(ActionAttack, ActionArgs{Target: victim}); r.Status == "accepted" && strings.HasPrefix(r.Message, "You hit ") || c.town.Entities[player].HeldUntil > 0 {
			break
		}
		moveTo(c.town, player, Placement{Cell: c.town.Entities[victim].Placement.Cell})
	}
	coming := 0
	for _, o := range c.town.Callouts {
		if o.Offender == player {
			coming++
		}
	}
	if c.town.Entities[player].HeldUntil == 0 && coming < 2 {
		t.Fatal("not enough officers come", coming, c.town.Callouts)
	}
	for range 30 {
		if c.town.Entities[player].HeldUntil > 0 {
			break
		}
		submit(ActionWait, ActionArgs{})
	}
	b = c.town
	p := b.Entities[player]
	if p.HeldUntil == 0 || p.Placement.Cell != b.lockUp() {
		t.Fatal("not taken away", p.HeldUntil, p.Placement.Cell)
	}
	if len(b.Record) == 0 || b.Record[0].Offender != player || b.Record[0].Victim != victim {
		t.Fatal("no record", b.Record)
	}
	served := p.HeldUntil - c.clock.Tick()
	if served < 60 || served > c.town.minutes(mostServed) {
		t.Fatal("held for", served)
	}
	if r := submit(ActionGoOut, ActionArgs{}); r.Status == "accepted" || !strings.Contains(r.Message, "locked") {
		t.Fatal("walked out of the cell", r.Status, r.Message)
	}
	if !restores(t, c.town, c) {
		t.Fatal("doesn't restore")
	}
	released := false
	for range c.town.number(mostServed) + 1 {
		if r := submit(ActionWait, ActionArgs{}); strings.Contains(r.Message, "free to go") {
			released = true
			break
		}
	}
	if !released || c.town.Entities[player].HeldUntil != 0 || c.town.Entities[player].Placement.Cell != c.town.station().Outside {
		t.Fatal("not let out", released, c.town.Entities[player].HeldUntil)
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
}
