// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Difficulty sets the player's resources and how saving works
// (docs/plans/difficulty.md). It never sets personality. Saving belongs to
// the terminal and storage; the save records the level it was started on.
const (
	Easy      = "easy"
	Medium    = "medium"
	Hard      = "hard"
	SuperHard = "super-hard"
	// Each harder level takes ten seconds off super hard's minute to respond.
	// The names are placeholders until the owner names them.
	SuperHard50 = "super-hard-50"
	SuperHard40 = "super-hard-40"
	SuperHard30 = "super-hard-30"
)

// Difficulties lists the levels from easiest to hardest.
var Difficulties = []string{Easy, Medium, Hard, SuperHard, SuperHard50, SuperHard40, SuperHard30}

// savedDifficulty is how a level is saved. Medium is saved as empty, like
// every save made before difficulty existed.
func savedDifficulty(level string) (string, bool) {
	switch level {
	case "", Medium:
		return "", true
	case Easy, Hard, SuperHard, SuperHard50, SuperHard40, SuperHard30:
		return level, true
	}
	return "", false
}

func (b *Bakery) difficulty() string {
	if b == nil || b.Difficulty == "" {
		return Medium
	}
	return b.Difficulty
}

// NoTakeBacks reports whether a level keeps one save and no way back.
func NoTakeBacks(level string) bool { return level == Hard || ResponseSeconds(level) > 0 }

// ResponseSeconds is how long the player has to answer each prompt in real
// time on super hard and above, or 0 for no limit. The limit belongs to the
// terminal: it is wall-clock time, not town time.
func ResponseSeconds(level string) int {
	switch level {
	case SuperHard:
		return 60
	case SuperHard50:
		return 50
	case SuperHard40:
		return 40
	case SuperHard30:
		return 30
	}
	return 0
}
