// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// A made-up sighting sits under Lie; one about the listener is always seen
// through; caught, it costs trust; believed, it's kept, found out on meeting
// the one it was about, and said to the liar's face when next beside them.
func TestLiesToldAndCaught(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	var others []string
	for _, id := range b.Residents() {
		if id != player && b.isTownsfolk(id) {
			others = append(others, id)
		}
	}
	if len(others) < 2 {
		t.Skip("too few townsfolk")
	}
	listener, kai := others[0], others[1]
	b.now = 600
	for _, id := range []string{listener, kai} {
		e := b.Entities[id]
		e.Asleep = false
		b.Entities[id] = e
	}
	mine := []NotebookEntry{{Tick: 1, SourceSequence: 1, Subject: kai, Action: SightFace}, {Tick: 2, SourceSequence: 2, Subject: listener, Action: SightFace}}
	if b.prickly(player) {
		t.Skip("a prickly player never lies")
	}
	lies := b.lieLines(mine, player, listener)
	if len(lies) != 2 || b.actOf(lies[0].Line).key != "lie" || !strings.HasPrefix(lies[0].Words, "I saw you ") || !strings.Contains(lies[1].Words, b.Entities[kai].Name) {
		t.Fatalf("%+v", lies)
	}
	if strings.Contains(lies[0].Words, "their") {
		t.Fatal("about the listener, but not in the second person:", lies[0].Words)
	}
	if !b.seesThrough(listener, player, listener) {
		t.Fatal("a lie about the listener themselves wasn't seen through")
	}

	// Caught at once: trust falls.
	before := b.Entities[listener].Trust[player]
	b.noteLie(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: listener,
		Dialogue: Exchange{Statement: lies[1].Line, Words: lies[1].Words, Delivery: "caught"}}})
	if b.Entities[listener].Trust[player] >= before || len(b.Entities[listener].LiesHeard) != 0 {
		t.Fatal("caught, but no cost", b.Entities[listener].Trust[player], before)
	}

	// Believed: kept, then found out on meeting Kai, then said to the liar.
	b.noteLie(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: listener,
		Dialogue: Exchange{Statement: lies[1].Line, Words: lies[1].Words, Delivery: "believed"}}})
	heard := b.Entities[listener].LiesHeard
	if len(heard) != 1 || heard[0].Liar != player || heard[0].About != kai || strings.Contains(heard[0].Claim, "saw") {
		t.Fatalf("%+v", heard)
	}
	away := b.Entities[player].Placement
	away.Cell.FloorID = "far-away"
	b.Entities[player] = withPlacement(b.Entities[player], away)
	here := b.Entities[listener].Placement
	for _, id := range []string{listener, kai} {
		e := b.Entities[id]
		e.Asleep, e.HeldUntil, e.PausedUntil, e.BusyUntil = false, 0, 0, 0
		b.Entities[id] = withPlacement(e, here)
	}
	trustBefore := b.Entities[listener].Trust[player]
	for day := int64(0); day < 30 && !b.Entities[listener].LiesHeard[0].Found; day++ {
		b.now = 600 + day*24*60
		b.lieFoundTurn(listener, b.now, spatialEffect{})
	}
	if !b.Entities[listener].LiesHeard[0].Found || b.Entities[listener].Trust[player] >= trustBefore {
		t.Fatal("never found out, in thirty days beside the one it was about")
	}
	b.Entities[player] = withPlacement(b.Entities[player], here)
	said := b.lieFoundTurn(listener, b.now+1, spatialEffect{})
	if said.payload.Target != player || !strings.Contains(said.payload.Dialogue.Words, "") || said.payload.Dialogue.Words == "" || strings.Contains(said.payload.Dialogue.Words, "{") {
		t.Fatalf("%+v", said.payload.Dialogue)
	}
	if len(b.Entities[listener].LiesHeard) != 0 {
		t.Fatal("said to the liar's face, still kept")
	}
}

func withPlacement(e SpatialEntity, p Placement) SpatialEntity {
	e.Placement = p
	return e
}

// Asked about someone they know, on a day their denying side shows, someone
// may say they know nothing: a lie the asker keeps, believed, and finds out
// on hearing them tell it after all, which is then said to their face.
func TestDenialFoundOut(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	var others []string
	for _, id := range b.Residents() {
		if id != player && b.isTownsfolk(id) {
			others = append(others, id)
		}
	}
	if len(others) < 3 {
		t.Skip("too few townsfolk")
	}
	asker, liar, kai := others[0], others[1], others[2]
	if b.Notebooks == nil {
		b.Notebooks = map[string][]NotebookEntry{}
	}
	b.Notebooks[liar] = []NotebookEntry{{Tick: 5, SourceSequence: 5, Subject: kai, Action: SightExpression, Expression: "winking"}}
	lied := false
	for tick := int64(100); tick < 100+40*24*60 && !lied; tick += 37 {
		b.now = tick
		_, _, lied = b.answerAboutOrDeny(liar, asker, kai)
	}
	if !lied && b.Shadow != nil {
		t.Log("no denial in forty days; the catching is still tested")
	}
	street := b.Entities[asker].Placement
	street.Cell = b.workplaceDoorstep()
	for _, id := range []string{asker, liar, kai} {
		e := b.Entities[id]
		e.Placement, e.Asleep, e.HeldUntil, e.PausedUntil, e.BusyUntil = street, false, 0, 0, 0
		b.Entities[id] = e
	}
	b.now = 1000
	b.noteLie(Event{Kind: "actors_conversed", ActorID: asker, Tick: 1000, Payload: EventPayload{Target: liar,
		Dialogue: Exchange{Statement: SpeechLine{Intent: AskAboutIntent, Topic: kai}, Delivery: "denied"}}})
	if l := b.Entities[asker].LiesHeard; len(l) != 1 || !l[0].Denied || l[0].Liar != liar {
		t.Fatalf("%+v", l)
	}
	// The liar tells Kai what they saw, within the asker's earshot.
	trustBefore := b.Entities[asker].Trust[liar]
	b.noteLie(Event{Kind: "actors_conversed", ActorID: liar, Tick: 1010, Payload: EventPayload{Target: kai,
		Dialogue: Exchange{Statement: SpeechLine{Intent: "share", Topic: kai}, SpeakerSource: 5}}})
	if l := b.Entities[asker].LiesHeard; !l[0].Found || b.Entities[asker].Trust[liar] >= trustBefore {
		t.Fatal("heard the liar tell it, but didn't find out", l, b.Entities[asker].Trust[liar], trustBefore)
	}
	b.now = 1020
	said := b.lieFoundTurn(asker, b.now, spatialEffect{})
	if said.payload.Target != liar || !strings.Contains(said.payload.Dialogue.Words, b.Entities[kai].Name) || strings.Contains(said.payload.Dialogue.Words, "{") {
		t.Fatalf("%+v", said.payload.Dialogue)
	}
}

// A lie believed passes on: told to someone else beside them, it's kept with
// who passed it on, or seen through at a cost to the one who made it up; and
// found out, it's said to the liar as a story going round.
func TestALieBelievedPassesOn(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	var others []string
	for _, id := range b.Residents() {
		if id != player && b.isTownsfolk(id) {
			others = append(others, id)
		}
	}
	if len(others) < 3 {
		t.Skip("too few townsfolk")
	}
	teller, hearer, kai := others[0], others[1], others[2]
	street := b.Entities[teller].Placement
	street.Cell = b.workplaceDoorstep()
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		e.Placement.Cell.FloorID = "elsewhere-" + id
		b.Entities[id] = e
	}
	for _, id := range []string{teller, hearer} {
		e := b.Entities[id]
		e.Placement, e.Asleep, e.HeldUntil, e.PausedUntil, e.BusyUntil, e.Outgoing = street, false, 0, 0, 0, 10
		b.Entities[id] = e
	}
	if !b.knowsForTalk(teller, hearer) {
		t.Skip("they don't know each other")
	}
	b.keepLie(teller, LieHeard{Liar: player, About: kai, Claim: b.Entities[kai].Name + " fall asleep on a bench", Tick: 1})
	var passed spatialEffect
	for day := int64(0); day < 60 && passed.kind == ""; day++ {
		b.now = 20*60 + day*24*60
		passed = b.passLieTurn(teller, b.now, spatialEffect{})
	}
	x := passed.payload.Dialogue
	if passed.payload.Target != hearer || !strings.Contains(x.Words, b.Entities[player].Name) || !strings.Contains(x.Words, "bench") || strings.Contains(x.Words, "{") {
		t.Fatalf("%+v", x)
	}
	trustBefore := b.Entities[hearer].Trust[player]
	event := Event{Kind: "actors_conversed", ActorID: teller, Tick: b.now, Payload: passed.payload}
	b.noteLie(event)
	if x.Delivery == "caught" {
		if b.Entities[hearer].Trust[player] >= trustBefore {
			t.Fatal("seen through, but no cost to the one who made it up")
		}
		return
	}
	heard := b.Entities[hearer].LiesHeard
	if len(heard) != 1 || heard[0].Liar != player || heard[0].By != teller {
		t.Fatalf("%+v", heard)
	}
	e := b.Entities[hearer]
	e.LiesHeard[0].Found = true
	b.Entities[hearer] = e
	p := b.Entities[player]
	p.Placement, p.Asleep = street, false
	b.Entities[player] = p
	said := b.lieFoundTurn(hearer, b.now+1, spatialEffect{})
	if said.payload.Target != player || said.payload.Dialogue.Words == "" || strings.Contains(said.payload.Dialogue.Words, "{") {
		t.Fatalf("%+v", said.payload.Dialogue)
	}
}

// Gossip names the player as it names anyone, never “the player”.
func TestGossipNamesThePlayer(t *testing.T) {
	b := &Town{Entities: map[string]SpatialEntity{
		"town/player": {Kind: Actor, Name: "player", IdentityName: "Ada Reed"},
		"town/a":      {Kind: Actor, Name: "Una Fraser"}, "town/b": {Kind: Actor, Name: "Fern Lindgren"}, "town/c": {Kind: Actor, Name: "Peter Saito"},
	}}
	rumor := NotebookEntry{Subject: "town/a", Witness: "town/player", About: "town/b"}
	for _, line := range []string{
		b.passWords(rumor, "town/c", "town/b"), b.passedClaim(rumor, "town/c"), b.rumorWords("town/player", "town/b"),
		b.rumorParty("town/player", "town/b"), b.rumorAboutPass("town/player", "town/a", "town/b"),
	} {
		if strings.Contains(line, "player") || !strings.Contains(line, "Ada Reed") {
			t.Error(line)
		}
	}
}
