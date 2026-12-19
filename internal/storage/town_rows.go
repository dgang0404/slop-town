// SPDX-License-Identifier: GPL-3.0-or-later
package storage

import (
	"database/sql"
	"encoding/json"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// rowKey and townRow are one queryable row: a person's or an item's place,
// or a location and its kind.
type (
	rowKey  struct{ table, id string }
	townRow struct {
		name, place string // A location's kind is its name.
		x, y        int
		holder      string
	}
)

// townRows are the rows a town should have.
func townRows(b *simulation.Town) (map[rowKey]townRow, error) {
	rows := map[rowKey]townRow{}
	if b == nil {
		return rows, nil
	}
	for _, place := range b.Locations() {
		rows[rowKey{"location", place.ID}] = townRow{name: string(place.Kind)}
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
			return nil, err
		}
		rows[rowKey{table, id}] = townRow{e.Name, b.LocationAt(cell), cell.X, cell.Y, e.Placement.HolderID}
	}
	return rows, nil
}

// The snapshot and its queryable rows are committed in the same transaction.
// Only rows that differ from was, what the tables hold now, are written; a
// nil was writes them all afresh.
func saveTownRows(tx *sql.Tx, world, timeline string, b *simulation.Town, was map[rowKey]townRow) (map[rowKey]townRow, error) {
	rows, err := townRows(b)
	if err != nil {
		return nil, err
	}
	if was == nil {
		for _, table := range []string{"person", "item", "location"} {
			if _, err := tx.Exec("DELETE FROM "+table+" WHERE world=? AND timeline=?", world, timeline); err != nil {
				return nil, err
			}
		}
	}
	for key := range was {
		if _, still := rows[key]; !still {
			if _, err := tx.Exec("DELETE FROM "+key.table+" WHERE world=? AND timeline=? AND id=?", world, timeline, key.id); err != nil {
				return nil, err
			}
		}
	}
	for key, row := range rows {
		if old, had := was[key]; had && old == row {
			continue
		}
		if key.table == "location" {
			_, err = tx.Exec("INSERT OR REPLACE INTO location(world,timeline,id,kind) VALUES(?,?,?,?)", world, timeline, key.id, row.name)
		} else {
			_, err = tx.Exec("INSERT OR REPLACE INTO "+key.table+" VALUES(?,?,?,?,?,?,?,?)", world, timeline, key.id, row.name, row.place, row.x, row.y, row.holder)
		}
		if err != nil {
			return nil, err
		}
	}
	return rows, nil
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
		if _, err := saveTownRows(tx, world, timeline, stored.Town, nil); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = tx.Exec("PRAGMA user_version=5")
	return err
}
