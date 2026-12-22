// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage"
	"github.com/dgang0404/slop-town/internal/view"
)

// The player's figure is chosen by number, kept in the save, and handed to
// the map; a new game's pick waits for the save to be there.
func TestYourOwnFigure(t *testing.T) {
	if view.FigureCount() < 20 {
		t.Fatal("figures", view.FigureCount())
	}
	path := filepath.Join(t.TempDir(), "town.sqlite")
	s := &townSession{savePath: path, figurePick: "5"}
	if s.figure() != 5 || s.figurePick != "5" {
		t.Fatal("the new game's pick, before the save is there", s.figure())
	}
	if err := os.WriteFile(path, nil, 0o600); err != nil { // The town is saved.
		t.Fatal(err)
	}
	if s.figure() != 5 || s.figurePick != "" {
		t.Fatal("the new game's pick, once the save is there", s.figure())
	}
	if got, _ := storage.ViewSetting(path, figureWord); got != "5" {
		t.Fatal("not kept in the save", got)
	}
	if said := s.setFigure("figure 99"); !strings.Contains(said, "a number from 1") || s.figure() != 5 {
		t.Fatal(said)
	}
	if said := s.setFigure("figure 3"); !strings.Contains(said, "figure 3") || s.figure() != 3 || (mapSource{figure: s.figure}).Figure() != 3 {
		t.Fatal(said, s.figure())
	}
	if said := s.setFigure("figure"); !strings.Contains(said, "You're figure 3 of") {
		t.Fatal(said)
	}
	if s.setFigure("figure seed"); s.figure() != 0 {
		t.Fatal("the seed's again", s.figure())
	}
}
