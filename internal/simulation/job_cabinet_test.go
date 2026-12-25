// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// The arcade's job cabinet: a go costs a coin, which goes in the arcade's
// till, and keeps the player busy a few minutes; a game it hasn't, or a go
// outside the arcade, is refused; and a townsperson who takes to it plays
// by the same rules (job_cabinet.go).
func TestTheJobCabinet(t *testing.T) {
	t.Parallel()
	for _, seed := range []int64{1, 6} { // An amusement hall in dollars, a colony's games room in thimbles.
		c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		var arcade *Business
		for i := range b.Businesses {
			if b.kindOf(&b.Businesses[i]).ID == arcadeKind {
				arcade = &b.Businesses[i]
			}
		}
		if arcade == nil {
			t.Fatal("no arcade at seed", seed)
		}
		floor := arcade.FloorID
		b.now = tickAt(2, 14*60)
		wake := func(id string) {
			withTraits(b, id, func(e *SpatialEntity) {
				e.Asleep, e.WakeAt, e.PausedUntil, e.BusyWith, e.BusyUntil, e.HeldUntil = false, 0, 0, "", 0, 0
				e.Money = b.coins(20)
			})
		}
		wake(player)
		if b.cabinetOffered(player) {
			t.Fatal("a cabinet offered outside the arcade")
		}
		moveTo(b, player, Placement{Cell: arcade.Entry})
		if !b.cabinetOffered(player) {
			t.Fatal("no cabinet in the open arcade, seed", seed)
		}
		if _, fail := b.planCabinet(player, "juggling"); fail == nil {
			t.Fatal("a game the cabinet hasn't")
		}
		price, had, till := b.cabinetPrice(), b.Entities[player].Money, b.businessOn(floor).Money
		effect, fail := b.planCabinet(player, "steady") // Coordinator time isn't the test's (call it directly).
		if fail != nil || !strings.Contains(effect.message, "keeping it steady") {
			t.Fatal(fail, effect.message)
		}
		t.Log(seed, b.kindOf(arcade).Name, effect.message)
		event := Event{Kind: effect.kind, ActorID: player, Tick: b.now, Scope: c.scope, Payload: effect.payload}
		if err := b.applySpatial(&event, effect, c.clock); err != nil {
			t.Fatal(err)
		}
		e := b.Entities[player]
		if e.Money != had-price || b.businessOn(floor).Money < till+price-b.taxOn(price) || price == 0 {
			t.Fatal("the coin didn't go in the till:", price, had, e.Money)
		}
		if e.BusyWith != ActionCabinet || e.BusyUntil < b.now+int64(cabinetMinutes.least)-2 {
			t.Fatal("a go takes no time:", e.BusyWith, e.BusyUntil, b.now)
		}
		if b.Pence != (seed == 1) {
			t.Fatal("pence in the wrong town")
		}

		// A townsperson who takes to the cabinet has a go now and then.
		var regular string
		for _, id := range b.sortedActors() {
			if b.isTownsfolk(id) && b.takesToCabinet(id) && !strings.Contains(strings.Join(staffOf(b.businessOn(floor)), " "), id) {
				regular = id
				break
			}
		}
		if regular == "" {
			t.Fatal("nobody takes to the cabinet")
		}
		wake(regular)
		moveTo(b, regular, Placement{Cell: b.businessOn(floor).Entry})
		played := false
		for tick := b.now; tick < b.now+600 && !played; tick++ {
			effect := b.cabinetTurn(regular, tick, spatialEffect{})
			played = effect.kind == "cabinet_played" && effect.entity.BusyWith == ActionCabinet
		}
		if !played {
			t.Fatal("a regular never had a go")
		}
	}
}
