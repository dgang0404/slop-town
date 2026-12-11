// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// A wait that stops early can be taken up again, as it was asked for: until
// the same time of day, or for the minutes left. One that ran its course can't.
func TestKeepWaiting(t *testing.T) {
	w := &waitLeft{}
	if _, ok := w.resume(); ok || !keepWaiting("keep waiting") || keepWaiting("keep") {
		t.Fatal("nothing to keep waiting for, or the words")
	}
	wait := func(args simulation.ActionArgs, message string) {
		w.remember(townCommand{Proposal: simulation.Proposal{Action: simulation.ActionWait, Args: args}},
			simulation.Result{Status: "accepted", Message: message})
	}
	wait(simulation.ActionArgs{Until: "around noon"}, "You wait.\nYou stop waiting. Lina Rossi passes close by.")
	if line, ok := w.resume(); !ok || line != "wait until noon" {
		t.Fatal(line, ok)
	}
	if _, ok := w.resume(); ok {
		t.Fatal("kept waiting twice")
	}
	wait(simulation.ActionArgs{Minutes: 40}, "You stop waiting.")
	if line, ok := w.resume(); !ok || line != "wait 39" {
		t.Fatal(line, ok)
	}
	wait(simulation.ActionArgs{Until: "evening"}, "It is evening now.")
	if _, ok := w.resume(); ok {
		t.Fatal("kept a wait that ran its course")
	}
}
