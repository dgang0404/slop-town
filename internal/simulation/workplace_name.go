// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"regexp"
)

// From workplaceNameVersion the starting workplace goes by its own kind
// everywhere. Since version 125 a town can start with a confectionery, a
// cookhouse or a restaurant instead of a bakery, and its staff, history and
// entrance said so, but the lines for being inside it, in its doorway, its
// phone and its chapter in the journal still said “bakery”: “You walk toward
// the confectionery. … You reach the bakery doorway. You enter the bakery.”
// Every catalog line that says “bakery” means the starting workplace (no
// street shop is a bakery), so in such a town it's told by its kind.
const workplaceNameVersion = 227

var bakeryWord = regexp.MustCompile(`\b([Bb])akery\b`)

// Workplace is what the starting workplace is called: “bakery”, or from
// workplaceNameVersion its own kind.
func (b *Town) Workplace() string {
	if b == nil || b.ContentVersion < workplaceNameVersion {
		return "bakery"
	}
	return b.workplaceKind()
}

// namedWorkplace tells a line about the bakery with the workplace's own name.
func (b *Town) namedWorkplace(text string) string {
	kind := b.Workplace()
	if kind == "bakery" {
		return text
	}
	return bakeryWord.ReplaceAllStringFunc(text, func(w string) string {
		if w[0] == 'B' {
			return capitalize(kind)
		}
		return kind
	})
}

// nameWorkplacePhone names a new town's workplace phone for the workplace:
// “the confectionery phone”.
func (b *Town) nameWorkplacePhone() {
	id := url.PathEscape(b.WorldID) + "/bakery-phone"
	if e, ok := b.Entities[id]; ok && b.Workplace() != "bakery" {
		e.Name = b.Workplace() + " phone"
		b.Entities[id] = e
	}
}
