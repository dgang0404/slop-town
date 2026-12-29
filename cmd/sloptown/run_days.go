// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

// runDays is a developer tool (roadmap step 3): it plays a town for some
// days with nobody at the keys, the player waiting each minute, and prints
// each day: how long its turns took, the memory in use, and its events by
// kind. Given a save, it plays into it (carrying on if the timeline is
// there already) and keeps a checkpoint at the start and at each day's end,
// for the notebook's -day and the why command.
func runDays(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sloptown run", flag.ContinueOnError)
	flags.SetOutput(stderr)
	days := flags.Int("days", 1, "days of town time to play, a day being 24 hours of minutes")
	seed := flags.Int64("seed", 42, "town seed")
	path := flags.String("db", "", "optional SQLite save to play into")
	timeline := flags.String("timeline", "main", "saved timeline")
	starts := flags.String("starts", "", "the season to start in: "+strings.Join(startWords(), ", ")+"; spring if not given")
	var town string
	var population int
	flags.Func("town", fmt.Sprintf("the size of town: village, town, large, city, or a number of residents from %d to %d; a large town if not given", simulation.MinPopulation, simulation.MaxPopulation), func(choice string) error {
		var err error
		town, population, err = simulation.ParseTown(choice)
		return err
	})
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: sloptown run [-days N] [-seed N] [-town village|town|large|city|N] [-starts SEASON] [-db PATH [-timeline NAME]]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || *days < 1 {
		flags.Usage()
		return 2
	}
	if town == "" {
		town = newGameTown
	}
	setup := measureSetup(population)
	setup.Town, setup.Starts = town, *starts
	scope := simulation.Scope{WorldID: "town", TimelineID: *timeline}
	var play playedTown
	var err error
	if *path == "" {
		play, err = inMemory(setup, scope, *seed)
	} else {
		play, err = inSave(setup, scope, *seed, *path)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	where := "in memory"
	if *path != "" {
		where = "into " + *path
	}
	fmt.Fprintf(stdout, "Playing %d day(s) of seed %d, %s, %s.\n", *days, *seed, town, where)
	for day := range *days {
		var total, slowest time.Duration
		for minute := range 24 * 60 {
			start := time.Now()
			proposal := simulation.Proposal{Scope: scope, Version: 1, RequestID: fmt.Sprintf("run-%d-%d-%d", play.from, day, minute), Action: simulation.ActionWait}
			if err := play.turn(proposal); err != nil {
				fmt.Fprintf(stderr, "day %d, minute %d: %v\n", day+1, minute, err)
				return 1
			}
			took := time.Since(start)
			total, slowest = total+took, max(slowest, took)
		}
		events, err := play.dayEnd()
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		runtime.GC()
		var memory runtime.MemStats
		runtime.ReadMemStats(&memory)
		ends := "the end"
		if len(events) > 0 {
			tick := events[len(events)-1].Tick
			ends = fmt.Sprintf("day %d, %s", play.clock.ClockDay(tick), clockText(play.clock.ClockMinute(tick)))
		}
		fmt.Fprintf(stdout, "Day %d (to %s): %.1f ms a turn on average, %d ms the slowest; %d MB in use; %d events.\n",
			day+1, ends, float64(total.Microseconds())/1000/(24*60), slowest.Milliseconds(), memory.HeapAlloc>>20, len(events))
		fmt.Fprintf(stdout, "  %s\n", eventKinds(events))
	}
	return 0
}

// playedTown is a town being played by runDays, in memory or in a save.
type playedTown struct {
	from   uint64           // The save's last event when the run began, so request IDs never repeat.
	clock  *simulation.Town // For reading ticks as days and minutes.
	turn   func(simulation.Proposal) error
	dayEnd func() ([]simulation.Event, error) // The day's events, after a checkpoint in a save.
}

func inMemory(setup simulation.TownSetup, scope simulation.Scope, seed int64) (playedTown, error) {
	c, err := setup.NewCoordinator(scope, seed)
	if err != nil {
		return playedTown{}, err
	}
	seen := len(c.History())
	return playedTown{
		clock: c.Town(),
		turn: func(p simulation.Proposal) error {
			if r := c.Submit("town/player", p); r.Status != "accepted" {
				return errors.New(r.Message)
			}
			return nil
		},
		dayEnd: func() ([]simulation.Event, error) {
			history := c.History()
			day := history[seen:]
			seen = len(history)
			return day, nil
		},
	}, nil
}

func inSave(setup simulation.TownSetup, scope simulation.Scope, seed int64, path string) (playedTown, error) {
	if _, err := storage.OpenTownSceneWithSetup(path, scope, seed, "town/player", setup); err != nil {
		return playedTown{}, err
	}
	start, err := storage.SaveCheckpoint(path, scope)
	if err != nil {
		return playedTown{}, err
	}
	clock, err := storage.ReadTown(path, scope)
	if err != nil {
		return playedTown{}, err
	}
	seen := start.Sequence
	return playedTown{
		from:  start.Sequence,
		clock: clock,
		turn: func(p simulation.Proposal) error {
			turn, err := storage.SubmitTownTurn(path, scope, "town/player", p, nil)
			if err == nil && turn.Status != "accepted" {
				err = errors.New(turn.Message)
			}
			return err
		},
		dayEnd: func() ([]simulation.Event, error) {
			report, err := storage.SaveCheckpoint(path, scope)
			if err != nil {
				return nil, err
			}
			day, err := storage.TownEvents(path, scope, seen)
			seen = report.Sequence
			return day, err
		},
	}, nil
}

// eventKinds counts a day's events by kind, the most first.
func eventKinds(events []simulation.Event) string {
	counts := map[string]int{}
	for _, e := range events {
		counts[e.Kind]++
	}
	kinds := slices.SortedFunc(maps.Keys(counts), func(a, b string) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})
	parts := make([]string, len(kinds))
	for i, k := range kinds {
		parts[i] = fmt.Sprintf("%s %d", k, counts[k])
	}
	if len(parts) == 0 {
		return "no events"
	}
	return strings.Join(parts, ", ")
}

// clockText is a minute of the day as hours and minutes, such as 13:05.
func clockText(minute int64) string {
	if minute < 0 {
		return "the end"
	}
	return fmt.Sprintf("%d:%02d", minute/60, minute%60)
}
