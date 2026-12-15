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

// On seed 42 the player's cut-in at 7:05 lands and the guest is irritated.
// Everyone who can see the guest notices their jaw tighten, and the player
// keeps seeing it set while the irritation lasts.
func TestTheGuestsJawSets(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	c := feelingsTown(t, 42)
	walkTo(t, c, South, South)
	waitUntilTick(t, c, 4)
	choices, err := c.TableChoices(player)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(choices, func(x DialogueChoice) bool { return x.Line.Intent == cutInIntent && x.Line.To == guest })
	if i < 0 {
		t.Fatal(choices)
	}
	r := c.Submit(player, spatialProposal(c, "cut", ActionAskTable, ActionArgs{Speech: choices[i].Line}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "stops to let you speak") || c.town.Entities[guest].Irritated != 1 {
		t.Fatal(r, c.town.Entities[guest].Irritated)
	}
	if !strings.Contains(r.Observation.Text, "The guest's jaw is set.") {
		t.Fatal(r.Observation.Text)
	}
	// Who saw it depends on who could see the guest.
	b := c.town
	var noticed, missed int
	for _, id := range []string{player, "town/clerk", "town/baker", "town/porter"} {
		seen := expressionsSeen(b, id)
		view := mustObserve(t, b, id)
		switch {
		case len(seen) == 1 && seen[0].Subject == guest && seen[0].Expression == setJaw && view.hasTarget(guest):
			noticed++
		case len(seen) == 0 && !view.hasTarget(guest):
			missed++
		default:
			t.Fatal(id, seen, view.hasTarget(guest))
		}
	}
	if noticed < 2 {
		t.Fatal(noticed, missed)
	}
	pages, err := c.Journal(player)
	if err != nil || !strings.Contains(fmt.Sprint(pages), "I saw the guest's jaw tighten.") {
		t.Fatal(pages, err)
	}
	if err := b.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected the save")
	}
	// The face stays set while the irritation lasts, without a new memory.
	c.Submit(player, spatialProposal(c, "after", ActionWait, ActionArgs{}))
	if scene, err := c.Scene(player); err != nil || scene.Details[guest].Expression != "The guest's jaw is set." || len(expressionsSeen(c.town, player)) != 1 {
		t.Fatal(scene.Details[guest], err)
	}
}

// Drawn in by name, the guest is pleased and smiles.
func TestTheGuestSmilesWhenDrawnIn(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	c := feelingsTown(t, 42)
	walkTo(t, c, South, South)
	me := c.town.Entities[player]
	me.Pleased, me.PleasedFade = 3, 60
	c.town.Entities[player] = me
	choices, err := c.TableChoices(player)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(choices, func(x DialogueChoice) bool { return x.Line.Intent == drawInIntent })
	if r := c.Submit(player, spatialProposal(c, "draw", ActionAskTable, ActionArgs{Speech: choices[i].Line})); r.Status != "accepted" || !strings.Contains(r.Observation.Text, "The guest is smiling.") {
		t.Fatal(r)
	}
	pages, err := c.Journal(player)
	if err != nil || !strings.Contains(fmt.Sprint(pages), "I saw the guest smile.") {
		t.Fatal(pages, err)
	}
	// The player's own feelings show in their own lines, not as an expression.
	if scene, err := c.Scene(player); err != nil || scene.Details[player].Expression != "" {
		t.Fatal(scene.Details[player], err)
	}
}

// Faces show each feeling in turn, and older towns show none.
func TestHowFacesLook(t *testing.T) {
	t.Parallel()
	c := feelingsTown(t, 42)
	b := c.town
	clerk := b.Entities["town/clerk"]
	for _, tc := range []struct {
		set  func(*SpatialEntity)
		want string
	}{
		{func(e *SpatialEntity) {}, ""},
		{func(e *SpatialEntity) { e.Occupied = true }, "The clerk looks preoccupied."},
		{func(e *SpatialEntity) { e.Pleased = 1 }, "The clerk is smiling."},
		{func(e *SpatialEntity) { e.Irritated = 1 }, "The clerk's jaw is set."},
		{func(e *SpatialEntity) { e.Embarrassed = 1 }, "The clerk's face is flushed."},
		{func(e *SpatialEntity) { e.Embarrassed = 2 }, "The clerk is red in the face and looking down."},
	} {
		e := clerk
		tc.set(&e)
		if got := b.sceneExpression("town/clerk", e); got != tc.want {
			t.Fatal(got, tc.want)
		}
	}
	b.ContentVersion = growthVersion
	e := clerk
	e.Pleased = 1
	if got := b.sceneExpression("town/clerk", e); got != "" || b.faces() != nil {
		t.Fatal(got)
	}
	// A remembered expression needs a version 45 town and a known kind.
	b.ContentVersion = latestTableVersion
	b.Notebooks = map[string][]NotebookEntry{"town/player": {{Tick: 1, SourceSequence: 1, Subject: "town/clerk", Action: SightExpression, Expression: "winking"}}}
	if b.validateNotebooks(1) == nil {
		t.Fatal("accepted an unknown expression")
	}
	b.Notebooks["town/player"][0].Expression = smiling
	if err := b.validateNotebooks(1); err != nil {
		t.Fatal(err)
	}
	b.ContentVersion = growthVersion
	if b.validateNotebooks(1) == nil {
		t.Fatal("an older town kept an expression")
	}
}

// Someone who can't see the person misses the change, and it stays missed.
func TestAMissedExpressionStaysMissed(t *testing.T) {
	t.Parallel()
	const player, guest, baker = "town/player", "town/guest", "town/baker"
	c := feelingsTown(t, 42)
	c.Submit(player, spatialProposal(c, "wait", ActionWait, ActionArgs{}))
	b := c.town
	// The baker goes to the inside station, where the table is out of sight.
	inside := b.Entities["town/door"].Placement.Cell
	inside.X++
	e := b.Entities[baker]
	e.Placement = Placement{Cell: inside}
	b.Entities[baker] = e
	if mustObserve(t, b, baker).hasTarget(guest) || !mustObserve(t, b, player).hasTarget(guest) {
		t.Fatal("set-up: the baker should not see the guest, and the player should")
	}
	before := b.faces()
	g := b.Entities[guest]
	g.Embarrassed, g.EmbarrassedFade = 1, 30
	b.Entities[guest] = g
	history := c.History()
	events := b.noticeExpressions(before, slices.Clone(history[len(history)-2:]))
	if len(expressionsSeen(b, baker)) != 0 || len(expressionsSeen(b, player)) != 1 || expressionsSeen(b, player)[0].Expression != flushed {
		t.Fatal(expressionsSeen(b, baker), expressionsSeen(b, player))
	}
	if events[len(events)-1].Kind != "expression_seen" || events[len(events)-1].Payload.Expression != flushed {
		t.Fatal(events[len(events)-1])
	}
	// Coming back into view later shows the flushed face, but there is no memory of it reddening.
	e.Placement = b.Entities[player].Placement
	b.Entities[baker] = e
	if got := b.sceneExpression(guest, b.Entities[guest]); got != "The guest's face is flushed." || len(expressionsSeen(b, baker)) != 0 {
		t.Fatal(got)
	}
}

// Asked what they've seen, someone who noticed a face change tells it in
// words: “I saw the guest's jaw tighten.”, not a broken sentence.
func TestNoticedFacesAreToldInWords(t *testing.T) {
	t.Parallel()
	b := fullFeelingsTown(t, 42).town
	for kind, want := range map[string]string{
		setJaw:  "I saw the guest's jaw tighten.",
		flushed: "I saw the guest's face redden.",
		smiling: "I saw the guest smile.",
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
