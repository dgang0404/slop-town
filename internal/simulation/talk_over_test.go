// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func talkOvers(t *testing.T, b *Town, player string, ticks int64) (n int) {
	t.Helper()
	view := mustObserve(t, b, player)
	members := b.tableMembers(view)
	for tick := int64(2); tick <= ticks; tick++ {
		b.now = tick
		if _, ok := b.talkedOverAtTable(view, tableQuestions[0], members); ok {
			n++
		}
	}
	b.now = 0
	return n
}

// A calm table never talks over the player. Once the guest is irritated, or
// someone there is at 8 or more, it can.
func TestWhoTalksOverThePlayer(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := fullFeelingsTown(t, 42)
	b := c.town
	me := b.Entities[player]
	me.Placement = b.Entities[guest].Placement
	b.Entities[player] = me
	if n := talkOvers(t, b, player, 300); n != 0 {
		t.Fatal("a calm table talked over the player", n)
	}
	g := b.Entities[guest]
	g.Irritated, g.IrritatedFade = 1, 6*60
	b.Entities[guest] = g
	irritated := talkOvers(t, b, player, 300)
	if irritated == 0 || irritated == 299 {
		t.Fatal(irritated)
	}
	g.Irritated, g.IrritatedFade = 0, 0
	b.Entities[guest] = g
	// A pleased clerk is at 8 in this circle.
	k := b.Entities[clerk]
	k.Pleased, k.PleasedFade = 1, 60
	b.Entities[clerk] = k
	if b.readinessIn(clerk, []string{guest, clerk, player}) != talkOverLevel || talkOvers(t, b, player, 300) == 0 {
		t.Fatal(b.readinessIn(clerk, []string{guest, clerk, player}))
	}
}

// The player cuts in on the guest at the first chance, which irritates
// them. Asking the table afterwards, the guest soon talks over the player.
func TestAnIrritatedGuestTalksOverThePlayer(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	c := fullFeelingsTown(t, 6) // On seed 6 a cut-in on the guest lands in the first minutes.
	midPlayer(c)
	beside := c.town.Entities[guest].Placement.Cell // Standing by the table, east of it.
	beside.X++
	moveTo(c.town, player, Placement{Cell: beside})
	// Cut in whenever the guest speaks, until a cut-in lands (cutInLands).
	for tick := c.clock.Tick() + 1; c.town.Entities[guest].Irritated == 0; tick++ {
		if tick > 120 {
			t.Fatal("no cut-in on the guest landed")
		}
		waitUntilTick(t, c, tick)
		choices, err := c.TableChoices(player)
		if err != nil {
			t.Fatal(err)
		}
		if i := slices.IndexFunc(choices, func(x DialogueChoice) bool { return x.Line.Intent == cutInIntent && x.Line.To == guest }); i >= 0 {
			if r := c.Submit(player, spatialProposal(c, fmt.Sprint("cut-", tick), ActionAskTable, ActionArgs{Speech: choices[i].Line})); r.Status != "accepted" {
				t.Fatal(r)
			}
			tick = c.clock.Tick()
		}
	}
	question := tableQuestions[1]
	for cut := c.clock.Tick(); c.clock.Tick() < cut+60; {
		next := *c.town
		next.now = c.clock.Tick() + 1
		_, over := next.talkedOverAtTable(mustObserve(t, &next, player), question, next.tableMembers(mustObserve(t, &next, player)))
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("ask-", c.clock.Tick()), ActionAskTable, ActionArgs{Speech: question.Line}))
		if r.Status != "accepted" {
			t.Fatal(r)
		}
		if !over {
			if strings.Contains(r.Message, "talks over you") {
				t.Fatal("talked over against the roll", r.Message)
			}
			continue
		}
		if !strings.Contains(r.Message, named(c.town, "The guest talks over you, and nobody hears your question.")) {
			t.Fatal(r.Message)
		}
		// At 4 the player is in the middle, so being talked over leaves no feeling.
		if me := c.town.Entities[player]; me.Irritated != 0 || strings.Contains(r.Message, "cut in") {
			t.Fatal(me.Irritated, r.Message)
		}
		pages, err := c.Journal(player)
		if err != nil {
			t.Fatal(err)
		}
		if speech := pages[len(pages)-1].Conversation; speech.TalkedOverBy != c.town.Entities["town/guest"].Name || speech.Reply != "" {
			t.Fatal(speech)
		}
		if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
			t.Fatal(err)
		}
		if !restores(t, c.town, c) {
			t.Fatal("rejected the save")
		}
		return
	}
	t.Fatal("the irritated guest never talked over the player")
}

// A player at 6 or more who is talked over is irritated, which they feel and
// the table can see.
func TestBeingTalkedOverIrritatesAnOutgoingPlayer(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	c := fullFeelingsTown(t, 42)
	midPlayer(c)
	walkTo(t, c, South, South)
	b := c.town
	g := b.Entities[guest]
	g.Irritated, g.IrritatedFade = 2, 6*60
	b.Entities[guest] = g
	me := b.Entities[player]
	me.Pleased, me.PleasedFade = 2, 60 // 5 + 2 - 1 for the strangers = 6.
	b.Entities[player] = me
	question := tableQuestions[1]
	for c.clock.Tick() < 200 {
		next := *c.town
		next.now = c.clock.Tick() + 1
		_, over := next.talkedOverAtTable(mustObserve(t, &next, player), question, next.tableMembers(mustObserve(t, &next, player)))
		if !over {
			c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{}))
			continue
		}
		r := c.Submit(player, spatialProposal(c, "ask", ActionAskTable, ActionArgs{Speech: question.Line}))
		if !strings.HasSuffix(r.Message, "You want to cut in.") || c.town.Entities[player].Irritated == 0 { // How many steps is the player's own (unsettling_ways.go).
			t.Fatal(r.Message, c.town.Entities[player].Irritated)
		}
		var seen int
		for _, id := range []string{guest, "town/clerk"} {
			for _, e := range expressionsSeen(c.town, id) {
				if e.Subject == player && e.Expression == setJaw {
					seen++
				}
			}
		}
		if seen != 2 {
			t.Fatal(seen)
		}
		if !restores(t, c.town, c) {
			t.Fatal("rejected the save")
		}
		return
	}
	t.Fatal("never talked over")
}
