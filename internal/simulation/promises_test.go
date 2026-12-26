// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// A meeting promised and agreed: at the time, the player there sees whether
// it was kept. Kept, they trust each other more; broken, the one who came
// trusts the other less.
func TestPromisesToMeet(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"kept", "broken", "missed", "passed"} {
		keep := how == "kept" || how == "missed"
		c := villageAt(t, Easy, 42)
		b := c.town
		var other string
		for _, id := range b.Residents() {
			if id != player && b.isTownsfolk(id) && b.knowsForTalk(player, id) {
				other = id
				break
			}
		}
		if other == "" {
			t.Skip("no townsfolk")
		}
		here := b.Entities[player].Placement
		here.Cell = b.workplaceDoorstep() // On the street.
		putAt(c, player, here, false)
		putAt(c, other, here, false)
		b = c.town
		o := b.Entities[other]
		o.Asleep, o.HeldUntil, o.Affection = false, 0, map[string]int{player: 8}
		b.Entities[other] = o
		k := b.Entities[player]
		k.Affection = map[string]int{other: 8}
		b.Entities[player] = k
		lines := b.promiseLines(player, other)
		if len(lines) < 2 || b.actOf(lines[0].Line).key != "promise" || lines[0].Line.Topic != promiseMeet || strings.Contains(lines[0].Words, ":") || !strings.Contains(lines[0].Words, " past ") && !strings.Contains(lines[0].Words, " to ") && !strings.Contains(lines[0].Words, "o'clock") || lines[1].Line.Topic != promiseBring {
			t.Fatalf("%+v", lines)
		}
		b.notePromise(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: other,
			Dialogue: Exchange{Statement: lines[0].Line, Delivery: "yes"}}})
		mine, theirs := b.Entities[player].Promise, b.Entities[other].Promise
		if mine == nil || theirs == nil || mine.Meet != theirs.Meet || mine.Meet <= b.now {
			t.Fatalf("%+v %+v", mine, theirs)
		}
		o = b.Entities[other]
		o.Promise.Coming = keep
		o.PausedUntil = 0
		if keep || how == "passed" { // A passer-by stays in sight, not meaning to come.
			o.PausedUntil = mine.Meet
		}
		b.Entities[other] = o
		if keep && b.walkFree(other) {
			t.Fatal("free to walk off before a meeting they mean to keep")
		}
		trustBefore := b.Entities[player].Trust[other]
		meet, said := mine.Meet, ""
		for minute := 0; b.now < meet+1 && minute < 120; minute++ {
			if how == "broken" && minute == 1 {
				far := c.town.Entities[other]
				far.Placement.Cell.FloorID = "nowhere-near"
				c.town.Entities[other] = far
			}
			if how == "missed" && minute == 1 { // Along the same street, out of sight, waiting there.
				outOfSight(t, c, other)
			}
			r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{}))
			if r.Status != "accepted" {
				t.Fatal(r)
			}
			said += r.Message
			b = c.town
		}
		name := b.Entities[other].Name
		after := b.Entities[player].Trust[other]
		switch {
		case b.Entities[player].Promise != nil || b.Entities[other].Promise != nil:
			t.Fatal("still promised after the time")
		case how == "passed" && (!strings.Contains(said, name+" goes by without stopping.") || after >= trustBefore):
			t.Fatal("passed:", after, trustBefore, strings.ReplaceAll(said, "You wait a while.", ""))
		case how == "missed" && (!strings.Contains(said, "don't see "+name) || strings.Contains(said, "as promised") || after != trustBefore):
			t.Fatal("missed:", after, trustBefore, said[max(0, len(said)-300):])
		case how == "kept" && (!strings.Contains(said, name+" is here, as promised.") || after <= trustBefore):
			t.Fatal("kept:", after, trustBefore, said[max(0, len(said)-300):])
		case how == "kept" && (b.Entities[other].Outing != seekPrefix+player || b.Entities[other].VisitUntil <= mine.Meet+1):
			t.Fatal("kept, but they don't come over to keep company")
		case how == "broken" && (!strings.Contains(said, "didn't come") || after >= trustBefore):
			t.Fatal("broken:", after, trustBefore, said[max(0, len(said)-300):])
		}
	}
}

// outOfSight moves someone to a cell of the same floor the player can't see.
func outOfSight(t *testing.T, c *Coordinator, id string) {
	t.Helper()
	b := c.town
	e := b.Entities[id]
	mask := b.maskFor(e.Placement.Cell.FloorID)
	for y := len(mask) - 1; y >= 0; y-- {
		for x := len(mask[y]) - 1; x >= 0; x-- {
			cell := CellPosition{FloorID: e.Placement.Cell.FloorID, X: x, Y: y}
			if !b.isFloorCell(cell) {
				continue
			}
			e.Placement.Cell = cell
			b.Entities[id] = e
			if !b.seesPerson(player, id) {
				return
			}
		}
	}
	t.Skip("nowhere on this floor is out of sight")
}

// A thing promised: kept by a gift before the time, it earns trust; broken
// by the time passing with nothing given, it costs trust.
func TestAThingPromised(t *testing.T) {
	t.Parallel()
	for _, run := range []struct {
		kind string
		keep bool
	}{{promiseBring, true}, {promiseBring, false}, {promiseHelp, true}, {promiseHelp, false}} {
		keep := run.keep
		c := villageAt(t, Easy, 42)
		b := c.town
		var other string
		for _, id := range b.Residents() {
			if id != player && b.isTownsfolk(id) {
				other = id
				break
			}
		}
		if other == "" {
			t.Skip("no townsfolk")
		}
		line := SpeechLine{Intent: PromiseIntent, Topic: run.kind, Tone: "warm"}
		b.notePromise(Event{Kind: "actors_conversed", ActorID: player, Tick: c.clock.Tick(), Payload: EventPayload{Target: other, Dialogue: Exchange{Statement: line}}})
		p := b.Entities[player].Promise
		if p == nil || p.Kind != run.kind || p.With != other || p.Meet <= c.clock.Tick() || b.Entities[other].Promise != nil {
			t.Fatalf("%+v", p)
		}
		before := b.Entities[other].Trust[player]
		if keep {
			kept := Event{Kind: "item_given", ActorID: player, Payload: EventPayload{HolderID: other, Target: "something"}}
			if run.kind == promiseHelp {
				kept = Event{Kind: "work_done", ActorID: player, Payload: EventPayload{WorkHelped: other}}
			}
			b.keptBringing(kept)
		} else {
			e := b.Entities[player]
			e.Promise.Meet = c.clock.Tick()
			b.Entities[player] = e
			if _, err := b.applyPromises(Event{}, nil, c.clock); err != nil {
				t.Fatal(err)
			}
		}
		after := b.Entities[other].Trust[player]
		switch {
		case b.Entities[player].Promise != nil:
			t.Fatal("still promised")
		case keep && after <= before:
			t.Fatal("brought, but no more trusted", after, before)
		case !keep && after >= before:
			t.Fatal("not brought, but no less trusted", after, before)
		}
	}
}

// Owing someone, a promise to pay them back by the day: late, it costs two
// steps of trust, not one.
func TestPayingBackPromised(t *testing.T) {
	t.Parallel()
	for _, promised := range []bool{false, true} {
		c := villageAt(t, Easy, 42)
		b := c.town
		if !b.hasMoney() {
			t.Skip("no money in this town")
		}
		var other string
		for _, id := range b.Residents() {
			if id != player && b.isTownsfolk(id) && b.knowsForTalk(player, id) {
				other = id
				break
			}
		}
		if other == "" {
			t.Skip("nobody the player knows")
		}
		street := b.Entities[player].Placement
		street.Cell = b.workplaceDoorstep()
		k := b.Entities[player]
		k.Placement = street
		b.Entities[player] = k
		e := b.Entities[other]
		e.Asleep, e.Trust, e.Placement = false, map[string]int{player: 5}, street
		b.Entities[other] = e
		today := townDay(c.clock.Tick())
		b.Debts = []Debt{{Lender: other, Borrower: player, Amount: 5, Day: today, Due: today + 1}}
		lines := b.promiseLines(player, other)
		if len(lines) == 0 || lines[len(lines)-1].Line.Topic != promiseRepay || strings.Contains(lines[len(lines)-1].Words, "{") {
			t.Fatalf("%+v", lines)
		}
		if promised {
			b.notePromise(Event{Kind: "actors_conversed", ActorID: player, Tick: c.clock.Tick(), Payload: EventPayload{Target: other, Dialogue: Exchange{Statement: lines[len(lines)-1].Line}}})
			again := b.promiseLines(player, other)
			if !b.Debts[0].Promised || again[len(again)-1].Line.Topic == promiseRepay {
				t.Fatal("promised, but not marked, or offered again")
			}
		}
		b.loanRounds(c.clock.Tick() + 3*24*60)
		want := 4
		if promised {
			want = 3
		}
		if got := b.Entities[other].Trust[player]; got != want {
			t.Fatalf("promised %v: late, trust %d, want %d", promised, got, want)
		}
	}
}
