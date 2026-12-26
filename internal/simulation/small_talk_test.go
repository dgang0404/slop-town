// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"testing"
)

// Townsfolk free in the same place stop for a word with people they know,
// or meet a stranger, and the same two don't chat again for hours. Coworkers
// and near neighbours know each other without an introduction.
func TestTownsfolkMakeSmallTalk(t *testing.T) {
	t.Parallel()
	c := townOf(t, 7, TownTown, 0, nil)
	b := c.town
	var neighbours, coworkers bool
	for i := 1; i <= b.townsfolkCount(); i++ {
		for j := i + 1; j <= b.townsfolkCount(); j++ {
			a, o := b.TownsfolkID(i), b.TownsfolkID(j)
			h, g := b.homeOf(a), b.homeOf(o)
			if h != g && h.Outside.FloorID == g.Outside.FloorID && max(h.Number-g.Number, g.Number-h.Number) <= smallTalkNeighbours {
				neighbours = neighbours || b.knowsForTalk(a, o)
			}
			if w := b.workplaceOf(a); w != nil && w == b.workplaceOf(o) {
				coworkers = coworkers || b.knowsForTalk(a, o)
			}
		}
	}
	if !neighbours || !coworkers {
		t.Fatal("near neighbours or coworkers don't know each other", neighbours, coworkers)
	}
	talks, meetings := 0, 0
	last, walked := map[string]int64{}, map[string]int64{}
	for minute := range 24 * 60 {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("t-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
	}
	b = c.town
	for _, e := range c.History() {
		if !b.isTownsfolk(e.ActorID) || !b.isTownsfolk(e.Payload.Target) {
			continue
		}
		switch e.Kind {
		case "actors_conversed":
			pair := min(e.ActorID, e.Payload.Target) + "|" + max(e.ActorID, e.Payload.Target)
			if asksToWalk(e.Payload.Dialogue.Statement.Topic) {
				walked[pair] = e.Tick
			}
			if slices.Contains([]string{"bond", walkOutIntent, "personal", "remark"}, e.Payload.Dialogue.Statement.Intent) {
				continue
			} // Invitations, asking how something is done and a remark in passing have their own timing.
			if at, ok := walked[pair]; ok && e.Tick-at <= 70 {
				continue // Out walking together, they talk along the way (walk_together.go: a walk is 25 to 70 minutes).
			}
			talks++
			// Sooner only for “Did you see that?”: still together, and at least a quarter of an hour on.
			if at, ok := last[pair]; ok && e.Tick-at < smallTalkGapMin && (e.Tick-at < togetherMin || e.Tick-at > int64(togetherFor.most)) {
				t.Fatal("the same two chatted again too soon", pair, at, e.Tick)
			}
			last[pair] = e.Tick
		case "actor_introduced":
			meetings++
		}
	}
	if talks == 0 || meetings == 0 {
		t.Fatal("talks", talks, "meetings", meetings)
	}
	marked := 0
	for k := 1; k <= b.townsfolkCount(); k++ {
		marked += len(b.Entities[b.TownsfolkID(k)].SmallTalked)
	}
	if marked == 0 {
		t.Fatal("no small talk marked")
	}
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal("doesn't restore:", err)
	}
	t.Log("talks", talks, "meetings", meetings)
}

// At home, people chat with those they live with, and never with a guest.
func TestFamiliesTalkAtHome(t *testing.T) {
	t.Parallel()
	c := townOf(t, 7, TownTown, 0, nil)
	b := c.town
	var home *Home
	for i := range b.Homes {
		if len(b.Homes[i].household()) >= 2 {
			home = &b.Homes[i]
			break
		}
	}
	if home == nil {
		t.Skip("no shared home in this town")
	}
	a, o := home.household()[0], home.household()[1]
	if !b.talkSpot(a, o) {
		t.Fatal("two who live together, both at home, can't chat", a, o, b.Entities[a].Placement.Cell, b.Entities[o].Placement.Cell)
	}
	for k := 1; k <= b.townsfolkCount(); k++ {
		guest := b.TownsfolkID(k)
		if home.livesIn(guest) {
			continue
		}
		e := b.Entities[guest]
		saved := e
		e.Placement.Cell = b.Entities[a].Placement.Cell
		b.Entities[guest] = e
		if b.talkSpot(a, guest) {
			t.Fatal("small talk with a guest at home", guest)
		}
		b.Entities[guest] = saved
		break
	}
	talks := 0
	for minute := range 24 * 60 {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("h-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		b = c.town
		h := c.History()
		if e := h[len(h)-1]; e.Kind == "actors_conversed" {
			if at := b.homeAt(b.Entities[e.ActorID].Placement.Cell); at != nil && at.livesIn(e.ActorID) && at.livesIn(e.Payload.Target) {
				talks++
			}
		}
	}
	if talks == 0 {
		t.Fatal("nobody chatted at home with those they live with")
	}
	t.Log("talks at home", talks)
}
