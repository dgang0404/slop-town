// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"
	"sync"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// Each command in the menu and the actions list carries a short note saying
// what it does (owner request, 30 November 2026), such as “look // get a
// description of what you see”: on easy at first, and on every level since
// 26 December 2026 (owner: "the comments on for every difficulty no matter
// what").
const noteMark = " // "

var (
	commandNotesOnce sync.Once
	commandNotesMap  map[string]string
)

func loadCommandNotes() map[string]string {
	commandNotesOnce.Do(func() {
		hints, err := lexicon.CommandHints()
		if err != nil {
			panic(err)
		}
		commandNotesMap = hints
	})
	return commandNotesMap
}

// noted adds the note to a command.
func noted(command, workBench string) string {
	if workBench == "" {
		workBench = "prep bench"
	}
	replacer := strings.NewReplacer("{bench}", workBench)
	best := ""
	for start := range loadCommandNotes() {
		if notes(command, start) && len(start) > len(best) {
			best = start
		}
	}
	if best == "" {
		return command
	}
	return command + noteMark + replacer.Replace(loadCommandNotes()[best])
}

// notes reports whether a hint is for this command: its start, or, for a
// hint with a * for a name in the middle ("ask the * for a hand"), its start
// and its end around any name. A * at the end stands for whatever comes after.
func notes(command, hint string) bool {
	hint, more := strings.CutSuffix(hint, " *") // Something has to follow.
	for _, name := range []string{" * ", " *'s "} {
		if head, tail, ok := strings.Cut(hint, name); ok {
			rest, found := strings.CutPrefix(command, head+" ")
			tail = name[len(" *"):] + tail
			if more {
				tail += " "
			}
			return found && strings.Index(rest, tail) > 0
		}
	}
	if more {
		return strings.HasPrefix(command, hint+" ")
	}
	return command == hint || strings.HasPrefix(command, hint+" ") || strings.HasPrefix(command, hint+":")
}
