// SPDX-License-Identifier: GPL-3.0-or-later
package storage

import (
	"encoding/json"
	"fmt"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// BakeryJournal reads the receipts, witnessed events and notebook at one
// committed head, including turns taken by another session on the same save.
func TownJournal(path string, scope simulation.Scope, actor string) ([]simulation.JournalEntry, error) {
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
	state, err := committedState(tx, scope, 4)
	if err != nil {
		return nil, err
	}
	visit := simulation.KeptHistory(func(record func(simulation.Event) error) error { // Not what turning back time undid.
		rows, err := tx.Query("SELECT event FROM timeline_event WHERE world=? AND timeline=? ORDER BY seq", scope.WorldID, scope.TimelineID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var data []byte
			var event simulation.Event
			if err := rows.Scan(&data); err != nil {
				return err
			}
			if err := json.Unmarshal(data, &event); err != nil {
				return err
			}
			if err := record(event); err != nil {
				return err
			}
		}
		return rows.Err()
	})
	return state.Town.Journal(scope, actor, visit, func(request string) (*simulation.Receipt, error) {
		return loadReceipt(tx, scope, actor, request)
	})
}

// BakeryChronicle tells a saved town's days from its events, for developer tools.
func TownChronicle(path string, scope simulation.Scope) ([]simulation.ChronicleDay, error) {
	var days []simulation.ChronicleDay
	err := withTownEvents(path, scope, func(b *simulation.Town, _ int64, visit func(func(simulation.Event) error) error) error {
		var err error
		days, err = b.Chronicle(visit)
		return err
	})
	return days, err
}

// BakeryBeats lists the moments of a saved character's story, each with when
// it happened and how much it weighed, and the quiet stretches between, for
// developer tools (narration engine, steps 1 and 2).
func TownBeats(path string, scope simulation.Scope, actor string) ([]string, error) {
	var lines []string
	err := withTownEvents(path, scope, func(b *simulation.Town, tick int64, visit func(func(simulation.Event) error) error) error {
		if b.Entities[actor].Kind != simulation.Actor {
			return fmt.Errorf("no saved actor %q", actor)
		}
		play, err := b.PlayLine(actor, visit)
		if err != nil {
			return err
		}
		lines = append(lines, b.TownStoryLines()...)
		lines = append(lines, b.TownPullLines(tick)...) // How strong the pull is, for developers (pull_lines.go).
		if play != "" {
			lines = append(lines, "Play: "+play)
		}
		story, err := b.Story(actor, visit)
		for _, m := range story {
			lines = append(lines, b.StoryLine(m))
		}
		return err
	})
	return lines, err
}

// BakeryRecap tells a saved character's day so far, short (narration engine, step 3).
func TownRecap(path string, scope simulation.Scope, actor string) (simulation.DayRecap, error) {
	var lines simulation.DayRecap
	err := withTownEvents(path, scope, func(b *simulation.Town, tick int64, visit func(func(simulation.Event) error) error) error {
		var err error
		lines, err = b.Recap(actor, tick, visit)
		return err
	})
	return lines, err
}

// BakeryBook builds a saved character's story as a book (narration engine, step 7).
func TownBook(path string, scope simulation.Scope, actor string) (simulation.Book, error) {
	var book simulation.Book
	err := withTownEvents(path, scope, func(b *simulation.Town, tick int64, visit func(func(simulation.Event) error) error) error {
		if b.Entities[actor].Kind != simulation.Actor {
			return fmt.Errorf("no saved actor %q", actor)
		}
		var err error
		book, err = b.Book(actor, tick, visit)
		return err
	})
	return book, err
}

// withTownEvents opens a saved town and visits its events in order.
func withTownEvents(path string, scope simulation.Scope, use func(*simulation.Town, int64, func(func(simulation.Event) error) error) error) error {
	db, err := openTimelineDB(path, true)
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	state, err := committedState(tx, scope, 4)
	if err != nil {
		return err
	}
	if state.Town == nil {
		return fmt.Errorf("no saved town")
	}
	return use(state.Town, state.Clock.Tick(), simulation.KeptHistory(func(record func(simulation.Event) error) error { // Not what turning back time undid.
		rows, err := tx.Query("SELECT event FROM timeline_event WHERE world=? AND timeline=? ORDER BY seq", scope.WorldID, scope.TimelineID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var data []byte
			var event simulation.Event
			if err := rows.Scan(&data); err != nil {
				return err
			}
			if err := json.Unmarshal(data, &event); err != nil {
				return err
			}
			if err := record(event); err != nil {
				return err
			}
		}
		return rows.Err()
	}))
}
