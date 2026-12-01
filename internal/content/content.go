// SPDX-License-Identifier: GPL-3.0-or-later

// Package content reads content packs from disk (docs/content-packs.md). Pack
// files are untrusted data: each is read from inside the pack's own directory,
// must be a regular file of limited size, and must be strict JSON. This
// package only reads and orders packs; what a pack may do to the game's lists,
// and what an entry may say, are simulation rules (simulation.ComposeContent).
package content

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"unicode/utf8"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Manifest is a pack's metadata, from manifest.json.
type Manifest struct {
	Format       int
	ContentAPI   int
	ID           string
	Version      int
	Dependencies []string
}

const (
	manifestFile  = "manifest.json"
	listsFile     = "lists.json"
	manifestLimit = 64 << 10
	listsLimit    = 256 << 10
)

// ParseManifest checks a manifest's bytes.
func ParseManifest(data []byte) (Manifest, error) {
	var m Manifest
	dec := json.NewDecoder(bytes.NewReader(data))
	open, err := dec.Token()
	if !utf8.Valid(data) || err != nil || open != json.Delim('{') {
		return m, fmt.Errorf("expected a UTF-8 JSON object")
	}
	// Removing each field as it is read enforces exact names and one value per key.
	fields := map[string]any{
		"manifest_version": &m.Format, "content_api": &m.ContentAPI,
		"id": &m.ID, "version": &m.Version, "dependencies": &m.Dependencies,
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return m, err
		}
		name, ok := key.(string)
		if !ok || fields[name] == nil {
			return m, fmt.Errorf("unknown or repeated manifest field %q", key)
		}
		if err := dec.Decode(fields[name]); err != nil {
			return m, fmt.Errorf("invalid %s: %w", name, err)
		}
		delete(fields, name)
	}
	if _, err := dec.Token(); err != nil {
		return m, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return m, fmt.Errorf("unexpected data after manifest")
	}
	switch {
	case len(fields) != 0:
		return m, fmt.Errorf("missing required manifest field")
	case m.Format != 1:
		return m, fmt.Errorf("unsupported manifest_version %d", m.Format)
	case m.ContentAPI != 1:
		return m, fmt.Errorf("unsupported content_api %d", m.ContentAPI)
	case !simulation.ValidPackID(m.ID):
		return m, fmt.Errorf("invalid pack ID %q", m.ID)
	case m.Version < 1:
		return m, fmt.Errorf("version must be a positive integer")
	case m.Dependencies == nil:
		return m, fmt.Errorf("dependencies must be an array")
	}
	seen := map[string]bool{m.ID: true}
	for _, id := range m.Dependencies {
		if !simulation.ValidPackID(id) || seen[id] {
			return m, fmt.Errorf("invalid, repeated or self dependency %q", id)
		}
		seen[id] = true
	}
	return m, nil
}

// readFile reads one regular file from inside the pack directory. A missing
// optional file reads as nil.
func readFile(root *os.Root, name string, limit int, optional bool) ([]byte, error) {
	info, err := root.Lstat(name)
	if optional && os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s must be a regular file", name)
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, fmt.Errorf("%s exceeds %d KiB", name, limit>>10)
	}
	return data, nil
}

// ReadManifest reads and checks a pack directory's manifest.
func ReadManifest(dir string) (Manifest, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Manifest{}, err
	}
	defer root.Close()
	data, err := readFile(root, manifestFile, manifestLimit, false)
	if err != nil {
		return Manifest{}, err
	}
	return ParseManifest(data)
}

// lists is the shape of lists.json. Every list is optional, as are the themes.
type lists struct {
	BasementReasons *simulation.ListEdit[simulation.HardLuck]     `json:"basement_reasons"`
	QuestWants      *simulation.ListEdit[simulation.QuestWant]    `json:"quest_wants"`
	Keepsakes       *simulation.ListEdit[simulation.Keepsake]     `json:"keepsakes"`
	GivenNames      *simulation.ListEdit[simulation.NameEntry]    `json:"given_names"`
	FamilyNames     *simulation.ListEdit[simulation.NameEntry]    `json:"family_names"`
	StreetNames     *simulation.ListEdit[simulation.NameEntry]    `json:"street_names"`
	Businesses      *simulation.ListEdit[simulation.BusinessKind] `json:"businesses"`
	Epigraphs       *simulation.ListEdit[simulation.Epigraph]     `json:"epigraphs"`
	Themes          []string                                      `json:"themes"` // Mod-only themes to switch on, such as "death".
}

// parseLists reads the bytes of a pack's lists.json: one strict JSON object
// with no unknown fields and nothing after it.
func parseLists(data []byte) (lists, error) {
	var l lists
	if !utf8.Valid(data) {
		return l, fmt.Errorf("%s: expected UTF-8", listsFile)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&l); err != nil {
		return l, fmt.Errorf("%s: %w", listsFile, err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return l, fmt.Errorf("%s: unexpected data after the object", listsFile)
	}
	return l, nil
}

// ReadPack reads a pack directory: its manifest and, if it has one, its lists.
func ReadPack(dir string) (Manifest, simulation.Pack, error) {
	m, err := ReadManifest(dir)
	if err != nil {
		return m, simulation.Pack{}, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return m, simulation.Pack{}, err
	}
	defer root.Close()
	data, err := readFile(root, listsFile, listsLimit, true)
	if err != nil {
		return m, simulation.Pack{}, err
	}
	p := simulation.Pack{Ref: simulation.PackRef{ID: m.ID, Version: m.Version}}
	if data != nil {
		l, err := parseLists(data)
		if err != nil {
			return m, p, err
		}
		p.BasementReasons, p.QuestWants, p.Keepsakes, p.Themes = l.BasementReasons, l.QuestWants, l.Keepsakes, l.Themes
		p.GivenNames, p.FamilyNames, p.StreetNames, p.Businesses, p.Epigraphs = l.GivenNames, l.FamilyNames, l.StreetNames, l.Businesses, l.Epigraphs
	}
	return m, p, nil
}

// Load reads the chosen pack directories and orders them so each pack comes
// after the packs it depends on, and otherwise by ID. Every dependency must be
// among the chosen packs, and dependencies may not form a cycle.
func Load(dirs []string) ([]simulation.Pack, error) {
	manifests := map[string]Manifest{}
	packs := map[string]simulation.Pack{}
	for _, dir := range dirs {
		m, p, err := ReadPack(dir)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", dir, err)
		}
		if _, dup := packs[m.ID]; dup {
			return nil, fmt.Errorf("pack %q is chosen twice", m.ID)
		}
		manifests[m.ID], packs[m.ID] = m, p
	}
	ids := make([]string, 0, len(packs))
	for id := range packs {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	var order []simulation.Pack
	state := map[string]int{} // 1 while visiting, 2 once placed.
	var visit func(id string, from string) error
	visit = func(id, from string) error {
		m, ok := manifests[id]
		if !ok {
			return fmt.Errorf("pack %q needs %q, which isn't chosen", from, id)
		}
		switch state[id] {
		case 1:
			return fmt.Errorf("packs %q and %q depend on each other", from, id)
		case 2:
			return nil
		}
		state[id] = 1
		deps := slices.Sorted(slices.Values(m.Dependencies))
		for _, dep := range deps {
			if err := visit(dep, id); err != nil {
				return err
			}
		}
		state[id] = 2
		order = append(order, packs[id])
		return nil
	}
	for _, id := range ids {
		if err := visit(id, id); err != nil {
			return nil, err
		}
	}
	return order, nil
}

// Compose loads the chosen packs and applies them to the base game's lists.
func Compose(dirs []string) (*simulation.TownContent, error) {
	packs, err := Load(dirs)
	if err != nil {
		return nil, err
	}
	return simulation.ComposeContent(packs)
}
