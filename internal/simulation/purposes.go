// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Hidden purposes (docs/plans/hidden-purposes.md): what a town is secretly
// about. The seed makes them with the town, and nothing announces them: they
// can be found out, missed or ignored.
//   - How many. One in a village or a town, and more as the population grows,
//     one for each seeded 40 to 80 townsfolk, as with the town's stories
//     (town_story.go). A mystery pack's murder counts as one.
//   - The parts. Each is about a few people. The one it is mostly about, the
//     keeper, knows all of it; the other, and a witness, each know a part;
//     and some ordinary thing in plain sight bears it out (the trace).
//   - Finding out. Asked about the old days, someone who knows a part tells
//     it to a person they trust, when nobody else is near to hear. With
//     anyone else they change the subject. Anyone can look at the trace.
//     Two parts are enough to see the whole of it.
//   - Telling. Townsfolk tell people they trust in the same way, unasked, as
//     the seed and their natures have it. Who knows what is kept for player
//     and townsfolk alike.
//   - Acting on it. Anyone who knows the whole of it, and isn't the keeper,
//     can tell the other person, which ends it.
//   - Fairness. When the town is made, a draw is taken again until there are
//     people to ask who could come to trust a stranger, and a trace on the
//     street where anyone can see it.
const (
	purposeSecret   = "old-secret" // The kinds (purpose_stories.go).
	purposeMissing  = "missing-person"
	purposeDebt     = "debt"
	purposeDecision = "decision"

	oldDaysIntent  = "old_days"     // Asking about the old days.
	tellPartIntent = "tell_old_day" // Telling a part unasked.
	pressedPart    = "pressed"      // The keeper was asked by someone who knows something.

	partWitness = "witness"
	partOther   = "other"
	partKeeper  = "keeper"
	partTrace   = "trace"
	partTruth   = "truth" // All of it, told by someone it isn't about.

	endedOwned = "owned_up" // The keeper told the other person.
	endedTold  = "told"     // Someone else told the other person.
	endedOut   = "came_out" // Enough of the town knew.

	endedPaid     = "paid" // A debt's only.
	endedForgiven = "forgiven"

	settledYears = 2 // Years in town that make someone part of its old days.
)

var purposeKinds = []string{purposeSecret, purposeMissing, purposeDebt, purposeDecision}

// OldDaysLine asks someone about the town's past.
var OldDaysLine = SpeechLine{Topic: "old-days", Intent: oldDaysIntent, Tone: "curious"}

// Purpose is one thing the town is secretly about. Nothing in it is shown to
// players.
type Purpose struct {
	Kind    string
	Story   string // Which story of its kind.
	Keeper  string
	Other   string
	Witness string
	Trace   string              // What bears it out: an entity on the street.
	Known   map[string][]string // Who knows which parts, sorted.
	Pressed string              `json:",omitempty"` // Who first asked the keeper, knowing something.
	Ended   string              `json:",omitempty"`
	EndTick int64               `json:",omitempty"`
	Draw    int                 `json:",omitempty"` // How many times the seed drew again to make it fair.
	// A missing person's only.
	Missing string `json:",omitempty"` // Their name: they aren't in town.
	Answer  int64  `json:",omitempty"` // When an answer comes to the letter they were sent.
	Came    bool   `json:",omitempty"` // It has come.
	// A decision's only (big_decision.go).
	Decides int64          `json:",omitempty"` // When they make up their mind.
	Sway    map[string]int `json:",omitempty"` // Who has said what: 1 for the change, -1 for leaving things be.
	// A shop closed for good (shop_reopen.go).
	Reopens  int64  `json:",omitempty"` // When somebody new may take it on.
	Reopened string `json:",omitempty"` // Who did.
}

func (p Purpose) about(id string) bool { return id == p.Keeper || id == p.Other }

func (p Purpose) knows(id, part string) bool { return slices.Contains(p.Known[id], part) }

// knowsWhole reports whether someone can see the whole of it.
func (p Purpose) knowsWhole(id string) bool {
	return p.knows(id, partKeeper) || p.knows(id, partTruth) || len(p.Known[id]) >= 2
}

// purposeCount is how many purposes this town has, the murder apart.
func (b *Town) purposeCount() int {
	folk := b.townsfolkCount()
	per := b.rangeFor("purpose/per", storyPerLeast, storyPerMost)
	n := max(1, (folk+per-1)/per)
	if b.Mystery != nil {
		n--
	}
	return n
}

// oldHands are the grown-ups who have been in town long enough to be part of
// its past, or every grown-up if too few have.
func (b *Town) oldHands() []string {
	moved := map[string]int{}
	for _, e := range b.History {
		if e.Kind == pastMoved {
			moved[e.Other] = e.Season
		}
	}
	grown := b.grownTownsfolk()
	old := slices.DeleteFunc(slices.Clone(grown), func(id string) bool {
		h := b.homeOf(id)
		return h == nil || moved[h.FloorID] < settledYears*seasonsPerYear
	})
	if len(old) < 2*purposePeople {
		return grown
	}
	return old
}

const purposePeople = 3

// addPurposes makes the seed's decisions, once the town and its doors are there.
func (b *Town) addPurposes() {
	used := map[string]bool{}
	if m := b.Mystery; m != nil {
		used[m.Victim], used[m.Culprit] = true, true
	}
	var made []Purpose
	for n := range b.purposeCount() {
		for draw := range maxDraws {
			p, ok := b.drawPurpose(drawStream(fmt.Sprint("purpose/", n), draw), used)
			p.Draw = draw
			if !ok || b.unfair(p) != "" {
				continue
			}
			used[p.Keeper], used[p.Other], used[p.Witness] = true, true, true
			b.leaveTrace(p)
			if p.Kind == purposeDebt {
				b.oweFromBefore(p, n)
			}
			made = append(made, p)
			break
		}
	}
	b.Purposes = made
}

// unfair says why a purpose couldn't be found out by somebody with no
// standing and no special trait, or "".
func (b *Town) unfair(p Purpose) string {
	people := []string{p.Keeper, p.Other, p.Witness}
	for i, id := range people {
		if !b.isTownsfolk(id) || b.isChild(id) || b.Entities[id].Dead || slices.Contains(people[:i], id) {
			return "it isn't about three grown-ups"
		}
	}
	for _, id := range []string{p.Other, p.Witness} {
		if b.distrusts(id, b.playerID()) || b.isFamily(id, p.Keeper) {
			return "someone who knows a part would never tell it"
		}
	}
	if p.Kind == purposeDecision && !b.decidable(p) {
		return "there's nothing they could decide"
	}
	if p.Kind == purposeDebt && (!b.hasMoney() || b.owed(p.Other, p.Keeper) >= 0) {
		return "there's no money to owe"
	}
	door, ok := b.Entities[p.Trace]
	if !ok || door.Kind != Door || door.CloseDetail != "" || b.homeAt(door.Placement.Cell) != nil || b.businessAt(door.Placement.Cell) != nil {
		return "nothing on the street bears it out"
	}
	return ""
}

// oweFromBefore makes the debt, lent before the story began: the money is
// long gone, and it is more than the keeper has in their purse.
func (b *Town) oweFromBefore(p Purpose, n int) {
	key := fmt.Sprint("purpose/", n, "/debt")
	amount := max(b.loanAmount()*int64(b.rangeFor(key, 4, 9)), b.Entities[p.Keeper].Money+b.loanAmount())
	b.Debts = append(slices.Clip(b.Debts), Debt{Lender: p.Other, Borrower: p.Keeper,
		Amount: amount, Day: 1, Due: int64(b.rangeFor(key+"/due", 1+dueLeast, 1+dueMost))})
}

// avoids reports whether someone keeps out of this person's way today: they
// owe them, and haven't said why they can't pay.
func (b *Town) avoids(id, other string) bool {
	for i, p := range b.Purposes {
		if p.Kind == purposeDebt && p.Ended == "" && p.Pressed == "" && id == p.Keeper && other == p.Other {
			key := fmt.Sprint("purpose/", i, "/avoids")
			return b.chance(key, uint64(townDay(b.now)), 100, int64(b.rangeFor(key+"/most", 55, 85)))
		}
	}
	return false
}

// leaveTrace puts what bears a purpose out where it can be seen.
func (b *Town) leaveTrace(p Purpose) {
	door := b.Entities[p.Trace]
	door.CloseDetail = b.purposeWords(p, partTrace, "")
	b.Entities[p.Trace] = door
}

// oldDaysLines offers the question to people who know each other.
func (b *Town) oldDaysLines(speaker, listener string) []DialogueChoice {
	if len(b.Purposes) == 0 || b.isChild(listener) || !b.knowsForTalk(speaker, listener) {
		return nil
	}
	var choices []DialogueChoice
	for i, p := range b.Purposes {
		choices = append(choices, b.swayLines(i, speaker, listener)...)
		if b.couldTellOther(p, speaker, listener) {
			choices = append(choices, DialogueChoice{Line: SpeechLine{Topic: purposeTopic(i, partTruth), Intent: tellPartIntent, Tone: "low"}, Words: b.purposeWords(p, "told", speaker)})
		}
	}
	key := "old-days-ask"
	for _, p := range b.Purposes {
		if p.Ended == "" && p.Keeper == listener && len(p.Known[speaker]) > 0 && speaker != p.Other {
			key = "old-days-press" // They know something, and it's about this person.
		}
	}
	return append(choices, DialogueChoice{Line: OldDaysLine, Words: b.oldDaysWords(key, speaker, listener, nil)})
}

// couldTellOther reports whether someone knows enough to tell the other person.
func (b *Town) couldTellOther(p Purpose, id, other string) bool {
	return p.Ended == "" && other == p.Other && id != p.Keeper && id != other && p.knowsWhole(id) && !p.knowsWhole(other)
}

func (b *Town) oldDaysWords(key, id, other string, vars map[string]string) string {
	return b.lineAt(key, "", vars, wordMoment{person: id, key: other, tick: townDay(b.now)})
}

// partToTell is the part of this purpose someone would tell this person, if any.
func (b *Town) partToTell(p Purpose, teller, hearer string) string {
	if p.Kind == purposeDecision && p.Ended != "" || // Settled: there's nothing left to tell.
		p.knowsWhole(hearer) || p.about(hearer) || teller == hearer {
		return ""
	}
	part := ""
	switch {
	case teller == p.Keeper:
		if len(p.Known[hearer]) == 0 {
			return "" // They don't bring it up themselves.
		}
		part = partKeeper
	case teller == p.Other:
		part = partOther
	case teller == p.Witness:
		part = partWitness
	case p.knowsWhole(teller):
		part = partTruth
	}
	if part == "" || p.knows(hearer, part) {
		return ""
	}
	return part
}

// answerOldDays answers someone asking about the old days.
func (b *Town) answerOldDays(x *Exchange, speaker, listener string) {
	x.Statement = OldDaysLine
	closed := ""
	for i, p := range b.Purposes {
		if p.Answer != 0 && listener == p.Other {
			key := "old-days-wrote" // Glad to speak of it now.
			if p.Came {
				key = "old-days-answered"
			}
			first, _, _ := strings.Cut(p.Missing, " ")
			x.Reply = b.oldDaysWords(key, listener, speaker, map[string]string{"first": first})
			return
		}
		if p.Kind == purposeDecision && p.Ended != "" && listener == p.Keeper {
			x.Reply = b.purposeWords(p, "after-"+p.Ended, listener)
			return
		}
		part := b.partToTell(p, listener, speaker)
		switch {
		case part != "" && (p.Ended != "" || b.trusts(listener, speaker) && b.nobodyNear(listener, speaker)):
			x.Reply = b.purposeWords(p, part, listener)
			x.Statement.Topic = purposeTopic(i, part)
			return
		case p.Ended == "" && listener == p.Keeper && len(p.Known[speaker]) > 0 && speaker != p.Other:
			x.Reply = b.oldDaysWords("old-days-caught", listener, speaker, nil)
			x.Statement.Topic = purposeTopic(i, pressedPart)
			return
		case part != "" && b.trusts(listener, speaker):
			closed = "old-days-not-here"
		case closed == "" && p.Ended == "" && !p.knowsWhole(speaker) && (p.about(listener) || listener == p.Witness):
			closed = "old-days-closed"
		}
	}
	if closed == "" {
		x.Reply = b.ownPast(listener, speaker)
		return
	}
	x.Reply = b.oldDaysWords(closed, listener, speaker, nil)
}

// nobodyNear reports whether these two can talk unheard, as far as the one
// telling can see.
func (b *Town) nobodyNear(teller, hearer string) bool {
	at := b.Entities[teller].Placement.Cell
	for id, e := range b.Entities {
		if id == teller || id == hearer || e.Kind != Actor || !e.aware() ||
			e.Placement.HolderID != "" || e.Placement.Cell.FloorID != at.FloorID {
			continue
		}
		if b.withinEarshot(id, at, conversationReach) {
			return false
		}
	}
	return true
}

// ownPast is something ordinary from someone's own years in town (history.go).
func (b *Town) ownPast(id, asker string) string {
	var own []PastEvent
	for _, e := range b.History {
		switch {
		case e.Kind == pastMoved && b.homeOf(id) != nil && b.homeOf(id).FloorID == e.Other,
			(e.Kind == pastMarried || e.Kind == pastCourted) && (e.Actor == id || e.Other == id) && asker != e.Actor && asker != e.Other,
			e.Kind == pastHelped && e.Other == id && e.Actor != asker:
			own = append(own, e)
		}
	}
	if len(own) == 0 {
		return b.oldDaysWords("old-days-ordinary", id, asker, nil)
	}
	e := own[seededSample(b.Seed, "old-days/"+id+"/"+asker, uint64(townDay(b.now)))%uint64(len(own))]
	who := e.Other
	if who == id {
		who = e.Actor
	}
	vars := map[string]string{"when": b.seasonsAgo(e.Season)}
	if e.Kind != pastMoved {
		vars["name"] = b.theName(who)
	}
	return b.oldDaysWords("old-days-"+e.Kind, id, asker, vars)
}

// seasonsAgo is a past season as someone would say it: “last winter”.
func (b *Town) seasonsAgo(season int) string {
	name := b.seasonNamed(int64(-season)) // Counting back from the story's first.
	years := (season + seasonsPerYear - 1) / seasonsPerYear
	if years == 1 {
		return b.fillPhrase("old-days-last", "last "+name, map[string]string{"season": name})
	}
	return b.fillPhrase("old-days-years", numberWord(years)+" years ago, in "+name, map[string]string{"years": numberWord(years), "season": name})
}

func purposeTopic(i int, part string) string { return strconv.Itoa(i) + "/" + part }

// purposeOf reads a topic back: which purpose, and which part.
func (b *Town) purposeOf(topic string) (int, string, bool) {
	n, part, ok := strings.Cut(topic, "/")
	i, err := strconv.Atoi(n)
	return i, part, ok && err == nil && i >= 0 && i < len(b.Purposes)
}

// purposeTalk is what a townsperson says to another about the old days,
// unasked: owning up, asking the keeper, or telling someone they trust.
func (b *Town) purposeTalk(id, other string) (spatialEffect, bool) {
	day := uint64(townDay(b.now))
	e := b.Entities[id]
	for i, p := range b.Purposes {
		key := fmt.Sprint("purpose/", i, "/")
		if p.Ended != "" || b.isChild(other) || len(p.Known[id]) == 0 {
			continue
		}
		if id == p.Keeper && other == p.Other {
			odds := b.rangeFor(key+"own", 15, 40) + e.Warm - e.Nerves
			if p.Pressed != "" && !p.knowsWhole(other) && b.nobodyNear(id, other) && b.chance(key+"owns", day, 100, int64(max(1, odds))) {
				x := Exchange{Words: b.purposeWords(p, "owned", id), Statement: SpeechLine{Topic: purposeTopic(i, partKeeper), Intent: tellPartIntent, Tone: "low"}}
				x.Reply = b.oldDaysWords(b.ownedReply(i), other, id, nil)
				if p.Kind == purposeDecision {
					x.Reply = b.answerSway(other, id)
				}
				return b.socialEffect(id, other, x), true
			}
			continue
		}
		if other == p.Keeper && p.Kind == purposeDecision {
			if effect, ok := b.residentSway(i, id, other); ok {
				return effect, true
			}
			continue
		}
		if other == p.Keeper {
			odds := b.rangeFor(key+"ask/"+id, 5, 20) + e.Outgoing
			if p.Pressed == "" && id != p.Other && p.knowsWhole(id) && b.chance(key+"asks/"+id, day, 100, int64(odds)) {
				x := Exchange{Words: b.oldDaysWords("old-days-press", id, other, nil)}
				b.answerOldDays(&x, id, other)
				return b.socialEffect(id, other, x), true
			}
			continue
		}
		if b.couldTellOther(p, id, other) && b.nobodyNear(id, other) &&
			b.chance(key+"tells-them/"+id, day, 100, int64(max(1, b.rangeFor(key+"tell-them/"+id, 5, 20)+e.Warm-e.Nerves))) {
			return b.tellOther(i, id, other), true
		}
		part := b.partToTell(p, id, other)
		odds := b.rangeFor(key+"tell/"+id, 5, 25) + e.Outgoing - e.Careful
		if part == "" || !b.trusts(id, other) || !b.nobodyNear(id, other) || !b.chance(key+"tells/"+id+"/"+other, day, 100, int64(max(1, odds))) {
			continue
		}
		x := Exchange{Words: b.purposeWords(p, part, id), Reply: b.oldDaysWords("old-days-heard", other, id, nil),
			Statement: SpeechLine{Topic: purposeTopic(i, part), Intent: tellPartIntent, Tone: "low"}}
		return b.socialEffect(id, other, x), true
	}
	return spatialEffect{}, false
}

// tellOther is someone telling the other person what they have put together.
func (b *Town) tellOther(i int, id, other string) spatialEffect {
	p := b.Purposes[i]
	return b.socialEffect(id, other, Exchange{Words: b.purposeWords(p, "told", id), Reply: b.oldDaysWords("old-days-heard", other, id, nil),
		Statement: SpeechLine{Topic: purposeTopic(i, partTruth), Intent: tellPartIntent, Tone: "low"}})
}

// ownedReply is how the other person takes being told.
func (b *Town) ownedReply(i int) string {
	if b.forgives(i) {
		return "old-days-forgiven"
	}
	return "old-days-hurt"
}

// forgives reports whether the other person will forgive the keeper, by
// their nature and how they feel about them.
func (b *Town) forgives(i int) bool {
	p := b.Purposes[i]
	e := b.Entities[p.Other]
	key := fmt.Sprint("purpose/", i, "/forgiven")
	return b.check(key, 0, b.rangeFor(key+"/target", 8, 14), modifier(e.Warm), e.Affection[p.Keeper]/2, e.Trust[p.Keeper]/2) // rolls.go
}

// notePurpose keeps who learned what from a talk, or from a close look.
func (b *Town) notePurpose(event Event) {
	if len(b.Purposes) == 0 {
		return
	}
	if event.Kind == "target_examined" {
		for i, p := range b.Purposes {
			door := b.Entities[p.Trace].Placement.Cell
			if p.Trace == event.Payload.Target && inReach(b.Entities[event.ActorID].Placement.Cell, door) && !b.dimAt(door) {
				b.learnPart(i, event.ActorID, partTrace, event.Tick)
			}
		}
		return
	}
	line := event.Payload.Dialogue.Statement
	i, part, ok := b.purposeOf(line.Topic)
	if ok && line.Intent == swayIntent {
		b.noteSway(i, event.ActorID, part)
		return
	}
	if !ok || line.Intent != oldDaysIntent && line.Intent != tellPartIntent {
		return
	}
	teller, hearer := event.ActorID, event.Payload.Target
	if line.Intent == oldDaysIntent {
		teller, hearer = hearer, teller
	}
	if teller == b.Purposes[i].Keeper && hearer != b.Purposes[i].Other && b.Purposes[i].Pressed == "" && b.Purposes[i].Ended == "" {
		b.changePurpose(i, func(p *Purpose) { p.Pressed = hearer })
	}
	if part == pressedPart {
		return
	}
	b.learnPart(i, hearer, part, event.Tick)
	if b.Purposes[i].Kind == purposeDecision {
		return // It's settled when they decide, whoever knows.
	}
	if p := b.Purposes[i]; teller == p.Keeper && hearer == p.Other && p.Ended == "" {
		b.endPurpose(i, endedOwned, event.Tick)
	} else if hearer == p.Other && part == partTruth && p.Ended == "" {
		b.endPurpose(i, endedTold, event.Tick)
	}
}

func (b *Town) learnPart(i int, id, part string, tick int64) {
	if b.Purposes[i].knows(id, part) {
		return
	}
	b.changePurpose(i, func(p *Purpose) {
		p.Known = maps.Clone(p.Known)
		p.Known[id] = append(slices.Clone(p.Known[id]), part)
		slices.Sort(p.Known[id])
	})
	p := b.Purposes[i]
	if p.Ended != "" || p.Kind == purposeDecision {
		return
	}
	whole := 0
	for who := range p.Known {
		if !p.about(who) && p.knowsWhole(who) {
			whole++
		}
	}
	if whole >= b.enoughToComeOut(i) {
		b.endPurpose(i, endedOut, tick)
	}
}

// enoughToComeOut is how many people must know the whole of it before it is
// common talk: a seeded quarter to half of the grown-ups it isn't about, and
// no more than a seeded five to ten in a bigger town.
func (b *Town) enoughToComeOut(i int) int {
	key := fmt.Sprint("purpose/", i, "/out")
	share := (len(b.grownTownsfolk()) - 2) * b.rangeFor(key+"/share", 25, 50) / 100
	return max(2, min(share, b.rangeFor(key, 5, 10)))
}

// endPurpose settles what it did to the two it was about.
func (b *Town) endPurpose(i int, how string, tick int64) {
	b.changePurpose(i, func(p *Purpose) {
		p.Ended, p.EndTick = how, tick
		if p.Kind == purposeMissing { // Now they know where to write.
			p.Answer = tick + int64(b.rangeFor(fmt.Sprint("purpose/", i, "/answer"), 3, 10))*minutesPerDay
		}
	})
	p := b.Purposes[i]
	if p.Kind == purposeDebt && how != endedPaid && how != endedOut && b.forgives(i) {
		b.changePurpose(i, func(p *Purpose) { p.Ended = endedForgiven })
		b.forgiveDebt(p.Other, p.Keeper)
		b.warmTo(p.Keeper, p.Other)
		b.trustMore(p.Keeper, p.Other)
		return
	}
	if how == endedPaid || how == endedOwned && b.forgives(i) {
		b.warmTo(p.Other, p.Keeper)
		b.trustMore(p.Other, p.Keeper)
		return
	}
	b.coolTo(p.Other, p.Keeper)
	b.trustLess(p.Other, p.Keeper, 1)
}

// forgiveDebt lets a loan go.
func (b *Town) forgiveDebt(lender, borrower string) {
	if i := b.owed(lender, borrower); i >= 0 {
		b.Debts = slices.Delete(slices.Clone(b.Debts), i, i+1)
		if len(b.Debts) == 0 {
			b.Debts = nil
		}
	}
}

// purposeRounds runs each minute: an answer to a letter comes in its time,
// and a debt paid off is over.
func (b *Town) purposeRounds(tick int64) {
	for i, p := range b.Purposes {
		if p.Kind == purposeDecision && p.Ended == "" && tick >= p.Decides {
			b.decide(i, tick)
			continue
		}
		if p.Kind == purposeDecision && p.Ended == endedChanged && p.Reopens != 0 && p.Reopened == "" && tick >= p.Reopens {
			b.reopen(i, tick) // shop_reopen.go
			continue
		}
		if p.Kind == purposeDebt && p.Ended == "" && b.owed(p.Other, p.Keeper) < 0 {
			b.endPurpose(i, endedPaid, tick)
			continue
		}
		if p.Answer == 0 || p.Came || tick < p.Answer {
			continue
		}
		b.changePurpose(i, func(p *Purpose) { p.Came = true })
		if e := b.Entities[p.Other]; !e.Dead {
			b.moveMood(p.Other, &e, 2)
			b.Entities[p.Other] = e
		}
	}
}

// changePurpose replaces a purpose: an earlier state of the town shares the list.
func (b *Town) changePurpose(i int, change func(*Purpose)) {
	b.Purposes = slices.Clone(b.Purposes)
	change(&b.Purposes[i])
}

func (b *Town) validPurposes() error {
	parts := []string{partWitness, partOther, partKeeper, partTrace, partTruth}
	for _, p := range b.Purposes {
		if !knownStory(p.Kind, p.Story) || b.Entities[p.Trace].Kind != Door ||
			!slices.Contains([]string{"", endedOwned, endedTold, endedOut, endedPaid, endedForgiven, endedKept, endedChanged}, p.Ended) || (p.Ended == "") != (p.EndTick == 0) ||
			p.Pressed != "" && b.Entities[p.Pressed].Kind != Actor || p.Draw < 0 || p.Draw >= maxDraws ||
			!p.knows(p.Keeper, partKeeper) || !p.knows(p.Other, partOther) || !p.knows(p.Witness, partWitness) {
			return fmt.Errorf("invalid hidden purpose %q", p.Story)
		}
		if (p.Ended == endedPaid || p.Ended == endedForgiven) && p.Kind != purposeDebt {
			return fmt.Errorf("%q ended as a debt", p.Story)
		}
		if missing := p.Kind == purposeMissing; missing != (p.Missing != "") || (p.Answer != 0) != (missing && p.Ended != "") || p.Came && p.Answer == 0 {
			return fmt.Errorf("invalid missing person in %q", p.Story)
		}
		if err := b.validDecision(p); err != nil { // big_decision.go
			return err
		}
		for _, id := range []string{p.Keeper, p.Other, p.Witness} {
			if !b.townsperson(id) || b.isChild(id) {
				return fmt.Errorf("hidden purpose %q is about %q", p.Story, id)
			}
		}
		for id, known := range p.Known {
			if b.Entities[id].Kind != Actor || len(known) == 0 || !slices.IsSorted(known) ||
				slices.ContainsFunc(known, func(part string) bool { return !slices.Contains(parts, part) }) {
				return fmt.Errorf("invalid knowledge of %q for %q", p.Story, id)
			}
		}
	}
	return nil
}
