// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// What somebody sees on an outing they can tell: who won and who lost, the
// right way round, once an evening, and never as news about themselves.
func TestOutingsAreNews(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownLarge, 0, -1, nil)
	b := c.town
	var baths *Business
	for i := range b.Businesses {
		if b.Businesses[i].Kind == bathsKind {
			baths = &b.Businesses[i]
		}
	}
	if baths == nil {
		t.Fatal("no baths")
	}
	b.now = tickAt(2, 14*60)
	var people []string
	for _, id := range b.sortedActors() {
		_, short := b.shortageWords(id) // Somebody waiting on a delivery says that first.
		_, better := b.betterWayWords(id, b.playerID(), townDay(b.now))
		if len(people) < 4 && b.isTownsfolk(id) && !b.isChild(id) && !worksAt(baths, id) && !short && !better {
			withTraits(b, id, func(e *SpatialEntity) { e.Asleep, e.WakeAt, e.PausedUntil, e.HiddenBehind = false, 0, 0, "" })
			moveTo(b, id, Placement{Cell: baths.Entry})
			people = append(people, id)
		}
	}
	one, two, viewer, friend := people[0], people[1], people[2], people[3]
	scope := Scope{WorldID: b.WorldID, TimelineID: "main"}
	sequence := uint64(900000)
	happens := func(kind string, payload EventPayload) {
		sequence++
		b.recordWitnesses(Event{Kind: kind, Scope: scope, ActorID: one, Tick: b.now, Sequence: sequence, Payload: payload})
	}
	last := func() NotebookEntry { n := b.Notebooks[viewer]; return n[len(n)-1] }
	house := Build{Asker: two, Given: 1, Plan: BuildPlan{Walls: "oak", Rooms: 1}}
	house.Goes = house.Plan.goes()
	begun := house
	begun.Goes--
	b.Notebooks = map[string][]NotebookEntry{}
	for _, at := range []struct {
		kind    string
		payload EventPayload
		action  ActionKind
		subject string
	}{
		{racedKind, EventPayload{Target: two, Verdict: "won"}, SightRace, one},
		{racedKind, EventPayload{Target: two, Verdict: "lost"}, SightRace, two},
		{swamKind, EventPayload{Body: diveBody, Verdict: "well"}, SightDive, one},
		{swamKind, EventPayload{Body: diveBody, Verdict: "badly"}, SightFlop, one},
		{dancedKind, EventPayload{Target: two, Verdict: "yes"}, SightDancing, one},
		{stargazedKind, EventPayload{Verdict: "comet"}, SightRareSky, one},
		{siteWorked, EventPayload{Target: two, Council: &Council{Builds: []Build{house}}}, SightHouseUp, one},
		{ruinWorked, EventPayload{Target: "door", Ruin: &Ruin{By: one, Need: 4, Goes: 4, Down: townDay(b.now)}}, SightDown, one},
	} {
		before := len(b.Notebooks[viewer])
		happens(at.kind, at.payload)
		happens(at.kind, at.payload) // Seen again the same evening.
		if len(b.Notebooks[viewer]) != before+1 {
			t.Fatal(at.kind, at.payload.Verdict, "written down", len(b.Notebooks[viewer])-before, "times")
		}
		note := last()
		if note.Action != at.action || note.Subject != at.subject || !note.isObservation() || !b.worthTelling(note) {
			t.Error("noted as", note)
		}
		for _, pair := range [][2]string{{viewer, friend}, {viewer, one}, {viewer, two}} {
			said := b.observedActBy(note, pair[0], pair[1], viewer)
			if said == "" || strings.ContainsAny(said, "{}|~") {
				t.Error(at.kind, "told as", said)
			}
			t.Log("I saw", said)
		}
	}
	noted := len(b.Notebooks[viewer])
	happens(racedKind, EventPayload{Target: two, Verdict: "no"})
	happens(dancedKind, EventPayload{Target: two, Verdict: "no"})
	happens(swamKind, EventPayload{})
	happens(siteWorked, EventPayload{Target: two, Council: &Council{Builds: []Build{begun}}})
	happens(ruinWorked, EventPayload{Target: "door", Ruin: &Ruin{By: one, Need: 4, Goes: 3}})
	happens(stargazedKind, EventPayload{Verdict: "moon"})
	happens(stargazedKind, EventPayload{Verdict: nothingFound})
	if len(b.Notebooks[viewer]) != noted {
		t.Error("a no, a swim or the moon was news")
	}
	for _, id := range []string{one, two} {
		for _, e := range b.Notebooks[id] {
			if e.Subject == id || e.Target == id {
				t.Error("their own doings, as news:", e)
			}
		}
	}
	// Asked for news, whoever saw it tells it.
	view := Observation{ObserverID: viewer, Scope: scope}
	x := b.answer(friend, view, DialogueChoice{Line: SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}})
	t.Log(x.Reply)
	if source, ok := b.entryAt(viewer, x.ReplySource); !ok || !outingSight(source.Action) {
		t.Error("asked for news, they said", x.Reply)
	}
	if err := b.Validate(); err != nil {
		t.Error(err)
	}
}
