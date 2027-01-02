// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// A fight, by the same rules for everyone: blows land or miss by the roll,
// wounds add up to bruised, hurt and down, and heal a step every two hours.
// The one hit thinks less of the attacker and reacts by nature; those who
// see it think less of them too.
func TestFight(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	if woundWord(0) != "" || woundWord(1) != "bruised" || woundWord(3) != "hurt" || woundWord(downAt) != "down" {
		t.Fatal("wound words")
	}
	c := townWith(t, 42, TownTown, 0, -1, nil)
	turn := 0
	submit := func(action ActionKind, args ActionArgs) Result {
		turn++
		return c.Submit(player, spatialProposal(c, fmt.Sprint("turn-", turn), action, args))
	}
	for range 2*60 + 20 {
		if r := submit(ActionWait, ActionArgs{}); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	// Stand beside a townsperson who isn't an officer.
	b := c.town
	victim := ""
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if e := b.Entities[id]; e.aware() && !slices.Contains(staffOf(b.station()), id) {
			victim = id
			break
		}
	}
	if victim == "" {
		t.Fatal("nobody on the street")
	}
	moveTo(b, player, Placement{Cell: b.Entities[victim].Placement.Cell})
	landed, struckBack := 0, false
	for range 40 {
		if c.town.Entities[victim].down() || c.town.Entities[player].down() {
			break
		}
		r := submit(ActionAttack, ActionArgs{Target: victim})
		if r.Status != "accepted" {
			moveTo(c.town, player, Placement{Cell: c.town.Entities[victim].Placement.Cell}) // They stepped away.
			continue
		}
		if strings.HasPrefix(r.Message, "You hit ") {
			landed++
		}
		struckBack = struckBack || strings.Contains(r.Message, " hits you!") || strings.Contains(r.Message, " swings at you and misses.")
	}
	b = c.town
	v := b.Entities[victim]
	if landed == 0 || v.Hurt == 0 || v.Hurt > mostHurt {
		t.Fatal("no blow landed", landed, v.Hurt)
	}
	if b.Entities[victim].Trust[player] >= 0 || len(b.Fights) == 0 {
		t.Fatal("the one hit still trusts the attacker", v.Trust[player], b.Fights)
	}
	t.Log("landed", landed, "victim", woundWord(v.Hurt), "player", woundWord(b.Entities[player].Hurt), "struck back", struckBack)
	if v.down() {
		if v.aware() {
			t.Fatal("down but aware")
		}
		if r := submit(ActionAttack, ActionArgs{Target: victim}); r.Status == "accepted" || !strings.Contains(r.Message, "down already") {
			t.Fatal("struck someone down", r.Status, r.Message)
		}
	}
	if !restores(t, c.town, c) {
		t.Fatal("doesn't restore")
	}
	// Down: the player can only lie there until a wound heals.
	p := c.town.Entities[player]
	p.Hurt, p.HurtTick = downAt, c.clock.Tick()
	c.town.Entities[player] = p
	if r := submit(ActionMove, ActionArgs{Direction: "north"}); r.Status == "accepted" || !strings.Contains(r.Message, "can't get up") {
		t.Fatal("moved while down", r.Status, r.Message)
	}
	hurtBefore := c.town.Entities[victim].Hurt
	for range c.town.numberOf(player, healEvery) {
		if r := submit(ActionWait, ActionArgs{}); r.Status != "accepted" {
			t.Fatal("can't wait while down", r)
		}
	}
	if got := c.town.Entities[player].Hurt; got != downAt-1 || c.town.Entities[player].down() {
		t.Fatal("didn't heal a step", got)
	}
	if got := c.town.Entities[victim].Hurt; got >= hurtBefore {
		t.Fatal("the victim didn't heal", hurtBefore, got)
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestFightEndsBeforeTheMemoryFades(t *testing.T) {
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	other := b.TownsfolkID(1)
	b.Fights = []Fight{{Attacker: other, Victim: player, Tick: 10}}
	for _, tick := range []int64{9, 10, 13, 14} {
		b.now = tick
		s := Scene{Observation: Observation{ObserverID: player}, tick: tick}
		want := tick == 10 || tick == 13
		if s.InAFight(b) != want || s.Fighting(b, other) != want || b.underAttack(player) != want || s.Fighting(b, b.TownsfolkID(2)) {
			t.Fatal("wrong fight at", tick)
		}
	}
}

func TestCombatFatigue(t *testing.T) {
	for _, pack := range []*TownContent{nil, brawlPack(t)} {
		b := townWith(t, 42, TownLarge, 0, -1, pack).town
		other := b.TownsfolkID(1)
		moveTo(b, player, b.Entities[other].Placement)
		for _, ids := range [][2]string{{player, other}, {other, player}} {
			id, target := ids[0], ids[1]
			view := Observation{ObserverID: id, Targets: []ObservedTarget{{Ref: target}}}
			rested := b.Entities[id]
			rested.Groggy, rested.Exhausted, rested.Asleep, rested.Seated = false, false, false, false
			rested.Fatigue, rested.ActiveMinutes = 0, 0
			tired := rested
			minutes := b.activity(ActionWork).Exertion * fatigueLimit
			for range minutes {
				b.exert(&tired, ActionWork)
			}
			if tired.Fatigue != fatigueLimit {
				t.Fatal("work did not tire", id, minutes)
			}
			harm := func(actor SpatialEntity) int64 {
				effect, failure := b.attack(view, actor, target, false)
				if failure != nil {
					t.Fatal(failure.message)
				}
				return effect.payload.Delta
			}
			// Compare exactly the same rolls on both sides of a rest.
			changed := false
			for b.now = 1; b.now <= 100; b.now++ {
				fresh, weary := harm(rested), harm(tired)
				if weary > fresh {
					t.Fatal("tiredness improved a blow", id)
				}
				changed = changed || fresh > weary
			}
			if !changed {
				t.Fatal("rest made no difference", id, b.brawls())
			}
		}
	}
}

func TestWholesomeSurpriseFights(t *testing.T) {
	b := villageAt(t, Hard, 42).town
	player, other := b.playerID(), b.TownsfolkID(1)
	moveTo(b, other, Placement{Cell: b.Entities[player].Placement.Cell})
	for _, pair := range [][2]string{{player, other}, {other, player}} {
		view := Observation{ObserverID: pair[0], Targets: []ObservedTarget{{Ref: pair[1]}}}
		actor := b.Entities[pair[0]]
		b.NoFights = true
		if _, failure := b.attack(view, actor, pair[1], false); failure == nil {
			t.Fatal("allowed attack", pair)
		}
		b.NoFights = false
		if _, failure := b.attack(view, actor, pair[1], false); failure != nil {
			t.Fatal("ordinary attack", pair, failure)
		}
	}
}
