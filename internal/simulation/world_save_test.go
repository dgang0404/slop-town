// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"bytes"
	"strconv"
	"testing"
)

func TestTownSnapshotRoundTrip(t *testing.T) {
	t.Parallel()
	for _, seed := range []int64{42, 43} {
		clock := NewTimeline(seed)
		original, err := fullTown(TownSetup{}).Generate("town", clock)
		if err != nil {
			t.Fatal(err)
		}
		data, err := original.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		restored, err := RestoreTown(data, "town", clock)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		// A full town holds catalog functions that aren't saved, so the saves are compared.
		if again, err := restored.Snapshot(); err != nil || !bytes.Equal(again, data) {
			t.Fatalf("seed %d: the restored town saves differently: %v", seed, err)
		}
		for _, tc := range []struct{ old, new string }{
			{`"version":1`, `"version":2`},
			{`"GeneratorVersion":1`, `"GeneratorVersion":99`},
			{`"ContentVersion":` + strconv.Itoa(latestContentVersion), `"ContentVersion":99`},
			{`"town/player":`, `"town/missing":`},
			{`"HolderID":"town/workplace-1/supplies"`, `"HolderID":"town/missing"`},
			{`"version":1`, `"version":1,"version":1`},
		} {
			damaged := bytes.Replace(data, []byte(tc.old), []byte(tc.new), 1)
			if _, err := RestoreTown(damaged, "town", clock); err == nil {
				t.Fatalf("accepted %s", tc.new)
			}
		}
		if _, err := RestoreTown(data, "other", clock); err == nil {
			t.Fatal("accepted foreign world")
		}
		if _, err := RestoreTown(data, "town", NewTimeline(seed)); err == nil {
			t.Fatal("accepted unused geography stream")
		}
	}
}

func TestRestoreInvalidRestState(t *testing.T) {
	t.Parallel()
	c := fullTownCoordinator(t, 42)
	if !restores(t, c.town, c) {
		t.Fatal("the untouched town doesn't load")
	}
	worker := workerID(t, c.town, 0)
	for _, tc := range []struct {
		id      string
		fatigue int
		seated  bool
	}{
		{worker, -1, false},
		{"town/player", fatigueLimit + 1, false},
		{c.town.startingUtensilID(), 0, true},
	} {
		c := fullTownCoordinator(t, 42)
		e := c.town.Entities[tc.id]
		e.Fatigue, e.Seated = tc.fatigue, tc.seated
		c.town.Entities[tc.id] = e
		data, err := c.town.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		_, err = RestoreTown(data, "town", c.clock)
		if err == nil {
			t.Fatalf("accepted invalid saved state: %+v", tc)
		}
		t.Log(tc.id, err)
	}
}

// Saves of the practice games (versions 1 to 72, and the furnished and
// workroom bakeries' generator versions 2 to 4) and sized towns saved before
// the old-save clean-up no longer load; one at the current version does, and
// so does one at the oldest version still played.
// New games are full towns only.
func TestSavesFromBeforeTheCleanUpDontLoad(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	data, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal("a current town doesn't load:", err)
	}
	played := *c.town
	played.ContentVersion = oldestSaveVersion
	if data, err = played.Snapshot(); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal("a town still played doesn't load:", err)
	}
	for _, version := range []int{1, personalityContentVersion, groupConversationVersion, latestTableVersion, townVersion, 200, oldestSaveVersion - 1} {
		old := *c.town
		old.ContentVersion = version
		data, err := old.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := RestoreTown(data, "town", c.clock); err == nil {
			t.Fatal("a town saved at version", version, "loaded")
		}
	}
	for generator := 2; generator <= 4; generator++ {
		old := *c.town
		old.GeneratorVersion = generator
		data, err := old.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := RestoreTown(data, "town", c.clock); err == nil {
			t.Fatal("a town from generator", generator, "loaded")
		}
	}
	if _, err := (TownSetup{Difficulty: Easy}).Generate("town", NewTimeline(42)); err == nil {
		t.Fatal("made a town without a size")
	} else {
		t.Log(err)
	}
}
