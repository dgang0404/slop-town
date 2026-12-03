// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

func TestStartingFoodSurvivesAnOrdinaryTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "food.sqlite")
	args := []string{"-town", "village", "-second-table", "-difficulty", "easy", "-seed", "28"}
	playSave(t, path, "quit\n", args...)
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var food string
	var distance int
	err = db.QueryRow("SELECT i.name, i.y-p.y FROM item i JOIN person p USING(world,timeline) WHERE i.id='bakery/stand-food' AND p.id='bakery/player'").Scan(&food, &distance)
	if err != nil || distance < 0 {
		t.Fatalf("food and street route: %q, %d, %v", food, distance, err)
	}
	playSave(t, path, strings.Repeat("south\n", distance)+"take "+food+"\nquit\n", args...)
	playSave(t, path, "look\nquit\n", args...)
	if got := readInt(t, db, "SELECT count(*) FROM item WHERE id='bakery/stand-food' AND holder_id='bakery/player'"); got != 1 {
		t.Fatal("food was not in the player's inventory after reopening")
	}
}
