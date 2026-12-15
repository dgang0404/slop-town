// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"slices"
)

// readiness is how ready someone is to speak in a group right now: their
// outgoing level moved by how they feel (group-talk-feelings.md §2). Being weighed
// down by a heavy answer lowers it by one step. Relief leaves it as it is.
// Before readinessVersion, and for anyone without an outgoing level level, it is
// just the outgoing level.
func (b *Town) readiness(id string) int {
	person := b.Entities[id]
	if b.ContentVersion < readinessVersion || person.Outgoing == 0 {
		return person.Outgoing
	}
	return min(max(person.Outgoing+b.feelingShift(person), 1), maxOutgoing)
}

// feelingShift sums the person's current feelings, scaled by intensity,
// between -3 and +3. Weighed down is one step down, each step of
// embarrassment or withdrawal one more, and each step of being pleased one up.
func (b *Town) feelingShift(person SpatialEntity) int {
	shift := person.Pleased - person.Embarrassed - person.Loss.level(closedOff)
	if person.Occupied {
		shift--
	}
	return min(max(shift, -3), 3)
}

// readinessIn is readiness in a particular circle: outgoing level moved by
// feelings and by the company (group-talk-feelings.md §2). The circle is
// everyone taking part, the person included. Before companyShiftVersion the
// company makes no difference.
func (b *Town) readinessIn(id string, circle []string) int {
	person := b.Entities[id]
	if b.ContentVersion < companyShiftVersion || person.Outgoing == 0 {
		return b.readiness(id)
	}
	shift := b.feelingShift(person) + b.companyShift(id, circle) + b.moodShift(person)
	if b.wornOut(person) {
		shift-- // Worn out by people, a step less ready to speak.
	}
	return min(max(person.Outgoing+shift, 1), maxOutgoing)
}

// companyShift is +1 when most of the others are familiar, +1 more when
// someone there is liked, +1 more when someone there is trusted, -1 when
// someone there is distrusted, and -1 for each stranger beyond the first. Fear or resentment (-2) come with a later
// checkpoint. It runs from -2 to +3.
func (b *Town) companyShift(id string, circle []string) int {
	others, familiar := 0, 0
	for _, other := range circle {
		if other == id || b.Entities[other].Kind != Actor {
			continue
		}
		others++
		if b.familiar(id, other) {
			familiar++
		}
	}
	shift := 0
	if others > 0 && familiar*2 > others {
		shift++
	}
	if b.likesSomeoneIn(id, circle) {
		shift++
	}
	if b.trustsSomeoneIn(id, circle) {
		shift++
	}
	if b.distrustsSomeoneIn(id, circle) {
		shift--
	}
	if strangers := others - familiar; strangers > 1 {
		shift -= strangers - 1
	}
	return min(max(shift, -2), 3)
}

// familiar reports whether id knows other: other introduced themselves to
// id, or they are the guest and the clerk, who came to the bakery together.
func (b *Town) familiar(id, other string) bool {
	if b.recognizes(id, other) {
		return true
	}
	prefix := url.PathEscape(b.WorldID) + "/"
	pair := []string{prefix + "guest", prefix + "clerk"}
	return slices.Contains(pair, id) && slices.Contains(pair, other)
}

// tableCircle is everyone sitting at the second table.
func (b *Town) tableCircle() []string {
	table := b.Entities[url.PathEscape(b.WorldID)+"/guest"].Placement
	var circle []string
	for id, e := range b.Entities {
		if e.Kind == Actor && e.Seated && e.Placement == table {
			circle = append(circle, id)
		}
	}
	slices.Sort(circle)
	return circle
}
