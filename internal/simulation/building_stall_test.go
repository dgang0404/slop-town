// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Left alone a site looks it, wears in bad weather as far as its footings, and
// in the end is anybody's to carry on.
func TestASiteLeftStanding(t *testing.T) {
	t.Parallel()
	c, b, _ := buildingTown(t, 42)
	at := b.freePlots()[0]
	other := b.grownTownsfolk()[0]
	cl := b.Council.clone()
	cl.Builds = []Build{{Asker: other, Door: at.door, Plan: b.designs()[0], Asked: 1, Given: 1, Goes: 9, Flaws: 9, Loads: 1, Last: 2}}
	b.Council = cl
	withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: b.outsideOf(at)} })
	idle := b.minutes(siteStandsIdle)
	look := func(day int64) string {
		b.now = tickAt(day, 11*60)
		return b.siteLook(b.outsideOf(at), player)
	}
	fresh, left, open := look(1+idle), look(2+idle), look(2+idleTwice*idle)
	t.Log(fresh, "|", left, "|", open)
	if fresh == left || left == open || !strings.HasPrefix(left, fresh) {
		t.Fatal("it doesn't look left")
	}
	b.now = tickAt(2+idle, 11*60)
	if b.buildingWork(player) != nil {
		t.Fatal("taken while it was still theirs")
	}
	goes := b.buildOf(other).Goes
	for day := 2 + idle; day < 120; day++ {
		b.now = tickAt(day, 7*60)
		b.morningLoads(day)
	}
	x := b.buildOf(other)
	t.Log("goes", goes, "then", x.Goes, "flaws", x.Flaws)
	if x.Goes >= goes || b.stageAt(x.Plan, x.Goes).id == "ground" || x.Flaws > x.Goes {
		t.Fatal("the weather did nothing, or took the footings", *x)
	}
	if got := b.buildingWork(player); len(got) != 1 || got[0] != siteTakeOver {
		t.Fatal(got)
	}
	effect, no := b.planBuild(player, b.Entities[player], siteTakeOver)
	if no != nil {
		t.Fatal(no)
	}
	t.Log(effect.message)
	was := x.Goes
	b.installCouncil(effect.payload)
	if x := b.buildOf(player); b.buildOf(other) != nil || x == nil || x.Goes != was || b.siteIdle(x) {
		t.Fatal("not carried on", x)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	if !restores(t, b, c) {
		t.Fatal("the save lost it")
	}
}
