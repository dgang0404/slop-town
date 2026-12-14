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
	for range healEvery {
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

// Someone who sees a blow land remembers it, thinks less of whoever struck,
// and tells it on as “X hit Y”.
func TestFightSeen(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownTown, 0, -1, nil)
	b := c.town
	var ids []string // Three townsfolk who aren't officers: an officer answers a fight as a shout.
	for n := 1; len(ids) < 3; n++ {
		if id := b.TownsfolkID(n); !slices.Contains(staffOf(b.station()), id) {
			ids = append(ids, id)
		}
	}
	attacker, victim, witness := ids[0], ids[1], ids[2]
	b.warmTo(witness, attacker)
	liked := b.Entities[witness].Affection[attacker]
	at := b.Entities[attacker].Placement.Cell
	moveTo(b, victim, Placement{Cell: at})
	moveTo(b, witness, Placement{Cell: at})
	event := Event{Scope: c.scope, Sequence: 999, Tick: 600, ActorID: attacker, Kind: "actor_attacked",
		Payload: EventPayload{Target: victim, Delta: 2, Destination: at}}
	b.struck(event)
	b.witnessFight(event)
	if b.Entities[victim].Hurt != 2 || b.Entities[victim].Trust[attacker] >= 0 {
		t.Fatal("victim", b.Entities[victim].Hurt, b.Entities[victim].Trust[attacker])
	}
	seen := b.Notebooks[witness]
	if len(seen) == 0 || seen[len(seen)-1].Action != SightAttack || b.Entities[witness].Affection[attacker] >= liked {
		t.Fatal("the witness didn't see it", seen, b.Entities[witness].Affection[attacker], liked)
	}
	if !slices.ContainsFunc(b.Reactions, func(r Reaction) bool { return r.Who == victim }) {
		t.Fatal("the one hit didn't react", b.Reactions)
	}
	if got := b.attackPhrase(seen[len(seen)-1], witness, ""); got != b.Entities[attacker].Name+" hit "+b.Entities[victim].Name {
		t.Fatal(got)
	}
}
