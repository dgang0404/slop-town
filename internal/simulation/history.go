// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// History before day 1 (docs/plans/inner-life.md, step 9). Before the story
// begins, the seed runs a town the player sized forward, a season at a time,
// for two to six years the seed also decides. It is a coarse run under the
// rules people live by in the story:
//   - Each season, a few pairs of grown-up townsfolk meet. People at odds
//     (kinship.go) quarrel, cooling to each other. Otherwise one helps the
//     other, who warms to them by the usual rule and trusts them a step more,
//     or now and then makes up a story the other finds out, which costs the
//     teller trust by the listener's values (values.go). Only someone who
//     isn't prickly makes things up, as in the story.
//   - Households moved into their homes, all by the last year before the
//     story, and couples courted once both were in town and later married,
//     in seasons the seed picks: the history tells how the town came to be
//     as it is, so homes, couples and children are still set directly.
//     People meet only once both have moved in.
//   - How they felt is remembered by the rules of kept memories (step 6), and
//     every memory from before the story has already settled, nudging who
//     they are.
//
// The player is new in town and the bakery's four keep their own routines, so
// the history is the townsfolk's. It is kept in the save, marked by how many
// seasons before the story each thing happened, and the chronicle tells it.
const (
	historyVersion = 91
	fewestYears    = 2
	mostYears      = 6
	seasonsPerYear = 4
	seasonMinutes  = 7 * minutesPerDay

	pastMoved    = "moved"
	pastCourted  = "courted"
	pastMarried  = "married"
	pastHelped   = "helped"
	pastQuarrel  = "quarrelled"
	pastLie      = "lied"
	memoryWed    = "wedding"
	memoryQuarel = "quarrel"
	kinStep      = 2 // People at odds (kinship.go).
)

var pastKinds = []string{pastMoved, pastCourted, pastMarried, pastHelped, pastQuarrel, pastLie}

// PastEvent is one thing that happened before the story.
type PastEvent struct {
	Season int // Seasons before the story: 1 is the season just gone.
	Kind   string
	Actor  string
	Other  string `json:",omitempty"` // Who it happened with, or the home moved into.
}

// pastTick is the minute a season before the story began, counted back from day 1.
func pastTick(season int) int64 { return -int64(season) * seasonMinutes }

// grownTownsfolk lists the living grown-up townsfolk, in order.
func (b *Bakery) grownTownsfolk() []string {
	var out []string
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); !b.isChild(id) && !b.Entities[id].Dead {
			out = append(out, id)
		}
	}
	return out
}

// addHistory runs a new town forward through the years before the story.
func (b *Bakery) addHistory() {
	if b.ContentVersion < historyVersion {
		return
	}
	years := fewestYears + int(seededSample(b.Seed, "history/years", 0)%uint64(mostYears-fewestYears+1))
	seasons := years * seasonsPerYear
	var past []PastEvent
	// How the town came to be as it is. Everyone has moved in by the last
	// year before the story, and meets people only once they have.
	arrived := map[string]int{}
	for _, h := range b.Homes {
		if members := h.household(); len(members) > 0 && b.isTownsfolk(members[0]) {
			moved := seasonsPerYear + int(seededSample(b.Seed, "history/moved/"+h.FloorID, 0)%uint64(seasons-seasonsPerYear+1))
			named := members[0]
			if i := slices.IndexFunc(members, func(id string) bool { return !b.isChild(id) }); i >= 0 && b.ContentVersion >= familyPastVersion {
				named = members[i] // A household goes by a grown-up's name.
			}
			past = append(past, PastEvent{Season: moved, Kind: pastMoved, Actor: named, Other: h.FloorID})
			for _, id := range members {
				arrived[id] = moved
			}
		}
	}
	for _, id := range b.grownTownsfolk() {
		p := b.Entities[id].Partner
		if p == "" || p < id {
			continue
		}
		if b.ContentVersion >= familyPastVersion {
			past = append(past, b.familyPast(id, p, seasons, arrived)...)
			continue
		}
		both := min(arrived[id], arrived[p]) // Courting once both are in town.
		courted := both - int(seededSample(b.Seed, "history/courted/"+id, 0)%uint64(max(both, 1)))
		past = append(past, PastEvent{Season: courted, Kind: pastCourted, Actor: id, Other: p})
		if b.Entities[id].Married && courted > 1 {
			past = append(past, PastEvent{Season: courted - 1 - int(seededSample(b.Seed, "history/married/"+id, 0)%uint64(courted-1)), Kind: pastMarried, Actor: id, Other: p})
		}
	}
	// The seasons, oldest first: who met whom, and how it went.
	grown := b.grownTownsfolk()
	for s := seasons; s >= 1 && len(grown) >= 2; s-- {
		for _, e := range past {
			if e.Season == s && e.Kind == pastMarried {
				b.pastMemory(s, e.Actor, e.Other, memoryWed, feelPleased, 2)
				b.pastMemory(s, e.Other, e.Actor, memoryWed, feelPleased, 2)
			}
		}
		for i := range max(1, len(grown)/3) {
			stream := fmt.Sprintf("history/%d/%d", s, i)
			a := grown[seededSample(b.Seed, stream+"/a", 0)%uint64(len(grown))]
			o := grown[seededSample(b.Seed, stream+"/o", 0)%uint64(len(grown))]
			if a == o || arrived[a] < s || arrived[o] < s {
				continue // One of them isn't in town yet.
			}
			kind := pastHelped
			switch {
			case b.fit(a, o) <= -kinStep:
				kind = pastQuarrel
			case seededSample(b.Seed, stream+"/kind", 0)%4 == 0 && !b.prickly(a):
				kind = pastLie
			}
			past = append(past, PastEvent{Season: s, Kind: kind, Actor: a, Other: o})
			switch kind {
			case pastHelped:
				b.warmTo(o, a)
				b.trustMore(o, a)
				b.pastMemory(s, o, a, memoryHelp, feelPleased, 1)
			case pastQuarrel:
				b.coolTo(a, o)
				b.coolTo(o, a)
				b.pastMemory(s, a, o, memoryQuarel, feelIrritated, 2)
				b.pastMemory(s, o, a, memoryQuarel, feelIrritated, 2)
			case pastLie:
				b.trustLess(o, a, b.lieCost(o, ""))
				b.coolTo(o, a)
				b.pastMemory(s, o, a, memoryLie, feelIrritated, 1)
			}
		}
	}
	slices.SortStableFunc(past, func(x, y PastEvent) int { return y.Season - x.Season })
	b.History = past
	b.advanceMemories(0) // Everything before the story has settled.
}

// pastMemory keeps how someone felt about something before the story, by
// the rules of kept memories.
func (b *Bakery) pastMemory(season int, who, about, kind, feeling string, steps int) {
	b.remember(Event{Tick: pastTick(season)}, reaction{who: who, feeling: feeling, steps: steps, about: about, kind: kind})
}

var seasonNames = [...]string{"winter", "autumn", "summer", "spring"} // Counting back from a story that begins in spring.

// pastWhen says when, before the story, a season was: “Two years before the story, in summer”.
func pastWhen(season int) string {
	years := (season + seasonsPerYear - 1) / seasonsPerYear
	name := seasonNames[(season-1)%seasonsPerYear]
	if years == 1 {
		return "The year before the story, in " + name
	}
	return capitalize(numberWord(years)) + " years before the story, in " + name
}

func numberWord(n int) string {
	words := []string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten"}
	if n >= 0 && n < len(words) {
		return words[n]
	}
	return fmt.Sprint(n)
}

// Past tells the town's history before the story, oldest first, for the chronicle.
func (b *Bakery) Past() []string {
	var out []string
	for _, e := range b.History {
		who, other := capitalize(b.called(e.Actor)), b.called(e.Other)
		var line string
		switch e.Kind {
		case pastMoved:
			line = "the household of " + b.called(e.Actor) + " moves into " + b.Address(e.Actor)
		case pastCourted:
			line = who + " and " + other + " start walking out together"
		case pastMarried:
			line = who + " and " + other + " marry"
		case pastHelped:
			line = who + " helps " + other
		case pastQuarrel:
			line = who + " and " + other + " quarrel"
		case pastLie:
			line = who + " tells " + other + " a story that isn't true, and is found out"
		}
		out = append(out, pastWhen(e.Season)+": "+line+".")
	}
	return out
}

func (b *Bakery) validHistory() error {
	if b.History == nil {
		return nil
	}
	if b.ContentVersion < historyVersion || len(b.History) == 0 {
		return fmt.Errorf("invalid history")
	}
	last := mostYears*seasonsPerYear + 1
	for _, e := range b.History {
		if e.Season < 1 || e.Season > mostYears*seasonsPerYear || e.Season > last || !slices.Contains(pastKinds, e.Kind) ||
			!b.isTownsfolk(e.Actor) || e.Kind != pastMoved && (!b.isTownsfolk(e.Other) || e.Other == e.Actor) ||
			e.Kind == pastMoved && b.homeOn(e.Other) == nil {
			return fmt.Errorf("invalid past event %v", e)
		}
		last = e.Season
	}
	return nil
}

// familyPastVersion is when a couple's past fits their home and children: a
// married couple who share a home courted and married before they moved in
// together, and parents were married before the town's recorded years, so no
// wedding is told after their children. Couples walking out from homes of
// their own court once both are in town, as before.
const familyPastVersion = 94

// familyPast is how a couple came together, as the town's past tells it.
func (b *Bakery) familyPast(id, p string, seasons int, arrived map[string]int) []PastEvent {
	home := b.homeOf(id)
	together := home != nil && home == b.homeOf(p)
	for n := 1; n <= b.townsfolkCount(); n++ {
		if parents := b.Entities[b.TownsfolkID(n)].Parents; slices.Contains(parents, id) || slices.Contains(parents, p) {
			return nil // Married long before the years the town recalls.
		}
	}
	if !together {
		both := min(arrived[id], arrived[p]) // Courting once both are in town.
		courted := both - int(seededSample(b.Seed, "history/courted/"+id, 0)%uint64(max(both, 1)))
		return []PastEvent{{Season: courted, Kind: pastCourted, Actor: id, Other: p}}
	}
	// Courted, then married, then moved in together: earlier seasons count higher.
	moved := arrived[id]
	if moved+2 > seasons {
		return nil // No room in the years recalled: married before them.
	}
	courted := moved + 2 + int(seededSample(b.Seed, "history/courted/"+id, 0)%uint64(seasons-moved-1))
	married := moved + 1 + int(seededSample(b.Seed, "history/married/"+id, 0)%uint64(courted-moved-1))
	past := []PastEvent{{Season: courted, Kind: pastCourted, Actor: id, Other: p}}
	if b.Entities[id].Married {
		past = append(past, PastEvent{Season: married, Kind: pastMarried, Actor: id, Other: p})
	}
	return past
}
