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
	const player = "town/player"
	c, err := fullTown(TownSetup{Given: []GivenPerson{{Key: "visitor", At: streetKind(t, TownSetup{}, 42)}}}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	// Someone else spends the turns; the player acts once, then not again
	// until the next day. What they noticed meanwhile keeps its own dates,
	// and their next page is dated the new day.
	visitor := c.town.GivenID("visitor")
	wait := func(who string, tick int64) {
		t.Helper()
		if r := c.Submit(who, spatialProposal(c, fmt.Sprint(who, tick), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	wait(player, c.clock.Tick())
	start := c.town.dateAt(c.clock.Tick())
	for c.town.dateAt(c.clock.Tick()) == start {
		wait(visitor, c.clock.Tick())
	}
	scene, err := c.Scene(player)
	if err != nil || scene.Date == start {
		t.Fatal(scene.Date, err)
	}
	before, err := c.Journal(player)
	if err != nil || len(before) == 0 || before[0].Date != start {
		t.Fatalf("journal after another's turns: %v", err)
	}
	wait(player, c.clock.Tick())
	book, err := c.Journal(player)
	if err != nil || len(book) <= len(before) || book[len(book)-1].Date != scene.Date {
		t.Fatalf("journal on return: %+v, %v", book[len(book)-1].Date, err)
	}
}
