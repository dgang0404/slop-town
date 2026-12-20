package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

func TestCreepSheet(t *testing.T) {
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	c, err := measureSetup(30).NewCoordinator(scope, 30)
	if err != nil {
		t.Fatal(err)
	}
	level := simulation.Easy
	save := filepath.Join(t.TempDir(), "town-1.sqlite")
	s := townSession{savePath: save, liveTown: c.Town, observe: func() (simulation.Scene, error) {
		scene, err := c.Scene("town/player")
		scene.Difficulty = level
		return scene, err
	}}
	opened := ""
	defer func(was func(string) error) { showSheet = was }(showSheet)
	showSheet = func(path string) error { opened = path; return errors.New("no browser") }
	ask := func(line string) string {
		t.Helper()
		var out bytes.Buffer
		if err := s.creepSheet(&out, line); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	before, _ := s.observe()
	town := c.Town()
	was, _ := json.Marshal(town)
	got := ask("creep sheet")
	page, err := os.ReadFile(opened)
	if err != nil || filepath.Base(opened) != "town-1-creep-sheet.html" || !strings.Contains(got, "open that file") {
		t.Fatal(err, opened, got)
	}
	people := town.Residents()
	if len(people) < 30 || strings.Count(string(page), "<details>") != len(people) {
		t.Fatal(len(people), strings.Count(string(page), "<details>"))
	}
	if strings.Contains(string(page), "town/") {
		t.Fatal("a place is told by its ID")
	}
	children := 0
	for _, id := range people {
		var labels []string
		for _, f := range town.WholePerson(id, before.Tick()) {
			labels = append(labels, f.Label)
		}
		all := strings.Join(labels, "|")
		if !strings.Contains(all, "Nature") || !strings.Contains(all, "Feelings") {
			t.Fatal(id, all)
		}
		if len(town.Entities[id].Parents) > 0 {
			children++
			for _, l := range labels {
				if l == "Love" || l == "Identity" || strings.HasPrefix(l, "Drawn") {
					t.Fatal("a child has no love life", id, all)
				}
			}
		}
	}
	if children == 0 {
		t.Fatal("no children to check")
	}
	name := town.PersonName(people[len(people)-1])
	if got := ask("creep sheet " + strings.ToLower(name)); !strings.HasPrefix(got, name+"\n  Now: ") || strings.Count(got, "Nature") != 1 {
		t.Fatal(got)
	}
	if got := ask("creep sheet me"); !strings.HasPrefix(got, town.PersonName("town/player")) {
		t.Fatal(got)
	}
	if got := ask("creep sheet nobody like that"); !strings.Contains(got, "Nobody in town") {
		t.Fatal(got)
	}
	ask("creep sheet here")
	if after, _ := s.observe(); after.Tick() != before.Tick() || !reflect.DeepEqual(after.Observation, before.Observation) {
		t.Fatal("reading the sheet passed time")
	}
	if now, _ := json.Marshal(c.Town()); !bytes.Equal(was, now) {
		t.Fatal("reading the sheet changed the town")
	}
	for _, hard := range []string{simulation.Hard, "kinda-hard", simulation.SuperHard} {
		level, opened = hard, ""
		if got := ask("creep sheet"); opened != "" || !strings.Contains(got, "easy and medium") {
			t.Fatal(hard, got)
		}
	}
}
