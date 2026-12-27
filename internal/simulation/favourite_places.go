// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// Favourite places (docs/plans/follow-ups.md, part 2, "Going out in free
// time"; owner, 24 December 2026). Everyone grown has a place in town they
// like best, out of those there are: the outgoing lean to where people sit
// together, the introverted to somewhere quiet, the curious to somewhere with
// something to look at, and the seed has its say in all of them, so two
// people alike needn't like the same. It's never where they work.
//   - On a free day it's one more place to go, and a likelier one: company
//     for some, and time to themselves for others.
//   - Of an evening they go there, if it's open, and not always to the same
//     corner of the street. Somebody they live with may come along.
//
// Nobody is sent to meet the player, who may well find the same people in the
// same places.

const (
	likesKind  = 12 // What a kind of place that suits someone counts for, beside the seed's draw.
	likesDraw  = 20 // The seed's draw is from 0 to one less than this.
	eveningEnd = 30 // Minutes a place must still be open for an evening there.
)

// Seeded: each draws its own (seeded_number.go).
var (
	favouriteDays     = seededNumber{"favourite place days", 35, 65}     // Out of a hundred: how often a free day has them thinking of it.
	favouriteEvenings = seededNumber{"favourite place evenings", 50, 80} // And how often an evening out is there.
	alongEvenings     = seededNumber{"along of an evening", 20, 50}      // How likely somebody at home comes too, before their nature.
)

var (
	quietKinds   = []string{"library", "museum", "bookshop", allotmentsKind, greenhouseKind}
	curiousKinds = []string{"museum", "library", "bookshop", "arcade", "pawnshop"}
)

// favouritePlace is the floor of the place someone likes best, or "".
func (b *Town) favouritePlace(id string) string {
	if b.isChild(id) {
		return ""
	}
	e := b.Entities[id]
	best, most := "", -1
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if bz.Shut || b.notShop(bz) || worksAt(bz, id) || b.trailSite(bz) || bz.Kind == shelterKind || bz.Kind == "hospital" || bz.Kind == gymKind || bz.Kind == goodsYardKind {
			continue
		}
		n := int(seededSample(b.Seed, "favourite/"+id+"/"+bz.FloorID, 0) % likesDraw)
		sits := slices.Contains(tableKinds, bz.Kind)
		if e.Outgoing >= outgoingLevel && (sits || bz.Kind == "arcade") || e.Outgoing > 0 && e.Outgoing <= introvertedLevel && slices.Contains(quietKinds, bz.Kind) {
			n += likesKind
		}
		if b.curious(id) && slices.Contains(curiousKinds, bz.Kind) {
			n += likesKind / 2
		}
		if n > most {
			best, most = bz.FloorID, n
		}
	}
	return best
}

// favouriteToday is their favourite place, on a free day they think of it,
// and what going there meets.
func (b *Town) favouriteToday(id string, tick int64) (string, []string) {
	day, start := townDay(tick), b.ClockMinute(tick)
	if !b.chance("favourite/day/"+id, uint64(day), 100, int64(b.numberOf(id, favouriteDays))) {
		return "", nil
	}
	bz := b.businessOn(b.favouritePlace(id))
	if bz == nil {
		return "", nil
	}
	if k := b.kindOf(bz); start < int64(k.Opens*60) || start+leastLeft >= int64(k.Closes*60) {
		return "", nil
	}
	if out := b.Entities[id].Outgoing; out > 0 && out <= introvertedLevel {
		return bz.FloorID, []string{needSolitude, needEasy} // Out, and still to themselves.
	}
	return bz.FloorID, append(b.tableMeets(id, bz.FloorID), needEasy)
}

// eveningPlace is where this evening out is, or "" for the street.
func (b *Town) eveningPlace(id string, tick int64) string {
	if !b.chance("favourite/evening/"+id, uint64(townDay(tick)), 100, int64(b.numberOf(id, favouriteEvenings))) {
		return ""
	}
	bz := b.businessOn(b.favouritePlace(id))
	if bz == nil || !b.placeOpen(bz.FloorID, tick) || b.ClockMinute(tick)+eveningEnd >= int64(b.kindOf(bz).Closes*60) {
		return ""
	}
	return bz.FloorID
}

// comeAlong brings somebody they live with on the same evening out, if one
// of them is in, free and fond enough of them. The player is never brought.
func (b *Town) comeAlong(id string, until int64, place string, tick int64) {
	home := b.homeOf(id)
	if home == nil {
		return
	}
	for _, other := range home.household() {
		z := b.Entities[other]
		if other == id || other == b.playerID() || b.isChild(other) || z.Affection[id] <= 0 || z.StrollUntil > tick || z.TripKind != "" || !z.aware() ||
			b.homeAt(z.Placement.Cell) != home || b.grieving(other) || !b.freeForTrip(other) || b.famished(other) || place != "" && worksAt(b.businessOn(place), other) {
			continue
		}
		if m := b.Mystery; m != nil && !m.Done && (m.Victim == other || m.Culprit == other) {
			continue
		}
		if b.chance("favourite/along/"+other, uint64(townDay(tick)), 100, int64(b.numberOf(other, alongEvenings)+2*z.Outgoing+2*z.Affection[id])) {
			z.StrollUntil, z.EveningAt = until, place
			b.Entities[other] = z
			return
		}
	}
}

// eveningThere is someone's move on an evening at a favourite place: in at
// the door, sat down where there's a table, and something bought now and
// then. It reports false once it has shut, for the street instead.
func (b *Town) eveningThere(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	at := e.Placement.Cell
	if !b.placeOpen(e.EveningAt, tick) {
		e.EveningAt = ""
		b.Entities[id] = e
		return spatialEffect{}, false
	}
	if at.FloorID != e.EveningAt {
		if b.homeAt(at) != nil || b.businessAt(at) != nil {
			return act(Proposal{Action: ActionGoOut}), true
		}
		effect := act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: e.EveningAt}})
		if effect.kind == "" { // No way in just now.
			e.EveningAt = ""
			b.Entities[id] = e
			return spatialEffect{}, false
		}
		return effect, true
	}
	if b.hasTable(e.EveningAt) && !e.Seated {
		if dir, ok := b.tableStep(at); ok {
			return act(Proposal{Action: ActionMove, Args: ActionArgs{Direction: dir}}), true
		}
		return act(Proposal{Action: ActionRest}), true
	}
	if effect, ok := b.errandBuy(id, e, e.EveningAt, tick, act); ok {
		return effect, true // lunch_out.go
	}
	return spatialEffect{}, true
}

func (b *Town) validEvening(e SpatialEntity) bool {
	return e.EveningAt == "" || e.StrollUntil > 0 && !strings.HasPrefix(e.EveningAt, seekPrefix) && b.businessOn(e.EveningAt) != nil
}
