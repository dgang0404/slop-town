// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// A town that changes (docs/plans/procedural-towns.md, step 7). In a town the
// player sized, things don't stay as they were made:
//   - Things get used up. Each day's batch of bread uses a measure of flour
//     from a sack in the crate; a sack holds three, and when it is empty it
//     is gone. The porter's rule then brings a new one.
//   - Things wear away. A mint sprig wilts a day after it is picked, wherever
//     it is, and is gone.
//   - Requests come and go. Each morning the seed may have a few people in
//     town, residents or townsfolk, want something they don't have a request
//     out for already. Whoever asks them “Is there anything I can help you
//     with?” hears it, as with the keepsake. Bringing it pleases them and they
//     like whoever brought it a little more; there is no reward to hand over.
//     A request nobody brings within three days is dropped.
//
// Something gone stays on record, so notebooks and journals can still name
// it, but it is nowhere in the world: nobody can see, hold or use it.
const (
	maxDailyErrands = 2
	errandPrefix    = "errand-"
)

// Seeded: each draws its own (seeded_number.go).
var (
	errandsMorning = seededNumber{"errands morning", 7*60 + 30, 9 * 60} // When the day's requests come.
	wiltMinutes    = seededNumber{"wilt minutes", 18 * 60, 30 * 60}     // How long a picked sprig lasts: about a day.
	errandDays     = seededNumber{"errand days", 2, 4}                  // A request nobody brings is dropped after this many days.
)

// townChanges runs each minute: wilting, and each morning's requests.
func (b *Town) townChanges(tick int64) {
	if !b.MinuteClock {
		return
	}
	b.wardRound(tick)
	b.judgeShow(tick) // allotment_show.go
	var leaving []string
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
		e := b.Entities[id]
		if e.Leaving != nil && tick >= e.Leaving.End {
			leaving = append(leaving, id)
		}
		if e.HelpingToWard != "" || e.down() {
			b.wardHelp(id, e, tick)
			e = b.Entities[id]
		}
		if e.TonicAt > 0 && tick >= e.TonicAt {
			b.tonicDue(id, tick)
			e = b.Entities[id]
		}
		if e.Garden != nil {
			b.growAtHome(id, e, tick)
			e = b.Entities[id]
		}
		if e.Plot != nil || e.Bench != nil {
			b.growOnPlot(id, e, tick) // plots.go
			e = b.Entities[id]
		}
		if !e.Gone && e.FadeAt > 0 && tick >= e.FadeAt {
			b.makeGone(id)
			b.note(id, "flower_faded", EventPayload{Target: id, HolderID: e.Placement.HolderID})
		}
		if !e.Gone && e.PickedTick > 0 && tick-e.PickedTick >= b.minutesOf(id, wiltMinutes) {
			b.makeGone(id)
			b.note(id, "item_wilted", EventPayload{Target: id})
		}
	}
	b.findBody(tick)     // A mystery's victim (body_found.go).
	b.settleGrave(tick)  // graveside.go
	b.layEggs(tick)      // food_eggs.go
	b.supplyRounds(tick) // supply_chains.go
	b.payWages(tick)     // money.go
	for _, id := range leaving {
		b.finishNotice(id)
	}
	b.toiletRounds(tick)
	b.washRounds(tick)      // washing.go
	b.clothesRounds(tick)   // laundry.go
	b.toothRounds(tick)     // teeth.go
	b.conditionRounds(tick) // condition.go
	b.breakRounds(tick)
	b.holdGames(tick)
	b.buskRounds(tick)     // busking.go
	b.playDates(tick)      // meet_to_play.go
	b.gigNights(tick)      // gigs.go
	b.carriedRounds(tick)  // carried_music.go
	b.newMusicRounds(tick) // music_orders.go
	b.singRounds(tick)     // singing.go
	b.musicRounds(tick)    // music_passed.go
	b.shiftRounds(tick)    // shift_trade.go
	b.tipsAt(tick)         // job_tips.go
	b.bandPractices(tick)  // bands.go
	b.doorstep(tick)       // door_knock.go
	b.noticeMusic(tick)    // music_noticed.go
	b.shopRounds(tick)
	b.toyRounds(tick)    // sex_toys.go
	b.touchRounds(tick)  // self_touch.go
	b.publicRounds(tick) // public_company.go
	b.postRepair(tick)
	b.petRounds(tick)
	b.loanRounds(tick)    // loans.go
	b.purposeRounds(tick) // purposes.go
	if today := townDay(tick); b.ErrandsDay < today && b.ClockMinute(tick) >= b.minutes(errandsMorning) {
		b.ErrandsDay = today
		b.morningErrands(today)
		b.morningLoads(today)  // building_site.go
		b.giveHomes(today)     // building_given.go
		b.ruinRounds(today)    // building_ruin.go
		b.neglectRounds(today) // building_neglect.go
		b.weatherRounds(today) // building_roof.go
		b.extraRounds(today)   // building_extras.go
		b.ownRounds(today)     // building_own.go
	}
}

// makeGone takes something out of the world for good.
func (b *Town) makeGone(id string) {
	e := b.Entities[id]
	e.ForSale = ""
	e.Gone, e.Placement, e.Measures = true, Placement{}, 0
	b.Entities[id] = e
}

// useStock takes a day's worth from the oldest of the workplace's stock in
// the crate for the day's work. Stock used up is gone.
func (b *Town) useStock(baker string) {
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
		e := b.Entities[id]
		if e.Placement.HolderID != b.supplyHolderID() || e.Name != b.Stock.Name || e.Gone {
			continue
		}
		if e.Measures == 0 {
			e.Measures = b.stockDays() // Stock from before it was ever used.
		}
		e.Measures--
		b.Entities[id] = e
		if e.Measures == 0 {
			b.makeGone(id)
			b.note(baker, "item_used_up", EventPayload{Target: id})
		}
		return
	}
}

// morningErrands drops requests nobody brought in time and gives a few
// people a new one.
func (b *Town) morningErrands(today int64) {
	quests := slices.Clone(b.Quests)
	for i := range quests {
		if q := &quests[i]; q.isErrand() && q.From == "" && q.DoneBy == "" && !q.Dropped && (today-q.Day >= b.minutesOf(q.ID, errandDays) || b.Entities[q.Giver].Dead) {
			q.Dropped = true
			b.note(q.Giver, "request_dropped", EventPayload{Errand: q.ID})
		}
	}
	b.Quests = quests
	wants := b.suppliableWants()
	if len(wants) == 0 {
		return
	}
	var askers []string
	for _, id := range b.residentIDs() {
		if _, open := b.openRequest(id); !open && b.Entities[id].aware() {
			askers = append(askers, id)
		}
	}
	day := uint64(today)
	shuffle(b.Seed, "errand/askers/"+strconv.FormatUint(day, 10), askers)
	if food, ok := b.streetFoodWantFor(); ok {
		wants = append(slices.Clip(wants), food) // Lunch from the stand.
	}
	b.needfulErrands(today, askers, b.freshWants(wants, day)) // From real needs (needful_requests.go).
}

// openRequest is the request this person has out, if any: their most recent
// one that isn't done or dropped.
func (b *Town) openRequest(giver string) (int, bool) {
	for i := len(b.Quests) - 1; i >= 0; i-- {
		if q := b.Quests[i]; q.Giver == giver && q.DoneBy == "" && !q.Dropped {
			return i, true
		}
	}
	return -1, false
}

// isErrand reports whether a quest is one of the requests that come and go.
func (q Quest) isErrand() bool { return strings.HasPrefix(q.ID, errandPrefix) }

func (b *Town) validChanges(id string, e SpatialEntity) error {
	if !e.Gone && e.PickedTick == 0 && e.Measures == 0 {
		return nil
	}
	if e.Kind != Item || e.PickedTick < 0 || e.Measures < 0 || e.Measures > b.Stock.DaysMost ||
		(e.Measures != 0 && e.Name != b.Stock.Name) || (e.PickedTick != 0 && e.Name != "mint sprig") ||
		(e.Gone && (e.Placement != Placement{} || e.Measures != 0)) {
		return fmt.Errorf("invalid wear for %q", id)
	}
	return nil
}

// validErrand checks one of the requests that come and go.
func (b *Town) validErrand(q Quest) error {
	// An errand outlives the moment it was offered. Its giver can be
	// asleep, knocked down or dead when the town is reopened.
	if q.Reward != "" || q.Day < 1 || b.Entities[q.Giver].Kind != Actor {
		return fmt.Errorf("invalid request %q", q.ID)
	}
	if q.Dropped && q.DoneBy != "" {
		return fmt.Errorf("request %q was both done and dropped", q.ID)
	}
	if _, ok := strings.CutPrefix(q.Want, deliveryWant); ok != (q.From != "") || q.From != "" && q.Reason != "" {
		return fmt.Errorf("invalid delivery request %q", q.ID)
	}
	return b.validRequestReason(q)
}
