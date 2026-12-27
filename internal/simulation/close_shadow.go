// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
)

// Shadow sides in a private evening (owner, 26 December 2026): when a side
// shows, the pack may give that person their own bed-talk, beyond quiet and
// bold. Consent is unchanged: a shadow side never hears a no as a yes, and
// never keeps a stop from ending the evening.

// closeShadowSide is the shadow side showing now for this person with the
// other, or "" when none shows. The strongest showing side wins.
func (b *Town) closeShadowSide(id, other string) string {
	if b.Shadow == nil || id == "" || other == "" || id == other {
		return ""
	}
	best, strength := "", 0
	for _, r := range b.ShadowAt(id, other) {
		if r.Shows && r.Strength >= strength {
			best, strength = r.Name, r.Strength
		}
	}
	return best
}

// closeShadowTold prefers a pack line for the speaker's showing shadow side,
// such as close-stay-control or close-stay-control-2, over the plain step.
func (b *Town) closeShadowTold(id, speaker, listener, words string) string {
	side := b.closeShadowSide(speaker, listener)
	if side == "" || b.Content == nil {
		return words
	}
	s := b.closeOf(speaker, listener)
	try := []string{id + "-" + side}
	if s != nil && s.Full {
		try = append([]string{fmt.Sprintf("%s-%s-%d", id, side, s.Step+1)}, try...)
	}
	for _, line := range try {
		if b.Content.Lines[line] != "" {
			return b.closeLine(line, words)
		}
	}
	kind := strings.ReplaceAll(strings.TrimPrefix(id, "close-"), "-", "_")
	list := "cl_" + kind + "_" + side // close-stay -> cl_stay_control, if the pack wrote it that way.
	if b.hasWordList(list) {
		return b.pickWord(list, fmt.Sprintf("close/shadow/%s/%s/%s/%d", id, speaker, listener, b.now))
	}
	return words
}

// closeShadowToldLine is a clause the telling adds when the other's shadow
// side is showing, from the pack's cl_told_shadow_SIDE list.
func (b *Town) closeShadowToldLine(speaker, listener string) string {
	_, them := b.closeYouThem(speaker, listener)
	you, _ := b.closeYouThem(speaker, listener)
	side := b.closeShadowSide(them, you)
	if side == "" {
		side = b.closeShadowSide(you, them)
	}
	if side == "" {
		return ""
	}
	list := "cl_told_shadow_" + side
	if !b.hasWordList(list) {
		return ""
	}
	return b.closeWords(speaker, listener, b.pickWord(list, fmt.Sprintf("close/shadow/told/%s/%s/%d", speaker, listener, b.now)))
}
