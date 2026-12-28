// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
)

// A note goes up, those who care to come do, and they build by the same rules.
func TestABuildingDay(t *testing.T) {
	t.Parallel()
	c, b, _ := buildingTown(t, 42)
	at := b.freePlots()[0]
	cl := b.Council.clone()
	cl.Builds = []Build{{Asker: player, Door: at.door, Plan: b.designs()[0], Asked: 1, Given: 1}}
	b.Council = cl
	withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: b.outsideOf(at)} })
	b.now = tickAt(3, 11*60)
	effect, no := b.planDay(player, "day 1")
	if no != nil {
		t.Fatal(no)
	}
	t.Log(effect.message)
	b.installCouncil(effect.payload)
	if _, no := b.planDay(player, "day 2"); no == nil || b.dayOptions(player) != nil {
		t.Fatal("two building days at once")
	}

	// Liked, more come than for a stranger, and nobody who's at work.
	x := b.buildOf(player)
	strangers := len(b.handsFor(x, 4))
	was := map[string]map[string]int{}
	for i, id := range b.grownTownsfolk() {
		was[id] = b.Entities[id].Affection
		if i%8 == 0 {
			withTraits(b, id, func(e *SpatialEntity) { e.Affection = map[string]int{player: maxAffection} })
		}
	}
	friends := b.handsFor(x, 4)
	t.Log("strangers", strangers, "friends", len(friends))
	if len(friends) == 0 || len(friends) <= strangers || len(friends) > siteHandsMost {
		t.Fatal("who came", strangers, friends)
	}
	for id, liked := range was {
		withTraits(b, id, func(e *SpatialEntity) { e.Affection = maps.Clone(liked) })
	}
	for _, id := range friends {
		b.warmTo(id, player) // As the game does it, with its fading.
		b.warmTo(id, player)
	}
	before := map[string]int{}
	for _, id := range friends {
		before[id] = b.Entities[id].Affection[player]
	}

	b.now = tickAt(4, 9*60+30)
	b.morningLoads(4)
	x = b.buildOf(player)
	if len(x.Coming) == 0 || x.Loads < len(x.Coming) {
		t.Fatal("nobody came, or without a load", *x)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	c.clock.tick = b.now
	var heard []string
	look := ""
	for i := 0; i < 4*60 && len(heard) < 6; i++ {
		withTraits(c.town, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: c.town.outsideOf(at)} })
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", i), ActionWait, ActionArgs{}))
		if r.Status != "accepted" {
			t.Fatal(r)
		}
		for _, line := range strings.Split(r.Message, "\n") {
			if strings.Contains(line, "another piece in") || strings.Contains(line, "a whole load comes down") {
				heard = append(heard, line)
			}
		}
		c.town.now = c.clock.Tick()
		if l := c.town.siteLook(c.town.outsideOf(at), player); strings.Contains(l, "come to help") || strings.Contains(l, "sleeves") {
			look = l
		}
	}
	x = c.town.buildOf(player)
	t.Log(c.town.ClockMinute(c.clock.Tick())/60, "o'clock", *x, "\n"+look, "\n"+strings.Join(heard, "\n"))
	if len(heard) == 0 || look == "" || x.Goes == 0 || len(x.Worked) == 0 {
		t.Fatal("nobody seen building")
	}
	for _, id := range x.Worked {
		if !slices.Contains(x.Coming, id) || c.town.Entities[id].Affection[player] <= before[id] || c.town.Entities[player].Affection[id] == 0 {
			t.Error("an hour side by side did nothing for", id, c.town.Entities[id].Affection[player], c.town.Entities[player].Affection[id])
		}
	}
	// Lunch, for as many as there's food for.
	b = c.town
	there := b.siteHelpers(x)
	for i := range len(there) - 1 {
		b.Entities[fmt.Sprintf("town/test-pie-%d", i)] = SpatialEntity{Kind: Item, Name: "pie", Food: true, Portable: true, Placement: Placement{HolderID: player}}
	}
	liked := b.Entities[there[0]].Affection[player]
	if !slices.Contains(b.buildingWork(player), siteLunch) {
		t.Fatal("no lunch to offer", b.buildingWork(player))
	}
	r := c.Submit(player, spatialProposal(c, "lunch", ActionBuild, ActionArgs{Body: siteLunch}))
	t.Log(r.Message)
	if e := c.town.Entities[there[0]]; r.Status != "accepted" || len(there) < 2 || e.Affection[player] <= liked && liked < maxAffection || len(c.town.siteFood(player)) != 0 || slices.Contains(c.town.buildingWork(player), siteLunch) {
		t.Fatal("lunch did nothing", r, liked, e.Affection[player])
	}
	// The right tool helps, and only for its own craft.
	c.town.Entities["town/test-saw"] = SpatialEntity{Kind: Item, Name: "saw", Portable: true, Placement: Placement{HolderID: player}}
	if c.town.siteTool(player, "carpenter") != "town/test-saw" || c.town.siteTool(player, "mason") != "" {
		t.Fatal("the wrong tool")
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
	if !restores(t, c.town, c) {
		t.Fatal("the save lost it")
	}
}
