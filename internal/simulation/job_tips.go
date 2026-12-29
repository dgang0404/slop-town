// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
)

// Tips at work (docs/plans/town-calendar.md, "How much people work is up to them"; owner,
// 28 December 2026: "there should be tips for a lot of jobs"). Somebody eating, drinking,
// having their hair cut or staying the night may leave whoever's serving a coin or two, and
// whoever takes in a delivery may do the same for its carrier. It goes by how good they are
// at the work, how it last went, how much they're liked, and what the customer can spare
// and is like. Everybody decides once a day. The player tips when they like (tip NAME).
const (
	workerTipped = "worker_tipped" // By the customer; Target is who served them, Delta what they had of it after tax.
	tipForWork   = "work"          // A tip event's Verdict, when it's for work and not a show.

	wellServed  = 10 // Added in a hundred, when their last task went well,
	badlyServed = 15 // and taken away when it went wrong.
	warmTips    = 3  // For each step of a customer's warmth.
)

var jobTipIDs = []string{"tip-left-you", "tip-brought-you", "tips-today"}

// tipKinds are the places where people leave something for whoever serves them.
var tipKinds = append([]string{"barber", "ice-cream-parlour"}, tableKinds...)

// TipsTaken is what somebody's been given at work on a day.
type TipsTaken struct {
	Day, Sum int64
}

// servesForTips is whether somebody's at work, now, in a place where people tip.
func (b *Town) servesForTips(id string) *Business {
	bz := b.businessAt(b.Entities[id].Placement.Cell)
	if bz == nil || !slices.Contains(tipKinds, bz.Kind) || !b.onShiftHere(id) {
		return nil
	}
	return bz
}

// tipsAt is a look round each place that takes tips, a few times an hour (changes.go).
func (b *Town) tipsAt(tick int64) {
	if tick%regularEvery != 0 || !b.hasMoney() {
		return
	}
	saved := b.now
	b.now = tick
	defer func() { b.now = saved }()
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if !slices.Contains(tipKinds, bz.Kind) || !b.openAt(bz, tick) {
			continue
		}
		var serving, customers []string
		for _, id := range b.peopleOn(bz.FloorID) {
			switch {
			case b.servesForTips(id) != nil:
				serving = append(serving, id)
			case !b.employedAt(bz, id) && id != b.playerID() && b.Entities[id].aware():
				customers = append(customers, id)
			}
		}
		if len(serving) == 0 {
			continue
		}
		slices.Sort(serving)
		slices.Sort(customers)
		for _, id := range customers {
			b.tipFor(id, serving[seededSample(b.Seed, "tip/who/"+id, uint64(townDay(tick)))%uint64(len(serving))], "")
		}
	}
}

// tipFor is one person deciding whether to tip another for their work, once a day.
func (b *Town) tipFor(id, worker, forWhat string) {
	e, w := b.Entities[id], b.Entities[worker]
	day := townDay(b.now)
	if id == worker || id == b.playerID() || e.TippedDay == day || b.isChild(id) || !b.hasMoney() || w.Kind != Actor {
		return
	}
	e.TippedDay = day
	b.Entities[id] = e
	odds := b.numberOf(id, tipsAnyway) + skillTips*w.Record.Skills[w.Record.Kind].Skill + 2*e.Affection[worker] + warmTips*modifier(e.Warm)
	switch {
	case w.Attendance.Worked != day && worker != b.playerID():
	case w.Record.Grade == fine:
		odds += wellServed
	case w.Record.Grade == mishap && w.Record.Kind != "":
		odds -= badlyServed
	}
	tip := b.coinsBetween("tip/work/"+id, uint64(day), 1, 2)
	if e.Money-tip < b.moneyKeptBack(id) || !b.chance("tip/work/"+id+"/"+worker, uint64(day), 100, int64(max(0, odds))) {
		return
	}
	e.Money -= tip
	b.Entities[id] = e
	b.keepPokerPurse(id, -tip)
	b.note(id, workerTipped, EventPayload{Target: worker, Delta: b.tipTaken(worker, tip), Body: forWhat})
}

// tipTaken is a tip for work reaching whoever it's for, taxed like any income.
func (b *Town) tipTaken(worker string, tip int64) int64 {
	was, day := b.Entities[worker].Money, townDay(b.now)
	b.pay(worker, &tip, tip)
	w := b.Entities[worker]
	got := w.Money - was
	taken := TipsTaken{Day: day}
	if w.Tips != nil && w.Tips.Day == day {
		taken = *w.Tips
	}
	taken.Sum += got
	w.Tips = &taken
	feel(&w.Pleased, &w.PleasedFade, &w.Embarrassed, &w.EmbarrassedFade, b.pleasedStepFor(worker), FeltPleased, FeltMorePleased, FeltEased)
	b.Entities[worker] = w
	return got
}

// tipWorkLine is what the player's told of a tip left for them.
func (b *Town) tipWorkLine(viewer string, event Event) string {
	if event.Kind != workerTipped || event.Payload.Target != viewer {
		return ""
	}
	words := map[string]string{"Name": capitalize(b.theName(event.ActorID)), "amount": b.amount(event.Payload.Delta)}
	if event.Payload.Body != "" {
		return b.fillPhrase("tip-brought-you", "{Name} gives you {amount} for bringing it round.", words)
	}
	return b.fillPhrase("tip-left-you", "{Name} leaves you a tip: {amount}, after tax.", words)
}

// TipsToday is what the observer's had in tips today, or "".
func (b Town) TipsToday(scene Scene) string {
	t := b.Entities[scene.ObserverID].Tips
	if t == nil || t.Day != townDay(scene.tick) || t.Sum == 0 {
		return ""
	}
	return b.fillPhrase("tips-today", "You've had {amount} in tips today.", map[string]string{"amount": b.amount(t.Sum)})
}
