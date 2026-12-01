// SPDX-License-Identifier: GPL-3.0-or-later
package content

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
