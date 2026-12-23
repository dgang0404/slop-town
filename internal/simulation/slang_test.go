// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"testing"
)

// Slang comes by era and person: some townsfolk reach for it often, some
// seldom, more with friends; the player is never given it, and a line with no
// speaker stays plain (owner, 21 December 2026).
func TestSlangByEraAndPerson(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	b.Words = maps.Clone(b.Words)
	b.Words["{phrase:test-hello}"] = []TaggedWord{
		{Role: "phrase", List: "test-hello", Word: "Hello."},
		{Role: "phrase", List: "test-hello", Word: "Wotcha.", Tags: map[string]string{"register": registerSlang, "era": b.Era}},
		{Role: "phrase", List: "test-hello", Word: "Greetings, earthling.", Tags: map[string]string{"register": registerSlang, "era": "elsewhen"}},
	}
	say := func(id, to string, tick int64) string {
		return b.lineAt("test-slang", "{phrase:test-hello}", nil, wordMoment{person: id, key: to, tick: tick})
	}
	var folk []string
	for _, id := range b.Residents() {
		if id != player && b.isTownsfolk(id) {
			folk = append(folk, id)
		}
	}
	slangy, plain := map[string]int{}, map[string]int{}
	for _, id := range folk {
		for tick := range int64(60) {
			switch got := say(id, player, tick+1); got {
			case "Wotcha.":
				slangy[id]++
			case "Hello.":
				plain[id]++
			default:
				t.Fatal("a word from another era or a broken line:", got)
			}
		}
	}
	most, least := 0, 60
	for _, id := range folk {
		most, least = max(most, slangy[id]), min(least, slangy[id])
	}
	if most-least < 20 {
		t.Fatal("everyone uses slang alike", most, least)
	}
	for tick := range int64(60) {
		if say(player, folk[0], tick+1) != "Hello." || say("", "", tick+1) != "Hello." {
			t.Fatal("the player or a line with no speaker was given slang")
		}
	}
	// Slangier with a friend than with a stranger.
	if id := folk[0]; b.slangChance(id, player) > 0 {
		e := b.Entities[id]
		e.Affection = maps.Clone(e.Affection)
		if e.Affection == nil {
			e.Affection = map[string]int{}
		}
		e.Affection[folk[1]] = fondLevel
		b.Entities[id] = e
		if b.slangChance(id, folk[1]) <= b.slangChance(id, player) && b.slangChance(id, player) < 90 {
			t.Fatal("no slangier with a friend", b.slangChance(id, folk[1]), b.slangChance(id, player))
		}
	}
}
