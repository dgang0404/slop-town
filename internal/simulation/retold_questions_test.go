// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// In a running conversation an everyday question is told briefly.
func TestQuestionsRetoldInARunningConversation(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	porter := "town/" + b.staffPosts()[1].LocalID()
	b.now = 10
	x := Exchange{Words: "How are you holding up?", Reply: "Doing all right, thank you."}
	if got := b.retoldMessage(x, checkInQuestion, player, porter); got != "" {
		t.Fatal("retold the first question", got)
	}
	withTraits(b, player, func(e *SpatialEntity) { e.TalkedTo, e.TalkedAt = porter, 9 })
	withTraits(b, porter, func(e *SpatialEntity) { e.PronounSubject, e.PronounPossessive = "she", "her" })
	if got, want := b.retoldMessage(x, checkInQuestion, player, porter), "You ask how she's holding up.\nThe porter replies, “Doing all right, thank you.”"; got != want {
		t.Fatal(got)
	}
	x.Gesture = "nods"
	if got, want := b.retoldMessage(x, checkInQuestion, player, porter), "You ask how she's holding up.\nThe porter nods. “Doing all right, thank you.”"; got != want {
		t.Fatal(got)
	}
	withTraits(b, porter, func(e *SpatialEntity) { e.PronounSubject, e.PronounPossessive = "", "" })
	if got := b.retoldMessage(Exchange{Words: "What's on your mind?", Reply: "Not much."}, MindLine, player, porter); got != "You ask what's on their mind.\nThe porter replies, “Not much.”" {
		t.Fatal(got)
	}
	if got := b.retoldMessage(Exchange{Words: "What's up?", Reply: "Not much."}, NewsLine, player, porter); got != "" {
		t.Fatal("retold a question in the player's own words", got)
	}
	b.now = 20
	if got := b.retoldMessage(x, checkInQuestion, player, porter); got != "" {
		t.Fatal("retold after the talk had paused", got)
	}
	b.now = 10
	b.ContentVersion = replyGestureVersion
	if got := b.retoldMessage(x, checkInQuestion, player, porter); got != "" {
		t.Fatal("older town retold", got)
	}
}
