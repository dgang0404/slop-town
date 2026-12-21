// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"
	"sync"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// On easy, each command in the menu and the actions list carries a short note
// saying what it does (owner request, 30 November 2026), such as
// “look // get a description of what you see”. Harder levels show the bare command.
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

// noted adds the note to a command on easy.
func noted(command, difficulty, workBench string) string {
	if difficulty != simulation.Easy {
		return command
	}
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
// and its end around any name.
func notes(command, hint string) bool {
	if head, tail, ok := strings.Cut(hint, " * "); ok {
		rest, found := strings.CutPrefix(command, head+" ")
		return found && strings.Contains(rest, " "+tail) && !strings.HasPrefix(rest, tail)
	}
	return command == hint || strings.HasPrefix(command, hint+" ") || strings.HasPrefix(command, hint+":")
}
