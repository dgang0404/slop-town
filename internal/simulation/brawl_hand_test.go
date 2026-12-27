// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// In a fight, and only then, the player snatches up one thing. It shows in
// their blows, hits harder, breaks, and is gone when the fight's gone by.
func TestWhatsToHand(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, submit, foe := brawlTown(t)
	if r := submit(ActionGrab, ActionArgs{}); r.Status == "accepted" || !strings.Contains(r.Message, "not in a fight") {
		t.Fatal("snatched something up in peace", r.Message)
	}
	args := ActionArgs{Target: foe}
	if r := submit(ActionAttack, args); r.Status != "accepted" {
		t.Fatal(r.Message)
	}
	r := submit(ActionGrab, ActionArgs{})
	if r.Status != "accepted" || !strings.Contains(r.Message, "You snatch up a") {
		t.Fatal(r.Message)
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
	if r := submit(ActionGrab, ActionArgs{}); r.Status == "accepted" {
		t.Fatal("a second thing", r.Message)
	}

	b := *c.town
	b.now = c.clock.Tick()
	harm := func(thing string) (total int64, broke int) {
		for range 400 {
			b.now++
			e := b.Entities[player]
			e.Hurt = 0
			e.Fighter = &Fighter{Health: b.mostHealth(), Thing: thing}
			if thing != "" {
				e.Fighter.ThingUntil = b.now + 5
			}
			effect := b.brawlAttack(player, e, foe, false)
			total += effect.payload.Delta
			if blow := effect.payload.Blow; blow.Broke {
				broke++
				if effect.entity.Fighter.Thing != "" || !strings.Contains(effect.message, "comes apart in your hand") {
					t.Fatal("broken, and still in hand", effect.message)
				}
			}
		}
		return total, broke
	}
	bare, _ := harm("")
	for _, h := range handies {
		with, broke := harm(h.id)
		t.Log(h.id, "harm", with, "bare", bare, "broke", broke)
		if with <= bare || (h.breaks > 0) != (broke > 0) {
			t.Fatal(h.id, "harm", with, "against", bare, "broke", broke)
		}
	}
	e := b.Entities[player]
	e.Fighter = &Fighter{Health: b.mostHealth(), Thing: "stick", ThingUntil: b.now}
	if f := b.fighter(player, e); f.Thing != "" || f.ThingUntil != 0 {
		t.Fatal("still holding it after the fight")
	}
}

// Townsfolk snatch things up too, the rash and never the warmest, nor the law.
func TestTownsfolkSnatchThingsUp(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, _, foe := brawlTown(t)
	b := c.town
	b.now = c.clock.Tick()
	times := func(warm int) (n int) {
		withTraits(b, foe, func(e *SpatialEntity) { e.Warm = warm })
		for range 200 {
			b.now++
			b.Fights = []Fight{{Attacker: player, Victim: foe, At: b.Entities[foe].Placement.Cell, Tick: b.now}}
			if b.brawlMove(foe, player).Action == ActionGrab {
				n++
			}
		}
		return n
	}
	rash, warm := times(1), times(10)
	t.Log("in 200 turns: rash", rash, "warm", warm)
	if rash == 0 || warm != 0 {
		t.Fatal("rash", rash, "warm", warm)
	}
}
