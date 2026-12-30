// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// A job's explanation names its work, the ways a shift can be played, and the
// skills it trains, in the menu's own words.
func TestAJobExplainsItsWork(t *testing.T) {
	for _, tc := range []struct {
		work      simulation.JobWork
		want, not []string
	}{
		{simulation.JobWork{Doing: "shelving", Thing: "the books", Kind: "keeping", Sorts: true, Practice: []string{"intellect", "perception"}},
			[]string{"The work: shelving the books.", "“work choices”", "check it again or press on", "“work sort” for a sorting game", "“Learning” and “Noticing things”"}, nil},
		{simulation.JobWork{Doing: "kneading", Thing: "the dough", Kind: "making", Moment: "The dough's sticky.", Practice: []string{"coordination"}},
			[]string{"like “The dough's sticky.” Each time", "“Deft hands”"}, []string{"work sort"}},
		{simulation.JobWork{Doing: "serving", Thing: "a customer", Kind: "serving", Serving: true},
			[]string{"This work is talk", "one optional game"}, []string{"work choices", "work sort"}},
	} {
		got := jobExplanation(tc.work)
		for _, w := range tc.want {
			if !strings.Contains(got, w) {
				t.Errorf("%q lacks %q", got, w)
			}
		}
		for _, w := range tc.not {
			if strings.Contains(got, w) {
				t.Errorf("%q has %q", got, w)
			}
		}
	}
}

// In play, "job" explains the player's own job as the new-game screen did,
// and without one says they're looking (owner, 24 December 2026: "add a
// command to show the job's mini game in game").
func TestMyJobExplainedInPlay(t *testing.T) {
	count := func(answer, then string) int {
		out := playSave(t, filepath.Join(t.TempDir(), "job.sqlite"), answer+"\n"+then+"quit\n", "-seed", "42", "-town", "village", "-difficulty", "easy")
		return strings.Count(out, "The work: ")
	}
	if count("job 1", "job\n") != count("job 1", "")+1 {
		t.Fatal("no explanation of the job in play")
	}
	if count("job none", "job\n") != count("job none", "") {
		t.Fatal("explained a job they haven't got")
	}
}
