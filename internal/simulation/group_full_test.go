// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// circles is a full town's scene of two conversations at once: the baker
// checks in on the seated player in the bakery, and someone standing with
// them answers first; the town's own second table (the clerk and the guest,
// out on the street) starts talking in the same turn; the porter stands where
// both are in sight, within earshot of the street table.
type circles struct {
	c                                          *Coordinator
	baker, porter, player, asker, clerk, guest string
	spot, door, table, between                 Placement
}

func fullCircles(t *testing.T, seed int64) circles {
	t.Helper()
	return fullCirclesWith(t, seed, TownTown)
}

// fullCirclesWith is the scene in a town of the given size, with more given
// people (keys "extra-1", "extra-2"…) waiting at home for the test to place.
func fullCirclesWith(t *testing.T, seed int64, size string, extra ...string) circles {
	t.Helper()
	given := []GivenPerson{{Key: "asker"}}
	for _, key := range extra {
		given = append(given, GivenPerson{Key: key})
	}
	c, err := fullTown(TownSetup{Town: size, Given: given}).NewCoordinator(Scope{"town", "main"}, seed)
	if err != nil {
		t.Fatal(err)
	}
	s := circles{c: c, player: "town/player", asker: c.town.GivenID("asker")}
	s.baker, s.porter = workerID(t, c.town, 0), workerID(t, c.town, 1)
	s.clerk, s.guest = castID(t, c.town, "clerk"), castID(t, c.town, "guest")
	s.spot = c.town.Entities[s.baker].Placement
	s.table = c.town.Entities[s.clerk].Placement
	if c.town.Entities[s.guest].Placement != s.table || s.table.Cell.FloorID != s.spot.Cell.FloorID {
		t.Fatal("the second table isn't on the bakery's street", s.table, c.town.Entities[s.guest].Placement, s.spot)
	}
	s.place(s.porter, s.spot, false)
	s.place(s.asker, s.spot, false)
	s.place(s.player, s.spot, true)
	if r := c.Submit(s.baker, spatialProposal(c, "ask", ActionSpeak, ActionArgs{Target: s.player, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	// Everyone back where the scene needs them, after the town's own turn.
	s.place(s.baker, s.spot, false)
	s.place(s.asker, s.spot, false)
	s.place(s.player, s.spot, true)
	s.place(s.clerk, s.table, false)
	s.place(s.guest, s.table, true)
	door := c.town.Entities["town/door"]
	door.Open = true
	c.town.Entities["town/door"] = door
	s.door = door.Placement
	// The porter stands where both circles are in sight and the street table
	// within earshot.
	found := false
	g := c.town.grid(s.spot.Cell.FloorID)
	for y := 0; y < len(g) && !found; y++ {
		for x := 0; x < len(g[y]) && !found; x++ {
			at := s.spot
			at.Cell.X, at.Cell.Y = x, y
			if !c.town.isFloorCell(at.Cell) || !c.town.soundReaches(s.table.Cell, at.Cell, conversationReach) {
				continue
			}
			s.place(s.porter, at, false)
			view, err := c.town.Observe(c.scope, s.porter)
			found = err == nil && view.hasTarget(s.baker) && view.hasTarget(s.player) && view.hasTarget(s.clerk) && view.hasTarget(s.guest)
			s.between = at
		}
	}
	if !found {
		t.Fatal("nowhere sees both circles and hears the street table")
	}
	if c.town.apartFrom(Event{Scope: c.scope, ActorID: s.asker, Payload: EventPayload{Target: s.baker}}, s.clerk, s.guest) == false {
		t.Fatal("the street table can see the bakery's circle")
	}
	return s
}

// place puts someone on a square of the live town, standing or seated.
func (s circles) place(id string, at Placement, seated bool) {
	e := s.c.town.Entities[id]
	e.Placement, e.Seated = at, seated
	// Put there, not walked: the practice bakery's walking practice
	// (endurance.go) would otherwise find a route that misses the square.
	e.WalkedCells = 0
	s.c.town.Entities[id] = e
}

// answerFirst has the asker answer the baker for the player.
func (s circles) answerFirst(t *testing.T) Result {
	t.Helper()
	choices, err := s.c.DialogueChoices(s.asker, s.baker)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if strings.HasSuffix(choice.Words, "is taking a breather.") {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	r := s.c.Submit(s.asker, spatialProposal(s.c, "answer", ActionSpeak, ActionArgs{Target: s.baker, Speech: answer}))
	if r.Status != "accepted" {
		t.Fatal(r)
	}
	return r
}

// The other table is the one nearby. Before, the second circle was the
// first two people anywhere in town who couldn't see the first: on seed 42,
// two neighbours in a house down the street said "Hello from the other table."
func TestTheOtherTableIsNearby(t *testing.T) {
	t.Parallel()
	s := fullCircles(t, 42)
	s.answerFirst(t)
	b := s.c.town
	var asides []Event
	for _, e := range s.c.History() {
		if e.Kind == "actors_conversed" && e.Payload.Dialogue.Statement.Intent == "aside" {
			asides = append(asides, e)
		}
	}
	if len(asides) != 1 || asides[0].ActorID != s.clerk || asides[0].Payload.Target != s.guest {
		t.Fatal(asides)
	}
	for _, id := range []string{asides[0].ActorID, asides[0].Payload.Target} {
		if !b.soundReaches(s.spot.Cell, b.Entities[id].Placement.Cell, murmurReach) {
			t.Fatal(id, "spoke at the other table from out of hearing", b.Entities[id].Placement)
		}
	}
	pages, err := s.c.Journal(s.porter)
	if err != nil {
		t.Fatal(err)
	}
	if text := journalSpeech(pages); !strings.Contains(text, "The clerk and the guest spoke at once. I missed what they said.") {
		t.Fatal(text)
	}
}

// With the street table out of hearing, nobody farther off takes its place:
// before, a pair in a house down the street did.
func TestNoOtherTableOutOfHearing(t *testing.T) {
	t.Parallel()
	s := fullCircles(t, 42)
	b := s.c.town
	far := s.table
	far.Cell.Y = len(b.grid(far.Cell.FloorID)) - 1
	if b.soundReaches(s.spot.Cell, far.Cell, murmurReach) || !b.isFloorCell(far.Cell) {
		t.Fatal("the street's far end is within hearing", far)
	}
	s.place(s.clerk, far, false)
	s.place(s.guest, far, true)
	s.answerFirst(t)
	b = s.c.town
	asides := 0
	for _, e := range s.c.History() {
		if e.Kind != "actors_conversed" || e.Payload.Dialogue.Statement.Intent != "aside" {
			continue
		}
		asides++
		t.Log("aside", e.ActorID, e.Payload.Target, b.Entities[e.ActorID].Placement)
		for _, id := range []string{e.ActorID, e.Payload.Target} {
			if !b.soundReaches(s.spot.Cell, b.Entities[id].Placement.Cell, murmurReach) {
				t.Fatal(id, "spoke at the other table from out of hearing", b.Entities[id].Placement)
			}
		}
	}
	t.Log(asides, "asides within hearing")
}

// Someone with a name of their own is spoken of by it, without "the": the
// check-in lines were written for the practice cast ("the spare"), and in a
// full town read "The Arjun Farah is taking a breather."
func TestNamedPeopleTakeNoThe(t *testing.T) {
	t.Parallel()
	s := fullCirclesWith(t, 42, TownLarge, "spare")
	c := s.c
	spare := c.town.GivenID("spare")
	name := c.town.Entities[spare].Name
	s.place(s.player, s.spot, false)
	s.place(s.asker, s.spot, false)
	s.place(spare, s.spot, true)
	r := c.Submit(s.player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "\n"+name+" doesn't answer straight away.") {
		t.Fatal(r)
	}
	choices, err := c.DialogueChoices(s.asker, s.player)
	if err != nil {
		t.Fatal(err)
	}
	offer := ""
	for _, choice := range choices {
		if strings.HasSuffix(choice.Words, "is taking a breather.") {
			offer = choice.Words
		}
	}
	if offer != name+" is taking a breather." {
		t.Fatal(offer, choices)
	}
	pages, err := c.Journal(s.asker)
	if err != nil {
		t.Fatal(err)
	}
	if text := journalSpeech(pages); !strings.Contains(text, "I heard the player ask "+name+" how") || strings.Contains(text, "the "+name) {
		t.Fatal(text)
	}
	t.Log(name, "|", offer)
}
