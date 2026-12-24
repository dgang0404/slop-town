// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "github.com/dgang0404/slop-town/internal/simulation/catalog"

// What a job on offer involves, for the new-game screen (owner, 22 December
// 2026: “whatever job is selected there should be a little explanation of the
// mini game associated with the job”). Read from the job's own task, the same
// one its shifts use (work_choices.go, week.go's WorkWays).

// JobWork is a job's work and the ways a shift of it can be played by hand.
type JobWork struct {
	Doing, Thing string   // Its work in words: “kneading”, “the dough”.
	Kind         string   // One of the six kinds of work: making, carrying, serving, keeping, tending, watching.
	Serving      bool     // Serving is talk with customers, with no game.
	Sorts        bool     // “work sort” plays it as two trays.
	Moment       string   // Something that can come up under “work choices”; "" when it's check or press.
	Practice     []string // The stats it trains.
}

// StartingJobWork is the work of job n of StartingJobs, from 1.
func (b *Town) StartingJobWork(n int) (JobWork, bool) {
	if n < 1 || n > len(b.Postings) {
		return JobWork{}, false
	}
	j := b.Postings[n-1]
	return b.jobWork(j.Floor, j.Duty), true
}

// MyJobWork is the work of the observer's own job, today's if they have
// one, so a player can read in play how its shifts are played (owner, 24
// December 2026: "add a command to show the job's mini game in game").
func (b Town) MyJobWork(scene Scene) (JobWork, bool) {
	b.now = scene.tick
	id := scene.ObserverID
	if j := b.contractOn(id, townDay(b.now)); j != nil {
		return b.jobWork(j.Floor, j.Duty), true
	}
	if j := b.Entities[id].Contract; j != nil {
		return b.jobWork(j.Floor, j.Duty), true
	}
	if id == b.playerID() && b.PlayerWork != nil {
		return b.jobWork(b.InteriorID, *b.PlayerWork), true
	}
	return JobWork{}, false
}

// jobWork is the work of a duty at a place, in the place's own words.
func (b *Town) jobWork(floor string, d catalog.Duty) JobWork {
	words := b.Tasks[d.Action]
	if z := b.businessOn(floor); z != nil {
		for _, t := range b.PlaceWork[z.Kind] {
			if t.Duty.Action == d.Action {
				words = t.Words
				break
			}
		}
	}
	w := JobWork{Doing: words.Doing, Thing: words.Thing, Kind: d.Kind, Practice: d.Practice}
	if w.Kind == "serving" {
		w.Serving = true
		return w
	}
	w.Sorts = sorts(d, words)
	if len(words.Moments) > 0 {
		w.Moment = words.Moments[0].Said
	}
	return w
}
