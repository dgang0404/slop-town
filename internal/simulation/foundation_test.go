// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// From foundationVersion, bringing someone what they asked for is a moment of
// both stories. Older towns keep their stories as they were.
func TestAnErrandIsTold(t *testing.T) {
	const guest = "bakery/guest"
	for _, version := range []int{foundationVersion - 1, foundationVersion} {
		c, item := questTown(t, "wooden-spoon")
		askForHelp(t, c, player, guest, "ask-guest")
		if r := c.Submit(player, spatialProposal(c, "give", ActionGive, ActionArgs{Target: item, Container: guest})); r.Status != "accepted" {
			t.Fatal(r)
		}
		c.bakery.ContentVersion = version
		has := func(actor, kind, with string) bool {
			beats, err := c.StoryBeats(actor)
			if err != nil {
				t.Fatal(err)
			}
			return slices.ContainsFunc(beats, func(b Beat) bool { return b.Kind == kind && b.With == with })
		}
		told := version >= foundationVersion
		if has(player, BeatHelped, guest) != told || has(guest, BeatHelpedBy, player) != told {
			t.Fatal(version, "the errand's moment", told)
		}
	}
}

// From foundationVersion, someone the waiter knows stops a wait only by
// coming right up to them, and the wait says who. A stranger still stops it
// within three squares.
func TestWaitsPassPeopleYouKnow(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.bakery
	if b.ContentVersion < foundationVersion {
		t.Fatal(b.ContentVersion)
	}
	someone := b.TownsfolkID(1)
	moveTo(b, player, Placement{Cell: b.streetEnd()})
	at := b.Entities[player].Placement.Cell
	far, near, beside := at, at, at
	far.Y -= 6
	near.Y -= 2
	beside.Y--
	stops := func(after Placement) (bool, string) {
		was := *b
		was.Entities = maps.Clone(b.Entities)
		moveTo(&was, someone, Placement{Cell: far})
		now := *b
		now.Entities = maps.Clone(b.Entities)
		moveTo(&now, someone, after)
		scene, err := (State{Clock: c.clock, Bakery: &now}).Scene(c.scope, player)
		if err != nil {
			t.Fatal(err)
		}
		return now.waitNoticed(&was, c.scope, player, nil, scene)
	}
	if ok, _ := stops(Placement{Cell: near}); !ok {
		t.Fatal("a stranger walking up didn't stop the wait")
	}
	b.Entities[player] = func(e SpatialEntity) SpatialEntity {
		e.KnownBefore = append(slices.Clone(e.KnownBefore), someone)
		return e
	}(b.Entities[player])
	if ok, _ := stops(Placement{Cell: near}); ok {
		t.Fatal("someone known passing by stopped the wait")
	}
	ok, why := stops(Placement{Cell: beside})
	if !ok || why != " "+b.Entities[someone].Name+" comes up to you." {
		t.Fatalf("someone known coming up: %v %q", ok, why)
	}
	if stop := func() string {
		_, s := b.continueWait(Proposal{Args: ActionArgs{Until: b.timeOfDay(b.now)}}, b.now, true, why)
		return s
	}(); !strings.HasPrefix(stop, "\nIt is ") {
		t.Fatal("the hour waited for wasn't said", stop)
	}
}

// From stackVersion, a day's meetings share one of the recap's places, so
// meeting many people doesn't crowd out an errand done the same day.
func TestMeetingsShareOnePlace(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.bakery
	var story []StoryMoment
	for n := 1; n <= recapBeats+1; n++ {
		story = append(story, StoryMoment{Beat: Beat{Tick: int64(n), Kind: BeatMet, With: b.TownsfolkID(n)}, Weight: 6, Mattered: true})
	}
	story = append(story, StoryMoment{Beat: Beat{Tick: 50, Kind: BeatHelped, With: b.TownsfolkID(1)}, Weight: 6, Mattered: true})
	for _, version := range []int{stackVersion - 1, stackVersion} {
		b.ContentVersion = version
		lines := b.dayRecap(player, story, townDay(1))
		helped := slices.ContainsFunc(lines, func(l RecapLine) bool { return l.Kind == BeatHelped })
		met := 0
		for _, l := range lines {
			if l.Kind == BeatMet {
				met++
			}
		}
		if version >= stackVersion && (!helped || met != recapBeats+1) {
			t.Fatal("meetings crowded out the errand", lines)
		}
		if version < stackVersion && (helped || met != recapBeats) {
			t.Fatal("an older town's recap changed", lines)
		}
	}
}
