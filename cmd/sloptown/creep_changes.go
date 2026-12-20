// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// What changed on the Creep Sheet since it was last read (owner, 20 December
// 2026). The last reading of each person is kept in a file beside the save,
// never in it, since the town knows nothing of the sheet.

// creepFact is one line of the sheet, with what's different about each part.
type creepFact struct {
	Label string
	Items []creepItem
}

// creepItem is one part, and a note such as “was 3”, “new” or “no longer”.
type creepItem struct{ Text, Note string }

func (i creepItem) String() string {
	if i.Note == "" {
		return i.Text
	}
	return i.Text + " (" + i.Note + ")"
}

// creepReading is someone as the sheet showed them at a time.
type creepReading struct {
	Tick  int64
	Facts []simulation.PersonFact
}

// creepReadings is the last reading of each person, and the one before it.
// No time passes while reading, so looking twice in a minute still compares
// with the earlier time.
type creepReadings struct {
	Seed   int64
	People map[string]creepPast
}

type creepPast struct {
	Name   string
	Last   creepReading
	Before *creepReading `json:",omitempty"`
}

func creepSeenPath(save string) string {
	return strings.TrimSuffix(creepPath(save), ".html") + "-last.json"
}

// readCreepReadings is empty when there are none, or they're another town's.
func readCreepReadings(path string, seed int64) creepReadings {
	none := creepReadings{Seed: seed, People: map[string]creepPast{}}
	data, err := os.ReadFile(path)
	if err != nil {
		return none
	}
	var r creepReadings
	if json.Unmarshal(data, &r) != nil || r.Seed != seed || r.People == nil {
		return none
	}
	return r
}

// save writes beside the old file first, so a stop halfway loses nothing.
func (r creepReadings) save(path string) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".new", data, 0600); err != nil {
		return err
	}
	return os.Rename(path+".new", filepath.Clean(path))
}

// read is one person now, compared with the last time, which this becomes.
func (r creepReadings) read(town *simulation.Town, id string, tick int64) creepPerson {
	name, facts := town.PersonName(id), town.WholePerson(id, tick)
	past, known := r.People[id]
	if known && (past.Name != name || past.Last.Tick > tick) {
		past, known = creepPast{}, false // Someone else's, or the game was started over.
	}
	if known && past.Last.Tick < tick {
		last := past.Last
		past.Before = &last
	}
	past.Name, past.Last = name, creepReading{tick, facts}
	r.People[id] = past
	if past.Before == nil {
		return plainCreep(name, facts)
	}
	return comparedCreep(name, facts, *past.Before)
}

func plainCreep(name string, facts []simulation.PersonFact) creepPerson {
	p := creepPerson{Name: name}
	for _, f := range facts {
		line := creepFact{Label: f.Label}
		for _, item := range f.Items {
			line.Items = append(line.Items, creepItem{Text: item})
		}
		p.Facts = append(p.Facts, line)
	}
	return p
}

// creepNumber finds the first number in a part: “mood +2, from -3 to +3”.
var creepNumber = regexp.MustCompile(`[+-]?\d+`)

// creepParts splits a part round its number. The words are what it's about.
func creepParts(label, item string) (about, number string) {
	switch label {
	case "Now", "Home", "Work", "Notebook", "Keeps in mind":
		return item, "" // A number there is part of the words.
	}
	at := creepNumber.FindStringIndex(item)
	if at == nil {
		return item, ""
	}
	return item[:at[0]] + "#" + item[at[1]:], item[at[0]:at[1]]
}

// fromNothing reports whether a part left off the line stands at 0.
func fromNothing(label string) bool {
	return strings.Contains(label, "out of 10") || strings.Contains(label, "from -") || strings.Contains(label, "with skill")
}

func comparedCreep(name string, facts []simulation.PersonFact, before creepReading) creepPerson {
	p := plainCreep(name, facts)
	p.Since = creepClock(before.Tick)
	was := map[string][]string{}
	var gone []string // Lines that aren't there at all now.
	for _, f := range before.Facts {
		was[f.Label] = f.Items
		gone = append(gone, f.Label)
	}
	compare := func(line *creepFact) {
		old := map[string]string{}
		for _, item := range was[line.Label] {
			about, number := creepParts(line.Label, item)
			old[about] = number
		}
		now := map[string]bool{}
		for i := range line.Items {
			item := &line.Items[i]
			about, number := creepParts(line.Label, item.Text)
			now[about] = true
			switch had, ok := old[about]; {
			case ok && had != number:
				item.Note = "was " + had
			case !ok && number != "" && fromNothing(line.Label):
				item.Note = "was 0"
			case !ok:
				item.Note = "new"
			}
			if item.Note != "" {
				p.Changes++
			}
		}
		if line.Label == "Notebook" {
			return // Old pages are cut as new ones come. That's no news.
		}
		for _, item := range was[line.Label] {
			about, number := creepParts(line.Label, item)
			if now[about] {
				continue
			}
			left := creepItem{item, "no longer"}
			if number != "" && fromNothing(line.Label) {
				left = creepItem{strings.Replace(about, "#", "0", 1), "was " + number}
			}
			line.Items = append(line.Items, left)
			p.Changes++
		}
	}
	for i := range p.Facts {
		compare(&p.Facts[i])
		delete(was, p.Facts[i].Label)
	}
	for _, label := range gone {
		if _, left := was[label]; left {
			line := creepFact{Label: label}
			if compare(&line); len(line.Items) > 0 {
				p.Facts = append(p.Facts, line)
			}
		}
	}
	return p
}

// shortCreep is the first few of a long line, and whatever changed in the rest.
func shortCreep(items []creepItem) (kept []creepItem, left int) {
	for i, item := range items {
		if i < 5 || item.Note != "" && len(kept) < 10 {
			kept = append(kept, item)
		}
	}
	return kept, len(items) - len(kept)
}

func creepClock(tick int64) string {
	day, minute := simulation.DayAndMinute(tick)
	return fmt.Sprintf("day %d, %d:%02d", day, minute/60, minute%60)
}
