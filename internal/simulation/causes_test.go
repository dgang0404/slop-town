package simulation

import (
	"slices"
	"testing"
)

// The chain of causes behind an event: the events before it in its turn,
// and what the one who acted knew beforehand of whoever they acted on,
// with who passed each piece on, back to whoever saw it. Nothing the
// actor learned after the event, nor about anyone else, is in it.
func TestTheChainOfCauses(t *testing.T) {
	t.Parallel()
	b := townWith(t, 4, TownVillage, 0, -1, nil).town
	actor, teller, witness, them := b.TownsfolkID(1), b.TownsfolkID(2), b.TownsfolkID(3), b.TownsfolkID(4)
	if b.Notebooks == nil {
		b.Notebooks = map[string][]NotebookEntry{}
	}
	b.Notebooks[witness] = []NotebookEntry{{Tick: 10, SourceSequence: 10, Subject: them, Action: ActionMove}}
	b.Notebooks[teller] = []NotebookEntry{{Tick: 20, SourceSequence: 20, Subject: witness, Action: ActionSpeak, Reported: 10}}
	b.Notebooks[actor] = []NotebookEntry{
		{Tick: 5, SourceSequence: 5, Subject: witness, Action: ActionMove},                 // Someone else.
		{Tick: 25, SourceSequence: 25, Subject: teller, Action: ActionSpeak, Reported: 20}, // Heard about them.
		{Tick: 26, SourceSequence: 26, Subject: them, Action: ActionMove},                  // Saw them.
		{Tick: 40, SourceSequence: 40, Subject: them, Action: ActionMove},                  // After.
	}
	root := Event{ID: "e28", Sequence: 28, Tick: 30, RequestID: "r", ActorID: player, Kind: "tick_advanced"}
	next := Event{ID: "e29", Sequence: 29, Tick: 30, RequestID: "r", ActorID: player, Kind: "actor_waited", ParentID: "e28"}
	talk := Event{ID: "e30", Sequence: 30, Tick: 30, RequestID: "r", ActorID: actor, Kind: "actors_conversed", ParentID: "e29", Payload: EventPayload{Target: them}}
	other := Event{ID: "e27", Sequence: 27, Tick: 30, RequestID: "s", ActorID: them, Kind: "actor_moved"}

	c, err := b.CausesOf([]Event{other, root, next, talk}, 30)
	if err != nil {
		t.Fatal(err)
	}
	if turn := []uint64{c.Turn[0].Sequence, c.Turn[1].Sequence}; len(c.Turn) != 2 || !slices.Equal(turn, []uint64{28, 29}) {
		t.Fatal("the turn:", c.Turn)
	}
	if len(c.Knew) != 2 {
		t.Fatal("what they knew:", c.Knew)
	}
	heard, saw := c.Knew[0], c.Knew[1]
	if !slices.Equal(heard.Via, []string{teller, witness}) || heard.Witness != witness || heard.Fact.SourceSequence != 10 {
		t.Fatal("heard:", heard)
	}
	if len(saw.Via) != 0 || saw.Witness != actor || saw.Entry.SourceSequence != 26 {
		t.Fatal("saw:", saw)
	}
	if _, err := b.CausesOf([]Event{talk}, 99); err == nil {
		t.Fatal("an event not in the history")
	}
}
