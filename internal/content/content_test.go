// SPDX-License-Identifier: GPL-3.0-or-later
package content

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// writePack makes a pack directory with a manifest and, if given, lists.
func writePack(t *testing.T, root, id string, deps []string, lists string) string {
	t.Helper()
	dir := filepath.Join(root, id)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	quoted := make([]string, len(deps))
	for i, d := range deps {
		quoted[i] = `"` + d + `"`
	}
	manifest := fmt.Sprintf(`{"manifest_version":1,"content_api":1,"id":%q,"version":1,"dependencies":[%s]}`, id, strings.Join(quoted, ","))
	if err := os.WriteFile(filepath.Join(dir, manifestFile), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if lists != "" {
		if err := os.WriteFile(filepath.Join(dir, listsFile), []byte(lists), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// The bundled example pack reads and composes.
func TestTheExamplePack(t *testing.T) {
	c, err := Compose([]string{filepath.Join("..", "..", "content", "example-lists")})
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Packs) != 1 || c.Packs[0].ID != "example-lists" || c.QuestWants[0].Item != "recipe book" || c.Keepsakes[len(c.Keepsakes)-1].ID != "brass-spyglass" {
		t.Fatal(c)
	}
	// A pack with no lists, like the smoke pack, leaves the base lists.
	if c, err := Compose([]string{filepath.Join("..", "..", "content", "smoke")}); err != nil || len(c.Packs) != 1 || c.QuestWants[0].Item != "wooden spoon" {
		t.Fatal(c, err)
	}
}

// Packs come after what they depend on, and otherwise in ID order; every
// dependency must be chosen, and none may go round in a circle.
func TestLoadOrdersPacks(t *testing.T) {
	root := t.TempDir()
	base := writePack(t, root, "zed-base", nil, "")
	addon := writePack(t, root, "addon", []string{"zed-base"}, "")
	other := writePack(t, root, "middle", nil, "")
	packs, err := Load([]string{addon, other, base})
	if err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, p := range packs {
		order = append(order, p.Ref.ID)
	}
	if strings.Join(order, " ") != "zed-base addon middle" {
		t.Fatal(order)
	}
	if _, err := Load([]string{addon}); err == nil || !strings.Contains(err.Error(), "isn't chosen") {
		t.Fatal("a missing dependency was accepted", err)
	}
	a := writePack(t, root, "loop-a", []string{"loop-b"}, "")
	b := writePack(t, root, "loop-b", []string{"loop-a"}, "")
	if _, err := Load([]string{a, b}); err == nil || !strings.Contains(err.Error(), "depend on each other") {
		t.Fatal("a cycle was accepted", err)
	}
	if _, err := Load([]string{base, base}); err == nil {
		t.Fatal("the same pack twice was accepted")
	}
}

// lists.json is strict: one object, known lists and fields only.
func TestListsAreStrict(t *testing.T) {
	const good = `{"keepsakes":{"entries":[{"id":"bell","name":"little bell","use":"You ring the little bell and hear yourself."}]}}`
	root := t.TempDir()
	if _, err := Compose([]string{writePack(t, root, "good", nil, good)}); err != nil {
		t.Fatal(err)
	}
	// A pack can add names for the townsfolk.
	if c, err := Compose([]string{writePack(t, root, "names", nil, `{"given_names":{"entries":[{"id":"ada","name":"Ada"}]},"family_names":{"mode":"replace","entries":[{"id":"stone","name":"Stone"}]}}`)}); err != nil ||
		c.GivenNames[len(c.GivenNames)-1].Name != "Ada" || len(c.FamilyNames) != 1 {
		t.Fatal(c, err)
	}
	if c, err := Compose([]string{writePack(t, root, "lanes", nil, `{"street_names":{"entries":[{"id":"gin-lane","name":"Gin Lane"}]}}`)}); err != nil ||
		c.StreetNames[len(c.StreetNames)-1].Name != "Gin Lane" {
		t.Fatal(c, err)
	}
	if c, err := Compose([]string{writePack(t, root, "forge", nil, `{"businesses":{"entries":[{"id":"forge","name":"forge","job":"smith","opens":7,"closes":15}]}}`)}); err != nil ||
		c.Businesses[len(c.Businesses)-1].Job != "smith" {
		t.Fatal(c, err)
	}
	if c, err := Compose([]string{writePack(t, root, "wares", nil, `{"wares":{"entries":[{"id":"anvil","kind":"forge","name":"anvil","least":8,"most":12,"use":"useful"}]}}`)}); err != nil ||
		len(c.Wares) != 1 || c.Wares[0].Name != "anvil" {
		t.Fatal(c, err)
	}
	// A pack can switch on a mod-only theme.
	if c, err := Compose([]string{writePack(t, root, "grim", nil, `{"themes":["death"]}`)}); err != nil || len(c.Themes) != 1 || c.Themes[0] != "death" {
		t.Fatal(c, err)
	}
	for name, lists := range map[string]string{
		"unknown list":  `{"spells":{"entries":[]}}`,
		"unknown field": `{"keepsakes":{"entries":[{"id":"bell","name":"bell","use":"You ring it.","colour":"gold"}]}}`,
		"trailing data": good + `{}`,
		"not an object": `[]`,
		"bad entry":     `{"keepsakes":{"entries":[{"id":"Bell","name":"bell","use":"You ring it."}]}}`,
		"unknown theme": `{"themes":["dragons"]}`,
		"bad ware":      `{"wares":{"entries":[{"id":"anvil","kind":"forge","name":"anvil","least":0,"most":12}]}}`,
	} {
		if _, err := Compose([]string{writePack(t, root, "bad-"+strings.ReplaceAll(name, " ", "-"), nil, lists)}); err == nil {
			t.Fatal(name, "was accepted")
		}
	}
}

// Pack files must be regular files of a limited size inside the pack.
func TestPackFilesAreChecked(t *testing.T) {
	root := t.TempDir()
	big := writePack(t, root, "big", nil, `{"keepsakes":{"entries":[]}}`+string(bytes.Repeat([]byte{' '}, listsLimit)))
	if _, _, err := ReadPack(big); err == nil || !strings.Contains(err.Error(), "KiB") {
		t.Fatal("an oversize lists file was accepted", err)
	}
	linked := writePack(t, root, "linked", nil, "")
	target := filepath.Join(root, "outside.json")
	if err := os.WriteFile(target, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(linked, listsFile)); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, _, err := ReadPack(linked); err == nil {
		t.Fatal("a linked lists file was accepted")
	}
}

// useSearchDirs points the pack search at test directories for one test.
func useSearchDirs(t *testing.T, dirs ...string) {
	t.Helper()
	old := SearchDirs
	SearchDirs = dirs
	t.Cleanup(func() { SearchDirs = old })
}

// A pack named by ID is found in mods/ before content/, and the packs it
// depends on come with it, so stacking packs needs only the ones wanted.
func TestFindAndStackPacks(t *testing.T) {
	mods, bundled := t.TempDir(), t.TempDir()
	useSearchDirs(t, mods, bundled)
	writePack(t, bundled, "base-rules", nil, `{"keepsakes":{"entries":[{"id":"bell","name":"little bell","use":"You ring it and hear yourself."}]}}`)
	writePack(t, mods, "extra", []string{"base-rules"}, `{"keepsakes":{"mode":"change","entries":[{"id":"bell","name":"silver bell","use":"You ring it and hear yourself."}]}}`)
	writePack(t, mods, "names", nil, `{"given_names":{"entries":[{"id":"ada","name":"Ada"}]}}`)
	if dir, err := Find("extra"); err != nil || dir != filepath.Join(mods, "extra") {
		t.Fatal(dir, err)
	}
	dirs, err := Resolve([]string{"extra", "names"})
	if err != nil || len(dirs) != 3 {
		t.Fatal(dirs, err)
	}
	c, err := Compose(dirs)
	if err != nil {
		t.Fatal(err)
	}
	if c.Keepsakes[len(c.Keepsakes)-1].Name != "silver bell" || c.GivenNames[len(c.GivenNames)-1].Name != "Ada" || len(c.Packs) != 3 || c.Packs[0].ID != "base-rules" {
		t.Fatal(c.Packs, c.Keepsakes)
	}
	if _, err := Resolve([]string{"extra", "extra"}); err == nil {
		t.Fatal("the same pack twice was accepted")
	}
	if _, err := Resolve([]string{"nowhere"}); err == nil || !strings.Contains(err.Error(), "no pack \"nowhere\"") {
		t.Fatal(err)
	}
	writePack(t, mods, "lonely", []string{"missing-friend"}, "")
	if _, err := Resolve([]string{"lonely"}); err == nil || !strings.Contains(err.Error(), "a dependency") {
		t.Fatal(err)
	}
	// A directory still works as it is.
	if dirs, err := Resolve([]string{filepath.Join(mods, "names")}); err != nil || len(dirs) != 1 {
		t.Fatal(dirs, err)
	}
	listed := List()
	var ids []string
	for _, p := range listed {
		ids = append(ids, p.Manifest.ID)
	}
	if strings.Join(ids, " ") != "base-rules extra lonely names" || strings.Join(listed[1].Lists, ",") != "keepsakes" {
		t.Fatal(ids, listed[1].Lists)
	}
}

// A new pack starts from a template that checks and loads as it is, and
// never overwrites anything.
func TestScaffoldAPack(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my-mod")
	if err := Scaffold(dir, "my-mod"); err != nil {
		t.Fatal(err)
	}
	if c, err := Compose([]string{dir}); err != nil || len(c.Packs) != 1 || c.Packs[0].ID != "my-mod" {
		t.Fatal(c, err)
	}
	if guide, err := os.ReadFile(filepath.Join(dir, "README.md")); err != nil || !strings.Contains(string(guide), "-mod my-mod") {
		t.Fatal(string(guide), err)
	}
	if err := Scaffold(dir, "my-mod"); err == nil {
		t.Fatal("overwrote a pack")
	}
	if err := Scaffold(filepath.Join(t.TempDir(), "x"), "Bad ID"); err == nil {
		t.Fatal("a bad ID was accepted")
	}
}

// The bundled murder mystery pack loads, with both themes and its lists.
func TestTheMurderMysteryPack(t *testing.T) {
	c, err := Compose([]string{filepath.Join("..", "..", "content", "murder-mystery")})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(c.Themes, ",") != "death,mystery" || len(c.Weapons) < 3 || len(c.Motives) == 0 || len(c.MysteryNarration) != 5 { // With the optional owned-up line (mystery_law.go).
		t.Fatal(c.Themes, c.Weapons, c.Motives)
	}
	// The example pack also shows the other lists: Shakespeare's lines on
	// murder, kept in the pack for a possible voice (the base game has none), a town that prizes honesty, and the
	// motive told when the mystery ends.
	base, err := simulation.ComposeContent(nil)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, e := range c.Epigraphs {
		ids[e.ID] = true
	}
	if len(base.Epigraphs) != 0 || len(c.Epigraphs) != 8 || !ids["murder-most-foul"] || ids["worlds-a-stage"] {
		t.Fatal(len(c.Epigraphs), len(base.Epigraphs))
	}
	if i := slices.IndexFunc(c.Values, func(v simulation.Value) bool { return v.ID == "honesty" }); i < 0 || c.Values[i].Lean != 1 || len(c.Values) != len(base.Values) {
		t.Fatal(c.Values)
	}
	for _, line := range c.MysteryNarration {
		if (line.ID == "solved" || line.ID == "escaped" || line.ID == "owned-up") != strings.Contains(line.Text, "{motive}") {
			t.Fatal(line)
		}
	}
}

// The mod's weapons each have a look, and each wound says something of the
// shape that made it, so the two can be matched (content/murder-mystery).
func TestTheModsWoundsFitTheirWeapons(t *testing.T) {
	shapes := map[string][2]string{ // A word in the wound, and in the look.
		"rolling-pin":    {"rounded", "round"},
		"flat-iron":      {"pointed", "point"},
		"garden-trowel":  {"edge", "edge"},
		"marble-bookend": {"corner", "corners"},
		"copper-kettle":  {"round", "round"},
	}
	c, err := Compose([]string{filepath.Join("..", "..", "content", "murder-mystery")})
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range c.Weapons {
		want, ok := shapes[w.ID]
		if !ok || !strings.Contains(w.Harm, want[0]) || !strings.Contains(w.Look, want[1]) {
			t.Fatal(w.ID, w.Harm, "|", w.Look)
		}
	}
}

// A pack folder that's a link is listed, as it's found by name.
func TestLinkedPacksAreListed(t *testing.T) {
	real := filepath.Join(t.TempDir(), "kites")
	if err := Scaffold(real, "kites"); err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	if err := os.Mkdir("mods", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, filepath.Join("mods", "kites")); err != nil {
		t.Skip("no links here:", err)
	}
	if got := List(); len(got) != 1 || got[0].Manifest.ID != "kites" {
		t.Fatal(got)
	}
}
