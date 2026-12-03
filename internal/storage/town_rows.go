// SPDX-License-Identifier: GPL-3.0-or-later
package storage

import (
	"database/sql"
	"encoding/json"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The snapshot and its queryable rows are committed in the same transaction.
func saveTownRows(tx *sql.Tx, world, timeline string, b *simulation.Bakery) error {
	for _, table := range []string{"person", "item", "location"} {
		if _, err := tx.Exec("DELETE FROM "+table+" WHERE world=? AND timeline=?", world, timeline); err != nil {
			return err
		}
	}
	if b == nil {
		return nil
	}
	location := func(id, kind string) error {
		_, err := tx.Exec("INSERT INTO location VALUES(?,?,?,?)", world, timeline, id, kind)
		return err
	}
	for _, place := range []struct{ id, kind string }{{b.StreetID, "street"}, {b.InteriorID, "bakery"}} {
		if err := location(place.id, place.kind); err != nil {
			return err
		}
	}
	for _, p := range b.Businesses {
		if err := location(p.FloorID, p.Kind); err != nil {
			return err
		}
	}

	if b.Home != nil {
		if err := location(b.Home.FloorID, b.Home.Kind); err != nil {
			return err
		}
	}
	for _, h := range b.Homes {
		if err := location(h.FloorID, h.Kind); err != nil {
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
		place := cell.FloorID
		if place == b.FloorID {
			// The workroom is a room inside the bakery.
			place = b.InteriorID
			if b.Cells[cell.Y][cell.X].SpaceID == b.StreetID {
				place = b.StreetID
			}
		}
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
	rows, err := tx.Query("SELECT world,timeline,bakery FROM timeline_state WHERE bakery IS NOT NULL")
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
		var stored struct{ Bakery *simulation.Bakery }
		if err := json.Unmarshal(data, &stored); err != nil {
			return err
		}
		if err := saveTownRows(tx, world, timeline, stored.Bakery); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = tx.Exec("PRAGMA user_version=5")
	return err
}
