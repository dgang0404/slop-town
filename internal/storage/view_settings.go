// SPDX-License-Identifier: GPL-3.0-or-later
package storage

import (
	"database/sql"
	"errors"
)

// View settings are the save's own choices about how it's shown, such as
// the player's figure on the map (docs/plans/tile-view.md, "Everyone's own
// figure"). They aren't part of the town: the simulation never reads them,
// and the replay doesn't need them.

const viewSettingTable = "CREATE TABLE IF NOT EXISTS view_setting(key TEXT PRIMARY KEY, value TEXT NOT NULL)"

// ViewSetting is a view setting kept in the save, or "" if it has none.
func ViewSetting(path, key string) (string, error) {
	db, err := openDB(path, false)
	if err != nil {
		return "", err
	}
	defer db.Close()
	if _, err := db.Exec(viewSettingTable); err != nil {
		return "", err
	}
	var value string
	err = db.QueryRow("SELECT value FROM view_setting WHERE key=?", key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return value, err
}

// SetViewSetting keeps a view setting in the save; "" takes it away.
func SetViewSetting(path, key, value string) error {
	db, err := openDB(path, false)
	if err != nil {
		return err
	}
	defer db.Close()
	if _, err := db.Exec(viewSettingTable); err != nil {
		return err
	}
	if value == "" {
		_, err = db.Exec("DELETE FROM view_setting WHERE key=?", key)
		return err
	}
	_, err = db.Exec("INSERT INTO view_setting(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", key, value)
	return err
}
