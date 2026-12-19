// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// "Let my character play" is the last numbered line at the player's turn,
// and choosing it plays the hand out by the townsfolk's own rules, keeping
// the money whole and the reserve kept (autoplay.go).
func TestLetMyCharacterPlay(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	upAndAbout(t, b)
	player := b.playerID()
	other := "town/guest"
	stake, reserve := b.pokerStake(), b.pokerReserve()
	withTraits(b, other, func(e *SpatialEntity) { e.Money = int64(reserve + 4*stake) })
	withTraits(b, player, func(e *SpatialEntity) { e.Money = int64(reserve + 4*stake) })
	moveTo(b, player, Placement{Cell: b.Entities[other].Placement.Cell})
	for b.now < 100 && !b.acceptsEuchre(other) {
		b.now++
	}
	effect, fail := b.planPoker(player, "")
	if fail != nil || effect.payload.Poker == nil {
		t.Fatal(fail, effect.message)
	}
	b.installPoker(effect.payload.Poker, b.now)
	g := b.Poker
	if g.Turn != g.seatOf(player) {
		t.Skip("the other player went first")
	}
	choices := b.pokerChoices(g, g.seatOf(player))
	lines := strings.Split(effect.message, "\n")
	if want := "Let my character play."; !strings.HasSuffix(lines[len(lines)-1], want) || !strings.HasPrefix(lines[len(lines)-1], string(rune('1'+len(choices)))) {
		t.Fatal("not the last line:", effect.message)
	}
	if words := b.pokerMenu(player); words[len(words)-1] != autoToken {
		t.Fatal("not on the menu:", words)
	}
	money := b.Entities[player].Money + b.Entities[other].Money + int64(g.Pot)
	effect, fail = b.planPoker(player, string(rune('1'+len(choices))))
	if fail != nil {
		t.Fatal(fail.message)
	}
	if !strings.Contains(effect.message, b.autoLead(player)) || strings.Contains(effect.message, "Let my character play.") {
		t.Fatal(effect.message)
	}
	b.installPoker(effect.payload.Poker, b.now)
	if b.Poker != nil {
		t.Fatal("the hand isn't played out")
	}
	if b.Entities[player].Money+b.Entities[other].Money != money || b.Entities[player].Money < int64(reserve) {
		t.Fatal("money changed or the reserve was spent", b.Entities[player].Money, b.Entities[other].Money, money)
	}
}
