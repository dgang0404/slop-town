// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestSpellDistances(t *testing.T) {
	if spellShare(kindFire, kindGas, 38) != 2.4 || spellShare(kindFire, kindGas, 90) != 1.35 {
		t.Fatal("sparks failed to light gas or fade at long range")
	}
	for _, x := range []struct {
		kind string
		feet float64
		want int
	}{
		{kindFire, 5, 24}, {kindFire, 38, 4}, {kindFire, 90, 2}, {kindFire, 91, 0},
		{kindElectric, 10, 5}, {kindElectric, 110, 14}, {kindElectric, 301, 0},
		{kindWater, 150, 10}, {kindGas, 160, 10}, {kindIce, 155, 0}, {kindSlop, 155, 0},
	} {
		if got := spellDamage(10, blowClean, spellShare(x.kind, "", x.feet)); got != x.want {
			t.Errorf("%v got %d", x, got)
		}
	}
}

func TestSpellSplash(t *testing.T) {
	c, _, other := magicTown(t, Fighter{Health: 4, Kind: kindSlop}, Fighter{Health: 6, Kind: kindSlop})
	b := c.town
	b.now = c.clock.Tick()
	e := Event{ActorID: player, Tick: b.now, Kind: "slop_mended", Payload: EventPayload{Target: other}}
	b.splash(e)
	b.splash(e)
	if got := b.Entities[player].Fighter.Health; got != 7 {
		t.Fatalf("caster healed to %d", got)
	}
	if !restores(t, b, c) {
		t.Fatal("lost the splash on restore")
	}
	actor := b.Entities[other]
	actor.Fighter = &Fighter{Kind: kindIce, Health: spellHealth, Shield: fullShield, ShieldAt: b.now}
	b.takeBlow(other, &actor, 0, Blow{Kind: kindWater, Shield: 2}, b.now)
	if actor.Fighter.Effect != "" {
		t.Fatal("a shielded hit soaked someone")
	}
	b.takeBlow(other, &actor, 1, Blow{Kind: kindWater, Shield: actor.Fighter.Shield}, b.now)
	if actor.Fighter.Effect != kindWater {
		t.Fatal("water did not get through")
	}
}
