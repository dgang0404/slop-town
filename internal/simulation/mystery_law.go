// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// The mystery's outcomes with the law (version 267,
// docs/plans/law-and-combat.md, step 5). The mystery needs no witness, and
// it doesn't have to be solved one way; each ending is coherent.
//
//   - Named rightly. Word goes to the station, and the officers come for the
//     culprit wherever they are, by day or as soon as an officer is up, and
//     hold them for good.
//   - Never named. A few days after the funeral (funeral.go), the culprit's
//     nature decides it. The careful and the warm, with a seeded nudge, can't live
//     with it: they walk to the station and own up, and are held for good.
//     The rest get away with it, and the mod's “escaped” line tells it.
//   - A wrong last guess still lets the culprit get away, as before.
const (
	heldForGood = int64(1) << 40    // Minutes: longer than any story.

	outcomeTaken   = "taken"    // Named, and taken away.
	outcomeOwnedUp = "owned_up" // Gave themselves up.
	outcomeGotAway = "got_away" // Never named.
)

// optionalMoments are narrator lines a mystery pack may bring, and their
// placeholders. Without one, the base game's line is used.
var optionalMoments = map[string][]string{
	"owned-up": {"{culprit}", "{victim}", "{motive}", "{law}"},
}

func (b *Town) mysteryLawOn() bool {
	return b.sized() && b.Mystery != nil && b.station() != nil
}

// mysteryOver reports whether the mystery has ended any way.
func (m *Mystery) over() bool { return m.Solved != "" || m.Escaped || m.Outcome != "" }

// mysteryLaw is the law's part in the mystery each minute: fetching a named
// culprit, and, three days on, the culprit owning up or getting away.
func (b *Town) mysteryLaw(tick int64) {
	if !b.mysteryLawOn() || !b.Mystery.Found {
		return
	}
	b.sendBearer(tick) // For the body (laying_out.go).
	m := b.Mystery
	culprit := m.Culprit
	switch {
	case m.Solved != "" && m.Outcome == "":
		if b.Entities[culprit].HeldUntil > 0 || slices.ContainsFunc(b.Callouts, func(c Callout) bool { return c.Offender == culprit }) {
			return
		}
		for _, id := range staffOf(b.station()) {
			if id == culprit || !b.Entities[id].aware() || b.Entities[id].HeldUntil > 0 {
				continue
			}
			b.endCallout(id)
			b.Callouts = append(slices.Clip(b.Callouts), Callout{Officer: id, Caller: m.Solved, At: b.Entities[culprit].Placement.Cell,
				Since: tick, Offender: culprit, Victim: m.Victim, Harm: mostHurt, ForGood: true})
		}
	case !m.over() && !m.OwningUp && tick >= b.reckoningTick() && b.ClockMinute(tick) >= 9*60: // A few days after the funeral (funeral.go).
		next := *m
		e := b.Entities[culprit]
		if e.Careful+e.Warm+int(seededSample(b.Seed, "mystery/own-up", 0)%5) >= 12 {
			next.OwningUp = true // Off to the station (ownUpTurn).
		} else {
			next.Escaped, next.Outcome = true, outcomeGotAway
		}
		b.Mystery = &next
	}
}

// ownUpTurn is the culprit's walk to the station to own up.
func (b *Town) ownUpTurn(id string, e SpatialEntity, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	m := b.Mystery
	if !b.mysteryLawOn() || id != m.Culprit || !m.OwningUp || m.over() {
		return spatialEffect{}, false
	}
	bz := b.station()
	at := e.Placement.Cell
	switch {
	case at.FloorID == bz.FloorID:
		e.Placement = Placement{Cell: b.lockUp()}
		e.HeldUntil, e.Seated = b.now+heldForGood, false
		return spatialEffect{kind: "culprit_owned_up", payload: EventPayload{Target: m.Victim}, entityID: id, entity: e}, true
	case b.businessAt(at) != nil || b.atHome(at):
		return act(Proposal{Action: ActionGoOut}), true
	case at == bz.Outside:
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: bz.FloorID}}), true
	}
	next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c == bz.Outside })
	if !ok {
		return spatialEffect{}, true
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	if failure != nil {
		return spatialEffect{}, true
	}
	return effect, true
}

// endMystery records how the mystery ended with the law.
func (b *Town) endMystery(event Event) {
	if !b.mysteryLawOn() {
		return
	}
	m := *b.Mystery
	switch {
	case event.Kind == "culprit_owned_up" && event.ActorID == m.Culprit:
		m.Outcome, m.OwningUp = outcomeOwnedUp, false
		b.Record = append(slices.Clip(b.Record), Offence{Offender: m.Culprit, Victim: m.Victim, Officer: b.station().Worker, Harm: mostHurt, Tick: event.Tick})
	case event.Kind == "actor_arrested" && event.Payload.Target == m.Culprit && event.Payload.Body == "for_good":
		m.Outcome = outcomeTaken
	default:
		return
	}
	b.Mystery = &m
}

// mysteryNews is what the town hears when the mystery ends with the law,
// comparing the town before a turn with after it. Whoever saw the culprit
// taken away needs no word of it.
func (b *Town) mysteryNews(before *Town, who string) string {
	if !b.mysteryLawOn() || before.Mystery == nil || before.Mystery.Outcome == b.Mystery.Outcome {
		return ""
	}
	m := b.Mystery
	if m.Outcome == outcomeTaken && slices.ContainsFunc(b.Notebooks[who], func(n NotebookEntry) bool {
		return n.Action == SightArrest && n.Target == m.Culprit && n.Tick >= before.now
	}) {
		return ""
	}
	culprit, victim := b.Entities[m.Culprit].Name, b.Entities[m.Victim].Name
	switch m.Outcome {
	case outcomeTaken:
		return b.fillPhrase("mystery-law-taken", "Word goes round: "+culprit+" has been taken away to the "+b.Law.Name+" for "+victim+"'s death.",
			map[string]string{"culprit": culprit, "victim": victim, "law": b.Law.Name})
	case outcomeOwnedUp:
		if line := b.narration("owned-up", map[string]string{"{culprit}": culprit, "{victim}": victim, "{motive}": b.motiveText(), "{law}": b.Law.Name}); line != "" {
			return line
		}
		return b.fillPhrase("mystery-law-owned-up", "Word goes round: "+culprit+" has walked into the "+b.Law.Name+" and owned up to "+victim+"'s death.",
			map[string]string{"culprit": culprit, "victim": victim, "law": b.Law.Name})
	case outcomeGotAway:
		return b.narration("escaped", map[string]string{"{culprit}": culprit, "{motive}": b.motiveText()})
	}
	return ""
}

func (b *Town) validMysteryLaw() bool {
	m := b.Mystery
	if m == nil {
		return true
	}
	if !b.sized() && (m.Outcome != "" || m.OwningUp || m.FoundTick != 0) {
		return false
	}
	if !b.validLayingOut() || !b.validFuneral() {
		return false
	}
	switch m.Outcome {
	case "":
		return !m.OwningUp || m.Found && m.Solved == "" && !m.Escaped
	case outcomeTaken:
		return m.Solved != "" && !m.OwningUp
	case outcomeOwnedUp:
		return m.Solved == "" && !m.Escaped && !m.OwningUp
	case outcomeGotAway:
		return m.Escaped && m.Solved == "" && !m.OwningUp
	}
	return false
}
