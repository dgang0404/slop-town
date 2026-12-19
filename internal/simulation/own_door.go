// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strconv"

// Your own front door is yours to look at (owner's playtest, 19 December
// 2026): whoever lives behind a door sees it as “the door of your home at
// number 17”, among a street of doors with other people's names on them. Only
// what they see is named so. What they say and remember keeps the door's own
// name, since it isn't the listener's home.
var ownDoorPhraseIDs = []string{"own-door"}

// nameSeenBy is what a thing is called by the one looking at it.
func (b *Town) nameSeenBy(observer, id string) string {
	e := b.Entities[id]
	if e.Kind != Door {
		return e.Name
	}
	home := b.homeOf(observer)
	if home == nil || home.Door != id {
		return e.Name
	}
	number := strconv.Itoa(home.Number)
	return b.fillPhrase("own-door", "door of your home at number "+number, map[string]string{"number": number})
}
