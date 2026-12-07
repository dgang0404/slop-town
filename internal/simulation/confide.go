// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
)

// Overhearing a confidence (docs/plans/depth.md, step 4, road 5). From
// confideVersion, a culprit who fears someone (fear.go) needs to tell
// someone, and by the ordinary rules of hearing, others may overhear:
//   - The confidant is the one person the culprit trusts most, at least as
//     far as trusting their word (trust.go), among the living. With nobody
//     that close, there's nobody to tell, and no road.
//   - By day, from the morning after they first fear someone, the culprit
//     goes to them: to their door, knocking to be let in as a neighbour,
//     into the shop where they are, or along the street to them. Someone
//     who keeps a shop goes once it has closed.
//   - Once with them, they tell it when they think nobody else can hear:
//     nobody else they can see within earshot. Someone hidden, or round a
//     corner, or through a wall, isn't seen. They tell it once: “I have to
//     tell someone. It was me. Alma Delacroix. I never meant it to go so
//     far.”, and the confidant can only stare.
//   - Who hears it hears it as any talk is heard (notebook.go): seeing both
//     and within earshot, with who said it; round a corner, the words
//     without who said them; further off, a murmur, nothing. And someone
//     standing just outside the front door, when it's said near the door
//     inside (two squares from where a visitor steps in), catches the words
//     through it, not who said them. Each who heard
//     it remembers it (NotebookEntry.Confessed), it stops their wait, and
//     it's a moment of their story.
//   - The player is no different: trusted most, they're told; listening
//     from cover, they overhear.
//
// A confidence names no place or weapon, so the case still has to be put
// together.
const confideVersion = 106

const confideIntent = "confide"

// confidant is who the culprit would tell, or "".
func (b *Town) confidant() string {
	m := b.Mystery
	culprit := b.Entities[m.Culprit]
	best, level := "", trustedLevel-1
	for _, id := range slices.Sorted(func(yield func(string) bool) {
		for id := range culprit.Trust {
			if !yield(id) {
				return
			}
		}
	}) {
		e := b.Entities[id]
		if e.Kind != Actor || e.Dead || id == m.Victim || culprit.Trust[id] <= level {
			continue
		}
		best, level = id, culprit.Trust[id]
	}
	return best
}

// confiding reports whether the culprit is out to tell their confidant now.
func (b *Town) confiding(tick int64) bool {
	m := b.Mystery
	if b.ContentVersion < confideVersion || m == nil || !m.Found || len(m.Feared) == 0 || m.Confided != "" || m.Solved != "" || m.Escaped {
		return false
	}
	if !b.fearWayOf(m.Culprit).confides {
		return false
	}
	minute := b.ClockMinute(tick)
	if minute < foundMinute || minute >= disposeFrom {
		return false
	}
	if wp := b.workplaceOf(m.Culprit); wp != nil && b.Entities[m.Culprit].Placement.Cell.FloorID == wp.FloorID && b.openAt(wp, tick) {
		return false // At work: it waits until closing.
	}
	c := b.confidant()
	return c != "" && b.Entities[c].aware()
}

// private reports whether the culprit sees nobody but the confidant within earshot.
func (b *Town) private(scope Scope, culprit, confidant string) bool {
	view, err := b.sightOf(scope, culprit)
	if err != nil {
		return false
	}
	at := b.Entities[culprit].Placement.Cell
	for id, e := range b.Entities {
		if id == culprit || id == confidant || e.Kind != Actor || !e.aware() || !view.hasTarget(id) {
			continue
		}
		if b.withinEarshot(id, at, conversationReach) {
			return false
		}
	}
	return true
}

// confideTurn is the culprit's move while going to tell their confidant.
func (b *Town) confideTurn(scope Scope, id string, act func(Proposal) spatialEffect) spatialEffect {
	m := b.Mystery
	c := b.confidant()
	e := b.Entities[id]
	at, theirs := e.Placement.Cell, b.Entities[c].Placement.Cell
	here, there := b.homeAt(at), b.homeAt(theirs)
	shop, theirShop := b.businessAt(at), b.businessAt(theirs)
	switch {
	case at.FloorID == theirs.FloorID && inReach(at, theirs) && here == there:
		if !b.private(scope, id, c) {
			return spatialEffect{} // Not with others about: wait for a quiet moment.
		}
		victim := b.Entities[m.Victim].Name
		x := Exchange{Words: b.confessionWordsLine(victim), Reply: "…",
			Statement: SpeechLine{Topic: m.Victim, Intent: confideIntent, Tone: "low"}}
		return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: c, Dialogue: x},
			message: b.dialogueMessage(x, b.Entities[c].Name), entityID: id, entity: e}
	case here != nil && here != there || shop != nil && shop != theirShop:
		return act(Proposal{Action: ActionGoOut})
	case theirShop != nil && shop == nil:
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: theirShop.FloorID}})
	case theirShop != nil:
		goal := theirs // In the same shop: across the floor to them.
		next, dir, ok := b.routeStep(at, func(cell CellPosition) bool { return inReach(cell, goal) })
		if !ok {
			return spatialEffect{}
		}
		effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
		if failure != nil {
			return spatialEffect{}
		}
		return effect
	case there != nil && there == b.homeOf(id):
		return act(Proposal{Action: ActionGoHome})
	case there != nil && at == there.Outside:
		return act(Proposal{Action: ActionKnock, Args: ActionArgs{Target: there.Door}})
	}
	goal := theirs
	if there != nil {
		goal = there.Outside
	}
	next, dir, ok := b.routeStep(at, func(cell CellPosition) bool { return cell == goal || there == nil && inReach(cell, goal) })
	if !ok {
		return spatialEffect{}
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	if failure != nil {
		return spatialEffect{}
	}
	return effect
}

func confessionWords(victim string) string {
	return "I have to tell someone. It was me. " + victim + ". I never meant it to go so far."
}

// noteConfidence marks the confidence told and records who heard it: the
// confidant; anyone who sees them both within earshot, with who spoke; and
// anyone round a corner within a voice's carry, the words alone.
func (b *Town) noteConfidence(event Event) {
	m := b.Mystery
	if b.ContentVersion < confideVersion || m == nil || event.Payload.Dialogue.Statement.Intent != confideIntent {
		return
	}
	next := *m
	next.Confided = event.Payload.Target
	b.Mystery = &next
	heard := NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Action: ActionSpeak, Subject: m.Culprit, Confessed: m.Victim}
	b.appendSighting(event.Payload.Target, heard)
	speaker := b.Entities[m.Culprit].Placement.Cell
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
		e := b.Entities[id]
		if e.Kind != Actor || !e.aware() || id == m.Culprit || id == event.Payload.Target {
			continue
		}
		view, err := b.sightOf(event.Scope, id)
		if err != nil {
			continue
		}
		switch {
		case b.atDoorOf(e.Placement.Cell, speaker):
			// Listening at the door: the words come through, not who said them.
			b.appendSighting(id, NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Action: ActionSpeak, Fragment: true, Confessed: m.Victim})
		case !view.hasTarget(m.Culprit) && b.soundReaches(speaker, e.Placement.Cell, fragmentReach):
			b.appendSighting(id, NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Action: ActionSpeak, Fragment: true, Confessed: m.Victim})
		case view.hasTarget(m.Culprit) && view.hasTarget(event.Payload.Target) && b.withinEarshot(id, speaker, conversationReach):
			aside := heard
			aside.Target, aside.Aside = event.Payload.Target, true
			b.appendSighting(id, aside)
		}
	}
}

// atDoorOf reports whether someone at cell stands on the street just outside
// the door of the home or shop where the speaker is, close enough inside to
// be heard through it.
func (b *Town) atDoorOf(cell, speaker CellPosition) bool {
	if h := b.homeAt(speaker); h != nil {
		return cell == h.Outside && manhattanDistance(speaker, h.Entry) <= conversationReach
	}
	if bz := b.businessAt(speaker); bz != nil {
		return cell == bz.Outside && manhattanDistance(speaker, bz.Entry) <= conversationReach
	}
	return false
}

// throughDoor begins the telling of a confession caught: through the door
// of the place where it was said, when the listener stands outside it, or
// nearby. Two doors may face the same square.
func (b *Town) throughDoor(listener string) string {
	at := b.Entities[listener].Placement.Cell
	if m := b.Mystery; m != nil {
		speaker := b.Entities[m.Culprit].Placement.Cell // Said this minute (confide.go).
		if h := b.homeAt(speaker); h != nil && h.Outside == at && h.Door != "" {
			return b.overhearThroughDoor(b.Entities[h.Door].Name)
		}
		if bz := b.businessAt(speaker); bz != nil && bz.Outside == at {
			return b.overhearThroughDoor(b.Entities[bz.Door].Name)
		}
	}
	return b.overhearNearby()
}

// confessionHeard is a memory of the confidence in words: who told whom, or
// only the words.
func (b *Town) confessionHeard(n NotebookEntry) string {
	if b.ContentVersion >= griefConfessionWordingVersion {
		return b.confessionHeardLine(n)
	}
	words := confessionWords(b.Entities[n.Confessed].Name)
	if n.Fragment {
		return "“" + words + "” I couldn't tell who said it."
	}
	return capitalize(b.theName(n.Subject)) + " told " + b.theName(n.Target) + ", “" + words + "”"
}

func (b *Town) validConfession(owner string, n NotebookEntry) bool {
	m := b.Mystery
	return n.Confessed == "" || b.ContentVersion >= confideVersion && m != nil && n.Confessed == m.Victim && n.Action == ActionSpeak &&
		owner != m.Culprit && !n.Murmur && !n.Missed && (n.Fragment || n.Subject == m.Culprit)
}
