// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"math"
	"testing"
)

func TestTownDateBoundaries(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		tick int64
		want TownDate
	}{
		{0, TownDate{1, "spring", 1}},
		{23, TownDate{1, "spring", 1}},
		{24, TownDate{2, "spring", 1}},
		{167, TownDate{7, "spring", 1}},
		{168, TownDate{1, "summer", 1}},
		{336, TownDate{1, "autumn", 1}},
		{671, TownDate{7, "winter", 1}},
		{672, TownDate{1, "spring", 2}},
		{math.MaxInt64, TownDate{1, "winter", 13725256007224369}},
	} {
		if got := townDateAt(tc.tick); got != tc.want {
			t.Errorf("tick %d: got %+v, want %+v", tc.tick, got, tc.want)
		}
	}
}

func TestACharacterCanMissWholeDays(t *testing.T) {
	t.Parallel()
	const player, visitor = "town/player", "town/visitor"
	c, err := (TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	// A second actor can spend turns in the quiet bakery. Waiting gives
	// the other character nothing to record.
	person := c.town.Entities[player]
	person.Name = "visitor"
	c.town.Entities[visitor] = person
	wait := func(who string, tick int) {
		t.Helper()
		if r := c.Submit(who, spatialProposal(c, fmt.Sprint(tick), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	wait(player, 1)
	for tick := 2; tick <= 168; tick++ {
		wait(visitor, tick)
	}
	scene, err := c.Scene(player)
	if err != nil || scene.Date != (TownDate{1, "summer", 1}) {
		t.Fatal(scene.Date, err)
	}
	book, err := c.Journal(player)
	if err != nil || len(book) != 1 || book[0].Date != (TownDate{1, "spring", 1}) {
		t.Fatalf("journal after other actor's turns: %+v, %v", book, err)
	}
	wait(player, 169)
	book, err = c.Journal(player)
	if err != nil || len(book) != 2 || book[1].Date != scene.Date {
		t.Fatalf("journal on return: %+v, %v", book, err)
	}
}
