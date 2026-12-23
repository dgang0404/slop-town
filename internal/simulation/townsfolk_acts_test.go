// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Townsfolk warn those they're fond of, make up sightings if they lean to
// denying things, and promise to pay back, by seeded daily chances.
func TestTownsfolkChooseActs(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	var folk []string
	for _, id := range b.sortedActors() {
		if id != player && b.isTownsfolk(id) {
			folk = append(folk, id)
		}
	}
	if len(folk) < 3 {
		t.Skip("too few townsfolk")
	}
	a, z, kai := folk[0], "", ""
	for _, id := range folk[1:] {
		if z == "" && b.knowsForTalk(a, id) {
			z = id
		} else if kai == "" {
			kai = id
		}
	}
	if z == "" || kai == "" {
		t.Skip("nobody they know")
	}
	street := b.Entities[player].Placement
	street.Cell = b.workplaceDoorstep()
	for _, id := range []string{a, z} {
		e := b.Entities[id]
		e.WakeAt, e.Placement, e.Asleep, e.HeldUntil, e.PausedUntil, e.BusyUntil = 0, street, false, 0, 0, 0
		b.Entities[id] = e
	}
	e := b.Entities[a]
	e.Affection = map[string]int{z: 10}
	e.Trust = map[string]int{kai: -3}
	b.Entities[a] = e
	warned := 0
	for day := int64(0); day < 60; day++ {
		tick := 20*60 + day*24*60
		b.now = tick
		if got := b.warnTurn(a, tick, spatialEffect{}); got.kind != "" {
			if got.payload.Target != z || got.payload.Dialogue.Statement.Intent != WarnIntent || got.payload.Dialogue.Statement.Topic != kai || got.payload.Dialogue.Reply == "" {
				t.Fatalf("%+v", got.payload)
			}
			warned++
			trust := b.Entities[z].Trust[kai]
			for range 2 {
				b.noteWarning(Event{Kind: "actors_conversed", ActorID: a, Tick: tick, Payload: EventPayload{Target: z, Dialogue: Exchange{Statement: got.payload.Dialogue.Statement, Delivery: "taken"}}})
			}
			if b.Entities[z].Trust[kai] < trust-1 {
				t.Fatal("warned again, trusted less again")
			}
			b.noteTownsfolkAct(Event{Kind: "actors_conversed", ActorID: a, Tick: tick, Payload: got.payload})
			if b.warnTurn(a, tick+1, spatialEffect{}).kind != "" {
				t.Fatal("warned again the same day")
			}
			z1 := b.Entities[z]
			z1.Warnings = nil
			b.Entities[z] = z1
		}
	}
	if warned == 0 || warned > 50 {
		t.Fatalf("warned %d days in 60", warned)
	}
	if !b.hasMoney() {
		t.Skip("no money in this town")
	}
	promised := 0
	for day := int64(0); day < 60; day++ {
		b.now = 20*60 + day*24*60
		b.Debts = []Debt{{Lender: z, Borrower: a, Amount: 5, Day: day, Due: day + 3}}
		if got := b.repayPromiseTurn(a, b.now, spatialEffect{}); got.kind != "" {
			if got.payload.Target != z || got.payload.Dialogue.Statement.Topic != promiseRepay || got.payload.Dialogue.Reply == "" {
				t.Fatalf("%+v", got.payload)
			}
			b.notePromise(Event{Kind: "actors_conversed", ActorID: a, Tick: b.now, Payload: got.payload})
			b.noteTownsfolkAct(Event{Kind: "actors_conversed", ActorID: a, Tick: b.now, Payload: got.payload})
			if !b.Debts[0].Promised || b.repayPromiseTurn(a, b.now, spatialEffect{}).kind != "" {
				t.Fatal("not marked promised, or promised twice")
			}
			promised++
		}
	}
	if err := validActedOn(b, a, b.Entities[a]); err != nil || len(b.Entities[a].ActedOn) == 0 {
		t.Fatal(err)
	}
	if promised == 0 || promised > 50 {
		t.Fatalf("promised to pay back %d days in 60", promised)
	}
}
