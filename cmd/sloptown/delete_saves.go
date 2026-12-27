// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Deleting saves safely (owner, 27 December 2026). Under “Your games” a whole
// game can be deleted, on any level, with the copies kept of it. It asks
// first, naming the game, and then sets it aside in a folder of its own, so
// the last one deleted can be brought back until another is. While playing,
// a saved copy can be deleted for good, once that's been asked too. The game
// being played never can be.

const deletedFolder = "deleted"

// gameFiles are a game's save, its copies, and whatever the database keeps
// beside them.
func gameFiles(path string) []string {
	stem := strings.TrimSuffix(path, ".sqlite")
	var out []string
	for _, pattern := range []string{filepath.Base(stem) + ".sqlite*", filepath.Base(stem) + "-*.sqlite*"} {
		entries, _ := os.ReadDir(filepath.Dir(path))
		for _, entry := range entries {
			if ok, _ := filepath.Match(pattern, entry.Name()); ok && entry.Type().IsRegular() {
				out = append(out, filepath.Join(filepath.Dir(path), entry.Name()))
			}
		}
	}
	return out
}

// copiesOf counts the copies kept of a game.
func copiesOf(path string) int {
	n := 0
	for _, file := range gameFiles(path) {
		if file != path && strings.HasSuffix(file, ".sqlite") {
			n++
		}
	}
	return n
}

func moveFiles(files []string, to string) error {
	for _, file := range files {
		if err := os.Rename(file, filepath.Join(to, filepath.Base(file))); err != nil {
			return err
		}
	}
	return nil
}

// lastDeleted is the game set aside, or "".
func lastDeleted(dir string) string {
	if games := savedGames(filepath.Join(dir, deletedFolder)); len(games) > 0 {
		return games[0]
	}
	return ""
}

// deleteGame sets a game aside with its copies. The one set aside before it
// goes for good.
func deleteGame(path string) error {
	aside := filepath.Join(filepath.Dir(path), deletedFolder)
	if err := os.MkdirAll(aside, 0o755); err != nil {
		return err
	}
	for _, old := range savedGames(aside) {
		for _, file := range gameFiles(old) {
			if err := os.Remove(file); err != nil {
				return err
			}
		}
	}
	return moveFiles(gameFiles(path), aside)
}

// bringBack puts the game set aside back with the others.
func bringBack(dir string) error {
	path := lastDeleted(dir)
	if path == "" {
		return errors.New("there's nothing to bring back")
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.Base(path))); !errors.Is(err, os.ErrNotExist) {
		return errors.New("there's a game by that number already")
	}
	return moveFiles(gameFiles(path), dir)
}

// deleteWarning is what's asked before a game is deleted.
func deleteWarning(label string, copies int) string {
	also := ""
	switch {
	case copies == 1:
		also = " The copy kept of it goes too."
	case copies > 1:
		also = fmt.Sprintf(" The %d copies kept of it go too.", copies)
	}
	return "Are you sure you want to delete " + label + "?" + also + " You can bring it back until you delete another."
}

// deleteCopyMenu lists the copies that can be deleted, each asked about first.
func (s townSession) deleteCopyMenu(names []string) []menuChoice {
	var items []menuChoice
	for _, name := range names {
		if slotPath(s.savePath, name) == s.currentSave() {
			continue
		}
		items = append(items, menuChoice{label: "Delete " + name + "…", sure: "Are you sure you want to delete " + name + "? It can't be brought back.", items: []menuChoice{
			explained("Yes, delete "+name, "delete copy "+name+" for good", "this can't be undone"),
			{label: "No, keep it", value: "saves"},
		}})
	}
	if len(items) == 0 {
		return nil
	}
	return []menuChoice{opens("Delete a saved copy", "it asks before anything goes", items)}
}

// deleteCopy deletes a saved copy, once it's typed or chosen with “for good”.
func (s townSession) deleteCopy(out io.Writer, line string) error {
	scene, err := s.observe()
	if err != nil {
		return err
	}
	name, certain := strings.CutSuffix(strings.TrimSpace(strings.TrimPrefix(line, "delete copy")), " for good")
	var names []string
	if s.savePath != "" && !simulation.NoTakeBacks(scene.Difficulty) {
		if names, err = s.slots(); err != nil {
			return err
		}
	}
	switch path := slotPath(s.savePath, name); {
	case !slices.Contains(names, name):
		fmt.Fprintln(out, "No such saved copy. To see the ones you have, type “saves”. To delete a whole game, quit, start again, and choose it under Your games.")
	case path == s.currentSave():
		fmt.Fprintln(out, "You're playing that one now. Go back to the main game first, with “load original”.")
	case !certain:
		fmt.Fprintf(out, "Are you sure? Once %s is deleted it can't be brought back. To delete it, type “delete copy %s for good”.\n", name, name)
	default:
		if err := os.Remove(path); err != nil {
			fmt.Fprintln(out, "Could not delete that copy.", err)
			return nil
		}
		fmt.Fprintln(out, "Deleted "+name+".")
	}
	return nil
}
