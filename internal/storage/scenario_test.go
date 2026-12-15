// SPDX-License-Identifier: GPL-3.0-or-later
package storage_test

import (
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// scenario marks a test that plays a town for many turns, or replays a save
// across restarts. go test -short skips these for a quick check while working;
// the full run, go test ./..., keeps every one and is what to run before a
// commit. The rest are quick checks of single rules.
func scenario(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("a long scenario; run without -short")
	}
}

// villageSetup is a new timeline's town in these tests: a village, the
// smallest full town, on the given level ("" for the default). The practice
// games are gone (docs/plans/full-town-cleanup.md).
func villageSetup(difficulty string) simulation.TownSetup {
	return simulation.TownSetup{Town: simulation.TownVillage, SecondTable: true, MinuteClock: true, Difficulty: difficulty}
}
