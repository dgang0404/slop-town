// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

// The Creep Sheet shows what nobody in town could know: everyone's nature,
// shadow sides, feelings and notebook (owner, 19 December 2026). It's a
// developer tool that easy and medium also have in play. Reading it takes no
// time in town, and the character learns nothing from it.

//go:embed creep_sheet.html.tmpl
var creepTemplate string

var creepPage = template.Must(template.New("creep").Parse(creepTemplate))

// showSheet opens the finished page. Tests put their own in its place.
var showSheet = openBrowser

const creepHelp = "Type creep sheet for the whole town on a page of its own, creep sheet here for everyone you can see, or creep sheet and a name for one person."

type creepPerson struct {
	Name    string
	Facts   []creepFact
	Since   string // When it was last read, if it was.
	Changes int
}

// creepAllowed reports whether a level has the Creep Sheet: easy and medium.
func creepAllowed(level string) bool {
	level = simulation.LevelName(level)
	return level == "" || level == simulation.Easy || level == simulation.Medium
}

func wholeTown(town *simulation.Town, tick int64) []creepPerson {
	var people []creepPerson
	for _, id := range town.Residents() {
		people = append(people, plainCreep(town.PersonName(id), town.WholePerson(id, tick)))
	}
	return people
}

// writeCreepText tells one person in a line for each thing known. A short
// sheet keeps to a handful of each.
func writeCreepText(out io.Writer, p creepPerson, short bool) {
	fmt.Fprintf(out, "%s\n", p.Name)
	switch {
	case p.Since != "" && p.Changes == 0:
		fmt.Fprintf(out, "  Nothing has changed since %s.\n", p.Since)
	case p.Since != "":
		fmt.Fprintf(out, "  Changes are in brackets, since %s.\n", p.Since)
	}
	for _, f := range p.Facts {
		kept, left := f.Items, 0
		if short && len(kept) > 10 { // The seven shadow sides and the abilities stay whole.
			kept, left = shortCreep(kept)
		}
		more := ""
		if left > 0 {
			more = fmt.Sprintf(", and %d more", left)
		}
		var items []string
		for _, item := range kept {
			items = append(items, item.String())
		}
		if f.Label == "Notebook" {
			fmt.Fprintf(out, "  %s:\n    %s\n", f.Label, strings.Join(items, "\n    "))
			if more != "" {
				fmt.Fprintf(out, "    And %d older.\n", left)
			}
			continue
		}
		fmt.Fprintf(out, "  %s: %s%s.\n", f.Label, strings.Join(items, ", "), more)
	}
}

// creepSheet answers the command in play.
func (s townSession) creepSheet(out io.Writer, line string) error {
	scene, err := s.observe()
	if err != nil {
		return err
	}
	if !creepAllowed(scene.Difficulty) {
		fmt.Fprintln(out, "The Creep Sheet is for easy and medium.")
		return nil
	}
	town := sessionTown(s)
	if town == nil {
		fmt.Fprintln(out, "There's no town to read yet.")
		return nil
	}
	tick := scene.Tick()
	seenPath := creepSeenPath(s.currentSave())
	readings := readCreepReadings(seenPath, town.Seed)
	keep := func() {
		if err := readings.save(seenPath); err != nil {
			fmt.Fprintln(out, "This reading couldn't be kept to compare with next time.", err)
		}
	}
	which := strings.TrimSpace(strings.TrimPrefix(line, "creep sheet"))
	if which == "" {
		var people []creepPerson
		since, changed := "", 0
		for _, id := range town.Residents() {
			p := readings.read(town, id, tick)
			if people = append(people, p); p.Since != "" {
				since = p.Since
			}
			if p.Changes > 0 {
				changed++
			}
		}
		path, err := saveCreepPage(creepPath(s.currentSave()), people, s.clock)
		if err != nil {
			fmt.Fprintln(out, "Could not save the Creep Sheet.", err)
			return nil
		}
		keep()
		fmt.Fprintf(out, "The Creep Sheet has all %d people in town. It's a page of its own, saved as %s. No time has passed.\n", len(people), path)
		if since != "" {
			fmt.Fprintf(out, "Something has changed for %d of them since you last read it. It's marked on the page: search for the word changed to see only them.\n", changed)
		}
		if showSheet(path) != nil {
			fmt.Fprintln(out, "It couldn't be opened from here: open that file in a browser.")
		}
		fmt.Fprintln(out, creepHelp)
		return nil
	}
	var found []string
	if which == "here" {
		everyone := town.Residents()
		for _, t := range scene.Observation.Targets {
			if t.Ref != scene.ObserverID && slices.Contains(everyone, t.Ref) {
				found = append(found, t.Ref)
			}
		}
		if len(found) == 0 {
			fmt.Fprintln(out, "You can't see anyone from here.")
			return nil
		}
	} else if found = peopleNamed(town, which); len(found) == 0 {
		fmt.Fprintf(out, "Nobody in town is called %s. %s\n", which, creepHelp)
		return nil
	} else if len(found) > 1 {
		var names []string
		for _, id := range found {
			names = append(names, town.PersonName(id))
		}
		fmt.Fprintf(out, "Which one: %s?\n", strings.Join(names, ", "))
		return nil
	}
	for i, id := range found {
		if i > 0 {
			fmt.Fprintln(out)
		}
		writeCreepText(out, readings.read(town, id, tick), true)
	}
	keep()
	return nil
}

// peopleNamed is whoever a typed name fits: the whole name, or part of one.
func peopleNamed(town *simulation.Town, typed string) []string {
	typed = strings.ToLower(strings.TrimSpace(typed))
	var part []string
	for _, id := range town.Residents() {
		name := strings.ToLower(town.PersonName(id))
		if name == typed || id == typed || (typed == "me" || typed == "myself") && strings.HasSuffix(id, "/player") {
			return []string{id}
		}
		if slices.Contains(strings.Fields(name), typed) {
			part = append(part, id)
		}
	}
	return part
}

// creepPath keeps one sheet beside each save. A new one takes its place.
func creepPath(save string) string {
	if save == "" {
		return "creep-sheet.html"
	}
	return strings.TrimSuffix(save, filepath.Ext(save)) + "-creep-sheet.html"
}

func saveCreepPage(path string, people []creepPerson, clock *clockSetting) (string, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	var page strings.Builder
	if err := creepPage.Execute(&page, people); err != nil {
		return "", err
	}
	return path, os.WriteFile(path, []byte(clock.words(page.String())), 0600) // Its times as the player has them (clock.go).
}

// runCreep is the developer's way in: any save, at any level, as text to
// search or as the page.
func runCreep(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sloptown creep", flag.ContinueOnError)
	flags.SetOutput(stderr)
	path := flags.String("db", "", "existing SQLite save")
	world := flags.String("world", "town", "saved world")
	timeline := flags.String("timeline", "main", "saved timeline")
	name := flags.String("name", "", "only this person, by name or ID")
	page := flags.Bool("html", false, "write the page instead of text")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	scope := simulation.Scope{WorldID: *world, TimelineID: *timeline}
	if flags.NArg() != 0 || *path == "" || !scope.Valid() {
		flags.Usage()
		return 2
	}
	town, tick, err := storage.ReadTownAt(*path, scope)
	if err == nil && town == nil {
		err = errors.New("no town in that save")
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	people := wholeTown(town, tick)
	if *name != "" {
		people = nil
		for _, id := range peopleNamed(town, *name) {
			people = append(people, plainCreep(town.PersonName(id), town.WholePerson(id, tick)))
		}
		if len(people) == 0 {
			fmt.Fprintf(stderr, "nobody in town is called %s\n", *name)
			return 1
		}
	}
	if *page {
		if err := creepPage.Execute(stdout, people); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}
	for _, p := range people {
		writeCreepText(stdout, p, false)
		fmt.Fprintln(stdout)
	}
	return 0
}
