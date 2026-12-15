// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Each child tries the next square on their own card. A foul leaves it
// unmarked for their next turn. A bounce helps on the distant squares.
func (g Contest) validHops() bool {
	if g.Goal < 8 || g.Goal > 10 || g.Turn != g.Round%2 {
		return false
	}
	for i, n := range g.Score {
		if n < 0 || n >= g.Goal || n > (g.Round+1-i)/2 {
			return false
		}
	}
	return true
}
func (b *Town) hopTurn(g *Contest, id, who, move string, skill int, salt uint64) string {
	e := b.Entities[id]
	square := g.Score[g.Turn] + 1
	bounce := move == "toss with a bounce" || move == "" && int(seededSample(b.Seed, "hopscotch/aim/"+id, salt)%100) < square*8+e.Outgoing
	accuracy := 55 + 3*e.Perception + e.Coordination + skill
	if bounce == (square > 5) {
		accuracy += 10
	}
	r := seededSample(b.Seed, "hopscotch/throw/"+id, salt)
	if int(r%100) >= min(96, accuracy) {
		return fmt.Sprintf("%s, the marker misses square %d.", who, square)
	}
	if int(r/100%100) >= min(96, 65+3*e.Coordination+skill) {
		return fmt.Sprintf("%s, a foot on the line on the way back from square %d.", who, square)
	}
	g.Score[g.Turn]++
	g.Done = square == g.Goal
	end := "marker safely home"
	if g.Done {
		end = "home to win"
	}
	return fmt.Sprintf("%s, over square %d and back, %s.", who, square, end)
}
