// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Whoever broke something can say sorry, which some take and some want a day
// for, or pay, which settles it; both through a real talk.
func TestSorryForAThingBroken(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownLarge, 0, -1, nil)
	b := c.town
	me := b.playerID()
	c.clock.tick = tickAt(3, 11*60)
	b.now = c.clock.tick
	id := thingFor(b, me, "mug", "china", conditionBroken)
	taken, later := "", ""
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if bz.Shut || bz.Worker == "" || bz.Worker == me {
			continue
		}
		if b.takesSorry(bz.Worker, id) {
			taken = bz.Worker
		} else {
			later = bz.Worker
		}
	}
	if taken == "" || later == "" {
		t.Fatal("everybody the same", taken, later)
	}
	at := b.counterOf(&b.Businesses[0])
	say := func(owner, intent string) string {
		b := c.town
		for i := range b.Businesses {
			if w := b.Businesses[i].Worker; w == owner {
				at = b.counterOf(&b.Businesses[i])
			}
		}
		freeAt(b, owner, at)
		freeAt(b, me, at)
		for _, l := range b.breakageLines(me, owner) {
			if l.Line.Intent == intent {
				if strings.ContainsAny(l.Words, "{}") {
					t.Error(l.Words)
				}
				r := c.Submit("town/player", spatialProposal(c, intent+owner, ActionSpeak, ActionArgs{Target: owner, Speech: l.Line}))
				if r.Status != "accepted" {
					t.Fatal(r.Message)
				}
				t.Log(r.Message)
				if !strings.Contains(r.Message, l.Words) || strings.Contains(r.Message, "“”") {
					t.Error("the words weren't said", r.Message)
				}
				return r.Message
			}
		}
		t.Fatal("not offered", intent)
		return ""
	}
	owes := func(owner string) { c.town.keepBreakage(owner, id, &Breakage{By: me, Name: "mug", Cost: 3}) }

	owes(taken)
	say(taken, brokeSorryIntent)
	if c.town.Entities[taken].Breakages != nil {
		t.Error("a sorry taken didn't settle it")
	}
	owes(later)
	say(later, brokeSorryIntent)
	if x := c.town.Entities[later].Breakages[id]; x.Sorry != 3 && x.Sorry != townDay(c.town.now) || !restores(t, c.town, c) {
		t.Error("a sorry turned down", x, c.town.Validate())
	}
	for _, l := range c.town.breakageLines(me, later) {
		if l.Line.Intent == brokeSorryIntent {
			t.Error("offered twice in a day")
		}
	}
	e := c.town.Entities[me]
	e.Money = 10
	c.town.Entities[me] = e
	total, theirs := c.town.moneyTotal(), c.town.Entities[later].Money
	say(later, brokePayIntent)
	if c.town.Entities[me].Money != 7 || c.town.Entities[later].Money != theirs+3 || c.town.moneyTotal() != total || c.town.Entities[later].Breakages != nil {
		t.Error("paying", c.town.Entities[me].Money, c.town.Entities[later].Money, theirs)
	}
	if len(c.town.breakageLines(me, later)) != 0 {
		t.Error("still offered")
	}
}
