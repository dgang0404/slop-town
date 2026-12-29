// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"
	"time"
)

// On hard and above a turn has one free action, such as look, journal or
// help, and it doesn't restart the countdown (docs/plans/difficulty.md, “The
// owner's answers”). On easy and medium they're unlimited. Opening a menu or
// listing what can be done isn't one, since the menu is how the game is played
// with two keys; nor are settings, saving and leaving.

// turnLeft is what remains of the player's turn at the prompt.
type turnLeft struct {
	usedFree bool
	renewed  bool      // A question has been opened, which gave its own countdown.
	deadline time.Time // When time runs out, on the levels with a countdown.
}

// left is the time still allowed, starting the countdown if it isn't running.
func (t *turnLeft) left(limit time.Duration) time.Duration {
	if limit <= 0 {
		return 0
	}
	if t.deadline.IsZero() {
		t.deadline = time.Now().Add(limit)
	}
	return max(time.Nanosecond, time.Until(t.deadline))
}

// asked gives the first question of a turn, such as what to say, a countdown of
// its own. Opening another doesn't, so cancelling can't buy more time.
func (t *turnLeft) asked() {
	if !t.renewed {
		t.renewed, t.deadline = true, time.Time{}
	}
}

func freeAction(line string) bool {
	switch line {
	case "look", "l", "time", "calendar", "help", "?", "hobbies", "tasks", "quests", "money", "count money", "places", "shift", "time off", "days off", "my time off", "mentor", "accounts",
		leadsCommand, "town map", "map", "the map", "see the map", "see the town map", "show the map", mapInWords, "map of the town", "key", "map key", "legend":
		return true
	}
	if aboutMe(line) {
		return true
	}
	if command, _ := sightingQuery(line); command != "" {
		return true
	}
	return strings.HasPrefix(line, "how to play") || strings.HasPrefix(line, "help ")
}
