// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

func TestJournalRemembersWhereEachSpoonWasFirstSeen(t *testing.T) {
	retiredWithTheCorner(t)
	t.Parallel()
	c := fullTownCoordinator(t, 42)
	const streetID = "town/street-spoon"
	spoon := c.town.Entities[spoonID]
	spoon.Placement = c.town.Entities[playerID].Placement
	c.town.Entities[streetID] = spoon
	commitTownAction(t, c, playerID, ActionWait, ActionArgs{})
	fullEnterWorkplace(t, c, playerID)
	commitTownAction(t, c, playerID, ActionOpen, ActionArgs{Target: crateID})
	commitTownAction(t, c, playerID, ActionTake, ActionArgs{Target: spoonID})
	commitTownAction(t, c, playerID, ActionDrop, ActionArgs{Target: spoonID})
	book, err := c.Journal(playerID)
	if err != nil {
		t.Fatal(err)
	}
	var spoons, latest []Discovery
	for _, entry := range book {
		for _, d := range entry.FirstSeen {
			if d.Target.Name == spoon.Name {
				spoons = append(spoons, d)
			}
		}
		for _, d := range entry.LastSeen {
			if d.Target.Name == spoon.Name {
				latest = append(latest, d)
			}
		}
	}
	holder := holderName(c.town)
	want := []Discovery{
		{Target: ObservedTarget{Ref: streetID, Name: spoon.Name}, Label: spoon.Name, Location: LocationHere, Text: "You see the " + spoon.Name + " here."},
		{Target: ObservedTarget{Ref: spoonID, Name: spoon.Name}, Label: spoon.Name, Location: LocationContainer, Container: holder, Text: "You see the " + spoon.Name + " in the " + holder + "."},
	}
	// A thing seen for the first time is "a" thing, marked first (observation.go).
	want[1].Text, want[1].First = "You see a "+spoon.Name+" in the "+holder+".", true
	if !slices.Equal(spoons, want) {
		t.Fatalf("first sightings %+v, want %+v", spoons, want)
	}
	wantLatest := []Discovery{
		{Target: want[1].Target, Label: spoon.Name, Location: LocationHere, Text: "You see the " + spoon.Name + " here."},
		// From inside, the one left outside is "outside on the street": a full town names the place, not the square.
		{Target: want[0].Target, Label: spoon.Name, Location: LocationLandmark, Landmark: "outside on the street", Text: "You see the " + spoon.Name + " outside on the street."},
	}
	if !slices.Equal(latest, wantLatest) {
		t.Fatalf("latest sightings %+v, want %+v", latest, wantLatest)
	}
}

func TestLastSeenSpoonFollowsTheObserver(t *testing.T) {
	retiredWithTheCorner(t)
	t.Parallel()
	c := fullTownCoordinator(t, 42)
	baker := workerID(t, c.town, 0)
	beside := c.town.Entities[crateID].Placement // Beside the holder, at the back.
	beside.Cell.X++
	fullEnterWorkplace(t, c, playerID)
	crate, spoon := ActionArgs{Target: crateID}, ActionArgs{Target: spoonID}
	commitTownAction(t, c, playerID, ActionOpen, crate)
	commitTownAction(t, c, playerID, ActionClose, crate)
	fullLeaveWorkplace(t, c, playerID)
	commitTownAction(t, c, playerID, ActionClose, ActionArgs{Target: doorID})
	putAt(c, baker, beside, false) // The baker comes to the holder behind the shut door.
	commitTownAction(t, c, baker, ActionOpen, crate)
	commitTownAction(t, c, baker, ActionTake, spoon)

	check := func(actor string, want DiscoveryLocation) {
		t.Helper()
		entries, err := c.Journal(actor)
		if err != nil {
			t.Fatal(err)
		}
		var found []Discovery
		for _, entry := range entries {
			for _, d := range entry.LastSeen {
				if d.Target.Ref == spoonID {
					found = append(found, d)
				}
			}
		}
		if len(found) != 1 || found[0].Location != want || (want == LocationContainer && found[0].Container != holderName(c.town)) {
			t.Fatalf("%s recalls %+v, want %s", actor, found, want)
		}
	}
	check(playerID, LocationContainer)
	check(baker, LocationInventory)
	fullEnterWorkplace(t, c, playerID)
	check(playerID, LocationContainer)
	commitTownAction(t, c, baker, ActionDrop, spoon)
	commitTownAction(t, c, playerID, ActionWait, ActionArgs{})
	// Where the baker dropped it: a bearing, or a landmark such as the doorway
	// if they had walked there on their rounds.
	if entries, _ := c.Journal(playerID); !slices.ContainsFunc(entries, func(e JournalEntry) bool {
		return slices.ContainsFunc(e.LastSeen, func(d Discovery) bool {
			return d.Target.Ref == spoonID && (d.Location == LocationBearing || d.Location == LocationLandmark)
		})
	}) {
		t.Fatal("the player didn't see where the baker dropped it")
	}
}

func TestDiscoveryReadsOnlyTheRecordedLocation(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, text string
		location   DiscoveryLocation
		label      string
		bearing    string
		container  string
	}{
		{"crate", "You see the open crate to the southeast.", LocationBearing, "open crate", "southeast", ""},
		{"baker", "You see the baker sitting here.", LocationHere, "baker sitting", "", ""},
		{"key in the lock", "You see the key in the lock in the box in the corner.", LocationContainer, "key in the lock", "", "box in the corner"},
		{"key", "You carry the key.", LocationInventory, "key", "", ""},
		{"key", "You see the key beside a shelf.", LocationUnspecified, "key", "", ""},
	} {
		target := ObservedTarget{Ref: "town/object", Name: tc.name}
		d := locatedDiscovery(target, tc.text, "")
		if d.Target != target || d.Text != tc.text || d.Location != tc.location || d.Label != tc.label || d.Bearing != tc.bearing || d.Container != tc.container {
			t.Errorf("%q: %+v", tc.text, d)
		}
	}
}

func TestUnpairedDescriptionsLeaveLocationsUnspecified(t *testing.T) {
	t.Parallel()
	memory := journalMemory{latest: make(map[string]recordedSighting)}
	view := Observation{
		Targets: []ObservedTarget{{Ref: "town/one", Name: "spoon"}, {Ref: "town/two", Name: "spoon"}},
		Text:    "You are on the street.\nYou see the spoon in the box.",
	}
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	_, _, discoveries := memory.observe(b, view, 0)
	if len(discoveries) != len(view.Targets) {
		t.Fatal(discoveries)
	}
	for i, d := range discoveries {
		if d.Target != view.Targets[i] || d.Location != LocationUnspecified || d.Container != "" || d.Text != "" {
			t.Fatal(d)
		}
	}
}
