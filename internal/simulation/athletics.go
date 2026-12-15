// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
)

func (g Contest) athleticsChoices() []string {
	switch {
	case g.Round == 0:
		return []string{"start fast", "save a finishing sprint", "leave game"}
	case g.Round <= 3:
		return []string{"take off early", "jump from the edge", "leave game"}
	default:
		return []string{"put from standing", "glide across the circle", "leave game"}
	}
}

func (g Contest) validAthletics() bool {
	if g.Round >= 7 || g.Turn != 0 {
		return false
	}
	completed := 0
	if g.Round >= 1 {
		completed++
	}
	if g.Round >= 4 {
		completed++
	}
	for i, n := range g.Best {
		if n < 0 || n > 1800 || g.Round <= 3 && n > 800 || (g.Round == 0 || g.Round == 1 || g.Round == 4) && n != 0 {
			return false
		}
		if g.Score[i] < 0 || g.Score[i] > completed {
			return false
		}
	}
	if g.Players[1] == "" && (g.Score != [2]int{} || g.Best[1] != 0) {
		return false
	}
	return g.Score[0]+g.Score[1] <= completed
}

// Times are in hundredths, distances in centimetres. A foul earns no mark.
func (b *Town) athleticsTurn(g *Contest, move string, salt uint64) string {
	var lines []string
	for i, id := range g.Players {
		if id == "" {
			continue
		}
		who := capitalized(b.sportName(id))
		r := seededSample(b.Seed, "athletics/attempt/"+id, salt)
		e := b.Entities[id]
		skill := b.SportSkills[g.Name][id]
		bold := move == "start fast" || move == "jump from the edge" || move == "glide across the circle"
		if id != b.playerID() {
			bold = int(r%100) < 25+5*e.Outgoing
		}
		if g.Round == 1 {
			pace := e.Strength
			if bold {
				pace = e.Coordination
			}
			g.Best[i] = max(1000, 1700-20*pace-14*e.Strength-12*skill+int(r/100%201))
			lines = append(lines, fmt.Sprintf("%s, %.2f seconds.", who, float64(g.Best[i])/100))
			continue
		}
		event, foul := "long jump", "over the board"
		distance := 180 + 13*e.Strength + 12*e.Coordination + 7*skill + int(r/100%61)
		bonus, limit := 45, 800
		if g.Round > 4 {
			event, foul = "shot put", "outside the circle"
			distance = 300 + 55*e.Strength + 10*e.Coordination + 16*skill + int(r/100%151)
			bonus, limit = 105, 1800
		}
		risk := 18 - e.Coordination - skill
		if bold {
			risk += 25
			distance += bonus
		}
		if int(r/100000%100) < max(2, risk) {
			lines = append(lines, fmt.Sprintf("%s, %s, a foul, %s.", who, event, foul))
		} else {
			distance = min(distance, limit)
			g.Best[i] = max(g.Best[i], distance)
			lines = append(lines, fmt.Sprintf("%s, %s, %.2f metres.", who, event, float64(distance)/100))
		}
	}
	if g.Round == 1 || g.Round == 4 || g.Round == 7 {
		if g.Players[1] != "" && g.Best[0] != g.Best[1] {
			winner := 0
			if g.Round == 1 && g.Best[1] < g.Best[0] || g.Round != 1 && g.Best[1] > g.Best[0] {
				winner = 1
			}
			g.Score[winner]++
			lines = append(lines, fmt.Sprintf("Point to %s.", b.sportName(g.Players[winner])))
		} else if g.Players[1] != "" {
			lines = append(lines, "No point this time.")
		} else if g.Round != 1 {
			event := "jump"
			if g.Round == 7 {
				event = "put"
			}
			if g.Best[0] == 0 {
				lines = append(lines, "No legal "+event+".")
			} else {
				lines = append(lines, fmt.Sprintf("Best %s, %.2f metres.", event, float64(g.Best[0])/100))
			}
		}
		g.Best = [2]int{}
	}
	if g.Round == 7 {
		g.Done = true
		if g.Players[1] != "" {
			lines = append(lines, fmt.Sprintf("Final score, %d to %d. ", g.Score[0], g.Score[1])+b.sportResult(*g))
		}
	}
	return strings.Join(lines, " ")
}
