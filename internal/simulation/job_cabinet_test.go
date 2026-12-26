// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// The arcade's job cabinet: a go costs a coin, which goes in the arcade's
// till, and keeps the player busy a few minutes; a game it hasn't, or a go
// outside the arcade, is refused; and a townsperson who takes to it plays
// by the same rules (job_cabinet.go).
func TestTheJobCabinet(t *testing.T) {
	t.Parallel()
	for _, seed := range []int64{1, 6} { // An amusement hall in dollars, a colony's games room in thimbles.
		c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		var arcade *Business
		for i := range b.Businesses {
			if b.kindOf(&b.Businesses[i]).ID == arcadeKind {
				arcade = &b.Businesses[i]
			}
		}
		if arcade == nil {
			t.Fatal("no arcade at seed", seed)
		}
		floor := arcade.FloorID
		b.now = tickAt(2, 14*60)
		wake := func(id string) {
			withTraits(b, id, func(e *SpatialEntity) {
				e.Asleep, e.WakeAt, e.PausedUntil, e.BusyWith, e.BusyUntil, e.HeldUntil = false, 0, 0, "", 0, 0
				e.Money = b.coins(20)
			})
		}
		wake(player)
		if b.cabinetOffered(player) {
			t.Fatal("a cabinet offered outside the arcade")
		}
		moveTo(b, player, Placement{Cell: arcade.Entry})
		if !b.cabinetOffered(player) {
			t.Fatal("no cabinet in the open arcade, seed", seed)
		}
		if _, fail := b.planCabinet(player, "juggling"); fail == nil {
			t.Fatal("a game the cabinet hasn't")
		}
		price, had, till := b.cabinetPrice(), b.Entities[player].Money, b.businessOn(floor).Money
		effect, fail := b.planCabinet(player, "steady") // Coordinator time isn't the test's (call it directly).
		if fail != nil || !strings.Contains(effect.message, "keeping it steady") {
			t.Fatal(fail, effect.message)
		}
		t.Log(seed, b.kindOf(arcade).Name, effect.message)
		event := Event{Kind: effect.kind, ActorID: player, Tick: b.now, Scope: c.scope, Payload: effect.payload}
		if err := b.applySpatial(&event, effect, c.clock); err != nil {
			t.Fatal(err)
		}
		e := b.Entities[player]
		if e.Money != had-price || b.businessOn(floor).Money < till+price-b.taxOn(price) || price == 0 {
			t.Fatal("the coin didn't go in the till:", price, had, e.Money)
		}
		if e.BusyWith != ActionCabinet || e.BusyUntil < b.now+int64(cabinetMinutes.least)-2 {
			t.Fatal("a go takes no time:", e.BusyWith, e.BusyUntil, b.now)
		}
		if b.Pence != (seed == 1) {
			t.Fatal("pence in the wrong town")
		}

		// A townsperson who takes to the cabinet has a go now and then.
		var regular string
		for _, id := range b.sortedActors() {
			if b.isTownsfolk(id) && b.takesToCabinet(id) && !strings.Contains(strings.Join(staffOf(b.businessOn(floor)), " "), id) {
				regular = id
				break
			}
		}
		if regular == "" {
			t.Fatal("nobody takes to the cabinet")
		}
		wake(regular)
		moveTo(b, regular, Placement{Cell: b.businessOn(floor).Entry})
		played := false
		for tick := b.now; tick < b.now+600 && !played; tick++ {
			effect := b.cabinetTurn(regular, tick, spatialEffect{})
			played = effect.kind == "cabinet_played" && effect.entity.BusyWith == ActionCabinet
		}
		if !played {
			t.Fatal("a regular never had a go")
		}
		went := false // And now and then makes a day's outing of the arcade, with money to spare.
		withTraits(b, regular, func(e *SpatialEntity) { e.Money = b.coins(500) })
		for day := int64(2); day < 60 && !went; day++ {
			went = b.cabinetErrand(regular, tickAt(day, 14*60)) == floor
		}
		if !went {
			t.Fatal("a regular never went to the arcade")
		}
	}
}

// The cabinet's high scores: the player's game is played again from its moves
// for the score, an unfinished one isn't scored, a townsperson's comes from
// the roll at the end of their go, the board keeps the best in order and no
// more than its length, it's read at the next go, and topping it is seen by
// those there as news (job_cabinet.go).
func TestTheCabinetsHighScores(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	var floor string
	for i := range b.Businesses {
		if b.kindOf(&b.Businesses[i]).ID == arcadeKind {
			floor = b.Businesses[i].FloorID
		}
	}
	b.now = tickAt(2, 14*60)
	wake := func(id string) {
		withTraits(b, id, func(e *SpatialEntity) {
			e.Asleep, e.WakeAt, e.PausedUntil, e.BusyWith, e.BusyUntil, e.HeldUntil = false, 0, 0, "", 0, 0
			e.Money = b.coins(20)
		})
		moveTo(b, id, Placement{Cell: b.businessOn(floor).Entry})
	}
	apply := func(id string, effect spatialEffect) {
		t.Helper()
		event := Event{Kind: effect.kind, ActorID: id, Tick: b.now, Scope: c.scope, Payload: effect.payload}
		if err := b.applySpatial(&event, effect, c.clock); err != nil {
			t.Fatal(err)
		}
	}
	var townsfolk []string
	for _, id := range b.sortedActors() {
		if b.isTownsfolk(id) && !strings.Contains(strings.Join(staffOf(b.businessOn(floor)), " "), id) && len(townsfolk) < 2 {
			townsfolk = append(townsfolk, id)
		}
	}
	regular, onlooker := townsfolk[0], townsfolk[1]
	wake(player)
	wake(onlooker)

	effect, fail := b.planCabinet(player, "pigeonholes")
	if fail != nil {
		t.Fatal(fail)
	}
	apply(player, effect)
	if _, fail := b.planCabinetScore(player, ""); fail == nil {
		t.Fatal("a game not played was scored")
	}
	game, _, err := b.CabinetGame()
	if err != nil {
		t.Fatal(err)
	}
	for !game.Over {
		game.Move(game.Moves()[0])
	}
	effect, fail = b.planCabinetScore(player, " "+strings.Join(game.Played, " "))
	if fail != nil {
		t.Fatal(fail)
	}
	want := b.cabinetPoints(player, "pigeonholes", game.Die)
	if effect.payload.Delta != int64(want) || !strings.Contains(effect.message, fmt.Sprint(want)) {
		t.Fatal("the score isn't the game's:", effect.payload.Delta, want, effect.message)
	}
	t.Log(effect.message)
	apply(player, effect)
	board := b.CabinetScores[floor+"/pigeonholes"]
	if len(board) != 1 || board[0].Who != player || b.Entities[player].Cabinet != nil {
		t.Fatal("the score isn't on the board:", board)
	}
	if b.Entities[player].BusyWith != ActionCabinet {
		t.Fatal("handing in the score ended the go")
	}
	if !slices.ContainsFunc(b.Notebooks[onlooker], func(e NotebookEntry) bool { return e.Action == SightCabinetBest && e.Subject == player }) {
		t.Fatal("nobody saw the player top the board")
	}
	for _, e := range b.Notebooks[onlooker] {
		if e.Action == SightCabinetBest {
			if !b.worthTelling(e) || b.observedAct(e, onlooker, regular) == "" {
				t.Fatal("topping the board isn't news")
			}
			t.Log(b.observedAct(e, onlooker, regular))
		}
	}
	if _, fail := b.planCabinetScore(player, " "+strings.Join(game.Played, " ")); fail == nil {
		t.Fatal("one go scored twice")
	}

	// A townsperson's go ends in a score from the roll.
	wake(regular)
	effect, fail = b.planCabinet(regular, "pigeonholes")
	if fail != nil {
		t.Fatal(fail)
	}
	if !strings.Contains(effect.message, "The board for the pigeonholes reads") {
		t.Fatal("the board isn't read at a go:", effect.message)
	}
	apply(regular, effect)
	b.now = b.Entities[regular].BusyUntil
	effect = b.cabinetScoreTurn(regular, b.now, spatialEffect{})
	if effect.kind != "cabinet_scored" {
		t.Fatal("a townsperson's go wasn't scored:", effect.kind)
	}
	apply(regular, effect)
	board = b.CabinetScores[floor+"/pigeonholes"]
	if len(board) != 2 || board[0].Points < board[1].Points {
		t.Fatal("the board isn't in order:", board)
	}

	// The board keeps only its own length.
	for i := range 10 {
		event := Event{Kind: "cabinet_scored", ActorID: regular, Tick: b.now, Payload: EventPayload{Shop: floor, Body: "pigeonholes", Delta: int64(200 + i), Value: 1}}
		b.recordCabinetScore(event)
	}
	board = b.CabinetScores[floor+"/pigeonholes"]
	if len(board) != b.number(cabinetBoard) || board[0].Points != 209 {
		t.Fatal("the board's length:", len(board), b.number(cabinetBoard), board[0])
	}
}
