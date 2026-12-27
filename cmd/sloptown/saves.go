// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

var slotName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)

// slotPath names a copy of the save next to it: town.sqlite becomes town-NAME.sqlite.
func slotPath(save, name string) string {
	ext := filepath.Ext(save)
	return strings.TrimSuffix(save, ext) + "-" + name + ext
}

// saveCommand handles the commands about difficulty and save slots. None of
// them takes game time.
func (s townSession) saveCommand(out io.Writer, line string) (bool, error) {
	if line != "difficulty" && line != "saves" && !strings.HasPrefix(line, "save as") {
		return false, nil
	}
	scene, err := s.observe()
	if err != nil {
		return true, err
	}
	level := scene.Difficulty
	noTakeBacks := simulation.NoTakeBacks(level)
	switch {
	case line == "difficulty":
		name := strings.ReplaceAll(level, "-", " ")
		if scene.QuickCommands && noTakeBacks {
			name = "kinda " + name
		}
		if seconds := simulation.ResponseSeconds(level); seconds > 0 {
			fmt.Fprintf(out, "Difficulty: %s. There are no take-backs: this save is the only one, and every visit carries it on. You have %d seconds to answer each prompt, or you wait.\n", name, seconds)
		} else if noTakeBacks {
			fmt.Fprintf(out, "Difficulty: %s. There are no take-backs: this save is the only one, and every visit carries it on.\n", name)
		} else {
			fmt.Fprintf(out, "Difficulty: %s. You can keep copies of this save with save as NAME and go back to one later. A copy is kept each morning too: type “how to play going back”.\n", name)
		}
		if !scene.QuickCommands {
			fmt.Fprintln(out, "On the page there's no action menu beside the map: the terminal is the menu. A click on the map still puts what you can do into the command box.")
		} else if noTakeBacks {
			fmt.Fprintln(out, "On a kinda level you keep the action menu beside the map.")
		}
		if len(scene.Mods) > 0 {
			var mods []string
			for _, m := range scene.Mods {
				mods = append(mods, fmt.Sprintf("%s (version %d)", m.ID, m.Version))
			}
			fmt.Fprintf(out, "Made with content packs: %s.\n", strings.Join(mods, ", "))
		}
		if len(scene.Businesses) > 0 {
			defer fmt.Fprintf(out, "Besides the %s, the town has %s.\n", strings.TrimPrefix(workplaceCommand("the workplace", scene.Workplace), "the "), listWords(scene.Businesses))
		}
		if scene.Town != "" {
			if scene.Street != "" {
				fmt.Fprintf(out, "Your town: %s, with %d residents, on %s.\n", townName(scene.Town), scene.Population, scene.Street)
			} else {
				fmt.Fprintf(out, "Your town: %s, with %d residents.\n", townName(scene.Town), scene.Population)
			}
		}
		if scene.HomeStory != "" {
			fmt.Fprintln(out, scene.HomeStory)
		}
		return true, nil
	case noTakeBacks:
		fmt.Fprintf(out, "On %s there are no take-backs, so you can't keep copies of this save.\n", strings.ReplaceAll(level, "-", " "))
		return true, nil
	case s.savePath == "":
		fmt.Fprintln(out, "This visit isn't being saved. Start with -db PATH to keep a save you can copy.")
		return true, nil
	case line == "saves":
		copies, err := s.slots()
		if err != nil {
			return true, err
		}
		for _, m := range s.morningMenu(scene) {
			fmt.Fprintln(out, "  “"+m.value+"”")
		}
		if len(copies) == 0 {
			fmt.Fprintln(out, "You have no saved copies.")
			return true, nil
		}
		fmt.Fprintln(out, "Your saved copies")
		for _, c := range copies {
			fmt.Fprintln(out, "  “load slot "+c+"”"+noteMark+slotPath(s.savePath, c))
		}
		return true, nil
	}
	name := strings.TrimSpace(strings.TrimPrefix(line, "save as"))
	if !slotName.MatchString(name) {
		fmt.Fprintln(out, "Name the copy with letters, numbers, - or _, for example save as before-lunch.")
		return true, nil
	}
	dest := slotPath(s.savePath, name)
	switch err := storage.CopySave(s.currentSave(), dest); {
	case errors.Is(err, storage.ErrSaveExists):
		fmt.Fprintf(out, "There is already a saved copy called %s.\n", name)
	case err != nil:
		fmt.Fprintln(out, "Could not save a copy.", err)
	default:
		fmt.Fprintf(out, "Saved a copy as %s. To go back to this moment later, type “load slot %s”, or start with -db %s.\n", dest, name, dest)
	}
	return true, nil
}

// townName is how the size of town the player chose reads.
func townName(size string) string {
	switch size {
	case simulation.TownVillage:
		return "a village"
	case simulation.TownTown:
		return "a town"
	case simulation.TownLarge:
		return "a large town"
	case simulation.TownCity:
		return "a city"
	}
	return "a town of your own size"
}

// listWords joins names as a sentence would: “a bookshop, a tea room and a library”.
func listWords(names []string) string {
	var words []string
	for _, n := range names {
		article := "a "
		if strings.ContainsRune("aeiou", rune(n[0])) {
			article = "an "
		}
		if n == "allotments" {
			article = "" // The one place that's always several.
		}
		words = append(words, article+n)
	}
	if len(words) == 1 {
		return words[0]
	}
	return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
}

func (s townSession) currentSave() string {
	if s.activeSave != nil {
		return *s.activeSave
	}
	return s.savePath
}

// A copy keeps the original stem even when saved from another slot.
// Treat punctuation in the directory and stem literally.
func (s townSession) slots() ([]string, error) {
	entries, err := os.ReadDir(filepath.Dir(s.savePath))
	if err != nil {
		return nil, err
	}
	base := filepath.Base(s.savePath)
	ext := filepath.Ext(base)
	prefix := strings.TrimSuffix(base, ext) + "-"
	var names []string
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		name, ok := strings.CutPrefix(entry.Name(), prefix)
		if !ok {
			continue
		}
		name, ok = strings.CutSuffix(name, ext)
		if ext == "" && (name == "wal" || name == "journal" || name == "shm") {
			continue
		}
		if ok && !isMorning(name) && slotName.MatchString(name) && strings.ToLower(name) == name {
			names = append(names, name)
		}
	}
	return names, nil
}

func (s townSession) slotMenu(scene simulation.Scene) []menuChoice {
	if s.savePath == "" || simulation.NoTakeBacks(scene.Difficulty) {
		return nil
	}
	names, err := s.slots()
	if err != nil {
		return []menuChoice{{label: "List saved copies", value: "saves"}}
	}
	next := 1
	for slices.Contains(names, "slot-"+strconv.Itoa(next)) {
		next++
	}
	name := "slot-" + strconv.Itoa(next)
	out := append(s.morningMenu(scene), []menuChoice{explained("Save a new copy as "+name, "save as "+name, "to come back to this moment later"), {label: "Save a copy under a name…" + noteMark + "you type the name", value: "save as ", ask: "A name for the copy"}, explained("List saved copies", "saves", "what you've kept"), explained("How do I go back?", "how to play going back", "copies, mornings, and loading a game")}...)
	if s.currentSave() != s.savePath {
		out = append(out, explained("Continue the original save", "load original", "leave this copy and go back to the main game"))
	}
	for _, name := range names {
		if slotPath(s.savePath, name) != s.currentSave() {
			out = append(out, menuChoice{label: "Continue " + name, value: "load slot " + name})
		}
	}
	return append(out, s.deleteCopyMenu(names)...)
}

func (s townSession) loadSlot(out io.Writer, line string) bool {
	if s.savePath == "" || s.openSlot == nil {
		fmt.Fprintln(out, "There is no save open.")
		return false
	}
	current, err := s.observe()
	if err != nil {
		fmt.Fprintln(out, "Could not read this game.")
		return false
	}
	if simulation.NoTakeBacks(current.Difficulty) {
		fmt.Fprintln(out, "There are no take-backs on this level.")
		return false
	}
	dest := s.savePath
	name := "the original save"
	if line != "load original" {
		name = strings.TrimPrefix(line, "load slot ")
		names, err := s.slots()
		if err != nil || !slices.Contains(names, name) {
			fmt.Fprintln(out, "No such saved copy.")
			return false
		}
		dest = slotPath(s.savePath, name)
	}
	return s.continueFrom(out, dest, name)
}

// continueFrom plays on from a save: a copy, the original, or this one gone
// back to an earlier morning (mornings.go).
func (s townSession) continueFrom(out io.Writer, dest, name string) bool {
	scene, err := s.openSlot(dest)
	if err != nil {
		fmt.Fprintln(out, "Could not open that save.", err)
		return false
	}
	if s.waits != nil {
		*s.waits = waitLeft{}
	}
	if n := s.narrator; n != nil {
		if n.notices != nil {
			*n.notices = walkNotices{interactive: n.notices.interactive}
		}
		*n = turnNarrator{style: n.style, pretty: n.pretty, bold: n.bold, animate: n.animate, autoplay: n.autoplay, notices: n.notices, town: sessionTown(s)}
	}
	if s.refreshMap != nil {
		s.refreshMap()
	}
	fmt.Fprintln(out, "Continuing "+name+".")
	s.showScene(out, scene)
	s.showGameWindow(out, false)
	return true
}
