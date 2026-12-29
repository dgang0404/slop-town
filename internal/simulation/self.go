// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Self is who the player asked to be when the town was made (owner, 19
// December 2026). Anything left empty is the seed's, as everything is for
// everyone else, and what's asked for is always something the seed could have
// drawn: a nature is asked for in words, and the seed picks the level within
// them. It's kept with the town, as the same seed and picks make the same one.
type Self struct {
	Name       string            `json:",omitempty"`
	Pronouns   string            `json:",omitempty"` // "she", "he" or "they".
	Identity   string            `json:",omitempty"` // By its label, such as "trans woman".
	Attraction string            `json:",omitempty"` // As it's said: "women", "no one".
	Nature     map[string]string `json:",omitempty"` // A trait or an ability: SelfLow, SelfMiddle or SelfHigh.
	Look       map[string]string `json:",omitempty"` // A part of their look, as it's told (looks.go).
	Genitals   string            `json:",omitempty"` // penis, vulva or both. Empty is the seed's (body.go).
	CloseLike  string            `json:",omitempty"` // What they like in bed, where a pack allows it. Empty is the seed's.
	ClosePace  string            `json:",omitempty"` // How hard they like it: gentle, even or hard. Empty is the seed's.
	ClosePlay  string            `json:",omitempty"` // Agreed play they want: held, led or watched. Empty is the seed's.
	// ReasonWords are the words picked in why they're in town, by list name
	// (reason_words.go).
	ReasonWords map[string]string `json:",omitempty"`
	Shadow      []string          `json:",omitempty"` // The sides that are strong, by key, or NoShadow alone.
	Hobbies     []string          `json:",omitempty"` // One to three kinds.
	Instrument  string            `json:",omitempty"` // What they play, one of Instruments (playing_music.go).
	Songs       []string          `json:",omitempty"` // Up to three of the pieces there are, by ID (songs.go).
	Hope        string            `json:",omitempty"` // A goal's ID. One that has already come true is left to the seed.
	Home        string            `json:",omitempty"` // A kind of home, whatever the difficulty.
	Eyesight    string            `json:",omitempty"` // EyesightGood or EyesightWeak (spectacles.go).
	Purse       string            `json:",omitempty"` // SelfLow, SelfMiddle or SelfHigh of what a purse here can hold.
	Age         int               `json:",omitempty"` // From YoungestAge to OldestAge (birthdays.go).
	BornMonth   string            `json:",omitempty"` // One of Months, as it was typed, and
	BornDay     string            `json:",omitempty"` // the day of it, from "1"; its last, if it has fewer.
	Known       string            `json:",omitempty"` // Who knows them: KnownByAll, KnownAtWork or KnownByNone.
}

const (
	SelfLow     = "low"
	SelfMiddle  = "middle"
	SelfHigh    = "high"
	NoShadow    = "none"
	KnownByAll  = "everyone"
	KnownAtWork = "work"
	KnownByNone = "nobody"
)

// ErrNameTaken is a name someone in town already has.
var ErrNameTaken = errors.New("someone in town already has that name")

// selfTraits and selfAbilities are the levels each word stands for. An
// ability stops where townsfolk's own begin.
var (
	selfTraits    = map[string][2]int{SelfLow: {1, 3}, SelfMiddle: {4, 6}, SelfHigh: {7, 10}}
	selfAbilities = map[string][2]int{SelfLow: {2, 3}, SelfMiddle: {4, 6}, SelfHigh: {7, 8}}
)

// SelfTraits and SelfAbilities are what Self.Nature takes, in order.
func SelfTraits() []string { return append([]string{"outgoing"}, traitNames...) }
func SelfAbilities() []string {
	return []string{"strength", "walking", "intellect", "charm", "coordination", "perception", "endurance"}
}

// ShadowSide is a shadow side's key, and how it's said in ordinary words.
type ShadowSide struct{ Key, Said string }

func ShadowSides() []ShadowSide {
	var sides []ShadowSide
	for i, key := range shadowNames {
		sides = append(sides, ShadowSide{key, shadowPlain[i]})
	}
	return sides
}

func HobbyKinds() []string { return slices.Clone(hobbyKinds[:]) }

// HomeKinds are the homes a player can have, from the easiest to the hardest.
func HomeKinds() []string { return []string{houseHome, apartmentHome, vanHome, basementHome} }

// GoalsWith lists what people can hope for in a town made with these lists.
func GoalsWith(content *TownContent) []Goal {
	return (&Town{Content: content}).goalList()
}

// SelfName tidies a name the player typed, or says what's wrong with it.
func SelfName(typed string) (string, error) {
	words := strings.Fields(typed)
	if name := strings.Join(words, " "); name == strings.ToLower(name) {
		for i, w := range words { // Typed without capitals.
			r := []rune(w)
			r[0] = unicode.ToUpper(r[0])
			words[i] = string(r)
		}
	}
	name := strings.Join(words, " ")
	letters := 0
	for _, r := range name {
		if unicode.IsLetter(r) {
			letters++
		} else if !strings.ContainsRune(" -'’", r) {
			return "", errors.New("A name is letters, with spaces, hyphens or apostrophes.")
		}
	}
	first := []rune(name + " ")[0]
	if letters == 0 || !unicode.IsLetter(first) || unicode.IsLower(first) || !plainText(name, 40) {
		return "", errors.New("A name is 1 to 40 letters, beginning with a capital.")
	}
	return name, nil
}

func (s *Self) empty() bool {
	return s == nil || s.Name == "" && s.Pronouns == "" && s.Identity == "" && s.Attraction == "" && s.Genitals == "" && s.CloseLike == "" && s.ClosePace == "" && s.ClosePlay == "" && len(s.Nature) == 0 && len(s.Look) == 0 && len(s.Shadow) == 0 &&
		len(s.Hobbies) == 0 && len(s.Songs) == 0 && s.Instrument == "" && s.Hope == "" && s.Home == "" && s.Purse == "" && s.Eyesight == "" && s.Known == "" && len(s.ReasonWords) == 0 && s.Age == 0 && s.BornMonth == "" && s.BornDay == ""
}

// validate checks everything but the identity, which the catalog holds.
func (s *Self) validate(goals []Goal) error {
	if s == nil {
		return nil
	}
	if s.empty() {
		return fmt.Errorf("nothing asked of the player's self")
	}
	if s.Name != "" {
		if name, err := SelfName(s.Name); err != nil || name != s.Name {
			return fmt.Errorf("invalid player name %q", s.Name)
		}
	}
	if _, ok := givenPronouns[s.Pronouns]; s.Pronouns != "" && !ok {
		return fmt.Errorf("unknown pronouns %q", s.Pronouns)
	}
	for name, level := range s.Nature {
		if _, ok := selfTraits[level]; !ok || !slices.Contains(SelfTraits(), name) && !slices.Contains(SelfAbilities(), name) {
			return fmt.Errorf("unknown nature %q %q", name, level)
		}
	}
	if !validLook(s.Look) {
		return fmt.Errorf("invalid look %q", s.Look)
	}
	if s.Genitals != "" && !validGenitals(s.Genitals) {
		return fmt.Errorf("unknown genitals %q", s.Genitals)
	}
	if s.Identity != "" && s.Genitals != "" && !genitalsFit(s.Identity, s.Genitals) {
		return fmt.Errorf("that body does not fit %q", s.Identity)
	}
	if err := validSelfClose(s); err != nil {
		return err
	}
	only := func(what string, picked, all []string, most int) error {
		for i, p := range picked {
			if !slices.Contains(all, p) || slices.Contains(picked[:i], p) || len(picked) > most {
				return fmt.Errorf("invalid %s %q", what, picked)
			}
		}
		return nil
	}
	if !slices.Equal(s.Shadow, []string{NoShadow}) {
		if err := only("shadow sides", s.Shadow, shadowNames[:], shadowCount); err != nil {
			return err
		}
	}
	if err := only("hobbies", s.Hobbies, hobbyKinds[:], 3); err != nil {
		return err
	}
	if s.Instrument != "" && !slices.Contains(Instruments, s.Instrument) {
		return fmt.Errorf("unknown instrument %q", s.Instrument)
	}
	if err := validSongPicks(s.Songs); err != nil {
		return err
	}
	if s.Hope != "" && !slices.ContainsFunc(goals, func(g Goal) bool { return g.ID == s.Hope }) {
		return fmt.Errorf("there's no hope %q", s.Hope)
	}
	if s.Home != "" && !slices.Contains(HomeKinds(), s.Home) {
		return fmt.Errorf("unknown home %q", s.Home)
	}
	if s.Age != 0 && (s.Age < YoungestAge || s.Age > OldestAge) || s.BornMonth != "" && !slices.Contains(Months(), capitalize(s.BornMonth)) || s.BornDay != "" && !slices.Contains(BirthDays(), s.BornDay) {
		return fmt.Errorf("invalid age or birthday: %d, %q %q", s.Age, s.BornDay, s.BornMonth)
	}
	if s.Eyesight != "" && s.Eyesight != EyesightGood && s.Eyesight != EyesightWeak {
		return fmt.Errorf("unknown eyesight %q", s.Eyesight)
	}
	if _, ok := selfTraits[s.Purse]; s.Purse != "" && !ok {
		return fmt.Errorf("unknown purse %q", s.Purse)
	}
	if s.Known != "" && !slices.Contains([]string{KnownByAll, KnownAtWork, KnownByNone}, s.Known) {
		return fmt.Errorf("unknown acquaintance %q", s.Known)
	}
	return nil
}

// asked is what the player asked to be, never nil.
func (b *Town) asked() *Self {
	if b.Self == nil {
		return &Self{}
	}
	return b.Self
}

// askedLevel is the level of a trait or an ability the player asked for, or 0.
// The seed picks it within the words.
func (b *Town) askedLevel(name string) int {
	word := b.asked().Nature[name]
	if word == "" {
		return 0
	}
	ends := selfAbilities[word]
	if slices.Contains(SelfTraits(), name) {
		ends = selfTraits[word]
	}
	return ends[0] + int(seededSample(b.Seed, "self/"+name, 0)%uint64(ends[1]-ends[0]+1))
}

// askNature gives the player the nature and abilities they asked for.
func (b *Town) askNature(player *SpatialEntity) {
	for name, level := range map[string]*int{"outgoing": &player.Outgoing, "curious": &player.Curious, "careful": &player.Careful, "warm": &player.Warm, "nerves": &player.Nerves,
		"strength": &player.Strength, "walking": &player.Walking, "intellect": &player.Intellect, "charm": &player.Charm, "coordination": &player.Coordination, "perception": &player.Perception, "endurance": &player.EmotionalEndurance} {
		if asked := b.askedLevel(name); asked != 0 {
			*level = asked
		}
	}
}

// askIdentity gives the player the identity and attraction they asked for.
func (setup TownSetup) askIdentity(b *Town, drawn catalog.CastIdentity) (catalog.CastIdentity, error) {
	s := b.asked()
	if s.Identity == "" && s.Attraction == "" {
		return drawn, nil
	}
	if setup.Identities == nil {
		return drawn, fmt.Errorf("no identities to choose from")
	}
	identities, attractions, err := setup.Identities()
	if err != nil {
		return drawn, err
	}
	if s.Identity != "" {
		i := slices.IndexFunc(identities, func(c catalog.CastIdentity) bool { return c.Label == s.Identity })
		if i < 0 {
			return drawn, fmt.Errorf("there's no identity %q", s.Identity)
		}
		drawn.Label, drawn.Phrase = identities[i].Label, identities[i].Phrase
	}
	if s.Attraction != "" {
		if !slices.Contains(attractions, s.Attraction) {
			return drawn, fmt.Errorf("there's no attraction %q", s.Attraction)
		}
		drawn.Attraction = s.Attraction
	}
	return drawn, nil
}

// playerHome is the kind of home the player has: what they asked for, or
// their difficulty's.
func (b *Town) playerHome() string {
	if home := b.asked().Home; home != "" {
		return home
	}
	return homeFor(b.Difficulty)
}

// askedPurse narrows what a purse can hold to the part the player asked for.
func (b *Town) askedPurse(least, most int64) (int64, int64) {
	third := (most - least) / 3
	switch b.asked().Purse {
	case SelfLow:
		return least, least + third
	case SelfMiddle:
		return least + third, most - third
	case SelfHigh:
		return most - third, most
	}
	return least, most
}

// attractionLine says who the player is drawn to, on the look at the town:
// nothing else in the game would tell them.
func (b *Town) attractionLine() string {
	switch who := b.Entities[b.playerID()].Attraction; who {
	case "":
		return ""
	case "no one":
		return b.phrase("preview-drawn-to-no-one", "You don't find yourself drawn to anyone.")
	default:
		return b.fillPhrase("preview-drawn-to", "You're drawn to "+who+".", map[string]string{"who": who})
	}
}
