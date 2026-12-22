// SPDX-License-Identifier: GPL-3.0-or-later
package storage

import (
	"path/filepath"
	"testing"
)

// A save keeps its view settings, and loses one taken away.
func TestViewSettingsAreKeptInTheSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "town.sqlite")
	if v, err := ViewSetting(path, "figure"); err != nil || v != "" {
		t.Fatal(v, err)
	}
	if err := SetViewSetting(path, "figure", "7"); err != nil {
		t.Fatal(err)
	}
	if err := SetViewSetting(path, "figure", "12"); err != nil {
		t.Fatal(err)
	}
	if v, err := ViewSetting(path, "figure"); err != nil || v != "12" {
		t.Fatal(v, err)
	}
	if err := SetViewSetting(path, "figure", ""); err != nil {
		t.Fatal(err)
	}
	if v, _ := ViewSetting(path, "figure"); v != "" {
		t.Fatal(v)
	}
}
