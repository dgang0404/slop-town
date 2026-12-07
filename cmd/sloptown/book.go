// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The book of a life (docs/plans/narration-engine.md, step 7): the player's
// whole story, each day in a few lines, in chapters by the stages of the
// play it resembles. `book` reads it, `export book` saves a copy, and the
// developer tool `sloptown book -db PATH` prints a saved game's.

// writeBook writes a book as plain text.
func writeBook(dst io.Writer, book simulation.Book, town *simulation.Town) error {
	out := bufio.NewWriter(dst)
	fmt.Fprintln(out, "The Book of a Life")
	lead := book.Lead
	if lead == "" {
		lead = "A stranger's days"
	}
	subtitle := lead + " in " + book.Town
	if book.Play != "" {
		subtitle += ", after " + book.Play
	}
	fmt.Fprintln(out, subtitle+".")
	if len(book.Chapters) == 0 || !bookHasDays(book) {
		fmt.Fprintln(out, "\nNothing has happened yet.")
		return out.Flush()
	}
	for i, ch := range book.Chapters {
		title := ch.Title
		if title == "" {
			title = "The story begins"
		}
		fmt.Fprintf(out, "\nChapter %d — %s\n", i+1, title)
		if ch.Line != "" {
			fmt.Fprintln(out, ch.Line)
		}
		for _, day := range ch.Days {
			heading := formatTownDate(day.Date)
			if day.SoFar {
				heading += ", so far"
			}
			fmt.Fprintf(out, "\n%s\n%s\n", heading, recapLines(day.Recap, town))
		}
	}
	return out.Flush()
}

func bookHasDays(book simulation.Book) bool {
	for _, ch := range book.Chapters {
		if len(ch.Days) > 0 {
			return true
		}
	}
	return false
}

// recapLines words a day's lines in its voice, without a frame.
func recapLines(recap simulation.DayRecap, town *simulation.Town) string {
	var said []string
	for _, l := range metTogether(recap.Lines) {
		if s := recapSentence(recap.Voice, l, town); s != "" {
			said = append(said, s)
		}
	}
	return strings.Join(said, " ")
}

// exportBook saves a copy of the book beside the game, without overwriting one.
func exportBook(book simulation.Book) (string, error) {
	for copyNumber := 1; ; copyNumber++ {
		name := "slop-town-book.txt"
		if copyNumber > 1 {
			name = fmt.Sprintf("slop-town-book-%d.txt", copyNumber)
		}
		file, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if err := errors.Join(writeBook(file, book, nil), file.Close()); err != nil {
			return "", errors.Join(err, os.Remove(name))
		}
		return name, nil
	}
}
