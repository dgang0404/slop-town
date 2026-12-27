// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"io"
)

// Leaving the game (owner, 26 December 2026: "when u quit it needs to say
// somthing about how your save is saved"). Every turn is saved as it's
// played, so there's nothing to do on the way out but say so.

const (
	savedFarewell   = "Your game is saved, right up to now. Start Slop Town again whenever you like, and carry on from here."
	unsavedFarewell = "You’ve left the town. It was started without a save file, so it isn’t kept."
)

// quits reports whether a line leaves the game. A bare “quit” leaves only
// the job arcade while that's open; the page's button always means the game.
func quits(line string, inArcade bool) bool {
	switch line {
	case "quit game", "quit the game", "exit game", "exit the game", "leave the game", "save and quit":
		return true
	case "quit", "exit":
		return !inArcade
	}
	return false
}

// kept reports whether this game has a save file.
func (s townSession) kept() bool { return s.savePath != "" }

func (s townSession) farewell(out io.Writer) {
	if s.kept() {
		fmt.Fprintln(out, savedFarewell)
	} else {
		fmt.Fprintln(out, unsavedFarewell)
	}
}
