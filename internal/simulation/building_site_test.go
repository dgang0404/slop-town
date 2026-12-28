// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// A house put up go by go: its choices, its materials, its flaws and its end.
func TestPuttingAHouseUp(t *testing.T) {
	t.Parallel()
	c, b, _ := buildingTown(t, 42)
	plan := b.designs()[0]
	plan.Rooms, plan.Porch = 1, false
	at := b.freePlots()[0]
	cl := b.Council.clone()
	cl.Builds = []Build{{Asker: player, Door: at.door, Plan: plan, Asked: 1, Given: 1}}
	b.Council = cl
	withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: b.outsideOf(at)} })
	b.now = tickAt(3, 11*60)
	do := func(body string) string {
		t.Helper()
		effect, no := b.planBuild(player, b.Entities[player], body)
		if no != nil {
			return "no: " + no.message
		}
		b.installCouncil(effect.payload)
		e := effect.entity
		if effect.kind == siteWorked {
			b.workedOnSite(Event{ActorID: player, Tick: b.now, Payload: effect.payload}, &e)
		}
		withTraits(b, player, func(old *SpatialEntity) {
			*old = e
			old.BusyWith, old.BusyUntil = "", 0 // Rested and fed, so it's the building that's tried.
			old.Hungry, old.DaysUnfed, old.WokeAt, old.AteBy, old.Exhausted, old.Groggy, old.Fatigue = false, 0, b.now, b.now+600, false, false, 0
		})
		return effect.message
	}
	x := func() *Build { return b.buildOf(player) }
	t.Log(b.siteLook(b.Entities[player].Placement.Cell, player))
	if said := do(""); !strings.HasPrefix(said, "no: ") {
		t.Fatal("built out of nothing", said)
	}
	b.morningLoads(townDay(b.now))
	b.Entities["town/test-log"] = SpatialEntity{Kind: Item, Name: "log", Portable: true, Placement: Placement{HolderID: player}}
	if got := b.buildingWork(player); !slices.Equal(got, []string{"", "all day", siteGame, "with log", "day 1", "day 2", "day 3"}) {
		t.Fatal(got)
	}
	t.Log(do("with log"))
	if x().Loads != siteLoads+1 || b.siteThing(player, "log") != "" {
		t.Fatal("the log didn't go in", x())
	}
	if said := do("1"); !strings.HasPrefix(said, "no: ") {
		t.Fatal("chose with nothing begun", said)
	}
	asked := do("")
	if again := do(""); asked != again || len(b.siteChoices(player)) != 2 {
		t.Fatal("asked again, it changed", asked, again)
	}
	looks, tries := map[string]bool{}, 0
	for ; !x().finished(); tries++ {
		if tries > 80 {
			t.Fatal("it never gets done", x())
		}
		b.now += 90
		if b.siteDark(b.now) {
			if said := do(""); !strings.HasPrefix(said, "no: ") {
				t.Fatal("built in the dark", said)
			}
			b.now = tickAt(townDay(b.now)+1, 9*60)
			b.morningLoads(townDay(b.now))
		}
		if x().Loads == 0 {
			b.morningLoads(townDay(b.now))
		}
		do("")
		look := b.siteLook(b.Entities[player].Placement.Cell, player)
		if !looks[look] {
			looks[look] = true
			t.Log(look)
		}
		said := do([]string{"1", "2", siteAuto}[tries%3])
		if strings.HasPrefix(said, "no: ") {
			t.Fatal(said)
		}
		if tries%5 == 0 {
			t.Log(said)
		}
		if err := b.Validate(); err != nil {
			t.Fatal(err)
		}
	}
	t.Log("goes", x().Goes, "tries", tries, "flaws", x().Flaws, "hurt", b.Entities[player].Hurt, b.siteLook(b.Entities[player].Placement.Cell, player))
	if x().Goes != houseGoes || x().Done == 0 || len(looks) < 4 || b.buildingWork(player) != nil || b.buildOptions(player) != nil {
		t.Fatal("not finished as it should be", x(), looks)
	}
	if tries > 24 {
		t.Error("somebody rested and fed took", tries, "goes at a house of", houseGoes)
	}
	if !restores(t, b, c) {
		t.Fatal("the save lost it", b.Validate())
	}
}

// Building is a long action like any other, and the choice doesn't cost the hour.
func TestAnHourOfBuilding(t *testing.T) {
	t.Parallel()
	c, b, _ := buildingTown(t, 42)
	at := b.freePlots()[0]
	cl := b.Council.clone()
	cl.Builds = []Build{{Asker: player, Door: at.door, Plan: b.designs()[0], Asked: 1, Given: 1, Loads: 2}}
	b.Council = cl
	withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: b.outsideOf(at)} })
	c.clock.tick = tickAt(3, 11*60)
	b.now = c.clock.tick
	act := func(body string) {
		t.Helper()
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("build-", body, "-", c.clock.Tick()), ActionBuild, ActionArgs{Body: body}))
		if r.Status != "accepted" {
			t.Fatal(r)
		}
		t.Log(c.clock.Tick(), r.Message)
	}
	was := c.clock.Tick()
	act("")
	if c.clock.Tick() > was+2 {
		t.Fatal("the choice took", c.clock.Tick()-was, "minutes")
	}
	act("1")
	if c.town.buildOf(player).Asking != 0 {
		t.Fatal("the answer wasn't taken")
	}
	x, e := c.town.buildOf(player), c.town.Entities[player]
	t.Log("busy until", e.BusyUntil, "from", was, *x)
	if took := e.BusyUntil - was; x.Loads != 1+siteLoads || x.Asking != 0 || e.BusyWith != ActionBuild || took < int64(buildTakes.least) || took > int64(buildTakes.most)+5 {
		t.Fatal("one go didn't use one load of the two and the morning's", *x)
	}
}

// A go played by hand: a steady game builds as well as the best roll, and one
// handed back goes by the dice.
func TestAGoPlayedAsAGame(t *testing.T) {
	t.Parallel()
	c, b, _ := buildingTown(t, 42)
	at := b.freePlots()[0]
	cl := b.Council.clone()
	cl.Builds = []Build{{Asker: player, Door: at.door, Plan: b.designs()[0], Asked: 1, Given: 1, Loads: 4}}
	b.Council = cl
	withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: b.outsideOf(at)} })
	c.clock.tick = tickAt(3, 11*60)
	b.now = c.clock.tick
	n := 0
	act := func(body string) string {
		t.Helper()
		n++
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("game-", n), ActionBuild, ActionArgs{Body: body}))
		if r.Status != "accepted" {
			t.Fatal(body, r)
		}
		return r.Message
	}
	t.Log(act(siteGame))
	if e := c.town.Entities[player]; !playingOnSite(e) || c.town.jobGameBoard(player) == nil || e.BusyWith == ActionBuild {
		t.Fatal("no game")
	}
	last := ""
	for playingOnSite(c.town.Entities[player]) && n < 20 {
		b, e := c.town, c.town.Entities[player]
		g := e.Choice.Game
		low, high := jobSteady(g.Tier)
		best, off := "hold", 99
		for move, by := range map[string]int{"up": jobNudge, "down": -jobNudge, "hold": 0} {
			d := g.Level + by + b.jobDrift(jobGameKey(player, e.Choice), g.Step) - (low+high)/2
			if d = max(d, -d); d < off {
				best, off = move, d
			}
		}
		last = act(best)
	}
	x := c.town.buildOf(player)
	t.Log(last, *x)
	if x.Goes != 1 || x.Flaws != 0 || c.town.Entities[player].BusyWith != ActionBuild {
		t.Fatal("a steady game didn't build well", *x)
	}
	withTraits(c.town, player, func(e *SpatialEntity) { e.BusyWith, e.BusyUntil = "", 0 })
	act(siteGame)
	loads := c.town.buildOf(player).Loads
	act(siteAuto)
	if x := c.town.buildOf(player); x.Loads != loads-1 || playingOnSite(c.town.Entities[player]) {
		t.Fatal("handing it back did nothing", *x)
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
}
