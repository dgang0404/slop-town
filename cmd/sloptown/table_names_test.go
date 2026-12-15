// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// tableNames are the names of the two at the street table in the town these
// arguments make: they go by names the seed draws, not by "the clerk" and
// "the guest" (docs/plans/full-town-cleanup.md, step 3, part 2).
func tableNames(t *testing.T, args ...string) (clerk, guest string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "names.sqlite")
	playSave(t, path, "quit\n", args...)
	db := openBakeDB(t, path)
	defer db.Close()
	var save struct {
		Town simulation.Town `json:"town"`
	}
	loadBakeSave(t, db, &save)
	return save.Town.Entities["town/clerk"].Name, save.Town.Entities["town/guest"].Name
}

// withTableNames puts their names where a script says "the clerk", "clerk",
// "the guest" or "guest".
func withTableNames(script, clerk, guest string) string {
	return strings.NewReplacer("the clerk", clerk, "The clerk", clerk, "clerk", clerk,
		"the guest", guest, "The guest", guest, "guest", guest).Replace(script)
}
