// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestResidentCheckInDuringWork(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	baker, porter := workerID(t, c.town, 0), workerID(t, c.town, 1)
	// The player waits at the far end of the street, out of view.
	far := c.town.Entities[player].Placement
	far.Cell.X, far.Cell.Y = 0, len(c.town.Cells)-1
	moveTo(c.town, player, far)
	for i := range 8 {
		r := c.Submit(player, spatialProposal(c, fmt.Sprint(i+1), ActionWait, ActionArgs{}))
		if r.Status != "accepted" || r.Observation.hasTarget(baker) || r.Observation.hasTarget(porter) || strings.Contains(r.Message, "holding up") {
			t.Fatal(r)
		}
	}
	var meetings []Event
	history := c.History()
	for _, event := range history {
		if event.Kind == "actors_conversed" && (event.ActorID == baker || event.ActorID == porter) {
			meetings = append(meetings, event)
		}
	}
	if len(meetings) != 1 {
		t.Fatal(meetings)
	}
	meet := meetings[0]
	// Either may ask, the one who knows the other first (workplace_floor.go).
	if !(meet.ActorID == baker && meet.Payload.Target == porter || meet.ActorID == porter && meet.Payload.Target == baker) || meet.Payload.Dialogue != (Exchange{Question: checkInQuestion, Condition: doingFine}) ||
		!slices.ContainsFunc(history, func(e Event) bool { return e.ID == meet.ParentID && e.Sequence < meet.Sequence }) {
		t.Fatal(meet)
	}

	asker, answerer := meet.ActorID, meet.Payload.Target
	for _, id := range []string{player, asker, answerer} {
		note, found := c.town.firsthandAt(id, meet.Sequence)
		book, err := c.Journal(id)
		if err != nil {
			t.Fatal(err)
		}
		hasSpeech := slices.ContainsFunc(book, func(page JournalEntry) bool {
			return page.Conversation.Words == c.town.checkInWords() && page.Conversation.Reply == "Doing all right, thank you." && page.Conversation.IStarted == (id == asker)
		})
		if found != (id != player) || hasSpeech != found || (found && (note.Condition != doingFine || note.Asked != (id == asker))) {
			t.Fatal(id, note, book)
		}
	}
	// A notebook may not turn the other person's answer into a different one.
	notes := c.town.Notebooks[answerer]
	for i, e := range notes {
		if e.SourceSequence == meet.Sequence {
			notes[i].Condition = needsSeat
		}
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(raw, c.scope.WorldID, c.clock); err == nil {
		t.Fatal("restored conflicting accounts of one check-in")
	}
}

func TestResidentCheckInRequiresBothWorkers(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	baker, porter := workerID(t, c.town, 0), workerID(t, c.town, 1)
	b := c.town
	front := Placement{Cell: b.frontCell()} // At work, on the workplace's floor (workplace_floor.go).
	for _, id := range []string{baker, porter} {
		e := b.Entities[id]
		e.Placement = front
		b.Entities[id] = e
	}
	turn := Event{Scope: c.scope, Tick: 4, ActorID: "town/player", Kind: "actor_waited"}
	if got := b.residentConversation(turn); got.kind != "" {
		t.Fatal("strangers began a familiar check-in", got)
	}
	// Only the porter recognizes the baker, so the porter initiates.
	b.appendSighting(porter, NotebookEntry{Tick: 1, SourceSequence: 2, Action: ActionIntroduce, Subject: baker, Target: porter})
	if got := b.residentConversation(turn); got.entityID != porter || got.payload.Target != baker {
		t.Fatal(got)
	}
	turn.Kind, turn.Payload.Target = "actors_conversed", porter
	if got := b.residentConversation(turn); got.kind != "" {
		t.Fatal("interrupted a player's exchange", got)
	}
	turn.Kind, turn.Tick = "actor_waited", 5
	if got := b.residentConversation(turn); got.kind != "" {
		t.Fatal("skipped the trip to the prep area", got)
	}
}
