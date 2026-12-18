// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

var roomLines = []string{"room-corner", "room-light-detail", "room-threshold", "room-hush", "room-light", "room-clock"}
var roomDetails = []string{"room-trail", "room-sill", "room-colour"}

func descriptionIDs() []string {
	return slices.Concat(roomLines, roomDetails, objectLines, todayIDs, passageIDs())
}

func (b *Town) fragment(ids []string, m wordMoment, vars map[string]string) string {
	id := ids[seededSample(b.Seed, "fragment/"+m.key, 0)%uint64(len(ids))]
	return b.lineAt(id, "", vars, m)
}

// Both floors of a home have the same character. The details don't change
// with who comes in, or with the hour at which they look.
func (b *Town) roomWords(at CellPosition, close bool) string {
	m := wordMoment{stable: true}
	if h := b.homeAt(at); h != nil {
		m.place, m.key = PlaceHome, h.FloorID
	} else if bz := b.businessAt(at); bz != nil && !b.isGraveyard(bz) {
		m.place, m.key = bz.Kind, bz.FloorID
		if b.isWorkplace(bz) {
			m.place = b.workplaceKind()
		}
	} else {
		return ""
	}
	if close {
		if b.dimAt(at) {
			return ""
		}
		return b.fragment(roomDetails, m, nil)
	}
	return b.fragment(roomLines, m, nil)
}

var objectLines = []string{"history-stamp", "history-hand", "history-colour", "history-trace"}

// The saved ID travels with the object. Its history uses neither the
// holder's location nor the observer's day or mood.
func (b *Town) objectHistory(ref string) string {
	e := b.Entities[ref]
	if e.Food || e.PickedTick != 0 || e.RequestedItem != "" || e.Kind != Container && e.Kind != Bench && (e.Kind != Item || !e.Portable) {
		return ""
	}
	return b.fragment(objectLines, wordMoment{stable: true, key: "object/" + ref}, nil)
}
