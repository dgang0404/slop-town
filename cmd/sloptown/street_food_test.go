// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestStartingFoodSurvivesAnOrdinaryTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "food.sqlite")
	args := []string{"-town", "village", "-difficulty", "easy", "-seed", "28"}
	playSave(t, path, "quit\n", args...)
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var food string
	if err = db.QueryRow("SELECT name FROM item WHERE id='town/stand-food'").Scan(&food); err != nil {
		t.Fatalf("the stand's food: %v", err)
	}
	playSave(t, path, toThingIn(t, path, "town/food-stand")+"take "+food+"\nquit\n", args...) // From the workplace's doorstep.
	playSave(t, path, "look\nquit\n", args...)
	if got := readInt(t, db, "SELECT count(*) FROM item WHERE id='town/stand-food' AND holder_id='town/player'"); got != 1 {
		t.Fatal("food was not in the player's inventory after reopening")
	}
}
