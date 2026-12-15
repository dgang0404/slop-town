// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

func (g Contest) validMarbles() bool {
	// Each shot either passes play or scores and earns another shot.
	a, b := g.Score[0], g.Score[1]
	if a < 0 || b < 0 || a >= 7 || b >= 7 || a+b > g.Round {
		return false
	}
	for keptA := 0; keptA <= a; keptA++ {
		for keptB := 0; keptB <= b; keptB++ {
			passes := g.Round - keptA - keptB
			if passes%2 == g.Turn && a-keptA <= passes/2+g.Turn && b-keptB <= passes/2 && (passes > 0 || b == 0) {
				return true
			}
		}
	}
	return false
}

func (b *Town) marbleShot(g *Contest, id, who, move string, skill int, salt uint64) string {
	e := b.Entities[id]
	r := seededSample(b.Seed, "marbles/shot/"+id, salt)
	hard := move == "shoot hard" || move == "" && int(r%100) < 20+6*e.Outgoing
	hit := 23 + 2*e.Coordination + 2*e.Perception + skill
	stay := 45 + 3*e.Coordination + skill
	if hard {
		hit += 15 + e.Strength
		stay -= 40
	}
	if int(r/100%100) >= min(95, hit) {
		g.Turn = 1 - g.Turn
		return who + ", a miss."
	}
	g.Score[g.Turn]++
	line := fmt.Sprintf("%s, one out of the ring, %d so far.", who, g.Score[g.Turn])
	if g.Score[g.Turn] == 7 {
		g.Done = true
		return line + " " + b.sportResult(*g)
	}
	if int(r/10000%100) < stay {
		return line + " The shooter stays in for another shot."
	}
	g.Turn = 1 - g.Turn
	return line + " The shooter rolls out."
}
