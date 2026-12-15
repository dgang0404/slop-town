// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
)

// The pull's numbers, for developers (story pulls, step 5). How strong the
// town's pull is never shows in play; `sloptown beats` shows it, so the
// balance can be tuned: the pull today, or why there's none, and for
// everyone it fits, whom it would send them to see, their chance by nature,
// and whether they follow it today.

// TownPullLines describe the town's pull on the day of this tick.
func (b *Town) TownPullLines(tick int64) []string {
	play, progress, ok := b.TownPlayNow()
	if !ok || !b.sized() {
		return nil
	}
	next := len(progress.Reached)
	if next >= len(play.Stages) {
		return []string{"Pull: none; the play is told out"}
	}
	stage := play.Stages[next]
	day := townDay(tick)
	pull, ok := b.townPull(b.playerID(), day)
	if !ok {
		rest, _, _ := b.pullPace(play.ID, next)
		var wants []string
		for _, beat := range stage.Beats {
			if want, ok := pullsFor[beat]; ok {
				wants = append(wants, want)
			}
		}
		if len(wants) == 0 {
			return []string{fmt.Sprintf("Pull: none; nothing pulls toward %q (%s)", stage.Title, strings.Join(stage.Beats, ", "))}
		}
		from := townDay(progress.Reached[next-1]) + rest
		return []string{fmt.Sprintf("Pull: none yet; %q rests until day %d", stage.Title, from)}
	}
	rest, start, growth := b.pullPace(play.ID, next)
	line := fmt.Sprintf("Pull: toward %s for %q, %d in 100 today (rested %d days; started at %d, growing %d a day, at most %d)",
		strings.Join(pull.Wants, ", "), stage.Title, pull.Strength, rest, start, growth, pullCap)
	if len(pull.With) > 0 {
		var names []string
		for _, id := range pull.With {
			names = append(names, b.called(id))
		}
		line += "; only with " + strings.Join(names, " and ")
	}
	lines := []string{line}
	following := 0
	for _, id := range b.sortedActors() {
		if b.Entities[id].Dead || !b.isTownsfolk(id) && id != b.playerID() {
			continue
		}
		for _, fit := range b.pullFits(id, day, pull) {
			verdict := "declines today"
			if fit.follows {
				verdict = "follows today"
				following++
			}
			lines = append(lines, fmt.Sprintf("  %s: %s, to %s (one of %d), %d in 100, %s", b.called(id), fit.want, b.called(fit.who), fit.targets, fit.chance, verdict))
			if fit.follows {
				break
			}
		}
	}
	lines[0] += fmt.Sprintf("; %d of %d fitting follow today", following, len(lines)-1)
	return lines
}
