// SPDX-License-Identifier: GPL-3.0-or-later
package view

import (
	"database/sql"
	"encoding/json"
	"io/fs"
	"regexp"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

// TestThingsGetTheirPictures: every picture the naming rules use is in the
// bundle, every rule's words are read, and the trees, bushes and flowers of
// any climate don't all look alike.
func TestThingsGetTheirPictures(t *testing.T) {
	data, err := bundled.ReadFile("assets/tileset.json")
	if err != nil {
		t.Fatal(err)
	}
	type rule struct {
		Is           string
		Image, Color []string
		Evergreen    bool
	}
	var set struct {
		Directory string
		Tiles     map[string]struct{ Image, Color string }
		Named     map[string][]rule
		Bare      struct {
			Climates []string
			Image    string
		}
	}
	if err := json.Unmarshal(data, &set); err != nil {
		t.Fatal(err)
	}
	fits := map[string]*regexp.Regexp{}
	images := []string{set.Bare.Image}
	for key, rules := range set.Named {
		if _, ok := set.Tiles[key]; !ok {
			t.Error("rules for a tile that isn't there:", key)
		}
		for _, r := range rules {
			images = append(images, r.Image...)
			if len(r.Image)+len(r.Color) == 0 {
				t.Error(key, r.Is, "changes nothing")
			}
			fits[r.Is] = regexp.MustCompile(`(^|[^a-z])(` + r.Is + `)(s|es)?($|[^a-z])`) // As view.js reads it.
		}
	}
	for _, image := range images {
		if _, err := fs.Stat(bundled, set.Directory+image); err != nil {
			t.Error(err)
		}
	}
	drawn := func(key, name string) (image, color string) {
		name = strings.ReplaceAll(strings.ToLower(name), "_", " ")
		for _, r := range set.Named[key] {
			if r.Is != "" && !fits[r.Is].MatchString(name) {
				continue
			}
			if image == "" && len(r.Image) > 0 {
				image = r.Image[0]
			}
			if color == "" && len(r.Color) > 0 {
				color = r.Color[0]
			}
		}
		return image, color
	}
	for _, tc := range [][3]string{
		{"plant.tree", "Scots pine", "0-1.png"}, {"plant.tree", "coconut palm", "7-2.png"}, {"plant.tree", "Joshua tree", "7-1.png"},
		{"plant.tree", "blue spruce", "1-1.png"}, {"plant.tree", "weeping willow", "2-2.png"}, {"plant.tree", "silver birch", "3-1.png"}, {"plant.tree", "oak", "4-2.png"},
		{"plant.bush", "prickly pear", "6-1.png"}, {"plant.bush", "beech hedge", "12-6.png"}, {"plant.flowers", "row of sunflowers", "17-6.png"}, {"plant.flowers", "patch of ferns", "0-2.png"},
		{"item", "sheet of glass", "22-3.png"}, {"item", "log", "13-14.png"}, {"item", "block of stone", "5-2.png"}, {"item", "potter's wheel", ""}, {"item", "bag of apples", "45-4.png"}, {"item", "pickaxe", "43-5.png"}, {"bench.station", "potter's_wheel", "15-11.png"}, {"bench.seat", "settee", "14-9.png"},
	} {
		if image, _ := drawn(tc[0], tc[1]); image != tc[2] {
			t.Errorf("%s is drawn as %q, not %q", tc[1], image, tc[2])
		}
	}

	db, err := sql.Open("sqlite", "file:../storage/lexicon/words.sqlite3?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, climate := range []string{"cold", "temperate", "hot", "dry", "wet"} {
		for kind, least := range map[string]int{"tree": 5, "bush": 8, "flowers": 6} {
			rows, err := db.Query(`SELECT DISTINCT word FROM slot_word WHERE list = ? AND json_extract(tags, '$.climate') LIKE ?`, "scenery-"+kind, "%"+climate+"%")
			if err != nil {
				t.Fatal(err)
			}
			looks, all := map[string][]string{}, 0
			for rows.Next() {
				var name string
				if err := rows.Scan(&name); err != nil {
					t.Fatal(err)
				}
				image, color := drawn("plant."+kind, name)
				looks[image+" "+color] = append(looks[image+" "+color], name)
				all++
			}
			if err := rows.Close(); err != nil {
				t.Fatal(err)
			}
			t.Log(climate, kind, all, "names,", len(looks), "looks")
			if len(looks) < least {
				t.Error(climate, kind, "has only", looks)
			}
		}
	}
}
