// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

// The in-game control also works for an in-memory visit. Reserve a new name
// on every export so two sessions can write in the same directory.
func exportJournal(entries []simulation.JournalEntry, illustrated bool, town *simulation.Town) (string, error) {
	ext := ".txt"
	if illustrated {
		ext = ".html"
	}
	for copyNumber := 1; ; copyNumber++ {
		name := "slop-town-journal" + ext
		if copyNumber > 1 {
			name = fmt.Sprintf("slop-town-journal-%d%s", copyNumber, ext)
		}
		file, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		writeErr := writeJournalEdition(file, entries, illustrated, town)
		if err := errors.Join(writeErr, file.Close()); err != nil {
			return "", errors.Join(err, os.Remove(name))
		}
		return name, nil
	}
}

func writeJournalEdition(out io.Writer, entries []simulation.JournalEntry, illustrated bool, town *simulation.Town) error {
	if illustrated {
		return writeIllustratedJournal(out, entries, town)
	}
	return writeJournal(out, entries, town)
}

// Print only the player's journal, so a saved visit can be exported from a shell.
func runJournal(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sloptown journal", flag.ContinueOnError)
	flags.SetOutput(stderr)
	path := flags.String("db", "", "existing workplace save")
	timeline := flags.String("timeline", "main", "saved workplace timeline")
	illustrated := flags.Bool("illustrated", false, "write a self-contained illustrated HTML journal")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || *path == "" || *timeline == "" {
		flags.Usage()
		return 2
	}
	scope := simulation.Scope{WorldID: "town", TimelineID: *timeline}
	entries, err := storage.TownJournal(*path, scope, "town/player")
	var town *simulation.Town
	if err == nil {
		town, err = storage.ReadTown(*path, scope)
	}
	if err == nil {
		err = writeJournalEdition(stdout, entries, *illustrated, town)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
