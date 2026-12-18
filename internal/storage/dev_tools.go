// SPDX-License-Identifier: GPL-3.0-or-later
package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Reads for the developer tools of roadmap step 3: a save's events, and a
// person's notebook as it stood at the end of a past day.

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

// ErrNoCheckpoint means a past day can't be rebuilt: the save has no
// checkpoint from that day or before (sloptown checkpoint makes one, and
// sloptown run keeps one at each day's end).
var ErrNoCheckpoint = errors.New("no checkpoint from that day or before")

// TownNotebookOnDay is a person's notebook as it stood at the end of a town
// day: the last checkpoint from that day or before, replayed to the day's
// last event. A turn's events share its minute, so a day ends between turns.
func TownNotebookOnDay(path string, scope simulation.Scope, actor string, day int64) ([]simulation.NotebookEntry, error) {
	town, err := readTown(path, scope)
	if err != nil {
		return nil, err
	}
	if town.ClockDay(0) < 0 {
		return nil, errors.New("this save has no minute clock, so no days to look back on")
	}
	events, err := TownEvents(path, scope, 0)
	if err != nil {
		return nil, err
	}
	var last uint64
	for _, e := range events {
		if town.ClockDay(e.Tick) > day {
			break
		}
		last = e.Sequence
	}
	db, err := openTimelineDB(path, true)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var from sql.NullInt64
	if err := tx.QueryRow("SELECT MAX(seq) FROM timeline_checkpoint WHERE world=? AND timeline=? AND seq<=?", scope.WorldID, scope.TimelineID, last).Scan(&from); err != nil {
		return nil, err
	}
	if !from.Valid {
		return nil, ErrNoCheckpoint
	}
	state, err := restoreCheckpoint(tx, scope, uint64(from.Int64))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNoCheckpoint, err)
	}
	if state, err = replayEvents(tx, scope, state, last, true); err != nil {
		return nil, err
	}
	return state.Town.Notebook(actor)
}
