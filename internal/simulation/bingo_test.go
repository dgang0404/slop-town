// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestBingoCardHasFifteen(t *testing.T) {
	t.Parallel()
	for seed := int64(1); seed <= 32; seed++ {
		card, grid := dealBingoCard(seed, "town/player", 3)
		if len(card) != bingoCard {
			t.Fatalf("seed %d card %v", seed, card)
		}
		seen := map[int]bool{}
		for _, n := range card {
			if n < 1 || n > bingoHigh || seen[n] {
				t.Fatalf("seed %d bad number %d", seed, n)
			}
			seen[n] = true
		}
		for r := 0; r < 3; r++ {
			n := 0
			for c := 0; c < 9; c++ {
				if grid[r][c] != 0 {
					n++
				}
			}
			if n != 5 {
				t.Fatalf("seed %d row %d has %d", seed, r, n)
			}
		}
	}
}

func TestBingoClaimAndWrongClaim(t *testing.T) {
	t.Parallel()
	c := townWith(t, 8, TownTown, 0, -1, nil)
	b := c.town
	b.now = 1
	card, grid := dealBingoCard(b.Seed, b.playerID(), 1)
	g := &BingoNight{Day: 1, Phase: "play", Stake: 1, Pot: 6, Seats: []BingoSeat{{ID: b.playerID(), Card: card, Grid: grid}}, Funds: []int{40}, Paid: []int{1}}
	// Mark the first row.
	for col := 0; col < 9; col++ {
		if grid[0][col] != 0 {
			g.Called = append(g.Called, grid[0][col])
		}
	}
	if b.bingoReady(g, b.playerID()) != "line" {
		t.Fatal(b.bingoReady(g, b.playerID()), g.Called)
	}
	line := b.claimBingo(g, b.playerID(), "line")
	if !g.Seats[0].Line || g.Pot >= 6 {
		t.Fatal(line, g.Pot)
	}
	wrong := b.claimBingo(g, b.playerID(), "house")
	if g.Seats[0].House || wrong == "" {
		t.Fatal(wrong)
	}
	if b.bingoReady(g, b.playerID()) != "" {
		t.Fatal("a claimed line was still ready", b.bingoReady(g, b.playerID()))
	}
	other, grid2 := dealBingoCard(b.Seed, b.TownsfolkID(2), 1)
	g.Seats = append(g.Seats, BingoSeat{ID: b.TownsfolkID(2), Card: other, Grid: grid2})
	for col := 0; col < 9; col++ {
		if grid2[0][col] != 0 && !slices.Contains(g.Called, grid2[0][col]) {
			g.Called = append(g.Called, grid2[0][col])
		}
	}
	if b.bingoReady(g, b.TownsfolkID(2)) != "" {
		t.Fatal("another player was offered a line already claimed")
	}
	b.Bingo = g
	board := b.gameBoard(b.playerID())
	if board == nil || board.Game != "bingo" || len(board.Rows) != 3 {
		t.Fatal(board)
	}
	if b.gameBoard(b.TownsfolkID(1)) != nil {
		t.Fatal("a watcher got a card")
	}
}

func TestBingoHeardKeepsTheCardPrivate(t *testing.T) {
	c := townWith(t, 8, TownTown, 0, -1, nil)
	b := c.town
	b.now = 1
	card, grid := dealBingoCard(b.Seed, b.playerID(), 1)
	g := &BingoNight{Day: 1, Phase: "play", Stake: 1, Pot: 2, Seats: []BingoSeat{{ID: b.playerID(), Card: card, Grid: grid}, {ID: b.TownsfolkID(2), Card: card, Grid: grid}}}
	b.Bingo = g
	at, place, ok := b.bingoPlace()
	if !ok {
		t.Fatal("no bingo place")
	}
	watcherID := b.TownsfolkID(2)
	watcher := b.Entities[watcherID]
	watcher.Placement.Cell = at
	if place != "street" {
		watcher.Placement.Cell.FloorID = place
	}
	b.Entities[watcherID] = watcher
	body := b.bingoTold(b.playerID(), g, b.bingoCardLine(b.playerID(), g))
	if !strings.Contains(body, "Your card") {
		t.Fatal(body)
	}
	heard := b.bingoHeard(b.TownsfolkID(2), Event{Kind: "bingo_played", ActorID: b.playerID(), Payload: EventPayload{Bingo: g, Body: body}})
	if strings.Contains(heard, "Your card") || strings.Contains(heard, "1. ") {
		t.Fatal(heard)
	}
	call := b.bingoHeard(b.playerID(), Event{Kind: "bingo_played", ActorID: b.TownsfolkID(2), Payload: EventPayload{Bingo: g, Body: "Someone calls 12, a dozen even.\nYou can claim now."}})
	if !strings.Contains(call, "calls 12") || strings.Contains(call, "You can claim now.") {
		t.Fatal(call)
	}
}

func TestBingoCallsAreNinety(t *testing.T) {
	if len(bingoCalls) != bingoHigh || len(bingoCallsB) != bingoHigh {
		t.Fatal(len(bingoCalls), len(bingoCallsB))
	}
	if slices.Contains(bingoCalls, "") || slices.Contains(bingoCallsB, "") {
		t.Fatal("empty call")
	}
}

func TestBingoEasyRemind(t *testing.T) {
	c := townWith(t, 8, TownTown, 0, -1, nil)
	b := c.town
	b.Difficulty = Easy
	b.now = 1
	card, grid := dealBingoCard(b.Seed, b.playerID(), 1)
	g := &BingoNight{Day: 1, Phase: "play", Stake: 1, Pot: 6, Seats: []BingoSeat{{ID: b.playerID(), Card: card, Grid: grid}}, Funds: []int{40}, Paid: []int{1}}
	for col := 0; col < 9; col++ {
		if grid[0][col] != 0 {
			g.Called = append(g.Called, grid[0][col])
		}
	}
	g.Last = g.Called[len(g.Called)-1]
	told := b.bingoTold(b.playerID(), g, "A number is called.")
	if !strings.Contains(told, "You can claim now.") {
		t.Fatal(told)
	}
}

func TestBingoOneGameAnEvening(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	day := int64(1)
	for (day-1)%7 != b.bingoWeekday() {
		day++
	}
	target := tickAt(day, bingoFrom)
	for c.clock.Tick() < target {
		if r := c.Submit(b.playerID(), spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	for n := 0; n < 90 && (c.town.Bingo == nil || len(c.town.Bingo.Seats) == 0); n++ {
		if r := c.Submit(c.town.playerID(), spatialProposal(c, fmt.Sprint("bingo-wait-", n), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	if c.town.Bingo == nil {
		t.Fatal("nobody came to bingo")
	}
	g := c.town.Bingo.clone()
	g.Phase = "over"
	c.town.installBingo(g, c.clock.Tick())
	held := c.town.BingoHeld
	if r := c.Submit(c.town.playerID(), spatialProposal(c, "bingo-again", ActionBingo, ActionArgs{})); r.Status == "accepted" {
		t.Fatal("a second game started the same evening")
	}
	for n := 0; n < 10; n++ {
		if r := c.Submit(c.town.playerID(), spatialProposal(c, fmt.Sprint("after-", n), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	if c.town.BingoHeld != held {
		t.Fatal("another evening was counted", c.town.BingoHeld, held)
	}
	if c.town.Bingo == nil || c.town.Bingo.Phase != "over" {
		t.Fatal(c.town.Bingo)
	}
}

func TestBingoTownsfolkComeOnTheEvening(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	if !b.MinuteClock {
		t.Fatal("bingo needs the minute clock")
	}
	day := int64(1)
	for (day-1)%7 != b.bingoWeekday() {
		day++
	}
	target := tickAt(day, bingoFrom)
	for c.clock.Tick() < target {
		if r := c.Submit(b.playerID(), spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	for n := 0; n < 90 && (c.town.Bingo == nil || len(c.town.Bingo.Seats) == 0); n++ {
		if r := c.Submit(c.town.playerID(), spatialProposal(c, fmt.Sprint("bingo-wait-", n), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	if c.town.Bingo == nil || len(c.town.Bingo.Seats) == 0 {
		t.Fatal("nobody came to bingo")
	}
	for n := 0; n < 5 && len(c.town.Bingo.Called) == 0; n++ {
		if r := c.Submit(c.town.playerID(), spatialProposal(c, fmt.Sprint("bingo-call-", n), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	if c.town.Bingo == nil || len(c.town.Bingo.Called) == 0 {
		t.Fatal("no number was called")
	}
}

func TestChessWindowShowsTheBoard(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownTown, 0, -1, nil)
	b := c.town
	player := b.playerID()
	other := b.TownsfolkID(1)
	b.Contests = map[string]Contest{"chess": {Name: "chess", Players: [2]string{player, other}}}
	board := b.gameBoard(player)
	if board == nil || board.Game != "chess" || len(board.Rows) < 8 {
		t.Fatal(board)
	}
	if b.gameBoard(b.TownsfolkID(2)) != nil {
		t.Fatal("a watcher got a board")
	}
}
