// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Working together (docs/plans/follow-ups.md, part 1; owner, 20 December
// 2026: "work places need more collaboration … it should be fun"). While two
// or more are on shift at the same place, now and then something passes
// between two of them, seeded by the place and the minute, and the same for
// the player as for anyone:
//   - A hand. One asks another for a hand. The other helps or can't, by a
//     check: their warmth, how they feel about the asker, and whether they
//     owe them a favour. Whoever was helped owes one, and returning it
//     settles it; not returning it cools the one who's owed. The player
//     asked answers with `pitch in`, or lets it pass; the player asks with
//     `hand NAME`.
//   - A slip. One makes a small slip, and the other catches it by their eye
//     (perception), or doesn't. Caught, the one who slipped is grateful.
//   - A running joke, only between two who already like each other. It
//     comes back on later days, and grows on them.
//   - A rush, at a shop that's open: worked side by side, and both are glad
//     of it after. A slow hour, with nobody in, turns into a chat instead.
//   - A drop-in: someone from another trade bringing a delivery may stop
//     for a word with whoever's on shift, the more outgoing they are.
// Each is an event: told to whoever is there, kept, and it changes how the
// two get on. Nothing makes anyone a friend.

const (
	ActionAskHand    ActionKind = "hand"     // Asking a coworker for a hand.
	ActionPitchIn    ActionKind = "pitch in" // Answering one who asked.
	shiftHandWait               = 15         // Minutes a coworker waits for an answer before managing alone.
	shiftHandTarget             = 11         // A hand is given on a check against this.
	shiftCatchTarget            = 12         // A slip is caught on a check against this.
	shiftJokeFond               = 6          // How much each must like the other for a running joke.
	shiftMomentEvery            = 10         // Minutes between looks for a moment at each place, the chance scaled to match.
)

var shiftMomentChance = seededNumber{"shift moment chance", 1, 3} // Out of a hundred, each minute, that something passes between two on shift at a place (looked for every shiftMomentEvery minutes).

// ShiftMoment is one thing that passed between two on shift.
type ShiftMoment struct {
	Kind     string // "hand", "asked", "lapsed", "slip", "joke", "rush", "chat" or "dropin".
	A, B     string // Who started it, and the other.
	Floor    string // Where.
	Topic    string `json:",omitempty"` // A running joke's subject.
	Done     bool   `json:",omitempty"` // A hand given, a slip caught.
	Returned bool   `json:",omitempty"` // A hand given that settled a favour owed.
}

// shiftFloor is the floor someone works on today, or "".
func (b *Town) shiftFloor(id string) string {
	place, _, _, _, ok := b.workShiftOf(id) // staff.go
	if !ok {
		return ""
	}
	return place
}

// onShiftHere reports whether someone's shift is on now, a working day,
// and they're up and at their work.
func (b *Town) onShiftHere(id string) bool {
	e := b.Entities[id]
	place, _, start, end, ok := b.workShiftOf(id)
	if !ok || e.Kind != Actor || e.Dead || !e.aware() || b.isChild(id) || e.WalkWith != nil || e.Placement.Cell.FloorID != place || b.offWork(id, townDay(b.now)) {
		return false
	}
	m := b.ClockMinute(b.now)
	if end < start {
		return m >= start || m < end
	}
	return m >= start && m < end
}

// shiftGroups are those on shift at each place, two or more.
func (b *Town) shiftGroups() map[string][]string {
	groups := map[string][]string{}
	for _, id := range b.sortedActors() {
		if b.onShiftHere(id) {
			floor := b.Entities[id].Placement.Cell.FloorID
			groups[floor] = append(groups[floor], id)
		}
	}
	for floor, ids := range groups {
		if len(ids) < 2 {
			delete(groups, floor)
		}
	}
	return groups
}

// fond reports whether each of two likes the other well enough for a joke.
func (b *Town) fond(a, z string) bool {
	return b.Entities[a].Affection[z] >= shiftJokeFond && b.Entities[z].Affection[a] >= shiftJokeFond
}

// owes reports whether someone owes another a favour.
func (b *Town) owes(id, to string) bool { return slices.Contains(b.Entities[id].Owes, to) }

// givesHand is whether someone gives the asker a hand: a check, with their
// warmth, their liking for the asker, and a favour owed.
func (b *Town) givesHand(helper, asker string, tick int64) bool {
	e := b.Entities[helper]
	mods := []int{modifier(e.Warm), modifier(max(1, e.Affection[asker]))}
	if b.owes(helper, asker) {
		mods = append(mods, 4)
	}
	if b.distrusts(helper, asker) {
		mods = append(mods, -3)
	}
	return b.check(fmt.Sprintf("shift/hand/%s/%s", helper, asker), uint64(tick), shiftHandTarget, mods...)
}

// catchesSlip is whether someone notices another's slip: a check, with
// their eye and how careful they are.
func (b *Town) catchesSlip(id, slipper string, tick int64) bool {
	return b.check(fmt.Sprintf("shift/catch/%s/%s", id, slipper), uint64(tick), shiftCatchTarget, b.eye(id), modifier(b.Entities[id].Careful))
}

// jokeTopic is a pair's running joke, the same for them always.
func (b *Town) jokeTopic(a, z string) string {
	pair := []string{a, z}
	slices.Sort(pair)
	topics := b.wordList("shift_joke")
	return topics[seededSample(b.Seed, "shift/joke/"+pair[0]+"/"+pair[1], 0)%uint64(len(topics))]
}

// advanceShiftMoments lets something pass between two on shift, at each
// place where it's that minute, and lets an unanswered ask lapse.
func (b *Town) advanceShiftMoments(primary Event, events []Event, clock *Timeline) ([]Event, error) {
	tick := clock.Tick()
	b.now = tick
	if !b.MinuteClock {
		return events, nil
	}
	var asked []string
	for id, e := range b.Entities {
		if e.HandAsk != "" {
			asked = append(asked, id)
		}
	}
	slices.Sort(asked)
	for _, id := range asked {
		e := b.Entities[id]
		if tick-e.HandAskAt > shiftHandWait || !b.onShiftHere(id) || !b.onShiftHere(e.HandAsk) {
			x := ShiftMoment{Kind: "lapsed", A: e.HandAsk, B: id, Floor: e.Placement.Cell.FloorID}
			var err error
			if events, err = b.shiftEvent(primary, events, clock, x); err != nil {
				return nil, err
			}
		}
	}
	for _, x := range b.dropIns(tick) {
		var err error
		if events, err = b.shiftEvent(primary, events, clock, x); err != nil {
			return nil, err
		}
	}
	if b.ClockMinute(tick)%shiftMomentEvery != 0 {
		return events, nil // Looked for every few minutes, not every one: the cast is large.
	}
	groups := b.shiftGroups()
	floors := make([]string, 0, len(groups))
	for floor := range groups {
		floors = append(floors, floor)
	}
	slices.Sort(floors)
	for _, floor := range floors {
		if !b.chance("shift/moment/"+floor, uint64(tick), 100, int64(shiftMomentEvery*b.numberOf(floor, shiftMomentChance))) {
			continue
		}
		ids := slices.Clone(groups[floor])
		shuffle(b.Seed, fmt.Sprintf("shift/pair/%s/%d", floor, tick), ids)
		x, ok := b.shiftMoment(floor, ids[0], ids[1], tick)
		if !ok {
			continue
		}
		var err error
		if events, err = b.shiftEvent(primary, events, clock, x); err != nil {
			return nil, err
		}
	}
	return events, nil
}

// shiftMoment is what passes between two this minute, if anything.
func (b *Town) shiftMoment(floor, a, z string, tick int64) (ShiftMoment, bool) {
	kinds := []string{"hand", "slip"}
	if b.fond(a, z) {
		kinds = append(kinds, "joke", "joke")
	}
	if bz := b.businessOn(floor); bz != nil && b.shopOpen(bz, tick) {
		if b.slowHour(bz) || b.slowDay(bz) { // Nothing came to work with (job_chain.go).
			kinds = append(kinds, "chat") // Nobody in: they get talking.
		} else {
			kinds = append(kinds, "rush")
		}
	}
	kind := kinds[seededSample(b.Seed, "shift/kind/"+floor, uint64(tick))%uint64(len(kinds))]
	me := b.playerID()
	x := ShiftMoment{Kind: kind, A: a, B: z, Floor: floor}
	switch kind {
	case "hand":
		if a == me {
			x.A, x.B = z, a // The player asks for themselves (hand NAME).
		}
		if b.Entities[x.A].HandSoughtDay == townDay(tick) || b.Entities[x.B].HandAsk != "" || b.Entities[x.A].HandAsk != "" {
			return ShiftMoment{}, false
		}
		if x.B == me {
			x.Kind = "asked" // The player answers, or lets it pass.
			return x, true
		}
		x.Done = b.givesHand(x.B, x.A, tick)
		x.Returned = x.Done && b.owes(x.B, x.A)
	case "slip":
		x.Done = b.catchesSlip(z, a, tick)
	case "joke":
		x.Topic = b.jokeTopic(a, z)
	}
	return x, true
}

// shiftEvent records a moment, with its line.
func (b *Town) shiftEvent(primary Event, events []Event, clock *Timeline, x ShiftMoment) ([]Event, error) {
	line := b.shiftLine(x, b.playerID())
	effect := spatialEffect{kind: "shift_moment", payload: EventPayload{Shift: &x, Body: line}, message: line, entityID: x.A, entity: b.Entities[x.A]}
	event := primary.child(primary.Sequence+uint64(len(events))+1, x.A, "spatial", effect.kind, effect.payload)
	if err := b.applySpatial(&event, effect, clock); err != nil {
		return nil, err
	}
	return append(events, event), nil
}

// applyShiftMoment is what a moment changes between the two.
func (b *Town) applyShiftMoment(x ShiftMoment, tick int64) {
	pleased := func(id string) {
		e := b.Entities[id]
		feel(&e.Pleased, &e.PleasedFade, &e.Embarrassed, &e.EmbarrassedFade, b.pleasedStepFor(id), FeltPleased, FeltMorePleased, FeltEased)
		b.Entities[id] = e
	}
	// Remember the request even if the other person lets it pass.
	// Asking by hand is still a choice.
	if x.Kind == "asked" || x.Kind == "hand" {
		asker := b.Entities[x.A]
		asker.HandSoughtDay = townDay(tick)
		b.Entities[x.A] = asker
	}
	switch x.Kind {
	case "asked":
		e := b.Entities[x.B]
		e.HandAsk, e.HandAskAt = x.A, tick
		b.Entities[x.B] = e
	case "lapsed":
		e := b.Entities[x.B]
		e.HandAsk, e.HandAskAt = "", 0
		b.Entities[x.B] = e
		if b.owes(x.B, x.A) {
			b.coolTo(x.A, x.B) // Owed a favour, and not given it.
		}
	case "hand":
		if helper := b.Entities[x.B]; helper.HandAsk == x.A {
			helper.HandAsk, helper.HandAskAt = "", 0
			b.Entities[x.B] = helper
		}
		if !x.Done {
			if b.owes(x.B, x.A) {
				b.coolTo(x.A, x.B)
			}
			return
		}
		b.warmTo(x.A, x.B)
		b.trustMore(x.A, x.B)
		pleased(x.A)
		if x.Returned {
			e := b.Entities[x.B]
			e.Owes = slices.DeleteFunc(slices.Clone(e.Owes), func(id string) bool { return id == x.A })
			b.Entities[x.B] = e
		} else if !b.owes(x.A, x.B) {
			e := b.Entities[x.A]
			e.Owes = append(slices.Clone(e.Owes), x.B)
			b.Entities[x.A] = e
		}
	case "slip":
		if x.Done {
			b.warmTo(x.A, x.B)
		}
	case "joke":
		for _, p := range [][2]string{{x.A, x.B}, {x.B, x.A}} {
			e := b.Entities[p[0]]
			jokes := make(map[string]int, len(e.Jokes)+1)
			for k, v := range e.Jokes {
				jokes[k] = v
			}
			jokes[p[1]]++
			e.Jokes = jokes
			b.Entities[p[0]] = e
			pleased(p[0])
		}
	case "rush":
		pleased(x.A)
		pleased(x.B)
	case "chat", "dropin":
		b.warmTo(x.A, x.B)
		b.warmTo(x.B, x.A)
	}
}

// slowHour reports whether an open shop has nobody in but those who work
// there.
func (b *Town) slowHour(bz *Business) bool {
	for id, e := range b.Entities {
		if e.Kind == Actor && !e.Dead && e.Placement.Cell.FloorID == bz.FloorID && !worksAt(bz, id) && !b.onShiftHere(id) {
			return false
		}
	}
	return true
}

// dropIns are the carriers who, bringing a delivery in from another trade,
// stop for a word with someone on shift there: decided once for each
// delivery, the more outgoing the carrier, the likelier.
func (b *Town) dropIns(tick int64) []ShiftMoment {
	var out []ShiftMoment
	for i, d := range b.Deliveries {
		carrier := b.Entities[d.Carrier]
		if d.Stopped || carrier.Placement.Cell.FloorID != d.To || b.Entities[d.Item].Placement.HolderID != d.Carrier {
			continue
		}
		var here []string
		for _, id := range b.shiftGroups()[d.To] {
			if id != d.Carrier && b.Entities[id].aware() {
				here = append(here, id)
			}
		}
		if len(here) == 0 {
			continue
		}
		b.Deliveries = slices.Clone(b.Deliveries)
		b.Deliveries[i].Stopped = true
		if !b.chance("shift/dropin/"+d.Item, uint64(tick), maxStat, int64(carrier.Outgoing)) {
			continue
		}
		shuffle(b.Seed, fmt.Sprintf("shift/dropin/%s/%d", d.To, tick), here)
		out = append(out, ShiftMoment{Kind: "dropin", A: d.Carrier, B: here[0], Floor: d.To})
	}
	return out
}

// shiftLine is a moment as viewer is told it, or "" for nothing to tell.
func (b *Town) shiftLine(x ShiftMoment, viewer string) string {
	who := func(id string) string { return capitalize(b.theName(id)) }
	vars := map[string]string{"a": who(x.A), "b": who(x.B), "topic": x.Topic}
	you := ""
	switch viewer {
	case x.A:
		you = "-you-a"
	case x.B:
		you = "-you-b"
	}
	pick := func(id, fallback string) string { return b.fillPhrase(id, fallback, vars) }
	switch x.Kind {
	case "asked":
		if you == "-you-b" {
			return pick("shift-asked-you", "{a} asks you for a hand with {~shift_hand}.")
		}
		return pick("shift-asked", "{a} asks {b} for a hand with {~shift_hand}.")
	case "lapsed":
		if you == "-you-b" {
			return pick("shift-lapsed-you", "{a} gives up waiting for you, and manages alone.")
		}
		return ""
	case "hand":
		switch {
		case !x.Done && you == "-you-a":
			return pick("shift-hand-no-you-a", "{b} can't just now, so you manage alone.")
		case !x.Done:
			return pick("shift-hand-no", "{a} asks {b} for a hand, but {b} can't just now, and {a} manages alone.")
		case you == "-you-a":
			return pick("shift-hand-yes-you-a", "{b} gives you a hand, and it's done in no time.")
		case you == "-you-b" && x.Returned:
			return pick("shift-hand-returned-you-b", "You give {a} a hand, and the favour's returned.")
		case you == "-you-b":
			return pick("shift-hand-yes-you-b", "You give {a} a hand, and it's done in no time. {a} thanks you.")
		case x.Returned:
			return pick("shift-hand-returned", "{b} gives {a} a hand, a favour returned.")
		}
		return pick("shift-hand-yes", "{a} asks {b} for a hand with {~shift_hand}, and it's done in no time.")
	case "slip":
		switch {
		case !x.Done && you == "-you-a":
			return pick("shift-slip-missed-you-a", "You make a small slip, {~shift_slip}, and nobody notices. You put it right later.")
		case !x.Done:
			return "" // Nobody noticed: nobody tells it.
		case you == "-you-a":
			return pick("shift-slip-caught-you-a", "You make a small slip, {~shift_slip}, and {b} catches it before it goes any further.")
		case you == "-you-b":
			return pick("shift-slip-caught-you-b", "{a} makes a small slip, {~shift_slip}, and you catch it before it goes any further. {a} looks relieved.")
		}
		return pick("shift-slip-caught", "{a} makes a small slip, {~shift_slip}, and {b} catches it before it goes any further.")
	case "joke":
		times := b.Entities[x.A].Jokes[x.B] // Before this one.
		stage := "-first"
		switch {
		case times >= 3:
			stage = "-old"
		case times >= 1:
			stage = "-again"
		}
		fallback := map[string]string{
			"-first": "{a} makes a joke about {topic}, and {b} laughs.",
			"-again": "{a} brings up {topic} again, and {b} laughs all the same.",
			"-old":   "{a} only has to mention {topic} and {b} is laughing.",
		}[stage]
		switch you {
		case "-you-a":
			fallback = map[string]string{
				"-first": "You make a joke about {topic}, and {b} laughs.",
				"-again": "You bring up {topic} again, and {b} laughs all the same.",
				"-old":   "You only have to mention {topic} and {b} is laughing.",
			}[stage]
		case "-you-b":
			fallback = map[string]string{
				"-first": "{a} makes a joke about {topic}, and you laugh.",
				"-again": "{a} brings up {topic} again, and you laugh all the same.",
				"-old":   "{a} only has to mention {topic} and you're laughing.",
			}[stage]
		}
		return pick("shift-joke"+stage+you, fallback)
	case "rush":
		if you != "" {
			other := x.B
			if viewer == x.B {
				other = x.A
			}
			return b.fillPhrase("shift-rush-you", "A rush comes in, and you and {other} work side by side until it's done.", map[string]string{"other": who(other)})
		}
		return pick("shift-rush", "A rush comes in, and {a} and {b} work side by side until it's done.")
	case "chat":
		if you != "" {
			other := x.B
			if viewer == x.B {
				other = x.A
			}
			return b.fillPhrase("shift-chat-you", "It's quiet, and you and {other} get talking about {~shift_chat}.", map[string]string{"other": who(other)})
		}
		return pick("shift-chat", "It's quiet, and {a} and {b} get talking about {~shift_chat}.")
	case "dropin":
		switch you {
		case "-you-a":
			return pick("shift-dropin-you-a", "You stop for a word with {b} as you hand over the delivery.")
		case "-you-b":
			return pick("shift-dropin-you-b", "{a} comes in with a delivery, and stops for a word with you.")
		}
		return pick("shift-dropin", "{a} comes in with a delivery, and stops for a word with {b}.")
	}
	return ""
}

// shiftHeard is a moment as someone there is told it.
func (b *Town) shiftHeard(viewer string, e Event) string {
	x := e.Payload.Shift
	if e.Kind != "shift_moment" || x == nil || e.ActorID == viewer || b.Entities[viewer].Placement.Cell.FloorID != x.Floor || !b.Entities[viewer].aware() {
		return ""
	}
	return b.shiftLine(*x, viewer)
}

// handOffered reports whether someone can ask this coworker for a hand.
func (b *Town) handOffered(id, other string) bool {
	return id != other && b.onShiftHere(id) && b.onShiftHere(other) && b.Entities[other].Placement.Cell.FloorID == b.Entities[id].Placement.Cell.FloorID &&
		b.Entities[other].HandAsk == "" && b.Entities[id].HandAsk == ""
}

// planAskHand is asking a coworker for a hand.
func (b *Town) planAskHand(id, other string) (spatialEffect, *actionFailure) {
	if !b.handOffered(id, other) {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-shift-hand", "You can ask someone on shift with you for a hand.")}
	}
	x := ShiftMoment{Kind: "hand", A: id, B: other, Floor: b.Entities[id].Placement.Cell.FloorID}
	x.Done = b.givesHand(other, id, b.now)
	x.Returned = x.Done && b.owes(other, id)
	line := b.shiftLine(x, id)
	return spatialEffect{kind: "shift_moment", payload: EventPayload{Shift: &x, Body: line}, message: line, entityID: id, entity: b.Entities[id]}, nil
}

// planPitchIn is giving a hand to the coworker who asked.
func (b *Town) planPitchIn(id string) (spatialEffect, *actionFailure) {
	e := b.Entities[id]
	if e.HandAsk == "" || !b.onShiftHere(e.HandAsk) {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-shift-pitch", "Nobody's asked you for a hand just now.")}
	}
	x := ShiftMoment{Kind: "hand", A: e.HandAsk, B: id, Floor: e.Placement.Cell.FloorID, Done: true, Returned: b.owes(id, e.HandAsk)}
	line := b.shiftLine(x, id)
	return spatialEffect{kind: "shift_moment", payload: EventPayload{Shift: &x, Body: line}, message: line, entityID: id, entity: b.Entities[id]}, nil
}

// validShiftTies checks the favours, jokes and an ask kept on someone.
func (b *Town) validShiftTies(id string, e SpatialEntity) error {
	for _, other := range e.Owes {
		if other == id || b.Entities[other].Kind != Actor {
			return fmt.Errorf("invalid favour owed by %q", id)
		}
	}
	for other, n := range e.Jokes {
		if other == id || n < 1 || b.Entities[other].Kind != Actor {
			return fmt.Errorf("invalid running joke for %q", id)
		}
	}
	if e.HandAsk != "" && (e.HandAsk == id || b.Entities[e.HandAsk].Kind != Actor || e.HandAskAt < 0) || e.HandAsk == "" && e.HandAskAt != 0 {
		return fmt.Errorf("invalid ask for a hand on %q", id)
	}
	return nil
}
