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
