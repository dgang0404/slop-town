// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"unicode"
)

// A thing first seen is “a” (owner decision, 9 December 2026). In a sized
// town, what someone sees for the first time is told with “a”
// or “an”, and after that with “the”, as in “You see a laying coop to the
// south.” and then “You walk to the laying coop.”:
//   - Each character who takes turns keeps their own record of when they
//     first saw each thing (FirstSeen). The view before their first turn
//     counts, so the opening look is all first sights.
//   - A thing is a first sight in the view that first shows it: the turn's
//     own scene, before it's recorded. A look afterwards says “the”.
//   - Someone they know, or know of, is “the”: a familiar face is never a
//     first sight. So is anything with a name of its own (the Lindqvist
//     door, Ana Kim) or a name saying whose it is (the door of the
//     bookshop), what they carry, their own things at home, and what's
//     at their own workplace.
var errInvalidFirstSeen = errors.New("invalid first sightings")

var firstSightPhraseIDs = append([]string{"scene-see-entity-first"}, ownDoorPhraseIDs...)

func (b *Town) firstSights() bool { return true }

// firstSight reports whether the observer sees this thing for the first time at tick.
func (b *Town) firstSight(observer, id string) bool {
	if !b.firstSights() {
		return false
	}
	e := b.Entities[id]
	if id == b.conveniencesID() {
		return false // The town has one set, and its name is a plural: never “a public conveniences”.
	}
	if !b.indefiniteName(e.Name) || e.Placement.HolderID == observer {
		return false
	}
	if b.ownPlace(observer, id) {
		return false
	}
	if e.Kind == Actor && (b.recognizes(observer, id) || b.knewBefore(observer, id) || b.isTownsfolk(id)) {
		return false
	}
	_, seen := b.FirstSeen[observer][id]
	return !seen
}

// noteSeen records what this observer can see at tick, first sightings only.
func (b *Town) noteSeen(observer string, targets []ObservedTarget, tick int64) {
	if !b.firstSights() || len(targets) == 0 {
		return
	}
	if b.FirstSeen == nil {
		b.FirstSeen = map[string]map[string]int64{}
	}
	seen := maps.Clone(b.FirstSeen[observer])
	if seen == nil {
		seen = map[string]int64{}
	}
	for _, t := range targets {
		if _, ok := seen[t.Ref]; !ok {
			seen[t.Ref] = tick + 1
		}
	}
	b.FirstSeen = maps.Clone(b.FirstSeen) // A staged town shares its map with the one before.
	b.FirstSeen[observer] = seen
}

// indefinite is “a” or “an” before a name.
func indefinite(name string) string {
	if name == allotmentsKind {
		return "some" // The one place that's always several.
	}
	if name != "" && strings.ContainsRune("aeiou", rune(name[0])) {
		return "an"
	}
	return "a"
}

func (b *Town) sceneSeeFirstLine(label, location string) string {
	a := indefinite(label)
	return b.fillPhrase("scene-see-entity-first", "You see "+a+" "+label+" "+location+".",
		map[string]string{"a": a, "label": label, "location": location})
}

// validFirstSeen checks the record: observers and things that exist, in a sized town.
func (b *Town) validFirstSeen() error {
	if len(b.FirstSeen) > 0 && !b.firstSights() {
		return errInvalidFirstSeen
	}
	for _, observer := range slices.Sorted(maps.Keys(b.FirstSeen)) {
		if b.Entities[observer].Kind != Actor {
			return errInvalidFirstSeen
		}
		for _, tick := range b.FirstSeen[observer] {
			if tick < 1 {
				return errInvalidFirstSeen
			}
		}
	}
	return nil
}

// journalFirstSight reports whether a journal's first sighting is told with
// “a”: a thing, not a person, without a name of its own. What the opening
// view showed is recorded at the first turn, after it was seen.
func (b *Town) journalFirstSight(sight Discovery) bool {
	if !b.firstSights() || sight.Label == "" || sight.Location == LocationInventory {
		return false
	}
	e := b.Entities[sight.Target.Ref]
	return e.Kind != Actor && b.indefiniteName(e.Name) && !b.ownPlace(b.playerID(), sight.Target.Ref)
}

// ownPlace reports whether a thing is in the observer's own home or at
// their own workplace, where they know what's what.
func (b *Town) ownPlace(observer, id string) bool {
	at, err := b.PositionOf(id)
	if err != nil {
		return false
	}
	if home := b.homeAt(at); home != nil && home == b.homeOf(observer) {
		return true
	}
	bz := b.workplaceOf(observer)
	return bz != nil && at.FloorID == bz.FloorID
}

// indefiniteName reports whether a name can take “a”: not a name of its own
// (the Lindqvist door, Ana Kim), nor one that says whose it is (the door of
// the bookshop).
func (b *Town) indefiniteName(name string) bool {
	return name != "" && !unicode.IsUpper([]rune(name)[0]) && !strings.Contains(name, " of ")
}
