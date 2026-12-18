// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// The chain of causes behind an event, a developer tool (roadmap step 3;
// release-and-tools.md, G11): what led to it in its turn, and what the one
// who acted knew beforehand of the person or thing they acted on, with who
// passed each piece on, back to whoever saw or heard it first. Only what
// the town already records is read; nothing here changes play.

// Causes is what lay behind one event.
type Causes struct {
	Event Event
	Turn  []Event       // The events that led to it in its turn, from the first the request made.
	Knew  []KnownBefore // What the actor's notebook held before it about the one acted on, oldest first.
}

// KnownBefore is one thing the actor knew, and how it reached them.
type KnownBefore struct {
	Entry   NotebookEntry
	Via     []string      // Who passed it on, nearest first; none when the actor saw or heard it.
	Witness string        // Whoever saw or heard it first.
	Fact    NotebookEntry // The witness's own entry, where the chain ends.
}

// CausesOf finds what lay behind the event with this sequence in a history.
func (b *Town) CausesOf(history []Event, sequence uint64) (Causes, error) {
	i := slices.IndexFunc(history, func(e Event) bool { return e.Sequence == sequence })
	if b == nil || i < 0 {
		return Causes{}, fmt.Errorf("no event %d", sequence)
	}
	c := Causes{Event: history[i]}
	byID := map[string]Event{}
	for _, e := range history[:i] {
		if e.RequestID == c.Event.RequestID && e.Tick == c.Event.Tick {
			byID[e.ID] = e
		}
	}
	for parent, ok := byID[c.Event.ParentID]; ok; parent, ok = byID[parent.ParentID] {
		c.Turn = append(c.Turn, parent)
	}
	slices.Reverse(c.Turn)
	target := c.Event.Payload.Target
	if target == "" || c.Event.ActorID == "" {
		return c, nil
	}
	for _, entry := range b.Notebooks[c.Event.ActorID] {
		if entry.SourceSequence >= sequence {
			continue
		}
		known := KnownBefore{Entry: entry, Witness: c.Event.ActorID, Fact: entry}
		for seen := map[uint64]bool{}; known.Fact.Action == ActionSpeak && known.Fact.Reported != 0 && !seen[known.Fact.Reported]; {
			seen[known.Fact.Reported] = true
			teller := known.Fact.Subject
			told, ok := b.entryAt(teller, known.Fact.Reported)
			if !ok {
				break // The teller's entry is gone: the chain ends with them.
			}
			known.Via, known.Witness, known.Fact = append(known.Via, teller), teller, told
		}
		// About them if they took part, or if what was passed on was about them.
		if about := []string{entry.Subject, entry.Target, known.Fact.Subject, known.Fact.Target}; slices.Contains(about, target) {
			c.Knew = append(c.Knew, known)
		}
	}
	return c, nil
}
