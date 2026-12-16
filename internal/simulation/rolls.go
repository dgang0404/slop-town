// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"regexp"
	"strings"
)

// chance is a seeded roll: the draw from this stream and index, out of outOf,
// comes in under under. It's the same sum the inline rolls did
// (seededSample(…)%outOf < under), so what happens doesn't change. A roll
// about the player is noted for the marked printouts (trace.go), with its odds
// and what came up, which tells bad luck apart from a bug.
func (b *Town) chance(stream string, index, outOf uint64, under int64) bool {
	rolled := seededSample(b.Seed, stream, index) % outOf
	hit := int64(rolled) < under
	if Note != nil && strings.Contains(stream, b.playerID()) {
		Note(TraceNote{Kind: "roll", Text: b.rollText(stream, outOf, under, rolled, hit)})
	}
	return hit
}

// rollText reads a roll as "chat/warm · Lina Rossi → you: 25 in 100, rolled
// 61, no": the stream's kind, then the people in it by name.
func (b *Town) rollText(stream string, outOf uint64, under int64, rolled uint64, hit bool) string {
	ids := regexp.MustCompile(regexp.QuoteMeta(strings.TrimSuffix(b.playerID(), "player")) + `[A-Za-z0-9_.-]+`)
	kind := stream
	if loc := ids.FindStringIndex(stream); loc != nil {
		kind = strings.TrimSuffix(stream[:loc[0]], "/")
	}
	var who []string
	for _, id := range ids.FindAllString(stream, -1) {
		switch {
		case id == b.playerID():
			who = append(who, "you")
		case b.Entities[id].Kind == Actor:
			who = append(who, b.theName(id))
		}
	}
	answer := "no"
	if hit {
		answer = "yes"
	}
	odds := fmt.Sprintf("%d in %d", max(under, 0), outOf)
	if len(who) == 0 {
		return fmt.Sprintf("%s: %s, rolled %d, %s", kind, odds, rolled, answer)
	}
	return fmt.Sprintf("%s · %s: %s, rolled %d, %s", kind, strings.Join(who, " → "), odds, rolled, answer)
}
