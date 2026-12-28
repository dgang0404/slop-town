// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Content packs (docs/plans/mods.md, docs/content-packs.md). The base game
// keeps its procedural lists here in the simulation, each entry with a stable
// ID. A content pack can change those lists for a town. Reading a pack's files
// belongs to internal/content; the rules for what a pack may do with a list,
// and for what an entry may say, belong here:
//   - A pack's list adds to the base list by default (mode "add"). It can
//     instead change base entries by ID (mode "change"), or replace the whole
//     list (mode "replace"), as the owner decided on 30 November 2026.
//   - Packs apply in order, each to the result of the ones before.
//   - Every entry is checked: an ID like a pack's, plain text of a sensible
//     length, and a wanted item the town can supply.
//
// A town made with packs saves the lists it ended up with, and which packs
// and versions made them, so the save replays exactly without the packs.
const (
	ListAdd     = "add"
	ListChange  = "change"
	ListReplace = "replace"

	maxListEntries = 420
)

// PackRef names one content pack and its version.
type PackRef struct {
	ID      string
	Version int
}

// ListEdit is one pack's change to one list.
type ListEdit[T any] struct {
	Mode    string `json:"mode,omitempty"`
	Entries []T    `json:"entries"`
}

// Pack is one content pack's lists, already read from its files.
type Pack struct {
	Species          []Species
	Ref              PackRef
	BasementReasons  *ListEdit[HardLuck]
	QuestWants       *ListEdit[QuestWant]
	Keepsakes        *ListEdit[Keepsake]
	GivenNames       *ListEdit[NameEntry]
	FamilyNames      *ListEdit[NameEntry]
	StreetNames      *ListEdit[NameEntry]
	Businesses       *ListEdit[BusinessKind]
	Laws             *ListEdit[catalog.LawOffice] // The town's law: a pack's list replaces the catalog's (law.go).
	Epigraphs        *ListEdit[Epigraph]
	Settings         *ListEdit[SettingLine] // The world and how the street began (setting.go).
	Currencies       *ListEdit[Currency]    // The money the seed picks from (money.go).
	Weapons          *ListEdit[Weapon]      // The mystery's (mystery.go).
	Motives          *ListEdit[Motive]
	MysteryNarration *ListEdit[NarrationLine]
	Values           *ListEdit[Value]      // What people care about, and the town's culture (values.go).
	Goals            *ListEdit[Goal]       // What people hope for in life (goals.go).
	Plays            *ListEdit[Play]       // Shakespeare's plays as story shapes (plays.go).
	Materials        *ListEdit[Material]   // What things can be made of (materials.go).
	ThingKinds       *ListEdit[ThingKind]  // The kinds of thing, and what each can be made of.
	SupplyLinks      *ListEdit[SupplyLink] // Which kinds of business supply which (supply_chains.go).
	Wares            *ListEdit[PackWare]   // What a pack's shops sell (shops.go).
	Themes           []string              // Mod-only themes the pack switches on, such as "death".
	Rules            ActivityRules         `json:",omitempty"`
	Shadow           *ShadowRates          `json:"shadow,omitempty"`
	Words            []TaggedWord
	Voice            map[string]string // How the pack tells catalog lines, by id (pack_voice.go).
	Speech           string            // The name of a way of talking: its voice is some people's, not everybody's (speech_mods.go).
	Lines            map[string]string // Lines the pack brings of its own (pack_lines.go).
	Adult            bool              // The pack is for adults.
}

// TownContent is the lists a town was made with, and the packs that made them.
type TownContent struct {
	byCountry        map[string][]Species
	regions          []string
	Packs            []PackRef
	BasementReasons  []HardLuck
	QuestWants       []QuestWant
	Keepsakes        []Keepsake
	GivenNames       []NameEntry         `json:",omitempty"` // Empty in saves made before townVersion.
	FamilyNames      []NameEntry         `json:",omitempty"`
	StreetNames      []NameEntry         `json:",omitempty"` // Empty in a practice town.
	Businesses       []BusinessKind      `json:",omitempty"` // Empty in a practice town.
	Laws             []catalog.LawOffice `json:",omitempty"` // A pack's laws; empty for the catalog's (law.go).
	Epigraphs        []Epigraph          `json:",omitempty"` // Empty in a practice town.
	Settings         []SettingLine       `json:",omitempty"` // Empty in saves made before settings; the base list then (setting.go).
	Currencies       []Currency          `json:",omitempty"` // The base list when empty (money.go).
	Weapons          []Weapon            `json:",omitempty"` // A mystery's only (mystery.go); the base game has none.
	Motives          []Motive            `json:",omitempty"`
	MysteryNarration []NarrationLine     `json:",omitempty"`
	Values           []Value             `json:",omitempty"` // Empty in a practice town.
	Goals            []Goal              `json:",omitempty"` // Empty in a practice town.
	Plays            []Play              `json:",omitempty"` // Empty in saves made before plays; the base list then.
	Materials        []Material          `json:",omitempty"` // The base lists when empty (materials.go).
	ThingKinds       []ThingKind         `json:",omitempty"`
	SupplyLinks      []SupplyLink        `json:",omitempty"` // The base list when empty (supply_chains.go).
	OwnSupplyLinks   bool                `json:",omitempty"` // A pack replaced the links, the workplace's own among them (supply_chains.go).
	Wares            []PackWare          `json:",omitempty"` // What the packs' shops sell, added to the catalog's (shops.go).
	Themes           []string            `json:",omitempty"` // Mod-only themes the packs switched on, sorted.
	Rules            ActivityRules       `json:",omitempty"`
	Shadow           *ShadowRates        `json:"shadow,omitempty"`
	Words            []TaggedWord        `json:",omitempty"`
	Voice            map[string]string   `json:",omitempty"` // The packs' voice, later packs' lines replacing earlier ones' (pack_voice.go).
	VoiceFrom        map[string]string   `json:",omitempty"` // Which pack each voice line came from, for the marked printouts (trace.go).
	Speech           []SpeechMod         `json:",omitempty"` // Ways some people talk, in the packs' order (speech_mods.go).
	Lines            map[string]string   `json:",omitempty"` // Lines the packs brought of their own (pack_lines.go).
	LinesFrom        map[string]string   `json:",omitempty"` // Which pack each of those lines came from.
	AdultPacks       []string            `json:",omitempty"` // Packs marked for adults, sorted. The save names them.
}

var contentID = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// ValidPackID reports whether an ID is a valid pack or entry ID.
func ValidPackID(id string) bool { return len(id) <= 64 && contentID.MatchString(id) }

// ComposeContent applies packs, in order, to the base game's lists.
func ComposeContent(packs []Pack) (*TownContent, error) {
	return ComposeContentWithNames(packs, nil, nil)
}

// ComposeContentWithNames applies packs to the base game's lists, with the
// townsfolk names given (the word store's, from NamesFromWords) as the base
// for the packs' name edits. Nil names are the shorter lists in town.go.
func ComposeContentWithNames(packs []Pack, given, family []NameEntry) (*TownContent, error) {
	if len(given) == 0 || len(family) == 0 {
		given, family = givenNames, familyNames
	}
	c := &TownContent{
		BasementReasons: slices.Clone(basementReasons),
		QuestWants:      slices.Clone(questWants),
		Keepsakes:       slices.Clone(keepsakes),
		GivenNames:      slices.Clone(given),
		FamilyNames:     slices.Clone(family),
		StreetNames:     slices.Clone(streetNames),
		Businesses:      slices.Clone(businessKinds),
		Settings:        slices.Clone(settingLines),
		Currencies:      slices.Clone(currencies),
		SupplyLinks:     slices.Clone(supplyLinks),
		Materials:       slices.Clone(materials),
		ThingKinds:      slices.Clone(thingKinds),
		Values:          slices.Clone(values),
		Goals:           slices.Clone(goals),
		Plays:           slices.Clone(plays),
	}
	seen := map[string]bool{}
	for _, p := range packs {
		if !ValidPackID(p.Ref.ID) || p.Ref.Version < 1 || seen[p.Ref.ID] {
			return nil, fmt.Errorf("invalid or repeated pack %q", p.Ref.ID)
		}
		seen[p.Ref.ID] = true
		if err := c.addSpecies(p.Species); err != nil {
			return nil, err
		}
		c.Packs = append(c.Packs, p.Ref)
		if p.Adult {
			c.AdultPacks = append(c.AdultPacks, p.Ref.ID)
		}
		var err error
		if c.BasementReasons, err = applyList(c.BasementReasons, p.BasementReasons, func(r HardLuck) string { return r.ID }); err != nil {
			return nil, fmt.Errorf("pack %s, basement reasons: %w", p.Ref.ID, err)
		}
		if c.QuestWants, err = applyList(c.QuestWants, p.QuestWants, func(w QuestWant) string { return w.ID }); err != nil {
			return nil, fmt.Errorf("pack %s, quest wants: %w", p.Ref.ID, err)
		}
		if c.Keepsakes, err = applyList(c.Keepsakes, p.Keepsakes, func(k Keepsake) string { return k.ID }); err != nil {
			return nil, fmt.Errorf("pack %s, keepsakes: %w", p.Ref.ID, err)
		}
		if c.GivenNames, err = applyList(c.GivenNames, p.GivenNames, func(n NameEntry) string { return n.ID }); err != nil {
			return nil, fmt.Errorf("pack %s, given names: %w", p.Ref.ID, err)
		}
		if c.FamilyNames, err = applyList(c.FamilyNames, p.FamilyNames, func(n NameEntry) string { return n.ID }); err != nil {
			return nil, fmt.Errorf("pack %s, family names: %w", p.Ref.ID, err)
		}
		if c.StreetNames, err = applyList(c.StreetNames, p.StreetNames, func(n NameEntry) string { return n.ID }); err != nil {
			return nil, fmt.Errorf("pack %s, street names: %w", p.Ref.ID, err)
		}
		if c.Businesses, err = applyList(c.Businesses, p.Businesses, func(k BusinessKind) string { return k.ID }); err != nil {
			return nil, fmt.Errorf("pack %s, businesses: %w", p.Ref.ID, err)
		}
		if c.Laws, err = applyList(c.Laws, p.Laws, func(o catalog.LawOffice) string { return o.ID }); err != nil {
			return nil, fmt.Errorf("pack %s, laws: %w", p.Ref.ID, err)
		}
		if c.Epigraphs, err = applyList(c.Epigraphs, p.Epigraphs, func(e Epigraph) string { return e.ID }); err != nil {
			return nil, fmt.Errorf("pack %s, epigraphs: %w", p.Ref.ID, err)
		}
		if c.Settings, err = applyList(c.Settings, p.Settings, func(l SettingLine) string { return l.ID }); err != nil {
			return nil, fmt.Errorf("pack %s, setting: %w", p.Ref.ID, err)
		}
		if c.Currencies, err = applyList(c.Currencies, p.Currencies, func(m Currency) string { return m.ID }); err != nil {
			return nil, fmt.Errorf("pack %s, currencies: %w", p.Ref.ID, err)
		}
		if c.Materials, err = applyList(c.Materials, p.Materials, func(m Material) string { return m.ID }); err != nil {
			return nil, fmt.Errorf("pack %s, materials: %w", p.Ref.ID, err)
		}
		if c.ThingKinds, err = applyList(c.ThingKinds, p.ThingKinds, func(k ThingKind) string { return k.ID }); err != nil {
			return nil, fmt.Errorf("pack %s, thing kinds: %w", p.Ref.ID, err)
		}
		if c.SupplyLinks, err = applyList(c.SupplyLinks, p.SupplyLinks, func(l SupplyLink) string { return l.ID }); err != nil {
			return nil, fmt.Errorf("pack %s, supply links: %w", p.Ref.ID, err)
		}
		if c.Wares, err = applyList(c.Wares, p.Wares, func(w PackWare) string { return w.ID }); err != nil {
			return nil, fmt.Errorf("pack %s, wares: %w", p.Ref.ID, err)
		}
		if p.SupplyLinks != nil && p.SupplyLinks.Mode == ListReplace {
			c.OwnSupplyLinks = true // Its list is the whole of it: the workplace's own links go too.
		}
		if c.Weapons, err = applyList(c.Weapons, p.Weapons, func(w Weapon) string { return w.ID }); err != nil {
			return nil, fmt.Errorf("pack %s, weapons: %w", p.Ref.ID, err)
		}
		if c.Motives, err = applyList(c.Motives, p.Motives, func(m Motive) string { return m.ID }); err != nil {
			return nil, fmt.Errorf("pack %s, motives: %w", p.Ref.ID, err)
		}
		if c.MysteryNarration, err = applyList(c.MysteryNarration, p.MysteryNarration, func(n NarrationLine) string { return n.ID }); err != nil {
			return nil, fmt.Errorf("pack %s, mystery narration: %w", p.Ref.ID, err)
		}
		if c.Values, err = applyList(c.Values, p.Values, func(v Value) string { return v.ID }); err != nil {
			return nil, fmt.Errorf("pack %s, values: %w", p.Ref.ID, err)
		}
		if c.Goals, err = applyList(c.Goals, p.Goals, func(g Goal) string { return g.ID }); err != nil {
			return nil, fmt.Errorf("pack %s, goals: %w", p.Ref.ID, err)
		}
		if c.Plays, err = applyList(c.Plays, p.Plays, func(x Play) string { return x.ID }); err != nil {
			return nil, fmt.Errorf("pack %s, plays: %w", p.Ref.ID, err)
		}
		for _, theme := range p.Themes {
			if !slices.Contains(c.Themes, theme) {
				c.Themes = append(c.Themes, theme)
			}
		}
		if err := c.Rules.merge(p.Rules); err != nil {
			return nil, err
		}
		if p.Shadow != nil {
			if err := p.Shadow.validate(); err != nil {
				return nil, err
			}
			c.Shadow = p.Shadow
		}
		c.Words = append(c.Words, p.Words...)
		if err := validVoice(p.Voice); err != nil {
			return nil, fmt.Errorf("pack %s: %w", p.Ref.ID, err)
		}
		if p.Speech != "" {
			m := SpeechMod{Pack: p.Ref.ID, Name: p.Speech, Lines: maps.Clone(p.Voice)}
			if err := validSpeech(m); err != nil {
				return nil, fmt.Errorf("pack %s: %w", p.Ref.ID, err)
			}
			c.Speech, p.Voice = append(c.Speech, m), nil
		}
		for id, line := range p.Voice {
			if c.Voice == nil {
				c.Voice, c.VoiceFrom = map[string]string{}, map[string]string{}
			}
			c.Voice[id], c.VoiceFrom[id] = line, p.Ref.ID
		}
		if err := validPackLines(p.Lines); err != nil {
			return nil, fmt.Errorf("pack %s: %w", p.Ref.ID, err)
		}
		for id, line := range p.Lines {
			if c.Lines == nil {
				c.Lines, c.LinesFrom = map[string]string{}, map[string]string{}
			}
			if _, taken := c.Lines[id]; taken {
				return nil, fmt.Errorf("pack %s: line %q is already brought by another pack", p.Ref.ID, id)
			}
			c.Lines[id], c.LinesFrom[id] = line, p.Ref.ID
		}
	}
	slices.Sort(c.Themes)
	slices.Sort(c.AdultPacks)
	if err := c.validate(); err != nil {
		return nil, err
	}
	return c, nil
}

func applyList[T any](list []T, edit *ListEdit[T], id func(T) string) ([]T, error) {
	if edit == nil {
		return list, nil
	}
	if len(edit.Entries) == 0 {
		return nil, fmt.Errorf("a list edit needs entries")
	}
	index := func(list []T, key string) int { return slices.IndexFunc(list, func(e T) bool { return id(e) == key }) }
	switch edit.Mode {
	case "", ListAdd:
		for _, e := range edit.Entries {
			if index(list, id(e)) >= 0 {
				return nil, fmt.Errorf("entry %q is already in the list; use mode change to change it", id(e))
			}
			list = append(slices.Clip(list), e)
		}
	case ListChange:
		list = slices.Clone(list)
		for _, e := range edit.Entries {
			i := index(list, id(e))
			if i < 0 {
				return nil, fmt.Errorf("entry %q isn't in the list to change", id(e))
			}
			list[i] = e
		}
	case ListReplace:
		list = slices.Clone(edit.Entries)
	default:
		return nil, fmt.Errorf("unknown mode %q", edit.Mode)
	}
	return list, nil
}

// plainText reports whether a string is one line of printable text of a sensible length.
func plainText(s string, longest int) bool {
	if s == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > longest || strings.TrimSpace(s) != s {
		return false
	}
	for _, r := range s {
		if !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}

func checkList[T any](name string, list []T, id func(T) string, entry func(T) bool) error {
	if len(list) == 0 || len(list) > maxListEntries {
		return fmt.Errorf("%s: a list needs 1 to %d entries", name, maxListEntries)
	}
	seen := map[string]bool{}
	for _, e := range list {
		if !ValidPackID(id(e)) || seen[id(e)] || !entry(e) {
			return fmt.Errorf("%s: invalid or repeated entry %q", name, id(e))
		}
		seen[id(e)] = true
	}
	return nil
}

func (c *TownContent) validate() error {
	seen := map[string]bool{}
	for _, p := range c.Packs {
		if !ValidPackID(p.ID) || p.Version < 1 || seen[p.ID] {
			return fmt.Errorf("invalid or repeated pack %q", p.ID)
		}
		seen[p.ID] = true
	}
	if !slices.IsSorted(c.Themes) || len(slices.Compact(slices.Clone(c.Themes))) != len(c.Themes) {
		return fmt.Errorf("themes must be sorted and not repeated")
	}
	if !slices.IsSorted(c.AdultPacks) || len(slices.Compact(slices.Clone(c.AdultPacks))) != len(c.AdultPacks) {
		return fmt.Errorf("adult packs must be sorted and not repeated")
	}
	for _, id := range c.AdultPacks {
		if !seen[id] {
			return fmt.Errorf("adult pack %q isn't one this town was made with", id)
		}
	}
	if c.Shadow != nil {
		if err := c.Shadow.validate(); err != nil {
			return err
		}
	}
	if err := validateWords(c.Words); err != nil {
		return err
	}
	if err := validVoice(c.Voice); err != nil {
		return err
	}
	for _, m := range c.Speech {
		if err := validSpeech(m); err != nil {
			return err
		}
	}
	if err := validPackLines(c.Lines); err != nil {
		return err
	}
	for _, theme := range c.Themes {
		if !slices.Contains(knownThemes, theme) {
			return fmt.Errorf("unknown theme %q", theme)
		}
	}
	for name, list := range map[string][]NameEntry{"given names": c.GivenNames, "family names": c.FamilyNames} {
		if len(list) == 0 {
			continue // A save from before townVersion has none, and uses the base game's.
		}
		if err := checkList(name, list, func(n NameEntry) string { return n.ID }, func(n NameEntry) bool {
			return plainText(n.Name, 40) && !strings.ContainsAny(n.Name, " {}")
		}); err != nil {
			return err
		}
	}
	if len(c.StreetNames) > 0 {
		if err := checkList("street names", c.StreetNames, func(n NameEntry) string { return n.ID }, func(n NameEntry) bool {
			return plainText(n.Name, 40) && !strings.ContainsAny(n.Name, "{}")
		}); err != nil {
			return err
		}
	}
	if err := c.validMystery(); err != nil {
		return err
	}
	if len(c.Values) > 0 {
		if err := checkList("values", c.Values, func(v Value) string { return v.ID }, validValueEntry); err != nil {
			return err
		}
	}
	if len(c.Goals) > 0 {
		if err := checkList("goals", c.Goals, func(g Goal) string { return g.ID }, validGoalEntry); err != nil {
			return err
		}
	}
	if len(c.Plays) > 0 {
		if err := checkList("plays", c.Plays, func(x Play) string { return x.ID }, validPlayEntry); err != nil {
			return err
		}
	}
	if len(c.Settings) > 0 {
		if err := checkList("setting", c.Settings, func(l SettingLine) string { return l.ID }, validSettingLine); err != nil {
			return err
		}
	}
	if len(c.Currencies) > 0 {
		if err := checkList("currencies", c.Currencies, func(m Currency) string { return m.ID }, func(m Currency) bool { return m.One != "" && m.Many != "" }); err != nil {
			return err
		}
	}
	if len(c.Materials) > 0 {
		if err := checkList("materials", c.Materials, func(m Material) string { return m.ID }, validMaterial); err != nil {
			return err
		}
	}
	if len(c.ThingKinds) > 0 {
		if err := checkList("thing_kinds", c.ThingKinds, func(k ThingKind) string { return k.ID }, validThingKind); err != nil {
			return err
		}
	}
	if len(c.SupplyLinks) > 0 {
		if err := checkList("supply_links", c.SupplyLinks, func(l SupplyLink) string { return l.ID }, validSupplyLink); err != nil {
			return err
		}
	}
	if len(c.Epigraphs) > 0 {
		if err := checkList("epigraphs", c.Epigraphs, func(e Epigraph) string { return e.ID }, validEpigraph); err != nil {
			return err
		}
	}
	if len(c.Laws) > 0 {
		if err := checkList("laws", c.Laws, func(o catalog.LawOffice) string { return o.ID }, validLawOffice); err != nil {
			return err
		}
	}
	if len(c.Businesses) > 0 {
		if err := checkList("businesses", c.Businesses, func(k BusinessKind) string { return k.ID }, validBusinessKind); err != nil {
			return err
		}
	}
	if len(c.Wares) > 0 {
		if err := checkList("wares", c.Wares, func(w PackWare) string { return w.ID }, validPackWare); err != nil {
			return err
		}
	}
	if err := checkList("basement reasons", c.BasementReasons, func(r HardLuck) string { return r.ID }, func(r HardLuck) bool {
		// The only placeholder is {host}.
		rest := strings.ReplaceAll(r.Story, "{host}", "")
		return plainText(r.Story, 300) && !strings.ContainsAny(rest, "{}")
	}); err != nil {
		return err
	}
	if err := checkList("quest wants", c.QuestWants, func(w QuestWant) string { return w.ID }, func(w QuestWant) bool {
		return plainText(w.Item, 40)
	}); err != nil {
		return err
	}
	return checkList("keepsakes", c.Keepsakes, func(k Keepsake) string { return k.ID }, func(k Keepsake) bool {
		return plainText(k.Name, 40) && plainText(k.Use, 300)
	})
}

func (b *Town) reasonList() []HardLuck {
	if b.Content != nil {
		return b.Content.BasementReasons
	}
	return basementReasons
}

func (b *Town) questWantList() []QuestWant {
	wants := questWants
	if b.Content != nil {
		wants = b.Content.QuestWants
	}
	// The built-in utensil request follows the generated object. Explicit
	// replacements in a content pack continue to name the pack's own items.
	if b.SupplyHolder != "" {
		for i, w := range wants {
			if w == questWants[0] {
				wants = slices.Clone(wants)
				wants[i] = QuestWant{"starting-utensil", b.Entities[b.startingUtensilID()].Name}
				break
			}
		}
	}
	return wants
}

func (b *Town) keepsakeKinds() []Keepsake {
	if b.Content != nil {
		return b.Content.Keepsakes
	}
	return keepsakes
}

// suppliableWants are the wants this town can supply: an item somewhere in
// town by that name, or a sprig from a planter.
func (b *Town) suppliableWants() []QuestWant {
	var wants []QuestWant
	for _, w := range b.questWantList() {
		supplied := false
		for _, e := range b.Entities {
			if (e.Kind == Item && e.Name == w.Item) || (e.Kind == Planter && w.Item == "mint sprig") {
				supplied = true
				break
			}
		}
		if supplied {
			wants = append(wants, w)
		}
	}
	return wants
}

// ContentPacks lists the packs a town was made with.
func (b *Town) ContentPacks() []PackRef {
	if b.Content == nil {
		return nil
	}
	return b.Content.Packs
}

// PackWare is something a pack's shop sells: a kind of business, a name, and
// the range its price is drawn from. Use is what it's for, as a catalog ware's
// is (shop_needs.go); "toy" is a grown-up's toy, where a pack allows them.
type PackWare struct {
	ID          string
	Kind        string
	Name        string
	Least, Most int64
	Use         string `json:",omitempty"`
}

var packWareUses = []string{"", wareStaple, wareTreat, wareGift, wareUseful, wareHobby, wareToy}

func validPackWare(w PackWare) bool {
	return ValidPackID(w.Kind) && plainText(w.Name, 40) && !strings.ContainsAny(w.Name, "{}") &&
		w.Least >= 1 && w.Most >= w.Least && w.Most <= 10000 && slices.Contains(packWareUses, w.Use)
}

func (b *Town) validContent() error {
	if b.Content == nil {
		return nil
	}

	return b.Content.validate()
}
