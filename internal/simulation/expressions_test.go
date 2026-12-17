// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

func expressionsSeen(b *Town, owner string) []NotebookEntry {
	var seen []NotebookEntry
	for _, e := range b.Notebooks[owner] {
		if e.Action == SightExpression {
			seen = append(seen, e)
		}
	}
	return seen
}

// Faces show each feeling in turn, and older towns show none.
func TestHowFacesLook(t *testing.T) {
	t.Parallel()
	c := fullFeelingsTown(t, 42)
	b := c.town
	clerk := b.Entities["town/clerk"]
	for _, tc := range []struct {
		set  func(*SpatialEntity)
		want string
	}{
		{func(e *SpatialEntity) {}, ""},
		{func(e *SpatialEntity) { e.Occupied = true }, named(c.town, "The clerk looks preoccupied.")},
		{func(e *SpatialEntity) { e.Pleased = 1 }, named(c.town, "The clerk is smiling.")},
		{func(e *SpatialEntity) { e.Irritated = 1 }, named(c.town, "The clerk's lips are pressed thin.")}, // The clerk's own way (faces.go).
		{func(e *SpatialEntity) { e.Embarrassed = 1 }, named(c.town, "The clerk's face is flushed.")},
		{func(e *SpatialEntity) { e.Embarrassed = 2 }, named(c.town, "The clerk is red in the face and looking down.")},
	} {
		e := clerk
		tc.set(&e)
		if got := b.sceneExpression("town/clerk", e); got != tc.want {
			t.Fatal(got, tc.want)
		}
	}
	// A remembered expression needs a known kind.
	b.Notebooks = map[string][]NotebookEntry{"town/player": {{Tick: 1, SourceSequence: 1, Subject: "town/clerk", Action: SightExpression, Expression: "winking"}}}
	if b.validateNotebooks(1) == nil {
		t.Fatal("accepted an unknown expression")
	}
	b.Notebooks["town/player"][0].Expression = smiling
	if err := b.validateNotebooks(1); err != nil {
		t.Fatal(err)
	}
}

// Asked what they've seen, someone who noticed a face change tells it in
// words: “I saw the guest's jaw tighten.”, not a broken sentence.
func TestNoticedFacesAreToldInWords(t *testing.T) {
	t.Parallel()
	b := fullFeelingsTown(t, 42).town
	for kind, want := range map[string]string{
		setJaw:  named(b, "I saw the guest's jaw tighten."),
		flushed: named(b, "I saw the guest's face redden."),
		smiling: named(b, "I saw the guest smile."),
	} {
		fact := NotebookEntry{Subject: "town/guest", Action: SightExpression, Expression: kind}
		if got := b.sightingWords(fact, "town/player", false); got != want {
			t.Fatal(got, want)
		}
	}
	fact := NotebookEntry{Subject: "town/player", Action: SightExpression, Expression: flushed}
	if got := b.sightingWords(fact, "town/player", false); got != "I saw your face redden." {
		t.Fatal(got)
	}
}
