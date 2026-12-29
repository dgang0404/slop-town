// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Earning from a hobby (docs/plans/money.md, step 6; owner, 14 December
// 2026). Someone good enough to perform (hobby_show.go) is paid for it by
// whoever's watching and moved to: a coin or two, by how good it was and how
// they like whoever's doing it, from what they can spare. Somewhere people go
// to sit of an evening pays a fee of its own on top. It's taxed like any
// income, and shared when two of them did it together. The same for the
// player, who's paid as anyone is, and who tips when they choose to: `tip
// NAME`, or `tip 2 to NAME`.

const ActionTip ActionKind = "tip"

const skillTips = 4 // What each point of skill adds to someone watching leaving a tip, out of a hundred.

// Seeded: each draws its own (seeded_number.go).
var (
	tipsAnyway = seededNumber{"tips anyway", 5, 30} // Out of a hundred: how likely someone watching is to tip, before the rest.
	houseFee   = seededNumber{"house fee", 2, 5}    // What a place to sit pays for a performance.
	tipsWithin = seededNumber{"tips within", 8, 15} // Minutes after it that a tip can still be given.
)

// Shown is the last performance, for tips.
type Shown struct {
	Lead   string
	Rival  string `json:",omitempty"`
	Tick   int64
	Earned int64    `json:",omitempty"` // What each had for it, before a tip that's asked for.
	Tipped []string `json:",omitempty"` // Who's tipped since.
}

var hobbyEarningIDs = []string{"show-paid", "tip-given", "fail-tip-none", "fail-tip-again", "fail-tip-sum", "fail-tip-poor"}

// paidForShow is those who saw it paying, and the house.
func (b *Town) paidForShow(event Event, saw []string) {
	lead, rival := event.ActorID, event.Payload.Target
	skill := 0
	for _, h := range b.Entities[lead].Hobbies {
		if h.Kind == event.Payload.Body {
			skill = h.Skill
		}
	}
	shown := &Shown{Lead: lead, Rival: rival, Tick: event.Tick}
	var hat int64
	slices.Sort(saw)
	for _, id := range saw {
		e := b.Entities[id]
		if id == b.playerID() || id == rival || b.isChild(id) ||
			!b.chance("show/tips/"+id, uint64(event.Tick), 100, int64(b.numberOf(id, tipsAnyway)+skillTips*skill+2*e.Affection[lead])) {
			continue
		}
		tip := b.coinsBetween("show/tip/"+id, uint64(event.Tick), 1, 2)
		if e.Money-tip < b.moneyKeptBack(id) {
			continue
		}
		e.Money -= tip
		b.Entities[id] = e
		hat += tip
	}
	if bz := b.businessAt(b.Entities[lead].Placement.Cell); bz != nil && slices.Contains(tableKinds, bz.Kind) && !worksAt(bz, lead) {
		fee := min(b.coins(int64(b.number(houseFee))), max(0, bz.Money))
		bz.Money -= fee
		hat += fee
	}
	was := b.Entities[lead].Money
	if rival != "" {
		half := hat / 2
		hat -= half
		b.pay(rival, &half, half)
	}
	b.pay(lead, &hat, hat)
	shown.Earned = b.Entities[lead].Money - was
	b.Shown = shown
}

// showPaidLine is what the player finds they've been given.
func (b *Town) showPaidLine(id string, event Event) string {
	s := b.Shown
	if s == nil || event.Kind != "hobby_shown" || s.Lead != id || s.Tick != event.Tick || s.Earned <= 0 {
		return ""
	}
	return b.fillPhrase("show-paid", "People have left you something for it: {amount}, after tax.", map[string]string{"amount": b.amount(s.Earned)})
}

// canTip reports whether someone's just performed where this person is.
func (b *Town) canTip(id, whom string) bool {
	if bz := b.servesForTips(whom); bz != nil && id != whom && !b.employedAt(bz, id) && b.Entities[id].Placement.Cell.FloorID == bz.FloorID && b.Entities[id].TippedDay != townDay(b.now) {
		return true // For their work (job_tips.go).
	}
	return b.canTipShow(id, whom)
}

// canTipShow is the same, for a performance.
func (b *Town) canTipShow(id, whom string) bool {
	s := b.Shown
	return s != nil && id != whom && id != s.Lead && id != s.Rival && (whom == s.Lead || whom == s.Rival) && b.now-s.Tick <= int64(b.number(tipsWithin)) &&
		b.Entities[whom].aware() && b.Entities[id].Placement.Cell.FloorID == b.Entities[whom].Placement.Cell.FloorID
}

func (b *Town) planTip(id string, actor SpatialEntity, whom, typed string) (spatialEffect, *actionFailure) {
	vars := map[string]string{"name": b.theName(whom), "Name": capitalize(b.theName(whom))}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, vars)}
	}
	show := b.canTipShow(id, whom)
	if !show && b.servesForTips(whom) != nil && actor.TippedDay == townDay(b.now) {
		return no("fail-tip-again", "You've tipped already.")
	}
	if !b.canTip(id, whom) {
		return no("fail-tip-none", "{Name} hasn't just done anything to tip them for.")
	}
	if show && slices.Contains(b.Shown.Tipped, id) {
		return no("fail-tip-again", "You've tipped already.")
	}
	sum, ok := b.coins(1), true
	if typed != "" {
		sum, ok = b.typedSum(typed)
	}
	if !ok || sum <= 0 {
		return no("fail-tip-sum", "Say how much: tip 2 to a name.")
	}
	if actor.Money < sum {
		return no("fail-tip-poor", "You haven't that much on you.")
	}
	vars["amount"] = b.amount(sum)
	verdict := ""
	if !show {
		verdict = tipForWork
	}
	return spatialEffect{kind: "performer_tipped", payload: EventPayload{Target: whom, Value: uint64(sum), Verdict: verdict}, entityID: id, entity: actor,
		message: b.fillPhrase("tip-given", "You give {name} {amount}.", vars)}, nil
}

// tipped moves the money, and is thought well of.
func (b *Town) tipped(event Event) {
	work := event.Payload.Verdict == tipForWork
	if event.Kind != "performer_tipped" || b.Shown == nil && !work {
		return
	}
	e := b.Entities[event.ActorID]
	sum := min(int64(event.Payload.Value), max(0, e.Money))
	e.Money -= sum
	if work {
		e.TippedDay = townDay(event.Tick)
		b.Entities[event.ActorID] = e
		saved := b.now
		b.now = event.Tick
		b.tipTaken(event.Payload.Target, sum) // job_tips.go
		b.now = saved
		b.warmTo(event.Payload.Target, event.ActorID)
		return
	}
	b.Entities[event.ActorID] = e
	b.pay(event.Payload.Target, &sum, sum)
	s := *b.Shown
	s.Tipped = append(slices.Clip(s.Tipped), event.ActorID)
	b.Shown = &s
	b.warmTo(event.Payload.Target, event.ActorID)
}

func (b *Town) validShown() error {
	if s := b.Shown; s != nil && (b.Entities[s.Lead].Kind != Actor || s.Rival != "" && b.Entities[s.Rival].Kind != Actor || s.Tick < 0 || s.Earned < 0) {
		return fmt.Errorf("invalid last performance")
	}
	return nil
}
