// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"testing"
)

// A reply that thanks the speaker makes them like the one who replied.
func TestBeingThankedWarmsTheSpeaker(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	b := fullFeelingsTown(t, 42).town
	thanked := Event{Kind: "actors_conversed", ActorID: player, Payload: EventPayload{Target: guest, Dialogue: Exchange{Reply: "Thanks for telling me."}}}
	plain := Event{Kind: "actors_conversed", ActorID: player, Payload: EventPayload{Target: guest, Dialogue: Exchange{Reply: "Not that I know of."}}}
	b.advanceAffection([]Event{plain})
	if b.Entities[player].Affection != nil {
		t.Fatal(b.Entities[player].Affection)
	}
	for range maxAffection + 2 {
		b.advanceAffection([]Event{thanked})
	}
	if got := b.Entities[player].Affection[guest]; got != maxAffection || b.Entities[guest].Affection != nil {
		t.Fatal(got, b.Entities[guest].Affection)
	}
	// Not toward something that isn't a person, and not before version 49.
	toCrate := thanked
	toCrate.Payload.Target = "town/workplace-1/supplies"
	b.advanceAffection([]Event{toCrate})
	if _, ok := b.Entities[player].Affection["town/workplace-1/supplies"]; ok {
		t.Fatal("liked a crate")
	}
}

func TestSavedAffectionIsChecked(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	c := fullFeelingsTown(t, 42)
	for _, tc := range []struct {
		name   string
		liking map[string]int
		ok     bool
	}{
		{"liked", map[string]int{guest: 3}, true},
		{"self", map[string]int{player: 1}, false},
		{"thing", map[string]int{"town/workplace-1/supplies": 1}, false},
		{"zero", map[string]int{guest: 0}, false},
		{"too much", map[string]int{guest: maxAffection + 1}, false},
	} {
		b := *c.town
		b.Entities = maps.Clone(c.town.Entities)
		me := b.Entities[player]
		me.Affection, me.AffectionFade = tc.liking, map[string]int{}
		for who := range tc.liking {
			me.AffectionFade[who] = b.affectionStepOf(player) // Each level fades in its own time (fading.go).
		}
		b.Entities[player] = me
		if got := restores(t, &b, c); got != tc.ok {
			t.Fatal(tc.name, got)
		}
	}
}
