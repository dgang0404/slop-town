// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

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

// kindaPrefix in front of hard or a harder level keeps the quick commands
// (owner decision, 30 November 2026). From hard up, the plain levels make the
// player type every command in full: no one-letter directions, no l for look,
// no arrow-key menu. A kinda level plays exactly like its plain level
// otherwise, and its notes beside commands stay easy's alone.
const kindaPrefix = "kinda-"

// LevelName is a level's current name, for one given by an earlier name. A
// kinda level's rules are its plain level's, so it names that level.
func LevelName(level string) string {
	level = strings.TrimPrefix(level, kindaPrefix)
	if current, ok := formerNames[level]; ok {
		return current
	}
	return level
}

// Kinda reports whether a level was chosen with the kinda prefix.
func Kinda(level string) bool { return strings.HasPrefix(level, kindaPrefix) }

// QuickCommands reports whether a level keeps the action menu beside the
// map: on easy and medium, and on a kinda level. From hard up the terminal
// alone is the menu (owner, 26 December 2026). Once it also decided the
// one-letter directions, which now work on every level. The arrow-key menu
// is at every level, for screen readers (13 December 2026).
func QuickCommands(level string) bool {
	switch LevelName(level) {
	case "", Easy, Medium:
		return true
	}
	return Kinda(level)
}

// savedDifficulty is how a level is saved. Medium is saved as empty, like
// every save made before difficulty existed. Kinda goes only on hard and up.
func savedDifficulty(level string) (string, bool) {
	if Kinda(level) {
		base, ok := savedDifficulty(strings.TrimPrefix(level, kindaPrefix))
		if !ok || Kinda(base) || QuickCommands(base) {
			return "", false
		}
		return kindaPrefix + base, true
	}
	switch LevelName(level) {
	case "", Medium:
		return "", true
	case Easy, Hard, SuperHard, SuperDuperHard, SuperDuperDuperHard, SuperDuperDuperDuperHard:
		return LevelName(level), true
	}
	return "", false
}

func (b *Town) difficulty() string {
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
