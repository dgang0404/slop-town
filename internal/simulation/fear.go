// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// The culprit acts on what they fear (docs/plans/depth.md, step 4, road 7),
// and seeing the victim fall is a moment of the witness's story. From
// fearVersion:
//   - Fear. Once the body is found, whoever asks the culprit what they saw
//     last night (answered or not), or confronts them with a lie, is someone the culprit fears
//     (Mystery.Feared). The same holds for anyone asking, player or resident.
//   - The door. The culprit won't let in someone they fear: “Wei Vasquez
//     opens the door a crack, sees it's you, and shuts it again.” This holds
//     after a confession too (visit.go).
//   - The weapon. On the first night they fear someone, from 22:00, the
//     culprit takes the weapon from home and leaves it at the far end of the
//     street, in the dark, where the deed was or wasn't done. Its trace stays
//     on it. As with the blow, they put it down only when nobody close by
//     (three squares) can see them; watched until dawn, they take it home and
//     try again the next night. Anyone further off may still see them carry
//     it and put it down. If someone else has the weapon, there's nothing to do.
//   - The fall. Anyone who can see the victim as they're struck remembers
//     seeing them fall (SightFall), a moment of their story (beats.go): “I
//     saw Alma Delacroix fall.” It isn't knowing they're dead: going over
//     and finding them so is a moment of its own.
//   - The weapon found. Examining the weapon after the deed, its mark on it,
//     is a moment of the finder's story: “I found the marble bookend, and it
//     bore the mark of what had been done.”
const fearVersion = 105

// SightFall is seeing someone struck down.
const SightFall ActionKind = "fall"

// disposeFrom is the minute of the night the culprit sets out with the weapon.
const disposeFrom = 22 * 60

// noteFear marks the asker as someone the culprit fears, when they ask the
// culprit about last night or confront them.
func (b *Bakery) noteFear(event Event) {
	m := b.Mystery
	if b.ContentVersion < fearVersion || m == nil || !m.Found || m.Solved != "" || m.Escaped ||
		event.Payload.Target != m.Culprit || slices.Contains(m.Feared, event.ActorID) {
		return
	}
	x := event.Payload.Dialogue
	asked := x.Statement == LastNightLine || x.Reply == privateReply && x.Words == lastNightWords // Even unanswered, the question shows what they're after.
	if !asked && x.Statement.Intent != confrontIntent {
		return
	}
	next := *m
	if b.ContentVersion >= fearWaysVersion && len(m.Feared) == 0 {
		next.FearTick = event.Tick
	}
	next.Feared = append(slices.Clone(m.Feared), event.ActorID)
	b.Mystery = &next
}

// fears reports whether the culprit fears this person.
func (b *Bakery) fears(host, knocker string) bool {
	m := b.Mystery
	return b.ContentVersion >= fearVersion && m != nil && host == m.Culprit && slices.Contains(m.Feared, knocker)
}

// disposing reports whether the culprit is out to get rid of the weapon now.
func (b *Bakery) disposing(tick int64) bool {
	m := b.Mystery
	if b.ContentVersion < fearVersion || m == nil || !m.Found || len(m.Feared) == 0 || m.Disposed || m.Solved != "" || m.Escaped {
		return false
	}
	minute := b.ClockMinute(tick)
	if b.ContentVersion >= fearWaysVersion {
		if !b.disposalReady(tick) {
			return false
		}
	} else if minute < disposeFrom && minute >= foundMinute {
		return false
	}
	holder := b.Entities[m.Weapon].Placement.HolderID
	return holder == m.Culprit || holder == "" && b.homeAt(b.Entities[m.Weapon].Placement.Cell) == b.homeOf(m.Culprit)
}

// disposeTurn is the culprit's move while getting rid of the weapon.
func (b *Bakery) disposeTurn(scope Scope, id string, act func(Proposal) spatialEffect) spatialEffect {
	m := b.Mystery
	e := b.Entities[id]
	at := e.Placement.Cell
	holding := b.Entities[m.Weapon].Placement.HolderID == id
	switch {
	case !holding && b.homeAt(at) == b.homeOf(id):
		return act(Proposal{Action: ActionTake, Args: ActionArgs{Target: m.Weapon}})
	case b.ContentVersion >= confideVersion && (b.businessAt(at) != nil || !holding && b.homeAt(at) != nil):
		return act(Proposal{Action: ActionGoOut}) // Out of a shop, or someone else's home, first (confide.go).
	case !holding:
		return act(Proposal{Action: ActionGoHome})
	case b.homeAt(at) != nil:
		return act(Proposal{Action: ActionGoOut})
	case at == b.streetEnd() && b.watched(scope, id, ""):
		return spatialEffect{} // Not with anyone close by to see: wait, and at dawn take it home again.
	case at == b.streetEnd():
		return act(Proposal{Action: ActionDrop, Args: ActionArgs{Target: m.Weapon}})
	}
	next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c == b.streetEnd() })
	if !ok {
		return spatialEffect{}
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	if failure != nil {
		return spatialEffect{}
	}
	return effect
}

// noteDisposal marks the weapon got rid of, once the culprit puts it down
// out on the street.
func (b *Bakery) noteDisposal(event Event) {
	m := b.Mystery
	if b.ContentVersion < fearVersion || m == nil || event.ActorID != m.Culprit || event.Payload.Target != m.Weapon ||
		b.homeAt(b.Entities[m.Culprit].Placement.Cell) != nil || len(m.Feared) == 0 {
		return
	}
	next := *m
	next.Disposed = true
	b.Mystery = &next
}

// sawFall gives everyone who can see the victim as they're struck a memory
// of seeing them fall, with the culprit beside them if they can see them too.
func (b *Bakery) sawFall(event Event) {
	m := b.Mystery
	if b.ContentVersion < fearVersion || m == nil {
		return
	}
	for _, id := range slices.Sorted(func(yield func(string) bool) {
		for id := range b.Entities {
			if !yield(id) {
				return
			}
		}
	}) {
		e := b.Entities[id]
		if e.Kind != Actor || id == m.Victim || id == m.Culprit || !e.aware() {
			continue
		}
		view, err := b.sightOf(event.Scope, id)
		if err != nil || !view.hasTarget(m.Victim) {
			continue
		}
		entry := NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: m.Victim, Action: SightFall}
		if view.hasTarget(m.Culprit) {
			entry.Target = m.Culprit
		}
		b.appendSighting(id, entry)
	}
}
