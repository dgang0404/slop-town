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

func TestNeighbourAnswersGroupInstead(t *testing.T) {
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	a, z, third := b.TownsfolkID(1), b.TownsfolkID(2), b.TownsfolkID(3)
	at := tableSide(t, b)
	for _, id := range []string{a, z, third} {
		moveTo(b, id, at)
		withTraits(b, id, func(e *SpatialEntity) {
			e.Asleep, e.Seated = false, false
			e.Outgoing = 1
		})
	}
	withTraits(b, a, func(e *SpatialEntity) {
		e.Affection = map[string]int{z: 1}
		e.Careful, e.Outgoing = 10, middleOutgoing
	})
	withTraits(b, third, func(e *SpatialEntity) { e.Outgoing = maxOutgoing })
	for tick := int64(1); tick <= 100; tick++ {
		b.now = tick
		talk := b.residentGroup(c.scope, a, z, tick)
		if talk.payload.Target != third || talk.payload.Dialogue.Statement.Intent != askTableIntent {
			continue
		}
		got := b.goOverToChat(c.scope, a, z, tick, tick)
		if got.payload.Target != third || got.entity.SmallTalked[third] != tick || b.Entities[third].SmallTalked[a] != tick || b.Entities[z].SmallTalked[a] != 0 {
			t.Fatal("chat was lost or credited to the wrong person", got.kind, got.payload.Target)
		}
		return
	}
	t.Fatal("no group question reached the third neighbour")
}

func TestNewVoiceOpensRecentPair(t *testing.T) {
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	a, z, newcomer := b.TownsfolkID(1), b.TownsfolkID(2), b.TownsfolkID(3)
	at := tableSide(t, b)
	for _, id := range []string{a, z, newcomer} {
		moveTo(b, id, at)
		withTraits(b, id, func(e *SpatialEntity) {
			e.Asleep, e.Seated = false, false
			e.Careful, e.Outgoing = 10, middleOutgoing
		})
	}
	b.markChat(newcomer, a, 1)
	b.markChat(newcomer, z, 2)
	b.markChat(a, z, 3)
	for tick := int64(4); tick < 100; tick++ {
		b.now = tick
		if got := b.openNearbyGroup(c.scope, a, []string{z}, tick); got.kind != "" {
			t.Fatal("original pair restarted the talk")
		}
		talk := b.openNearbyGroup(c.scope, newcomer, []string{a, z}, tick)
		if talk.kind == "" {
			continue
		}
		if !publicQuestion(talk.payload.Dialogue) || talk.entityID != newcomer {
			t.Fatal("unexpected opening", talk.kind)
		}
		b.Entities[newcomer] = talk.entity
		if talk.entity.SmallTalked[a] != 1 || talk.entity.SmallTalked[z] != 2 || b.Entities[a].SmallTalked[z] != 3 {
			t.Fatal("changed private chats")
		}
		if !b.groupResting(newcomer, []string{a, z}, tick+1) || !b.groupResting(a, []string{z, newcomer}, tick+1) || b.groupResting(newcomer, []string{a, z}, tick+smallTalkGapMax) {
			t.Fatal("group pause not respected")
		}
		if got := b.openNearbyGroup(c.scope, newcomer, []string{a, z}, tick); got.kind != "" {
			t.Fatal("same question again")
		}
		return
	}
	t.Fatal("newcomer never spoke")
}
