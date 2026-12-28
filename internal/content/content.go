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
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Manifest is a pack's metadata, from manifest.json.
type Manifest struct {
	Format       int
	ContentAPI   int
	ID           string
	Version      int
	Dependencies []string
	Adult        bool     // For adults. Absent means no, and it is never on by default.
	GoesWith     []string // Packs it's good with. Only said, never loaded.
	ClashesWith  []string // Packs it doesn't suit, such as another climate. Warned of, not refused.
	Opens        []Opens  // What there is only with other packs beside it.
}

// Opens is something a pack brings only when every pack in With is on too.
type Opens struct {
	With  []string `json:"with"`
	Gives string   `json:"gives"`
}

const (
	manifestFile  = "manifest.json"
	listsFile     = "lists.json"
	manifestLimit = 64 << 10
	givesLimit    = 80 // What a pack opens up is a few words.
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
	// These may be left out; each still only once.
	optional := map[string]any{"adult": &m.Adult, "goes_with": &m.GoesWith, "clashes_with": &m.ClashesWith, "opens": &m.Opens}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return m, err
		}
		name, ok := key.(string)
		if !ok {
			return m, fmt.Errorf("unknown or repeated manifest field %q", key)
		}
		if into := optional[name]; into != nil {
			if err := dec.Decode(into); err != nil {
				return m, fmt.Errorf("invalid %s: %w", name, err)
			}
			delete(optional, name)
			continue
		}
		if fields[name] == nil {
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
	good, bad := map[string]bool{m.ID: true}, map[string]bool{m.ID: true}
	for _, id := range m.GoesWith {
		if !simulation.ValidPackID(id) || good[id] {
			return m, fmt.Errorf("invalid, repeated or self goes_with %q", id)
		}
		good[id] = true
	}
	for _, id := range m.ClashesWith {
		if !simulation.ValidPackID(id) || bad[id] || good[id] || seen[id] {
			return m, fmt.Errorf("invalid, repeated, self or contradictory clashes_with %q", id)
		}
		bad[id] = true
	}
	for _, o := range m.Opens {
		if len(o.With) == 0 || strings.TrimSpace(o.Gives) == "" || len(o.Gives) > givesLimit || strings.ContainsAny(o.Gives, "{}\n") ||
			slices.ContainsFunc(o.With, func(id string) bool { return !simulation.ValidPackID(id) || id == m.ID }) {
			return m, fmt.Errorf("invalid opens %q", o.Gives)
		}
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
	BasementReasons  *simulation.ListEdit[simulation.HardLuck]      `json:"basement_reasons"`
	QuestWants       *simulation.ListEdit[simulation.QuestWant]     `json:"quest_wants"`
	Keepsakes        *simulation.ListEdit[simulation.Keepsake]      `json:"keepsakes"`
	GivenNames       *simulation.ListEdit[simulation.NameEntry]     `json:"given_names"`
	FamilyNames      *simulation.ListEdit[simulation.NameEntry]     `json:"family_names"`
	StreetNames      *simulation.ListEdit[simulation.NameEntry]     `json:"street_names"`
	Businesses       *simulation.ListEdit[simulation.BusinessKind]  `json:"businesses"`
	Laws             *simulation.ListEdit[catalog.LawOffice]        `json:"laws"`
	Epigraphs        *simulation.ListEdit[simulation.Epigraph]      `json:"epigraphs"`
	Settings         *simulation.ListEdit[simulation.SettingLine]   `json:"setting"`
	Currencies       *simulation.ListEdit[simulation.Currency]      `json:"currencies"`
	SupplyLinks      *simulation.ListEdit[simulation.SupplyLink]    `json:"supply_links"`
	Materials        *simulation.ListEdit[simulation.Material]      `json:"materials"`
	ThingKinds       *simulation.ListEdit[simulation.ThingKind]     `json:"thing_kinds"`
	Wares            *simulation.ListEdit[simulation.PackWare]      `json:"wares"`
	Weapons          *simulation.ListEdit[simulation.Weapon]        `json:"weapons"`
	Motives          *simulation.ListEdit[simulation.Motive]        `json:"motives"`
	MysteryNarration *simulation.ListEdit[simulation.NarrationLine] `json:"mystery_narration"`
	Values           *simulation.ListEdit[simulation.Value]         `json:"values"`
	Goals            *simulation.ListEdit[simulation.Goal]          `json:"goals"`
	Plays            *simulation.ListEdit[simulation.Play]          `json:"plays"`
	Themes           []string                                       `json:"themes"` // Mod-only themes to switch on, such as "death".
	Rules            simulation.ActivityRules                       `json:"rules"`
	Shadow           *simulation.ShadowRates                        `json:"shadow"`
	Words            []simulation.TaggedWord                        `json:"words"`
	Voice            map[string]string                              `json:"voice"`  // How the pack tells catalog lines, by id.
	Speech           string                                         `json:"speech"` // Names a way of talking: the voice is some people's, not everybody's.
	Lines            map[string]string                              `json:"lines"`  // Lines the pack brings of its own, by id (pack_lines.go).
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
	p := simulation.Pack{Ref: simulation.PackRef{ID: m.ID, Version: m.Version}, Adult: m.Adult}
	if data != nil {
		l, err := parseLists(data)
		if err != nil {
			return m, p, err
		}
		p.BasementReasons, p.QuestWants, p.Keepsakes, p.Themes = l.BasementReasons, l.QuestWants, l.Keepsakes, l.Themes
		p.GivenNames, p.FamilyNames, p.StreetNames, p.Businesses, p.Epigraphs = l.GivenNames, l.FamilyNames, l.StreetNames, l.Businesses, l.Epigraphs
		p.Weapons, p.Motives, p.MysteryNarration, p.Values, p.Goals, p.Plays = l.Weapons, l.Motives, l.MysteryNarration, l.Values, l.Goals, l.Plays
		p.Rules = l.Rules
		p.Shadow = l.Shadow
		p.Words = l.Words
		p.Settings, p.Voice, p.Laws, p.Currencies = l.Settings, l.Voice, l.Laws, l.Currencies
		p.SupplyLinks = l.SupplyLinks
		p.Materials, p.ThingKinds = l.Materials, l.ThingKinds
		p.Wares = l.Wares
		p.Lines = l.Lines
		p.Speech = l.Speech
	}
	p.Species, err = readSpecies(root)
	return m, p, err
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
	return ComposeWithWords(dirs, nil)
}

// ComposeWithWords is Compose with the townsfolk names read from the word
// store (pattern is its lookup) as the base the packs' name edits apply to.
func ComposeWithWords(dirs []string, pattern func(string) (string, error)) (*simulation.TownContent, error) {
	packs, err := Load(dirs)
	if err != nil {
		return nil, err
	}
	given, family := simulation.NamesFromWords(pattern)
	return simulation.ComposeContentWithNames(packs, given, family)
}

// SearchDirs are where packs named by ID are found, in order: packs the
// player installed, then the packs that come with the game.
var SearchDirs = []string{"mods", "content"}

// Find turns a pack named on the command line into its directory: a path to
// a directory is used as it is, and a pack ID is looked for in SearchDirs.
func Find(name string) (string, error) {
	if info, err := os.Stat(name); err == nil && info.IsDir() && (strings.ContainsAny(name, `/\`) || !simulation.ValidPackID(name)) {
		return name, nil
	}
	if !simulation.ValidPackID(name) {
		return "", fmt.Errorf("no pack directory %q", name)
	}
	for _, dir := range SearchDirs {
		path := filepath.Join(dir, name)
		if info, err := os.Stat(filepath.Join(path, manifestFile)); err == nil && info.Mode().IsRegular() {
			return path, nil
		}
	}
	return "", fmt.Errorf("no pack %q in %s", name, strings.Join(SearchDirs, " or "))
}

// Resolve finds the chosen packs and every pack they depend on, so that
// stacking packs only needs the ones the player wants. Naming the same pack
// twice is an error; a dependency already chosen is loaded once.
func Resolve(names []string) ([]string, error) {
	var dirs []string
	chosen := map[string]bool{}
	add := func(name string, named bool) ([]string, error) {
		dir, err := Find(name)
		if err != nil {
			return nil, err
		}
		m, err := ReadManifest(dir)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", dir, err)
		}
		if chosen[m.ID] {
			if named {
				return nil, fmt.Errorf("pack %q is chosen twice", m.ID)
			}
			return nil, nil
		}
		chosen[m.ID] = true
		dirs = append(dirs, dir)
		return m.Dependencies, nil
	}
	var queue []string
	for _, name := range expand(names) { // bundle.go
		deps, err := add(name, true)
		if err != nil {
			return nil, err
		}
		queue = append(queue, deps...)
	}
	for len(queue) > 0 {
		deps, err := add(queue[0], false)
		if err != nil {
			return nil, fmt.Errorf("a dependency: %w", err)
		}
		queue = append(queue[1:], deps...)
	}
	return dirs, nil
}

// Available is one pack the game can find, for listing.
type Available struct {
	Dir      string
	Manifest Manifest
	Lists    []string // The lists and themes its lists.json changes.
	Problem  string   // Why it can't be used, if it can't.
}

// List finds every pack in SearchDirs, sorted by ID; a pack in mods/ comes
// before one with the same ID in content/.
func List() []Available {
	var packs []Available
	seen := map[string]bool{}
	for _, root := range SearchDirs {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			dir := filepath.Join(root, entry.Name())
			if info, err := os.Stat(dir); err != nil || !info.IsDir() { // A link to a folder counts, as it does in Find.
				continue
			}
			a := Available{Dir: dir}
			m, p, err := ReadPack(dir)
			a.Manifest = m
			if err != nil {
				a.Problem = err.Error()
			}
			if seen[m.ID] && m.ID != "" {
				continue
			}
			seen[m.ID] = true
			a.Lists = changedLists(p)
			packs = append(packs, a)
		}
	}
	slices.SortFunc(packs, func(x, y Available) int { return strings.Compare(x.Manifest.ID, y.Manifest.ID) })
	return packs
}

// changedLists names what a pack changes.
func changedLists(p simulation.Pack) []string {
	var names []string
	for name, set := range map[string]bool{
		"basement_reasons": p.BasementReasons != nil, "quest_wants": p.QuestWants != nil, "keepsakes": p.Keepsakes != nil,
		"given_names": p.GivenNames != nil, "family_names": p.FamilyNames != nil, "street_names": p.StreetNames != nil,
		"businesses": p.Businesses != nil, "laws": p.Laws != nil, "epigraphs": p.Epigraphs != nil, "setting": p.Settings != nil, "currencies": p.Currencies != nil, "supply_links": p.SupplyLinks != nil, "materials": p.Materials != nil, "thing_kinds": p.ThingKinds != nil, "wares": p.Wares != nil,
		"weapons": p.Weapons != nil, "motives": p.Motives != nil, "mystery_narration": p.MysteryNarration != nil,
		"values": p.Values != nil, "goals": p.Goals != nil, "plays": p.Plays != nil,
	} {
		if set {
			names = append(names, name)
		}
	}
	for _, theme := range p.Themes {
		names = append(names, "theme "+theme)
	}
	if len(p.Rules.Skills)+len(p.Rules.Jobs)+len(p.Rules.Activities)+len(p.Rules.Needs) > 0 {
		names = append(names, "rules")
	}
	if p.Shadow != nil {
		names = append(names, "shadow")
	}
	if len(p.Words) > 0 {
		names = append(names, "words")
	}
	if len(p.Voice) > 0 {
		names = append(names, "voice")
	}
	if p.Speech != "" {
		names = append(names, "speech")
	}
	if len(p.Lines) > 0 {
		names = append(names, "lines")
	}
	slices.Sort(names)
	return names
}

// Scaffold starts a new pack in dir: a manifest, an empty lists.json to fill
// in, and a short guide. It never overwrites anything.
func Scaffold(dir, id string) error {
	if !simulation.ValidPackID(id) {
		return fmt.Errorf("invalid pack ID %q: use lowercase letters, digits and single hyphens, starting with a letter", id)
	}
	if _, err := os.Stat(dir); err == nil {
		return fmt.Errorf("%s already exists", dir)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	manifest := fmt.Sprintf("{\n  \"manifest_version\": 1,\n  \"content_api\": 1,\n  \"id\": %q,\n  \"version\": 1,\n  \"dependencies\": []\n}\n", id)
	guide := "# " + id + "\n\n" +
		"A content pack for Slop Town. Fill in lists.json, check it with `go run ./cmd/packcheck " + filepath.ToSlash(dir) + "`, " +
		"and start a game with it using `-mod " + id + "`.\n\n" +
		"Each list is optional. Its entries add to the base game's list (mode \"add\"), change entries with the same ID (\"change\"), " +
		"or replace the whole list (\"replace\"). For example:\n\n" +
		"```json\n{\n  \"keepsakes\": {\"entries\": [{\"id\": \"tin-whistle\", \"name\": \"tin whistle\", \"use\": \"You play a tune and hear yourself in it.\"}]}\n}\n```\n\n" +
		"The lists, their fields and the rules are in docs/content-packs.md. If this pack builds on another, put that pack's ID in " +
		"\"dependencies\" in manifest.json; it is loaded first, automatically.\n"
	for name, text := range map[string]string{manifestFile: manifest, listsFile: "{}\n", "README.md": guide} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			return err
		}
	}
	return nil
}
