// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

// Morning copies (owner, 27 December 2026). On easy and medium the game keeps
// a copy of itself each town morning, once the player's up, and the last
// three stay. Going back to one puts the game itself back to that morning, so
// it's what opens next time too, and the copy can be gone back to again. What
// was being played is kept first, as a saved copy like any other, so nothing
// is lost by it. From hard up there are none.

const (
	morningsKept = 3
	morningFrom  = 4 * 60  // A copy is taken from this minute of the day.
	morningUntil = 12 * 60 // And until this one, unless the player has only just woken.
	morningName  = "morning-day-"
	wentBackName = "before-going-back-"
)

// morningSeen is the last morning looked at, so each is copied once.
type morningSeen struct {
	path string
	day  int64
}

// morningCopy is one kept morning.
type morningCopy struct {
	day  int64
	path string
}

// numbered lists the copies beside a save called NAME-N, highest first.
func numbered(save, name string) []morningCopy {
	entries, err := os.ReadDir(filepath.Dir(save))
	if err != nil {
		return nil
	}
	ext := filepath.Ext(save)
	prefix := strings.TrimSuffix(filepath.Base(save), ext) + "-" + name
	var out []morningCopy
	for _, entry := range entries {
		rest, ok := strings.CutPrefix(entry.Name(), prefix)
		if !ok || !entry.Type().IsRegular() {
			continue
		}
		if rest, ok = strings.CutSuffix(rest, ext); !ok {
			continue
		}
		if n, err := strconv.ParseInt(rest, 10, 64); err == nil && n > 0 && strconv.FormatInt(n, 10) == rest {
			out = append(out, morningCopy{n, filepath.Join(filepath.Dir(save), entry.Name())})
		}
	}
	slices.SortFunc(out, func(a, b morningCopy) int { return cmp.Compare(b.day, a.day) })
	return out
}

// isMorning reports whether a copy's name is one of the kept mornings, which
// the menu lists as days and not as files.
func isMorning(name string) bool {
	i := strings.LastIndex(name, morningName)
	if i < 0 {
		return false
	}
	_, err := strconv.Atoi(name[i+len(morningName):])
	return err == nil
}

// sameGame reports whether two saves are the same game at two times.
func sameGame(a, b *simulation.Town) bool {
	return a != nil && b != nil && a.Seed == b.Seed && a.Difficulty == b.Difficulty && a.Town == b.Town && a.Population == b.Population
}

// keepMorning keeps this morning's copy, the first time the player's up in it.
func (s townSession) keepMorning(out io.Writer, scene simulation.Scene, woke bool) {
	if s.savePath == "" || s.mornings == nil || simulation.NoTakeBacks(scene.Difficulty) {
		return
	}
	day, minute := simulation.DayAndMinute(scene.Tick())
	seen := morningSeen{s.currentSave(), day}
	if *s.mornings == seen || minute < morningFrom {
		return
	}
	*s.mornings = seen
	if minute >= morningUntil && !woke {
		return // Opened later in the day: this isn't the morning any more.
	}
	path := slotPath(seen.path, morningName+strconv.FormatInt(day, 10))
	err := storage.CopySave(seen.path, path)
	if errors.Is(err, storage.ErrSaveExists) {
		// This morning's, from earlier in the day; or left by another game
		// that had this file's name, which gives way.
		kept, readErr := storage.ReadTown(path, s.scope)
		if readErr == nil && (s.liveTown == nil || sameGame(kept, s.liveTown())) {
			return
		}
		if err = os.Remove(path); err == nil {
			err = storage.CopySave(seen.path, path)
		}
	}
	if err != nil {
		fmt.Fprintln(out, "This morning's copy of the game couldn't be kept.", err)
		return
	}
	prune(seen.path, morningName)
}

// prune takes away all but the newest few of the copies the game made itself.
func prune(save, name string) {
	for i, c := range numbered(save, name) {
		if i >= morningsKept {
			os.Remove(c.path)
		}
	}
}

// morningWords is a kept morning, as it's said on this day.
func morningWords(day, today int64) string {
	switch ago := today - day; ago {
	case 0:
		return "this morning"
	case 1:
		return "yesterday morning"
	default:
		return strconv.FormatInt(ago, 10) + " mornings ago"
	}
}

// morningMenu is the kept mornings to go back to, latest first.
func (s townSession) morningMenu(scene simulation.Scene) []menuChoice {
	today, _ := simulation.DayAndMinute(scene.Tick())
	var out []menuChoice
	for _, c := range numbered(s.currentSave(), morningName) {
		if c.day > today {
			continue
		}
		words := morningWords(c.day, today)
		out = append(out, explained("Go back to "+words, "go back to "+words, "what you're playing now is kept as a copy first"))
	}
	return out
}

// goBack puts the game back to a kept morning.
func (s townSession) goBack(out io.Writer, line string) bool {
	if s.savePath == "" || s.openSlot == nil {
		fmt.Fprintln(out, "This visit isn't being saved, so there's no morning to go back to.")
		return false
	}
	scene, err := s.observe()
	if err != nil {
		fmt.Fprintln(out, "Could not read this game.")
		return false
	}
	if simulation.NoTakeBacks(scene.Difficulty) {
		fmt.Fprintln(out, "There are no take-backs on this level.")
		return false
	}
	save := s.currentSave()
	today, _ := simulation.DayAndMinute(scene.Tick())
	want := strings.TrimPrefix(line, "go back to ")
	var kept []string
	for _, c := range numbered(save, morningName) {
		words := morningWords(c.day, today)
		if c.day > today {
			continue
		}
		if words != want {
			kept = append(kept, "“go back to "+words+"”")
			continue
		}
		earlier, err := storage.ReadTown(c.path, s.scope)
		if err != nil || !sameGame(earlier, s.liveTown()) {
			fmt.Fprintln(out, "That copy belongs to another game, or can't be read.")
			return false
		}
		number := int64(1)
		if before := numbered(s.savePath, wentBackName); len(before) > 0 {
			number = before[0].day + 1
		}
		present := wentBackName + strconv.FormatInt(number, 10)
		if err := storage.GoBack(save, c.path, slotPath(s.savePath, present)); err != nil {
			fmt.Fprintln(out, "Could not go back.", err)
			return false
		}
		prune(s.savePath, wentBackName)
		for _, later := range numbered(save, morningName) {
			if later.day > c.day {
				os.Remove(later.path) // Those mornings haven't happened now.
			}
		}
		fmt.Fprintf(out, "What you were playing is kept as %s. To return to it, type “load slot %s”.\n", present, present)
		return s.continueFrom(out, save, "from "+words)
	}
	if len(kept) == 0 {
		fmt.Fprintln(out, "There's no morning kept yet. A copy is kept each morning, once you're up.")
	} else {
		fmt.Fprintln(out, "That morning isn't kept. You can type "+strings.Join(kept, ", or ")+".")
	}
	return false
}
