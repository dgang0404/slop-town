// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"fmt"
	"slices"
)

// Protection rackets, with the brawler's pack (owner, 22 December 2026;
// docs/plans/mods.md, "A brawler's pack"). A gang takes money from the shops
// round its turf, for nothing happening to them.
//
//   - Leaning. Once a week, one of the gang goes in while the shop's open and
//     asks whoever's serving. They pay out of the till, or they refuse: a
//     check of who's asking against how firm they stand.
//   - Refused, whoever asked may smash the place up there and then: stock off
//     the shelves and broken. That's a matter for the law, as a blow would be,
//     and the next time it's harder to say no.
//   - Paid, whoever paid thinks the worse of them, and now and then tells the
//     law anyway.
//   - The takings. Half is the one's who fetched it; the rest is shared by
//     those of the gang who are at their place together that evening.
//
// The player can do any of it as one of a gang, and be asked for the money
// when it's them serving: pay up, or refuse.
const (
	ActionLean  ActionKind = "lean"
	ActionPayUp ActionKind = "pay_up"
	ActionSmash ActionKind = "smash"

	leanPaid, leanRefused, leanAsked = "paid", "refused", "asked"

	racketWeek  = 7  // Days between one asking and the next.
	smashMost   = 3  // Things broken at a go.
	racketStays = 15 // Minutes, at most, someone stays about after asking.
	smashedAdd  = 3  // What having been smashed up before adds to the next asking.
)

// Seeded: each draws its own (seeded_number.go).
var (
	leansOn     = seededNumber{"leans on", 1, 3}       // Shops a gang takes money from.
	standsFirm  = seededNumber{"stands firm", 7, 13}   // What asking has to beat, before who's serving.
	racketShare = seededNumber{"racket share", 6, 14}  // Out of a hundred of the till, each week.
	racketWaits = seededNumber{"racket waits", 3, 6}   // Minutes the player has to answer.
	tellsAnyway = seededNumber{"tells anyway", 12, 16} // What someone who's paid has to beat to go to the law.
)

// Racket is how a shop stands with the gang whose ground it's on.
type Racket struct {
	Day     int64  `json:",omitempty"` // The last day they were asked,
	Tick    int64  `json:",omitempty"` // when,
	By      string `json:",omitempty"` // by whom,
	Refused bool   `json:",omitempty"` // and whether they said no.
	Smashed int64  `json:",omitempty"` // The last day the place was smashed up.
}

// Demand is money the player has been asked for, serving in a shop.
type Demand struct {
	By, Floor string
	Sum       int64
	Tick      int64 // When it was asked,
	Until     int64 // and when no answer is a no.
}

// patch is the shops a gang takes money from: the nearest to its place, each
// shop the business of whichever gang is nearest.
func (b *Town) patch(g int) []string {
	turf := b.businessOn(b.Gangs[g].Turf)
	if turf == nil {
		return nil
	}
	far := func(turf, shop *Business) int {
		if turf == nil || turf.Outside.FloorID != shop.Outside.FloorID {
			return 1 << 20
		}
		return chebyshev(turf.Outside, shop.Outside)
	}
	var shops []*Business
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if b.notShop(bz) || bz.Shut || far(turf, bz) >= 1<<20 || slices.ContainsFunc(b.Gangs, func(o Gang) bool {
			return o.Turf == bz.FloorID || o.Turf != turf.FloorID && far(b.businessOn(o.Turf), bz) < far(turf, bz)
		}) || slices.ContainsFunc(staffOf(bz), func(id string) bool { return b.gangOf(id) == g }) {
			continue
		}
		shops = append(shops, bz)
	}
	slices.SortStableFunc(shops, func(x, y *Business) int { return cmp.Compare(far(turf, x), far(turf, y)) })
	var floors []string
	for _, bz := range shops[:min(len(shops), b.numberOf(turf.FloorID, leansOn))] {
		floors = append(floors, bz.FloorID)
	}
	return floors
}

// atTheCounter is who's serving in a shop, its keeper before anyone, or "".
func (b *Town) atTheCounter(bz *Business) string {
	if b.serves(bz, bz.Worker, b.now) {
		return bz.Worker
	}
	for _, id := range b.peopleOn(bz.FloorID) {
		if b.serves(bz, id, b.now) {
			return id
		}
	}
	return ""
}

// racketSum is what a shop's asked for.
func (b *Town) racketSum(bz *Business) int64 {
	return max(0, bz.Money) * int64(b.numberOf(bz.FloorID, racketShare)) / 100
}

// setRacket and setTill replace the businesses, not changing them in place,
// since a turn that's refused must leave no trace.
func (b *Town) setRacket(floor string, r Racket) {
	b.Businesses = slices.Clone(b.Businesses)
	b.businessOn(floor).Racket = r
}

func (b *Town) fromTill(floor string, sum int64) int64 {
	b.Businesses = slices.Clone(b.Businesses)
	bz := b.businessOn(floor)
	sum = min(sum, max(0, bz.Money))
	bz.Money -= sum
	return sum
}

// canLean reports whether someone could ask a person for their shop's money.
func (b *Town) canLean(id, target string) bool {
	g, bz := b.gangOf(id), b.businessAt(b.Entities[id].Placement.Cell)
	return b.brawls() && g >= 0 && bz != nil && id != target && b.openAt(bz, b.now) && b.atTheCounter(bz) == target && slices.Contains(b.patch(g), bz.FloorID) &&
		(bz.Racket.Day == 0 || townDay(b.now)-bz.Racket.Day >= racketWeek) && b.racketSum(bz) > 0 && !b.isChild(target)
}

func (b *Town) planLean(view Observation, actor SpatialEntity, target string) (spatialEffect, *actionFailure) {
	id := view.ObserverID
	if !b.brawls() {
		return spatialEffect{}, b.invalidRequest("fail-unknown-action", "Unknown spatial action.")
	}
	vars := map[string]string{"Name": capitalize(b.theName(target)), "name": b.theName(target)}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", fillVars(b.packLine(line, fallback), vars)}
	}
	g, bz := b.gangOf(id), b.businessAt(actor.Placement.Cell)
	switch {
	case g < 0:
		return no("fail-lean-alone", "You'd need a few people behind you for that to mean anything.")
	case target == id || b.Entities[target].Kind != Actor || bz == nil || b.atTheCounter(bz) != target:
		return no("fail-lean-who", "Ask whoever's serving in a shop.")
	case !b.openAt(bz, b.now):
		return no("fail-lean-shut", "They're shut.")
	case !slices.Contains(b.patch(g), bz.FloorID):
		return no("fail-lean-patch", "This place isn't one your lot takes money from.")
	case bz.Racket.Day != 0 && townDay(b.now)-bz.Racket.Day < racketWeek:
		return no("fail-lean-soon", "They've been asked this week.")
	case !inReach(actor.Placement.Cell, b.Entities[target].Placement.Cell):
		return spatialEffect{}, b.walkOverFirst(view, target)
	case !b.canLean(id, target):
		return no("fail-lean-empty", "There's nothing in the till worth asking for.")
	}
	sum := b.racketSum(bz)
	vars["amount"] = b.amount(sum)
	payload := EventPayload{Target: target, Shop: bz.FloorID, Value: uint64(sum), Destination: actor.Placement.Cell}
	if target == b.playerID() {
		payload.Body = leanAsked
		return spatialEffect{kind: "shop_leaned_on", payload: payload, entityID: id, entity: actor}, nil
	}
	them := b.Entities[target]
	before := 0
	if bz.Racket.Smashed > 0 {
		before = smashedAdd
	}
	payload.Body = leanRefused
	message := fillVars(b.packLine("brawl-lean-no", "“It'd be a shame if anything happened,” you say. {Name} looks at the door, and then at you. “Out.”"), vars)
	if b.check("lean/"+id+"/"+target, uint64(b.now), b.numberOf(bz.FloorID, standsFirm)+modifier(them.Strength), modifier(b.strengthNow(actor)), actor.Fighting/2, modifier(them.Careful), before) {
		payload.Body = leanPaid
		message = fillVars(b.packLine("brawl-lean-yes", "“It'd be a shame if anything happened,” you say. {Name} opens the till without a word, and counts out {amount}."), vars)
	}
	return spatialEffect{kind: "shop_leaned_on", payload: payload, entityID: id, entity: actor, message: message}, nil
}

// planAnswer is the player paying up or refusing.
func (b *Town) planAnswer(id string, actor SpatialEntity, pays bool) (spatialEffect, *actionFailure) {
	d := actor.Demand
	if !b.brawls() || d == nil {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine("fail-pay-up", "Nobody's asking you for money.")}
	}
	vars := map[string]string{"Name": capitalize(b.theName(d.By)), "amount": b.amount(d.Sum)}
	payload := EventPayload{Target: d.By, Shop: d.Floor, Value: uint64(d.Sum), Destination: actor.Placement.Cell, Body: leanRefused}
	message := fillVars(b.packLine("brawl-answer-no", "You say no, and that they know where the door is. {Name} takes a good look round before moving."), vars)
	if pays {
		payload.Body = leanPaid
		message = fillVars(b.packLine("brawl-answer-yes", "You open the till, and count out {amount}. {Name} says it's a pleasure, and it isn't."), vars)
	}
	actor.Demand = nil
	return spatialEffect{kind: "demand_answered", payload: payload, entityID: id, entity: actor, message: message}, nil
}

// canSmash reports whether someone's in a shop that has just told their gang no.
func (b *Town) canSmash(id string) bool {
	bz := b.businessAt(b.Entities[id].Placement.Cell)
	return b.brawls() && bz != nil && b.gangOf(id) >= 0 && bz.Racket.By != "" && b.gangOf(bz.Racket.By) == b.gangOf(id) && bz.Racket.Refused &&
		bz.Racket.Day == townDay(b.now) && bz.Racket.Smashed != townDay(b.now) && len(b.breakables(bz)) > 0
}

// breakables is what there is on a shop's shelves to break.
func (b *Town) breakables(bz *Business) (all []string) {
	for _, id := range b.sortedWares(bz) {
		if len(all) < smashMost {
			all = append(all, id)
		}
	}
	return all
}

func (b *Town) sortedWares(bz *Business) (all []string) {
	for _, ids := range b.stockOf(bz) {
		all = append(all, ids...)
	}
	slices.Sort(all)
	return all
}

func (b *Town) planSmash(id string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	if !b.canSmash(id) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine("fail-smash", "There's no call for that here.")}
	}
	bz := b.businessAt(actor.Placement.Cell)
	return spatialEffect{kind: "shop_smashed", payload: EventPayload{Shop: bz.FloorID, Target: b.atTheCounter(bz), Destination: actor.Placement.Cell}, entityID: id, entity: actor,
		message: b.packLine("brawl-smash", "You sweep a shelf clear with one arm. It makes a good deal of noise.")}, nil
}

// leaned is any of it, on the town.
func (b *Town) leaned(event Event) {
	floor, who := event.Payload.Shop, event.ActorID
	bz := b.businessOn(floor)
	if bz == nil {
		return
	}
	if event.Kind == "shop_leaned_on" || event.Kind == "shop_smashed" { // Everyone in there sees it (crime_talk.go).
		what, keeper := SightDemand, event.Payload.Target
		if event.Kind == "shop_smashed" {
			what, keeper = SightSmash, cmp.Or(keeper, bz.Worker)
		}
		for _, id := range b.sortedActors() {
			if keeper != "" && keeper != who && b.Entities[id].aware() && b.Entities[id].Placement.Cell.FloorID == floor {
				b.sawCrime(id, event, keeper, what)
			}
		}
	}
	switch event.Kind {
	case "shop_leaned_on":
		r := bz.Racket
		r.Day, r.Tick, r.By, r.Refused = townDay(event.Tick), event.Tick, who, false
		b.setRacket(floor, r)
		if event.Payload.Body == leanAsked {
			them := b.Entities[event.Payload.Target]
			them.Demand = &Demand{By: who, Floor: floor, Sum: int64(event.Payload.Value), Tick: event.Tick, Until: event.Tick + b.minutesOf(who, racketWaits)}
			b.Entities[event.Payload.Target] = them
			return
		}
		b.demandSettled(who, event.Payload.Target, floor, int64(event.Payload.Value), event.Payload.Body == leanPaid, event)
	case "demand_answered":
		b.demandSettled(event.Payload.Target, who, floor, int64(event.Payload.Value), event.Payload.Body == leanPaid, event)
	case "shop_smashed":
		r := bz.Racket
		r.Smashed = townDay(event.Tick)
		for _, id := range b.breakables(bz) {
			b.makeGone(id)
		}
		b.setRacket(floor, r)
		e := b.Entities[who]
		e.WrongAt = event.Tick
		b.Entities[who] = e
		keeper := bz.Worker
		b.trustLess(keeper, who, 3)
		b.coolTo(keeper, who)
		b.Fights = append(slices.Clip(b.Fights), Fight{Attacker: who, Victim: keeper, At: event.Payload.Destination, Tick: event.Tick, Harm: 1})
		for _, id := range b.sortedActors() {
			if id != who && !b.sameGang(id, who) && b.Entities[id].aware() && b.Entities[id].Placement.Cell.FloorID == floor {
				b.reactToFight(id, who, keeper, event.Tick)
			}
		}
	}
}

// demandSettled is the money changing hands, or not.
func (b *Town) demandSettled(by, served, floor string, sum int64, paid bool, event Event) {
	b.trustLess(served, by, 1)
	b.coolTo(served, by)
	bz, g := b.businessOn(floor), b.gangOf(by)
	if !paid || g < 0 {
		r := bz.Racket
		r.Refused = true
		b.setRacket(floor, r)
		return
	}
	sum = b.fromTill(floor, sum)
	e := b.Entities[by]
	e.Money += sum - sum/2
	e.WrongAt = event.Tick
	b.Entities[by] = e
	b.Gangs = slices.Clone(b.Gangs)
	b.Gangs[g].Pot += sum / 2
	them := b.Entities[served]
	if served != b.playerID() && b.check("tells-anyway/"+served, uint64(event.Tick), b.numberOf(served, tellsAnyway), modifier(them.Careful), modifier(them.Outgoing)) {
		b.Fights = append(slices.Clip(b.Fights), Fight{Attacker: by, Victim: served, At: event.Payload.Destination, Tick: event.Tick, Harm: 1})
		b.fetchLaw(event.Payload.Destination, served, event.Tick)
	}
}

// shareOut is each gang's takings shared, once two of them or more are at their
// place of an evening. An answer the player never gave is a no.
func (b *Town) shareOut(tick int64) {
	if !b.brawls() {
		return
	}
	if p := b.playerID(); b.Entities[p].Demand != nil {
		e := b.Entities[p]
		d := *e.Demand
		if bz := b.businessAt(e.Placement.Cell); tick >= d.Until || bz == nil || bz.FloorID != d.Floor || b.businessAt(b.Entities[d.By].Placement.Cell) != bz {
			e.Demand = nil
			b.Entities[p] = e
			b.demandSettled(d.By, p, d.Floor, d.Sum, false, Event{Tick: tick})
		}
	}
	if b.ClockMinute(tick) < tripFrom {
		return
	}
	for i := range b.Gangs {
		g := b.Gangs[i]
		var there []string
		for _, id := range g.Members {
			if e := b.Entities[id]; e.aware() && b.onTurf(g, e.Placement.Cell) {
				there = append(there, id)
			}
		}
		if len(there) < 2 || g.Pot < int64(len(there)) {
			continue
		}
		each := g.Pot / int64(len(there))
		for _, id := range there {
			e := b.Entities[id]
			e.Money += each
			b.Entities[id] = e
		}
		b.Gangs = slices.Clone(b.Gangs)
		b.Gangs[i].Pot -= each * int64(len(there))
		b.Gangs[i].Shared, b.Gangs[i].Each = tick, each
	}
}

// racketTold is what the player hears of it, this minute: being asked for the
// money, or their share of it.
func (b *Town) racketTold(id string, tick int64) string {
	if d := b.Entities[id].Demand; d != nil && d.Tick == tick {
		return fillVars(b.packLine("brawl-lean-you", "{Name} leans on the counter. “Nice place. {amount} a week, and it stays nice.” You could pay up, or refuse."),
			map[string]string{"Name": capitalize(b.theName(d.By)), "amount": b.amount(d.Sum)})
	}
	if g := b.gangOf(id); g >= 0 && b.Gangs[g].Shared == tick && b.onTurf(b.Gangs[g], b.Entities[id].Placement.Cell) {
		return fillVars(b.packLine("brawl-share", "The week's takings go round the table. Yours is {amount}."), map[string]string{"amount": b.amount(b.Gangs[g].Each)})
	}
	return ""
}

// leanedTold is a shop leaned on, or smashed up, in front of the player.
func (b *Town) leanedTold(viewer string, sees bool, e Event) string {
	if e.ActorID == viewer || !sees {
		return ""
	}
	vars := map[string]string{"Name": capitalize(b.theName(e.ActorID)), "whom": b.theName(e.Payload.Target)}
	switch {
	case e.Kind == "shop_smashed":
		return fillVars(b.packLine("brawl-smash-seen", "{Name} sweeps a shelf clear with one arm. Things break."), vars)
	case e.Kind == "shop_leaned_on" && e.Payload.Body == leanPaid:
		return fillVars(b.packLine("brawl-lean-seen-yes", "{Name} says something quiet to {whom}, who opens the till without a word."), vars)
	case e.Kind == "shop_leaned_on" && e.Payload.Body == leanRefused:
		return fillVars(b.packLine("brawl-lean-seen-no", "{Name} says something quiet to {whom}, who says “Out,” and means it."), vars)
	}
	return ""
}

// collects is the shop someone goes to today for their gang, or "".
func (b *Town) collects(id string, day int64) string {
	g := b.gangOf(id)
	if g < 0 {
		return ""
	}
	for _, floor := range b.patch(g) {
		bz := b.businessOn(floor)
		if (day+int64(b.rangeFor("racket/day/"+floor, 0, racketWeek-1)))%racketWeek != 0 || bz.Racket.Day != 0 && day-bz.Racket.Day < racketWeek {
			continue
		}
		var could []string
		for _, m := range b.Gangs[g].Members {
			if m != b.playerID() && b.Entities[m].aware() && b.Entities[m].HeldUntil == 0 {
				could = append(could, m)
			}
		}
		// Somebody with the day to themselves, if any of them has: one at their
		// own work all day would never get round to it.
		if off := slices.DeleteFunc(slices.Clone(could), func(m string) bool { return b.shiftThatDay(m, day) }); len(off) > 0 {
			could = off
		}
		slices.Sort(could)
		if len(could) > 0 && could[seededSample(b.Seed, "racket/who/"+floor, uint64(day))%uint64(len(could))] == id {
			return floor
		}
	}
	return ""
}

// shiftThatDay reports whether someone has a shift that day.
func (b *Town) shiftThatDay(id string, day int64) bool {
	_, _, _, _, ok := b.workShiftOf(id)
	return ok && !b.offWork(id, day)
}

// racketTurn is one of a gang going for the week's money.
func (b *Town) racketTurn(id string, e SpatialEntity, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if !b.brawls() || b.gangOf(id) < 0 {
		return spatialEffect{}, false
	}
	done := func(p Proposal) (spatialEffect, bool) {
		effect := act(p)
		return effect, effect.kind != ""
	}
	at := e.Placement.Cell
	if bz := b.businessAt(at); bz != nil && bz.Racket.By == id && b.now-bz.Racket.Tick < racketStays { // Asked: the answer, and what comes of it.
		if d := b.Entities[b.playerID()].Demand; d != nil && d.By == id {
			return spatialEffect{}, true
		}
		if b.canSmash(id) && b.chance("smashes/"+id, uint64(townDay(b.now)), 30, int64(b.temper(id))) {
			return done(Proposal{Action: ActionSmash})
		}
		return done(Proposal{Action: ActionGoOut})
	}
	day, minute := townDay(b.now), b.ClockMinute(b.now)
	if minute >= tripFrom || minute%5 != 0 && b.businessAt(at) == nil && b.homeAt(at) != nil || e.HeldUntil != 0 || !b.freeForTrip(id) || b.underAttack(id) || b.grieving(id) {
		return spatialEffect{}, false
	}
	floor := b.collects(id, day)
	bz := b.businessOn(floor)
	if bz == nil || !b.openAt(bz, b.now) || b.atTheCounter(bz) == "" || b.racketSum(bz) <= 0 {
		return spatialEffect{}, false
	}
	if at.FloorID == floor {
		who := b.atTheCounter(bz)
		if b.canLean(id, who) && inReach(at, b.Entities[who].Placement.Cell) {
			return done(Proposal{Action: ActionLean, Args: ActionArgs{Target: who}})
		}
		next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return inReach(c, b.Entities[who].Placement.Cell) })
		if !ok {
			return spatialEffect{}, false
		}
		effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
		return effect, failure == nil
	}
	if b.homeAt(at) != nil || b.businessAt(at) != nil {
		return done(Proposal{Action: ActionGoOut})
	}
	return done(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: floor}})
}

func (b *Town) validRackets() error {
	for i := range b.Businesses {
		if r := b.Businesses[i].Racket; r != (Racket{}) && (!b.brawls() || r.Day < 1 || r.Tick < 0 || r.Smashed < 0 || r.By == "") {
			return fmt.Errorf("invalid racket at %q", b.Businesses[i].FloorID)
		}
	}
	for id, e := range b.Entities {
		if d := e.Demand; d != nil && (!b.brawls() || id != b.playerID() || d.Sum <= 0 || b.businessOn(d.Floor) == nil || b.Entities[d.By].Kind != Actor) {
			return fmt.Errorf("invalid demand on %q", id)
		}
	}
	return b.validTrade()
}
