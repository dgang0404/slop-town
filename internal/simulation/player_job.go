// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// The player's job (full-town-cleanup.md, step 3, part 4, piece 6): the seed
// picks it among the workplace's roles, its posts and its hands alike, so
// the player may be the smithy's apprentice or the bank's teller, and their
// work is that role's task. They work beside whoever holds the same role.

// pickPlayerJob draws the player's role and its task from the workplace's.
func (b *Town) pickPlayerJob(work catalog.Workplace) {
	type job struct {
		role string
		duty catalog.Duty
	}
	var jobs []job
	for _, post := range work.Staff {
		if !slices.ContainsFunc(jobs, func(j job) bool { return j.role == post.Role }) {
			jobs = append(jobs, job{post.Role, work.Jobs[post.Role].Prep})
		}
	}
	for _, hand := range work.Hands {
		if hand.Duty != nil && !slices.ContainsFunc(jobs, func(j job) bool { return j.role == hand.Job }) {
			jobs = append(jobs, job{hand.Job, *hand.Duty})
		}
	}
	if len(jobs) == 0 {
		return
	}
	j := jobs[seededSample(b.Seed, "player/job", 0)%uint64(len(jobs))]
	b.PlayerJob, b.PlayerWork = j.role, &j.duty
}

// validPlayerJob checks the player's job: a role with a task the workplace
// has words for, or none at all.
func (b *Town) validPlayerJob() error {
	if b.PlayerJob == "" && b.PlayerWork == nil {
		return nil
	}
	if b.PlayerJob == "" || b.PlayerWork == nil {
		return fmt.Errorf("invalid player job %q", b.PlayerJob)
	}
	if _, ok := b.Tasks[b.PlayerWork.Action]; !ok {
		return fmt.Errorf("no words for the player's task %q", b.PlayerWork.Action)
	}
	return validateDuty(*b.PlayerWork)
}

// ownTask is the player's own task, if this is the player and they have one.
func (b *Town) ownTask(id string) string {
	if id != b.playerID() || b.PlayerWork == nil {
		return ""
	}
	return b.PlayerWork.Action
}
