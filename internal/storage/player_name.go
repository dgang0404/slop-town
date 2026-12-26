// SPDX-License-Identifier: GPL-3.0-or-later
package storage

import (
	"database/sql"
	"encoding/json"
	"net/url"
)

// PlayerName is the name of the save's own character, read without opening
// the game, for the list of saved games (owner, 26 December 2026: "when
// loading a save the character's name needs to be there"); "" if it can't
// be read. It only reads.
func PlayerName(path string) string {
	db, err := sql.Open("sqlite", "file:"+url.PathEscape(path)+"?mode=ro")
	if err != nil {
		return ""
	}
	defer db.Close()
	var world string
	var data []byte
	if db.QueryRow("SELECT world,town FROM timeline_state WHERE town IS NOT NULL ORDER BY timeline='main' DESC LIMIT 1").Scan(&world, &data) != nil {
		return ""
	}
	var stored struct {
		Town struct {
			Entities map[string]struct{ IdentityName string }
		} `json:"town"`
	}
	if json.Unmarshal(data, &stored) != nil {
		return ""
	}
	return stored.Town.Entities[url.PathEscape(world)+"/player"].IdentityName
}
