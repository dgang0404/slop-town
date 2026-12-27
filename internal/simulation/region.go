// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Regions (owner, 21 December 2026, by the question tool): a town is English,
// as every town was before, or Midwest, chosen in the new-game menu with
// Surprise me leaving it to the seed. A Midwest town calls its places by
// their Midwest names, has Midwest streets, counts in dollars (owner, 23
// December 2026, by the question tool) and says the words tagged for it.
const (
	regionEnglish = "english"
	regionMidwest = "midwest"
)

// Regions are the regions a town can be in, for the new-game menu.
func Regions() []string { return []string{regionEnglish, regionMidwest} }

// region is the town's; a town from before there were regions is English.
func (b *Town) region() string {
	if b.Region == "" {
		return regionEnglish
	}
	return b.Region
}

// pickRegion sets the region asked for, or the seed's, and gives the places'
// names there by kind.
func (b *Town) pickRegion(setup TownSetup) (map[string]catalog.SettingPlace, error) {
	region := setup.Region
	if region != "" && !slices.Contains(Regions(), region) {
		return nil, fmt.Errorf("unknown region %q", region)
	}
	if region == "" {
		region = Regions()[seededSample(b.Seed, "region", 0)%uint64(len(Regions()))]
	}
	b.Region = region
	if err := b.pickTalk(setup); err != nil {
		return nil, err
	}
	names := map[string]catalog.SettingPlace{}
	if setup.RegionPlaces == nil || region == regionEnglish {
		return names, nil
	}
	all, err := setup.RegionPlaces()
	if err != nil {
		return nil, err
	}
	for _, p := range all[region] {
		names[p.Kind] = p
	}
	return names, nil
}

// regional is a list as the town's region has it. Every pack's lists start
// from the base game's English ones, so a Midwest town swaps those for its
// own and keeps whatever a pack added; a pack that replaced the list keeps
// its own.
func regional[T comparable](b *Town, list, english, midwest []T) []T {
	if b.region() != regionMidwest {
		return list
	}
	var out []T
	base := false
	for _, v := range list {
		if slices.Contains(english, v) {
			base = true
		} else {
			out = append(out, v)
		}
	}
	if base {
		out = append(slices.Clone(midwest), out...)
	}
	return out
}

// Who talks which way (owner, 23 December 2026, by the question tool): the
// town owns its places, streets and money, but how someone talks comes from
// where they grew up. The mix is the new-game menu's: mostly the town's way,
// with a seeded few from elsewhere, or an even seeded mix. The player picks
// where they grew up.
const (
	talkLocal = "local"
	talkMixed = "mixed"
	// incomerOutOf: in a local town, one in this many grew up elsewhere.
	incomerOutOf = 8
)

// TalkMixes are the new-game menu's choices of who talks the town's way.
func TalkMixes() []string { return []string{talkLocal, talkMixed} }

func (b *Town) pickTalk(setup TownSetup) error {
	if setup.TalkMix != "" && !slices.Contains(TalkMixes(), setup.TalkMix) {
		return fmt.Errorf("unknown talk mix %q", setup.TalkMix)
	}
	if setup.GrewUp != "" && !slices.Contains(Regions(), setup.GrewUp) {
		return fmt.Errorf("unknown region %q", setup.GrewUp)
	}
	mix := setup.TalkMix
	if mix == "" {
		mix = TalkMixes()[seededSample(b.Seed, "talk-mix", 0)%uint64(len(TalkMixes()))]
	}
	b.TalkMix, b.PlayerGrewUp = mix, setup.GrewUp
	return nil
}

// grewUp is the region someone grew up in, and talks like: the player's
// pick, or the seed's by the town's mix; with nobody, the town's own. A town
// from before the mix has everyone talking its way.
func (b *Town) grewUp(id string) string {
	town := b.region()
	if id == "" {
		return town
	}
	id = b.selfOf(id) // carry_on.go
	if id == b.playerID() {
		return cmp.Or(b.PlayerGrewUp, town)
	}
	var others []string
	for _, r := range Regions() {
		if r != town {
			others = append(others, r)
		}
	}
	if len(others) == 0 {
		return town
	}
	roll := seededSample(b.Seed, "grew-up/"+id, 0)
	switch b.TalkMix {
	case talkLocal:
		if roll%incomerOutOf != 0 {
			return town
		}
	case talkMixed:
		if roll%uint64(len(others)+1) == 0 {
			return town
		}
	default:
		return town
	}
	return others[(roll/incomerOutOf)%uint64(len(others))]
}

// A Midwest speaker spells the American way and says a few everyday words
// their own way (color, neighbor, sidewalk, mom), from the catalog's list
// "midwest_spelling", phrases first; narration takes the town's region.
type speller struct {
	phrases *strings.Replacer
	words   map[string]string
}

var spellWord = regexp.MustCompile(`[A-Za-z]+`)

func (b *Town) spelled(text, region string) string {
	if region != regionMidwest || text == "" {
		return text
	}
	if b.spellings == nil {
		sp := &speller{words: map[string]string{}}
		var phrases []string
		if b.hasWordList("midwest_spelling") {
			for _, pair := range b.wordList("midwest_spelling") {
				from, to, ok := strings.Cut(pair, "=")
				if !ok {
					continue
				}
				if strings.Contains(from, " ") || strings.Contains(from, "-") {
					phrases = append(phrases, from, to)
					if up := upperFirst(from); up != from {
						phrases = append(phrases, up, upperFirst(to))
					}
				} else {
					sp.words[from] = to
				}
			}
		}
		sp.phrases = strings.NewReplacer(phrases...)
		if len(sp.words) == 0 {
			return text // The catalog's words aren't loaded yet.
		}
		b.spellings = sp
	}
	text = b.spellings.phrases.Replace(text)
	return spellWord.ReplaceAllStringFunc(text, func(w string) string {
		if to, ok := b.spellings.words[w]; ok {
			return to
		}
		if to, ok := b.spellings.words[strings.ToLower(w[:1])+w[1:]]; ok && w[:1] != strings.ToLower(w[:1]) {
			return upperFirst(to)
		}
		return w
	})
}

// spelledTemplate is a line's template with a Midwest spelling outside its
// slots, so a slot's own name (such as {~grey}) stays as it is.
func (b *Town) spelledTemplate(template string) string {
	if b.region() != regionMidwest {
		return template
	}
	var out strings.Builder
	last := 0
	for _, at := range slotSpan.FindAllStringIndex(template, -1) {
		out.WriteString(b.spelled(template[last:at[0]], regionMidwest))
		out.WriteString(template[at[0]:at[1]])
		last = at[1]
	}
	out.WriteString(b.spelled(template[last:], regionMidwest))
	return out.String()
}

var slotSpan = regexp.MustCompile(`\{[^{}]*\}`)

func upperFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// "Yeah, no" and "no, yeah" (owner, 22 December 2026): the last word carries
// the answer, the first says "I heard you". Its forms are words tagged
// habit yeah-no, said by those who grew up in the Midwest and have the habit:
// seeded per person, outgoing or anxious people more. On easy, the line
// carries a note of what the form means (owner: "it will be funny").
const (
	habitYeahNo = "yeah-no"
	// yeahNoHabit: a seeded 0 to 10, said at this or more (fixed-numbers.md).
	yeahNoHabit = 6
)

func (b *Town) saysYeahNo(id string) bool {
	e, ok := b.Entities[id]
	if !ok || e.Kind != Actor || id == b.playerID() || b.grewUp(id) != regionMidwest {
		return false
	}
	n := b.rangeFor("yeah-no/habit/"+id, 0, 10)
	if e.Outgoing >= outgoingLevel {
		n += 2
	}
	if b.moodState(id) == "anxious" {
		n += 2
	}
	return n >= yeahNoHabit
}

// yeahNoNote adds, on easy, what a "yeah, no" in the line means.
func (b *Town) yeahNoNote(line, speaker string) string {
	if b.difficulty() != Easy || speaker == "" || !strings.Contains(strings.ToLower(line), "yeah") && !strings.Contains(strings.ToLower(line), "you bet") || !b.hasWordList("yeah_no_means") {
		return line
	}
	for _, pair := range b.wordList("yeah_no_means") { // Longest first.
		form, means, ok := strings.Cut(pair, "=")
		if ok && strings.Contains(line, form) {
			return line + " // " + means + "."
		}
	}
	return line
}

// dollars are a Midwest town's money.
var dollars = Currency{"dollar", "dollar", "dollars"}

// midwestStreetNames are a Midwest town's main streets: trees, the prairie,
// the railroad depot, and numbers.
var midwestStreetNames = []NameEntry{
	{ID: "main-street", Name: "Main Street"}, {ID: "elm-street", Name: "Elm Street"}, {ID: "maple-avenue", Name: "Maple Avenue"},
	{ID: "depot-street", Name: "Depot Street"}, {ID: "prairie-road", Name: "Prairie Road"}, {ID: "second-street", Name: "Second Street"},
	{ID: "cottonwood-avenue", Name: "Cottonwood Avenue"}, {ID: "county-road-nine", Name: "County Road 9"},
}

// midwestSideStreetNames are more for side streets only.
var midwestSideStreetNames = []NameEntry{
	{ID: "oak-street", Name: "Oak Street"}, {ID: "walnut-street", Name: "Walnut Street"}, {ID: "third-street", Name: "Third Street"},
	{ID: "fourth-street", Name: "Fourth Street"}, {ID: "church-street", Name: "Church Street"}, {ID: "mill-road", Name: "Mill Road"},
	{ID: "lincoln-avenue", Name: "Lincoln Avenue"}, {ID: "birch-lane", Name: "Birch Lane"}, {ID: "orchard-drive", Name: "Orchard Drive"},
	{ID: "sunflower-court", Name: "Sunflower Court"}, {ID: "elevator-road", Name: "Elevator Road"}, {ID: "creek-road", Name: "Creek Road"},
	{ID: "hickory-street", Name: "Hickory Street"}, {ID: "linden-avenue", Name: "Linden Avenue"}, {ID: "park-avenue", Name: "Park Avenue"},
	{ID: "school-street", Name: "School Street"}, {ID: "fairground-road", Name: "Fairground Road"}, {ID: "willow-drive", Name: "Willow Drive"},
}

// midwestNamePrefixes name a side street after another when the names run
// out: “North Elm Street”.
var midwestNamePrefixes = []string{"North", "South", "East", "West"}
