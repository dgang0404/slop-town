// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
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
			fmt.Fprintf(out, "Difficulty: %s. You can keep copies of this save with save as NAME and go back to one later.\n", name)
		}
		if !scene.QuickCommands {
			fmt.Fprintln(out, "Type every command in full: there are no one-letter directions. The arrow-key menu of choices is still there.")
		} else if noTakeBacks {
			fmt.Fprintln(out, "On a kinda level you keep the quick commands.")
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
		copies, err := filepath.Glob(slotPath(s.savePath, "*"))
		if err != nil {
			return true, err
		}
		if len(copies) == 0 {
			fmt.Fprintln(out, "You have no saved copies.")
			return true, nil
		}
		fmt.Fprintln(out, "Your saved copies")
		for _, c := range copies {
			fmt.Fprintln(out, "  "+c)
		}
		return true, nil
	}
	name := strings.TrimSpace(strings.TrimPrefix(line, "save as"))
	if !slotName.MatchString(name) {
		fmt.Fprintln(out, "Name the copy with letters, numbers, - or _, for example save as before-lunch.")
		return true, nil
	}
	dest := slotPath(s.savePath, name)
	switch err := storage.CopySave(s.savePath, dest); {
	case errors.Is(err, storage.ErrSaveExists):
		fmt.Fprintf(out, "There is already a saved copy called %s.\n", name)
	case err != nil:
		fmt.Fprintln(out, "Could not save a copy.", err)
	default:
		fmt.Fprintf(out, "Saved a copy as %s. To go back to this moment later, start with -db %s.\n", dest, dest)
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
		words = append(words, article+n)
	}
	if len(words) == 1 {
		return words[0]
	}
	return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
}
