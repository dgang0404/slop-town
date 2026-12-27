// SPDX-License-Identifier: GPL-3.0-or-later
package storage

import (
	"errors"
	"fmt"
	"os"
)

// GoBack puts the save at path back to an earlier copy of it. What the save
// holds now is kept first, at present, which must be a new file; the earlier
// copy itself isn't touched, so it can be gone back to again. The save is
// swapped in one step: if anything goes wrong before that, it's as it was.
func GoBack(path, earlier, present string) error {
	if err := heldFor(path).write(); err != nil {
		return err
	}
	if _, err := os.Stat(path + "-journal"); !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("the save is still being written")
	}
	if err := CopySave(path, present); err != nil {
		return err
	}
	next := path + ".going-back"
	if err := os.Remove(next); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err // Left by a program stopped halfway.
	}
	if err := CopySave(earlier, next); err != nil {
		return err
	}
	keep(nil)
	return os.Rename(next, path)
}
