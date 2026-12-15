// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Friendly talk keeps a friendship going: it renews the listener's liking so
// it doesn't fade that day, and often warms them a step, once a day for each
// pair. An unfriendly talk does neither.
func TestFriendlyTalkWarmsToo(t *testing.T) {
	t.Parallel()
	c := townOf(t, 8, TownTown, 0, nil)
	b := c.town
	ids := b.townsfolkIDs()
	warmed := 0
	tried := 0
	for d := int64(0); d < 6; d++ {
		tick := int64((2+d)*24*60 + 4*60)
		for i, listener := range ids {
			speaker := ids[(i+1)%len(ids)]
			if b.wornOut(b.Entities[listener]) {
				continue
			}
			rude := Event{Kind: "actors_conversed", Tick: tick, ActorID: speaker, Payload: EventPayload{Target: listener, Dialogue: Exchange{Statement: SpeechLine{Intent: "confront"}}}}
			before := b.Entities[listener].Affection[speaker]
			b.chatWarmth(rude)
			if b.Entities[listener].ChatWarmed[speaker] == townDay(tick) || b.Entities[listener].Affection[speaker] != before {
				t.Fatal("an unfriendly talk warmed", listener)
			}
			talk := rude
			talk.Payload.Dialogue.Statement.Intent = "ask"
			b.chatWarmth(talk)
			if b.Entities[listener].ChatWarmed[speaker] != townDay(tick) {
				t.Fatal("the talk wasn't marked", listener)
			}
			tried++
			after := b.Entities[listener].Affection[speaker]
			if after > before {
				warmed++
			}
			if after > 0 && b.Entities[listener].AffectionFade[speaker] != b.affectionStepOf(listener) {
				t.Fatal("the liking wasn't renewed", listener)
			}
			b.chatWarmth(talk)
			if b.Entities[listener].Affection[speaker] != after {
				t.Fatal("warmed twice in a day", listener)
			}
		}
	}
	if warmed*5 < tried || warmed*4 > tried*3 {
		t.Fatal("warmed", warmed, "of", tried, "; want about a third to a half")
	}
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal("doesn't restore:", err)
	}
	t.Log(warmed, tried)
}
