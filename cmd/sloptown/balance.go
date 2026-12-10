// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// runBalance is a developer tool (docs/plans/big-town.md, step 4): it makes
// a town in memory, lets it run while the player waits, and reports each
// day's balance, so a town that starves, empties or can't staff its shops
// shows up early.
func runBalance(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sloptown balance", flag.ContinueOnError)
	flags.SetOutput(stderr)
	size := flags.Int("town", 100, "residents")
	seed := flags.Int64("seed", 42, "town seed")
	days := flags.Int("days", 3, "days to run")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || *days < 0 {
		flags.Usage()
		return 2
	}
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	c, err := measureSetup(*size).NewCoordinator(scope, *seed)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "Balance of a town of %d, seed %d, over %d day(s), each counted just after midnight.\n", *size, *seed, *days)
	fmt.Fprintln(stdout, "day  people  grown-ups  working  children  homes  empty  most in one  hungry  larder food  businesses  unstaffed")
	report := func(day int) {
		r := c.Town().Balance()
		fmt.Fprintf(stdout, "%3d  %6d  %9d  %7d  %8d  %5d  %5d  %11d  %6d  %11d  %10d  %9d\n",
			day, r.People, r.GrownUps, r.Working, r.Children, r.Homes, r.EmptyHomes, r.MostInAHome, r.Hungry, r.LarderFood, r.Businesses, r.Unstaffed)
	}
	report(0)
	last := c.Minute()
	for i, day := 0, 1; day <= *days; i++ {
		if r := c.Submit("town/player", waitProposal(scope, i)); r.Status != "accepted" {
			fmt.Fprintln(stderr, r.Message)
			return 1
		}
		if now := c.Minute(); now < last { // Past midnight: a new day.
			report(day)
			day++
			last = now
		} else {
			last = now
		}
	}
	return 0
}
