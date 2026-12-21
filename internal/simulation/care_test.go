// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestTownWard(t *testing.T) {
	for _, seed := range []int64{11, 42, 77} {
		c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		z := b.publicPlace("hospital")
		if z == nil || z.Worker == "" || len(z.Helpers) == 0 {
			t.Fatal(seed, "missing ward staff")
		}
		if !restores(t, b, c) {
			t.Fatal(seed, "hospital did not restore")
		}
		for _, p := range []string{b.playerID(), b.TownsfolkID(1)} {
			e := b.Entities[p]
			e.Hurt = 1
			e.HurtTick = b.now
			e.Placement.Cell = z.Entry
			e.Asleep = false
			b.Entities[p] = e
			r, fail := b.careAction(p, "be seen")
			if fail != nil {
				t.Fatal(seed, p, fail)
			}
			b.Entities[p] = b.finishCare(Event{Tick: b.now, ActorID: p, Kind: r.kind, Payload: r.payload})
			end := b.Entities[p].WardUntil
			if end <= b.now {
				t.Fatal("no time on ward")
			}
			b.wardRound(end - 1)
			if b.Entities[p].Hurt == 0 {
				t.Fatal("early discharge")
			}
			b.wardRound(end)
			if x := b.Entities[p]; x.Hurt != 0 || x.WardUntil != 0 || x.Money != e.Money {
				t.Fatal("care must be free and help")
			}
		}
	}
}
