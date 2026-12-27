// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// People close to someone, in the same fight, take harm out of it: by the
// bond, every one adding up, and never as a wound when they're gone.
func TestStrongerBesideFriends(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, _, foe := brawlTown(t)
	b := c.town
	b.now = c.clock.Tick() + 1
	var friends []string
	for n := 1; n <= b.townsfolkCount() && len(friends) < 5; n++ {
		if id := b.TownsfolkID(n); id != foe && !b.isChild(id) {
			friends = append(friends, id)
		}
	}
	at := b.Entities[player].Placement.Cell
	b.Fights = []Fight{{Attacker: foe, Victim: player, At: at, Tick: b.now}}
	// What each fondness has gone with: trust, days together, deep talks and help.
	bond := func(id string, fond int) {
		for _, p := range [][2]string{{player, id}, {id, player}} {
			withTraits(b, p[0], func(e *SpatialEntity) {
				e.Affection = map[string]int{p[1]: fond}
				e.Trust = map[string]int{p[1]: fond}
				e.SeenDays = map[string]int{p[1]: 4}
				e.Bonds = map[string]Bond{p[1]: {Deep: max(0, fond-5), DeepSince: townDay(b.now) - 20, Support: 1}}
			})
		}
		withTraits(b, id, func(e *SpatialEntity) {
			e.Placement, e.Asleep, e.Hurt, e.Partner = Placement{Cell: at}, false, 0, ""
		})
	}
	one := friends[0]
	adds := func() int { _, n := b.beside(player); return n }
	bond(one, 9)
	if adds() != 0 {
		t.Fatal("a friend who isn't in the fight counted", adds())
	}
	b.Fights = append(b.Fights, Fight{Attacker: one, Victim: foe, At: at, Tick: b.now})
	for fond, want := range map[int]int{2: 0, 3: 1, 4: 1, 5: 2, 6: 3, 7: 3, 8: 4, 9: 4, 10: 5} {
		if bond(one, fond); adds() != want {
			t.Fatal("fondness", fond, "adds", adds(), "not", want)
		}
	}
	couple := func(is bool) {
		for _, p := range [][2]string{{player, one}, {one, player}} {
			withTraits(b, p[0], func(e *SpatialEntity) { e.Partner = map[bool]string{true: p[1]}[is] })
		}
	}
	bond(one, 4)
	if couple(true); adds() != 2 {
		t.Fatal("a new couple", adds())
	}
	bond(one, 10)
	if couple(true); adds() != 5 {
		t.Fatal("a couple", adds())
	}
	if b.changeBond(player, one, func(r *Bond) { r.AtOdds = true }); adds() != 2 {
		t.Fatal("a couple at odds", adds())
	}
	bond(one, 9)
	couple(false)
	// Every friend adds up, to a side of five.
	fonds, seen, bonds := map[string]int{}, map[string]int{}, map[string]Bond{}
	for _, id := range friends {
		if id != one {
			b.Fights = append(b.Fights, Fight{Attacker: id, Victim: foe, At: at, Tick: b.now})
		}
		bond(id, 10)
		fonds[id], seen[id], bonds[id] = 10, 4, b.Entities[player].Bonds[id]
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Affection, e.Trust, e.SeenDays, e.Bonds = fonds, fonds, seen, bonds })
	if adds() != 20 {
		t.Fatal("five friends", adds())
	}

	// It comes off the blow, is used up, and is told.
	e := b.Entities[player]
	blow := Blow{How: blowClean}
	if through := b.shielded(&blow, 22, player, b.fighter(player, e)); through != 2 || blow.Beside != 20 {
		t.Fatal("through", through, "beside", blow.Beside)
	}
	if told := b.blowTold(blow, foe, "you", 2, b.fighter(player, e)); !strings.Contains(told, "beside you") {
		t.Fatal(told)
	}
	if !strings.Contains(b.StandingInFight(player), "20 more") {
		t.Fatal(b.StandingInFight(player))
	}
	b.takeBlow(player, &e, 2, blow, b.now)
	if e.Fighter.Health != b.mostHealth()-2 || b.besideLeft(player, *e.Fighter) != 0 {
		t.Fatal(e.Fighter.Health, b.besideLeft(player, *e.Fighter))
	}
	// Their going is no wound, and it's whole again in a while.
	b.Fights, b.Entities[player] = nil, e
	b.now += 30
	if f := b.fighter(player, e); f.Health != b.mostHealth()-2 || f.Leant != 0 {
		t.Fatal("after the fight", f)
	}
}
