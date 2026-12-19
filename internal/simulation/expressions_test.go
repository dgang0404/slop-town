// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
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

// Drawn in by name, the guest is pleased and smiles.
func TestTheGuestsHiddenPleasure(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	c := fullFeelingsTown(t, 42)
	midPlayer(c)
	upAndAbout(t, c.town)
	walkToTable(t, c)
	me := c.town.Entities[player]
	me.Pleased, me.PleasedFade = 3, 60
	c.town.Entities[player] = me
	choices, err := c.TableChoices(player)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(choices, func(x DialogueChoice) bool { return x.Line.Intent == drawInIntent })
	// Drawn in, the guest is pleased, but on seed 42 their pleasure doesn't
	// show on their face (faces.go): no smile to see, and none remembered.
	if c.town.expressionKindFor(guest, smiling) != "" {
		t.Fatal("seed 42's guest shows pleasure")
	}
	r := c.Submit(player, spatialProposal(c, "draw", ActionAskTable, ActionArgs{Speech: choices[i].Line}))
	if r.Status != "accepted" || choices[i].Line.To != guest || c.town.Entities[guest].Pleased == 0 || strings.Contains(r.Observation.Text, named(c.town, "The guest is smiling.")) {
		t.Fatal(r, c.town.Entities[guest].Pleased)
	}
	pages, err := c.Journal(player)
	if err != nil || strings.Contains(fmt.Sprint(pages), named(c.town, "I saw the guest smile.")) {
		t.Fatal(pages, err)
	}
	// The player's own feelings show in their own lines, not as an expression.
	if scene, err := c.Scene(player); err != nil || scene.Details[player].Expression != "" {
		t.Fatal(scene.Details[player], err)
	}
}
