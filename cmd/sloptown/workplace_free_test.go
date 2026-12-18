// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"database/sql"
	"encoding/json"
	"testing"
)

// Non-workplace catalog towns still support ordinary play: street food, legacy
// workplace commands, meeting a familiar worker and continuing after restart.
// ordinaryPlaySeeds are village starts that must complete workplace-free ordinary play.
var ordinaryPlaySeeds = []int{1, 2, 3, 4, 5, 11, 13}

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
