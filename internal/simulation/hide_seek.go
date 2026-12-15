// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// One count, search and race home. Both children are at base between turns.
// Resolve their choices together so the seeker never learns the hiding spot.
func (b *Town) seekTurn(g *Contest, move string, salt uint64) string {
	seeker := g.Round % 2
	seek, hide := g.Players[seeker], g.Players[1-seeker]
	far := func(id string) bool {
		if id == b.playerID() {
			return move == "hide farther away" || move == "search farther away"
		}
		return int(seededSample(b.Seed, "seek/place/"+id, salt)%100) < 25+5*b.Entities[id].Outgoing
	}
	s, h := b.Entities[seek], b.Entities[hide]
	chance := 27 + 2*(s.Perception+s.Intellect+b.SportSkills[g.Name][seek]-h.Coordination-h.Intellect-b.SportSkills[g.Name][hide])
	if far(seek) == far(hide) {
		chance += 46
	}
	winner := 1 - seeker
	line := capitalized(b.sportName(hide)) + " reaches base unseen."
	if hide == b.playerID() {
		line = "You reach base unseen."
	}
	if int(seededSample(b.Seed, "seek/sight/"+seek, salt)%100) < max(5, min(95, chance)) {
		winner = seeker
		verb := " spots "
		if seek == b.playerID() {
			verb = " spot "
		}
		line = capitalized(b.sportName(seek)) + verb + b.sportName(hide) + " short of base."
	}
	g.Score[winner]++
	if g.Round == 6 {
		g.Done = true
		line += fmt.Sprintf(" Final score, %d to %d. ", g.Score[0], g.Score[1]) + b.sportResult(*g)
	}
	return line
}
