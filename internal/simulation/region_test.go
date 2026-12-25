// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

// A Midwest town (owner, 21 December 2026): its places go by their Midwest
// names unless the setting names them for its time, its streets are Midwest
// streets, and it counts in dollars (owner, 23 December 2026). An English
// town is as before, and the seed picks either.
func TestAMidwestTown(t *testing.T) {
	t.Parallel()
	mid, err := fullTown(TownSetup{Region: regionMidwest, Setting: "present-day"}).NewCoordinator(Scope{"town", "main"}, 7)
	if err != nil {
		t.Fatal(err)
	}
	eng, err := fullTown(TownSetup{Region: regionEnglish, Setting: "present-day"}).NewCoordinator(Scope{"town", "main"}, 7)
	if err != nil {
		t.Fatal(err)
	}
	m, e := mid.town, eng.town
	if m.region() != regionMidwest || e.region() != regionEnglish {
		t.Fatal(m.Region, e.Region)
	}
	if nameIn(m.StreetName(), streetNames) || !nameIn(m.StreetName(), midwestStreetNames) {
		t.Fatal("a Midwest town's street:", m.StreetName())
	}
	for _, s := range m.SideStreets {
		if name := m.sideStreetName(s.Name); nameIn(name, sideStreetNames) || name == "" {
			t.Fatal("a Midwest side street:", name)
		}
	}
	if got := m.amount(340); got != "$3.40" || m.amount(75) != "75 cents" || m.amount(1) != "1 cent" { // Cents and pence.
		t.Fatal(got)
	}
	if got := e.amount(340); got != "£3.40" || e.amount(40) != "40p" || e.amount(300) != "£3" {
		t.Fatal("an English town counts in pounds (owner, 24 December 2026):", got)
	}
	english := map[string]string{"tea-room": "tea room", "greengrocer": "greengrocer's", "pharmacy": "pharmacy", "fishmonger": "fishmonger's", "pub": "pub"}
	midwest := map[string]string{"tea-room": "diner", "greengrocer": "grocery store", "pharmacy": "drugstore", "fishmonger": "bait and tackle shop", "pub": "tavern"}
	seen := 0
	for _, biz := range m.Businesses {
		if want, ok := midwest[biz.Kind]; ok {
			seen++
			if !strings.Contains(m.kindOf(&biz).Name, want) {
				t.Fatalf("a Midwest %s is called %q", biz.Kind, m.kindOf(&biz).Name)
			}
		}
	}
	for _, biz := range e.Businesses {
		if want, ok := english[biz.Kind]; ok && !strings.Contains(e.kindOf(&biz).Name, want) {
			t.Fatalf("an English %s is called %q", biz.Kind, e.kindOf(&biz).Name)
		}
	}
	if seen == 0 {
		t.Log("none of the renamed kinds in this town")
	}
	regions := map[string]bool{}
	for seed := int64(1); seed <= 12; seed++ {
		town := &Town{Seed: seed}
		if _, err := town.pickRegion(TownSetup{}); err != nil {
			t.Fatal(err)
		}
		regions[town.Region] = true
	}
	if len(regions) != 2 {
		t.Fatal("the seed always picks the same region:", regions)
	}
	if _, err := (&Town{Seed: 1}).pickRegion(TownSetup{Region: "lapland"}); err == nil {
		t.Fatal("an unknown region was taken")
	}
	if (&Town{}).region() != regionEnglish {
		t.Fatal("a town from before regions isn't English")
	}
}

func nameIn(name string, list []NameEntry) bool {
	for _, n := range list {
		if n.Name == name {
			return true
		}
	}
	return false
}

// A pack's lists start from the base game's English ones: a Midwest town
// swaps those for its own and keeps what the pack added, and a pack that
// replaced a list keeps its own.
func TestRegionKeepsAPacksOwn(t *testing.T) {
	t.Parallel()
	b := &Town{Region: regionMidwest}
	mine := NameEntry{ID: "moon-street", Name: "Moon Street"}
	got := regional(b, append(slices.Clone(streetNames), mine), streetNames, midwestStreetNames)
	if !slices.Contains(got, mine) || !slices.Contains(got, midwestStreetNames[0]) || slices.Contains(got, streetNames[0]) {
		t.Fatal(got)
	}
	if got := regional(b, []NameEntry{mine}, streetNames, midwestStreetNames); !slices.Equal(got, []NameEntry{mine}) {
		t.Fatal("a pack's own list was changed:", got)
	}
	shells := Currency{"shell", "shell", "shells"}
	b.Content = &TownContent{Currencies: append(slices.Clone(currencies), shells)}
	if list := b.currencyList(); !slices.Contains(list, dollars) || !slices.Contains(list, shells) || slices.Contains(list, currencies[0]) {
		t.Fatal(list)
	}
	if got := regional(&Town{}, streetNames, streetNames, midwestStreetNames); !slices.Equal(got, streetNames) {
		t.Fatal("an English town's list changed")
	}
}

// How someone talks comes from where they grew up (owner, 23 December 2026):
// in a local town most talk its way and a seeded few another; in a mixed town
// it's about even; the player talks the way of where they chose to grow up;
// and a word tagged for a region is said only by those who grew up there.
func TestTalkComesFromWhereYouGrewUp(t *testing.T) {
	t.Parallel()
	b := fullTownCoordinator(t, 7).town
	b.Region, b.PlayerGrewUp = regionMidwest, ""
	count := func(mix string) (here, away int) {
		b.TalkMix = mix
		for id, e := range b.Entities {
			if e.Kind != Actor || id == b.playerID() {
				continue
			}
			if b.grewUp(id) == regionMidwest {
				here++
			} else {
				away++
			}
		}
		return
	}
	if here, away := count(talkLocal); away == 0 || away*3 > here {
		t.Fatal("a local town:", here, away)
	}
	if here, away := count(talkMixed); here == 0 || away == 0 || here > 3*away || away > 3*here {
		t.Fatal("a mixed town:", here, away)
	}
	if here, away := count(""); away != 0 {
		t.Fatal("a town from before the mix has incomers:", here, away)
	}
	if b.grewUp(b.playerID()) != regionMidwest || b.grewUp("") != regionMidwest {
		t.Fatal("the player, or the narration, doesn't follow the town")
	}
	b.PlayerGrewUp = regionEnglish
	if b.grewUp(b.playerID()) != regionEnglish {
		t.Fatal("the player's own pick is lost")
	}
	b.TalkMix = talkMixed
	var local, incomer string
	for id, e := range b.Entities {
		if e.Kind == Actor && id != b.playerID() {
			if b.grewUp(id) == regionMidwest {
				local = id
			} else {
				incomer = id
			}
		}
	}
	ope := TaggedWord{Word: "Ope", Tags: map[string]string{"region": regionMidwest}}
	if !b.fitsWord(ope, wordMoment{person: local}) || b.fitsWord(ope, wordMoment{person: incomer}) || !b.fitsWord(ope, wordMoment{}) {
		t.Fatal("a Midwest word goes by the wrong person")
	}
	town := &Town{Seed: 3}
	if err := town.pickTalk(TownSetup{TalkMix: "babel"}); err == nil {
		t.Fatal("an unknown mix was taken")
	}
	if err := town.pickTalk(TownSetup{GrewUp: regionMidwest}); err != nil || town.PlayerGrewUp != regionMidwest || town.TalkMix == "" {
		t.Fatal(err, town.PlayerGrewUp, town.TalkMix)
	}
}

// A Midwest speaker spells the American way and says mom and sidewalk; an
// English one doesn't; narration follows the town.
func TestMidwestSpelling(t *testing.T) {
	t.Parallel()
	b := fullTownCoordinator(t, 7).town
	b.Region, b.TalkMix = regionMidwest, talkMixed
	got := b.spelled("An autumn evening. My mum's favourite colour is grey, and the Pavement is wet by the car park.", regionMidwest)
	if want := "A fall evening. My mom's favorite color is gray, and the Sidewalk is wet by the parking lot."; got != want {
		t.Fatalf("%q", got)
	}
	if got := b.spelled("My mum's favourite colour.", regionEnglish); got != "My mum's favourite colour." {
		t.Fatal(got)
	}
	line := b.lineAt("sky-lamps-still-on", "", map[string]string{"street": "Main Street"}, wordMoment{tick: 1})
	if !strings.Contains(line, "color of") {
		t.Fatal("narration in a Midwest town:", line)
	}
	b.Region = regionEnglish
	if line := b.lineAt("sky-lamps-still-on", "", map[string]string{"street": "Main Street"}, wordMoment{tick: 1}); !strings.Contains(line, "colour of") {
		t.Fatal("narration in an English town:", line)
	}
}

// "Yeah, no" (owner, 22 December 2026): said only by Midwest folk with the
// habit, never by the player or an incomer; on easy the line says what it
// means, and on hard it doesn't.
func TestYeahNo(t *testing.T) {
	t.Parallel()
	b := fullTownCoordinator(t, 7).town
	b.Region, b.TalkMix = regionMidwest, talkMixed
	form := TaggedWord{Word: "Yeah, no, yeah.", Tags: map[string]string{"region": regionMidwest, "habit": habitYeahNo}}
	says, not := 0, 0
	for id, e := range b.Entities {
		if e.Kind != Actor {
			continue
		}
		fits := b.fitsWord(form, wordMoment{person: id})
		if fits && (id == b.playerID() || b.grewUp(id) != regionMidwest) {
			t.Fatal("said by", id)
		}
		if fits {
			says++
		} else if b.grewUp(id) == regionMidwest {
			not++
		}
	}
	if says == 0 || not == 0 {
		t.Fatal("everyone or nobody has the habit:", says, not)
	}
	var speaker string
	for id := range b.Entities {
		if b.saysYeahNo(id) {
			speaker = id
			break
		}
	}
	b.Difficulty = Easy
	if got := b.yeahNoNote("“Yeah, no, yeah. Not a word.”", speaker); got != "“Yeah, no, yeah. Not a word.” // Sorry, but yes." {
		t.Fatal(got)
	}
	if got := b.yeahNoNote("Oh, you betcha.", speaker); got != "Oh, you betcha. // Yes, happy to." {
		t.Fatal(got)
	}
	if got := b.yeahNoNote("I know, yeah.", speaker); got != "I know, yeah." {
		t.Fatal("a note on a line with no form in it:", got)
	}
	if got := b.yeahNoNote("Yeah, no.", speaker); got != "Yeah, no. // No, softened." {
		t.Fatal(got)
	}
	b.Difficulty = Hard
	if got := b.yeahNoNote("Yeah, no, yeah.", speaker); got != "Yeah, no, yeah." {
		t.Fatal("a note on hard:", got)
	}
}

// The look of a Midwest town, in words: its skyline has a grain elevator or a
// water tower among the roofs, and heavy cloud can be tornado weather.
func TestTheLookOfAMidwestTown(t *testing.T) {
	t.Parallel()
	b := fullTownCoordinator(t, 7).town
	seen := map[string]bool{}
	for _, region := range Regions() {
		b.Region = region
		for n := range 200 {
			m := wordMoment{tick: 1, key: strconv.Itoa(n)}
			for _, id := range []string{"sky-weathervane", "sky-held-breath"} {
				line := b.lineAt(id, "", map[string]string{"street": "Elm Street"}, m)
				if strings.Contains(line, "{") {
					t.Fatal(line)
				}
				for _, w := range []string{"grain elevator", "water tower", "silos", "Tornado weather"} {
					if strings.Contains(line, w) {
						seen[region+" "+w] = true
					}
				}
			}
		}
	}
	if seen["english grain elevator"] || seen["english Tornado weather"] || !seen["midwest Tornado weather"] || !seen["midwest grain elevator"] && !seen["midwest water tower"] {
		t.Fatal(seen)
	}
}

// Real money by region in the past and present; the made-up money is for
// the future settings (owner, 24 December 2026; money.go).
func TestMoneyBySettingAndRegion(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ region, setting, want string }{
		{regionEnglish, "twenties", "pound"},
		{regionMidwest, "fifties", "dollar"},
		{regionEnglish, "garden-town", ""},
		{regionMidwest, "colony", ""},
	} {
		co, err := fullTown(TownSetup{Region: c.region, Setting: c.setting}).NewCoordinator(Scope{"town", "main"}, 7)
		if err != nil {
			t.Fatal(err)
		}
		got := co.town.currency().One
		if c.want != "" && got != c.want || c.want == "" && (got == "pound" || got == "dollar") {
			t.Fatal(c.region, c.setting, "counts in", got)
		}
	}
}
