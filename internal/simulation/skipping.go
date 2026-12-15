// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

func (g Contest) validSkipping() bool {
	if g.Round >= 6 || g.Turn != g.Round%2 {
		return false
	}
	for i, n := range g.Score {
		if n < 0 || n > 90 || g.Round <= i && n != 0 {
			return false
		}
	}
	return true
}

// The same race to a count for a child at the keyboard or in the street.
func (b *Town) skipTurn(g *Contest, id, who, move string, skill int, salt uint64) string {
	e := b.Entities[id]
	r := seededSample(b.Seed, "skipping/rope/"+id, salt)
	fast := move == "turn the rope fast" || move == "" && int(r%100) < 25+5*e.Outgoing
	count := 30 + e.Strength + e.Coordination + skill + int(r/100%11)
	risk := 45 - 2*e.Coordination - e.Perception - 2*skill
	if fast {
		count += 20
		risk += 30
	}
	count = min(count, 90)
	end := "before time runs out"
	if int(r/1100%100) < max(5, risk) {
		count = int(r / 110000 % uint64(count))
		end = "before the rope catches"
	}
	g.Score[g.Turn] = max(g.Score[g.Turn], count)
	jumps := "jumps"
	if count == 1 {
		jumps = "jump"
	}
	line := fmt.Sprintf("%s, %d %s %s.", who, count, jumps, end)
	if g.Round == 6 {
		g.Done = true
		line += fmt.Sprintf(" Best counts, %d to %d. ", g.Score[0], g.Score[1]) + b.sportResult(*g)
	}
	return line
}

func (b *Town) sportResult(g Contest) string {
	if g.Score[0] == g.Score[1] {
		return "A draw."
	}
	winner := g.Players[0]
	if g.Score[1] > g.Score[0] {
		winner = g.Players[1]
	}
	if winner == b.playerID() {
		return "You win."
	}
	return capitalized(b.theName(winner)) + " wins."
}
