// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Building by hand: a go played as a short game (docs/plans/mods.md, "A
// building and construction pack"; the owner, 24 December 2026). It's the jobs'
// own game of keeping something level (job_games.go), worded for the stage: a
// footing, a course, a beam, a door. How it ends stands in for the die, so
// tools, skill and weather count as they do for a roll, and a perfect game is
// never better than the best one. "build auto" leaves the rest to the
// character. Townsfolk never open one.
const (
	siteGame     = "game"
	siteGameTask = "site" // The game's name in the builder's choice.
)

var siteGameMoves = []string{"up", "down", "hold", "undo"}

var siteGameIDs = []string{"build-game-auto", "build-game-ground", "build-game-walls", "build-game-roof", "build-game-fittings"}

// playingOnSite reports whether somebody's in the middle of a go's game here.
func playingOnSite(e SpatialEntity) bool {
	return e.Choice.Game != nil && e.Choice.Task == siteGameTask && e.Choice.Cell == e.Placement.Cell
}

func siteGameOptions(e SpatialEntity) []string {
	out := []string{"up", "down", "hold"}
	if e.Choice.Game.Prev != nil {
		out = append(out, "undo")
	}
	return append(out, siteAuto)
}

// siteGameTurn begins a go's game or makes a move in it. It gives the die once
// it's over, and until then what to say.
func (b *Town) siteGameTurn(id string, actor *SpatialEntity, stage siteStage, move string) (die int, said string, playing bool) {
	what := b.phrase("build-game-fittings", "the door")
	switch stage.id {
	case "ground":
		what = b.phrase("build-game-ground", "the footing")
	case "walls":
		what = b.phrase("build-game-walls", "the course")
	case "roof":
		what = b.phrase("build-game-roof", "the beam")
	}
	kept := actor.Attendance // It isn't one of a shift's games (shift_list.go).
	duty, words := catalog.Duty{Action: siteGameTask, Kind: "tending"}, catalog.TaskWords{Verb: "level", Thing: what}
	begun := playingOnSite(*actor)
	die, prompt, told, _ := b.jobGameTurn(id, actor, duty, words, move)
	actor.Attendance = kept
	if prompt == "" {
		return die, told, false
	}
	if !begun && actor.Choice.Game != nil {
		vars := b.jobGameVars(id, actor.Choice, words)
		prompt = b.lineAt("job-game-start-tending", jobGameStarts["tending"], vars, wordMoment{person: id, key: "start", tick: b.now}) + " " + b.jobGameAsk(id, actor.Choice, words) + " " +
			b.phrase("build-game-auto", "Type “build up”, “build down” or “build hold”, or “build auto” to leave it to your hands.")
	}
	return 0, strings.TrimSpace(told + " " + prompt), true
}

func siteGameMove(what string) bool { return what == siteGame || slices.Contains(siteGameMoves, what) }
