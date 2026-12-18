// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strconv"
	"strings"
)

// Variants (docs/plans/richer-words.md): a phrase can have others that say
// the same thing another way, under its id with -2, -3 and so on. A pack can
// add more, or replace any, in its own catalog. Which one is said is a
// seeded pick from the caller, so a replay reads the same.

// mostVariants bounds the search for a phrase's variants.
const mostVariants = 32

// variant is one of id's variants, by pick: id itself, then id-2, id-3 and
// on, for as long as the catalog or the fallbacks have them. A voice's
// variants number the phrase, not the voice: reply-no-news-2~warm.
func (b *Town) variant(id string, pick uint64, fallback func(string) string) string {
	which := b.variantID(id, pick, fallback)
	return b.phrase(which, fallback(which))
}

// variantID is which of id's variants the pick lands on.
func (b *Town) variantID(id string, pick uint64, fallback func(string) string) string {
	ids := []string{id}
	base, voice, voiced := strings.Cut(id, "~")
	for n := 2; n <= mostVariants; n++ {
		next := base + "-" + strconv.Itoa(n)
		if voiced {
			next += "~" + voice
		}
		if b.Phrases[next] == "" && fallback(next) == "" {
			break
		}
		ids = append(ids, next)
	}
	return ids[pick%uint64(len(ids))]
}

// saidBy is a line someone says, in one of its wordings, seeded for the
// speaker and the moment. It's for replies kept as said, in the exchange,
// never for words worked out again later.
func (b *Town) saidBy(id, plain, speaker string) string {
	which := b.variantID(id, seededSample(b.Seed, "words/"+speaker+"/"+id, uint64(b.now)), func(v string) string { return replyVariants[v] })
	if which == id {
		return b.lineAt(id, plain, nil, wordMoment{person: speaker, tick: b.now})
	}
	return b.lineAt(which, replyVariants[which], nil, wordMoment{person: speaker, tick: b.now})
}
