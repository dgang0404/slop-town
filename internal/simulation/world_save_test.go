// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"bytes"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// Use the item properties that shipped with the selected practice rules so a
// restore test can exercise the particular invalid field it installs.
func usePracticeVersion(b *Town, version int) {
	b.ContentVersion = version
	if version < bakingContentVersion {
		b.PrepCell = CellPosition{}
	}
	for id, e := range b.Entities {
		if (version < plantContentVersion && e.Kind == Planter) || (version < phoneContentVersion && e.Kind == Telephone) {
			delete(b.Entities, id)
			continue
		}
		if version < examineContentVersion {
			e.CloseDetail = ""
		}
		if version < coverContentVersion {
			e.ProvidesCover = false
		}
		if version < dropSoundContentVersion {
			e.DropSound = ""
		}
		if version < bakingContentVersion {
			e.BakingBouts, e.BakingKneads = 0, 0
		}
		b.Entities[id] = e
	}
}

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
			{`"ContentVersion":269`, `"ContentVersion":99`},
			{`"town/player":`, `"town/missing":`},
			{`"HolderID":"town/object-1"`, `"HolderID":"town/missing"`},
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
	for _, tc := range []struct {
		id      string
		version int
		fatigue int
		seated  bool
	}{
		{"town/baker", restContentVersion, -1, false},
		{"town/player", restContentVersion, fatigueLimit + 1, false},
		{"town/baker", restContentVersion, 1, true},
		{"town/object-2", restContentVersion, 0, true},
		{"town/baker", residentContentVersion, 1, false},
	} {
		clock := NewTimeline(42)
		b, err := generateNotebookTown(TownSetup{Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings}, "town", clock)
		if err != nil {
			t.Fatal(err)
		}
		b.ContentVersion = tc.version
		e := b.Entities[tc.id]
		e.Fatigue, e.Seated = tc.fatigue, tc.seated
		b.Entities[tc.id] = e
		data, err := b.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := RestoreTown(data, "town", clock); err == nil {
			t.Fatalf("accepted invalid saved state: %+v", tc)
		}
	}
}

// Saves of the practice games (versions 1 to 72, and the furnished and
// workroom bakeries' generator versions 2 to 4) and sized towns saved before
// the old-save clean-up no longer load; one at the current version does.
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
	for _, version := range []int{1, personalityContentVersion, groupConversationVersion, latestTableVersion, townVersion, 200, latestContentVersion - 1} {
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
	for _, setup := range []TownSetup{{}, {Practice: true}, {Resident: true}, {SecondTable: true, MinuteClock: true},
		{Town: TownVillage, SecondTable: true, MinuteClock: true, Workroom: true}, {Town: TownVillage, SecondTable: true, MinuteClock: true, Generated: true}} {
		if _, err := setup.Generate("town", NewTimeline(42)); err == nil {
			t.Fatalf("made a practice game: %+v", setup)
		}
	}
}
