// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// Every character in a new second-table town gets the four new traits from
// the seed, from 1 to 10; the player starts in the middle of each. Towns of
// other kinds have none.
func TestEveryoneHasAPersonality(t *testing.T) {
	t.Parallel()
	c := feelingsTown(t, 42)
	b := c.town
	differ := false
	for id, e := range b.Entities {
		if e.Kind != Actor {
			if e.Nerves != 0 {
				t.Fatal(id, "has nerves")
			}
			continue
		}
		for _, name := range traitNames {
			level := *e.trait(name)
			if level < 1 || level > 10 || (id == "town/player" && level != traitMiddle) {
				t.Fatal(id, name, level)
			}
			if level != traitMiddle {
				differ = true
			}
		}
	}
	if !differ {
		t.Fatal("every trait was in the middle")
	}
	if traits := b.Traits("town/guest"); len(traits) != 5 || traits[0] != (Trait{"outgoing", b.Entities["town/guest"].Outgoing}) {
		t.Fatal(traits)
	}
	// Since workerOutgoingVersion the workers have all five, the outgoing level from the seed.
	if traits := b.Traits("town/baker"); len(traits) != 5 || traits[0] != (Trait{"outgoing", b.workerOutgoing("baker") + b.Entities["town/baker"].Grown}) {
		t.Fatal(traits)
	}
	// The same seed gives the same people; another seed, other people.
	if again := feelingsTown(t, 42).town.Traits("town/clerk"); !slices.Equal(again, b.Traits("town/clerk")) {
		t.Fatal("the seed didn't decide the clerk's personality")
	}
	other := feelingsTown(t, 7).town
	same := true
	for _, id := range []string{"town/guest", "town/clerk", "town/baker", "town/porter"} {
		for _, name := range traitNames {
			x, y := b.Entities[id], other.Entities[id]
			if *x.trait(name) != *y.trait(name) {
				same = false
			}
		}
	}
	if same {
		t.Fatal("two seeds gave everyone the same personality")
	}
	if b := townOn(t, Medium, false).town; b.Entities["town/baker"].Nerves != 0 {
		t.Fatal("a practice town has personalities")
	}
	if !restores(t, b, c) {
		t.Fatal("rejected the save")
	}
}

// Nerves sets how long unsettling feelings last: half as long again for the
// focused, half as long for the calm, and as before in between and
// before this version. Being pleased is unaffected.
func TestNervesSetHowLongFeelingsLast(t *testing.T) {
	t.Parallel()
	b := fullFeelingsTown(t, 42).town
	for nerves, want := range map[int]int{1: 3 * 60, 3: 3 * 60, 5: 6 * 60, 6: 6 * 60, 7: 9 * 60, 10: 9 * 60} {
		e := SpatialEntity{Kind: Actor, Nerves: nerves}
		if got := b.irritatedStepFor(e); got != want {
			t.Fatal(nerves, got, want)
		}
		if got, plain := b.embarrassedStepFor(e), b.embarrassedStep(); (nerves >= focusedLevel && got != plain*3/2) || (nerves <= calmLevel && got != plain/2) {
			t.Fatal("embarrassment", nerves, got)
		}
	}
	old := *b
	old.ContentVersion = fadeVersion
	if got := old.irritatedStepFor(SpatialEntity{Kind: Actor, Nerves: 10}); got != 6*60 {
		t.Fatal("nerves counted before their version", got)
	}
}

// A focused person stays irritated longer after being talked over than a
// calm one, by the same rule in play.
func TestAFocusedPersonStaysIrritatedLonger(t *testing.T) {
	t.Parallel()
	c := fullFeelingsTown(t, 42)
	b := c.town
	set := func(id string, nerves int) {
		e := b.Entities[id]
		e.Nerves = nerves
		e.Irritated, e.IrritatedFade = 1, b.irritatedStepFor(e)
		b.Entities[id] = e
	}
	set("town/guest", 10)
	set("town/clerk", 1)
	minutes := map[string]int{}
	for turn := 1; turn <= 10*60 && len(minutes) < 2; turn++ {
		b.advanceGroupFeelings(nil)
		for _, id := range []string{"town/guest", "town/clerk"} {
			if _, done := minutes[id]; !done && b.Entities[id].Irritated == 0 {
				minutes[id] = turn
			}
		}
	}
	if minutes["town/clerk"] != 3*60 || minutes["town/guest"] != 9*60 {
		t.Fatal(minutes)
	}
}

// Saved traits must all be set together, from 1 to 10, and only on people.
func TestSavedTraitsAreChecked(t *testing.T) {
	t.Parallel()
	for name, damage := range map[string]func(*SpatialEntity){
		"out of range": func(e *SpatialEntity) { e.Warm = 11 },
		"missing one":  func(e *SpatialEntity) { e.Curious = 0 },
	} {
		b := fullFeelingsTown(t, 42).town
		e := b.Entities["town/guest"]
		damage(&e)
		b.Entities["town/guest"] = e
		if b.Validate() == nil {
			t.Fatal("accepted traits", name)
		}
	}
	b := fullFeelingsTown(t, 42).town
	spoon := b.Entities["town/object-2"]
	spoon.Curious, spoon.Careful, spoon.Warm, spoon.Nerves = 5, 5, 5, 5
	b.Entities["town/object-2"] = spoon
	if b.Validate() == nil {
		t.Fatal("accepted a spoon with a personality")
	}
}

// The workers' outgoing level comes from the seed, and a save that changes
// it is rejected, as for the table's guests.
func TestWorkersOutgoingLevelIsChecked(t *testing.T) {
	t.Parallel()
	c := feelingsTown(t, 42)
	b := c.town
	for _, post := range b.staffPosts() {
		role := post.Role
		if got := b.Entities["town/"+role].Outgoing; got != b.workerOutgoing(role) || got < 1 || got > maxOutgoing {
			t.Fatal(role, got)
		}
	}
	if !restores(t, b, c) {
		t.Fatal("rejected the save")
	}
	baker := b.Entities["town/baker"]
	baker.Outgoing = baker.Outgoing%maxOutgoing + 1
	b.Entities["town/baker"] = baker
	if restores(t, b, c) {
		t.Fatal("restored a changed outgoing level")
	}
}
