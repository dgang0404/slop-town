// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"strings"
	"testing"
)

// Anyone may ask a worker on shift for work, knead at the bench for them and
// be thanked, once a day. The reward is thanks and the practice, not pay.
func TestLendingAHandAtWork(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	prefix := url.PathEscape(b.WorldID) + "/"
	baker, guest := prefix+b.staffPosts()[0].LocalID(), prefix+"guest"
	withTraits(b, baker, func(e *SpatialEntity) { e.Warm = traitMiddle }) // Neither warm nor prickly.
	withTraits(b, player, func(e *SpatialEntity) { e.Strength, e.Coordination = handNeed, handNeed })
	bench := b.Entities[prefix+"prep-bench"].Placement.Cell
	b.now = c.clock.Tick()
	if !b.canOfferHand(player, baker) || !b.canOfferHand(guest, baker) || b.canOfferHand(baker, guest) {
		t.Fatal("offering a hand isn't open to everyone alike, or a non-worker was asked")
	}
	near := func() {
		b = c.town
		moveTo(b, player, Placement{Cell: bench})
		at := bench
		at.X--
		moveTo(b, baker, Placement{Cell: at})
	}
	near()
	r := c.Submit(player, spatialProposal(c, "offer", ActionSpeak, ActionArgs{Target: baker, Speech: WorkLine}))
	b = c.town
	if r.Status != "accepted" || !strings.Contains(r.Message, "knead the dough") {
		t.Fatal(r)
	}
	if e := b.Entities[player]; e.HelpingFor != baker || e.HelpingDay == 0 {
		t.Fatal("the work wasn't taken on", e.HelpingFor)
	}
	if s, _ := c.Scene(player); len(s.Tasks) == 0 || !strings.Contains(strings.Join(s.Tasks, " "), "Knead the dough") {
		t.Fatal("the work isn't in tasks", s.Tasks)
	}
	pleased, warmth := b.Entities[baker].Pleased, b.Entities[baker].Affection[player]
	near()
	r = c.Submit(player, spatialProposal(c, "knead", ActionKnead, ActionArgs{}))
	b = c.town
	if r.Status != "accepted" || !strings.Contains(r.Message, "real help") {
		t.Fatal("no thanks", r)
	}
	if b.Entities[baker].Pleased <= pleased || b.Entities[baker].Affection[player] < warmth || b.Entities[player].HelpedDay == 0 {
		t.Fatal("the worker wasn't pleased or didn't warm")
	}
	if s, _ := c.Scene(player); len(s.Tasks) != 0 || len(s.DoneTasks) == 0 {
		t.Fatal("the work didn't move to done", s.Tasks, s.DoneTasks)
	}
	near()
	if r := c.Submit(player, spatialProposal(c, "again", ActionSpeak, ActionArgs{Target: baker, Speech: WorkLine})); !strings.Contains(r.Message, "done plenty") {
		t.Fatal("more than once a day", r.Message)
	}
	b = c.town
	if data, err := b.Snapshot(); err != nil {
		t.Fatal(err)
	} else if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal("work taken on doesn't restore", err)
	}
	// A prickly worker sometimes keeps it in hand, by the seed.
	withTraits(b, baker, func(e *SpatialEntity) { e.Warm = calmLevel })
	withTraits(b, guest, func(e *SpatialEntity) { e.Strength, e.Coordination = handNeed, handNeed })
	refused := 0
	for day := int64(1); day <= 20; day++ {
		b.now = day * minutesPerDay
		if words, given := b.workReply(guest, baker); !given && strings.Contains(words, "in hand") {
			refused++
		}
	}
	if refused == 0 || refused == 20 {
		t.Fatal("a prickly worker's answer isn't seeded", refused)
	}
	b.ContentVersion = needfulRequestsVersion
	if b.canOfferHand(player, baker) {
		t.Fatal("older town offered work")
	}
}

// Lending a hand asks for the stats the task uses. Someone short in strength
// or coordination is turned down kindly, and nothing changes hands.
func TestLendingAHandNeedsTheStatsForTheTask(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	prefix := url.PathEscape(b.WorldID) + "/"
	baker := prefix + b.staffPosts()[0].LocalID()
	withTraits(b, baker, func(e *SpatialEntity) { e.Warm = traitMiddle })
	b.now = c.clock.Tick()
	if stats := b.handTaskStats(); len(stats) != 2 {
		t.Fatal("kneading should ask for the bake task's stats", stats)
	}
	for _, tc := range []struct {
		strength, coordination int
		words                  string
		given                  bool
	}{
		{handNeed - 1, 10, "heavy work", false},
		{10, handNeed - 1, "knack", false},
		{handNeed, handNeed, "knead the dough", true},
	} {
		withTraits(b, player, func(e *SpatialEntity) { e.Strength, e.Coordination = tc.strength, tc.coordination })
		words, given := b.workReply(player, baker)
		if given != tc.given || !strings.Contains(words, tc.words) {
			t.Fatal(tc, words, given)
		}
	}
	// The same bar for a resident.
	guest := prefix + "guest"
	withTraits(b, guest, func(e *SpatialEntity) { e.Strength, e.Coordination = 1, 10 })
	if _, given := b.workReply(guest, baker); given {
		t.Fatal("a resident short of strength was given the work")
	}
	b.ContentVersion = lendHandVersion
	withTraits(b, player, func(e *SpatialEntity) { e.Strength = 1 })
	if _, given := b.workReply(player, baker); !given {
		t.Fatal("a version-202 town asked for stats")
	}
}
