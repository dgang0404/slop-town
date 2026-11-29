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
)

// Difficulties lists the levels from easiest to hardest.
var Difficulties = []string{Easy, Medium, Hard, SuperHard}

// savedDifficulty is how a level is saved. Medium is saved as empty, like
// every save made before difficulty existed.
func savedDifficulty(level string) (string, bool) {
	switch level {
	case "", Medium:
		return "", true
	case Easy, Hard, SuperHard:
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
func NoTakeBacks(level string) bool { return level == Hard || level == SuperHard }
