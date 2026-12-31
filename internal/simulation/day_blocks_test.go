// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

func TestTheNextThingInABlock(t *testing.T) {
	t.Parallel()
	_, b, _ := buildingTown(t, 42)
	id := player
	home := b.homeOf(id)
	b.now = 0
	at := func(minute int64) Scene {
		saved := b.now
		b.now = tickAt(3, minute)
		defer func() { b.now = saved }()
		obs, err := b.Observe(Scope{WorldID: b.WorldID, TimelineID: "main"}, id)
		if err != nil {
			t.Fatal(err)
		}
		return Scene{Observation: obs, tick: tickAt(3, minute)}
	}
	fresh := func(cell CellPosition) {
		withTraits(b, id, func(e *SpatialEntity) {
			e.Placement, e.Fatigue, e.Hurt, e.Hungry, e.BusyWith, e.BusyUntil, e.Asleep, e.ToiletBy, e.Exhausted = Placement{Cell: cell}, 0, 0, false, "", 0, false, 0, false
		})
	}
	fresh(home.Outside)
	if ends := b.PartEnds(at(9 * 60)); len(ends) != 3 || ends[0] != tickAt(3, noonMinute) || ends[1] != tickAt(3, eveningMinute) || ends[2] <= ends[1] {
		t.Fatal(ends)
	}
	if ends := b.PartEnds(at(18 * 60)); len(ends) != 1 {
		t.Fatal(ends)
	}
	so := BlockSoFar{Until: tickAt(3, noonMinute)}
	if s := b.NextInBlock(at(noonMinute), BlockRest, so); !s.Over {
		t.Fatal("a part of the day never ended", s)
	}
	if s := b.NextInBlock(at(10*60), BlockSleep, so); s.Action != ActionGoHome {
		t.Fatal(s)
	}
	so.Failed = map[string]bool{BlockStep{Action: ActionGoHome}.Key(): true}
	if s := b.NextInBlock(at(10*60), BlockSleep, so); s.Action == ActionGoHome {
		t.Fatal("tried again what was refused")
	}
	so.Failed = nil

	// Time off isn't all one thing, and it's the same again for the same minute.
	did := map[ActionKind]bool{}
	for minute := int64(9 * 60); minute < eveningMinute; minute += 10 {
		so := BlockSoFar{Until: tickAt(3, eveningMinute)}
		s := b.NextInBlock(at(minute), BlockRest, so)
		if again := b.NextInBlock(at(minute), BlockRest, so); s.Over || s.Asks || again.Key() != s.Key() {
			t.Fatal(minute, s, again)
		}
		did[s.Action] = true
	}
	if len(did) < 2 {
		t.Fatal("a day off is all the same", did)
	}

	// Hungry with nothing to eat, it asks, once, and never offers to buy.
	for item, x := range b.Entities {
		if x.Food {
			x.Gone = true
			b.Entities[item] = x
		}
	}
	withTraits(b, id, func(e *SpatialEntity) { e.Hungry, e.ToiletBy = true, 0 })
	if s := b.NextInBlock(at(10*60), BlockFriends, so); !s.Asks || s.Say == "" {
		t.Fatal(s)
	}
	so.Hungry = true
	if s := b.NextInBlock(at(10*60), BlockRest, so); s.Asks {
		t.Fatal("asked twice", s)
	}

	// Short of sleep, a chair won't do: they get to bed.
	fresh(home.Entry)
	withTraits(b, id, func(e *SpatialEntity) { e.Exhausted = true })
	if s := b.NextInBlock(at(23*60), BlockSleep, BlockSoFar{}); s.Action != ActionSleep {
		t.Fatal("never got to bed", s)
	}
	fresh(home.Outside)

	// Their own plot, and the building there.
	fresh(home.Outside)
	plot := b.freePlots()[0]
	cl := b.Council.clone()
	cl.Builds = []Build{{Asker: id, Door: plot.door, Plan: BuildPlan{Walls: b.wallsHere()[0], Rooms: 1}, Asked: 1, Given: 1, Loads: 2, Goes: 2}}
	b.Council = cl
	if !slices.Contains(b.DayBlocks(at(10*60)), BlockBuilding) {
		t.Fatal(b.DayBlocks(at(10 * 60)))
	}
	if s := b.NextInBlock(at(10*60), BlockBuilding, so); s.Action != ActionGoSpot || s.Args.Body != spotPlot {
		t.Fatal(s)
	}
	fresh(b.outsideOf(plot))
	if s := b.NextInBlock(at(10*60), BlockBuilding, so); s.Action != ActionBuild {
		t.Fatal(s)
	}
	withTraits(b, id, func(e *SpatialEntity) { e.Hurt = 2 })
	if s := b.NextInBlock(at(10*60), BlockBuilding, so); !s.Asks {
		t.Fatal("went on hurt", s)
	}

	// Whoever matters stops it; a stranger's word doesn't. Trouble always does.
	who := ""
	for _, x := range b.sortedActors() {
		if x != id && !b.knowsGreeting(id, x) && !b.likes(id, x) {
			who = x
			break
		}
	}
	if who == "" {
		t.Fatal("no strangers")
	}
	stops := func(by, whom string) bool { return b.StopsBlock(id, []Interruption{{By: by, Who: whom}}) }
	if !b.StopsBlock(id, []Interruption{{By: StoppedByPerson, Who: who, NeedsReply: true}}) {
		t.Fatal("a direct request was treated as passing conversation")
	}
	if stops(StoppedByPerson, who) || !stops(StoppedByDanger, "") || !stops(StoppedByShow, "") || !stops(StoppedByPerson, "") {
		t.Fatal("stopped for the wrong things")
	}
	withTraits(b, id, func(e *SpatialEntity) {
		e.AffectionFade = nil
		e.Affection = map[string]int{who: maxAffection}
	})
	if !stops(StoppedByPerson, who) {
		t.Fatal("didn't stop for somebody they like")
	}
}

func TestPlanningWords(t *testing.T) {
	got, err := ParseBlocks("work, my house and friends, bed")
	if err != nil || strings.Join(got, " ") != "work building friends sleep" {
		t.Fatal(got, err)
	}
	if _, err := ParseBlocks("work, robbery"); err == nil {
		t.Fatal("took anything")
	}
}
