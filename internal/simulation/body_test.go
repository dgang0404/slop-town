// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// Every grown-up has a body, children have none, and identity doesn't pick it.
func TestEveryoneGrownHasABody(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	seen := map[string]int{}
	children := 0
	for _, id := range b.Residents() {
		if b.isChild(id) {
			children++
			if b.Entities[id].Genitals != "" || b.genitalsOf(id) != "" {
				t.Fatal("a child had a body named", id)
			}
			continue
		}
		g := b.Entities[id].Genitals
		if !validGenitals(g) {
			t.Fatal("missing body", id, g)
		}
		seen[g]++
	}
	if children == 0 || seen[GenitalsPenis] == 0 || seen[GenitalsVulva] == 0 {
		t.Fatal("bodies", seen, "children", children)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// The player can pick a body, and a trans woman's pick is kept as asked.
func TestThePlayerPicksABody(t *testing.T) {
	t.Parallel()
	setup := fullTown(TownSetup{Town: TownVillage, Self: &Self{Identity: "trans woman", Attraction: "women", Genitals: GenitalsPenis}})
	setup.Identities = lexicon.Identities
	c, err := setup.NewCoordinator(Scope{"town", "main"}, 11)
	if err != nil {
		t.Fatal(err)
	}
	me := c.town.playerID()
	if c.town.Entities[me].Genitals != GenitalsPenis || c.town.Entities[me].Identity != "trans woman" {
		t.Fatal(c.town.Entities[me].Genitals, c.town.Entities[me].Identity)
	}
	plain, err := fullTown(TownSetup{Town: TownVillage}).NewCoordinator(Scope{"town", "main"}, 11)
	if err != nil {
		t.Fatal(err)
	}
	if !validGenitals(plain.town.Entities[plain.town.playerID()].Genitals) {
		t.Fatal("the seed gave no body")
	}
	setup.Self = &Self{Genitals: "tail"}
	if _, err := setup.NewCoordinator(Scope{"town", "main"}, 11); err == nil {
		t.Fatal("took an unknown body")
	}
}

// A save from before bodies still opens, with a seeded body for each grown-up.
func TestASaveWithoutBodiesOpens(t *testing.T) {
	c, err := fullTown(TownSetup{Town: TownVillage}).NewCoordinator(Scope{"town", "main"}, 11)
	if err != nil {
		t.Fatal(err)
	}
	for id, e := range c.town.Entities {
		if e.Kind != Actor {
			continue
		}
		e.Genitals = ""
		c.town.Entities[id] = e
	}
	data, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	got, err := RestoreTown(data, "town", c.clock)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range got.Residents() {
		if got.isChild(id) {
			if got.Entities[id].Genitals != "" {
				t.Fatal("a child was given a body")
			}
			continue
		}
		if !validGenitals(got.Entities[id].Genitals) {
			t.Fatal("no body after restore", id)
		}
	}
}

func closeBodyPack(t *testing.T) *TownContent {
	t.Helper()
	lines := map[string]string{
		"words-cl_parts_penis": "cock", "words-cl_parts_vulva": "cunt", "words-cl_parts_both": "cock and cunt",
		"words-cl_ready_penis": "hard", "words-cl_ready_vulva": "wet", "words-cl_ready_both": "ready",
		"close-told-1":          "{name} looks at your {your_parts} and their {their_parts}.",
		"words-cl_stay_control": "Do it my way.", "close-stay-control": "{~cl_stay_control}",
		"words-cl_told_shadow_control": "{name} wants it their way.",
		"words-cl_mood_close":          "You're still warm from {name}.",
		"words-cl_mood_close_me":       "I was still warm from them.",
		"words-cl_likes":               "slow|kiss|lead|led|words|look",
	}
	c, err := ComposeContent([]Pack{{Ref: PackRef{"close-body-pack", 1}, Themes: []string{ThemeCloseCompany}, Lines: lines}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// An evening told in full names both bodies from the pack's words.
func TestAnEveningNamesBothBodies(t *testing.T) {
	var b *Town
	var player, other string
	for seed := int64(1); seed <= 40; seed++ {
		b = townWith(t, seed, TownVillage, 0, -1, closeBodyPack(t)).town
		player, other = b.playerID(), closePairSecond(b, b.playerID())
		if other != "" {
			break
		}
	}
	if other == "" {
		t.Fatal("no partner")
	}
	b.ScenesFull = true
	b.Closes = []CloseScene{{A: player, Z: other, Tick: b.now, Full: true}}
	got := b.closeTold(player, other)
	your, their := b.closeBodyWord(player, "parts", "x"), b.closeBodyWord(other, "parts", "x")
	if !strings.Contains(got, your) || !strings.Contains(got, their) || strings.Contains(got, "{") {
		t.Fatal(got, your, their)
	}
	said := b.closeSpeechWords(other, player, "God, you're {your_ready}.")
	if !strings.Contains(said, b.closeBodyWord(player, "ready", "x")) || strings.Contains(said, "{") {
		t.Fatal("spoken ready", said)
	}
	back := b.closeSpeechWords(player, other, "God, you're {your_ready}.")
	if !strings.Contains(back, b.closeBodyWord(other, "ready", "x")) || strings.Contains(back, "{") {
		t.Fatal("player spoken ready", back)
	}
}

// A showing shadow side gets its own bed-talk, and a no is still a no.
func TestShadowSidesHaveTheirOwnBedTalk(t *testing.T) {
	var b *Town
	var player, other string
	for seed := int64(1); seed <= 40; seed++ {
		b = townWith(t, seed, TownVillage, 0, -1, closeBodyPack(t)).town
		player, other = b.playerID(), closePairSecond(b, b.playerID())
		if other != "" {
			break
		}
	}
	if other == "" {
		t.Fatal("no partner")
	}
	b.ScenesFull = true
	b.Closes = []CloseScene{{A: player, Z: other, Tick: b.now, Full: true}}
	force := func(id string) {
		withTraits(b, id, func(e *SpatialEntity) {
			e.Mood, e.Fatigue, e.Partner = -3, 4, player
			if id == player {
				e.Partner = other
			}
			var d shadowMix
			d[control] = 10
			e.ShadowDrift = &d
		})
	}
	force(player)
	force(other)
	shown := false
	for tick := b.now; tick < b.now+400; tick++ {
		b.now = tick
		if b.closeShadowSide(player, other) != "control" || b.closeShadowSide(other, player) != "control" {
			continue
		}
		shown = true
		if got := b.closeStepLine("close-stay", player, other, "Stay."); got != "Do it my way." {
			t.Fatal("shadow stay", got)
		}
		if told := b.closeTold(player, other); !strings.Contains(told, "their way") {
			t.Fatal("shadow telling", told)
		}
		break
	}
	if !shown {
		t.Fatal("control never showed")
	}
	if b.closeLine("close-no", "Not tonight.") != "Not tonight." || b.closeLine("close-stop", "Let's stop.") != "Let's stop." {
		t.Fatal("consent lines changed")
	}
}

// After an evening the pack's mood line replaces the ordinary one.
func TestAfterAnEveningTheMoodLineIsThePacks(t *testing.T) {
	var b *Town
	var player, other string
	for seed := int64(1); seed <= 40; seed++ {
		b = townWith(t, seed, TownVillage, 0, -1, closeBodyPack(t)).town
		player, other = b.playerID(), closePairSecond(b, b.playerID())
		if other != "" {
			break
		}
	}
	if other == "" {
		t.Fatal("no partner")
	}
	if b.now == 0 {
		b.now = 18 * 60
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Mood, e.Pleased = 3, 1 })
	b.changeBond(player, other, func(r *Bond) { r.CloseAt, r.CloseWent = b.now, "close" })
	b.changeBond(other, player, func(r *Bond) { r.CloseAt, r.CloseWent = b.now, "close" })
	got, ok := b.closeMoodWords(player, b.now)
	if !ok || !strings.Contains(got, "warm from") || strings.Contains(got, "{") {
		t.Fatal(got, ok)
	}
	if me, ok := b.closeMoodRemembered(got); !ok || me == "" {
		t.Fatal("journal", me, ok)
	}
}
