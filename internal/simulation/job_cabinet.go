// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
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
// there sees them at it. The arcade's other machines, and high scores, come
// later (docs/plans/pastimes.md).
const (
	ActionCabinet ActionKind = "cabinet"
	arcadeKind               = "arcade"
)

// Seeded: each draws its own (seeded_number.go).
var (
	cabinetMinutes = seededNumber{"cabinet minutes", 5, 10}  // A go at the cabinet.
	cabinetPence   = seededNumber{"cabinet pence", 10, 50}   // What a go costs, in pence or cents; in whole money, one.
	cabinetOneIn   = seededNumber{"cabinet one in", 40, 90}  // A minute idle at the arcade: a one-in-this chance of a go.
	cabinetRegular = seededNumber{"cabinet regular", 15, 30} // In a hundred: townsfolk who take to the cabinet.
)

var cabinetPhraseIDs = []string{
	"cabinet-play", "cabinet-play-free", "fail-cabinet-where", "fail-cabinet-game", "fail-cabinet-coins",
	"long-keep-playing", "long-finish-playing", "long-stop-playing", "cabinet-command-note",
}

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
	vars := map[string]string{"game": b.cabinetTitle(key), "price": b.amount(price)}
	message := b.fillPhrase("cabinet-play", "You put {price} in the cabinet and choose {game}.", vars)
	if price == 0 {
		message = b.fillPhrase("cabinet-play-free", "You press the button on the cabinet and choose {game}.", vars)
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
	return b.chance("cabinet/regular/"+id, 0, 100, int64(b.number(cabinetRegular)))
}

// cabinetTurn is a townsperson with time on their hands at the arcade
// putting a coin in now and then.
func (b *Town) cabinetTurn(id string, tick int64, planned spatialEffect) spatialEffect {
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
