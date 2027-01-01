// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"reflect"
	"testing"
)

func TestTryingFightsOut(t *testing.T) {
	t.Parallel()
	pack := brawlPack(t)
	pack.Themes = append(pack.Themes, ThemeMagic)
	b := townWith(t, 42, TownVillage, 0, -1, pack).town
	mid := TrialFighter{Strength: 5, Coordination: 5, Perception: 5, Intellect: 5, Fighting: 3, Magic: 3, Warm: 5}
	strong := TrialFighter{Strength: 9, Coordination: 8, Perception: 7, Intellect: 8, Fighting: 8, Magic: 8, Warm: 3}
	fires := len(b.Fights)
	won := [2]int{}
	for n := range 60 {
		one, err := b.TryFight(n, [2][]TrialFighter{{strong}, {mid}}, 4)
		if err != nil {
			t.Fatal(err)
		}
		if again, _ := b.TryFight(n, [2][]TrialFighter{{strong}, {mid}}, 4); !reflect.DeepEqual(one, again) {
			t.Fatal("it went another way", one, again)
		}
		if one.Powers[kindFire]+one.Powers[kindGas]+one.Powers[kindElectric] != one.Moves[TrialPower] {
			t.Fatal("power count", one.Powers, one.Moves)
		}
		if one.Winner < 0 || one.Turns() == 0 || one.Left < 1 || one.Left > 100 {
			t.Fatalf("%+v", one)
		}
		won[one.Winner]++
	}
	if won[0] < 45 {
		t.Fatal("the better fighter hardly wins", won)
	}
	if len(b.Fights) != fires {
		t.Fatal("the town itself was changed")
	}
	if _, err := townWith(t, 42, TownVillage, 0, -1, nil).town.TryFight(0, [2][]TrialFighter{{mid}, {mid}}, 1); err == nil {
		t.Fatal("fought by rules the town hasn't got")
	}
}
