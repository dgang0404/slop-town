// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// The letters chain (docs/plans/supply-chains.md, step 5). In a town with
// supply chains and a post office, a letter goes in three links: the writer
// posts it, someone from the post office takes the round, and it's in the
// box it was sent to. There are two rounds a day, a morning one a seeded
// half hour to two hours after the post office opens and an afternoon one
// a seeded hour and a half to three hours before it closes. A letter goes
// with the first round at least postCollect minutes after it was posted.
//
// A round goes if someone from the post office is at work and on shift at
// its time, picked by the seed, and the day isn't a bad one for it: a
// seeded 5 to 15 in a hundred for each round. A round that doesn't go
// leaves its letters for the next. The post office's people know, and say
// so when asked what's up. Everything is worked out from the seed and the
// town, so nothing new is saved. Elsewhere a letter takes mailDelay, as
// before.

const (
	morningLeast, morningMost     = 30, 120 // Minutes after opening: the morning round.
	afternoonLeast, afternoonMost = 90, 180 // Minutes before closing: the afternoon round.
	roundMissLeast, roundMissMost = 5, 15   // A round's chance of not going, in a hundred: seeded for each.
	roundSearchDays               = 14      // How far ahead to look for a round before giving up on one.
	roundMorning, roundAfternoon  = "morning", "afternoon"
)

// Seeded: each draws its own (seeded_number.go).
var (
	postCollect = seededNumber{"post collect", 20, 40} // Minutes from posting before a round can take a letter.
)

var postRoundPhraseIDs = []string{"post-round-missed", "mail-address-home", "mail-address-over"}

// postRound is one of the day's rounds: when, and who takes it, if anyone.
type postRound struct {
	name    string
	minute  int64
	carrier string // Empty if it doesn't go.
}

// postOffice is the town's post office in a town with supply chains, or nil.
func (b *Town) postOffice() *Business {
	if !b.hasSupplyChains() {
		return nil
	}
	for i := range b.Businesses {
		if b.Businesses[i].Kind == "post-office" {
			return &b.Businesses[i]
		}
	}
	return nil
}

// postRoundsOn are the post office's two rounds on a day.
func (b *Town) postRoundsOn(po *Business, day int64) []postRound {
	k := b.kindOf(po)
	opens, closes := int64(k.Opens*60), int64(k.Closes*60)
	key := po.FloorID
	rounds := []postRound{
		{name: roundMorning, minute: opens + morningLeast + int64(seededSample(b.Seed, "post/morning/"+key, uint64(day))%(morningMost-morningLeast+1))},
		{name: roundAfternoon, minute: closes - afternoonLeast - int64(seededSample(b.Seed, "post/afternoon/"+key, uint64(day))%(afternoonMost-afternoonLeast+1))},
	}
	if rounds[1].minute <= rounds[0].minute {
		rounds = rounds[:1] // A short day: one round.
	}
	staff := staffOf(po)
	for i := range rounds {
		r := &rounds[i]
		miss := roundMissLeast + int(seededSample(b.Seed, "post/reliability/"+key+"/"+r.name, 0)%(roundMissMost-roundMissLeast+1))
		if b.chance("post/miss/"+key+"/"+r.name, uint64(day), uint64(100), int64(miss)) {
			continue // A bad day for it.
		}
		first := seededSample(b.Seed, "post/carrier/"+key+"/"+r.name, uint64(day))
		for n := range len(staff) {
			who := staff[(first+uint64(n))%uint64(len(staff))]
			_, _, start, end, ok := b.workShiftOf(who)
			if ok && start <= r.minute && r.minute < end && !b.offWork(who, day) { // From the seed alone, so a saved letter checks the same later.
				r.carrier = who
				break
			}
		}
	}
	return b.takenRounds(rounds, day) // Missed rounds taken out late (missed_round.go).
}

// homeAddress is the address of someone's home: its number and street, the
// flat over a shop, or the house of whoever they stay with; or "" for none.
func (b *Town) homeAddress(id string) string {
	h := b.homeOf(id)
	if h == nil {
		return ""
	}
	if h.Host != "" && h.Host != id {
		if host := b.homeOf(h.Host); host != nil && host != h && host.Host == "" {
			h = host
		}
	}
	street := b.streetNameOn(h.Outside)
	switch {
	case h.Number > 0:
		return b.fillPhrase("mail-address-home", "{number} {street}", map[string]string{"number": fmt.Sprint(h.Number), "street": street})
	case h.Over != "":
		if bz := b.businessOn(h.Over); bz != nil {
			return b.fillPhrase("mail-address-over", "Over the {shop}, {street}", map[string]string{"shop": b.shopName(bz), "street": b.streetNameOn(bz.Outside)})
		}
	}
	return ""
}

// tickOf is the tick at a minute of a town day.
func tickOf(day, minute int64) int64 {
	tick := (day-1)*minutesPerDay + minute - dayStartMinute
	if minute < dayStartMinute {
		tick += minutesPerDay
	}
	return tick
}

// letterArrives is the tick a letter is in its box.
func (b *Town) letterArrives(l letter) int64 {
	po := b.postOffice()
	if po == nil {
		return l.Tick + b.mailDelay()
	}
	earliest := l.Tick + b.minutes(postCollect)
	for day := townDay(earliest); day < townDay(earliest)+roundSearchDays; day++ {
		for _, r := range b.postRoundsOn(po, day) {
			if at := tickOf(day, r.minute); r.carrier != "" && at >= earliest {
				return at + b.stopMinute(l.Address) // Its door's minute of the round (post_walk.go).
			}
		}
	}
	return l.Tick + b.mailDelay() // Nobody to take a round for a fortnight: it gets there somehow.
}

// postRoundWords is what someone from the post office says, asked what's
// up, after a round today didn't go.
func (b *Town) postRoundWords(id string) (string, bool) {
	po := b.postOffice()
	if po == nil || !worksAt(po, id) {
		return "", false
	}
	day, minute := townDay(b.now), b.ClockMinute(b.now)
	for _, r := range b.postRoundsOn(po, day) {
		if r.carrier == "" && minute >= r.minute {
			return b.fillPhrase("post-round-missed", fmt.Sprintf("The %s post didn't go out today. The letters will go with the next.", r.name), map[string]string{"round": r.name}), true
		}
	}
	return "", false
}
