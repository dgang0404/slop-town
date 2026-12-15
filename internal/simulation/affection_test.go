// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"testing"
)

// Drawing someone into the talk makes them like you a little more. It is
// one-way, and once they like you, having you at the table makes them readier.
func TestDrawingSomeoneInWarmsThem(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := fullFeelingsTown(t, 42)
	walkTo(t, c, South, South)
	circle := []string{guest, clerk, player}
	if c.town.companyShift(guest, circle) != 0 || c.town.companyShift(clerk, circle) != 0 {
		t.Fatal("before")
	}
	drawn := map[string]int{}
	var first *Town
	var liked string
	for i := 1; liked == "" && i <= 10; i++ {
		me := c.town.Entities[player]
		me.Pleased, me.PleasedFade = 3, 60
		c.town.Entities[player] = me
		choices, err := c.TableChoices(player)
		if err != nil {
			t.Fatal(err)
		}
		var draw *DialogueChoice
		for j := range choices {
			if choices[j].Line.Intent == drawInIntent && draw == nil {
				draw = &choices[j]
			}
		}
		if draw == nil {
			t.Fatal("no draw-in", i, choices)
		}
		who := draw.Line.To
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("draw-", i), ActionAskTable, ActionArgs{Speech: draw.Line})); r.Status != "accepted" {
			t.Fatal(r)
		}
		// Each draw-in warms them at least a step; a warm player, or a
		// kindred one, more (affection.go, kinship.go).
		got := c.town.Entities[who].Affection[player]
		if got <= drawn[who] {
			t.Fatal(who, drawn[who], got)
		}
		drawn[who] = got
		if first == nil {
			first = c.town
		}
		t.Logf("draw %d: the %s, affection %d", i, c.town.Entities[who].Name, drawn[who])
		if drawn[who] >= likedLevel {
			liked = who
		}
	}
	// Later turns replaced the map instead of changing the earlier state.
	if got := first.Entities[guest].Affection[player] + first.Entities[clerk].Affection[player]; got < 1 || got >= drawn[guest]+drawn[clerk] {
		t.Fatal("a staged turn changed the committed state", got)
	}
	b := c.town
	if liked == "" || !b.likes(liked, player) || b.likes(player, liked) || len(b.Entities[player].Affection) != 0 {
		t.Fatal(liked, b.Entities[liked].Affection, b.Entities[player].Affection)
	}
	if got := b.companyShift(liked, circle); got != 1 {
		t.Fatal("after", got)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected the save")
	}
}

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
	toCrate.Payload.Target = "town/object-1"
	b.advanceAffection([]Event{toCrate})
	if _, ok := b.Entities[player].Affection["town/object-1"]; ok {
		t.Fatal("liked a crate")
	}
	old := fullFeelingsTown(t, 42).town
	old.ContentVersion = calmerTalkOverVersion
	old.advanceAffection([]Event{thanked})
	if old.Entities[player].Affection != nil || old.likes(player, guest) {
		t.Fatal("affection in a version 48 town")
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
		{"thing", map[string]int{"town/object-1": 1}, false},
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
