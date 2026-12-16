// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strconv"

// Variants (docs/plans/richer-words.md): a phrase can have others that say
// the same thing another way, under its id with -2, -3 and so on. A pack can
// add more, or replace any, in its own catalog. Which one is said is a
// seeded pick from the caller, so a replay reads the same.

// mostVariants bounds the search for a phrase's variants.
const mostVariants = 32

// variant is one of id's variants, by pick: id itself, then id-2, id-3 and
// on, for as long as the catalog or the fallbacks have them.
func (b *Town) variant(id string, pick uint64, fallback func(string) string) string {
	ids := []string{id}
	for n := 2; n <= mostVariants; n++ {
		next := id + "-" + strconv.Itoa(n)
		if b.Phrases[next] == "" && fallback(next) == "" {
			break
		}
		ids = append(ids, next)
	}
	which := ids[pick%uint64(len(ids))]
	return b.phrase(which, fallback(which))
}
