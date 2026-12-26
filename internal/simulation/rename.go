// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"unicode"
)

// A new name, at the council (owner, 26 December 2026: "user can change
// their name at the town's council but it costs money, just a little").
// At the town hall while it's open, anyone, player or townsperson, can
// have their name changed for a small fee, which goes to the council's
// takings like any other. The new name is kept as typed, and everyone
// uses it from then on.

const ActionRename ActionKind = "rename"

var renamePhraseIDs = []string{"rename-done", "rename-not-here", "rename-short", "rename-same", "rename-taken", "rename-bad", "rename-fee-note"}

// Seeded: each draws its own (seeded_number.go).
var nameFeePence = seededNumber{"name fee pence", 150, 400} // In pence or cents; in whole money, two to four.

// NameFee is what a new name costs at the council, 0 in a town without money.
func (b *Town) NameFee() int64 {
	switch {
	case !b.hasMoney():
		return 0
	case b.Pence:
		return int64(b.number(nameFeePence))
	}
	return int64(b.rangeFor("council/name fee", 2, 4))
}

// AtNameDesk reports whether someone could have their name changed here
// and now: in the town hall, while it's open.
func (b *Town) AtNameDesk(id string) bool {
	hall := b.hall()
	return hall != nil && b.Entities[id].Placement.Cell.FloorID == hall.FloorID && b.openAt(hall, b.now)
}

// ownName is someone's own name: the player's person name, or a townsperson's.
func (b *Town) ownName(id string) string {
	if e := b.Entities[id]; e.IdentityName != "" {
		return e.IdentityName
	}
	return b.Entities[id].Name
}

// renameTo takes the new name as typed, at the council.
func (b *Town) renameTo(id, name string) (spatialEffect, *actionFailure) {
	name = strings.Join(strings.Fields(name), " ")
	e := b.Entities[id]
	fee := b.NameFee()
	vars := map[string]string{"name": name, "fee": b.amount(fee)}
	switch {
	case !b.AtNameDesk(id):
		return spatialEffect{}, b.namedActionFail("action_unavailable", "rename-not-here", "Names are changed at the town hall, while it's open.", vars)
	case !goodName(name):
		return spatialEffect{}, b.namedActionFail("action_unavailable", "rename-bad", "A name is letters, with spaces, hyphens or apostrophes between, up to 40 of them.", vars)
	case strings.EqualFold(name, b.ownName(id)):
		return spatialEffect{}, b.namedActionFail("action_unavailable", "rename-same", "That's your name already.", vars)
	case b.nameTaken(id, name):
		return spatialEffect{}, b.namedActionFail("action_unavailable", "rename-taken", "Someone in town already goes by {name}.", vars)
	case e.Money < fee:
		return spatialEffect{}, b.namedActionFail("action_unavailable", "rename-short", "A new name costs {fee}, and you haven't enough.", vars)
	}
	message := b.fillPhrase("rename-done", "You pay {fee}, and the clerk writes your new name in the book: {name}.", vars)
	return spatialEffect{kind: "name_changed", entityID: id, entity: e, message: message,
		payload: EventPayload{Body: name, Delta: fee}}, nil
}

// renamed is the new name taken, and the fee paid to the council.
func (b *Town) renamed(event Event, e *SpatialEntity) {
	if event.Payload.Delta > 0 && e.Money >= event.Payload.Delta {
		e.Money -= event.Payload.Delta
		if hall := b.hall(); hall != nil {
			b.takeSale(hall, event.Payload.Delta) // taxes.go
		}
	}
	if e.IdentityName != "" || event.ActorID == b.playerID() {
		e.IdentityName = event.Payload.Body
	} else {
		e.Name = event.Payload.Body
	}
}

// goodName is letters, with single spaces, hyphens or apostrophes between,
// at most 40 in all.
func goodName(name string) bool {
	if name == "" || len([]rune(name)) > 40 {
		return false
	}
	runes := []rune(name)
	for i, r := range runes {
		letter := unicode.IsLetter(r)
		if !letter && (i == 0 || i == len(runes)-1 || !strings.ContainsRune(" -'’", r) || !unicode.IsLetter(runes[i-1])) {
			return false
		}
	}
	return true
}

// nameTaken reports whether someone else in town goes by this name.
func (b *Town) nameTaken(id, name string) bool {
	for other, e := range b.Entities {
		if other != id && e.Kind == Actor && strings.EqualFold(b.ownName(other), name) {
			return true
		}
	}
	return false
}
