// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"regexp"
	"strings"
)

var tableRoleWords = regexp.MustCompile(`\b([Tt])he (guest|clerk)\b`)

// named writes the two at the street table and the workplace's staff as the
// town names them: a test's "the guest", "The clerk" or "the baker" becomes
// their own name, which the seed draws (docs/plans/full-town-cleanup.md,
// step 3, parts 2 and 3). A town that still calls them by role keeps the
// words as they are.
func named(b *Town, s string) string {
	prefix := url.PathEscape(b.WorldID) + "/"
	s = tableRoleWords.ReplaceAllStringFunc(s, func(m string) string {
		e, ok := b.Entities[prefix+m[len("the "):]]
		if !ok {
			return m
		}
		return nameFor(b, m, e.Name)
	})
	for i, word := range []string{"first worker", "second worker"} { // Whatever their trade.
		if i < len(b.staffPosts()) {
			words := regexp.MustCompile(`\b[Tt]he ` + word + `\b`)
			s = words.ReplaceAllStringFunc(s, func(m string) string { return nameFor(b, m, b.Entities[prefix+b.staffPosts()[i].LocalID()].Name) })
		}
	}
	for _, post := range b.staffPosts() {
		e, ok := b.Entities[prefix+post.LocalID()]
		if !ok || e.Name == post.Role {
			continue
		}
		words := regexp.MustCompile(`\b[Tt]he ` + regexp.QuoteMeta(post.Role) + `\b`)
		s = words.ReplaceAllStringFunc(s, func(m string) string { return nameFor(b, m, e.Name) })
	}
	return s
}

// nameFor writes a name where a role was, capitalised as the role was.
func nameFor(b *Town, role, name string) string {
	if strings.HasPrefix(role, "The") {
		return b.theWhoCap(name)
	}
	return b.theWho(name)
}
