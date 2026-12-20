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
	task string // The command a need broke into, until something else is begun.
	game bool   // It was a game or a moment's hobby, where the next move is the player's.
}

// carryOn answers "Stop for a bite to eat or carry on?": the command that
// was under way, or a line to say when there's nothing to repeat.
func (w *waitLeft) carryOn() (command, say string) {
	if w != nil && w.ok {
		command, _ = w.resume()
		return command, ""
	}
	if w == nil || w.task == "" {
		return "", "You aren't in the middle of anything."
	}
	command = w.task
	w.task = ""
	if w.game {
		return "", "You carry on. Choose what to do next."
	}
	return command, ""
}

// rememberTask keeps the command a need broke into. Seeing to the need
// leaves it there to go back to.
func (w *waitLeft) rememberTask(cmd townCommand, r simulation.Result) {
	if w == nil || r.Status != "accepted" {
		return
	}
	if strings.Contains(r.Message, "carry on?") {
		w.task = actionCommand(simulation.ActionOption{Action: cmd.Action, Args: cmd.Args})
		w.game = simulation.MoveByMove(cmd.Action)
		return
	}
	switch cmd.Action {
	case simulation.ActionEat, simulation.ActionToilet, simulation.ActionRest, simulation.ActionWash, simulation.ActionTake, simulation.ActionMove:
	default:
		w.task = ""
	}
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
