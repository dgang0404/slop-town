// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// What the player asks to be is who they are, at every level and after a save.
func TestAskedSelf(t *testing.T) {
	self := func() *Self {
		return &Self{Name: "Ana Kim-Osei", Pronouns: "she", Identity: "trans woman", Attraction: "women", Shadow: []string{"control", "flare"},
			Nature:  map[string]string{"outgoing": SelfLow, "curious": SelfHigh, "careful": SelfMiddle, "warm": SelfHigh, "nerves": SelfLow, "strength": SelfHigh, "intellect": SelfLow, "charm": SelfLow, "coordination": SelfHigh, "perception": SelfHigh, "endurance": SelfLow},
			Hobbies: []string{"music", "painting"}, Hope: goalLearned, Purse: SelfHigh, Known: KnownByNone}
	}
	for i, level := range []string{Easy, Medium, Hard, SuperHard} {
		asked := self()
		asked.Home = HomeKinds()[len(HomeKinds())-1-i] // Never the one this level gives.
		if i == 0 {
			asked.Known = KnownAtWork
		}
		if asked.Home == houseHome && !easyGoing(level) {
			asked.Purse = SelfMiddle // One or the other, from hard up (fair_start.go).
		}
		setup := fullTown(TownSetup{Town: TownCustom, Population: 30, Difficulty: level, Self: asked})
		setup.Identities = lexicon.Identities
		c, err := setup.NewCoordinator(Scope{"town", "main"}, int64(40+i))
		if err != nil {
			t.Fatal(level, err)
		}
		b := c.town
		e := b.Entities[b.playerID()]
		if e.IdentityName != asked.Name || e.PronounObject != "her" || e.Identity != "trans woman" || e.IdentityPhrase != "a trans woman" || e.Attraction != "women" || e.Goal != goalLearned || b.Home.Kind != asked.Home {
			t.Error(level, e.IdentityName, e.Identity, e.Attraction, e.Goal, b.Home.Kind)
		}
		for name, v := range map[string]int{"outgoing": e.Outgoing, "curious": e.Curious, "careful": e.Careful, "warm": e.Warm, "nerves": e.Nerves} {
			if ends := selfTraits[asked.Nature[name]]; v < ends[0] || v > ends[1] {
				t.Error(level, name, v)
			}
		}
		for name, v := range map[string]int{"strength": e.Strength, "intellect": e.Intellect, "charm": e.Charm, "coordination": e.Coordination, "perception": e.Perception, "endurance": e.EmotionalEndurance} {
			if ends := selfAbilities[asked.Nature[name]]; v < ends[0] || v > ends[1] {
				t.Error(level, name, v)
			}
		}
		mix := b.shadowMix(b.playerID())
		for k, name := range shadowNames {
			levels := b.Shadow.Quiet
			if slices.Contains(asked.Shadow, name) {
				levels = b.Shadow.Strong
			}
			if !slices.Contains(levels, mix[k]) {
				t.Error(level, name, mix[k])
			}
		}
		if len(e.Hobbies) != 2 || e.Hobbies[0].Kind == e.Hobbies[1].Kind || !slices.Contains(asked.Hobbies, e.Hobbies[0].Kind) {
			t.Error(level, e.Hobbies)
		}
		if asked.Purse == SelfHigh && (e.Money < b.coins(purseMost-(purseMost-purseLeast)/3) || e.Money > b.coins(purseMost)) {
			t.Error(level, "money", e.Money)
		}
		for id, other := range b.Entities {
			if other.Kind != Actor || id == b.playerID() {
				continue
			}
			want := b.Home.Host == id || asked.Known == KnownAtWork && b.isStaffMember(id)
			if b.knewBefore(id, b.playerID()) != want || b.knewBefore(b.playerID(), id) != want {
				t.Error(level, id, "knows the player:", !want)
			}
		}
		if said := strings.Join(b.preview(), "\n"); strings.Contains(said, "the people you work with") != (asked.Known == KnownAtWork) || strings.Contains(said, "most faces") || !strings.Contains(said, "You're drawn to women.") {
			t.Error(level, said)
		}
		data, err := b.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		again, err := RestoreTown(data, "town", c.clock)
		if err != nil {
			t.Fatal(level, err)
		}
		if same, _ := again.Snapshot(); !bytes.Equal(data, same) {
			t.Error(level, "the save changed")
		}
	}
}

// Asking for nothing is the seed's own town, and only the player changes
// when they ask for a nature.
func TestAskingForNothing(t *testing.T) {
	made := func(s *Self) *Town {
		t.Helper()
		c, err := fullTown(TownSetup{Town: TownCustom, Population: 30, Self: s}).NewCoordinator(Scope{"town", "main"}, 11)
		if err != nil {
			t.Fatal(err)
		}
		return c.town
	}
	plain, empty := made(nil), made(&Self{})
	a, _ := plain.Snapshot()
	b, _ := empty.Snapshot()
	if !bytes.Equal(a, b) || empty.Self != nil {
		t.Fatal("an empty self changed the town")
	}
	warm := made(&Self{Nature: map[string]string{"warm": SelfHigh}})
	for n := 1; n <= plain.townsfolkCount(); n++ {
		if id := plain.TownsfolkID(n); plain.Entities[id].Name != warm.Entities[id].Name || plain.Entities[id].Warm != warm.Entities[id].Warm || plain.Entities[id].Goal != warm.Entities[id].Goal {
			t.Fatal("a neighbour changed", id)
		}
	}
}

func TestSelfRefusals(t *testing.T) {
	plain, err := fullTown(TownSetup{Town: TownCustom, Population: 30}).NewCoordinator(Scope{"town", "main"}, 11)
	if err != nil {
		t.Fatal(err)
	}
	setup := fullTown(TownSetup{Town: TownCustom, Population: 30, Self: &Self{Name: plain.town.Entities[plain.town.TownsfolkID(2)].Name}})
	if _, err := setup.NewCoordinator(Scope{"town", "main"}, 11); !errors.Is(err, ErrNameTaken) {
		t.Fatal(err)
	}
	for _, bad := range []Self{{Name: "x 2"}, {Pronouns: "xe"}, {Nature: map[string]string{"warm": "very"}}, {Nature: map[string]string{"height": SelfHigh}}, {Shadow: []string{"none", "flare"}}, {Shadow: []string{"flare", "flare"}},
		{Hobbies: []string{"music", "music"}}, {Hope: "fame"}, {Home: "castle"}, {Purse: "lots"}, {Known: "some"}, {Genitals: "tail"}} {
		if bad.validate(goals) == nil {
			t.Error("took", bad)
		}
	}
	for typed, want := range map[string]string{"ana kim": "Ana Kim", " Zoë  O’Neill ": "Zoë O’Neill", "Ludo van Dijk": "Ludo van Dijk", "Bo": "Bo", "": "", "4": "", "-Ana": "", "Ana {name}": ""} {
		if got, err := SelfName(typed); got != want || (err == nil) != (want != "") {
			t.Error(typed, got, err)
		}
	}
}

// A save from before the menu offered any of this still opens.
func TestASaveWithoutTheLaterWordingOpens(t *testing.T) {
	c, err := fullTown(TownSetup{Town: TownCustom, Population: 30}).NewCoordinator(Scope{"town", "main"}, 11)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range laterPhraseIDs {
		if c.town.Phrases[id] == "" {
			t.Error("a new town has no", id)
		}
		delete(c.town.Phrases, id)
	}
	data, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal(err)
	}
}

func TestChosenPronounsOverrideIdentity(t *testing.T) {
	setup := fullTown(TownSetup{Town: TownLarge, Difficulty: Easy, Self: &Self{Identity: "woman", Pronouns: "they"}})
	setup.Identities = lexicon.Identities
	c, err := setup.NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	e := c.town.Entities[c.town.playerID()]
	if e.Identity != "woman" || e.PronounSubject != "they" || e.PronounObject != "them" || e.PronounPossessive != "their" {
		t.Fatal(e.Identity, e.PronounSubject, e.PronounObject, e.PronounPossessive)
	}
}
