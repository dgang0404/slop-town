// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Who finds the body (docs/plans/murder-mystery.md, step 10). Nobody is sent
// to find it and no hour is set for it:
//   - Whoever comes close enough to see it lying there finds it, by the
//     ordinary rules of who is where: someone in the family, a worker on
//     their way, someone out for a walk, or the player. The culprit says
//     nothing, and children aren't made to find the dead.
//   - The one who found it feels it then. The town hears a little later,
//     once they have told someone, and never before the next morning: a body
//     found at night is news at breakfast.
//   - Where nobody passes, somebody goes to look in the end, at an hour of
//     the morning the seed draws.
const (
	BodyComeAcross            = "body_come_across"
	SightBody      ActionKind = "lying_still" // Coming across the dead.

	wordEarliest  = 6 * 60  // The town's news starts between here…
	wordMorning   = 8 * 60  // …and here, if the body was found at night.
	missedSoonest = 8 * 60  // With nobody passing, they're looked for from here…
	missedLatest  = 11 * 60 // …to here.
	toldSoonest   = 5       // Minutes to find someone to tell…
	toldLatest    = 30      // …at most.
)

// findBody runs each minute after the deed until the town knows of it.
func (b *Town) findBody(tick int64) {
	m := b.Mystery
	if m == nil || !m.Done || m.Found {
		return
	}
	next := *m
	if m.FoundBy == "" {
		next.FoundBy = b.comesAcross(m.Victim)
		if next.FoundBy != "" {
			next.SeenTick = tick
			b.note(next.FoundBy, BodyComeAcross, EventPayload{Target: m.Victim})
		}
	}
	if tick >= b.wordDue(next) {
		next.Found, next.FoundTick = true, tick // FoundTick starts the law's part (mystery_law.go).
		b.note(m.Victim, "body_found", EventPayload{Target: m.Victim})
	}
	b.Mystery = &next
}

// comesAcross is who sees the body where it lies now, or "".
func (b *Town) comesAcross(victim string) string {
	there := b.Entities[victim].Placement.Cell
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		at := e.Placement.Cell
		if id == victim || id == b.Mystery.Culprit || !e.aware() || e.HeldUntil > 0 || b.isChild(id) ||
			at.FloorID != there.FloorID || chebyshev(at, there) > closeWatch {
			continue
		}
		view := sight{b: b, actorID: id, at: at, opaque: b.withCover(b.opaqueCells(at.FloorID), e.HiddenBehind)}
		if view.hasTarget(victim) {
			return id
		}
	}
	return ""
}

// wordDue is when the town hears.
func (b *Town) wordDue(m Mystery) int64 {
	morning := townDay(m.CrimeTick) + 1
	if m.FoundBy == "" {
		return tickAt(morning, int64(b.rangeFor("found/missed", missedSoonest, missedLatest)))
	}
	return max(m.SeenTick+int64(b.rangeFor("found/told", toldSoonest, toldLatest)),
		tickAt(morning, int64(b.rangeFor("found/morning", wordEarliest, wordMorning))))
}

// finderLine is who found them and when, as the town tells it, or as it is
// told to the one who did.
func (b *Town) finderLine(viewer string) string {
	m := b.Mystery
	name := b.Entities[m.Victim].Name
	if m.FoundBy == "" {
		return b.fillPhrase("found-missed", "Nobody had seen "+name+" all morning, until someone went to look.", map[string]string{"name": name})
	}
	when := b.foundWhen(m.SeenTick)
	if m.FoundBy == viewer {
		return b.fillPhrase("found-by-you", "It was you who found them, "+when+".", map[string]string{"when": when})
	}
	who := capitalize(b.theName(m.FoundBy))
	return b.fillPhrase("found-by", who+" found them, "+when+".", map[string]string{"who": who, "when": when})
}

func (b *Town) foundWhen(tick int64) string {
	minute := b.ClockMinute(tick)
	switch {
	case townDay(tick) == townDay(b.Mystery.CrimeTick):
		return b.phrase("found-when-night", "late last night")
	case minute < 5*60:
		return b.phrase("found-when-small-hours", "in the small hours")
	case minute < 9*60:
		return b.phrase("found-when-early", "early this morning")
	}
	return b.phrase("found-when-morning", "this morning")
}

// comeAcrossMessage is finding them, told to whoever did.
func (b *Town) comeAcrossMessage() string {
	name := b.Entities[b.Mystery.Victim].Name
	return b.fillPhrase("found-you-see", name+" is lying here, quite still. Somebody will have to be told.", map[string]string{"name": name})
}

// foundPhrase is "Pablo Kim lying still", for reports.
func (b *Town) foundPhrase(fact NotebookEntry) string {
	whom := b.personName(fact.Subject)
	return b.fillPhrase("observed-lying-still", whom+" lying still", map[string]string{"whom": whom})
}

func (b *Town) validBodySighting(owner string, e NotebookEntry) error {
	if b.Mystery == nil || e.Subject != b.Mystery.Victim || e.Target != "" || owner != b.Mystery.FoundBy {
		return fmt.Errorf("invalid finding for %q at sequence %d", owner, e.SourceSequence)
	}
	return nil
}

func (b *Town) validFinder() bool {
	m := b.Mystery
	if m.FoundBy == "" {
		return m.SeenTick == 0
	}
	return m.Done && m.SeenTick >= m.CrimeTick &&
		b.Entities[m.FoundBy].Kind == Actor && m.FoundBy != m.Victim && m.FoundBy != m.Culprit
}

var bodyFoundPhraseIDs = []string{"found-missed", "found-by", "found-by-you", "found-when-night", "found-when-small-hours",
	"found-when-early", "found-when-morning", "found-you-see", "observed-lying-still", "journal-saw-lying-still"}
