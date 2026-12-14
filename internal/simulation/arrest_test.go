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
	if served < 60 || served > mostServed {
		t.Fatal("held for", served)
	}
	if r := submit(ActionGoOut, ActionArgs{}); r.Status == "accepted" || !strings.Contains(r.Message, "locked") {
		t.Fatal("walked out of the cell", r.Status, r.Message)
	}
	if !restores(t, c.town, c) {
		t.Fatal("doesn't restore")
	}
	released := false
	for range mostServed + 1 {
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

// Townsfolk are taken away by the same rules, and whoever sees it trusts
// them less and tells it on.
func TestTakenAwaySeen(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownTown, 0, -1, nil)
	b := c.town
	officers := staffOf(b.station())
	var ids []string
	for n := 1; len(ids) < 3; n++ {
		if id := b.TownsfolkID(n); !slices.Contains(officers, id) {
			ids = append(ids, id)
		}
	}
	offender, victim, witness := ids[0], ids[1], ids[2]
	at := b.Entities[offender].Placement.Cell
	for _, id := range []string{victim, witness, officers[0]} {
		moveTo(b, id, Placement{Cell: at})
	}
	blow := Event{Scope: c.scope, Sequence: 900, Tick: 600, ActorID: offender, Kind: "actor_attacked", Payload: EventPayload{Target: victim, Delta: 2, Destination: at}}
	b.struck(blow)
	b.witnessFight(blow)
	i := slices.IndexFunc(b.Callouts, func(o Callout) bool { return o.Officer == officers[0] })
	if i < 0 || b.Callouts[i].Offender != offender || b.Callouts[i].Harm != 2 {
		t.Fatal("the officer didn't come for them", b.Callouts)
	}
	effect := b.arrest(officers[0], b.Entities[officers[0]], b.Callouts[i])
	if effect.payload.Delta != 3*60 {
		t.Fatal("served", effect.payload.Delta)
	}
	trust := b.Entities[witness].Trust[offender]
	taken := Event{Scope: c.scope, Sequence: 901, Tick: 601, ActorID: officers[0], Kind: effect.kind, Payload: effect.payload}
	b.takenAway(taken)
	if b.Entities[offender].HeldUntil != 601+3*60 || len(b.Record) != 1 || b.Record[0].Harm != 2 {
		t.Fatal("not held", b.Entities[offender].HeldUntil, b.Record)
	}
	seen := b.Notebooks[witness]
	if len(seen) == 0 || seen[len(seen)-1].Action != SightArrest || b.Entities[witness].Trust[offender] >= trust {
		t.Fatal("the witness didn't see it", seen)
	}
	if slices.ContainsFunc(b.Callouts, func(o Callout) bool { return o.Offender == offender }) {
		t.Fatal("still after them", b.Callouts)
	}
	// It's a moment of both their stories.
	visit := func(f func(Event) error) error { return f(taken) }
	for who, want := range map[string]Beat{witness: {Kind: BeatSawTaken, With: offender}, offender: {Kind: BeatTaken, With: officers[0]}} {
		beats, err := b.Beats(who, visit)
		if err != nil || !slices.ContainsFunc(beats, func(x Beat) bool { return x.Kind == want.Kind && x.With == want.With }) {
			t.Fatal(who, "has no", want.Kind, "beat:", beats, err)
		}
	}
	if b.Entities[offender].WrongAt != 600 {
		t.Fatal("the blow doesn't weigh on them", b.Entities[offender].WrongAt)
	}
}
