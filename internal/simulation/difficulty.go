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
	// Each harder level takes ten seconds off super hard's minute to respond,
	// and adds a “duper” (owner decision, 30 November 2026).
	SuperDuperHard           = "super-duper-hard"
	SuperDuperDuperHard      = "super-duper-duper-hard"
	SuperDuperDuperDuperHard = "super-duper-duper-duper-hard"
)

// Difficulties lists the levels from easiest to hardest.
var Difficulties = []string{Easy, Medium, Hard, SuperHard, SuperDuperHard, SuperDuperDuperHard, SuperDuperDuperDuperHard}

// formerNames are the placeholder names the timed levels had before the owner
// named them. Saves made with them still open, and the flag still takes them.
var formerNames = map[string]string{
	"super-hard-50": SuperDuperHard,
	"super-hard-40": SuperDuperDuperHard,
	"super-hard-30": SuperDuperDuperDuperHard,
}

// LevelName is a level's current name, for one given by an earlier name.
func LevelName(level string) string {
	if current, ok := formerNames[level]; ok {
		return current
	}
	return level
}

// savedDifficulty is how a level is saved. Medium is saved as empty, like
// every save made before difficulty existed.
func savedDifficulty(level string) (string, bool) {
	switch LevelName(level) {
	case "", Medium:
		return "", true
	case Easy, Hard, SuperHard, SuperDuperHard, SuperDuperDuperHard, SuperDuperDuperDuperHard:
		return LevelName(level), true
	}
	return "", false
}

func (b *Bakery) difficulty() string {
	if b == nil || b.Difficulty == "" {
		return Medium
	}
	return LevelName(b.Difficulty)
}

// NoTakeBacks reports whether a level keeps one save and no way back.
func NoTakeBacks(level string) bool { return LevelName(level) == Hard || ResponseSeconds(level) > 0 }

// ResponseSeconds is how long the player has to answer each prompt in real
// time on super hard and above, or 0 for no limit. The limit belongs to the
// terminal: it is wall-clock time, not town time.
func ResponseSeconds(level string) int {
	switch LevelName(level) {
	case SuperHard:
		return 60
	case SuperDuperHard:
		return 50
	case SuperDuperDuperHard:
		return 40
	case SuperDuperDuperDuperHard:
		return 30
	}
	return 0
}
