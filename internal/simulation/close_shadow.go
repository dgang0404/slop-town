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
// Told in full, only a line for this step is used, so the stay still fits
// what is happening.
func (b *Town) closeShadowTold(id, speaker, listener, words string) string {
	side := b.closeShadowSide(speaker, listener)
	if side == "" || b.Content == nil {
		return words
	}
	s := b.closeOf(speaker, listener)
	if s != nil && s.Full {
		line := fmt.Sprintf("%s-%s-%d", id, side, s.Step+1)
		if b.Content.Lines[line] != "" {
			return b.closeLine(line, words)
		}
		kind := strings.ReplaceAll(strings.TrimPrefix(id, "close-"), "-", "_")
		list := fmt.Sprintf("cl_%s_%s_%d", kind, side, s.Step+1)
		if b.hasWordList(list) {
			return b.pickWord(list, fmt.Sprintf("close/shadow/%s/%s/%s/%d/%d", id, speaker, listener, s.Step, b.now))
		}
		return words
	}
	if b.Content.Lines[id+"-"+side] != "" {
		return b.closeLine(id+"-"+side, words)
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
	told := b.closeWords(speaker, listener, b.pickWord(list, fmt.Sprintf("close/shadow/told/%s/%s/%d", speaker, listener, b.now)))
	return told
}

// closeShadowToldFits reports whether a shadow clause still belongs after
// this telling: the same pace, named twice, reads as a stuck record, and a
// clause from the middle of the evening doesn't belong once they have come
// or are settling.
func closeShadowToldFits(told, shadow string, step int) bool {
	if shadow == "" {
		return false
	}
	told, shadow = strings.ToLower(told), strings.ToLower(strings.TrimSuffix(shadow, "."))
	if strings.Contains(told, shadow) {
		return false
	}
	if strings.Contains(told, "pace") && strings.Contains(shadow, "pace") {
		return false
	}
	if step >= 5 && strings.Contains(shadow, "not close") {
		return false
	}
	if step >= 5 {
		for _, word := range []string{"pace", "angle", "hand where", "lead", "next move", "shifts you", "once more", "fusses", "moves your hand", "just so", "more, then more", "all of it at once"} {
			if strings.Contains(shadow, word) {
				return false
			}
		}
	}
	return true
}
