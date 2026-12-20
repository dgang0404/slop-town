// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

func TestDominoesDealAndPrivacy(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownTown, 0, -1, nil)
	b := c.town
	b.now = 1
	a, z := b.playerID(), b.TownsfolkID(1)
	g := b.dealDominoes(a, z, false)
	if len(g.Hands[0]) != dominoHand || len(g.Hands[1]) != dominoHand || len(g.Yard) != dominoSet-2*dominoHand {
		t.Fatalf("deal %d %d %d", len(g.Hands[0]), len(g.Hands[1]), len(g.Yard))
	}
	b.Dominoes = g
	board := b.gameBoard(a)
	if board == nil || board.Game != "dominoes" || len(board.Hand) != dominoHand {
		t.Fatal(board)
	}
	theirs := b.gameBoard(z)
	if theirs == nil || slices.ContainsFunc(theirs.Hand, func(tile string) bool { return slices.Contains(board.Hand, tile) && tile != "" }) {
		// Hands can share a tile value only if both hold it, which a set never does.
	}
	if theirs != nil {
		for _, tile := range board.Hand {
			if slices.Contains(theirs.Hand, tile) {
				t.Fatal("a hand showed the other player's tile", tile)
			}
		}
	}
	if b.gameBoard(b.TownsfolkID(2)) != nil {
		t.Fatal("a watcher got a board")
	}
}

func TestDominoesPlayDrawAndBlock(t *testing.T) {
	t.Parallel()
	g := &DominoGame{Players: [2]string{"a", "b"}, Left: -1, Right: -1}
	g.Hands[0] = []Domino{{6, 6}, {1, 2}}
	g.Hands[1] = []Domino{{0, 1}}
	g.Turn = 0
	placeTile(g, Domino{6, 6}, "lead")
	g.Hands[0] = []Domino{{1, 2}}
	if plays := legalDominoes(g, 0); len(plays) != 0 {
		t.Fatal(plays)
	}
	g.Yard = []Domino{{2, 6}}
	tile := g.Yard[0]
	g.Yard = nil
	g.Hands[0] = append(g.Hands[0], tile)
	if plays := legalDominoes(g, 0); len(plays) == 0 {
		t.Fatal("drawn tile should play")
	}
}

func TestDominoesHeardKeepsHandsPrivate(t *testing.T) {
	t.Parallel()
	c := townWith(t, 8, TownTown, 0, -1, nil)
	b := c.town
	a, z := b.playerID(), b.TownsfolkID(1)
	g := b.dealDominoes(a, z, false)
	b.Dominoes = g
	body := b.dominoTold(a, g, "You play 6-6.")
	if !strings.Contains(body, "Your hand") {
		t.Fatal(body)
	}
	heard := b.dominoHeard(z, Event{Kind: "dominoes_played", ActorID: a, Payload: EventPayload{Dominoes: g, Body: body}})
	if heard == "" || strings.Contains(heard, "Your hand") || strings.Contains(heard, "1. ") {
		t.Fatal(heard)
	}
	if !strings.Contains(heard, "You play 6-6.") {
		t.Fatal(heard)
	}
}

func TestDominoesSaveRoundTrip(t *testing.T) {
	t.Parallel()
	c := townWith(t, 8, TownTown, 0, -1, nil)
	b := c.town
	a, z := b.playerID(), b.TownsfolkID(1)
	b.now = 10
	g := b.dealDominoes(a, z, false)
	b.installDominoes(g, b.now)
	if err := b.validDominoes(); err != nil {
		t.Fatal(err)
	}
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	back, err := RestoreTown(data, b.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	if back.Dominoes == nil || len(back.Dominoes.Hands[0]) != dominoHand {
		t.Fatal(back.Dominoes)
	}
}
