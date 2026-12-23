// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// The stories a town's purposes are drawn from (docs/plans/hidden-purposes.md).
//   - An old secret: something from the town's past that the keeper did, the
//     other person was hurt or passed over by, and a witness half saw.
//   - A missing person: a cousin of the other person's left before the story
//     began, by their own choice. The keeper helped them go and promised to
//     say nothing; the witness saw them leave. The trace is on the door they
//     left by. Once the other person knows, they write, and an answer comes.
//   - A debt: the keeper owes the other person more than they can pay, has
//     hidden why, and keeps out of their way. The loan is a real one
//     (loans.go): it can be paid bit by bit, forgiven once the other person
//     knows, or left owing.
//   - A big decision: the keeper is making up their mind about their shop
//     (big_decision.go).

// purposeStory is one story. Its words are the catalog's <kind>-<id>-<part> lines.
type purposeStory struct {
	kind, id string
	shop     bool // The keeper is someone who keeps a shop, and the trace is on its door.
}

var purposeStories = []purposeStory{
	{purposeSecret, "founder", true},    // Who really began the shop.
	{purposeSecret, "letter", false},    // A letter that was never handed on.
	{purposeSecret, "thanks", false},    // Who was thanked for what somebody else did.
	{purposeSecret, "prize", false},     // Whose work won the prize.
	{purposeSecret, "clock", false},     // Something borrowed, and why two households don't speak.
	{purposeMissing, "players", false},  // Left with a company of players.
	{purposeMissing, "quarrel", false},  // Left over words said in anger.
	{purposeMissing, "study", false},    // Left to learn something nobody here took seriously.
	{purposeMissing, "promised", false}, // Left rather than live the life laid out for them.
	{purposeDebt, "cards", false},       // Lost at the card table.
	{purposeDebt, "scheme", false},      // Put into something that was going to make a fortune.
	{purposeDebt, "family", false},      // Sent to a sister who was ill.
	{purposeDebt, "roof", false},        // Given to somebody worse off.
	{purposeDecision, "tired", true},    // Whether to close: they're worn out.
	{purposeDecision, "quiet", true},    // Whether to close: the trade isn't what it was.
	{purposeDecision, "handon", true},   // Whether to hand it on.
}

// storyPrefix begins the catalog ID of each kind's lines.
var storyPrefix = map[string]string{purposeSecret: "secret-", purposeMissing: "missing-", purposeDebt: "debt-", purposeDecision: "decision-"}

func knownStory(kind, id string) bool {
	return slices.ContainsFunc(purposeStories, func(s purposeStory) bool { return s.kind == kind && s.id == id })
}

func storiesOf(kind string) []purposeStory {
	return slices.DeleteFunc(slices.Clone(purposeStories), func(s purposeStory) bool { return s.kind != kind })
}

// drawPurpose has the seed pick a kind, a story and the people in it.
func (b *Town) drawPurpose(stream string, used map[string]bool) (Purpose, bool) {
	kind := purposeKinds[seededSample(b.Seed, stream+"/kind", 0)%uint64(len(purposeKinds))]
	stories := storiesOf(kind)
	story := stories[seededSample(b.Seed, stream+"/story", 0)%uint64(len(stories))]
	people := slices.DeleteFunc(b.oldHands(), func(id string) bool { return used[id] })
	shuffle(b.Seed, stream+"/people", people)
	keeper, trace := "", ""
	for _, id := range people {
		if story.shop {
			i := slices.IndexFunc(b.Businesses, func(bz Business) bool { return bz.Worker == id && !b.notShop(&bz) && !b.isWorkplace(&bz) })
			if i < 0 {
				continue
			}
			keeper, trace = id, b.Businesses[i].Door
		} else if h := b.homeOf(id); h != nil {
			keeper, trace = id, h.Door
		}
		if keeper != "" {
			break
		}
	}
	people = slices.DeleteFunc(people, func(id string) bool { return id == keeper || b.isFamily(id, keeper) })
	if keeper == "" || len(people) < 2 {
		return Purpose{}, false
	}
	p := Purpose{Kind: kind, Story: story.id, Keeper: keeper, Other: people[0], Witness: people[1], Trace: trace}
	p.Known = map[string][]string{p.Keeper: {partKeeper}, p.Other: {partOther}, p.Witness: {partWitness}}
	if kind == purposeDecision {
		p.Decides = tickAt(int64(b.rangeFor(stream+"/decides", decisionLeast, decisionMost)), b.minutesOf(stream, decisionMinute))
		if b.handsOn(p) { // It goes to someone without a place of their own.
			i := slices.IndexFunc(people, func(id string) bool { return !b.worksShifts(id) })
			if i < 0 {
				return Purpose{}, false
			}
			people[0], people[i] = people[i], people[0]
			p.Other, p.Witness = people[0], people[1]
			p.Known = map[string][]string{p.Keeper: {partKeeper}, p.Other: {partOther}, p.Witness: {partWitness}}
		}
	}
	if kind == purposeMissing {
		p.Missing = b.absentName(stream, p.Other)
		if p.Trace = b.homeOf(p.Other).Door; p.Missing == "" {
			return Purpose{}, false
		}
	}
	return p, true
}

// absentName is a name for a cousin of this person's whom nobody here shares
// a first name with.
func (b *Town) absentName(stream, cousin string) string {
	words := strings.Fields(b.Entities[cousin].Name)
	if len(words) == 0 {
		return ""
	}
	here := map[string]bool{}
	for _, e := range b.Entities {
		if first, _, _ := strings.Cut(e.Name, " "); e.Kind == Actor {
			here[first] = true
		}
	}
	names := slices.Clone(b.givenNameList())
	shuffle(b.Seed, stream+"/missing", names)
	for _, n := range names {
		if !here[n.Name] {
			return n.Name + " " + words[len(words)-1]
		}
	}
	return ""
}

// purposeWords tells a part of a purpose, in the teller's own words.
func (b *Town) purposeWords(p Purpose, part, teller string) string {
	keeper, other := b.Entities[p.Keeper].Name, b.Entities[p.Other].Name
	first, _, _ := strings.Cut(p.Missing, " ")
	return b.lineAt(storyPrefix[p.Kind]+p.Story+"-"+part, "", map[string]string{"keeper": keeper, "other": other, "missing": p.Missing, "first": first},
		wordMoment{person: teller, key: p.Story, tick: 0})
}

// oldDaysPhraseIDs are the lines both files use.
var oldDaysPhraseIDs = func() []string {
	ids := []string{"old-days-ask", "old-days-press", "old-days-caught", "old-days-closed", "old-days-not-here", "old-days-heard",
		"old-days-forgiven", "old-days-hurt", "old-days-ordinary", "decision-listen", "decision-shrug", "old-days-wrote", "old-days-answered", "old-days-last", "old-days-years",
		"old-days-" + pastMoved, "old-days-" + pastMarried, "old-days-" + pastCourted, "old-days-" + pastHelped}
	for _, s := range purposeStories {
		for _, part := range []string{partWitness, partOther, partKeeper, "owned", "told", partTruth, partTrace} {
			ids = append(ids, storyPrefix[s.kind]+s.id+"-"+part)
		}
		if s.kind == purposeDecision {
			for _, part := range []string{swayKeep, swayChange, "after-" + endedKept, "after-" + endedChanged, "sign-" + endedKept, "sign-" + endedChanged} {
				ids = append(ids, storyPrefix[s.kind]+s.id+"-"+part)
			}
			if s.id != "handon" { // Only a shop closed for good opens again (shop_reopen.go).
				ids = append(ids, storyPrefix[s.kind]+s.id+"-sign-reopened")
			}
		}
	}
	return ids
}()
