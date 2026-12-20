// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

func streetGame(name string) bool {
	return name == "skipping" || name == "marbles" || name == "hide-and-seek" || name == "hopscotch" || name == "tag"
}
func (b *Town) playtime(t int64) bool { m := b.ClockMinute(t); return m >= 8*60 && m < 19*60 }
func (b *Town) seesGame(id string, g Contest) bool {
	view, err := b.sightOf(Scope{b.WorldID, "watch"}, id)
	return err == nil && b.Entities[id].aware() && view.hasTarget(g.Players[0]) && view.hasTarget(g.Players[1])
}
func (b *Town) canWatchSport(id, name string) bool {
	if streetGame(name) || fieldSport(name) {
		for _, g := range b.Contests {
			if g.Name == name && b.seesGame(id, g) {
				return true
			}
		}
	}
	return false
}
func (b *Town) sportName(id string) string {
	if id == b.playerID() {
		return "you"
	}
	return b.theName(id)
}
func (b *Town) tagTurn(g *Contest, move string, salt uint64) string {
	it := g.Score[0]
	chase, dodge := g.Players[it], g.Players[1-it]
	tactic := func(id string) bool {
		if id == b.playerID() {
			return move == "cut across" || move == "change direction"
		}
		return b.chance("tag/tactic/"+id, salt, uint64(100), int64(25+5*b.Entities[id].Outgoing))
	}
	edge := func(id string, turn bool) int {
		e := b.Entities[id]
		stat := e.Strength
		if turn {
			stat = e.Coordination
		}
		return stat + e.Perception + b.sportEdge("tag", id)
	}
	cut, swerve := tactic(chase), tactic(dodge)
	chance := 40 + 2*(edge(chase, cut)-edge(dodge, swerve))
	if cut == swerve {
		chance += 15
	}
	verb := "stays"
	if dodge == b.playerID() {
		verb = "stay"
	}
	line := fmt.Sprintf("%s %s out of reach of %s.", capitalized(b.sportName(dodge)), verb, b.sportName(chase))
	if b.chance("tag/touch/"+chase, salt, uint64(100), int64(max(8, min(92, chance)))) {
		g.Score[0] = 1 - it
		verb := " tags "
		if chase == b.playerID() {
			verb = " tag "
		}
		line = capitalized(b.sportName(chase)) + verb + b.sportName(dodge) + "."
	}
	if g.Round == g.Score[1] {
		g.Done = true
		winner := g.Players[1-g.Score[0]]
		line += " The whistle blows. "
		if winner == b.playerID() {
			line += "You win."
		} else {
			line += capitalized(b.theName(winner)) + " wins."
		}
	}
	return line
}
