// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// bingoNight is a village a minute into its bingo evening, with the player
// and a neighbour at the place, free and with money.
func bingoNight(t *testing.T, difficulty string) (*Coordinator, string) {
	t.Helper()
	c := villageAt(t, difficulty, 42)
	day := int64(1)
	for (day-1)%7 != c.town.bingoWeekday() {
		day++
	}
	b := c.town
	at, _, ok := b.bingoPlace()
	if !ok {
		t.Fatal("nowhere for bingo")
	}
	withTraits(b, player, func(e *SpatialEntity) {
		e.Placement, e.Asleep, e.WakeAt, e.PausedUntil, e.BusyWith, e.BusyUntil, e.HeldUntil = Placement{Cell: at}, false, 0, 0, "", 0, 0
		e.ToiletBy, e.ToiletWorse, e.Pause, e.Money = 0, 0, Pause{}, b.coins(100)
	})
	b.now = tickAt(day, bingoFrom) + 1
	return c, b.TownsfolkID(1)
}

// Every stake and prize comes out of one purse and into another, and the
// winner of a full house keeps it.
func TestBingoMoneyAddsUp(t *testing.T) {
	t.Parallel()
	c, _ := bingoNight(t, Easy)
	c.town.Bingo = nil
	before, purse := c.town.moneyTotal(), c.town.Entities[player].Money
	b := c.town
	effect, fail := c.town.planBingo(player, "")
	if fail != nil {
		t.Fatal(fail)
	}
	event := Event{Kind: effect.kind, ActorID: player, Tick: b.now, Scope: c.scope, Payload: effect.payload}
	if err := c.town.applySpatial(&event, effect, c.clock); err != nil {
		t.Fatal(err)
	}
	stake := int64(b.Bingo.Stake)
	if b.Entities[player].Money != purse-stake || b.moneyTotal() != before {
		t.Fatal("the stake", b.Entities[player].Money, purse, stake, b.moneyTotal(), before)
	}

	// Money that comes in between two numbers is still there after the next.
	withTraits(b, player, func(e *SpatialEntity) { e.Money += 7 })
	g := b.Bingo.clone()
	g.Pot, g.Called = g.Pot+20, slices.Clone(g.Seats[0].Card)
	b.Bingo = g
	effect, fail = b.continueBingo(player, "house")
	if fail != nil {
		t.Fatal(fail)
	}
	event = Event{Kind: effect.kind, ActorID: player, Tick: b.now, Scope: c.scope, Payload: effect.payload}
	if err := b.applySpatial(&event, effect, c.clock); err != nil {
		t.Fatal(err)
	}
	if got := b.Entities[player].Money; got != purse+7+20 || b.Bingo.Phase != "over" || b.Bingo.Pot != 0 {
		t.Fatal("the prize", got, purse, b.Bingo.Phase, b.Bingo.Pot)
	}
}

// The last to leave takes the pot: money is never lost.
func TestBingoLastToLeave(t *testing.T) {
	t.Parallel()
	c, _ := bingoNight(t, Easy)
	b := c.town
	b.Bingo = nil
	before := b.moneyTotal()
	for _, body := range []string{"", "leave game"} {
		effect, fail := b.planBingo(player, body)
		if fail != nil {
			t.Fatal(fail)
		}
		event := Event{Kind: effect.kind, ActorID: player, Tick: b.now, Scope: c.scope, Payload: effect.payload}
		if err := b.applySpatial(&event, effect, c.clock); err != nil {
			t.Fatal(err)
		}
	}
	if b.moneyTotal() != before || b.Bingo.Pot != 0 || b.Entities[player].Money != b.coins(100) {
		t.Fatal(b.moneyTotal(), before, b.Bingo.Pot, b.Entities[player].Money)
	}
}

// Off easy, nothing tells the player that their card is ready.
func TestBingoKeepsYouWatching(t *testing.T) {
	t.Parallel()
	for _, difficulty := range []string{Easy, Hard} {
		c, _ := bingoNight(t, difficulty)
		b := c.town
		b.Bingo = nil
		effect, fail := b.planBingo(player, "")
		if fail != nil {
			t.Fatal(fail)
		}
		g := effect.payload.Bingo
		b.Bingo = g
		unready := len(b.bingoChoices(g, player))
		for _, n := range g.Seats[0].Grid[0] {
			if n != 0 {
				g.Called = append(g.Called, n)
			}
		}
		if b.bingoReady(g, player) != "line" {
			t.Fatal("not ready")
		}
		same := len(b.bingoChoices(g, player)) == unready
		told := strings.Contains(b.bingoTold(player, g, "A number."), "You can claim now.")
		if difficulty == Easy && (same || !told) || difficulty == Hard && (!same || told) {
			t.Error(difficulty, same, told)
		}
	}
}

// A game of dominoes ends when someone walks off, and nobody is left
// waiting at the table.
func TestDominoesBreakUp(t *testing.T) {
	t.Parallel()
	c, other := bingoNight(t, Easy)
	b := c.town
	b.Bingo = nil
	var at CellPosition
	for _, id := range b.tablesInTown() {
		if e := b.Entities[id]; e.Kind != Actor && strings.Contains(strings.ToLower(e.Name), "table") {
			at = e.Placement.Cell
		}
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Placement.Cell = at })
	if _, _, ok := b.gameTable(player); !ok {
		t.Fatal("no table")
	}
	withTraits(b, other, func(e *SpatialEntity) {
		e.Placement, e.Asleep, e.WakeAt, e.PausedUntil, e.BusyWith, e.BusyUntil, e.Pause = Placement{Cell: at}, false, 0, 0, "", 0, Pause{}
	})
	g := b.dealDominoes(player, other, false)
	b.now = tickAt(2, 6*60) // Before anyone is due at work.
	g.Started = b.now
	if b.dominoBroken(g, b.now) {
		t.Fatal("broken from the start")
	}
	if !b.dominoBroken(g, b.now+int64(dominoSitting.most)) {
		t.Error("nobody ever gets up")
	}
	b.Dominoes = g
	if b.footballFree(other, b.now) {
		t.Error("asked to another game in the middle of this one")
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Placement.Cell = b.homeOf(player).Entry })
	events, err := b.advanceDominoes(Event{Scope: c.scope, ActorID: player, Tick: b.now}, nil, c.clock)
	if err != nil || len(events) != 1 || b.Dominoes != nil || !b.saidAs("domino-broken", events[0].Payload.Body) {
		t.Fatal(err, events, b.Dominoes)
	}
}
