// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
)

// Straight-out 301. Aiming for the larger bed trades maximum score for accuracy.
// At the finish a player aims at the exact single (or treble) needed.
func (b *Town) dartVisit(g *Contest, id, who, move string, skill int, salt uint64) string {
	e := b.Entities[id]
	risk := 55
	if b.careful(id) {
		risk = 25
	} else if b.easygoing(id) {
		risk = 75
	}
	treble := move == "aim for the treble" || move == "" && int(seededSample(b.Seed, "darts/aim/"+id, salt)%100) < risk
	left := g.Score[g.Turn]
	var throws []string
	for i := range 3 {
		target := min(20, left)
		chance := 40 + 2*(e.Coordination+e.Perception) + 2*skill
		bed := "single"
		if treble && left > 20 {
			target = 3 * min(20, left/3)
			chance -= 27
			bed = "treble"
		}
		r := int(seededSample(b.Seed, "darts/"+id, salt+uint64(i)) % 100)
		hit := target
		if r >= min(88, chance) {
			hit = 0
			bed = "miss"
			if r < 90 {
				hit = 1 + r%20
				bed = "single"
			}
		}
		result := "a miss"
		if hit > 0 {
			result = fmt.Sprintf("%s %d", bed, hit)
			if bed == "treble" {
				result = fmt.Sprintf("treble %d", hit/3)
			}
		}
		left -= hit
		end := ""
		if left < 0 {
			end = fmt.Sprintf(", bust, back to %d", g.Score[g.Turn])
		} else if left == 0 {
			g.Done = true
			end = ", exactly zero to win"
		} else if i == 2 {
			end = fmt.Sprintf(", %d left", left)
		}
		verb := " throws "
		if id == b.playerID() {
			verb = " throw "
		}
		throws = append(throws, who+verb+result+end+".")
		if left <= 0 {
			break
		}
	}
	if left >= 0 {
		g.Score[g.Turn] = left
	}
	return strings.Join(throws, "\n")
}
