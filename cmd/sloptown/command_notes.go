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
		if (command == start || strings.HasPrefix(command, start+" ") || strings.HasPrefix(command, start+":")) && len(start) > len(best) {
			best = start
		}
	}
	if best == "" {
		return command
	}
	return command + noteMark + replacer.Replace(loadCommandNotes()[best])
}
