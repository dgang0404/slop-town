// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Someone who has seen the coop can remark on the eggs, and each person
// answers in their own take, the same take every time.
func TestTalkingAboutTheEggs(t *testing.T) {
	takes := map[string]int{}
	for seed := range int64(10) {
		b := townWith(t, seed, TownVillage, 0, -1, nil).town
		for n := 1; n <= b.townsfolkCount(); n++ {
			id := b.TownsfolkID(n)
			take := b.eggTake(id)
			if take != b.eggTake(id) {
				t.Fatal("a take that changes")
			}
			takes[take]++
			reply := b.eggReply(id)
			if reply != eggTalkFallback[take][0] && reply != eggTalkFallback[take][1] {
				t.Fatal("a reply out of its take:", take, reply)
			}
		}
		words := b.eggWords(player)
		if !strings.HasPrefix(words, "Isn't it odd, a") || !strings.Contains(words, " laying a") || !strings.HasSuffix(words, " egg?") {
			t.Fatal("the remark reads badly:", words)
		}
		for _, animal := range b.coopLayers() {
			if strings.Contains(words, " "+animal+" laying") {
				goto ok
			}
		}
		t.Fatal("the remark names an animal not in this coop:", words, b.coopLayers())
	ok:
	}
	for _, take := range eggTakes {
		if takes[take] == 0 {
			t.Fatal("nobody takes the eggs this way:", take, takes)
		}
	}
}

// The remark is offered only to someone who has seen the coop or an egg,
// and never to the grieving.
func TestEggTalkNeedsTheEggs(t *testing.T) {
	c := townWith(t, 3, TownVillage, 0, -1, nil)
	b := c.town
	listener := b.TownsfolkID(1)
	moveTo(b, listener, Placement{Cell: b.Entities[player].Placement.Cell})
	b.FirstSeen = map[string]map[string]int64{player: {b.coopID(): 1}}
	view, err := b.Observe(c.scope, player)
	if err != nil || !b.canTalk(view, listener) {
		t.Fatal("can't talk to", listener, err)
	}
	has := func() bool {
		for _, choice := range b.dialogueChoices(view, listener, true) {
			if choice.Line == EggLine {
				return true
			}
		}
		return false
	}
	if !has() {
		t.Fatal("no remark on the eggs")
	}
	saved := b.FirstSeen
	b.FirstSeen = nil
	if has() {
		t.Fatal("a remark on eggs never seen")
	}
	b.FirstSeen = saved
	if old := (&Town{ContentVersion: eggTalkVersion - 1}); old.eggTalk() {
		t.Fatal("an older town talks about eggs")
	}
}
