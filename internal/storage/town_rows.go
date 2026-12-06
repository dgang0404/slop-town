// SPDX-License-Identifier: GPL-3.0-or-later
package storage

import (
	"database/sql"
	"encoding/json"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The snapshot and its queryable rows are committed in the same transaction.
func saveTownRows(tx *sql.Tx, world, timeline string, b *simulation.Town) error {
	for _, table := range []string{"person", "item", "location"} {
		if _, err := tx.Exec("DELETE FROM "+table+" WHERE world=? AND timeline=?", world, timeline); err != nil {
			return err
		}
	}
	if b == nil {
		return nil
	}
	for _, place := range b.Locations() {
		if _, err := tx.Exec("INSERT INTO location(world,timeline,id,kind) VALUES(?,?,?,?)", world, timeline, place.ID, place.Kind); err != nil {
			return err
		}
	}
	for id, e := range b.Entities {
		if e.Gone {
			continue
		} // Consumed items have no current location.
		table := "item"
		if e.Kind == simulation.Actor {
			table = "person"
		} else if e.Kind != simulation.Item {
			continue
		}
		cell, err := b.PositionOf(id)
		if err != nil {
			return err
		}
		place := b.LocationAt(cell)
		if _, err = tx.Exec("INSERT INTO "+table+" VALUES(?,?,?,?,?,?,?,?)", world, timeline, id, e.Name, place, cell.X, cell.Y, e.Placement.HolderID); err != nil {
			return err
		}
	}
	return nil
}

func migrateTownRows(tx *sql.Tx) error {
	_, err := tx.Exec("CREATE TABLE IF NOT EXISTS location(world TEXT NOT NULL,timeline TEXT NOT NULL,id TEXT NOT NULL,kind TEXT NOT NULL,PRIMARY KEY(world,timeline,id))")
	if err != nil {
		return err
	}
	for _, table := range []string{"person", "item"} {
		if _, err := tx.Exec("CREATE TABLE IF NOT EXISTS " + table + "(world TEXT NOT NULL,timeline TEXT NOT NULL,id TEXT NOT NULL,name TEXT NOT NULL,location_id TEXT NOT NULL,x INTEGER NOT NULL,y INTEGER NOT NULL,holder_id TEXT NOT NULL,PRIMARY KEY(world,timeline,id))"); err != nil {
			return err
		}
	}
	rows, err := tx.Query("SELECT world,timeline,town FROM timeline_state WHERE town IS NOT NULL")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var world, timeline string
		var data []byte
		if err := rows.Scan(&world, &timeline, &data); err != nil {
			return err
		}
		var stored struct {
			Town *simulation.Town `json:"town"`
		}
		if err := json.Unmarshal(data, &stored); err != nil {
			return err
		}
		if err := saveTownRows(tx, world, timeline, stored.Town); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = tx.Exec("PRAGMA user_version=5")
	return err
}
