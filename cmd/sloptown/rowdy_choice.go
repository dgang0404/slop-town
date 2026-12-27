// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"cmp"
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// rowdyChoices is how rough the town is, asked only with a pack that has the
// brawler's fights ticked (owner, 24 December 2026).
func rowdyChoices(packs []string) []newGameChoice {
	lists, err := composePacks(packs)
	if err != nil || lists == nil || !slices.Contains(lists.Themes, simulation.ThemeBrawl) {
		return nil
	}
	c := newGameChoice{word: "rowdiness", title: "How rough the town is", options: []newGameOption{
		{"calm: a fight is rare", simulation.RowdyCalm}, {"rowdy: a fight now and then", simulation.RowdyRowdy}, {"wild: mind how you go", simulation.RowdyWild}},
		explain: "How often the townsfolk have a bad day and take it out on somebody, you included."}
	c.now = func(p *newGamePicks) string { return cmp.Or(p.rowdy, simulation.RowdyRowdy) }
	c.set = func(p *newGamePicks, v string) error {
		if v != "" && !slices.Contains(simulation.Rowdinesses(), v) {
			return errChooseFromList
		}
		p.rowdy = v
		return nil
	}
	return []newGameChoice{c}
}
