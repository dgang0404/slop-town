// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Everyday play (docs/printouts/README.md, 2 December 2026): the four things
// left open after playing the base game alone. In a sized town:
//   - Following. A walk to someone on the move goes on while the walker keeps
//     pace with them, not only while gaining (coordinator.go). The terminal
//     caps one walk, so someone keeping ahead can't lead you on all day.
//   - The prep bench is a thing in the workplace, seen and walked to, and
//     kneading works within reach of it, not only on its square.
//   - Greeting again. Someone you've introduced yourself to already knows
//     you: “Ruth Ali already knows you.” instead of a second introduction.
//   - Done errands. `tasks` remembers what you brought people, so a finished
//     errand isn't “Nobody has asked you for anything.” (DoneTasks).
//
// Bench is a fixed work surface, such as the workplace's prep bench.
const Bench EntityKind = "bench"

// DoneTasks are the requests this character brought what was asked for, in
// their own words.
func (b *Town) DoneTasks(actor string) []string {
	var done []string
	for _, q := range b.Quests {
		if q.DoneBy != actor {
			continue
		}
		done = append(done, b.formatDoneTask(q))
	}
	return done
}
