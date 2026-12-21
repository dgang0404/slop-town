// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// The words in why the player is in town that can be flipped (owner, 20
// December 2026, "maximum slots"). A reason's lines name word lists as
// {~reason_NAME}; the same word goes in what the player knows and in what
// they tell. The seed picks each word unless the player has, and the filled
// lines are kept in the town's Arrival, so a save keeps them.

// ReasonSlot is one word of a reason that can be flipped, with the words it
// can be, its own first.
type ReasonSlot struct {
	Name, Word string
	Words      []string
}

// ReasonSlots are a reason's words in the order its line has them: the
// player's where chosen, otherwise the seed's.
func ReasonSlots(r catalog.PlayerReason, pattern func(string) (string, error), chosen map[string]string, seed int64) ([]ReasonSlot, error) {
	var slots []ReasonSlot
	for _, name := range slotNames(r.Line + " " + r.Told) {
		if slices.ContainsFunc(slots, func(s ReasonSlot) bool { return s.Name == name }) {
			continue
		}
		if pattern == nil {
			return nil, fmt.Errorf("no words for %q", name)
		}
		body, err := pattern(wordListPrefix + name)
		if err != nil {
			return nil, err
		}
		words := strings.Split(body, "|")
		word := words[seededSample(seed, "player/reason/"+name, 0)%uint64(len(words))]
		if want, ok := chosen[name]; ok {
			if !slices.Contains(words, want) {
				return nil, fmt.Errorf("%q isn't one of the words for why you're in town", want)
			}
			word = want
		}
		slots = append(slots, ReasonSlot{Name: name, Word: word, Words: words})
	}
	return slots, nil
}

// FillReason puts the slots' words in a reason's lines.
func FillReason(r catalog.PlayerReason, slots []ReasonSlot) catalog.PlayerReason {
	for _, s := range slots {
		r.Line = strings.ReplaceAll(r.Line, "{~"+s.Name+"}", s.Word)
		r.Told = strings.ReplaceAll(r.Told, "{~"+s.Name+"}", s.Word)
	}
	return r
}
