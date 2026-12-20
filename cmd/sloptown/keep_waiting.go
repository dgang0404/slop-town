// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Keeping on waiting (docs/plans/food-and-sleep.md, step 11). When a long
// wait stops early, because someone passing close was noticed or anything
// else, the player can choose to go on with it: `keep waiting` takes up the
// same wait until a time of day, or the minutes that were left, even after a
// word with whoever stopped it. Any other wait replaces it.
type waitLeft struct {
	args simulation.ActionArgs
	ok   bool
}

// keepWaiting reports whether a line asks to go on with the last wait.
func keepWaiting(line string) bool {
	switch line {
	case "keep waiting", "go on waiting", "carry on waiting", "wait on":
		return true
	}
	return false
}

// remember keeps what's left of a wait that stopped early, and forgets a
// wait that ran its course.
func (w *waitLeft) remember(cmd townCommand, r simulation.Result) {
	if w == nil || cmd.Action != simulation.ActionWait || r.Status != "accepted" {
		return
	}
	stopped := strings.Contains(r.Message, "You stop waiting.")
	left := cmd.Args
	if left.Minutes > 0 {
		left.Minutes-- // This minute was spent.
	}
	w.args, w.ok = left, stopped && (left.Until != "" || left.Minutes > 0)
}

// resume is the wait to go on with, as the player would type it.
func (w *waitLeft) resume() (string, bool) {
	if w == nil || !w.ok {
		return "", false
	}
	w.ok = false
	if strings.Contains(w.args.Until, ":") {
		return "wait until " + twelveHourTime(w.args.Until), true // Never in doubt, on either clock (clock.go).
	}
	if w.args.Until != "" {
		return "wait until " + strings.TrimPrefix(w.args.Until, "around "), true // “around noon” is typed “noon”.
	}
	return "wait " + strconv.Itoa(w.args.Minutes), true
}
