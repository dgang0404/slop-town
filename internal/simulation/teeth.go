// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Teeth, and the dentist's (docs/plans/workplaces-and-economy.md; the owner's
// answers, 27 December 2026).
//
//   - Toothache is a light ailment. Now and then a tooth starts to ache, by
//     the seed, less often for anyone who's had a check-up lately. Eating with
//     it lowers the mood, once a day. It lasts until the dentist sees to it,
//     which costs nothing, so nobody's left with it for want of money.
//   - A check-up costs a little and does some good. Nobody loses teeth.
//   - Some townsfolk are scared of going. They put it off for days. Somebody
//     who goes along makes it easier, and it brings the two closer: the player,
//     who can offer, or a friend in town, by the same rules. The player's own
//     nerves are left to them: nobody says they're scared.
//   - A town without a dentist has no toothache.
const (
	dentistKind = "dentist"

	ActionDentist   ActionKind = "see_dentist"
	ActionGoAlong   ActionKind = "go_to_dentist_with" // Target is who's scared.
	dentistSeen                = "dentist_seen"
	dentistTogether            = "dentist_together"
	dentistDeclined            = "dentist_declined"

	toothTrip     = "teeth" // SharedTrip's topic for it.
	toothMended   = "tooth"
	toothCheck    = "check"
	alongAt       = 9 // To beat, to let somebody come along.
	alongFriend   = 4 // Easier, from someone they like.
	checkUpCosts  = 1 // Coins.
	checkedFactor = 3 // Toothache is this many times rarer after a check-up.
)

// Seeded: each draws its own (seeded_number.go).
var (
	toothAcheIn   = seededNumber{"toothache one day in", 45, 80}  // For each person, days between, or so.
	toothChecked  = seededNumber{"check-up lasts", 30, 50}        // Days a check-up helps, and before another's worth having.
	toothScared   = seededNumber{"scared of the dentist", 3, 4}   // One in this many.
	toothBrave    = seededNumber{"dentist put off", 6, 14}        // Days before somebody scared goes by themselves.
	toothTakes    = seededNumber{"dentist takes", 12, 20}         // Minutes.
	toothMinute   = seededNumber{"toothache starts", 420, 1200}   // Minutes into the day.
	toothCompany  = seededNumber{"dentist company", 600, 900}     // When somebody scared thinks of asking a friend.
	toothPutOffIn = seededNumber{"dentist putting it off", 8, 14} // One in this many scared people has one already as a town begins.
)

var teethIDs = []string{"tooth-starts", "tooth-aches", "tooth-chew", "tooth-look", "tooth-look-scared", "tooth-mended", "tooth-check", "tooth-check-free", "tooth-together", "tooth-open", "long-keep-in-the-chair", "long-finish-in-the-chair", "long-stop-in-the-chair", "tooth-company-yes", "tooth-company-no", "tooth-company-wait",
	"fail-tooth-shut", "fail-tooth-fine", "fail-tooth-dear", "fail-tooth-along", "fail-tooth-asked"}

func init() {
	longActionMinutes[ActionDentist], longActionVerb[ActionDentist] = int64(toothTakes.most), "in-the-chair" // Each visit's own: longMinutesFor.
}

// dentist is the town's, or nil.
func (b *Town) dentist() *Business {
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.Kind == dentistKind && !bz.Shut {
			return bz
		}
	}
	return nil
}

// scaredOfDentist is a townsperson's own, for life. Those who work there got
// over it.
func (b *Town) scaredOfDentist(id string) bool {
	return id != b.playerID() && !b.isChild(id) && !b.employedAt(b.dentist(), id) && seededSample(b.Seed, "teeth/scared/"+id, 0)%uint64(b.number(toothScared)) == 0
}

func (e SpatialEntity) toothache() bool { return e.ToothSince > 0 && !e.Dead }

// checkedLately reports whether a check-up is still doing its good.
func (b *Town) checkedLately(id string, e SpatialEntity, day int64) bool {
	return e.TeethDay > 0 && day < e.TeethDay+b.minutesOf(id, toothChecked)
}

// dentistHere is the dentist's somebody is in, open and staffed.
func (b *Town) dentistHere(id string) *Business {
	e := b.Entities[id]
	bz := b.businessAt(e.Placement.Cell)
	if bz == nil || bz.Kind != dentistKind || b.isChild(id) || !e.aware() || b.employedAt(bz, id) || !b.shopOpen(bz, b.now) || !b.staffedNow(bz) {
		return nil
	}
	return bz
}

func (b *Town) checkUpPrice() int64 {
	if !b.hasMoney() {
		return 0
	}
	return b.coins(checkUpCosts)
}

func (b *Town) canSeeDentist(id string) bool {
	e := b.Entities[id]
	return b.dentistHere(id) != nil && (e.toothache() || !b.checkedLately(id, e, townDay(b.now)) && e.Money >= b.checkUpPrice())
}

// planDentist is seeing the dentist, for a toothache or a check-up.
func (b *Town) planDentist(id string, e SpatialEntity) (spatialEffect, *actionFailure) {
	bz := b.dentistHere(id)
	if bz == nil {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-tooth-shut", "You can do that at the dentist's, while it's open.")
	}
	price := b.checkUpPrice()
	vars := map[string]string{"price": b.amount(price), "money": b.amount(e.Money)}
	what, line, fallback := toothCheck, "tooth-check", "“All sound,” says the dentist, after a long quiet look. That's {price}, and it's good to know."
	switch {
	case e.toothache():
		what, line, fallback, price = toothMended, "tooth-mended", "It's over sooner than you'd thought. The ache's gone, and there's a numb place where it was. There's nothing to pay.", 0
	case b.checkedLately(id, e, townDay(b.now)):
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-tooth-fine", "You've had a check-up not long ago, and nothing aches.")
	case e.Money < price:
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase("fail-tooth-dear", "A check-up is {price}, and you have only {money}.", vars)}
	case price == 0:
		line, fallback = "tooth-check-free", "“All sound,” says the dentist, after a long quiet look. It's good to know."
	}
	payload := EventPayload{Body: what, Shop: bz.FloorID, Delta: price}
	if t := e.OutTogether; t != nil && t.Topic == toothTrip && b.Entities[t.Other].Placement.Cell.FloorID == bz.FloorID {
		payload.Target = t.Other // Who came along.
	}
	e.ToothSince, e.TeethDay = 0, townDay(b.now)
	e.BusyWith, e.BusyUntil = ActionDentist, b.now+b.minutesOf(id, toothTakes)-1
	return spatialEffect{kind: dentistSeen, payload: payload, entityID: id, entity: e, message: b.fillPhrase(line, fallback, vars)}, nil
}

// sawDentist is what a visit leaves: the money moved, a small lift, and the
// two who went together closer (notebook.go).
func (b *Town) sawDentist(event Event, e *SpatialEntity) {
	id, bz := event.ActorID, b.businessOn(event.Payload.Shop)
	if price := event.Payload.Delta; price > 0 && bz != nil && e.Money >= price {
		e.Money -= price
		b.takeSale(bz, price) // taxes.go
		b.keepPokerPurse(id, -price)
	}
	b.gladden(id, e)
	if other := event.Payload.Target; other != "" {
		b.Entities[id] = *e
		b.finishTrip(id, other, true) // shared_trip.go
		*e = b.Entities[id]
	}
}

// canGoAlong reports whether somebody could offer to go to the dentist's with
// this person now.
func (b *Town) canGoAlong(id, other string) bool {
	e, bz := b.Entities[other], b.dentist()
	return bz != nil && id != other && e.toothache() && b.scaredOfDentist(other) && e.ToothAsked != townDay(b.now) && !b.isChild(id) && !b.employedAt(bz, id) &&
		b.knowsForTalk(id, other) && b.shopOpen(bz, b.now) && b.shopOpen(bz, b.now+leastLeft) && b.freeToGoAlong(id) && b.freeForTrip(other)
}

// freeToGoAlong is freeForTrip, except that a player with work later today may
// still offer: when they go in is up to them.
func (b *Town) freeToGoAlong(id string) bool {
	if id != b.playerID() {
		return b.freeForTrip(id)
	}
	e := b.Entities[id]
	return e.WalkWith == nil && e.aware() && !e.Dead && e.HeldUntil == 0 && !b.onShift(id) && (e.OutTogether == nil || e.OutTogether.Until <= b.now)
}

// planGoAlong is offering to go with them: they say yes or no by a check.
func (b *Town) planGoAlong(id string, actor SpatialEntity, other string) (spatialEffect, *actionFailure) {
	vars := map[string]string{"name": b.theName(other), "Name": capitalize(b.theName(other))}
	if !b.canGoAlong(id, other) {
		line, fallback := "fail-tooth-along", "{Name} doesn't need anybody to go to the dentist's with them just now."
		if e := b.Entities[other]; e.toothache() && e.ToothAsked == townDay(b.now) {
			line, fallback = "fail-tooth-asked", "{Name} has been asked once today. Try tomorrow."
		}
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, vars)}
	}
	if !b.letsAlong(id, other) {
		return spatialEffect{kind: dentistDeclined, payload: EventPayload{Target: other}, entityID: id, entity: actor,
			message: b.fillPhrase("tooth-company-no", "“It's nothing,” says {name}, holding it. “It'll go off by itself.”", vars)}, nil
	}
	return spatialEffect{kind: dentistTogether, payload: EventPayload{Target: other}, entityID: id, entity: actor,
		message: b.fillPhrase("tooth-company-yes", "“Would you? Right,” says {name}. “Now, then, before I think about it.” You'll meet at the dentist's.", vars)}, nil
}

func (b *Town) letsAlong(id, other string) bool {
	friend := 0
	if b.likes(other, id) {
		friend = alongFriend
	}
	return b.check("teeth/along/"+other+"/"+id, uint64(townDay(b.now)), alongAt, modifier(b.charmNow(b.Entities[id])), friend)
}

// wentAlong puts the two on their way (notebook.go).
func (b *Town) wentAlong(event Event, e *SpatialEntity) {
	id, other := event.ActorID, event.Payload.Target
	b.Entities[id] = *e
	them := b.Entities[other]
	them.ToothAsked = townDay(event.Tick)
	b.Entities[other] = them
	if event.Kind == dentistTogether {
		b.toDentistTogether(id, other, event.Tick)
	}
	*e = b.Entities[id]
}

func (b *Town) toDentistTogether(id, scared string, tick int64) {
	bz := b.dentist()
	if bz == nil {
		return
	}
	until := tick + int64(b.rangeFor("meet/wait/"+scared+"/"+id, tripStayMin, tripStayMax))
	for _, p := range [][2]string{{id, scared}, {scared, id}} {
		e := b.Entities[p[0]]
		e.OutTogether = &SharedTrip{Other: p[1], Place: bz.FloorID, Topic: toothTrip, Inside: true, Until: until}
		b.Entities[p[0]] = e
	}
}

// toothTripTurn is a townsperson at the dentist's with somebody: the one with
// the tooth goes in once the other's there, and the other waits
// (sharedTripTurn has walked them there).
func (b *Town) toothTripTurn(id string, e SpatialEntity, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	t := e.OutTogether
	if e.toothache() && b.Entities[t.Other].Placement.Cell.FloorID == t.Place && b.canSeeDentist(id) {
		effect := act(Proposal{Action: ActionDentist})
		return effect, true
	}
	return spatialEffect{}, true
}

// dentistErrand is the dentist's, as where somebody goes today: with an ache,
// once they've stopped putting it off, or for a check-up that's due.
func (b *Town) dentistErrand(id string, tick int64) string {
	bz, e, day := b.dentist(), b.Entities[id], townDay(tick)
	if bz == nil || id == b.playerID() || b.isChild(id) || b.employedAt(bz, id) || !b.shopOpen(bz, tick) || !b.shopOpen(bz, tick+leastLeft) || !b.dentistDue(id, e, day) {
		return ""
	}
	if !e.toothache() && e.Money-b.checkUpPrice() < b.moneyKeptBack(id) {
		return ""
	}
	return bz.FloorID
}

func (b *Town) dentistDue(id string, e SpatialEntity, day int64) bool {
	scared := b.scaredOfDentist(id)
	if e.toothache() {
		return !scared || day >= townDay(e.ToothSince)+b.minutesOf(id, toothBrave)
	}
	return !scared && !b.checkedLately(id, e, day) && day >= b.minutesOf(id, toothChecked) // Everybody's first on a day of their own.
}

// dentistTurn is a townsperson there by themselves.
func (b *Town) dentistTurn(id, place string, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	bz := b.dentistHere(id)
	if bz == nil || bz.FloorID != place || !b.dentistDue(id, b.Entities[id], townDay(b.now)) || !b.canSeeDentist(id) {
		return spatialEffect{}, false
	}
	effect := act(Proposal{Action: ActionDentist})
	return effect, effect.kind != ""
}

// toothRounds is everybody's teeth, each minute: whose starts to ache, and
// scared people asking a friend to go along (changes.go).
func (b *Town) toothRounds(tick int64) {
	saved := b.now
	b.now = tick
	defer func() { b.now = saved }()
	bz, day, minute := b.dentist(), townDay(tick), b.ClockMinute(tick)
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if b.isChild(id) || e.Dead {
			continue
		}
		switch {
		case bz == nil:
			if e.ToothSince > 0 {
				e.ToothSince = 0 // Nobody to see to it: it goes off by itself.
				b.Entities[id] = e
			}
		case !e.toothache():
			if minute != int64(b.numberOf(fmt.Sprintf("%s/%d", id, day), toothMinute)) || !e.aware() {
				continue
			}
			outOf := uint64(b.numberOf(id, toothAcheIn))
			if b.checkedLately(id, e, day) {
				outOf *= checkedFactor
			}
			if b.chance("teeth/ache/"+id, uint64(day), outOf, 1) {
				e.ToothSince = tick
				b.Entities[id] = e
			}
		case id != b.playerID() && e.ToothAsked != day && minute == int64(b.numberOf(fmt.Sprintf("%s/%d", id, day), toothCompany)) && b.scaredOfDentist(id):
			friend := b.goesAlongWith(id)
			if friend == "" {
				continue
			}
			e.ToothAsked = day
			b.Entities[id] = e
			if b.letsAlong(friend, id) {
				b.toDentistTogether(friend, id, tick)
			}
		}
	}
}

// goesAlongWith is the friend a scared townsperson could have along today:
// whoever they like best who likes them, and is free.
func (b *Town) goesAlongWith(id string) string {
	best, most := "", 0
	for _, other := range b.sortedActors() {
		if fond := b.Entities[id].Affection[other]; other != b.playerID() && fond > most && b.likes(id, other) && b.likes(other, id) && b.canGoAlong(other, id) {
			best, most = other, fond
		}
	}
	return best
}

// startingTeeth gives a few scared people one they've been putting off, and
// everybody else a check-up at some time before the story starts.
func (b *Town) startingTeeth() {
	if b.dentist() == nil {
		return
	}
	for _, id := range b.sortedActors() {
		if e := b.Entities[id]; b.scaredOfDentist(id) && !e.Dead && seededSample(b.Seed, "teeth/start/"+id, 0)%uint64(b.number(toothPutOffIn)) == 0 {
			e.ToothSince = 1
			b.Entities[id] = e
		}
	}
}

// chewed is eating with a toothache: a low moment, once a day (eating.go).
func (b *Town) chewed(id string, e *SpatialEntity, tick int64) {
	if day := townDay(tick); e.toothache() && e.ToothFelt != day {
		e.ToothFelt = day
		b.moveMood(id, e, -1)
	}
}

func (b *Town) chewLine(id string) string {
	if !b.Entities[id].toothache() {
		return ""
	}
	return " " + b.phrase("tooth-chew", "You keep it all to the one side.")
}

// toothLines is what somebody notices of their own teeth, and of the price.
func (b *Town) toothLines(id string, tick int64) []string {
	e := b.Entities[id]
	var lines []string
	if e.toothache() {
		lines = append(lines, b.phrase("tooth-aches", "One of your teeth aches."))
	}
	if bz := b.businessAt(e.Placement.Cell); bz != nil && bz.Kind == dentistKind && b.shopOpen(bz, tick) && b.hasMoney() {
		lines = append(lines, b.fillPhrase("tooth-open", "A card on the desk says a check-up is {price}, and that nobody pays to be out of pain.", map[string]string{"price": b.amount(b.checkUpPrice())}))
	}
	if t := e.OutTogether; t != nil && t.Topic == toothTrip && tick < t.Until && b.Entities[t.Other].toothache() {
		lines = append(lines, b.fillPhrase("tooth-company-wait", "You're going to the dentist's with {name}.", map[string]string{"name": b.theName(t.Other)}))
	}
	return lines
}

// toothTold is what's just changed for them (coordinator.go).
func (b *Town) toothTold(before *Town, id string) string {
	was, is := before.Entities[id], b.Entities[id]
	if is.toothache() && !was.toothache() {
		return b.phrase("tooth-starts", "One of your teeth has started to ache. The dentist's will see to it, and there's nothing to pay.")
	}
	if t := was.OutTogether; t != nil && t.Topic == toothTrip && is.OutTogether == nil && before.Entities[t.Other].toothache() && !b.Entities[t.Other].toothache() {
		return b.fillPhrase("tooth-together", "{Name} comes out with half a smile, the half that works. “Thanks for coming.”", map[string]string{"Name": capitalize(b.theName(t.Other)), "name": b.theName(t.Other)})
	}
	return ""
}

// toothLook is what anyone can see of it (examine.go).
func (b *Town) toothLook(id string) string {
	if !b.Entities[id].toothache() || id == b.playerID() {
		return ""
	}
	vars := map[string]string{"Name": capitalize(b.theName(id)), "name": b.theName(id)}
	if b.scaredOfDentist(id) {
		return b.fillPhrase("tooth-look-scared", "{Name} has a hand to one cheek, and takes it away when anyone looks. Somebody's putting off the dentist's.", vars)
	}
	return b.fillPhrase("tooth-look", "{Name} has a hand to one cheek.", vars)
}

func (b *Town) validTeeth(id string, e SpatialEntity) error {
	if marks := []int64{e.Disturbed, e.ToothSince, e.ToothFelt, e.ToothAsked, e.TeethDay}; slices.Min(marks) < 0 || e.Kind != Actor && slices.Max(marks) > 0 {
		return fmt.Errorf("invalid teeth for %q", id)
	}
	return nil
}
