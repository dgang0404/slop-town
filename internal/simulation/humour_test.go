// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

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
