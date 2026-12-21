// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// A thread goes four lines deep and holds together: the player opens it,
// hears the reply, then chooses how to lead on and hears the last word;
// townsfolk talk one through in one go (threads.go).
func TestConversationThreads(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	me := b.playerID()
	other := ""
	for _, id := range b.townsfolkIDs() {
		if b.knowsForTalk(me, id) && !b.isChild(id) {
			other = id
			break
		}
	}
	if other == "" {
		t.Skip("the player knows nobody to talk with in this town")
	}
	opener := b.threadChoices(me, other)
	if len(opener) != 1 || opener[0].Line.Intent != threadIntent || strings.Contains(opener[0].Words, "{") {
		t.Fatal("no thread to open:", opener)
	}
	open := b.threadTalk(me, other, opener[0])
	b.Entities[me] = open.entity
	x := open.payload.Dialogue
	if x.Words != opener[0].Words || x.Reply == "" || strings.Contains(x.Reply, "{") || b.Entities[me].Thread == nil {
		t.Fatalf("the opener wasn't answered or kept: %+v", x)
	}
	on := b.threadChoices(me, other)
	if len(on) != 2 || on[0].Line != ThreadOnLine {
		t.Fatal("no way to lead on:", on)
	}
	led := b.threadTalk(me, other, on[0])
	b.Entities[me] = led.entity
	if led.payload.Dialogue.Words != on[0].Words || led.payload.Dialogue.Reply == "" || b.Entities[me].Thread != nil {
		t.Fatalf("leading on didn't end the thread: %+v", led.payload.Dialogue)
	}
	for list, word := range open.entity.Thread.Keep {
		if strings.Contains(b.Phrases["words-thread_"+open.entity.Thread.Kind+"_on_curious"], "{~"+list+"}") && !strings.Contains(on[0].Words, word) {
			t.Fatal("the thread lost its thread:", x.Words, "/", on[0].Words)
		}
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	// Two townsfolk talk a thread through.
	a, z := b.TownsfolkID(1), b.TownsfolkID(2)
	kinds := map[string]bool{}
	for day := range int64(12) {
		b.now += day * minutesPerDay
		c := b.threadChoices(a, z)
		if len(c) == 0 {
			continue
		}
		y := b.threadTalk(a, z, c[0]).payload.Dialogue
		if y.Reply == "" || y.ThreadOn == "" || y.ThreadLast == "" || strings.Contains(y.Words+y.Reply+y.ThreadOn+y.ThreadLast, "{") {
			t.Fatalf("a townsfolk thread wasn't talked through: %+v", y)
		}
		kinds[c[0].Line.Topic] = true
		t.Log(y.Words, "/", y.Reply, "/", y.ThreadOn, "/", y.ThreadLast)
	}
	if len(kinds) < 2 {
		t.Fatal("always the same kind of thread:", kinds)
	}
}
