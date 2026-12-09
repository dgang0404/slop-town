// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// From walkOverVersion greeting, talking to or handling something in view
// but out of reach says what to do: “You'd need to walk over to the steward
// first.”, not “You can't reach that target.” (found reading an ordinary day
// on seed 5, whose first command, “hello steward”, was answered with the
// word “target”). What can't be seen, or can't answer, keeps the old words.
const walkOverVersion = 242

var walkOverPhraseIDs = []string{"fail-walk-over-first"}

// walkOverFirst is the failure for someone or something the actor can see
// but can't reach from where they stand.
func (b *Town) walkOverFirst(view Observation, ref string) *actionFailure {
	if b.ContentVersion < walkOverVersion {
		return b.targetUnavailable()
	}
	for _, t := range view.Targets {
		if t.Ref != ref {
			continue
		}
		e := b.Entities[ref]
		if (e.Kind == Actor && !e.aware()) || inReach(b.Entities[view.ObserverID].Placement.Cell, e.Placement.Cell) {
			break
		}
		name := t.Name // As the actor sees them.
		if !b.isTownsfolk(ref) {
			name = "the " + name
		}
		return b.namedActionFail("target_unavailable", "fail-walk-over-first", "You'd need to walk over to "+name+" first.", map[string]string{"name": name})
	}
	return b.targetUnavailable()
}

// walkOverTo is the same failure for a thing, not a person, chosen from what
// the actor could see: a door, a box or a planter, named as it's labelled.
func (b *Town) walkOverTo(ref string) *actionFailure {
	if b.ContentVersion < walkOverVersion || b.Entities[ref].Kind == Actor {
		return b.targetUnavailable()
	}
	name := "the " + b.Entities[ref].Name
	return b.namedActionFail("target_unavailable", "fail-walk-over-first", "You'd need to walk over to "+name+" first.", map[string]string{"name": name})
}
