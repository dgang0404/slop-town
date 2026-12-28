// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"github.com/dgang0404/slop-town/internal/simulation"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Packs on the new-game screen bring what they need, take away what needs
// them, warn of a clash, and say what two bring together. No pack here is
// known to the code.
func TestPacksFitTogether(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Chdir(t.TempDir())
	for id, more := range map[string]string{
		"soil":       `"dependencies":[]`,
		"farm-tools": `"dependencies":["soil"]`,
		"big-farm":   `"dependencies":["farm-tools"],"goes_with":["snow"]`,
		"snow":       `"dependencies":[],"clashes_with":["desert"]`,
		"desert":     `"dependencies":[],"opens":[{"with":["soil"],"gives":"date palms"}]`,
		"lonely":     `"dependencies":["nowhere"]`,
		"late":       `"dependencies":[],"adult":true,"goes_with":["soil"],"opens":[{"with":["soil"],"gives":"a secret"}]`,
	} {
		dir := filepath.Join("mods", id)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, data := range map[string]string{"manifest.json": `{"manifest_version":1,"content_api":1,"id":"` + id + `","version":1,` + more + `}`, "lists.json": "{}"} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	p := &newGamePicks{businesses: -1}
	label := func(id string) string {
		for _, c := range p.packMenu() {
			if c.value == "pack "+id {
				return c.label
			}
		}
		return ""
	}
	want := func(got string, parts ...string) {
		t.Helper()
		t.Log(got)
		for _, part := range parts {
			if !strings.Contains(got, part) {
				t.Errorf("%q doesn't say %q", got, part)
			}
		}
	}
	want(label("big-farm"), "(not ticked)", "needs soil and farm tools", "goes well with snow")
	want(p.tick("big-farm"), "Big farm is ticked, and so are soil and farm tools, which it needs.")
	if !slices.Equal(p.packs, []string{"soil", "farm-tools", "big-farm"}) {
		t.Fatal(p.packs)
	}
	want(label("desert"), "with soil, date palms")
	want(p.tick("desert"), "Desert is ticked. Together with soil, that brings date palms.")
	want(label("snow"), "doesn't suit desert")
	want(p.tick("snow"), "It doesn't suit desert", "You can still have both")
	want(label("desert"), "doesn't suit snow")
	want(p.tick("soil"), "Soil isn't ticked, and neither are farm tools and big farm, which need it.")
	if !slices.Equal(p.packs, []string{"desert", "snow"}) {
		t.Fatal(p.packs)
	}
	form := p.form(nil)
	for _, f := range form.Fields {
		for _, o := range f.Options {
			if o.Value == "pack big-farm" {
				want(o.Label, "needs soil and farm tools")
			}
		}
	}
	bundle := `{"bundle_version":1,"id":"good-year","name":"A good year","about":"Full barns.","packs":["soil","farm-tools"]}`
	if err := os.WriteFile(filepath.Join("mods", "good-year.bundle.json"), []byte(bundle), 0o644); err != nil {
		t.Fatal(err)
	}
	night := `{"bundle_version":1,"id":"night","name":"Night","about":"A secret.","packs":["late"]}`
	if err := os.WriteFile(filepath.Join("mods", "night.bundle.json"), []byte(night), 0o644); err != nil {
		t.Fatal(err)
	}
	labels := ""
	for _, c := range p.packMenu() {
		labels += c.value + " " + c.label + "\n"
	}
	want(labels, "bundle good-year A good year: Full barns. (soil and farm tools)", "bundle night Night, for adults (not ticked)\n")
	p.packs = []string{"desert"} // Picked already, and kept.
	want(p.tick("bundle good-year"), "A good year: soil and farm tools. Untick any you don't want.")
	if !slices.Equal(p.packs, []string{"desert", "soil", "farm-tools"}) || !p.bundleOptions()[0].Ticked {
		t.Fatal(p.packs, p.bundleOptions())
	}
	want(p.tick("bundle good-year"), "A good year isn't ticked.")
	if !slices.Equal(p.packs, []string{"desert"}) || p.bundleOptions()[0].Ticked {
		t.Fatal(p.packs, p.bundleOptions())
	}
	if got := p.tick("bundle night"); got != adultQuestion || p.asking != "bundle night" || slices.Contains(p.packs, "late") {
		t.Fatal("didn't ask", got, p.asking)
	}
	p.asking, p.packs = "", nil
	want(p.tick("lonely"), "can't be used")
	if slices.Contains(p.packs, "lonely") {
		t.Error("ticked a pack with something missing")
	}
	if got := label("late"); got != "Late, for adults (not ticked)" {
		t.Error("told somebody about an adult pack:", got)
	}
	if err := rememberAdult(); err != nil {
		t.Fatal(err)
	}
	want(label("late"), "goes well with soil", "with soil, a secret")
}

// With speech mods ticked, the player picks how they talk; unticking the pack
// gives it back to the seed.
func TestThePlayerPicksHowTheyTalk(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for id, name := range map[string]string{"dockside": "Dockside", "hill": "Hill country"} {
		dir := filepath.Join("mods", id)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for file, data := range map[string]string{
			"manifest.json": `{"manifest_version":1,"content_api":1,"id":"` + id + `","version":1,"dependencies":[]}`,
			"lists.json":    `{"speech":"` + name + `","voice":{"reply-no-news":"Nowt."}}`,
		} {
			if err := os.WriteFile(filepath.Join(dir, file), []byte(data), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	if len(speechChoices(nil)) != 0 {
		t.Fatal("asked with no speech mod")
	}
	p := &newGamePicks{businesses: -1, packs: []string{"dockside", "hill"}, setup: &simulation.TownSetup{}}
	choices := speechChoices(p.packs)
	if len(choices) != 1 || len(choices[0].options) != 3 {
		t.Fatal(choices)
	}
	if err := choices[0].set(p, "hill"); err != nil || p.speechPick() != "hill" {
		t.Fatal(err, p.speech)
	}
	if err := p.apply(); err != nil || p.setup.Speech != "hill" {
		t.Fatal(err, p.setup.Speech)
	}
	if choices[0].set(p, "nobody") == nil {
		t.Fatal("took a way of talking nobody brought")
	}
	p.packs = []string{"dockside"}
	if got := p.speechPick(); got != "" {
		t.Fatal("kept an unticked pack's", got)
	}
}
