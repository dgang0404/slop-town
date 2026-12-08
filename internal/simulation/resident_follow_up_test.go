// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

// Coworkers may ask what's on each other's mind and follow the thread, by
// the same speech rules as the player.
func TestResidentsFollowTheThread(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	a, o := "town/"+b.staffPosts()[0].LocalID(), "town/"+b.staffPosts()[1].LocalID()
	lina := b.TownsfolkID(1)
	// Introduced, as coworkers come to be (they start as strangers in a village).
	b.appendSighting(o, NotebookEntry{Tick: 1, SourceSequence: 1, Subject: a, Target: o, Action: ActionIntroduce})
	b.appendSighting(a, NotebookEntry{Tick: 2, SourceSequence: 2, Subject: o, Target: a, Action: ActionIntroduce})
	for _, id := range []string{a, o} {
		withTraits(b, id, func(e *SpatialEntity) {
			e.Intellect = thoughtfulLevel
			e.Pleased, e.Embarrassed, e.Irritated = 0, 0, 0
			e.Kept = []KeptMemory{{Tick: -1, Kind: memoryHelp, About: lina, Feeling: feelPleased, Strength: 5, Item: "carrot", Why: reasonHome}}
		})
	}
	bench := b.Entities["town/prep-bench"].Placement.Cell
	moveTo(b, a, Placement{Cell: bench})
	next := bench
	next.X--
	moveTo(b, o, Placement{Cell: next})
	intents := map[string]int{}
	tick := c.clock.Tick() + 1
	for round := range 30 {
		at := tick + int64(round)*2*b.routineLeg()
		effect := b.coworkerConversation(Event{Tick: at, Scope: c.scope}, a, o)
		if effect.kind != "actors_conversed" {
			continue
		}
		x := effect.payload.Dialogue
		intents[x.Statement.Intent]++
		if x.Statement.Intent == "" && x.Condition == "" {
			intents["mind?"]++
		}
		// Apply the speaker's side of the exchange, as a committed turn would.
		ev := Event{Kind: effect.kind, ActorID: effect.entityID, Tick: at, Sequence: uint64(100 + round), Payload: effect.payload, Scope: c.scope}
		b.noteMention(ev)
		b.askedThing(ev)
	}
	t.Log(intents)
	if intents[thingIntent] == 0 || intents[likeIntent] == 0 {
		t.Fatal("the coworkers never followed the thread", intents)
	}
	b.ContentVersion = followUpMoreVersion
	view, _ := b.Observe(c.scope, a)
	if _, ok := b.residentFollowUp(view, o, tick); ok {
		t.Fatal("older town's residents followed the thread")
	}
}

// The two at the second table follow the thread too.
func TestTheTableFollowsTheThread(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	guest, clerk, lina := "town/guest", "town/clerk", b.TownsfolkID(1)
	for _, id := range []string{guest, clerk} {
		withTraits(b, id, func(e *SpatialEntity) {
			e.Intellect = thoughtfulLevel
			e.Pleased, e.Embarrassed, e.Irritated = 0, 0, 0
			e.Kept = []KeptMemory{{Tick: -1, Kind: memoryQuarel, About: lina, Feeling: feelIrritated, Strength: 5}}
		})
	}
	intents := map[string]int{}
	tick := c.clock.Tick() + 1
	for round := range 40 {
		at := tick + int64(round)*2*b.routineLeg()
		effect := b.tableTalk(Event{Tick: at, Scope: c.scope, ActorID: player})
		if effect.kind != "actors_conversed" {
			continue
		}
		x := effect.payload.Dialogue
		intents[x.Statement.Intent]++
		ev := Event{Kind: effect.kind, ActorID: effect.entityID, Tick: at, Sequence: uint64(100 + round), Payload: effect.payload, Scope: c.scope}
		b.noteMention(ev)
		b.askedThing(ev)
	}
	t.Log(intents)
	if intents[thingIntent] == 0 || intents[likeIntent] == 0 || intents["aside"] == 0 {
		t.Fatal("the table never followed the thread, or never asked its usual question", intents)
	}
	b.ContentVersion = residentFollowUpVersion
	if _, ok := b.tableFollowUp(Event{Tick: tick, Scope: c.scope}, guest, clerk); ok {
		t.Fatal("older town's table followed the thread")
	}
}
