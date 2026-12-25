// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// The one who takes the round goes out onto the street and walks to the
// door of each letter, in the order they're due, and a letter is in its box
// at its own minute of the round (post_walk.go).
func TestThePostieWalksTheRound(t *testing.T) {
	t.Parallel()
	for seed := int64(1); seed < 40; seed++ {
		c := townWith(t, seed, TownLarge, 0, -1, nil)
		b := c.town
		po := b.postOffice()
		if po == nil {
			continue
		}
		var round postRound
		var set int64
		for d := int64(2); d < 6 && set == 0; d++ {
			for _, r := range b.postRoundsOn(po, d) {
				if r.carrier != "" && r.carrier != b.playerID() {
					round, set = r, tickOf(d, r.minute)
					break
				}
			}
		}
		if set == 0 {
			continue
		}
		var to []string
		for _, id := range b.sortedActors() {
			if id != b.playerID() && id != round.carrier && !worksAt(po, id) && b.homeAddress(id) != "" && len(to) < 2 {
				to = append(to, id)
			}
		}
		for i, id := range to {
			l := letter{Post: uint64(1<<40 + i), From: b.playerID(), To: id, Address: b.homeAddress(id), Body: "Hello.", Tick: set - 60}
			if got, want := b.letterArrives(l), set+b.stopMinute(l.Address); got != want {
				t.Fatal(seed, "the letter isn't due at its door's minute", got, want)
			}
			b.Letters = append(b.Letters, l)
		}
		if b.homeOf(to[0]) == b.homeOf(to[1]) {
			continue
		}
		first, second := to[0], to[1]
		if b.letterArrives(b.Letters[len(b.Letters)-1]) < b.letterArrives(b.Letters[len(b.Letters)-2]) {
			first, second = second, first
		}
		if at, ok := b.nextDoor(set, set); !ok || at != b.homeOf(first).Outside {
			t.Fatal(seed, "the round's first door isn't the letter due first")
		}
		if _, _, ok := b.roundUnderway(round.carrier, set-1); ok {
			t.Fatal(seed, "the round under way before it sets out")
		}
		// Walk it, step by step, from the post office.
		b.now = set
		moveTo(b, round.carrier, Placement{Cell: po.Entry})
		withTraits(b, round.carrier, func(e *SpatialEntity) { e.Asleep, e.WakeAt, e.BusyUntil = false, 0, 0 })
		act := func(p Proposal) spatialEffect {
			p.Scope = Scope{"town", "main"}
			e, failure := b.resolveSpatial(round.carrier, p)
			if failure != nil {
				t.Fatal(seed, "a step failed:", failure.code)
			}
			return e
		}
		left, reached := false, map[string]bool{}
		for steps := 0; steps < 400; steps++ {
			e := b.Entities[round.carrier]
			effect, ok := b.postieTurn(round.carrier, e, b.now, act)
			if !ok {
				break // The bag's empty.
			}
			if effect.kind != "" {
				b.Entities[round.carrier] = effect.entity
			}
			at := b.Entities[round.carrier].Placement.Cell
			if b.businessAt(at) == nil && b.homeAt(at) == nil {
				left = true
			}
			for _, id := range to {
				if at == b.homeOf(id).Outside {
					reached[id] = true
					if id == second && !reached[first] {
						t.Fatal(seed, "the second door before the first")
					}
					for i := range b.Letters {
						if b.Letters[i].To == id && b.Letters[i].Post >= 1<<40 {
							b.Letters[i].Delivered = true // In its box: on to the next.
						}
					}
				}
			}
		}
		if !left || !reached[first] || !reached[second] {
			t.Fatal(seed, "the round wasn't walked: out", left, "doors", reached)
		}
		if _, ok := b.nextDoor(set, b.now); ok {
			t.Fatal(seed, "a door left with the bag empty")
		}
		return
	}
	t.Skip("no large town with a post office and a round")
}

// The round game at the post office has the day's real letters for its
// stops, each at its address, and the usual stops with an empty bag
// (post_walk.go, job_games.go). The same for whoever takes the round.
func TestTheRoundGameOnRealLetters(t *testing.T) {
	t.Parallel()
	for seed := int64(1); seed < 40; seed++ {
		b := townWith(t, seed, TownLarge, 0, -1, nil).town
		po := b.postOffice()
		if po == nil {
			continue
		}
		var round postRound
		var set int64
		for d := int64(2); d < 6 && set == 0; d++ {
			for _, r := range b.postRoundsOn(po, d) {
				if r.carrier != "" {
					round, set = r, tickOf(d, r.minute)
					break
				}
			}
		}
		if set == 0 {
			continue
		}
		d, m := taskOfKind(t, "carrying")
		start := func() *TaskGame {
			e := b.Entities[round.carrier]
			e.Choice = TaskChoice{}
			if _, prompt, _, playing := b.jobGameTurn(round.carrier, &e, d, m, "game"); !playing || e.Choice.Game == nil {
				t.Fatal(seed, "no round game:", prompt)
			}
			b.Entities[round.carrier] = e
			return e.Choice.Game
		}
		b.now = set - 30
		if g := start(); len(g.Stops) != 0 {
			t.Fatal(seed, "real stops with nothing in the bag")
		}
		var want []string
		for i, id := range b.sortedActors() {
			if id == round.carrier || worksAt(po, id) || b.homeAddress(id) == "" || len(want) == 3 || b.homeAddress(id) != "" && strings.Contains(strings.Join(want, "|"), b.homeAddress(id)) {
				continue
			}
			b.Letters = append(b.Letters, letter{Post: uint64(1<<40 + i), From: b.playerID(), To: id, Address: b.homeAddress(id), Body: "Hello.", Tick: set - 60})
			want = append(want, b.homeAddress(id))
		}
		g := start()
		if len(g.Stops) != len(want) || g.Spots != len(want) || g.Size != len(want) {
			t.Fatal(seed, "the round's stops aren't the letters:", g.Stops, want)
		}
		for _, address := range want {
			if !strings.Contains(strings.Join(g.Stops, "|"), address) {
				t.Fatal(seed, "a letter's address isn't a stop:", address)
			}
		}
		board := strings.Join(b.gameBoard(round.carrier).Rows, "\n")
		if !strings.Contains(board, "1 · "+g.Stops[0]) {
			t.Fatal(seed, "the board doesn't name the stops:\n"+board)
		}
		if len(b.jobStops(round.carrier, b.Entities[round.carrier].Choice)) != len(want) {
			t.Fatal(seed, "the map hasn't a place for each letter")
		}
		return
	}
	t.Skip("no large town with a post office and a round")
}
