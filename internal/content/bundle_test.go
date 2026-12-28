// SPDX-License-Identifier: GPL-3.0-or-later
package content

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBundles(t *testing.T) {
	t.Chdir(t.TempDir())
	write := func(name, data string) {
		t.Helper()
		path := filepath.Join("mods", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for id, more := range map[string]string{"soil": `"dependencies":[]`, "farm": `"dependencies":["soil"]`, "snow": `"dependencies":[],"clashes_with":["farm"]`} {
		write(id+"/manifest.json", `{"manifest_version":1,"content_api":1,"id":"`+id+`","version":1,`+more+`}`)
		write(id+"/lists.json", "{}")
	}
	bundle := func(id, packs string) string {
		return `{"bundle_version":1,"id":"` + id + `","name":"A name","about":"A line.","packs":[` + packs + `]}`
	}
	write("good-year.bundle.json", bundle("good-year", `"soil","farm"`))
	write("backwards.bundle.json", bundle("backwards", `"farm","soil"`))
	write("cold-farm.bundle.json", bundle("cold-farm", `"soil","farm","snow"`))
	write("gone.bundle.json", bundle("gone", `"nowhere"`))
	write("soil.bundle.json", bundle("other", `"farm"`)) // Not in a file of its own name.

	for id, wrong := range map[string]string{"good-year": "", "backwards": `needs "soil" before it`, "cold-farm": "don't suit", "gone": `no pack "nowhere"`} {
		b, _, ok := FindBundle(id)
		if !ok {
			t.Fatal("no bundle", id)
		}
		if err := CheckBundle(b); wrong == "" && err != nil || wrong != "" && (err == nil || !strings.Contains(err.Error(), wrong)) {
			t.Error(id, err)
		}
	}
	if got := Bundles(); len(got) != 4 {
		t.Error(got)
	}
	// Choosing one is choosing its packs, once each, whatever else is chosen.
	for _, names := range [][]string{{"good-year"}, {"good-year", "farm"}, {"soil", "good-year"}} {
		dirs, err := Resolve(names)
		if err != nil || len(dirs) != 2 {
			t.Error(names, dirs, err)
		}
	}
	if _, err := Resolve([]string{"soil", "soil"}); err == nil {
		t.Error("the same pack twice")
	}
	for _, bad := range []string{`{}`, bundle("Bad", `"soil"`), bundle("a", ``), bundle("a", `"a"`), bundle("a", `"soil","soil"`), bundle("a", `"soil"`) + "{}", strings.Replace(bundle("a", `"soil"`), `"name"`, `"script"`, 1)} {
		if _, err := ParseBundle([]byte(bad)); err == nil {
			t.Error("took", bad)
		}
	}
	path, err := ScaffoldBundle("mods", "mine")
	if err != nil {
		t.Fatal(err)
	}
	if b, err := ReadBundle(path); err != nil || !slices.Equal(b.Packs, []string{"magic"}) {
		t.Error(b, err)
	}
	if _, err := ScaffoldBundle("mods", "mine"); err == nil {
		t.Error("wrote over a bundle")
	}
}
