// SPDX-License-Identifier: GPL-3.0-or-later
package view

import (
	"encoding/json"
	"io/fs"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// Drawings is assets/drawings/drawings.json: the old drawings the collection
// viewer shows, each with where it came from (docs/plans/pastimes.md).
type drawings struct {
	Directory string             `json:"directory"`
	Bugs      map[string]drawing `json:"bugs"`
}

type drawing struct {
	Image, Credit, Licence, Source string
}

// Every drawing is under a free licence the owner allows, credited, from a
// page that can be checked, and of a bug in the catalog; its file is there.
// Old drawings only: public domain (owner, 14 and 22 December 2026).
func TestEveryDrawingIsFreeAndCredited(t *testing.T) {
	data, err := fs.ReadFile(bundled, "assets/drawings/drawings.json")
	if err != nil {
		t.Fatal(err)
	}
	var d drawings
	if err := json.Unmarshal(data, &d); err != nil {
		t.Fatal(err)
	}
	list, _, err := lexicon.Bugs()
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, b := range list {
		known[b.ID] = true
	}
	if len(d.Bugs) == 0 {
		t.Fatal("no drawings")
	}
	for id, dr := range d.Bugs {
		if !known[id] {
			t.Error("a drawing of a bug the catalog doesn't have:", id)
		}
		if dr.Licence != "Public domain" {
			t.Errorf("%s: licence %q", id, dr.Licence)
		}
		if dr.Credit == "" || !strings.HasPrefix(dr.Source, "https://commons.wikimedia.org/wiki/File:") {
			t.Errorf("%s: no credit or source", id)
		}
		if _, err := fs.Stat(bundled, d.Directory+dr.Image); err != nil {
			t.Errorf("%s: %v", id, err)
		}
	}
}
