// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// A turn is atomic. These hooks run between submissions, hands or plays.
func (b *Town) gameOf(id string) ActionKind {
	if b.Euchre != nil && b.Euchre.seatOf(id) >= 0 {
		return ActionCards
	}
	if b.Bridge != nil && b.Bridge.seatOf(id) >= 0 {
		return ActionBridge
	}
	if b.Poker != nil && b.Poker.seatOf(id) >= 0 {
		return ActionPoker
	}
	if b.inFootball(id) {
		return ActionFootball
	}
	if b.inCricket(id) {
		return ActionCricket
	}
	if name := b.playingSport(id); name != "" {
		return ActionKind(b.Contests[name].Name)
	}
	if b.inDominoes(id) {
		return ActionDominoes
	}
	if b.inBingo(id) {
		return ActionBingo
	}
	return ""
}
func (b *Town) groupAway(ids []string, tick int64) bool {
	return slices.ContainsFunc(ids, func(id string) bool { return id != "" && b.Entities[id].away(tick) })
}
func (b *Town) sportEdge(name, id string) int {
	return b.SportSkills[name][id] + b.BodyModifier(id, b.now)
}
func (b *Town) gamePaused(id string, tick int64) bool {
	switch b.gameOf(id) {
	case ActionCards:
		return b.groupAway(b.Euchre.Seats[:], tick)
	case ActionBridge:
		return b.groupAway(b.Bridge.Seats[:], tick)
	case ActionPoker:
		return b.groupAway(b.Poker.Seats[:], tick)
	case ActionFootball:
		return b.groupAway(teamOf(id, b.Football, b.OtherFootball).players(), tick)
	case ActionCricket:
		return b.groupAway(teamOf(id, b.Cricket, b.OtherCricket).players(), tick)
	default:
		if g, ok := b.Contests[b.playingSport(id)]; ok {
			return b.groupAway(g.Players[:], tick)
		}
	}
	return false
}

// The next play and the end move together. Nothing is played out during a break.
func (b *Town) holdGames(tick int64) {
	for _, g := range matches(b.Football, b.OtherFootball) {
		if g.Phase == "play" && b.groupAway(g.players(), tick) {
			next := g.clone()
			next.Next++
			next.Until++
			b.installFootball(next, tick)
		}
	}
	for _, g := range matches(b.Cricket, b.OtherCricket) {
		if g.Phase == "play" && b.groupAway(g.players(), tick) {
			next := g.clone()
			next.Next++
			next.Until++
			b.installCricket(next, tick)
		}
	}
}
func (b *Town) tableTurn(action ActionKind) bool {
	switch action {
	case ActionCards, ActionBridge, ActionPoker, ActionFootball, ActionCricket, ActionSport, ActionDominoes, ActionBingo:
		return true
	}
	return false
}
