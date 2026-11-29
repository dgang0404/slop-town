// SPDX-License-Identifier: GPL-3.0-or-later
package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ErrSaveExists reports that a copy would replace another save.
var ErrSaveExists = errors.New("a save with that name already exists")

// CopySave writes a consistent copy of the save at path to dest, for save
// slots on the easier difficulties. It never replaces an existing file.
func CopySave(path, dest string) error {
	if _, err := os.Stat(dest); err == nil {
		return ErrSaveExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	abs, err := filepath.Abs(dest)
	if err != nil {
		return err
	}
	db, err := openTimelineDB(path, true)
	if err != nil {
		return err
	}
	defer db.Close()
	if _, err := db.Exec("VACUUM INTO ?", abs); err != nil {
		return fmt.Errorf("copy save: %w", err)
	}
	return nil
}
