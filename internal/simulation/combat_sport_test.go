// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"bytes"
	"slices"
	"testing"
)

func TestCombatSport(t *testing.T) {
	for _, size := range []int{2, 3, 4, 5} {
		pack := brawlPack(t)
		if size%2 != 0 {
			pack.Themes = append(pack.Themes, ThemeMagic)
		}
		b := townWith(t, 42, TownVillage, 0, -1, pack).town
		before, _ := b.Snapshot()
		g, err := b.StartCombatSport(size, 0)
		if err != nil {
			t.Fatal(err)
		}
		view, err := g.Squares()
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(g.Moves(), func(m SportMove) bool { return m.Action == ActionMove }) {
			t.Fatal("boxed in at start", size)
		}
		seen := map[string]bool{}
		for _, row := range view.Squares {
			for _, sq := range row {
				for _, thing := range sq.Things {
					if thing.Kind == string(Actor) {
						seen[thing.Ref] = true
					}
				}
			}
		}
		if !seen[player] || !seen[g.sides[1][0]] || len(seen) > 2*size {
			t.Fatal("practice view", seen)
		}
		for slot := range size {
			if g.opponent(1, slot) != g.sides[0][slot] {
				t.Fatal("all opponents should have distinct first choices at equal distance")
			}
		}
		_, teams, _ := g.Standing()
		if len(teams[0]) != size || len(teams[1]) != size {
			t.Fatal(teams)
		}
		if _, _, err = g.Play(SportMove{Action: ActionAttack, Target: player}); err == nil {
			t.Fatal("accepted invalid target")
		}
		for {
			moves := g.Moves()
			if len(moves) == 0 {
				t.Fatal("stuck")
			}
			_, done, err := g.Play(moves[0])
			if err != nil {
				t.Fatal(err)
			}
			if done {
				break
			}
		}
		if g.trial.Winner < 0 || g.trial.Turns() <= g.trial.Rounds {
			t.Fatal(size, g.trial)
		}
		after, _ := b.Snapshot()
		if !bytes.Equal(before, after) {
			t.Fatal("practice changed the town")
		}
	}
}
