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
		fmt.Fprintf(stdout, "%s: %s, %s\n", p.ID, p.Name, home)
	}
	return 0
}
