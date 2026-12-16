// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

// A save opens again after the player passes on someone's account of a
// check-in they overheard: the seed-42 base game up to telling Lina Rossi what
// the clerk heard. Saves like this couldn't be reopened before this fix (8 December 2026).
// The commands are the village base game's, from before it was played in a
// large town (13 December 2026).
func TestSaveReopensAfterPassingOnAnOverheardCheckIn(t *testing.T) {
	retiredWithTheCorner(t) // The clerk overheard the workers only while they worked by the table.
	path := filepath.Join(t.TempDir(), "town.sqlite")
	args := []string{"-difficulty", "easy", "-town", "village", "-seed", "42"}
	names := castNames(t, args...)
	clerk := names["clerk"]
	out := playSave(t, path, withCastNames(villageBaseGame, names), args...)
	if !strings.Contains(out, clerk+withCastNames(" told me he heard the baker check in on the porter.", names)) {
		t.Fatal("the script no longer passes on the clerk's account\n", out)
	}
	if _, err := storage.ReadTown(path, simulation.Scope{WorldID: "town", TimelineID: "main"}); err != nil {
		t.Fatal("the save didn't open again:", err)
	}
}

const villageBaseGame = `what can I do here?
walk to the porter
hi porter
what's up, porter?
2
1
go into the bakery
look
what can I do here?
open the cupboard
go out to the street
water the mint planter
examine the mint planter
tasks
walk to the clerk
talk to the table
2
hi clerk
talk to the clerk
4
hi guest
talk to the guest
2
1
wait until noon
look
hi lina rossi
talk to lina rossi
5
`
