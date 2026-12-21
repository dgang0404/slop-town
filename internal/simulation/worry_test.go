// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// Someone with a friend on the ward shares that worry in a heart-to-heart;
// the listener who hears it openly keeps it, and once the friend is home
// the worrier tells them how it ended (worry.go).
func TestAWorryGetsAnEnding(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	folk := b.townsfolkIDs()
	a, z, friend := folk[0], folk[1], folk[2]
	makeClose(b, a, z)
	makeClose(b, a, friend)
	f := b.Entities[friend]
	f.WardUntil = b.now + 600
	b.Entities[friend] = f
	if kind, who := b.realWorry(a); kind != "ward" || who != friend {
		t.Fatal("no worry for a friend on the ward:", kind, who)
	}
	heard := false
	for n := 0; n < 40 && !heard; n++ {
		l := &TalkLoop{With: z, Kind: "heart", Key: fmt.Sprint("worry-", n), Keep: b.loopKeep("heart", a, z), At: b.now}
		words, reply, _ := b.loopRound(a, z, l, "share")
		if n == 0 {
			t.Log(words, " / ", reply)
			if !strings.Contains(words, b.shortName(friend)) {
				t.Fatal("shared a made-up worry, not the real one:", words)
			}
		}
		_, heard = b.Entities[z].HeardWorry[a]
	}
	if !heard {
		t.Fatal("the listener never kept the worry")
	}
	if _, early := b.worryEndChoice(a, z); early {
		t.Fatal("told an ending before it ended")
	}
	f = b.Entities[friend]
	f.WardUntil = 0 // Home.
	b.Entities[friend] = f
	c, ok := b.worryEndChoice(a, z)
	if !ok {
		t.Fatal("never told how it ended")
	}
	x := b.worryEnd(a, z, c).payload.Dialogue
	t.Log(x.Words, " / ", x.Reply)
	if !strings.Contains(b.Phrases[wordListPrefix+"worry_end_glad"], x.Reply) || strings.ContainsAny(x.Words+x.Reply, "{_") {
		t.Fatal("not glad they're home:", x)
	}
	if _, again := b.worryEndChoice(a, z); again {
		t.Fatal("told twice")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}
