// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"strings"
	"testing"
)

func warmedTo(before, after SpatialEntity, toward string) bool {
	return after.Affection[toward] > before.Affection[toward] || after.HalfWarm[toward] != before.HalfWarm[toward]
}

// A good turn is seen by whoever sees both people, and told on: each person
// thinks better of the helper from what they saw or heard, unless they
// distrust the teller. There is no town-wide score.
func TestGoodTurnsAreSeenAndRetold(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	prefix := url.PathEscape(b.WorldID) + "/"
	baker, porter, guest := prefix+b.staffPosts()[0].LocalID(), prefix+b.staffPosts()[1].LocalID(), prefix+"guest"
	withTraits(b, baker, func(e *SpatialEntity) { e.Warm = traitMiddle })
	withTraits(b, player, func(e *SpatialEntity) { e.Strength, e.Coordination = handNeed, handNeed })
	bench := b.Entities[prefix+"workplace-1/bench"].Placement.Cell
	var beside []CellPosition // The floor's squares around the bench (workplace_floor.go).
	for _, dir := range []Direction{West, East, North, South} {
		if at, ok := bench.neighbor(dir); ok && b.isFloorCell(at) {
			beside = append(beside, at)
		}
	}
	if len(beside) < 2 {
		t.Fatal("no room beside the bench", bench)
	}
	gather := func() {
		moveTo(c.town, player, Placement{Cell: bench})
		moveTo(c.town, baker, Placement{Cell: beside[0]})
		moveTo(c.town, porter, Placement{Cell: beside[1]})
	}
	gather()
	if r := c.Submit(player, spatialProposal(c, "offer", ActionSpeak, ActionArgs{Target: baker, Speech: WorkLine})); r.Status != "accepted" {
		t.Fatal(r)
	}
	gather()
	before := c.town.Entities[porter]
	if r := c.Submit(player, spatialProposal(c, "knead", ActionKnead, ActionArgs{})); !strings.Contains(r.Message, "real help") {
		t.Fatal(r.Message)
	}
	b = c.town
	var seen bool
	for _, n := range b.Notebooks[porter] {
		seen = seen || n.Action == SightKindness && n.Subject == player && n.Target == baker
	}
	if !seen || !warmedTo(before, b.Entities[porter], player) {
		t.Fatal("the porter didn't see the good turn or think better of it")
	}
	for _, n := range b.Notebooks[baker] {
		if n.Action == SightKindness {
			t.Fatal("the person helped also recorded a sighting")
		}
	}
	// Told on: someone who didn't see it hears it and thinks better of the helper.
	hearer := guest // Out on the street, they didn't see it.
	if slicesHasKindness(b.Notebooks[hearer]) {
		t.Fatal(named(c.town, "the guest saw it from the street"))
	}
	gather()
	moveTo(c.town, hearer, Placement{Cell: beside[1]})
	before = c.town.Entities[hearer]
	news := SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}
	r := c.Submit(hearer, spatialProposal(c, "news", ActionSpeak, ActionArgs{Target: porter, Speech: news}))
	if r.Status != "accepted" || !strings.Contains(r.Message, c.town.Entities[player].IdentityName+" help "+c.town.Entities[baker].Name) {
		t.Fatal("the good turn wasn't told", r.Message)
	}
	if !warmedTo(before, c.town.Entities[hearer], player) {
		t.Fatal("the hearer didn't think better of the helper")
	}
	if data, err := c.town.Snapshot(); err != nil {
		t.Fatal(err)
	} else if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal("good turn sightings don't restore", err)
	}
	// Told by someone they distrust, it changes nothing.
	b = c.town
	fact := NotebookEntry{}
	for _, n := range b.Notebooks[porter] {
		if n.Action == SightKindness {
			fact = n
		}
	}
	other := prefix + "clerk"
	withTraits(b, other, func(e *SpatialEntity) { e.Trust = map[string]int{porter: -maxAffection} })
	before = b.Entities[other]
	b.hearGoodTurn(Event{Kind: "actors_conversed", ActorID: other, Payload: EventPayload{Target: porter, Dialogue: Exchange{ReplySource: fact.SourceSequence}}})
	if warmedTo(before, b.Entities[other], player) {
		t.Fatal("warmed on a distrusted teller's word")
	}

}

func slicesHasKindness(notes []NotebookEntry) bool {
	for _, n := range notes {
		if n.Action == SightKindness {
			return true
		}
	}
	return false
}
