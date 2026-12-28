// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// A job on the new-game screen says what its work is and how a shift of it
// can be played (owner, 22 December 2026: “whatever job is selected there
// should be a little explanation of the mini game associated with the job”).
// The ways are the ones the work menu offers (main_menu.go's workNotes).

// statWords are the stats as the new-game menu names them (you_menu.go).
var statWords = map[string]string{"strength": "Strength", "walking": "Walking", "intellect": "Learning", "charm": "Charm",
	"coordination": "Deft hands", "perception": "Noticing things", "endurance": "Time with people"}

// jobExplanation is a job's work and how a shift of it plays, in a few lines.
func jobExplanation(w simulation.JobWork) string {
	var says []string
	if what := strings.TrimSpace(w.Doing + " " + w.Thing); what != "" {
		says = append(says, "The work: "+what+".")
	}
	switch {
	case w.Serving:
		says = append(says, "This work is talk: the people who come to you are townsfolk, each on their own day, and you look after them by talking with them. There's no game to it.")
	default:
		says = append(says, "On shift, type “work” and your character gets on with it.")
		if w.Moment != "" {
			says = append(says, "To play it yourself, type “work choices”: things come up, like “"+w.Moment+"” Each time, you pick one of two ways to deal with it.")
		} else {
			says = append(says, "To play it yourself, type “work choices”: when something looks off, you choose to check it again or press on.")
		}
		if w.Sorts {
			says = append(says, "Or type “work sort” for a sorting game: each ticket goes in the left tray or the right one by its number.")
		}
		if game := jobGameHelp[w.Kind]; game != "" {
			says = append(says, "Or type “work game” for its mini-game in the game window: "+game+" Each move is a minute of town time.")
		}
	}
	var trains []string
	for _, s := range w.Practice {
		if word := statWords[s]; word != "" {
			trains = append(trains, "“"+word+"”")
		}
	}
	if len(trains) > 0 {
		says = append(says, "It trains your "+joinAnd(trains)+".")
	}
	return strings.Join(says, " ")
}

// myJobExplanation is the player's own job explained in play, as on the
// new-game screen (owner, 24 December 2026: "add a command to show the job's
// mini game in game").
func myJobExplanation(town *simulation.Town, scene simulation.Scene) string {
	w, ok := town.MyJobWork(scene)
	if !ok {
		return town.MyShift(scene) // Looking for work, in the town's own words.
	}
	return jobExplanation(w)
}

// jobExplanations are the explanations of a town's jobs on offer, in order.
func jobExplanations(town *simulation.Town, jobs []string) []string {
	notes := make([]string, len(jobs))
	for i := range jobs {
		if w, ok := town.StartingJobWork(i + 1); ok {
			notes[i] = jobExplanation(w)
		}
	}
	return notes
}

// joinAnd is “a”, “a and b”, or “a, b and c”.
func joinAnd(items []string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

// jobGameHelp says what each kind of work's mini-game is (job_games.go).
var jobGameHelp = map[string]string{
	"keeping":  "put each numbered thing in the right pigeonhole.",
	"carrying": "pick the order of the stops, and the shortest way round does best.",
	"making":   "add a bit at a time up to the line, and stop before you go past it.",
	"tending":  "it drifts on its own; nudge it up, down or hold, to keep it where it should be.",
	"watching": "something stirs, and you work out where to look from what you hear and see.",
}
