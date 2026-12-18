// SPDX-License-Identifier: GPL-3.0-or-later
package storage

import (
	"encoding/json"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Reads for the developer tools of roadmap step 3: a save's events.

// TownEvents are a save's events after a sequence, oldest first.
func TownEvents(path string, scope simulation.Scope, after uint64) ([]simulation.Event, error) {
	db, err := openTimelineDB(path, true)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query("SELECT event FROM timeline_event WHERE world=? AND timeline=? AND seq>? ORDER BY seq", scope.WorldID, scope.TimelineID, after)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var events []simulation.Event
	for rows.Next() {
		var data []byte
		var e simulation.Event
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}
