// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func dyingTown(t *testing.T, difficulty string) *Coordinator {
	t.Helper()
	setup := fullTown(TownSetup{Town: TownVillage, Content: brawlPack(t), Difficulty: difficulty})
	c, err := setup.NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// someone is grown-ups of the town who aren't its law.
func someone(b *Town, n int) []string {
	var out []string
	for _, id := range b.sortedActors() {
		if len(out) < n && b.isTownsfolk(id) && !b.isChild(id) && !b.isOfficer(id) {
			out = append(out, id)
		}
	}
	return out
}

func knockDown(b *Town, id, by string, tick int64) {
	withTraits(b, id, func(e *SpatialEntity) { e.Hurt, e.HurtTick, e.Asleep, e.WakeAt = downAt, tick, false, 0 })
	b.sink(id, by, tick)
}

// Only from hard up, only sometimes, and never a child.
func TestWhoCanDieOfAFight(t *testing.T) {
	t.Parallel()
	for _, level := range []string{Easy, Medium, Hard, SuperHard} {
		b := dyingTown(t, level).town
		id, bad, child := someone(b, 1)[0], 0, false
		for tick := range int64(200) {
			knockDown(b, id, "", tick)
			if b.Entities[id].Sinking != nil {
				bad++
			}
			withTraits(b, id, func(e *SpatialEntity) { e.Sinking = nil })
		}
		for _, other := range b.sortedActors() {
			if b.isChild(other) {
				for tick := range int64(50) {
					knockDown(b, other, "", tick)
					child = child || b.Entities[other].Sinking != nil
				}
			}
		}
		deadly := level == Hard || level == SuperHard
		if b.deadly() != deadly || child || deadly && (bad == 0 || bad == 200) || !deadly && bad != 0 {
			t.Error(level, "deadly:", b.deadly(), "badly hurt", bad, "of 200, a child:", child)
		}
		t.Log(level, bad, "of 200")
	}
}

// sinkingNow puts two people and the player out on the street, one of them
// dying of the other's blow.
func sinkingNow(t *testing.T) (c *Coordinator, victim, killer string) {
	t.Helper()
	c = dyingTown(t, Hard)
	b := c.town
	who := someone(b, 2)
	victim, killer = who[0], who[1]
	at := b.Businesses[0].Outside
	for _, id := range []string{player, victim, killer} {
		withTraits(b, id, func(e *SpatialEntity) { e.Asleep, e.WakeAt, e.SleptNight = false, 0, 0 })
		moveTo(b, id, Placement{Cell: at})
	}
	tick := c.clock.Tick()
	for n := tick; b.Entities[victim].Sinking == nil; n-- {
		knockDown(b, victim, killer, n)
		if n < tick-200 {
			t.Fatal("never badly hurt")
		}
	}
	withTraits(b, victim, func(e *SpatialEntity) {
		e.Fighter, e.Sinking = nil, &Sinking{By: killer, From: tick, Until: tick + 3}
	})
	return c, victim, killer
}

func TestInTimeForTheHospital(t *testing.T) {
	t.Parallel()
	c, victim, _ := sinkingNow(t)
	b := c.town
	if lines := b.sinkingLines(victim, anySight{}); len(lines) != 1 || !strings.Contains(lines[0], "You're badly hurt") {
		t.Fatal(lines)
	}
	moveTo(b, victim, Placement{Cell: b.publicPlace("hospital").Entry})
	b.admit(victim, c.clock.Tick())
	for n := range int64(5) {
		b.sinkAway(c.clock.Tick() + n)
	}
	if e := b.Entities[victim]; e.Dead || e.Sinking != nil || e.WardUntil == 0 || len(b.Deaths) != 0 {
		t.Fatal(e.Dead, e.Sinking, e.WardUntil)
	}
}

// Nobody comes: they die in front of the player, it's remembered, word goes
// round, and the law holds whoever did it for days.
func TestTooLate(t *testing.T) {
	t.Parallel()
	c, victim, killer := sinkingNow(t)
	said, held := "", int64(0)
	for n := 0; n < 2*minutesPerDay && held == 0; n++ {
		for _, id := range c.town.sortedActors() { // Nobody to carry them.
			if !c.town.Entities[victim].Dead && c.town.Entities[id].HelpingToWard != "" {
				withTraits(c.town, id, func(e *SpatialEntity) { e.HelpingToWard = "" })
			}
		}
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", n), ActionWait, ActionArgs{}))
		if r.Status != "accepted" {
			t.Fatal(n, r)
		}
		said += r.Message + "\n"
		if until := c.town.Entities[killer].HeldUntil; until > 0 && c.town.Entities[victim].Dead {
			held = until - c.clock.Tick()
		}
	}
	b := c.town
	p, ok := b.deathOf(victim)
	if !ok || p.By != killer || !p.Found {
		t.Fatal(ok, p)
	}
	saw := slices.ContainsFunc(b.Notebooks[player], func(n NotebookEntry) bool { return n.Action == SightFall && n.Subject == victim })
	if !saw || !strings.Contains(said, "stops breathing") || !strings.Contains(said, "has died") {
		t.Error("seen:", saw)
	}
	if held < minutesPerDay || !b.Deaths[0].Answered {
		t.Error("held for", held, b.Deaths)
	}
	for _, line := range strings.Split(said, "\n") {
		if name := b.Entities[victim].Name; strings.Contains(line, name) {
			t.Log(line)
		}
	}
	if !restores(t, b, c) {
		t.Fatal(b.Validate())
	}
}

type anySight struct{}

func (anySight) hasTarget(string) bool { return true }
