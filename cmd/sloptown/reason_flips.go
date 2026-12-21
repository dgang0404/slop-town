// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/simulation/catalog"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
	"github.com/dgang0404/slop-town/internal/view"
)

// Flipping the words of why you're in town, on the new-game screen, as with
// a look's (owner, 20 December 2026, "maximum slots"). A pick is the
// reason's ID, then its words in order: "family/grandfather/house". The
// ticked reason shows its line, with a ‹ word › row for each word.

const reasonSep = "/"

func reasonWords(c newGameChoice, all []catalog.PlayerReason) newGameChoice {
	set := c.set
	c.set = func(p *newGamePicks, v string) error {
		id, words, _ := strings.Cut(v, reasonSep)
		if err := set(p, id); err != nil {
			return err
		}
		p.self.ReasonWords = nil
		at := slices.IndexFunc(all, func(r catalog.PlayerReason) bool { return r.ID == id })
		if words == "" || at < 0 {
			return nil
		}
		slots, err := simulation.ReasonSlots(all[at], lexicon.Pattern, nil, p.seed)
		if err != nil {
			return err
		}
		chosen := map[string]string{}
		for i, w := range strings.Split(words, reasonSep) {
			if i < len(slots) {
				chosen[slots[i].Name] = w
			}
		}
		if _, err := simulation.ReasonSlots(all[at], lexicon.Pattern, chosen, p.seed); err != nil {
			return err
		}
		p.self.ReasonWords = chosen
		return nil
	}
	c.flips = func(p *newGamePicks, id string) *flipped {
		at := slices.IndexFunc(all, func(r catalog.PlayerReason) bool { return r.ID == id })
		if id == "" || id != p.reason || at < 0 {
			return nil
		}
		slots, err := simulation.ReasonSlots(all[at], lexicon.Pattern, p.self.ReasonWords, p.seed)
		if err != nil || len(slots) == 0 {
			return nil
		}
		words := make([]string, len(slots))
		for i, s := range slots {
			words[i] = s.Word
		}
		pick := func(ws []string) string { return id + reasonSep + strings.Join(ws, reasonSep) }
		f := &flipped{label: strings.TrimSuffix(simulation.FillReason(all[at], slots).Line, "."), value: pick(words)}
		for i, s := range slots {
			n := slices.Index(s.Words, s.Word)
			turned := func(by int) string {
				next := slices.Clone(words)
				next[i] = s.Words[(n+by+len(s.Words))%len(s.Words)]
				return c.word + " " + pick(next)
			}
			f.slots = append(f.slots, view.StartSlot{Word: s.Word, Back: turned(-1), On: turned(1), Of: len(s.Words)})
		}
		return f
	}
	return c
}
