// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// The round walked for real, second part (supply chains; owner, 24 December
// 2026). The one who takes a round sets out from the post office with the
// day's letters and walks them door to door: each letter is in its box at
// its own minute of the round, from the seed and its address, so a saved
// letter checks the same later, and the postie walks to each door in that
// order. With no letters left, they go back to work. The same rule picks
// the player for a round; their walking it is the round game (job_games.go).

var postWalk = seededNumber{"post walk", 60, 120} // Minutes a round takes, door to door.

// stopMinute is how far into a round a letter to this address is in its box.
func (b *Town) stopMinute(address string) int64 {
	if address == "" {
		return 0
	}
	return int64(seededSample(b.Seed, "post/stop/"+address, 0) % uint64(b.number(postWalk)))
}

// roundUnderway is the round this person is walking now, and when it set
// out, if any.
func (b *Town) roundUnderway(id string, tick int64) (postRound, int64, bool) {
	po := b.postOffice()
	if po == nil || !worksAt(po, id) {
		return postRound{}, 0, false
	}
	day := townDay(tick)
	for _, r := range b.postRoundsOn(po, day) {
		at := tickOf(day, r.minute)
		if r.carrier == id && tick >= at && tick < at+int64(b.number(postWalk)) {
			return r, at, true
		}
	}
	return postRound{}, 0, false
}

// nextDoor is the door of the next letter still to go on the round that set
// out at this tick: the earliest not yet in its box.
func (b *Town) nextDoor(set, tick int64) (CellPosition, bool) {
	var stops []letter
	for _, l := range b.Letters {
		if at := b.letterArrives(l); !l.Delivered && at >= tick && at < set+int64(b.number(postWalk)) && at-b.stopMinute(l.Address) == set {
			stops = append(stops, l)
		}
	}
	slices.SortFunc(stops, func(x, y letter) int { return int(b.letterArrives(x) - b.letterArrives(y)) })
	for _, l := range stops {
		if h := b.homeOf(l.To); h != nil && h.Outside.FloorID != "" {
			return h.Outside, true
		}
	}
	return CellPosition{}, false
}

// roundStops are the addresses of the letters on the round this person is
// walking now, or else today's next round they take: at most five, the most
// the round game has room for, in the order they're due.
func (b *Town) roundStops(id string, tick int64) []string {
	po := b.postOffice()
	if po == nil || !worksAt(po, id) {
		return nil
	}
	_, set, ok := b.roundUnderway(id, tick)
	if !ok {
		day := townDay(tick)
		for _, r := range b.postRoundsOn(po, day) {
			if at := tickOf(day, r.minute); r.carrier == id && at > tick {
				set, ok = at, true
				break
			}
		}
	}
	if !ok {
		return nil
	}
	var due []letter
	for _, l := range b.Letters {
		if at := b.letterArrives(l); !l.Delivered && l.Address != "" && at-b.stopMinute(l.Address) == set {
			due = append(due, l)
		}
	}
	slices.SortFunc(due, func(x, y letter) int { return int(b.letterArrives(x) - b.letterArrives(y)) })
	var stops []string
	for _, l := range due {
		if !slices.Contains(stops, l.Address) && len(stops) < 5 {
			stops = append(stops, l.Address)
		}
	}
	return stops
}

// postieTurn is a townsperson's move on the round: out of the post office,
// then on to the next door.
func (b *Town) postieTurn(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if id == b.playerID() {
		return spatialEffect{}, false
	}
	_, set, ok := b.roundUnderway(id, tick)
	if !ok {
		if b.offersToTakeRound(id, tick) { // A missed round, taken out late (missed_round.go).
			return spatialEffect{}, true
		}
		return spatialEffect{}, false
	}
	goal, ok := b.nextDoor(set, tick)
	if !ok {
		return spatialEffect{}, false // The bag's empty: back to work.
	}
	at := e.Placement.Cell
	if b.businessAt(at) != nil || b.homeAt(at) != nil {
		return act(Proposal{Action: ActionGoOut}), true
	}
	if at == goal {
		return spatialEffect{}, true // At the door, the letter in.
	}
	next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c == goal })
	if !ok {
		return spatialEffect{}, true
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	if failure != nil {
		return spatialEffect{}, true
	}
	return effect, true
}
