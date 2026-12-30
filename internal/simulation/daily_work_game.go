// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// A job change clears attendance at the old workplace. Games belong to the person.
func (a Attendance) newJob() Attendance {
	return Attendance{GameDay: a.GameDay, Games: a.Games, GamesStarted: a.GamesStarted}
}

func (a Attendance) playedToday(tick int64) bool {
	return a.GameDay == townDay(tick) && a.Games > 0
}

// Only starting a game advances the shuffle. A day off or a menu preview
// leaves the next game alone.
func (b *Town) dailyWorkGame(id string, a Attendance) string {
	deck := slices.Clone(jobGameKinds)
	i := a.GamesStarted
	shuffle(b.Seed, fmt.Sprintf("daily work game/%s/%d", id, i/uint64(len(deck))), deck)
	return deck[i%uint64(len(deck))]
}
