// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"database/sql"
	"encoding/json"
	"github.com/dgang0404/slop-town/internal/simulation"
	"path/filepath"
	"strconv"
	"testing"
)

func TestGeneratedRoomObjectsAcrossRestart(t *testing.T) {
	seen := map[string]bool{}
	entrances := map[string]bool{}
	for _, seed := range []int{0, 1, 2, 42} {
		path := filepath.Join(t.TempDir(), "save.sqlite")
		args := []string{"-difficulty", "easy", "-second-table", "-town", "village", "-seed", strconv.Itoa(seed)}
		playSave(t, path, "quit\n", args...)
		db, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		var data []byte
		if err := db.QueryRow("SELECT bakery FROM timeline_state").Scan(&data); err != nil {
			t.Fatal(err)
		}
		var save struct{ Bakery simulation.Bakery }
		if err := json.Unmarshal(data, &save); err != nil {
			t.Fatal(err)
		}
		objects := save.Bakery.Entities
		for _, legacy := range []string{"bakery/crate", "bakery/spoon"} {
			if _, ok := objects[legacy]; ok {
				t.Fatalf("seed %d generated legacy object %s", seed, legacy)
			}
		}
		if save.Bakery.InteriorKind == "" || save.Bakery.InteriorID == "bakery/bakery" || save.Bakery.InteriorID != "bakery/workplace-1" {
			t.Fatal(seed, "workplace kind and instance", save.Bakery.InteriorKind, save.Bakery.InteriorID)
		}
		if seed == 42 && save.Bakery.InteriorKind != "bakery" {
			t.Fatal("seed 42 base game should keep the bakery")
		}
		entrances[objects["bakery/door"].Name] = true
		holder := objects[save.Bakery.SupplyHolder]
		tool := objects["bakery/object-2"]
		if holder.Kind != simulation.Container || tool.Kind != simulation.Item || tool.Placement.HolderID != save.Bakery.SupplyHolder {
			t.Fatal(seed, holder.Name, tool.Name)
		}
		seen[holder.Name+"/"+tool.Name] = true
		playSave(t, path, "go into the "+save.Bakery.InteriorKind+"\nwalk to the "+holder.Name+"\nopen the "+holder.Name+"\ntake the "+tool.Name+"\nquit\n", args...)
		playSave(t, path, "look\nquit\n", args...)
		if got := readInt(t, db, "SELECT count(*) FROM item WHERE id='bakery/object-2' AND holder_id='bakery/player'"); got != 1 {
			t.Fatal(seed, "generated utensil missing from inventory after restart")
		}
		var location, kind string
		if err := db.QueryRow("SELECT location.id, kind FROM person JOIN location ON location.id = person.location_id AND location.world = person.world AND location.timeline = person.timeline WHERE person.id = 'bakery/player'").Scan(&location, &kind); err != nil {
			t.Fatal(err)
		}
		if location != save.Bakery.InteriorID || kind != save.Bakery.InteriorKind {
			t.Fatal(seed, "player reopened in", location, kind)
		}
		db.Close()
	}
	if len(entrances) < 2 {
		t.Fatal("expected different entrances across seeds", entrances)
	}
	if len(seen) < 2 {
		t.Fatal("all towns generated the same furnishings", seen)
	}
}
