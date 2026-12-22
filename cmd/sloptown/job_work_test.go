// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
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
			[]string{"The work: shelving the books.", "“work choices”", "check it again or press on", "“work sort” for a sorting game", "“Learning” and “Eyes and ears”"}, nil},
		{simulation.JobWork{Doing: "kneading", Thing: "the dough", Kind: "making", Moment: "The dough's sticky.", Practice: []string{"coordination"}},
			[]string{"like “The dough's sticky.” Each time", "“Deft hands”"}, []string{"work sort"}},
		{simulation.JobWork{Doing: "serving", Thing: "a customer", Kind: "serving", Serving: true},
			[]string{"This work is talk", "no game"}, []string{"work choices", "work sort"}},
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
