// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// Out and about, townsfolk note the people they know whom they see at the
// same place, once a day each; everyone who saw someone in the same sweep
// shares the event, and a face is mentioned only to someone who was there
// too (faces_met.go).
func TestFacesSeenWherePeopleMeet(t *testing.T) {
	t.Parallel()
	c := townOf(t, 7, TownTown, 0, nil)
	for minute := range 14 * 60 {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("f-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
	}
	b := c.town
	events, shared := 0, 0
	perDay := map[string]int{}
	for _, e := range c.History() {
		if e.Kind != faceSeenKind {
			continue
		}
		events++
		viewers := strings.Fields(e.Payload.Viewers)
		if len(viewers) > 1 {
			shared++
		}
		for _, v := range viewers {
			note, ok := b.firsthandAt(v, e.Sequence)
			if !ok || note.Action != SightFace || note.Subject != e.ActorID || v == e.ActorID {
				t.Fatal("a face wasn't noted by the one who saw it:", v, e.ActorID, note, ok)
			}
			if !b.knowsForTalk(v, e.ActorID) {
				t.Fatal("noted a stranger's face:", v, e.ActorID)
			}
			key := fmt.Sprint(v, e.ActorID, townDay(e.Tick))
			if perDay[key]++; perDay[key] > 1 {
				t.Fatal("the same face noted twice in a day:", key)
			}
		}
	}
	if events == 0 || shared == 0 {
		t.Fatal("no faces seen, or none seen by two at once:", events, shared)
	}
	if !restores(t, b, c) {
		t.Fatal("doesn't restore:", b.Validate())
	}
	t.Log(events, "faces seen,", shared, "by more than one")
}
