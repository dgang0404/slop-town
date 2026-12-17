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

// On a seed where the guest speaks soon after the player reaches the table,
// the player's cut-in lands and the guest is irritated. Everyone who can see
// the guest notices their jaw tighten, and the player keeps seeing it set
// while the irritation lasts.
func TestTheGuestsJawSets(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	var c *Coordinator
	var choices []DialogueChoice
	var r Result
	i := -1
	for seed := int64(1); i < 0; seed++ {
		if seed > 160 {
			t.Fatal("no guest to cut in on", choices)
		}
		c = fullFeelingsTown(t, seed)
		midPlayer(c)
		walkToTable(t, c)
		for ; c.clock.Tick() < 30; waitUntilTick(t, c, c.clock.Tick()+1) { // Until the guest has just spoken.
			var err error
			if choices, err = c.TableChoices(player); err != nil {
				t.Fatal(err)
			}
			if i = slices.IndexFunc(choices, func(x DialogueChoice) bool { return x.Line.Intent == cutInIntent && x.Line.To == guest }); i >= 0 {
				break
			}
		}
		if i < 0 {
			continue
		}
		// The cut-in has to land and irritate the guest, which is rare.
		r = c.Submit(player, spatialProposal(c, "cut", ActionAskTable, ActionArgs{Speech: choices[i].Line}))
		if !strings.Contains(r.Message, "stops to let you speak") || c.town.Entities[guest].Irritated == 0 {
			i = -1
		}
	}
	t.Log("cut in at", c.clock.Tick())
	if r.Status != "accepted" || c.town.Entities[guest].Irritated == 0 {
		t.Fatal(r, c.town.Entities[guest].Irritated)
	}
	// The guest shows irritation in their own way (faces.go).
	kind := c.town.expressionKindFor(guest, setJaw)
	face, ok := personalExpression(kind)
	if !ok || !strings.Contains(r.Observation.Text, named(c.town, "The guest"+face.look)) {
		t.Fatal(r.Observation.Text)
	}
	// Who saw it depends on who could see the guest.
	b := c.town
	var noticed, missed int
	for _, id := range []string{player, "town/clerk", workerID(t, b, 0), workerID(t, b, 1)} {
		seen := expressionsSeen(b, id)
		view := mustObserve(t, b, id)
		switch {
		case len(seen) == 1 && seen[0].Subject == guest && seen[0].Expression == kind && view.hasTarget(guest):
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
	if err != nil || !strings.Contains(fmt.Sprint(pages), named(c.town, "I saw the guest")+expressionPhrase(kind)) {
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
	if scene, err := c.Scene(player); err != nil || scene.Details[guest].Expression != named(c.town, "The guest"+face.look) || len(expressionsSeen(c.town, player)) != 1 {
		t.Fatal(scene.Details[guest], err)
	}
}

// Drawn in by name, the guest is pleased and smiles.
func TestTheGuestsHiddenPleasure(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	c := fullFeelingsTown(t, 42)
	midPlayer(c)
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

// Someone who can't see the person misses the change, and it stays missed.
func TestAMissedExpressionStaysMissed(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	c := fullFeelingsTown(t, 42)
	walkToTable(t, c)
	b := c.town
	baker := workerID(t, b, 0)
	kind := b.expressionKindFor(guest, flushed) // The guest's own embarrassed face (faces.go).
	// The baker is at work inside, where the street's table is out of sight.
	e := b.Entities[baker]
	e.Placement = Placement{Cell: b.frontCell()}
	b.Entities[baker] = e
	if mustObserve(t, b, baker).hasTarget(guest) || !mustObserve(t, b, player).hasTarget(guest) {
		t.Fatal(named(c.town, "set-up: the baker should not see the guest, and the player should"))
	}
	before := b.faces()
	g := b.Entities[guest]
	g.Embarrassed, g.EmbarrassedFade = 1, 30
	b.Entities[guest] = g
	history := c.History()
	events := b.noticeExpressions(before, slices.Clone(history[len(history)-2:]))
	if len(expressionsSeen(b, baker)) != 0 || len(expressionsSeen(b, player)) != 1 || expressionsSeen(b, player)[0].Expression != kind {
		t.Fatal(expressionsSeen(b, baker), expressionsSeen(b, player))
	}
	if events[len(events)-1].Kind != "expression_seen" || events[len(events)-1].Payload.Expression != kind {
		t.Fatal(events[len(events)-1])
	}
	// Coming back into view later shows the flushed face, but there is no memory of it reddening.
	e.Placement = b.Entities[player].Placement
	b.Entities[baker] = e
	if got := b.sceneExpression(guest, b.Entities[guest]); got != named(c.town, "The guest gives a brief, uneven smile.") || len(expressionsSeen(b, baker)) != 0 {
		t.Fatal(got)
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
