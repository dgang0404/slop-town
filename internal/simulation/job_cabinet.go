// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// The job cabinet (owner, 25 December 2026: "Both", a practice command and
// a cabinet in town; then "Build the arcade now"). A town whose era has one
// has an arcade on its street: an amusement hall in the twenties, an
// amusement arcade in the fifties, a games room in a colony. Its first
// machine is the job cabinet, which plays any job's game in the game window
// (job_arcade.go). A go costs a coin where the town has money, and takes a
// few minutes, the same for the player and for townsfolk. Townsfolk with
// time on their hands at the arcade play it now and then, by roll: what they
// pick and how they do comes from the seed and their nature, and anyone
// there sees them at it. The arcade's other machines come later
// (docs/plans/pastimes.md).
//
// High scores (owner, 25 December 2026). Each arcade's cabinet keeps a board
// of best scores for each game, a seeded few lines long, with the players'
// initials, as boards do. The player's score is their own game, its moves
// played again by the town from the minute the coin went in, so no score is
// taken on the terminal's word; a townsperson's is the roll, the die with
// their hand and their skill at that kind of work, as their work is. The
// same sum makes both: five points a pip, die and modifiers together. The
// cabinet is set easy, medium or hard by the seed, for everyone who plays
// it. Topping the board is seen by those there, and is news worth telling.
const (
	ActionCabinet ActionKind = "cabinet"
	arcadeKind               = "arcade"

	// SightCabinetBest is seeing someone top a game's board on the cabinet.
	SightCabinetBest ActionKind = "cabinet_best"

	cabinetPip = 5 // Points for each pip of die and modifiers (docs/plans/fixed-numbers.md).
)

// CabinetGo is a go on the cabinet, from the coin to the score.
type CabinetGo struct {
	Shop  string // The arcade's floor.
	Game  string // The game's key.
	Began int64  // The minute the coin went in: the board is the one for that minute.
}

// CabinetScore is a line on a cabinet's board.
type CabinetScore struct {
	Who    string
	Points int
	Tick   int64
}

// Seeded: each draws its own (seeded_number.go).
var (
	cabinetMinutes = seededNumber{"cabinet minutes", 5, 10}  // A go at the cabinet.
	cabinetPence   = seededNumber{"cabinet pence", 10, 50}   // What a go costs, in pence or cents; in whole money, one.
	cabinetOneIn   = seededNumber{"cabinet one in", 40, 90}  // A minute idle at the arcade: a one-in-this chance of a go.
	cabinetRegular = seededNumber{"cabinet regular", 15, 30} // In a hundred: townsfolk who take to the cabinet.
	cabinetBoard   = seededNumber{"cabinet board", 3, 5}     // Lines on each game's board.
	cabinetErrand  = seededNumber{"cabinet errand", 11, 16}  // A regular's check to make a day's outing of the arcade.
)

var cabinetPhraseIDs = []string{
	"cabinet-play", "cabinet-play-free", "fail-cabinet-where", "fail-cabinet-game", "fail-cabinet-coins",
	"long-keep-playing", "long-finish-playing", "long-stop-playing", "cabinet-command-note",
	"cabinet-score", "cabinet-first", "cabinet-best", "cabinet-place", "cabinet-off-board", "cabinet-board",
	"fail-cabinet-score", "fail-cabinet-unfinished", "observed-cabinet-best",
}

// cabinetPlaces are the board's places after the top, as said.
var cabinetPlaces = []string{"", "", "second", "third", "fourth", "fifth"}

func init() {
	longActionMinutes[ActionCabinet] = int64(cabinetMinutes.most)
	longActionVerb[ActionCabinet] = "playing" // “You keep playing.”
}

// cabinetHere is the open arcade someone is standing in, or nil.
func (b *Town) cabinetHere(id string) *Business {
	at := b.Entities[id].Placement.Cell
	bz := b.businessAt(at)
	if bz == nil || at.FloorID != bz.FloorID || b.kindOf(bz).ID != arcadeKind || !b.shopOpen(bz, b.now) {
		return nil
	}
	return bz
}

// cabinetPrice is what a go costs: a seeded few pence or cents, or one of
// the town's whole money, or nothing in a town without money.
func (b *Town) cabinetPrice() int64 {
	switch {
	case !b.hasMoney():
		return 0
	case b.Pence:
		return int64(b.number(cabinetPence))
	}
	return 1
}

// cabinetOffered reports whether someone could put a coin in now.
func (b *Town) cabinetOffered(id string) bool {
	e := b.Entities[id]
	return b.cabinetHere(id) != nil && e.aware() && !e.down() && e.HeldUntil == 0 &&
		(e.BusyWith == "" || e.BusyUntil < b.now) && e.Money >= b.cabinetPrice()
}

// cabinetTitle is a game as the cabinet's screen names it: "keeping it steady".
func (b *Town) cabinetTitle(key string) string {
	for _, g := range b.JobArcadeGames() {
		if g.Key == key {
			title, _, _ := strings.Cut(g.Title, " (")
			return strings.ToLower(title[:1]) + title[1:]
		}
	}
	return ""
}

// planCabinet is a go at the cabinet: the game is the one asked for, or for
// someone who didn't say, the seed's pick for them today.
func (b *Town) planCabinet(id, key string) (spatialEffect, *actionFailure) {
	bz := b.cabinetHere(id)
	if bz == nil {
		return spatialEffect{}, b.actionUnavailable("fail-cabinet-where", "There's no cabinet here to play.")
	}
	games := b.JobArcadeGames()
	if key == "" {
		key = games[seededSample(b.Seed, "cabinet/pick/"+id, uint64(b.now))%uint64(len(games))].Key
	}
	if !slices.ContainsFunc(games, func(g JobArcadeGame) bool { return g.Key == key }) {
		return spatialEffect{}, b.actionUnavailable("fail-cabinet-game", "The cabinet hasn't a game by that name.")
	}
	actor := b.Entities[id]
	price := b.cabinetPrice()
	if actor.Money < price {
		return spatialEffect{}, b.actionUnavailable("fail-cabinet-coins", "You haven't the coins for a go.")
	}
	b.finishStudy(id, &actor, b.now) // Reading put down first (reading.go).
	actor.BusyWith, actor.BusyUntil = ActionCabinet, max(b.now, 1)+b.minutes(cabinetMinutes)-1
	actor.Cabinet = &CabinetGo{Shop: bz.FloorID, Game: key, Began: b.now}
	vars := map[string]string{"game": b.cabinetTitle(key), "price": b.amount(price)}
	message := b.fillPhrase("cabinet-play", "You put {price} in the cabinet and choose {game}.", vars)
	if price == 0 {
		message = b.fillPhrase("cabinet-play-free", "You press the button on the cabinet and choose {game}.", vars)
	}
	if board := b.cabinetBoardLine(bz.FloorID, key); board != "" {
		message += " " + board
	}
	return spatialEffect{kind: "cabinet_played", message: message, entityID: id, entity: actor,
		payload: EventPayload{Shop: bz.FloorID, Body: key, Delta: price}}, nil
}

// payCabinet puts the coin in the arcade's till, once the go has begun.
func (b *Town) payCabinet(event Event) {
	bz := b.businessOn(event.Payload.Shop)
	e := b.Entities[event.ActorID]
	if bz == nil || event.Payload.Delta <= 0 || e.Money < event.Payload.Delta {
		return
	}
	e.Money -= event.Payload.Delta
	b.Entities[event.ActorID] = e
	b.takeSale(bz, event.Payload.Delta) // taxes.go
	b.keepPokerPurse(event.ActorID, -event.Payload.Delta)
}

// takesToCabinet reports whether this townsperson is one for the cabinet.
func (b *Town) takesToCabinet(id string) bool {
	return b.shelterRegularOf(id) || b.chance("cabinet/regular/"+id, 0, 100, int64(b.number(cabinetRegular)))
}

// cabinetTurn is a townsperson with time on their hands at the arcade
// putting a coin in now and then.
func (b *Town) cabinetTurn(id string, tick int64, planned spatialEffect) spatialEffect {
	planned = b.cabinetScoreTurn(id, tick, planned)
	if planned.kind != "" || !b.isTownsfolk(id) {
		return planned
	}
	if !b.cabinetOffered(id) || !b.takesToCabinet(id) || slices.Contains(staffOf(b.cabinetHere(id)), id) {
		return planned
	}
	if !b.chance("cabinet/go/"+id, uint64(tick), uint64(b.numberOf(id, cabinetOneIn)), 1) {
		return planned
	}
	effect, fail := b.planCabinet(id, "")
	if fail != nil {
		return planned
	}
	return effect
}

// cabinetTier is how hard an arcade's cabinet is set: 0 easy, 1 medium, 2 hard.
func (b *Town) cabinetTier(shop string) int { return b.rangeFor("cabinet/tier/"+shop, 0, 2) }

// CabinetGame is the player's go on the cabinet as the game window plays it:
// the board for the minute the coin went in, at the cabinet's setting.
func (b *Town) CabinetGame() (*JobPractice, string, error) {
	g := b.Entities[b.playerID()].Cabinet
	if g == nil {
		return nil, "", fmt.Errorf("no go on the cabinet")
	}
	return b.practiceAt(g.Game, b.cabinetTier(g.Shop), g.Began)
}

// cabinetKind is the kind of work a cabinet game is.
func cabinetKind(key string) string {
	if i := slices.IndexFunc(jobArcadeEntries, func(g jobArcadeEntry) bool { return g.key == key }); i >= 0 {
		return jobArcadeEntries[i].kind
	}
	return ""
}

// cabinetPoints is a score: the die with the player's hand and their skill
// at that kind of work, five points a pip.
func (b *Town) cabinetPoints(id, key string, die int) int {
	e := b.Entities[id]
	bonus := modifier(e.Coordination) + e.Record.Skills[cabinetKind(key)].Skill
	return cabinetPip * max(1, die+bonus)
}

// cabinetPlace is where a score would go on a game's board: 1 for the top,
// 0 for off it. A score level with one already there goes below it.
func (b *Town) cabinetPlace(shop, key string, points int) int {
	place := 1
	for _, s := range b.CabinetScores[shop+"/"+key] {
		if s.Points >= points {
			place++
		}
	}
	if place > b.number(cabinetBoard) {
		return 0
	}
	return place
}

// planCabinetScore is the score at the end of a go. The player's is their
// game played again from its moves; a townsperson's is the roll.
func (b *Town) planCabinetScore(id, moves string) (spatialEffect, *actionFailure) {
	actor := b.Entities[id]
	g := actor.Cabinet
	bz := b.cabinetHere(id)
	if g == nil || actor.BusyWith != ActionCabinet || actor.BusyUntil < b.now || bz == nil || bz.FloorID != g.Shop {
		return spatialEffect{}, b.actionUnavailable("fail-cabinet-score", "You haven't a go on the cabinet to score.")
	}
	die := 1 + int(seededSample(b.Seed, "cabinet/die/"+id, uint64(g.Began))%20)
	if id == b.playerID() {
		p, _, err := b.CabinetGame()
		if err != nil {
			return spatialEffect{}, b.actionUnavailable("fail-cabinet-score", "You haven't a go on the cabinet to score.")
		}
		for _, m := range strings.Fields(moves) {
			if !p.Over {
				p.Move(m)
			}
		}
		if !p.Over {
			return spatialEffect{}, b.actionUnavailable("fail-cabinet-unfinished", "The cabinet's game isn't over yet.")
		}
		die = p.Die
	}
	points := b.cabinetPoints(id, g.Game, die)
	place := b.cabinetPlace(g.Shop, g.Game, points)
	vars := map[string]string{"points": fmt.Sprint(points), "game": b.cabinetTitle(g.Game), "place": cabinetPlaces[min(place, len(cabinetPlaces)-1)]}
	message := b.fillPhrase("cabinet-score", "Your score is {points}.", vars)
	switch {
	case place == 1 && len(b.CabinetScores[g.Shop+"/"+g.Game]) == 0:
		message += " " + b.fillPhrase("cabinet-first", "Yours is the first score on the board for {game}.", vars)
	case place == 1:
		message += " " + b.fillPhrase("cabinet-best", "That's the best on the board for {game}.", vars)
	case place > 1:
		message += " " + b.fillPhrase("cabinet-place", "That puts you {place} on the board.", vars)
	default:
		message += " " + b.fillPhrase("cabinet-off-board", "It isn't enough for the board.", vars)
	}
	actor.Cabinet = nil
	return spatialEffect{kind: "cabinet_scored", message: message, entityID: id, entity: actor,
		payload: EventPayload{Shop: g.Shop, Body: g.Game, Delta: int64(points), Die: die, Value: uint64(place)}}, nil
}

// recordCabinetScore puts a score on its board, once it's in.
func (b *Town) recordCabinetScore(event Event) {
	if event.Payload.Value == 0 {
		return
	}
	key := event.Payload.Shop + "/" + event.Payload.Body
	board := append(slices.Clone(b.CabinetScores[key]), CabinetScore{Who: event.ActorID, Points: int(event.Payload.Delta), Tick: event.Tick})
	slices.SortStableFunc(board, func(x, y CabinetScore) int { return y.Points - x.Points })
	b.CabinetScores = maps.Clone(b.CabinetScores) // Copies of the town share the old map.
	if b.CabinetScores == nil {
		b.CabinetScores = map[string][]CabinetScore{}
	}
	b.CabinetScores[key] = board[:min(len(board), b.number(cabinetBoard))]
}

// initials are a name as a board shows it: "A. H.".
func (b *Town) initials(id string) string {
	var out []string
	for _, word := range strings.Fields(b.personName(id)) {
		out = append(out, strings.ToUpper(word[:1])+".")
	}
	return strings.Join(out, " ")
}

// cabinetBoardLine is the board for a game, as anyone at the cabinet reads it.
func (b *Town) cabinetBoardLine(shop, key string) string {
	var lines []string
	for _, s := range b.CabinetScores[shop+"/"+key] {
		lines = append(lines, fmt.Sprintf("%d, %s", s.Points, b.initials(s.Who)))
	}
	if len(lines) == 0 {
		return ""
	}
	return b.fillPhrase("cabinet-board", "The board for {game} reads {scores}.", map[string]string{"game": b.cabinetTitle(key), "scores": strings.Join(lines, "; ")})
}

// cabinetScoreTurn is a townsperson's go coming to its end, and its score.
func (b *Town) cabinetScoreTurn(id string, tick int64, planned spatialEffect) spatialEffect {
	e := b.Entities[id]
	if e.Cabinet == nil || !b.isTownsfolk(id) || e.BusyWith != ActionCabinet || tick != e.BusyUntil {
		return planned
	}
	if planned.kind != "" && planned.kind != "actor_waited" {
		return planned
	}
	if effect, fail := b.planCabinetScore(id, ""); fail == nil {
		return effect
	}
	return planned
}

// cabinetErrand is a regular making a day's outing of the arcade, now and
// then, when it's open and they have the coins for a go, as anyone who loves
// bugs goes out for a jar (bug_catches.go).
func (b *Town) cabinetErrand(id string, tick int64) string {
	if !b.takesToCabinet(id) {
		return ""
	}
	e := b.Entities[id]
	if !b.check("cabinet/errand/"+id, uint64(townDay(tick)), b.numberOf(id, cabinetErrand), modifier(e.Coordination), b.BodyModifier(id, tick)) {
		return ""
	}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if b.kindOf(bz).ID == arcadeKind && b.shopOpen(bz, tick) && !bz.Shut && !b.employedAt(bz, id) && !b.barred(id, bz, tick) &&
			e.Money-b.cabinetPrice() >= b.moneyKeptBack(id) {
			return bz.FloorID
		}
	}
	return ""
}
