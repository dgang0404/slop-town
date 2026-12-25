// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Promises (docs/plans/rich-talk.md, step 3; owner's answer, 22 December
// 2026: only what the game can check, kept or broken by what happens). The
// first kind is meeting again: "I'll meet you back here at 4:30." The other
// agrees or not, by a check on how they feel about the one asking and their
// nature. Agreed, both have promised, and at the time each keeps it by being
// there, or breaks it by not; the one who came sees who kept it.
//   - Kept: each who came trusts the other more, and warms to them.
//   - Broken: the one who came trusts the one who didn't less.
// Townsfolk mean to come as they do to a hobby meeting, more often if
// careful, and wait about until it; the player keeps it by being there.

// Promise is a meeting someone has promised.
type Promise struct {
	With   string
	Kind   string // promiseMeet or promiseBring.
	Place  string // "floor:" and the floor, as a hobby meeting's; none for a thing to bring.
	Meet   int64  // The tick: of the meeting, or by which the thing is to be brought.
	Coming bool   // They mean to come.
}

const (
	PromiseIntent = "promise"
	promiseMeet   = "meet"
	promiseBring  = "bring"
	promiseRepay  = "repay"
	promiseHelp   = "help"
)

var promiseMeetTarget = seededNumber{"agree to meet", 8, 13} // The number to beat, for each listener, to agree to meet.

var promiseIDs = []string{"words-promise_meet", "words-promise_yes", "words-promise_no", "promise-kept", "promise-broken", "promise-missed", "promise-passed", "words-promise_bring", "words-promise_bring_reply", "words-promise_repay", "words-promise_help"}

// promiseMeetAt is when a meeting promised now would be: twenty minutes to
// an hour and a half on, on the five minutes, as a hobby meeting's.
func (b *Town) promiseMeetAt(speaker, listener string, now int64) int64 {
	at := now + 20 + int64(seededSample(b.Seed, "promise/meet/"+speaker+"/"+listener, uint64(now))%70)
	return at - at%5
}

// promiseLines is the player's or anyone's: a meeting promised, here, later,
// to someone they know, out of doors or in a shop, with no promise pending.
func (b *Town) promiseLines(speaker, listener string) []DialogueChoice {
	if speaker == listener || !b.Entities[listener].aware() || b.Entities[speaker].Promise != nil || b.Entities[listener].Promise != nil ||
		!b.knowsForTalk(speaker, listener) || b.homeAt(b.Entities[speaker].Placement.Cell) != nil {
		return nil
	}
	when := b.hobbyWhen(b.now, b.promiseMeetAt(speaker, listener, b.now))
	said := "I'll meet you back here at {when}."
	if b.hasWordList("promise_meet") {
		said = b.fillSlots("{~promise_meet}", "promise/words/"+speaker+"/"+listener+"/"+strconv.FormatInt(b.now, 10))
	}
	lines := []DialogueChoice{{Line: SpeechLine{Intent: PromiseIntent, Topic: promiseMeet, Tone: "plain"}, Words: strings.ReplaceAll(said, "{when}", when)}}
	bring := "I'll bring you a little something by tomorrow evening."
	if b.hasWordList("promise_bring") {
		bring = b.fillSlots("{~promise_bring}", "promise/bring/"+speaker+"/"+listener+"/"+strconv.FormatInt(b.now, 10))
	}
	lines = append(lines, DialogueChoice{Line: SpeechLine{Intent: PromiseIntent, Topic: promiseBring, Tone: "warm"}, Words: bring})
	if b.workplaceOf(listener) != nil && b.workplaceOf(listener) != b.workplaceOf(speaker) {
		help := "I'll come and give you a hand at work tomorrow."
		if b.hasWordList("promise_help") {
			help = b.fillSlots("{~promise_help}", "promise/help/"+speaker+"/"+listener+"/"+strconv.FormatInt(b.now, 10))
		}
		lines = append(lines, DialogueChoice{Line: SpeechLine{Intent: PromiseIntent, Topic: promiseHelp, Tone: "warm"}, Words: help})
	}
	if i := b.owed(listener, speaker); i >= 0 && !b.Debts[i].Promised && b.Debts[i].Due >= townDay(b.now) {
		lines = append(lines, DialogueChoice{Line: SpeechLine{Intent: PromiseIntent, Topic: promiseRepay, Tone: "plain"}, Words: b.repayWords(speaker, b.Debts[i].Due)})
	}
	return lines
}

// Paying back promised (step 3's leftovers; owner's answer: pay back money).
// Owing someone, you can promise to their face to pay them back by the day
// it's due: "I'll pay you back by tomorrow, I promise." The loan settles it
// as before (loans.go), a step further each way: paid in time, they warm to
// you as well as trusting you more; late, it costs two steps of trust, not one.

func (b *Town) repayWords(speaker string, due int64) string {
	when := "by tomorrow"
	if days := due - townDay(b.now); days <= 0 {
		when = "by tonight"
	} else if days > 1 {
		when = "within " + []string{"", "", "two", "three", "four", "five", "six", "seven"}[min(days, 7)] + " days"
	}
	said := "I'll pay you back {when}, I promise."
	if b.hasWordList("promise_repay") {
		said = b.fillSlots("{~promise_repay}", "promise/repay/"+speaker+"/"+strconv.FormatInt(b.now, 10))
	}
	return strings.ReplaceAll(said, "{when}", when)
}

// promiseToRepay marks a loan promised.
func (b *Town) promiseToRepay(borrower, lender string) {
	if i := b.owed(lender, borrower); i >= 0 {
		b.Debts = slices.Clone(b.Debts)
		b.Debts[i].Promised = true
	}
}

// A thing promised (step 3's leftovers; owner's answer: bring or give a
// thing). "I'll bring you a little something by tomorrow evening." It's
// offered freely, so there's nothing to agree to; the one promised answers
// in their own words. Kept by any gift from the one who promised to the one
// promised before the time, flowers turned down included: they trust and
// warm to them. Broken when the time passes with nothing given: they trust
// them less.

// bringDue is the end of tomorrow's evening, by which a thing promised now is due.
func (b *Town) bringDue(now int64) int64 {
	due := now + 24*60
	for townDay(due+1) == townDay(now+24*60) {
		due++
	}
	return min(due, now+24*60+12*60)
}

func (b *Town) bringReply(listener string) string {
	said := "Oh, you don't have to."
	if b.hasWordList("promise_bring_reply") {
		said = b.fillSlots("{~promise_bring_reply}", "promise/bring/reply/"+listener+"/"+strconv.FormatInt(b.now, 10))
	}
	return said
}

// keptBringing settles a thing promised, given before the time, or a hand
// promised at someone's work, lent before the time (lend_a_hand.go).
func (b *Town) keptBringing(event Event) {
	giver, to, kind := event.ActorID, event.Payload.HolderID, promiseBring
	switch {
	case event.Kind == "item_given" || event.Kind == "flowers_declined":
	case event.Payload.WorkHelped != "":
		to, kind = event.Payload.WorkHelped, promiseHelp
	default:
		return
	}
	p := b.Entities[giver].Promise
	if p == nil || p.Kind != kind || p.With != to {
		return
	}
	e := b.Entities[giver]
	e.Promise = nil
	b.Entities[giver] = e
	b.trustMore(to, giver)
	b.warmTo(to, giver)
}

// agreesToMeet is the listener's check: how they like and trust the one
// asking, outgoing or introverted, mood, hunger and sleep, and whether
// they're due at work by then.
func (b *Town) agreesToMeet(listener, speaker string) bool {
	e := b.Entities[listener]
	mods := []int{modifier(e.Affection[speaker]), modifier(e.Outgoing), b.BodyModifier(listener, b.now)}
	switch t := e.Trust[speaker]; {
	case t < 0:
		mods = append(mods, -3)
	case t > 0:
		mods = append(mods, modifier(t))
	}
	if e.Mood >= 2 {
		mods = append(mods, 1)
	} else if e.Mood <= -2 {
		mods = append(mods, -1)
	}
	return b.check("promise/agree/"+listener+"/"+speaker, uint64(b.now), b.numberOf(listener, promiseMeetTarget), mods...)
}

// promiseReply is the listener's answer, in their own words.
func (b *Town) promiseReply(listener string, yes bool) string {
	list, said := "promise_no", "Not today, I'm afraid."
	if yes {
		list, said = "promise_yes", "All right. I'll be here."
	}
	if b.hasWordList(list) {
		said = b.fillSlots("{~"+list+"}", "promise/reply/"+listener+"/"+strconv.FormatInt(b.now, 10))
	}
	return said
}

// notePromise is a meeting agreed: both have promised it.
func (b *Town) notePromise(event Event) {
	x := event.Payload.Dialogue
	if event.Kind != "actors_conversed" || x.Statement.Intent != PromiseIntent {
		return
	}
	speaker, listener := event.ActorID, event.Payload.Target
	if x.Statement.Topic == promiseRepay {
		b.promiseToRepay(speaker, listener)
		return
	}
	if x.Statement.Topic == promiseBring || x.Statement.Topic == promiseHelp {
		e := b.Entities[speaker]
		e.Promise = &Promise{With: listener, Kind: x.Statement.Topic, Meet: b.bringDue(event.Tick), Coming: true}
		b.Entities[speaker] = e
		return
	}
	if x.Delivery != "yes" {
		return
	}
	meet := b.promiseMeetAt(speaker, listener, event.Tick)
	place := "floor:" + b.Entities[speaker].Placement.Cell.FloorID
	for _, pair := range [][2]string{{speaker, listener}, {listener, speaker}} {
		e := b.Entities[pair[0]]
		e.Promise = &Promise{With: pair[1], Kind: promiseMeet, Place: place, Meet: meet, Coming: b.hobbyComing(pair[0], pair[1], meet)}
		if e.Promise.Coming && b.isTownsfolk(pair[0]) {
			e.PausedUntil = max(e.PausedUntil, meet) // They wait about, as for a hobby meeting.
		}
		b.Entities[pair[0]] = e
	}
}

func (b *Town) atPromise(id string, p *Promise) bool {
	e := b.Entities[id]
	return e.aware() && e.HeldUntil == 0 && "floor:"+e.Placement.Cell.FloorID == p.Place
}

// seesPerson reports whether this person has the other in view.
func (b *Town) seesPerson(id, other string) bool {
	view, err := b.sightOf(Scope{b.WorldID, "watch"}, id)
	return err == nil && view.hasTarget(other)
}

// applyPromises settles meetings due this minute: each who came sees who
// kept it, and trusts them more, or the one who didn't less.
func (b *Town) applyPromises(primary Event, events []Event, clock *Timeline) ([]Event, error) {
	tick := clock.Tick()
	for _, id := range b.sortedActors() {
		p := b.Entities[id].Promise
		if p != nil && (p.Kind == promiseBring || p.Kind == promiseHelp) && p.Meet == tick {
			e := b.Entities[id]
			e.Promise = nil
			b.Entities[id] = e
			b.trustLess(p.With, id, 1) // Nothing brought by the time (keptBringing).
			continue
		}
		if p == nil || p.Kind != promiseMeet || p.Meet != tick || id > p.With {
			continue
		}
		other := p.With
		q := b.Entities[other].Promise
		here := map[string]bool{id: b.atPromise(id, p), other: q != nil && b.atPromise(other, q)}
		// Who set out to keep it: one who didn't, and happens to be along the
		// street, broke it all the same.
		meant := map[string]bool{id: p.Coming || id == b.playerID(), other: q != nil && (q.Coming || other == b.playerID())}
		for _, who := range []string{id, other} {
			e := b.Entities[who]
			e.Promise = nil
			b.Entities[who] = e
		}
		for _, pair := range [][2]string{{id, other}, {other, id}} {
			me, them := pair[0], pair[1]
			if !here[me] {
				continue
			}
			verdict, line, fallback := "kept", "promise-kept", "{who} is here, as promised."
			switch {
			case here[them] && !b.seesPerson(me, them) && meant[them]:
				// Both came, but to different ends of the place: a missed
				// meeting, nobody's fault, so trust stays as it was.
				verdict, line, fallback = "missed", "promise-missed", "You wait about, but don't see {who}."
			case here[them] && !meant[them]:
				// Only passing by, on their way somewhere else: broken all the same.
				verdict, line, fallback = "broken", "promise-passed", "{who} goes by without stopping."
				b.trustLess(me, them, 1)
				b.keepMissed(me, them, tick)
			case here[them]:
				b.trustMore(me, them)
				b.warmTo(me, them)
				if b.isTownsfolk(me) { // Met as promised: they come over and keep the other company a while, as on a visit (seek.go).
					e := b.Entities[me]
					day := townDay(tick)
					e.Outing, e.OutingDay, e.VisitedDay = seekPrefix+them, day, day
					e.VisitUntil = tick + 1 + b.visitLength(me, day)
					b.Entities[me] = e
				}
			default:
				verdict, line, fallback = "broken", "promise-broken", "You waited, but {who} didn't come."
				b.trustLess(me, them, 1)
				b.keepMissed(me, them, tick) // To bring up on a later day (follow_ups.go).
			}
			body := ""
			if me == b.playerID() {
				body = b.fillPhrase(line, fallback, map[string]string{"who": capitalized(b.theName(them))})
			}
			effect := spatialEffect{kind: "promise_settled", entityID: me, entity: b.Entities[me], message: body,
				payload: EventPayload{Target: them, Body: body, Verdict: verdict, Stream: promiseMeet}}
			action := primary.child(primary.Sequence+uint64(len(events))+1, me, "spatial", effect.kind, effect.payload)
			if err := b.applySpatial(&action, effect, clock); err != nil {
				return nil, err
			}
			events = append(events, action)
		}
	}
	return events, nil
}

func validPromise(b *Town, id string, p *Promise) error {
	if p == nil {
		return nil
	}
	if _, ok := b.Entities[p.With]; !ok || p.With == id || p.Meet < 1 ||
		p.Kind == promiseMeet && !strings.HasPrefix(p.Place, "floor:") || p.Kind != promiseMeet && p.Place != "" || p.Kind != promiseMeet && p.Kind != promiseBring && p.Kind != promiseHelp {
		return fmt.Errorf("invalid promise kept by %q", id)
	}
	return nil
}
