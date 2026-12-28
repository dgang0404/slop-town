// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// speechMods is the ways of talking the ticked packs bring.
func speechMods(packs []string) []simulation.SpeechMod {
	lists, err := composePacks(packs)
	if err != nil || lists == nil {
		return nil
	}
	return lists.Speech
}

// speechChoices is how the player talks, asked only with a speech mod ticked
// (owner, 27 December 2026). Everybody else's is the seed's.
func speechChoices(packs []string) []newGameChoice {
	mods := speechMods(packs)
	if len(mods) == 0 {
		return nil
	}
	options := []newGameOption{{"the ordinary way", simulation.PlainSpeech}}
	for _, m := range mods {
		options = append(options, newGameOption{m.Name, m.Pack})
	}
	c := newGameChoice{word: "speech", title: "How you talk", options: options,
		explain: "The packs you ticked bring ways of talking. Everybody in town has one of them. This is yours."}
	c.now = func(p *newGamePicks) string { return p.speechPick() }
	c.set = func(p *newGamePicks, v string) error {
		if v != "" && !slices.ContainsFunc(options, func(o newGameOption) bool { return o.value == v }) {
			return errChooseFromList
		}
		p.speech = v
		return nil
	}
	return []newGameChoice{c}
}

// speechPick is the player's way of talking, or the seed's once its pack is
// unticked.
func (p *newGamePicks) speechPick() string {
	mods := speechMods(p.packs)
	if len(mods) > 0 && p.speech == simulation.PlainSpeech || slices.ContainsFunc(mods, func(m simulation.SpeechMod) bool { return m.Pack == p.speech }) {
		return p.speech
	}
	return ""
}
