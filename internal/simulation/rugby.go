// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// In a one-on-one game each touch stops a run. Restart from that mark
// until a try or the sixth touch. The next attacker starts afresh.
type RugbySet struct {
	Completed, Touches, Metres int
}

func (g Contest) rugbyChoices() []string {
	if g.Rugby.Completed%2 == 0 {
		return []string{"run straight", "step outside", "leave game"}
	}
	return []string{"guard the middle", "cover the wing", "leave game"}
}

func (g Contest) validRugby() bool {
	s := g.Rugby
	if g.Turn != 0 || s.Completed < 0 || s.Completed >= 4 || s.Touches < 0 || s.Touches >= 6 ||
		s.Metres < 0 || s.Metres >= 30 || s.Metres > s.Touches*12 {
		return false
	}
	for i, tries := range g.Score {
		if tries < 0 || tries > (s.Completed+1-i)/2 {
			return false
		}
	}
	// A try takes at least three runs. A failed attack always takes six.
	longest := 6*s.Completed + s.Touches
	return g.Round >= longest-3*(g.Score[0]+g.Score[1]) && g.Round <= longest
}

func (b *Town) rugbyTurn(g *Contest, move string, salt uint64) string {
	s := &g.Rugby
	side := s.Completed % 2
	runner, guard := g.Players[side], g.Players[1-side]
	wide := func(id string) bool {
		if id == b.playerID() {
			return move == "step outside" || move == "cover the wing"
		}
		return int(seededSample(b.Seed, "rugby/lane/"+id, salt)%100) < 25+5*b.Entities[id].Outgoing
	}
	carry := b.Entities[runner].Strength
	if wide(runner) {
		carry = b.Entities[runner].Coordination
	}
	defence := b.Entities[guard].Perception
	edge := carry + b.SportSkills[g.Name][runner] - defence - b.SportSkills[g.Name][guard]
	gain := 5 + int(seededSample(b.Seed, "rugby/run/"+runner, salt)%7) + edge/3
	if wide(runner) == wide(guard) {
		gain -= 6
	}
	s.Metres += max(0, min(12, gain))
	s.Touches++
	who := capitalized(b.sportName(runner))
	line := ""
	if s.Metres >= 30 {
		g.Score[side]++
		line = who + " grounds the ball for a try."
		if runner == b.playerID() {
			line = "You ground the ball for a try."
		}
	} else if s.Touches == 6 {
		line = "Sixth touch, no try for " + b.sportName(runner) + "."
	} else {
		left := 30 - s.Metres
		unit := "metres"
		if left == 1 {
			unit = "metre"
		}
		return fmt.Sprintf("%s, touch %d, %d %s to the line.", who, s.Touches, left, unit)
	}
	*s = RugbySet{Completed: s.Completed + 1}
	if s.Completed == 4 {
		g.Done = true
		return line + fmt.Sprintf(" Final score, %d to %d. ", g.Score[0], g.Score[1]) + b.sportResult(*g)
	}
	return line + " Next attack for " + b.sportName(guard) + "."
}
