// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
)

const skittleHands = 6

func (g Contest) validSkittles() bool {
	hands := [2]int{(g.Round + 1) / 2, g.Round / 2}
	if g.Players[1] == "" {
		hands = [2]int{g.Round, 0}
	} else if g.Turn != g.Round%2 {
		return false
	}
	for side, n := range hands {
		if n > skittleHands || g.Score[side] < 0 || g.Score[side] > 27*n {
			return false
		}
	}
	return hands[g.Turn] < skittleHands
}

// Fallen pins stay down for this hand, unless the whole frame falls.
func (b *Town) skittleHand(g *Contest, id, who, move string, skill int, salt uint64) string {
	e := b.Entities[id]
	hard := move == "roll hard" || move == "" && int(seededSample(b.Seed, "skittles/pace/"+id, salt)%100) < 30+4*e.Outgoing
	accuracy := 55 + 3*e.Coordination + skill
	if hard {
		accuracy -= 20
	}
	standing := 9
	var lines []string
	for ball := range 3 {
		r := seededSample(b.Seed, "skittles/"+id, salt+uint64(ball))
		pins := 0
		if int(r%100) < min(95, accuracy) {
			power := 4 + e.Strength/3 + skill/4
			if hard {
				power += 3
			}
			pins = min(standing, 1+int((r/100)%uint64(power)))
		}
		standing -= pins
		g.Score[g.Turn] += pins
		result := fmt.Sprintf("%d down", pins)
		if pins == 0 {
			result = "a miss"
		}
		if standing == 0 {
			standing = 9
			if ball < 2 {
				result += ", all nine back up"
			}
		}
		lines = append(lines, fmt.Sprintf("%s, ball %d, %s.", who, ball+1, result))
	}
	hands := g.Round
	if g.Players[1] != "" {
		hands = (hands + 1) / 2
	}
	g.Done = hands == skittleHands && (g.Players[1] == "" || g.Turn == 1)
	lines = append(lines, fmt.Sprintf("%s after hand %d, %d pins.", who, hands, g.Score[g.Turn]))
	if g.Done && g.Players[1] != "" {
		result := "The game ends level."
		if g.Score[0] != g.Score[1] {
			winner := 0
			if g.Score[1] > g.Score[0] {
				winner = 1
			}
			result = capitalized(b.theName(g.Players[winner])) + " wins."
			if g.Players[winner] == b.playerID() {
				result = "You win."
			}
		}
		lines = append(lines, result)
	}
	return strings.Join(lines, "\n")
}
