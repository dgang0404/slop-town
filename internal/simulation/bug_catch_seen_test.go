// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Seeing someone catch a bug is noted, and it's news worth telling (owner,
// 22 December 2026); seeing them let one go isn't noted at all.
func TestABugCatchSeenIsNews(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	var others []string
	for _, id := range b.Residents() {
		if id != player {
			others = append(others, id)
		}
	}
	catcher := others[0]
	if r := c.Submit(player, spatialProposal(c, "a-minute", ActionWait, ActionArgs{})); r.Status != "accepted" {
		t.Fatal(r) // Notes are made at a minute past the start.
	}
	b = c.town // A turn makes a new town.
	putAt(c, catcher, b.Entities[player].Placement, false)
	b.recordWitnesses(Event{Kind: "bug_handled", ActorID: catcher, Scope: c.scope, Tick: c.clock.Tick(), Sequence: 900001, Payload: EventPayload{Body: "bug-released"}})
	b.recordWitnesses(Event{Kind: "bug_handled", ActorID: catcher, Scope: c.scope, Tick: c.clock.Tick(), Sequence: 900002, Payload: EventPayload{Body: "bug-caught"}})
	var noted []NotebookEntry
	for _, e := range b.Notebooks[player] {
		if e.Subject == catcher && e.SourceSequence >= 900001 {
			noted = append(noted, e)
		}
	}
	if len(noted) != 1 || noted[0].Action != SightBugCatch || !noted[0].isObservation() || !b.worthTelling(noted[0]) {
		t.Fatalf("%+v", noted)
	}
	if _, words := b.memoryLine(noted[0], player, others[1]); !strings.Contains(words, "catch a bug") || !strings.Contains(words, b.Entities[catcher].Name) {
		t.Fatal(words)
	}
	saved, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(saved, "town", c.clock); err != nil {
		t.Fatal("a save with a bug catch seen doesn't load:", err)
	}
}
