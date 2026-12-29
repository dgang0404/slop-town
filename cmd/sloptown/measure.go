// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"flag"
	"fmt"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

// runMeasure is a developer tool (docs/plans/procedural-towns.md, step 4): it
// makes towns of growing size and measures what a minute of town time costs,
// in memory and in a save, so the top population can be set from numbers on
// the hardware the game should run on.
func runMeasure(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sloptown measure", flag.ContinueOnError)
	flags.SetOutput(stderr)
	sizes := flags.String("sizes", "7,12,24,48,96", "town populations to measure, comma separated")
	minutes := flags.Int("minutes", 600, "minutes of town time to play in memory, from 7:00")
	saved := flags.Int("saved-minutes", 60, "minutes of town time to play in a save, from 7:00")
	seed := flags.Int64("seed", 42, "town seed")
	cores := flags.Int("cores", 1, "CPU cores the measurement may use")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	var populations []int
	for _, field := range strings.Split(*sizes, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(field))
		if err != nil || n < simulation.MinPopulation || n > 1000 {
			fmt.Fprintf(stderr, "invalid size %q: use %d to 1000\n", field, simulation.MinPopulation)
			return 2
		}
		populations = append(populations, n)
	}
	if flags.NArg() != 0 || *minutes < 1 || *saved < 0 || *cores < 1 {
		flags.Usage()
		return 2
	}
	runtime.GOMAXPROCS(*cores)
	defer simulation.MeasureBeyondLimit(slices.Max(populations))()
	dir, err := os.MkdirTemp("", "sloptown-measure-")
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	defer os.RemoveAll(dir)
	fmt.Fprintf(stdout, "Measuring on %d core(s), %s/%s, seed %d: %d minutes in memory, %d in a save.\n", *cores, runtime.GOOS, runtime.GOARCH, *seed, *minutes, *saved)
	fmt.Fprintln(stdout, "residents  memory ms/turn  slowest ms  memory MB  saved ms/turn  save KB/hour")
	for _, n := range populations {
		m, err := measureTown(n, *seed, *minutes, *saved, filepath.Join(dir, fmt.Sprintf("town-%d.sqlite", n)))
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintf(stdout, "%9d  %14.3f  %10.3f  %9.1f  %13.2f  %12.0f\n", n, m.turn, m.slowest, m.megabytes, m.savedTurn, m.kbPerHour)
	}
	return 0
}

type measurement struct {
	turn, slowest, megabytes, savedTurn, kbPerHour float64
}

func measureSetup(n int) simulation.TownSetup {
	return simulation.TownSetup{Workplace: workplaceCatalog, FoodCatalog: lexicon.Food, RoomFixtures: lexicon.RoomFixtures, Phrases: lexicon.Pattern, Pronouns: lexicon.Pronouns, PlayerProfile: lexicon.PlayerProfile, PlayerRoleAbilities: lexicon.PlayerRoleAbilities, PlayerRoles: lexicon.PlayerRoles, PlayerReasons: lexicon.PlayerReasons, CastIdentity: lexicon.CastIdentity, Identities: lexicon.Identities, Town: simulation.TownCustom, Population: n, SeasonDays: simulation.RealSeason}
}

func waitProposal(scope simulation.Scope, i int) simulation.Proposal {
	return simulation.Proposal{Scope: scope, Version: 1, RequestID: "measure-" + strconv.Itoa(i), Action: simulation.ActionWait}
}

func measureTown(n int, seed int64, minutes, savedMinutes int, path string) (measurement, error) {
	var m measurement
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	const player = "town/player"
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	c, err := measureSetup(n).NewCoordinator(scope, seed)
	if err != nil {
		return m, err
	}
	start := time.Now()
	for i := range minutes {
		began := time.Now()
		if r := c.Submit(player, waitProposal(scope, i)); r.Status != "accepted" {
			return m, fmt.Errorf("town of %d: minute %d: %s", n, i, r.Message)
		}
		m.slowest = max(m.slowest, float64(time.Since(began).Microseconds())/1000)
	}
	m.turn = float64(time.Since(start).Microseconds()) / 1000 / float64(minutes)
	runtime.GC()
	runtime.ReadMemStats(&after)
	m.megabytes = float64(int64(after.HeapAlloc)-int64(before.HeapAlloc)) / (1 << 20)
	runtime.KeepAlive(c)
	if savedMinutes == 0 {
		return m, nil
	}
	if _, err := storage.OpenTownSceneWithSetup(path, scope, seed, player, measureSetup(n)); err != nil {
		return m, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return m, err
	}
	size := info.Size()
	start = time.Now()
	for i := range savedMinutes {
		turn, err := storage.SubmitTownTurn(path, scope, player, waitProposal(scope, i), nil)
		if err != nil {
			return m, err
		}
		if turn.Status != "accepted" {
			return m, fmt.Errorf("saved town of %d: minute %d: %s", n, i, turn.Message)
		}
	}
	m.savedTurn = float64(time.Since(start).Microseconds()) / 1000 / float64(savedMinutes)
	if info, err = os.Stat(path); err != nil {
		return m, err
	}
	m.kbPerHour = float64(info.Size()-size) / 1024 / float64(savedMinutes) * 60
	return m, nil
}
