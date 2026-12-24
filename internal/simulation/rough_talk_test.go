// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func roughPack() *TownContent {
	c, err := ComposeContent([]Pack{{
		Ref:    PackRef{"rough-pack", 1},
		Themes: []string{ThemeRoughTalk},
		Words: []TaggedWord{
			{Role: "exclamation", List: "rough", Word: "Bother", Tags: map[string]string{"era": "present"}},
			{Role: "adjective", List: "rough", Word: "rotten", Tags: map[string]string{"era": "present"}},
		},
	}})
	if err != nil {
		panic(err)
	}
	return c
}

func TestRoughTalkFollowsHabitAndLeavesChildrenOut(t *testing.T) {
	plain := townWith(t, 42, TownVillage, 0, -1, nil).town
	if plain.roughTalk() || plain.roughChance(plain.playerID(), "") != 0 {
		t.Fatal("the base town used rough talk")
	}
	never, often := 0, 0
	sawChild := false
	for seed := int64(1); seed <= 12; seed++ {
		b := townWith(t, seed, TownVillage, 0, -1, roughPack()).town
		if !b.roughTalk() {
			t.Fatal("theme missing")
		}
		var child, grown string
		for id, e := range b.Entities {
			if e.Kind != Actor {
				continue
			}
			if b.isChild(id) {
				child = id
				if b.roughChance(id, "") != 0 {
					t.Fatal("a child was given rough talk", seed, id)
				}
				continue
			}
			if grown == "" && id != b.playerID() {
				grown = id
			}
			if b.roughHabit(id) == 0 {
				never++
			} else {
				often++
			}
		}
		if grown == "" {
			t.Fatal("village missing a grown-up", seed)
		}
		if child == "" {
			continue
		}
		// A child within reach holds the words back.
		g := b.Entities[grown]
		c := b.Entities[child]
		c.Placement = g.Placement
		b.Entities[child] = c
		if b.roughChance(grown, "") != 0 {
			t.Fatal("rough talk beside a child", seed)
		}
		sawChild = true
	}
	if never == 0 || often == 0 || !sawChild {
		t.Fatalf("habits did not vary, or no child was seen: never %d, sometimes %d, child %v", never, often, sawChild)
	}
}

func TestThePlayerAndATownspersonShareRoughTalk(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, roughPack()).town
	player := b.playerID()
	t.Log("player habit", b.roughHabit(player), "chance", b.roughChance(player, ""), "era", b.Era, "rough words", len(b.Words["{exclamation:rough}"]))
	var other string
	for id, e := range b.Entities {
		if e.Kind == Actor && id != player && !b.isChild(id) {
			other = id
			break
		}
	}
	// Put them together, away from any child.
	spot := b.Entities[player].Placement
	for id, e := range b.Entities {
		if b.isChild(id) {
			e.Placement.Cell.X += 20
			b.Entities[id] = e
		}
	}
	o := b.Entities[other]
	o.Placement = spot
	b.Entities[other] = o
	if b.roughHabit(player) != b.roughHabit(player) || b.roughChance(other, player) < 0 {
		t.Fatal("chance")
	}
	reply := b.roughReply(player, other)
	if reply == "" {
		t.Fatal("no reply")
	}
	found := false
	for tick := int64(1); tick < 400 && !found; tick++ {
		b.now = tick
		if _, words := b.roughChoice(player, other); words != "" {
			found = true
		}
		if _, words := b.roughChoice(other, player); words != "" {
			found = true
		}
	}
	if !found && (b.roughHabit(player) > 2 || b.roughHabit(other) > 2) {
		t.Fatal("a ready speaker never reached for a rough line")
	}
	seenPack := false
	for _, id := range b.roughSpeakers() {
		if b.roughNarrow(id) {
			continue
		}
		for day := int64(1); day <= 20; day++ {
			b.now = day * 24 * 60
			line := b.roughWords(id, other)
			if strings.Contains(line, "Bother") || strings.Contains(line, "rotten") {
				seenPack = true
				break
			}
		}
		if seenPack {
			break
		}
	}
	if !seenPack {
		t.Fatal("pack words never filled the rough line")
	}
}

func TestRoughTalkVariesByPersonAndMovesFeelings(t *testing.T) {
	narrow, wide := 0, 0
	var coldTown *Town
	var coldSpeaker, coldListener string
	for seed := int64(1); seed <= 16; seed++ {
		b := townWith(t, seed, TownVillage, 0, -1, roughPack()).town
		player := b.playerID()
		var other string
		for _, id := range b.roughSpeakers() {
			if id != player {
				other = id
				break
			}
		}
		if other == "" {
			t.Fatal("no grown-up to hear a rough line", seed)
		}
		if b.isChild(player) || b.roughChance(player, other) < 0 {
			t.Fatal("chance", seed)
		}
		hurt := b.Entities[player]
		before := b.roughChance(player, other)
		hurt.Hurt = 3
		b.Entities[player] = hurt
		if b.roughHabit(player) > 0 && b.roughChance(player, other) < before {
			t.Fatal("a hurt speaker grew quieter", seed)
		}
		hurt.Hurt = 0
		b.Entities[player] = hurt

		for _, id := range b.roughSpeakers() {
			if b.roughNarrow(id) {
				narrow++
				b.now = 1
				first := b.roughWords(id, other)
				b.now = 3 * 24 * 60
				if b.roughWords(id, other) != first {
					t.Fatal("a narrow speaker changed their oath", seed, first)
				}
				continue
			}
			wide++
			seen := map[string]bool{}
			for day := int64(1); day <= 12; day++ {
				b.now = day * 24 * 60
				seen[b.roughWords(id, other)] = true
			}
			if len(seen) < 2 {
				t.Fatal("an inventive speaker never varied", seed, id)
			}
		}

		// Find a listener who takes a rough line coldly.
		for tick := int64(1); tick < 80; tick++ {
			b.now = tick
			reply := b.roughReply(player, other)
			if reply == b.phrase("rough-cold", "I'd rather you didn't talk like that.") {
				coldTown, coldSpeaker, coldListener = b, player, other
				break
			}
		}
		if coldTown != nil && narrow > 0 && wide > 0 {
			break
		}
	}
	if narrow == 0 || wide == 0 {
		t.Fatalf("variety did not split: narrow %d, wide %d", narrow, wide)
	}
	if coldTown == nil {
		t.Fatal("nobody took a rough line coldly")
	}
	beforeTrust := coldTown.Entities[coldListener].Trust[coldSpeaker]
	coldTown.roughHeard(coldSpeaker, coldListener, coldTown.phrase("rough-cold", "I'd rather you didn't talk like that."))
	if coldTown.Entities[coldListener].Trust[coldSpeaker] >= beforeTrust && beforeTrust > -10 {
		t.Fatal("a cold reply left trust unchanged", beforeTrust, coldTown.Entities[coldListener].Trust[coldSpeaker])
	}
	if coldTown.Entities[coldListener].Irritated == 0 {
		t.Fatal("a cold reply left the listener unirritated")
	}
}

func TestAChildIsLeftOutOfRoughTalk(t *testing.T) {
	saw := false
	for seed := int64(1); seed <= 12; seed++ {
		b := townWith(t, seed, TownVillage, 0, -1, roughPack()).town
		for id := range b.Entities {
			if b.Entities[id].Kind == Actor && b.isChild(id) {
				saw = true
				if b.roughChance(id, b.playerID()) != 0 {
					t.Fatal("a child was offered rough talk", seed, id)
				}
			}
		}
	}
	if !saw {
		t.Fatal("no child in the seeds tried")
	}
}

// A pack's oaths take the place of the base's mild stand-ins, slot by slot:
// a slot the pack leaves alone keeps them.
func TestAPacksOathsReplaceTheStandIns(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, roughPack()).town
	for _, w := range b.Words["{exclamation:rough}"] {
		if w.Word == "Oh" || w.Word == "Well" {
			t.Fatal("a stand-in beside the pack's oaths:", w.Word)
		}
	}
	if len(b.Words["{noun:rough}"]) == 0 {
		t.Fatal("a slot the pack left alone lost its words")
	}
}
