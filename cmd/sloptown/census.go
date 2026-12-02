// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

// runCensus is a developer tool: it lists everyone who lives in a saved town,
// with the IDs that profile and notebook take.
func runCensus(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sloptown census", flag.ContinueOnError)
	flags.SetOutput(stderr)
	path := flags.String("db", "", "existing SQLite save")
	world := flags.String("world", "bakery", "saved world")
	timeline := flags.String("timeline", "main", "saved timeline")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	scope := simulation.Scope{WorldID: *world, TimelineID: *timeline}
	if flags.NArg() != 0 || *path == "" || !scope.Valid() {
		flags.Usage()
		return 2
	}
	size, population, people, err := storage.BakeryCensus(*path, scope)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if size == "" {
		fmt.Fprintf(stdout, "Census of %s (timeline %s): the bakery, with %d residents\n", *world, *timeline, len(people))
	} else {
		fmt.Fprintf(stdout, "Census of %s (timeline %s): %s, with %d residents\n", *world, *timeline, townName(size), population)
	}
	for _, p := range people {
		home := "spends the day at the bakery"
		if p.Home != "" {
			home = "lives in " + p.Home
		}
		if p.Career != "" {
			home += ", works as " + listWords([]string{p.Career})
		}
		if p.Ties != "" {
			home += "; " + p.Ties
		}
		if p.Dead {
			home += "; has died"
		}
		fmt.Fprintf(stdout, "%s: %s, %s\n", p.ID, p.Name, home)
	}
	return 0
}

// runChronicle is a developer tool: it tells a saved town's days from its
// events, as the narrator would (docs/plans/procedural-towns.md, step 8).
// It sees the whole town, so it isn't for players.
func runChronicle(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sloptown chronicle", flag.ContinueOnError)
	flags.SetOutput(stderr)
	path := flags.String("db", "", "existing SQLite save")
	world := flags.String("world", "bakery", "saved world")
	timeline := flags.String("timeline", "main", "saved timeline")
	sources := flags.Bool("sources", false, "end each line with the event it stands for")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	scope := simulation.Scope{WorldID: *world, TimelineID: *timeline}
	if flags.NArg() != 0 || *path == "" || !scope.Valid() {
		flags.Usage()
		return 2
	}
	days, err := storage.BakeryChronicle(*path, scope)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if len(days) == 0 {
		fmt.Fprintln(stdout, "Nothing has happened in town yet.")
	}
	for i, day := range days {
		if i > 0 {
			fmt.Fprintln(stdout)
		}
		if day.Heading != "" {
			fmt.Fprintln(stdout, day.Heading) // The town's past, before the story (history.go).
			for _, line := range day.Lines {
				fmt.Fprintln(stdout, line.Text)
			}
			continue
		}
		fmt.Fprintln(stdout, formatBakeryDate(day.Date))
		if day.Epigraph != "" {
			fmt.Fprintln(stdout, day.Epigraph)
		}
		for _, line := range day.Lines {
			if *sources {
				fmt.Fprintf(stdout, "%s  %s [event %d]\n", line.Time, line.Text, line.Sequence)
			} else {
				fmt.Fprintf(stdout, "%s  %s\n", line.Time, line.Text)
			}
		}
	}
	return 0
}

// runBeats lists the moments of one character's story, from what they knew:
// a developer tool for the narration engine (docs/plans/narration-engine.md).
func runBeats(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sloptown beats", flag.ContinueOnError)
	flags.SetOutput(stderr)
	path := flags.String("db", "", "existing SQLite save")
	world := flags.String("world", "bakery", "saved world")
	timeline := flags.String("timeline", "main", "saved timeline")
	actor := flags.String("actor", "bakery/player", "whose story")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	scope := simulation.Scope{WorldID: *world, TimelineID: *timeline}
	if flags.NArg() != 0 || *path == "" || !scope.Valid() {
		flags.Usage()
		return 2
	}
	lines, err := storage.BakeryBeats(*path, scope, *actor)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if len(lines) == 0 {
		fmt.Fprintln(stdout, "Nothing in this story yet.")
	}
	for _, line := range lines {
		fmt.Fprintln(stdout, line)
	}
	return 0
}

// runBook prints a saved character's story as a book: the printout of a
// played game (narration engine, step 7).
func runBook(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sloptown book", flag.ContinueOnError)
	flags.SetOutput(stderr)
	path := flags.String("db", "", "existing SQLite save")
	world := flags.String("world", "bakery", "saved world")
	timeline := flags.String("timeline", "main", "saved timeline")
	actor := flags.String("actor", "bakery/player", "whose story")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	scope := simulation.Scope{WorldID: *world, TimelineID: *timeline}
	if flags.NArg() != 0 || *path == "" || !scope.Valid() {
		flags.Usage()
		return 2
	}
	book, err := storage.BakeryBook(*path, scope, *actor)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if err := writeBook(stdout, book); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
