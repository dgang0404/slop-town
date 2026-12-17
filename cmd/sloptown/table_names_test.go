// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"regexp"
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

// castNames are the names of everyone in the town these arguments make who
// was once called by a role: the two at the street table and the
// workplace's staff (docs/plans/full-town-cleanup.md, step 3, parts 2 and 3).
func castNames(t *testing.T, args ...string) map[string]string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "names.sqlite")
	playSave(t, path, "quit\n", args...)
	db := openBakeDB(t, path)
	defer db.Close()
	var save struct {
		Town simulation.Town `json:"town"`
	}
	loadBakeSave(t, db, &save)
	names := map[string]string{}
	for _, role := range []string{"clerk", "guest"} {
		names[role] = save.Town.Entities["town/"+role].Name
	}
	for _, post := range save.Town.WorkplacePosts() {
		names[post.Role] = save.Town.Entities["town/"+post.PersonID].Name
	}
	return names
}

// withCastNames puts their names where a script or an expected line says
// "the porter", "The baker" or "porter", as whole words only.
func withCastNames(s string, names map[string]string) string {
	for role, name := range names {
		s = regexp.MustCompile(`\b(?:[Tt]he )?`+regexp.QuoteMeta(role)+`\b`).ReplaceAllLiteralString(s, name)
	}
	return s
}
