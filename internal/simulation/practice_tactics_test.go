// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Guard or watch so every attack, flank and magic use comes from townsfolk.
func TestPracticeTactics(t *testing.T) {
	for _, seed := range []int64{42, 1, 2, 3, 4, 5, 6, 7, 8, 9} {
		pack := brawlPack(t)
		pack.Themes = append(pack.Themes, ThemeMagic)
		town := townWith(t, seed, TownVillage, 0, -1, pack).town
		g, err := town.StartCombatSport(5, 0)
		if err != nil {
			t.Fatal(err)
		}
		cover := 0
		for _, e := range g.town.Entities {
			if e.ProvidesCover && e.Placement.Cell.FloorID == g.town.Entities[g.town.playerID()].Placement.Cell.FloorID {
				cover++
			}
		}
		for {
			move := SportMove{Action: ActionWait}
			for _, m := range g.Moves() {
				if m.Action == ActionDefend {
					move = m
					break
				}
			}
			_, done, err := g.Play(move)
			if err != nil {
				t.Fatal(err)
			}
			if done {
				break
			}
		}
		r := g.trial
		t.Logf("seed %d, cover %d, rounds %d, winner %d, refused %d, moves %v, powers %v", seed, cover, r.Rounds, r.Winner, r.Refused, r.Moves, r.Powers)
		if r.Winner < 0 {
			t.Errorf("seed %d ran out of rounds", seed)
		}
	}
}
