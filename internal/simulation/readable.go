// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strconv"
	"strings"
)

// A town that reads easily (owner requests, 2 December 2026). From
// readableVersion:
//   - Front doors carry the family's name: “the Mossgrove door”, and, if
//     two households share a name, its number too: “the Briarwell door at
//     number 5”. Before, every door was “the door of number 1”.
//   - Waiting stops for someone only once they come close, within three
//     squares, not whenever someone appears far down the street
//     (long_wait.go).
//   - Walking toward someone who's moving follows them while you gain on
//     them, instead of pausing after one step (coordinator.go).
//   - Asking someone whether they saw what another said they saw comes near
//     the top of the menu; before, a full menu could leave no room for it,
//     so an alibi couldn't be checked (dialogue.go).
//   - A knock nobody answers says so.
//   - Seeing someone fall stops a wait, wherever they are in sight.
//   - At home, going to sleep walks you to your bed first, in whichever
//     room it is (home.go).
//   - Finding the body yourself is a moment of your story (beats.go),
//     and the word that spreads next morning doesn't tell it twice.
//   - A visitor whose knock goes unanswered gives up and goes home, instead
//     of knocking every minute (outings.go).
const (
	readableVersion = 98
	closeEnough     = closeWatch // How near someone comes before a wait stops for them.
	limitedWitness  = 3          // How many “X said you saw…” questions lead a menu.
)

// familyName is a household's family name: its first member's last name.
func (b *Town) familyName(h *Home) string {
	members := h.household()
	if len(members) == 0 {
		return ""
	}
	fields := strings.Fields(b.Entities[members[0]].Name)
	if len(fields) < 2 {
		return ""
	}
	return fields[len(fields)-1]
}

// doorName is what a home's front door is called.
func (b *Town) doorName(h *Home) string {
	if b.ContentVersion >= busyStreetVersion && len(b.SideStreets) > 0 {
		// House numbers repeat on each street: where two doors would share
		// a name, each says its street too (long_wait.go).
		name := b.plainDoorName(h)
		for i := range b.Homes {
			if other := &b.Homes[i]; other.Owner != h.Owner && other.Number == h.Number && b.plainDoorName(other) == name {
				if family := b.familyName(h); family != "" && b.ContentVersion >= readableVersion {
					return family + " door at " + strconv.Itoa(h.Number) + " " + b.streetNameOn(h.Outside)
				}
				return "door of " + strconv.Itoa(h.Number) + " " + b.streetNameOn(h.Outside)
			}
		}
		return name
	}
	return b.plainDoorName(h)
}

// plainDoorName is a front door's name on a single street.
func (b *Town) plainDoorName(h *Home) string {
	family := b.familyName(h)
	if b.ContentVersion < readableVersion || family == "" {
		return "door of number " + strconv.Itoa(h.Number)
	}
	shared := 0
	for i := range b.Homes {
		if b.familyName(&b.Homes[i]) == family {
			shared++
		}
	}
	if shared > 1 {
		return family + " door at number " + strconv.Itoa(h.Number)
	}
	return family + " door"
}

// nameDoors names every front door for its household, in a new town.
func (b *Town) nameDoors() {
	for i := range b.Homes {
		h := &b.Homes[i]
		if d, ok := b.Entities[h.Door]; ok {
			d.Name = b.doorName(h)
			b.Entities[h.Door] = d
		}
	}
}
