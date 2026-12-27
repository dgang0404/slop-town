// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
)

// The narrator (docs/plans/procedural-towns.md, step 8; master design §38
// and §39). The simulation produces facts; the narrator only tells them. It
// works from templates alone, with no model, and every line it writes stands
// for one recorded event, so it can never add a cause or an outcome that
// didn't happen.
//
//   - The town's changes are recorded. In a town the player sized, bread
//     baked, flour brought in or used up, a sprig wilting, and requests made
//     and dropped are now events, like anything else that happens.
//   - The chronicle. A developer tool tells a town's days from its events:
//     who went out, into the workplace or a shop, and home; what was asked for,
//     brought and dropped; what was baked, used up and worn away. It sees the
//     whole town, so it isn't for players (AGENTS.md).

// Epigraph is a quoted line and where it comes from. The base game quotes
// nothing (owner, 14 and 21 December 2026): the plays give the shape of
// people's stories, and quoted lines read out of place and corny in an
// everyday town. Packs may still carry lines, for a possible Shakespearean
// voice later; none is shown.
type Epigraph struct{ ID, Text, Source string }

// townNote is a change to the town to record as an event this turn.
type townNote struct {
	actor, kind string
	payload     EventPayload
}

// note keeps a change to record, in a town that records them.
func (b *Town) note(actor, kind string, payload EventPayload) {
	b.notes = append(b.notes, townNote{actor, kind, payload})
}

// recordChanges turns this turn's changes into events.
func (b *Town) recordChanges(events []Event) []Event {
	turn := events[0]
	for _, n := range b.notes {
		event := turn.child(events[len(events)-1].Sequence+1, n.actor, "town", n.kind, n.payload)
		events = append(events, event)
		if n.kind == BodyComeAcross { // What they found is theirs to tell (body_found.go).
			b.appendSighting(n.actor, NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: n.payload.Target, Action: SightBody})
		}
		if n.kind == ActorDied {
			b.sawDie(event) // brawl_dying.go
		}
		if n.kind == boutWon {
			b.sawBout(event) // brawl_ring.go
		}
	}
	b.notes = nil
	return events
}

// ChronicleLine is one sentence and the event it stands for.
type ChronicleLine struct {
	Time     string
	Text     string
	Sequence uint64
}

// batchWords are how each batch of bread turned out.
var batchWords = map[int]string{denseBatch: "dense", plainBatch: "plain", goodBatch: "good", excellentBatch: "excellent"}

// called is how the chronicle names someone: a townsperson by name, a
// resident by their role, and the player as the player.
func (b *Town) called(id string) string {
	switch {
	case id == b.playerID():
		return "the player"
	case b.isTownsfolk(id):
		return b.Entities[id].Name
	}
	return b.theWho(b.Entities[id].Name)
}

// placeLeft is the place someone going out left, for the narrator; towns
// from before it record no such thing.
func (b *Town) placeLeft(floor string) string {
	return floor
}

func validEpigraph(e Epigraph) bool {
	return plainText(e.Text, 300) && plainText(e.Source, 80) && !strings.ContainsAny(e.Text+e.Source, "{}")
}
