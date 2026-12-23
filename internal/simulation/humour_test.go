// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestHumourAnswers(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	a, z := b.playerID(), b.TownsfolkID(1)
	got := map[string]bool{}
	for i := int64(1); i <= 100; i++ {
		b.now = i
		x := b.tellJoke(a, z, b.socialChoice(a, z, "tease", "joke")).payload.Dialogue
		if x.Reply == "" || x.Gesture == "" {
			t.Fatal(x)
		}
		got[x.Delivery] = true
	}
	if !got["laugh"] || !got["sting"] {
		t.Fatal(got)
	}
}

func TestHumourCallbackNeedsSharedEvent(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	b.now = 20
	a, z := b.playerID(), b.TownsfolkID(1)
	withTraits(b, a, func(e *SpatialEntity) { e.Comic = &ComicMoment{Sequence: 7, Tick: 10, Kind: "spilled"} })
	for _, shared := range []bool{false, true} {
		if shared {
			withTraits(b, z, func(e *SpatialEntity) { e.Comic = b.Entities[a].Comic })
		}
		found := false
		for _, c := range b.jokeChoices(a, z) {
			if c.Line.Topic == "callback" {
				found = true
			}
		}
		if found != shared {
			t.Fatal(shared, found)
		}
	}
}

// Teasing about what the speaker knows of the listener sits under Tease; a
// tease that lands leaves an in-joke with both, brought back on a later day,
// and spent once told.
func TestTeasingAndInJokes(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	var other string
	for _, id := range b.Residents() {
		if id != player && b.isTownsfolk(id) && b.knowsForTalk(player, id) && b.workplaceOf(id) != nil && b.workplaceOf(id) != b.workplaceOf(player) {
			other = id
			break
		}
	}
	if other == "" {
		t.Skip("nobody the player knows with work elsewhere")
	}
	teases := b.teaseChoices(player, other)
	if len(teases) == 0 || teases[0].Line.Topic != "tease-work" || b.actOf(teases[0].Line).key != "tease" || strings.Contains(teases[0].Words, "{") {
		t.Fatalf("%+v", teases)
	}
	b.now = 20 * 60
	laughed := Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: other,
		Dialogue: Exchange{Statement: teases[0].Line, Delivery: "laugh"}}}
	b.rememberJoke(laughed)
	if b.hasInJoke(player, other) || len(b.inJokeChoice(other, player)) != 0 {
		t.Fatal("an in-joke the same day")
	}
	b.now += 24 * 60
	back := b.inJokeChoice(other, player)
	if len(back) != 1 || !b.hasInJoke(player, other) || b.actOf(back[0].Line).key != "joke" {
		t.Fatalf("%+v", back)
	}
	if b.jokeStyle(back[0].Line, player) != b.humour(player) {
		t.Fatal("an in-joke not landing by the listener's own humour")
	}
	b.rememberJoke(Event{Kind: "actors_conversed", ActorID: other, Tick: b.now, Payload: EventPayload{Target: player,
		Dialogue: Exchange{Statement: back[0].Line, Delivery: "laugh"}}})
	if b.hasInJoke(player, other) || b.hasInJoke(other, player) {
		t.Fatal("told, but not spent")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}
