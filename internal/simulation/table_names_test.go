// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"regexp"
	"strings"
)

var tableRoleWords = regexp.MustCompile(`\b([Tt])he (guest|clerk)\b`)

// named writes the two at the street table as the town names them: a test's
// "the guest" or "The clerk" becomes their own name, which the seed draws
// (docs/plans/full-town-cleanup.md, step 3, part 2). A town that still calls
// them by role keeps the words as they are.
func named(b *Town, s string) string {
	return tableRoleWords.ReplaceAllStringFunc(s, func(m string) string {
		role := m[len("the "):]
		e, ok := b.Entities[url.PathEscape(b.WorldID)+"/"+role]
		if !ok {
			return m
		}
		if strings.HasPrefix(m, "The") {
			return b.theWhoCap(e.Name)
		}
		return b.theWho(e.Name)
	})
}
