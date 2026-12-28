// SPDX-License-Identifier: GPL-3.0-or-later
package content

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Bundles (docs/plans/mods.md, “Bundles”; owner, 14 December 2026): one name
// for packs that go well together. A bundle is a small file beside the packs,
// ID.bundle.json, and holds nothing of its own, so choosing it is the same as
// choosing its packs.
type Bundle struct {
	Format int      `json:"bundle_version"`
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	About  string   `json:"about"` // What kind of town it makes, in a line.
	Packs  []string `json:"packs"` // In order: whatever a pack needs comes before it.
}

const (
	bundleSuffix = ".bundle.json"
	aboutLimit   = 160
)

// ParseBundle checks a bundle's bytes.
func ParseBundle(data []byte) (Bundle, error) {
	var b Bundle
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&b); err != nil || !utf8.Valid(data) {
		return b, fmt.Errorf("expected a bundle as a UTF-8 JSON object: %v", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return b, fmt.Errorf("unexpected data after the bundle")
	}
	switch {
	case b.Format != 1:
		return b, fmt.Errorf("unsupported bundle_version %d", b.Format)
	case !simulation.ValidPackID(b.ID):
		return b, fmt.Errorf("invalid bundle ID %q", b.ID)
	case strings.TrimSpace(b.Name) == "" || strings.TrimSpace(b.About) == "" || len(b.Name) > givesLimit || len(b.About) > aboutLimit || strings.ContainsAny(b.Name+b.About, "{}\n"):
		return b, fmt.Errorf("a bundle needs a short name, and a line about the town it makes")
	case len(b.Packs) == 0:
		return b, fmt.Errorf("a bundle needs packs")
	}
	seen := map[string]bool{b.ID: true}
	for _, id := range b.Packs {
		if !simulation.ValidPackID(id) || seen[id] {
			return b, fmt.Errorf("invalid or repeated pack %q", id)
		}
		seen[id] = true
	}
	return b, nil
}

// ReadBundle reads a bundle's file.
func ReadBundle(path string) (Bundle, error) {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return Bundle{}, err
	}
	defer root.Close()
	data, err := readFile(root, filepath.Base(path), manifestLimit, false)
	if err != nil {
		return Bundle{}, err
	}
	b, err := ParseBundle(data)
	if err == nil && b.ID+bundleSuffix != filepath.Base(path) {
		err = fmt.Errorf("the bundle %q should be in %s", b.ID, b.ID+bundleSuffix)
	}
	return b, err
}

// FindBundle looks for a bundle by ID in SearchDirs, or takes a path to one.
func FindBundle(name string) (Bundle, string, bool) {
	paths := []string{name}
	if simulation.ValidPackID(name) {
		paths = nil
		for _, dir := range SearchDirs {
			paths = append(paths, filepath.Join(dir, name+bundleSuffix))
		}
	}
	for _, path := range paths {
		if !strings.HasSuffix(path, bundleSuffix) {
			continue
		}
		if b, err := ReadBundle(path); err == nil {
			return b, path, true
		}
	}
	return Bundle{}, "", false
}

// Bundles finds every bundle in SearchDirs that can be read, by ID; one in
// mods/ hides one with its ID in content/.
func Bundles() []Bundle {
	var out []Bundle
	for _, dir := range SearchDirs {
		paths, _ := filepath.Glob(filepath.Join(dir, "*"+bundleSuffix))
		for _, path := range paths {
			b, err := ReadBundle(path)
			if err == nil && !slices.ContainsFunc(out, func(o Bundle) bool { return o.ID == b.ID }) {
				out = append(out, b)
			}
		}
	}
	slices.SortFunc(out, func(a, b Bundle) int { return strings.Compare(a.ID, b.ID) })
	return out
}

// expand puts a bundle's packs in its place. A pack that a bundle has already
// brought isn't named twice; two bundles may share one. A pack hides a bundle
// of the same name.
func expand(names []string) []string {
	var out []string
	brought := map[string]bool{}
	for _, name := range names {
		if _, err := Find(name); err != nil {
			if b, _, ok := FindBundle(name); ok {
				for _, id := range b.Packs {
					if !brought[id] && !slices.Contains(out, id) {
						out = append(out, id)
					}
					brought[id] = true
				}
				continue
			}
		}
		if !brought[name] {
			out = append(out, name)
		}
	}
	return out
}

// CheckBundle reports the first thing wrong with a bundle's packs: one that's
// missing or can't be read, one before what it needs, or two that don't suit
// each other.
func CheckBundle(b Bundle) error {
	if _, err := Find(b.ID); err == nil {
		return fmt.Errorf("there's a pack called %q too", b.ID)
	}
	var before []Manifest
	for _, id := range b.Packs {
		dir, err := Find(id)
		if err != nil {
			return err
		}
		m, _, err := ReadPack(dir)
		if err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
		for _, need := range m.Dependencies {
			if !slices.ContainsFunc(before, func(o Manifest) bool { return o.ID == need }) {
				return fmt.Errorf("%q needs %q before it", id, need)
			}
		}
		for _, o := range before {
			if slices.Contains(o.ClashesWith, id) || slices.Contains(m.ClashesWith, o.ID) {
				return fmt.Errorf("%q and %q don't suit each other", o.ID, id)
			}
		}
		before = append(before, m)
	}
	return nil
}

// ScaffoldBundle starts a bundle's file from a template.
func ScaffoldBundle(dir, id string) (string, error) {
	if !simulation.ValidPackID(id) {
		return "", fmt.Errorf("invalid bundle ID %q: use lowercase letters, digits and single hyphens, starting with a letter", id)
	}
	path := filepath.Join(dir, id+bundleSuffix)
	if _, err := os.Stat(path); err == nil {
		return "", fmt.Errorf("%s already exists", path)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	data, err := json.MarshalIndent(Bundle{Format: 1, ID: id, Name: strings.ReplaceAll(id, "-", " "), About: "What kind of town it makes, in a line.", Packs: []string{"magic"}}, "", "  ")
	if err != nil {
		return "", err
	}
	return path, os.WriteFile(path, append(data, '\n'), 0o644)
}
