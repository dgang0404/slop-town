// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// A calm town has the fewest bad days and a wild one the most, near the
// owner's numbers; the calm-tempered hardly ever have one, and a town without
// the pack has none.
func TestBadDays(t *testing.T) {
	t.Parallel()
	pack := brawlPack(t)
	b := townWith(t, 42, TownLarge, 0, -1, pack).town
	share := func(how string) float64 {
		b.Rowdiness = how
		bad, of := 0, 0
		for day := range int64(60) {
			b.now = tickAt(day+1, 12*60)
			for n := 1; n <= b.townsfolkCount(); n++ {
				if id := b.TownsfolkID(n); !b.isChild(id) {
					of++
					if b.badDay(id) {
						bad++
					}
				}
			}
		}
		return 100 * float64(bad) / float64(of)
	}
	calm, rowdy, wild := share(RowdyCalm), share(RowdyRowdy), share(RowdyWild)
	t.Logf("bad days in a hundred: calm %.1f, rowdy %.1f, wild %.1f", calm, rowdy, wild)
	if share("") != rowdy || calm < 1 || calm > 3 || rowdy < 5 || rowdy > 12 || wild < 14 || wild > 28 {
		t.Fatal("not the owner's dial")
	}
	b.Content = nil
	if share(RowdyWild) != 0 {
		t.Fatal("bad days without the pack")
	}
	if _, err := (TownSetup{Rowdiness: "feral"}).NewCoordinator(Scope{"town", "main"}, 1); err == nil {
		t.Fatal("a feral town")
	}
}

// Someone on a bad day, left beside a person they don't know, throws a punch
// before long, once; the same two on an ordinary day never do.
func TestABadDayComesToBlows(t *testing.T) {
	t.Parallel()
	c, submit, first := brawlTown(t)
	b := c.town
	b.Rowdiness = RowdyWild
	second := ""
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); id != first && !b.isFamily(first, id) && !b.isOfficer(id) && !b.isChild(id) {
			second = id
			break
		}
	}
	punches := func(bad bool) (n int) {
		for day := int64(2); day < 400 && n == 0; day++ { // The first such day for them.
			b.now = tickAt(day, 12*60)
			if b.badDay(first) != bad {
				continue
			}
			for range 300 {
				b.now++
				b.Fights = nil
				e := b.Entities[first]
				street := b.homeOf(first).Outside
				for id, at := range map[string]CellPosition{first: street, second: street} {
					o := b.Entities[id]
					o.Placement, o.Asleep, o.Hurt, o.Fighter, o.Affection = Placement{Cell: at}, false, 0, nil, nil
					b.Entities[id] = o
				}
				e = b.Entities[first]
				if effect, ok := b.roughTurn(first, e, func(p Proposal) spatialEffect {
					p.Scope = Scope{"town", "main"}
					effect, _ := b.resolveSpatial(first, p)
					return effect
				}); ok {
					n++
					b.Entities[first] = effect.entity
				}
			}
			return n
		}
		return -1
	}
	if n := punches(true); n != 1 {
		t.Fatal("punches on a bad day", n)
	}
	if n := punches(false); n != 0 {
		t.Fatal("punches on an ordinary day", n)
	}
	_ = submit
}

func TestRobbing(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, submit, victim := brawlTown(t)
	args := ActionArgs{Target: victim}
	if r := submit(ActionRob, args); r.Status == "accepted" || !strings.Contains(r.Message, "on their feet") {
		t.Fatal("robbed someone standing", r.Message)
	}
	v := c.town.Entities[victim]
	v.Hurt, v.HurtTick, v.Money = downAt, c.clock.Tick(), 1000
	c.town.Entities[victim] = v
	moveTo(c.town, player, Placement{Cell: v.Placement.Cell})
	had := c.town.Entities[player].Money
	r := submit(ActionRob, args)
	took := c.town.Entities[player].Money - had
	if r.Status != "accepted" || took <= 0 || c.town.Entities[victim].Money != 1000-took {
		t.Fatal(r.Message, took, c.town.Entities[victim].Money)
	}
	if r := submit(ActionRob, args); r.Status == "accepted" {
		t.Fatal("robbed twice")
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Townsfolk rob by the same rule: the cold ones go through the pockets of
// whoever they were fighting once they're down, some days, and the warm never.
func TestTownsfolkRob(t *testing.T) {
	t.Parallel()
	c, _, robber := brawlTown(t)
	b := c.town
	victim := ""
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); id != robber && !b.isFamily(robber, id) && !b.isOfficer(id) && !b.isChild(id) {
			victim = id
			break
		}
	}
	days := func(warm, careful, nerves int) (robbed int) {
		for day := range int64(60) {
			b.now = tickAt(day+2, 12*60)
			street := b.homeOf(robber).Outside
			for _, id := range []string{robber, victim} {
				o := b.Entities[id]
				o.Placement, o.Asleep, o.Hurt, o.Fighter, o.Affection, o.Money = Placement{Cell: street}, false, 0, nil, nil, 1000
				if id == victim {
					o.Hurt = downAt
				} else {
					o.Warm, o.Careful, o.Nerves = warm, careful, nerves
				}
				b.Entities[id] = o
			}
			b.Reactions = []Reaction{{Who: robber, Attacker: victim, Victim: robber, How: stepIn, Since: b.now}}
			effect, _ := b.reactTurn(robber, b.Entities[robber], b.now, func(p Proposal) spatialEffect {
				p.Scope = Scope{"town", "main"}
				effect, _ := b.resolveSpatial(robber, p)
				return effect
			})
			if effect.kind == "actor_robbed" && effect.payload.Target == victim && effect.payload.Value > 0 {
				robbed++
			}
		}
		return robbed
	}
	cold, kind := days(1, 1, 9), days(9, 9, 2)
	t.Log("days in 60: cold", cold, "warm", kind)
	if cold == 0 || cold == 60 || kind != 0 {
		t.Fatal("robbed on", cold, "days when cold and", kind, "when warm")
	}
}
