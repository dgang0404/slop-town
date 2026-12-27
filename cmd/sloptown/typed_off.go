// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Typing your own words to people, as a free line or a letter, is for playing
// with other people (owner, 27 December 2026: "no free text in single
// player"). The townsfolk can't read, so in single player it's not offered,
// and not taken when it's typed anyway. Playing with others turns it on.
var typedWords = false

var errTypedWords = errors.New("Typing your own words is for playing with other people. Here, type talk to NAME and choose what to say.")

// ownTyped reports whether an action carries words the player wrote: a letter
// may still go in the words the town offers.
func ownTyped(action simulation.ActionKind, args simulation.ActionArgs) bool {
	return args.Speech.Intent == simulation.FreeIntent || action == simulation.ActionPost && args.Body != simulation.LetterWords
}
