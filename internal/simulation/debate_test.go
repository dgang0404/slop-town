// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// On a meeting day, someone who feels strongly about a matter argues it with
// someone they know; talked round, the listener leans that way tonight, in
// their vote as in their own lean (debate.go).
func TestTalkingOverACouncilMatter(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	if b.hall() == nil {
		t.Skip("no hall in this town")
	}
	day := int64(1)
	for !b.meetingDay(day) {
		day++
	}
	b.now = (day-1)*minutesPerDay + 12*60
	folk := b.townsfolkIDs()
	for _, id := range folk {
		e := b.Entities[id]
		e.Asleep, e.WakeAt = false, 0
		b.Entities[id] = e
	}
	opened := false
	for n := 0; n < len(folk)*len(folk); n++ {
		a, z := folk[n/len(folk)], folk[n%len(folk)]
		if a == z {
			continue
		}
		makeClose(b, a, z)
		if !b.mayOpen("debate", a, z) {
			continue
		}
		opened = true
		x, isFor, _ := b.debateMatter(a)
		before := b.matterLean(z, x, day)
		talk := b.loopTalk(a, z, DialogueChoice{Line: SpeechLine{Topic: loopTopic + "debate/open", Intent: "personal"}}).payload.Dialogue
		all := talk.Words + " " + talk.Reply + " " + strings.Join(talk.Loop[:], " ")
		if strings.Contains(all, "{") || strings.Contains(all, "_") {
			t.Fatal("an unfilled slot:", all)
		}
		after := b.matterLean(z, x, day)
		if after == before {
			continue // Unmoved.
		}
		t.Log(all)
		if isFor != (after > before) {
			t.Fatal("swayed the wrong way:", before, after, isFor)
		}
		if err := b.Validate(); err != nil {
			t.Fatal(err)
		}
		return
	}
	if !opened {
		t.Fatal("nobody ever felt strongly enough to argue a matter")
	}
	t.Fatal("nobody was ever talked round")
}
