// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

var roomLines = []string{"room-corner", "room-light-detail", "room-threshold", "room-hush", "room-light", "room-clock", "room-draught", "room-dust", "room-echo", "room-left-behind", "room-floorboard"}
var homeLines = []string{"room-heights", "room-table", "room-doormat", "room-wallpaper", "room-own-smell"}
var shopLines = []string{"room-counter", "room-card"}
var roomDetails = []string{"room-trail", "room-sill", "room-colour", "room-nail", "room-low-writing", "room-crack", "room-mends", "room-hidden", "room-door-back"}

func descriptionIDs() []string {
	return slices.Concat(roomLines, homeLines, shopLines, roomDetails, objectLines, todayIDs, closerIDs, passageIDs())
}

func (b *Town) fragment(ids []string, m wordMoment, vars map[string]string) string {
	ids = b.worded(ids)
	if len(ids) == 0 {
		return ""
	}
	id := ids[seededSample(b.Seed, "fragment/"+m.key, 0)%uint64(len(ids))]
	return b.lineAt(id, "", vars, m)
}

// worded leaves out lines this town's saved words don't have, so a save from
// before a line was written never draws an empty one.
func (b *Town) worded(ids []string) []string {
	return slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return strings.TrimSpace(b.Phrases[id]) == "" })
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
	if m.place == PlaceHome {
		return b.fragment(slices.Concat(roomLines, homeLines), m, nil)
	}
	return b.fragment(slices.Concat(roomLines, shopLines), m, nil)
}

var objectLines = []string{"history-stamp", "history-hand", "history-colour", "history-trace", "history-mended", "history-number", "history-worn", "history-rubbed-out", "history-smell", "history-nick"}

// The saved ID travels with the object. Its history uses neither the
// holder's location nor the observer's day or mood.
func (b *Town) objectHistory(ref string) string {
	e := b.Entities[ref]
	if e.Food || e.PickedTick != 0 || e.RequestedItem != "" || e.Kind != Container && e.Kind != Bench && (e.Kind != Item || !e.Portable) {
		return ""
	}
	return b.fragment(objectLines, wordMoment{stable: true, key: "object/" + ref}, nil)
}
