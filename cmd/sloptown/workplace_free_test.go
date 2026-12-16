// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Non-bakery catalog towns still support ordinary play: street food, legacy
// workplace commands, meeting a familiar worker and continuing after restart.
// ordinaryPlaySeeds are village starts that must complete bakery-free ordinary play.
var ordinaryPlaySeeds = []int{1, 2, 3, 4, 5, 11, 13}

func TestTownFreeTownOrdinaryPlay(t *testing.T) {
	for _, seed := range ordinaryPlaySeeds {
		t.Run(strconv.Itoa(seed), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), fmt.Sprintf("seed-%d.sqlite", seed))
			args := []string{"-difficulty", "easy", "-town", "village", "-seed", strconv.Itoa(seed)}
			playSave(t, path, "quit\n", args...)
			db := openBakeDB(t, path)
			defer db.Close()
			var save struct {
				Town simulation.Town `json:"town"`
			}
			loadBakeSave(t, db, &save)
			if save.Town.ContentVersion != simulation.LatestContentVersion() {
				t.Fatal("content version", save.Town.ContentVersion)
			}
			if save.Town.InteriorKind == "" || save.Town.InteriorKind == "bakery" {
				t.Fatal(save.Town.InteriorKind)
			}
			food, distance := streetFoodRoute(t, db)
			playSave(t, path, strings.Repeat("south\n", distance)+"take "+food+"\nquit\n", args...)
			guest := save.Town.Entities["town/guest"].Name
			out := playSave(t, path, strings.Repeat("north\n", distance)+"walk to "+guest+"\ngreet "+guest+"\ngo into the bakery\nwait\nquit\n", args...) // Back up the street, where the table is in sight.
			if !strings.Contains(out, "Hello.") && !strings.Contains(out, "You say") {
				t.Fatal("expected a greeting", out)
			}
			playSave(t, path, "look\nquit\n", args...)
			if got := readInt(t, db, "SELECT count(*) FROM item WHERE id='town/stand-food' AND holder_id='town/player'"); got != 1 {
				t.Fatal("food lost after restart")
			}
		})
	}
}

func TestTownTownSaveStillWelcomesLegacyCommands(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bakery-42.sqlite")
	args := []string{"-difficulty", "easy", "-town", "village", "-seed", "42"}
	playSave(t, path, "quit\n", args...)
	db := openBakeDB(t, path)
	defer db.Close()
	var save struct {
		Town simulation.Town `json:"town"`
	}
	loadBakeSave(t, db, &save)
	if save.Town.InteriorKind != "bakery" {
		t.Fatal(save.Town.InteriorKind)
	}
	out := playSave(t, path, "go into the bakery\nlook\nquit\n", args...)
	if !strings.Contains(out, "You are in the bakery.") {
		t.Fatal(out)
	}
	playSave(t, path, "wait\nquit\n", args...)
}

func openBakeDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func loadBakeSave(t *testing.T, db *sql.DB, save any) {
	t.Helper()
	var data []byte
	if err := db.QueryRow("SELECT town FROM timeline_state").Scan(&data); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, save); err != nil {
		t.Fatal(err)
	}
}

func streetFoodRoute(t *testing.T, db *sql.DB) (food string, distance int) {
	t.Helper()
	if err := db.QueryRow("SELECT i.name, i.y-p.y FROM item i JOIN person p USING(world,timeline) WHERE i.id='town/stand-food' AND p.id='town/player'").Scan(&food, &distance); err != nil || distance < 0 {
		t.Fatalf("food route: %q %d %v", food, distance, err)
	}
	return
}
