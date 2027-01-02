// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// Out and about (docs/plans/procedural-towns.md, step 3). Each day the workplace
// is open, every townsperson goes out once to visit it: they come out of
// their front door, walk up the street and into the workplace, stay a while,
// then walk home and go in. When they set off and how long they stay come
// from the seed, a fresh draw for each person each day.
//
// They do it with the same commands the player has, “go out”, “go into the
// workplace” and “go home”, one step a minute, so the same rules hold: they open
// the workplace door on their way, see and hear what anyone there would, can be
// spoken to and keep a notebook of what they notice. A townsperson who misses
// the hour they meant to set off, or finds the workplace shut, stays home that
// day.
//
// Detail by distance (master design §4.1) costs little here: someone at home
// who isn't due out takes no turn at all.
const (
	outingEarliest = openingMinute + 30 // 7:30.
	outingLatest   = closingMinute - 90 // 16:30, the last time to set off.
	outingWindow   = 60                 // Minutes after the planned time when they can still set off.
	leastLeft      = 60                 // Minutes a place must still be open for anyone to set off for it.
)

// outingStart is the minute of the day this townsperson means to set off.
func (b *Town) outingStart(id string, day int64) int64 {
	if b.keepsTable(id) {
		return b.tableLeaves(id, day) // From the table, when they get up (cast_homes.go).
	}
	if _, end, _, ok := b.workShift(id); ok && !b.offWork(id, day) {
		return end // From work, when the shift ends (cast_homes.go).
	}
	if b.Entities[id].SecondOutDay == day {
		return b.secondOutStart(id, day) // The afternoon outing (days_off.go).
	}
	return outingEarliest + int64(seededSample(b.Seed, "outing/start/"+id, uint64(day))%uint64(outingLatest-outingEarliest+1))
}

// visitLength is how many minutes this townsperson stays in the workplace.
func (b *Town) visitLength(id string, day int64) int64 {
	return shortestVisit + int64(seededSample(b.Seed, "outing/stay/"+id, uint64(day))%uint64(longestVisit-shortestVisit+1))
}

// townsfolkTurn is one townsperson's move this minute, if they make one.
// A worker goes to work; anyone else spends their outing at the place the
// seed picked for the day.
func (b *Town) townsfolkTurn(scope Scope, id string, tick int64) spatialEffect {
	e := b.Entities[id]
	if !e.aware() || b.homeOf(id) == nil {
		return spatialEffect{}
	}
	day, minute := townDay(tick), b.ClockMinute(tick)
	act := func(p Proposal) spatialEffect {
		p.Scope = scope
		effect, failure := b.resolveSpatial(id, p)
		if failure != nil {
			return spatialEffect{}
		}
		return effect
	}
	if e.HeldUntil > 0 { // In the cell until their time is up (arrest.go).
		if tick >= e.HeldUntil {
			return act(Proposal{Action: ActionWait})
		}
		return spatialEffect{}
	}
	if effect, ok := b.answerCallout(id, e, tick, act); ok {
		return effect // To a shout for help (alarm.go).
	}
	if effect, ok := b.bearTurn(id, e, tick, act); ok {
		return effect // For the dead (laying_out.go).
	}
	if effect, ok := b.reactTurn(id, e, tick, act); ok {
		return effect // To a fight (fight.go).
	}
	// Only ordinary trips use travel magic. Emergency reactions above
	// have their own choices, including powers for escaping a fight.
	if b.spells() && e.WalkWith == nil && !e.Seated && !b.fightingHere(id) && b.outdoors(e.Placement.Cell) {
		ordinary := act
		act = func(p Proposal) spatialEffect {
			step := ordinary(p)
			if step.kind == "actor_moved" && step.yieldID == "" && (p.Action == ActionGoHome || p.Action == ActionGoInto) {
				if power, ok := b.travelPower(id, e, p); ok {
					if used := ordinary(power); used.kind == "magic_power" {
						return used
					}
				}
			}
			return step
		}
	}
	if effect, ok := b.glassesBack(id, e, act); ok {
		return effect // glasses.go
	}
	if effect, ok := b.lashOut(id, e, act); ok {
		return effect // building_parts.go
	}
	if effect, ok := b.burglarTurn(id, e, act); ok {
		return effect // brawl_burglars.go
	}
	e = b.Entities[id]
	if effect, ok := b.racketTurn(id, e, act); ok {
		return effect // brawl_rackets.go
	}
	e = b.Entities[id]
	if effect, ok := b.tradeTurn(id, e, act); ok {
		return effect // brawl_trade.go
	}
	e = b.Entities[id]
	if effect, ok := b.pocketTurn(id, e, act); ok {
		return effect // brawl_pockets.go
	}
	if effect, ok := b.roughTurn(id, e, act); ok {
		return effect // On a bad day (brawl_town.go).
	}
	e = b.Entities[id]
	if effect, ok := b.ringTurn(id, e, tick, act); ok {
		return effect // At the fights (brawl_ring.go).
	}
	e = b.Entities[id]
	if effect, ok := b.tailTurn(id, e); ok {
		return effect // Behind someone (brawl_tails.go).
	}
	if effect, ok := b.heldAnswerTurn(scope, id); ok {
		return effect // An answer held back a moment ago (held_answer.go).
	}
	if effect, ok := b.introBackTurn(scope, id, tick); ok {
		return effect // Their own name, in turn (intro_back.go).
	}
	if effect, ok := b.undertakingTurn(id); ok {
		return effect
	}
	if effect, ok := b.careTurn(id); ok {
		return effect
	}
	if effect, ok := b.yardTurn(id); ok {
		return effect
	}
	if effect, ok := b.drillTurn(id); ok {
		return effect
	}
	if effect, ok := b.nightRoomTurn(id, e, tick, act); ok {
		return effect // A room at the inn (night_rooms.go).
	}
	if effect, ok := b.settleAtHome(id, e, tick, act); ok {
		return effect // Down from the bedroom, or up to the flat (upstairs.go).
	}
	if effect, ok := b.breakfast(id, e, tick, act); ok {
		return effect // Breakfast at home first (meals.go).
	}
	if effect, ok := b.doseTurn(id, e, act); ok {
		return effect // A pack dose, by the same rules (heavy_drink.go).
	}
	if effect, ok := b.buildDayTurn(id, e, tick, act); ok {
		return effect // A neighbour's house to put up (building_day.go).
	}
	if effect, ok := b.ownBuildTurn(id, e, tick, act); ok {
		return effect // A house of their own to put up (building_own.go).
	}
	if effect, ok := b.extraTurn(id, tick, act); ok {
		return effect // A shed, a porch or a wall of their own (building_extras.go).
	}
	if effect, ok := b.ownMendTurn(id, e, tick, act); ok {
		return effect // Something at home to mend (building_neglect.go).
	}
	if effect, ok := b.ruinTurn(id, e, tick, act); ok {
		return effect // Their own workplace to put back up (building_ruin.go).
	}
	if effect, ok := b.showTurn(id, e, act); ok {
		return effect // A stage show, by the same rules (stage_show.go).
	}
	if effect, ok := b.bedtime(id, e, tick, act); ok {
		return effect // Home to bed, at their own time (night.go).
	}
	if effect, ok := b.formsTurn(id, e, tick, act); ok {
		return effect // The master's morning forms (master.go).
	}
	if effect, ok := b.studyBeforeShift(id, tick); ok {
		return effect
	}
	if effect, ok := b.exchangeTurn(id, tick); ok {
		return effect
	}
	if effect, ok := b.applicationTurn(id, e, tick); ok {
		return effect
	}
	if effect, ok := b.walkTurn(scope, id, e, tick, act); ok {
		return effect // Beside whoever they're walking with (walk_together.go).
	}
	if effect, ok := b.sharedTripTurn(id, e, tick, act); ok {
		return effect
	}
	if effect, ok := b.heartTurn(scope, id, e, tick, act); ok {
		return effect // To see someone they're drawn to (heart_call.go).
	}
	e = b.Entities[id]
	if effect, ok := b.gymTurn(id, e, tick, act); ok {
		return effect // At the gym (brawl_gym.go).
	}
	e = b.Entities[id]
	if effect, ok := b.turfTurn(id, e, tick, act); ok {
		return effect // With their gang (brawl_gangs.go).
	}
	e = b.Entities[id]
	if effect, ok := b.nightTrip(id, e, tick, act); ok {
		return effect // An evening out (night_places.go).
	}
	if effect, ok := b.eveningCompany(id, e, tick, act); ok {
		return effect
	}
	if effect, ok := b.benchTurn(id, e, tick); ok {
		return effect
	}
	if effect, ok := b.herbTurn(id, e, tick); ok {
		return effect
	}
	if effect, ok := b.giftTurn(id, e, tick); ok {
		return effect // A gift for the one it's for (shop_needs.go).
	}
	if effect, ok := b.giveFlowers(id, e, tick); ok {
		return effect
	}
	if effect, ok := b.gardenTurn(id, e, tick, act); ok {
		return effect
	}
	if effect, ok := b.plotShowTurn(id, e, tick, act); ok {
		return effect // At the allotment show (allotment_show.go).
	}
	e = b.Entities[id]
	if effect, ok := b.stallTurn(id, e, tick, act); ok {
		return effect // Selling what they've grown at the market (market_stall.go).
	}
	e = b.Entities[id]
	if effect, ok := b.plotTurn(id, e, tick, act); ok {
		return effect // At their plot on a free day (plots.go).
	}
	e = b.Entities[id]
	if effect, ok := b.petTurn(id, e, tick, act); ok {
		return effect
	}
	if effect, ok := b.bugDecision(id, e, tick, act); ok {
		return effect
	}
	if effect, ok := b.fieldVisit(id, e, tick); ok {
		if b.onField(id) {
			if hunt, ok := b.bugLookTurn(id, e, tick, act); ok {
				return hunt
			}
			if b.stopsForWildlife(id, e, tick) {
				return act(b.wildlifeAction(id, e, tick))
			}
		}
		return effect
	}
	if effect, ok := b.hobbyTrip(id, e, tick, act); ok {
		return effect // An evening out for a hobby (hobby_trip.go).
	}
	if effect, ok := b.strollTurn(id, e, tick, act); ok {
		return effect // A stop on a walk (stroll.go).
	}
	// Stepping away from the end of a walk to chat shouldn't send them
	// home before they can speak. Small talk checks the listener again.
	if e.SmallTalkWith != "" && e.SmallTalkWith == b.playerID() && tick-e.SmallTalkSince <= b.minutesOf(id, smallTalkGoOver) && tick < e.VisitUntil {
		return spatialEffect{}
	}
	at := e.Placement.Cell
	if effect, ok := b.fetchTurn(id, e, act); ok {
		return effect // Fetching a held-up delivery for a keeper (chain_helpers.go).
	}
	if effect, ok := b.lunchOutTurn(scope, id, e, tick, act); ok {
		return effect // Out for lunch, and back (lunch_out.go).
	}
	if effect, ok := b.publicServiceTurn(id, e, tick, act); ok {
		return effect // Community service (public_company.go).
	}
	e = b.Entities[id]
	if b.hasNeeds() && (!b.worksShifts(id) || b.offWork(id, day) || b.workDone(id, tick)) { // Or a day off (days_off.go), or after work.
		return b.neededOuting(scope, id, e, tick, act) // Chosen by need (needs.go).
	}
	if effect, ok := b.patrol(id, e, tick, act); ok {
		return effect // On the beat (law.go).
	}
	if effect, ok := b.deliveryTurn(id, e, act); ok {
		return effect // Carrying a delivery to another business (supply_chains.go).
	}
	if effect, ok := b.postieTurn(id, e, tick, act); ok {
		return effect // Walking the post round (post_walk.go).
	}
	place, start, until := b.outingPlan(id, day)
	there := b.inPlace(at, place) || at.FloorID == place && b.businessOn(place) != nil
	// A worker goes before opening; a visitor only while the place is open.
	canGo := b.placeOpen(place, tick) || until != 0 && tick < until
	switch {
	case b.hasGrief() && b.atHome(at) && b.homeAt(at) != b.homeOf(id):
		return act(Proposal{Action: ActionGoOut}) // In someone else's home: out, then on with the day (grief.go).
	case b.atHome(at):
		if e.VisitedDay < day && minute >= start && minute < start+outingWindow && canGo {
			return act(Proposal{Action: ActionGoOut})
		}
		if e.VisitedDay < day && until != 0 && minute >= start && tick < until {
			return act(Proposal{Action: ActionGoOut}) // Late for work, but going: a shop that opens before the story starts (staff.go).
		}
		if until != 0 && e.VisitedDay == day && tick < e.VisitUntil {
			return act(Proposal{Action: ActionGoOut}) // Called away from work, and back to it.
		}
		return spatialEffect{}
	case there && e.VisitedDay < day:
		// Arriving: a visitor stays a while from now; a worker until closing.
		e.VisitedDay, e.VisitUntil = day, tick+b.visitLength(id, day)
		if until != 0 {
			e.VisitUntil = until
		}
		b.Entities[id] = e
		return spatialEffect{}
	case there && tick < e.VisitUntil && canGo:
		if effect, ok := b.handToPost(id, e, act); ok {
			return effect // To their station (staff.go).
		}
		if effect, ok := b.workToPost(id, e, tick, act); ok {
			return effect // To their task's spot, or back to the door (place_work.go).
		}
		return spatialEffect{}
	case b.businessAt(at) != nil:
		return act(Proposal{Action: ActionGoOut}) // Out of the shop first, then home.
	case e.VisitedDay < day && canGo:
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: place}})
	case until != 0 && e.VisitedDay == day && tick < e.VisitUntil:
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: place}}) // Called away from work, and back to it.
	}
	return act(Proposal{Action: ActionGoHome})
}

// workDone reports whether a worker's shift is over for today: from then
// they go where need takes them, as anyone: one day for everyone who
// works (full-town clean-up, step 3, part 3).
func (b *Town) workDone(id string, tick int64) bool {
	_, _, _, closes, ok := b.workShiftOf(id)
	return ok && b.ClockMinute(tick) >= closes
}

// outingPlan is where this townsperson goes today, the minute they set off,
// and, for a worker, the last tick of their working day (0 for a visit).
func (b *Town) outingPlan(id string, day int64) (place string, start, until int64) {
	if place, door, opens, closes, ok := b.workShiftOf(id); ok { // A helper's or a hand's shift is half the day (staff.go).
		// Long enough before opening to walk there, and a few minutes more the seed picks.
		walk := int64(b.streetSteps(b.homeOf(id).Outside, door) + 2)
		start = opens - walk - 5 - int64(seededSample(b.Seed, "work/start/"+id, uint64(day))%uint64(workLead-10))
		closing := (day-1)*minutesPerDay + closes - dayStartMinute // The tick of closing time today.
		return place, start, closing
	}
	start = b.outingStart(id, day)
	places := []string{b.InteriorID}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		k := b.kindOf(bz)
		if start >= int64(k.Opens*60) && start+leastLeft < int64(k.Closes*60) && !b.notShop(bz) && !bz.Shut {
			if b.sexShop(bz) && !b.grownForToys(id) {
				continue // A child is left out of the sex shop.
			}
			places = append(places, bz.FloorID) // Nobody calls at the station for the company (law.go).
		}
	}
	if shop := b.toyShopWanted(id, start); shop != "" {
		return shop, start, 0
	}
	if len(places) > 1 {
		return places[seededSample(b.Seed, "outing/place/"+id, uint64(day))%uint64(len(places))], start, 0
	}
	return b.InteriorID, start, 0
}

// placeOpen reports whether the workplace or a business is open at this tick.
func (b *Town) placeOpen(place string, tick int64) bool {
	if bz := b.businessOn(place); bz != nil {
		return b.openAt(bz, tick)
	}
	return b.workplaceOpen(tick)
}

// advanceTownsfolk lets each townsperson take their turn, in order.
func (b *Town) advanceTownsfolk(primary Event, events []Event, heard []heardSound, clock *Timeline, listener string) ([]Event, []heardSound, error) {
	// Their moves are planned at this minute, as the player's are: opening
	// hours and locks depend on it.
	saved := b.now
	b.now = clock.Tick()
	defer func() { b.now = saved }()
	b.watchTails(clock.Tick())                             // brawl_tails.go
	b.watchArms(clock.Tick())                              // brawl_arms.go
	b.watchRing(clock.Tick())                              // brawl_ring.go
	b.missMoney(clock.Tick())                              // brawl_pockets.go
	b.watchHouses(clock.Tick())                            // brawl_burglars.go
	b.shareOut(clock.Tick())                               // brawl_rackets.go
	b.wakeUp(clock.Tick())                                 // Those whose night is over wake (night.go).
	events = b.advanceWalks(primary, events, clock.Tick()) // walk_together.go
	events = b.advanceRuns(primary, events, clock.Tick())  // running.go
	b.stopToTalk(primary, clock.Tick())                    // Someone spoken to stops a while (talk_pause.go).
	b.keepGreetings(clock.Tick())                          // Hello again only once apart a while (talk_acts.go).
	faces := b.noticeRegulars(primary.Scope, clock.Tick()) // Faces seen at the same place (regulars.go).
	b.noteWhoIsWhere(primary.Scope, clock.Tick())          // seen_where.go
	if clock.Tick() == 1 || townDay(clock.Tick()) != townDay(clock.Tick()-1) {
		b.fadeDrawn(clock.Tick())
		b.gangDay(townDay(clock.Tick())) // brawl_join.go
	}
	b.spendTimeTogether(clock.Tick())                          // trust_earned.go
	events, err := b.applyFaces(primary, events, clock, faces) // faces_met.go
	if err != nil {
		return nil, nil, err
	}

	events, err = b.applyHobbyMeetings(primary, events, clock)
	if err != nil {
		return nil, nil, err
	}
	events, err = b.applyPromises(primary, events, clock) // promises.go
	if err != nil {
		return nil, nil, err
	}
	events, err = b.applyRegularsNotice(primary, events, clock) // regulars_notice.go
	if err != nil {
		return nil, nil, err
	}
	before := len(events)
	events, err = b.applyOccasion(primary, events, clock) // hobby_show.go
	if err != nil {
		return nil, nil, err
	}
	events, err = b.applyFootball(primary, events, clock) // football.go
	if err != nil {
		return nil, nil, err
	}
	events, err = b.applyCricket(primary, events, clock) // cricket.go
	if err != nil {
		return nil, nil, err
	}
	events, err = b.advanceContests(primary, events, clock)
	if err != nil {
		return nil, nil, err
	}
	events, err = b.advanceDominoes(primary, events, clock) // dominoes.go
	if err != nil {
		return nil, nil, err
	}
	events, err = b.advanceBingo(primary, events, clock) // bingo.go
	if err != nil {
		return nil, nil, err
	}
	events, err = b.advanceCouncil(primary, events, clock) // council_meeting.go
	if err != nil {
		return nil, nil, err
	}
	events, err = b.advanceShiftMoments(primary, events, clock) // shift_moments.go
	if err != nil {
		return nil, nil, err
	}
	for _, action := range events[before:] {
		heard = b.soundsDuringAction(heard, primary, action)
	}
	if listener != "" && b.addressed(listener, events) {
		listener = ""
	}
	order := make([]string, 0, b.townsfolkCount())
	for n := 1; n <= b.townsfolkCount(); n++ {
		order = append(order, b.TownsfolkID(n))
	}
	for _, id := range b.turnOrder(order, clock.Tick()) {
		if id == primary.ActorID || b.Entities[id].away(clock.Tick()) {
			continue
		}
		if b.playingSport(id) != "" || b.inDominoes(id) {
			continue
		}
		effect, handled := b.mysteryTurn(primary.Scope, id, clock.Tick()) // The mystery comes first (crime.go).
		if !handled && b.Entities[id].PausedUntil > clock.Tick() {
			held, ok := b.heldAnswerTurn(primary.Scope, id)
			if !ok {
				held, ok = b.introBackTurn(primary.Scope, id, clock.Tick()) // Their own name, in turn (intro_back.go).
			}
			if !ok {
				if _, r, has := b.nightRoom(id); !has || r.With == "" {
					continue // Stopped to talk.
				}
			} else {
				effect, handled = held, true // Talking, and the answer they held comes now (held_answer.go).
			}
		}
		if !handled && b.waitsForAct(id, clock.Tick()) {
			continue // Waiting for tonight's act (stage_show.go).
		}
		if !handled {
			effect, handled = b.funeralTurn(primary.Scope, id, clock.Tick()) // To the funeral (funeral.go).
		}
		if !handled {
			effect, handled = b.callingTurn(primary.Scope, id, clock.Tick()) // Calling on the bereaved (grief.go).
		}
		if !handled && b.isStaffMember(id) && !b.castAway(id, clock.Tick()) {
			effect = b.bingoTurn(primary.Scope, id, clock.Tick(), spatialEffect{}) // bingo.go. After work, staff can still go.
			effect = b.danceTurn(primary.Scope, id, effect)                        // hall_dance.go
			effect = b.classTurn(primary.Scope, id, effect)                        // hall_class.go
			effect = b.starTurn(primary.Scope, id, effect)                         // night_sky.go
			effect = b.fireTurn(primary.Scope, id, effect)                         // fireside.go
			effect = b.councilTurn(primary.Scope, id, clock.Tick(), effect)        // And to the council's meeting (council_meeting.go).
			effect = b.kitchenTurn(primary.Scope, id, clock.Tick(), effect)        // And to the free kitchen, hungry (council_kitchen.go).
			if effect.kind == "" && !b.inBingo(id) && !b.atMeeting(id) {
				continue // At their post, their job takes their turn (resident.go).
			}
			handled = true
		}
		if !handled {
			if f := b.famishedTurn(primary.Scope, id, clock.Tick()); f.kind != "" {
				effect, handled = f, true // Days without food come first (famished.go).
			}
		}
		if !handled {
			effect, handled = b.toiletTurn(id, clock.Tick()) // toilet.go
		}
		if !handled {
			effect, handled = b.playDateTurn(primary.Scope, id, clock.Tick()) // meet_to_play.go
		}
		if !handled {
			effect, handled = b.musicTurn(primary.Scope, id, clock.Tick()) // music_passed.go
		}
		if !handled {
			effect, handled = b.shiftTurn(id, clock.Tick()) // shift_trade.go
		}
		if !handled {
			effect = b.townsfolkTurn(primary.Scope, id, clock.Tick())
		}
		if !handled && b.Entities[id].WalkWith == nil {
			effect = b.pupilTurn(id, clock.Tick(), effect)
			effect = b.eveningPractice(primary.Scope, id, clock.Tick(), effect)
			effect = b.buskTurn(primary.Scope, id, clock.Tick(), effect)       // busking.go
			effect = b.arrangesToPlay(primary.Scope, id, clock.Tick(), effect) // meet_to_play.go
			if effect.kind == "" {
				effect = b.hobbyShareTurn(id, clock.Tick()) // A hobby meeting kept first (hobby_share.go).
			}
			if effect.kind == "" {
				effect = b.occasionTurn(id, clock.Tick()) // hobby_show.go
			}
			effect = b.readingTurn(id, clock.Tick(), effect)                        // reading.go
			effect = b.cabinetTurn(id, clock.Tick(), effect)                        // job_cabinet.go
			effect = b.swimTurn(id, clock.Tick(), effect)                           // swimming.go
			effect = b.smallTalk(primary.Scope, id, listener, clock.Tick(), effect) // small_talk.go
			effect = b.walkAskTurn(id, listener, clock.Tick(), effect)              // walk_together.go
			effect = b.tellingTurn(id, clock.Tick(), effect)                        // telling.go
			effect = b.followBackTurn(id, clock.Tick(), effect)                     // follow_ups.go
			effect = b.lieFoundTurn(id, clock.Tick(), effect)                       // lies_told.go
			effect = b.confideTurnSecret(id, clock.Tick(), effect)                  // confidences.go
			effect = b.gossipTurn(id, clock.Tick(), effect)
			b.secretKeptTurn(id, clock.Tick())                              // confidences.go
			effect = b.passLieTurn(id, clock.Tick(), effect)                // lies_told.go
			effect = b.missedTurn(id, clock.Tick(), effect)                 // follow_ups.go
			effect = b.warnBackTurn(id, clock.Tick(), effect)               // warnings.go
			effect = b.askWrongTurn(id, clock.Tick(), effect)               // wrong.go
			effect = b.warnTurn(id, clock.Tick(), effect)                   // townsfolk_acts.go
			effect = b.lieTurn(id, clock.Tick(), effect)                    // townsfolk_acts.go
			effect = b.repayPromiseTurn(id, clock.Tick(), effect)           // townsfolk_acts.go
			effect = b.euchreTurn(id, clock.Tick(), effect)                 // cards_gather.go
			effect = b.pokerTurn(id, clock.Tick(), effect)                  // holdem.go
			effect = b.bingoTurn(primary.Scope, id, clock.Tick(), effect)   // bingo.go
			effect = b.danceTurn(primary.Scope, id, effect)                 // hall_dance.go
			effect = b.classTurn(primary.Scope, id, effect)                 // hall_class.go
			effect = b.starTurn(primary.Scope, id, effect)                  // night_sky.go
			effect = b.fireTurn(primary.Scope, id, effect)                  // fireside.go
			effect = b.councilTurn(primary.Scope, id, clock.Tick(), effect) // council_meeting.go
			effect = b.kitchenTurn(primary.Scope, id, clock.Tick(), effect) // council_kitchen.go
			effect = b.footballTurn(id, clock.Tick(), effect)               // football.go
			effect = b.cricketTurn(id, clock.Tick(), effect)                // cricket.go
			effect = b.bondTurn(primary.Scope, id, clock.Tick(), effect)
			effect = b.courtshipTurn(id, clock.Tick(), effect) // courtship.go
		}
		if effect.kind == "" || spokeThisMinute(events, id, effect) && effect.payload.Dialogue.Statement.Topic != heldTopic { // A held answer is to an earlier question, so it comes as well.
			continue
		}
		action := primary.child(primary.Sequence+uint64(len(events))+1, id, "spatial", effect.kind, effect.payload)
		if err := b.applySpatial(&action, effect, clock); err != nil {
			return nil, nil, err
		}
		if effect.activity != "" {
			b.trackResidentAction(id, effect.activity, clock.Tick()) // A pack's, with whatever it does (activity_time.go).
		}
		heard = b.soundsDuringAction(heard, primary, action)
		if action.Kind == "actor_went_out" {
			b.packMeal(id, action.Payload.Target, action.Tick, ActionWork)
		}
		events = append(events, action)
		if listener != "" && b.addressed(listener, events[len(events)-1:]) {
			listener = "" // Only one opening at a time.
		}
	}
	for _, id := range b.turnOrder(b.castIDs(), clock.Tick()) { // The street cast's own day (cast_homes.go).
		if id == primary.ActorID || b.Entities[id].away(clock.Tick()) || b.isStaffMember(id) || b.playingSport(id) != "" || b.inDominoes(id) { // The staff have the townsfolk's day; a game is played out.
			continue
		}
		if b.Entities[id].PausedUntil > clock.Tick() {
			if _, r, has := b.nightRoom(id); !has || r.With == "" {
				continue
			}
		}
		effect, handled := b.playDateTurn(primary.Scope, id, clock.Tick()) // meet_to_play.go
		if !handled {
			effect, handled = b.musicTurn(primary.Scope, id, clock.Tick()) // music_passed.go
		}
		if !handled {
			effect, handled = b.shiftTurn(id, clock.Tick()) // shift_trade.go
		}
		if !handled {
			effect = b.castTurn(primary.Scope, id, clock.Tick())
		}
		if !handled && b.Entities[id].WalkWith == nil {
			effect = b.eveningPractice(primary.Scope, id, clock.Tick(), effect)
			effect = b.buskTurn(primary.Scope, id, clock.Tick(), effect)       // busking.go
			effect = b.arrangesToPlay(primary.Scope, id, clock.Tick(), effect) // meet_to_play.go
			if effect.kind == "" {
				effect = b.hobbyShareTurn(id, clock.Tick())
			}
			if effect.kind == "" {
				effect = b.occasionTurn(id, clock.Tick()) // hobby_show.go
			}
			effect = b.tellingTurn(id, clock.Tick(), effect)              // telling.go
			effect = b.euchreTurn(id, clock.Tick(), effect)               // At the table, they play their hand (cards_gather.go).
			effect = b.pokerTurn(id, clock.Tick(), effect)                // holdem.go
			effect = b.bingoTurn(primary.Scope, id, clock.Tick(), effect) // bingo.go
			effect = b.danceTurn(primary.Scope, id, effect)               // hall_dance.go
			effect = b.classTurn(primary.Scope, id, effect)               // hall_class.go
			effect = b.starTurn(primary.Scope, id, effect)                // night_sky.go
			effect = b.fireTurn(primary.Scope, id, effect)                // fireside.go
			effect = b.footballTurn(id, clock.Tick(), effect)             // football.go
			effect = b.cricketTurn(id, clock.Tick(), effect)              // cricket.go
			effect = b.bondTurn(primary.Scope, id, clock.Tick(), effect)
			effect = b.courtshipTurn(id, clock.Tick(), effect)
			if effect.kind == "" {
				effect = b.regularGroup(primary.Scope, id, clock.Tick())
			}
		}
		if effect.kind == "" || spokeThisMinute(events, id, effect) {
			continue
		}
		action := primary.child(primary.Sequence+uint64(len(events))+1, id, "spatial", effect.kind, effect.payload)
		if err := b.applySpatial(&action, effect, clock); err != nil {
			return nil, nil, err
		}
		if effect.activity != "" {
			b.trackResidentAction(id, effect.activity, clock.Tick()) // A pack's, with whatever it does (activity_time.go).
		}
		heard = b.soundsDuringAction(heard, primary, action)
		events = append(events, action)
	}
	return events, heard, nil
}

// turnOrder is the order people take their turns in a minute: the most
// outgoing first, so when two go up to each other at once, the more
// outgoing one speaks (spokeThisMinute); people as outgoing as each other
// go in an order the seed shuffles each minute.
func (b *Town) turnOrder(ids []string, tick int64) []string {
	order := slices.Clone(ids)
	slices.SortStableFunc(order, func(x, y string) int {
		if d := b.Entities[y].Outgoing - b.Entities[x].Outgoing; d != 0 {
			return d
		}
		return cmp.Compare(seededSample(b.Seed, "turn/"+x, uint64(tick)), seededSample(b.Seed, "turn/"+y, uint64(tick)))
	})
	return order
}

// spokeThisMinute reports whether someone's talk would be a second one
// between the same two in one minute: two who go up to each other at once,
// such as two out looking for each other, have one talk, and whoever spoke
// first has spoken for both. Notebooks are written once the minute is over,
// so the minute's own events are what tell.
func spokeThisMinute(events []Event, id string, effect spatialEffect) bool {
	if effect.kind != "actors_conversed" {
		return false
	}
	other := effect.payload.Target
	for _, e := range events {
		if e.Kind == "actors_conversed" && (e.ActorID == id && e.Payload.Target == other || e.ActorID == other && e.Payload.Target == id) {
			return true
		}
	}
	return false
}

func (b *Town) validOuting(id string, e SpatialEntity) error {
	if e.VisitedDay == 0 && e.VisitUntil == 0 {
		return nil
	}
	if !b.townsperson(id) && !b.goesOutAfter(id) || e.VisitedDay < 0 || e.VisitUntil < 0 {
		return fmt.Errorf("invalid outing for %q", id)
	}
	return nil
}

// townsfolkNames are the names of everyone the seed made, for writing them
// without “the”.
func (b *Town) townsfolkNames() []string {
	var names []string
	for n := 1; n <= b.townsfolkCount(); n++ {
		names = append(names, b.Entities[b.TownsfolkID(n)].Name)
	}
	prefix := url.PathEscape(b.WorldID) + "/"
	for _, role := range tableRoles { // The two at the table have names of their own too.
		if e, ok := b.Entities[prefix+role]; ok && b.isPersonName(e.Name) && e.Name != role {
			names = append(names, e.Name)
		}
	}
	return names // The workplace's staff are townsfolk.
}

// neededOuting is the move of a townsperson without a job whose day's outing
// follows their needs. At the time they mean to set off, they choose by what
// presses most: the workplace or a shop for company, a walk down the street for
// fresh air, their partner's home for family and company, or staying in, for
// time to themselves or with the family at home. A shop that's shut, or a
// partner who isn't home, leaves them to come back. They have until twice the
// setting-off window to get there.
func (b *Town) neededOuting(scope Scope, id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) spatialEffect {
	day, minute := townDay(tick), b.ClockMinute(tick)
	at := e.Placement.Cell
	start := b.outingStart(id, day)
	place := ""
	if e.OutingDay == day {
		place = e.Outing
	}
	if b.sitsFirst(id, e, tick) {
		return act(Proposal{Action: ActionRest}) // Tired: a sit down, then out (days_off.go).
	}
	if next, ok := b.secondOuting(id, e, tick); ok {
		e, place, start = next, "", b.outingStart(id, day) // Out again, in the afternoon (days_off.go).
		b.Entities[id] = e
	}
	if b.homeAt(at) == b.homeOf(id) {
		b.stowShopping(id) // Food carried home goes in the larder (shop_needs.go).
		if e.VisitedDay >= day || minute < start || minute >= start+outingWindow {
			return spatialEffect{}
		}
		if place == "" {
			place = b.chooseOuting(id, tick)
			e.Outing, e.OutingDay = place, day
			if place == outingHome {
				e.VisitedDay = day
			}
			b.Entities[id] = e
		}
		if place == outingHome || !b.outingOpen(place, tick) {
			return spatialEffect{}
		}
		return act(Proposal{Action: ActionGoOut})
	}
	if who, ok := strings.CutPrefix(place, seekPrefix); ok && (e.VisitedDay < day || tick < e.VisitUntil) {
		if effect, ok := b.seekOuting(scope, id, e, who, tick, act); ok {
			return effect // To see someone, wherever they are (seek.go).
		}
		e = b.Entities[id]
	}
	there := b.outingThere(place, at)
	switch {
	case there && e.VisitedDay < day:
		e.VisitedDay, e.VisitUntil = day, tick+b.visitLength(id, day)
		b.Entities[id] = e
		return spatialEffect{}
	case there && (place == outingTable || b.hasTable(place)) && tick < e.VisitUntil && !e.Seated:
		if dir, ok := b.tableStep(at); ok && place != outingTable {
			return act(Proposal{Action: ActionMove, Args: ActionArgs{Direction: dir}}) // Over to it first (room_comforts.go).
		}
		return act(Proposal{Action: ActionRest}) // At the table, or in a café or a pub: they sit down with whoever's there (table_seats.go).
	case there && tick < e.VisitUntil && b.outingOpen(place, tick):
		if effect, ok := b.bankTurn(id, e, place, tick, act); ok {
			return effect // At the teller's counter (bank.go).
		}
		if effect, ok := b.eyesTurn(id, place, act); ok {
			return effect // At the optician's (spectacles.go).
		}
		if effect, ok := b.laundryTurn(id, place, act); ok {
			return effect // laundry.go
		}
		if effect, ok := b.dentistTurn(id, place, act); ok {
			return effect // teeth.go
		}
		if effect, ok := b.errandBuy(id, e, place, tick, act); ok {
			return effect // Something bought while they're there (lunch_out.go).
		}
		e = b.Entities[id]
		if effect, ok := b.graveTurn(id, e); ok {
			return effect // To the graveside (graveside.go).
		}
		if effect, ok := b.bugLookTurn(id, e, tick, act); ok {
			return effect // On the field, a curious one looks for bugs now and then (bugs.go).
		}
		if b.stopsForWildlife(id, e, tick) {
			return act(b.wildlifeAction(id, e, tick))
		}
		return spatialEffect{}
	case b.businessAt(at) != nil || b.homeAt(at) != nil:
		return act(Proposal{Action: ActionGoOut}) // Out of the shop or the home first, then home.
	case e.VisitedDay < day && place != "" && minute < start+2*outingWindow && b.outingOpen(place, tick):
		if effect, ok := b.outingStep(id, e, place, act); ok {
			if effect.kind == "door_knocked" && effect.payload.Destination.FloorID == "" && effect.entityID == id {
				effect.entity.VisitedDay = day // Nobody answered: the visit is over, and they go home (readable.go).
			}
			return effect
		}
	}
	return act(Proposal{Action: ActionGoHome})
}

// chooseOuting is where someone goes today, by what presses most.
func (b *Town) chooseOuting(id string, tick int64) string {
	if b.visitsGrave(id, tick) {
		return b.graveyard().FloorID // Even too low for anywhere else (graveside.go).
	}
	if b.grieving(id) {
		return outingHome // Too low to go out (livedin.go).
	}
	if level := b.Entities[id].Loss.level(closedOff); level > 0 &&
		b.chance("loss/home/"+id, uint64(townDay(tick)), uint64(100), int64(25*level)) {
		return outingHome
	}
	if b.wantsQuiet(id, townDay(tick)) { // People have worn them out (days_off.go).
		if b.pressing(id, needAir, tick) > b.pressing(id, needSolitude, tick) {
			return outingWalk
		}
		return outingHome
	}
	if place := b.respectsTrip(id, tick); place != "" {
		return place
	}
	if place := b.jobVisit(id, tick); place != "" {
		return place
	}
	if place := b.bankErrand(id, tick); place != "" {
		return place // To save, or take some out (bank.go).
	}
	if place := b.eyesErrand(id, tick); place != "" {
		return place // For glasses (spectacles.go).
	}
	if place := b.dentistErrand(id, tick); place != "" {
		return place // teeth.go
	}
	if place := b.laundryErrand(id, tick); place != "" {
		return place // With their washing (laundry.go).
	}
	if place := b.petErrand(id, tick); place != "" {
		return place
	}
	if place := b.bugErrand(id, tick); place != "" {
		return place
	}
	if place := b.flowerErrand(id, tick); place != "" {
		return place
	}
	if place := b.cabinetErrand(id, tick); place != "" {
		return place // A go on the arcade's cabinet (job_cabinet.go).
	}
	if place := b.gigErrand(id, tick); place != "" {
		return place // To hear a band (gigs.go).
	}
	if place := b.iceErrand(id, tick); place != "" {
		return place // For an ice (ice_cream.go).
	}
	if place := b.marketErrand(id, tick); place != "" {
		return place // To the market (market.go).
	}
	if place := b.swimErrandFor(id, tick); place != "" {
		return place // To the baths (swimming.go).
	}
	if b.hikeOuting(id, tick) {
		return outingHike // Out along the trail on a day off (hiking.go).
	}
	start := b.ClockMinute(tick)
	type option struct {
		place string
		meets []string
	}
	options := []option{{outingWalk, []string{needAir}}}
	if _, ok := b.tableSpot(); ok && !b.keepsTable(id) {
		// Company at the table (table_seats.go). Someone outgoing enjoys
		// sitting out in the street air too; anyone enjoys it more with
		// someone there they're fond of.
		meets := []string{needCompany}
		if b.Entities[id].Outgoing >= outgoingLevel {
			meets = append(meets, needAir)
		}
		if slices.ContainsFunc(b.tableCircle(), func(other string) bool { return other != id && b.Entities[id].Affection[other] > 0 }) {
			meets = append(meets, needCompany)
		}
		options = append(options, option{outingTable, meets})
	}
	own, _, _, _, _ := b.workShiftOf(id) // Nobody goes out to the place they work.
	if b.workplaceOpen(tick) && b.InteriorID != own {
		options = append(options, option{b.InteriorID, []string{needCompany}})
	}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if bz.FloorID == own {
			continue
		}
		if k := b.kindOf(bz); start >= int64(k.Opens*60) && start+leastLeft < int64(k.Closes*60) && !b.notShop(bz) && !bz.Shut {
			if b.sexShop(bz) && !b.grownForToys(id) {
				continue
			}
			options = append(options, option{bz.FloorID, b.tableMeets(id, bz.FloorID)})
		}
	}
	if place, meets := b.favouriteToday(id, tick); place != "" {
		options = append(options, option{place, meets}) // Where they like best (favourite_places.go).
	}
	if p := b.Entities[id].Partner; p != "" && b.homeOf(p) != nil && b.homeOf(p) != b.homeOf(id) {
		options = append(options, option{seekPrefix + p, []string{needFamily, needCompany}}) // Wherever they are (seek.go).
	}
	if who := b.companionToSeek(id, townDay(tick)); who != "" {
		options = append(options, option{seekPrefix + who, []string{needCompany, needAir}})
	}
	if who := cmp.Or(b.sorryDue(id), b.owedDue(id)); who != "" {
		options = append(options, option{seekPrefix + who, []string{needCompany, needCompany, needCompany}}) // To say sorry again (loops.go), or come back to what they said they would (owed.go).
	}
	if shop := b.owedShop(id); shop != "" && shop != own {
		if bz := b.businessOn(shop); bz != nil && b.shopOpen(bz, tick) && !bz.Shut {
			options = append(options, option{shop, []string{needCompany, needCompany, needCompany}}) // Back for a ware they said they'd think over (owed.go).
		}
	}
	if friend := b.friendToSeek(id, townDay(tick)); friend != "" {
		options = append(options, option{seekPrefix + friend, []string{needCompany, needCompany}}) // Someone in particular (seek.go).
	}
	if who := b.pulledToSeek(id, townDay(tick)); who != "" && !slices.ContainsFunc(options, func(o option) bool { return o.place == seekPrefix+who }) {
		options = append(options, option{seekPrefix + who, []string{needCompany, needCompany}}) // The town's story pulls (pull.go).
	}
	stay := needSolitude
	for _, other := range b.homeOf(id).household() {
		if other != id && b.homeAt(b.Entities[other].Placement.Cell) == b.homeOf(id) {
			stay = needFamily // Someone's in: a day with the family.
		}
	}
	options = append(options, option{outingHome, []string{stay}})
	// Ties go to the workplace, where the town gathers, then the seed's way.
	shuffle(b.Seed, "outing/choice/"+id+"/"+fmt.Sprint(townDay(tick)), options)
	best, score := outingHome, int64(-1)
	for _, o := range options {
		s := int64(0)
		for _, need := range o.meets {
			s += b.pressing(id, need, tick)
		}
		if s > score || s == score && o.place == b.InteriorID {
			best, score = o.place, s
		}
	}
	return best
}

// tableMeets is what a shop meets for someone: company. A café's or a pub's
// table (table_seats.go) is somewhere to sit down too, which someone who
// values their leisure enjoys; and anyone enjoys it more with someone there
// they're fond of.
func (b *Town) tableMeets(id, floor string) []string {
	meets := []string{needCompany}
	if !b.hasTable(floor) {
		return meets
	}
	if b.holds(id, "leisure") {
		meets = append(meets, needEasy)
	}
	if slices.ContainsFunc(b.circleAt(table{floor: floor}), func(other string) bool { return other != id && b.Entities[id].Affection[other] > 0 }) {
		meets = append(meets, needCompany)
	}
	return meets
}

// outingOpen reports whether a chosen place can be visited now.
func (b *Town) outingOpen(place string, tick int64) bool {
	if strings.HasPrefix(place, seekPrefix) {
		return true
	}
	if place == outingWalk || place == outingTable || place == outingHome || place == outingHike || b.homeOn(place) != nil {
		return true
	}
	return b.placeOpen(place, tick)
}

// homeOn is the home on this floor, or nil.
func (b *Town) homeOn(floor string) *Home {
	for i := range b.Homes {
		if b.Homes[i].onFloor(floor) { // Upstairs too (upstairs.go).
			return &b.Homes[i]
		}
	}
	return nil
}

// outingThere reports whether someone at this square has arrived.
func (b *Town) outingThere(place string, at CellPosition) bool {
	switch {
	case place == "" || place == outingHome:
		return false
	case place == outingWalk:
		return at == b.streetEnd()
	case place == outingHike:
		return b.Trail != nil && at == b.Trail.far()
	case place == outingTable:
		spot, ok := b.tableSpot()
		return ok && at == spot.Cell
	case place == b.InteriorID:
		return b.inPlace(at, place)
	}
	return at.FloorID == place
}

// outingStep is one step toward the chosen place.
func (b *Town) outingStep(id string, e SpatialEntity, place string, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	at := e.Placement.Cell
	if place == outingHike {
		return b.hikeStep(id, e, act) // hiking.go
	}
	goal := b.streetEnd()
	if spot, ok := b.tableSpot(); ok && place == outingTable {
		goal = spot.Cell
	} else if h := b.homeOn(place); h != nil {
		if at == h.Outside {
			return act(Proposal{Action: ActionKnock, Args: ActionArgs{Target: h.Door}}), true // Visiting (visit.go).
		}
		goal = h.Outside
	} else if place != outingWalk && place != outingTable {
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: place}}), true
	}
	next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c == goal })
	if !ok {
		return spatialEffect{}, false
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	return effect, failure == nil
}
