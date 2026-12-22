// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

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
	words := b.Tasks[j.Duty.Action]
	if z := b.businessOn(j.Floor); z != nil {
		for _, t := range b.PlaceWork[z.Kind] {
			if t.Duty.Action == j.Duty.Action {
				words = t.Words
				break
			}
		}
	}
	w := JobWork{Doing: words.Doing, Thing: words.Thing, Kind: j.Duty.Kind, Practice: j.Duty.Practice}
	if w.Kind == "serving" {
		w.Serving = true
		return w, true
	}
	w.Sorts = sorts(j.Duty, words)
	if len(words.Moments) > 0 {
		w.Moment = words.Moments[0].Said
	}
	return w, true
}
