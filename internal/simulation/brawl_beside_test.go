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
	bond := func(id string, fond int) {
		for _, p := range [][2]string{{player, id}, {id, player}} {
			withTraits(b, p[0], func(e *SpatialEntity) {
				e.Affection = map[string]int{p[1]: fond}
				e.Trust, e.Bonds = nil, nil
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
	for fond, want := range map[int]int{2: 0, 3: 1, 5: 1, 6: 2, 8: 2, 9: 3, 10: 3} {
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
	bond(one, 9)
	if couple(true); adds() != 3 {
		t.Fatal("a couple", adds())
	}
	if b.changeBond(player, one, func(r *Bond) { r.AtOdds = true }); adds() != 2 {
		t.Fatal("a couple at odds", adds())
	}
	bond(one, 9)
	couple(false)
	// Every friend adds up, to a side of five.
	fonds := map[string]int{}
	for _, id := range friends {
		if id != one {
			b.Fights = append(b.Fights, Fight{Attacker: id, Victim: foe, At: at, Tick: b.now})
		}
		bond(id, 9)
		fonds[id] = 9
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Affection = fonds })
	if adds() != 12 {
		t.Fatal("five friends", adds())
	}

	// It comes off the blow, is used up, and is told.
	e := b.Entities[player]
	blow := Blow{How: blowClean}
	if through := b.shielded(&blow, 14, player, b.fighter(player, e)); through != 2 || blow.Beside != 12 {
		t.Fatal("through", through, "beside", blow.Beside)
	}
	if told := b.blowTold(blow, foe, "you", 2, b.fighter(player, e)); !strings.Contains(told, "beside you") {
		t.Fatal(told)
	}
	if !strings.Contains(b.StandingInFight(player), "12 more") {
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
