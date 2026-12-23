// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/simulation/catalog"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// runJobs is a developer tool (owner, 20 December 2026): every job there is,
// what its task says when it goes well and badly, and its little game played
// through, so they can be read in one go and not by taking each job in turn.
// It makes a small town to say the lines in, and saves nothing.
func runJobs(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sloptown jobs", flag.ContinueOnError)
	flags.SetOutput(stderr)
	place := flags.String("place", "", "only this kind of place, such as fishmonger")
	games := flags.Bool("games", false, "play the little game of every job listed, not only one of each game")
	seed := flags.Int64("seed", 42, "town seed, which picks the words")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		flags.Usage()
		return 2
	}
	rows, err := lexicon.StreetBusinesses()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	front, err := lexicon.FrontWork()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	c, err := measureSetup(simulation.MinPopulation).NewCoordinator(simulation.Scope{WorldID: "town", TimelineID: "main"}, *seed)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	b := c.Town()
	shown := 0
	first := map[string]catalog.PlaceTask{}
	for _, row := range rows {
		if len(row.Work) == 0 || *place != "" && *place != row.ID {
			continue
		}
		fmt.Fprintf(stdout, "\n%s\n", strings.ToUpper(row.Name))
		for _, task := range row.Work {
			shown++
			roles := slices.Clone(task.Roles)
			for i, role := range roles {
				if role == "" {
					roles[i] = row.Job
				}
			}
			for _, role := range front[row.ID][task.Duty.Action] { // Done by the door, as a second duty.
				if role == "" {
					role = row.Job
				}
				roles = append(roles, role+" (by the door)")
			}
			if len(roles) == 0 {
				roles = []string{"nobody yet"} // Work with no one to do it: a gap worth seeing.
			}
			game := simulation.JobGame(task.Duty, task.Words)
			if _, ok := first[game]; !ok {
				first[game] = task
			}
			fmt.Fprintf(stdout, "  %s: %s %s (%s). Game: %s.\n    Well:  %s\n    Badly: %s\n", strings.Join(roles, ", "), task.Words.Verb, task.Words.Thing, task.Duty.Kind, jobGames[game], task.Words.Good, task.Words.Rough)
			if *games {
				playSample(stdout, b, task, game)
			}
		}
	}
	if shown == 0 {
		fmt.Fprintf(stderr, "There's no work at %q.\n", *place)
		return 1
	}
	if !*games {
		for _, game := range []string{"sort", "choices", "talk"} {
			if task, ok := first[game]; ok {
				fmt.Fprintf(stdout, "\n%s, for example:\n", strings.ToUpper(jobGames[game]))
				playSample(stdout, b, task, game)
			}
		}
	}
	fmt.Fprintf(stdout, "\n%d tasks.\n", shown)
	return 0
}

// jobGames are the little games, as a developer knows them.
var jobGames = map[string]string{"sort": "two trays", "choices": "its own moments", "talk": "talking to a customer"}

func playSample(out io.Writer, b *simulation.Town, task catalog.PlaceTask, game string) {
	if game == "talk" {
		fmt.Fprintln(out, "      Serving is an ordinary conversation with whoever comes in, so there's nothing to play here.")
		return
	}
	for _, line := range b.JobSample(task.Duty, task.Words, game) {
		fmt.Fprintln(out, "      "+line)
	}
}
