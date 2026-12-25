// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Whoever keeps getting kickabouts up becomes the regular: they try twice as
// often, and those they ask come more readily (game_chain.go).
func TestTheRegularGetsGamesUp(t *testing.T) {
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 4)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	var lead, other string
	for _, id := range b.sortedActors() {
		if id == b.playerID() || b.isChild(id) {
			continue
		}
		if lead == "" {
			lead = id
		} else if other == "" {
			other = id
		}
	}
	before := b.footballGatherChance(lead)
	if b.footballRegular(lead) || b.regularYes(lead, other, tickAt(2, 18*60)) {
		t.Fatal("a regular before any game")
	}
	solo := &Kickabout{}
	solo.Sides[0] = []string{lead}
	b.gotGameUp(solo)
	if b.Entities[lead].GamesGotUp != 0 {
		t.Fatal("a game of one counted")
	}
	g := &Kickabout{}
	g.Sides[0], g.Sides[1] = []string{lead}, []string{other}
	for range b.numberOf(lead, regularGames) {
		b.gotGameUp(g)
	}
	if !b.footballRegular(lead) || b.footballRegular(other) {
		t.Fatal("the one who got the games up isn't the regular, or the one who came along is")
	}
	if after := b.footballGatherChance(lead); after < 2*before {
		t.Fatal("the regular doesn't try more often:", before, after)
	}
	yes := 0
	for day := int64(1); day <= 60; day++ {
		if b.regularYes(lead, other, tickAt(day, 18*60)) {
			yes++
		}
	}
	if yes == 0 || yes == 60 {
		t.Fatal("the regular's pull is never or always:", yes)
	}
}
