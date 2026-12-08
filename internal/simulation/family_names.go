// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

// From familyNamesVersion someone telling what they saw speaks of their own
// close family, a spouse, sweetheart, parent or child, by first name: “At
// 19:19, I saw Pablo go out.”, not “I saw Pablo Kim go out.” from their widow
// (found reading the seed-28 printout). Everyone else keeps their full name.
const familyNamesVersion = 230

// closeName is how teller names someone close to them, or "" to name them
// as anyone would.
func (b *Town) closeName(teller, id string) string {
	if b.ContentVersion < familyNamesVersion || teller == "" || id == "" || teller == id || !b.isTownsfolk(id) {
		return ""
	}
	t, e := b.Entities[teller], b.Entities[id]
	if !b.related(teller, id) && t.Partner != id && e.Partner != teller {
		return ""
	}
	first, _, _ := strings.Cut(e.Name, " ")
	return first
}
