// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

func townForTimeOff(t *testing.T, season int, seed int64) *Coordinator {
	t.Helper()
	c, err := fullTown(TownSetup{Town: TownLarge, SeasonDays: season}).NewCoordinator(Scope{"town", "main"}, seed)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Over a year everybody who works gets most of their six weeks, never over five working
// days in a row, and no place is left with nobody.
func TestTownsfolksTimeOff(t *testing.T) {
	t.Parallel()
	for _, season := range []int{RealSeason, 7} {
		b := townForTimeOff(t, season, 7).town
		full, workers, none, all, sizes := b.timeOffDays(), 0, 0, 0, map[int]bool{}
		if season == RealSeason && full != 30 {
			t.Fatal("days in a year", full)
		}
		for _, id := range b.sortedActors() {
			if id == b.playerID() || !b.worksShifts(id) {
				continue
			}
			workers++
			had, wanted, row, longest := 0, 0, 0, 0
			for day := int64(1); day <= b.daysPerYear(); day++ {
				if b.dayOff(id, day) {
					if b.onTimeOff(id, day) {
						t.Fatal(id, "spends a paid day on a free one")
					}
					continue
				}
				if b.wantsOff(id, day) {
					wanted++
				}
				if row++; !b.onTimeOff(id, day) {
					row = 0
					continue
				}
				had++
				longest = max(longest, row)
				if !b.offWork(id, day) || !b.coverFor(id, day) {
					t.Fatal(id, "off, with nobody there, on day", day)
				}
			}
			sizes[longest] = true
			if all += had; had == 0 {
				none++
			}
			if longest > timeOffInRow || wanted != full {
				t.Fatal(id, "had", had, "wanted", wanted, "of", full, "and", longest, "in a row")
			}
		}
		t.Log("season", season, "workers", workers, "with no cover all year", none, "days each", all/workers, "longest breaks", sizes)
		if workers == 0 || none > workers/2 || season == RealSeason && len(sizes) < 4 {
			t.Fatal("hardly anybody gets away", none, "of", workers, sizes)
		}
	}
}

// The player asks for days, by name, in a row and by date; the rules hold; and the wage
// comes all the same.
func TestAskingForTimeOff(t *testing.T) {
	t.Parallel()
	c := townForTimeOff(t, RealSeason, 7)
	b := c.town
	me := b.playerID()
	var bz *Business
	for i := range b.Businesses {
		if len(b.Businesses[i].Helpers) > 1 && !b.isWorkplace(&b.Businesses[i]) {
			bz = &b.Businesses[i]
			break
		}
	}
	if bz == nil {
		t.Fatal("nowhere with three")
	}
	e := b.Entities[me]
	e.Contract = &Contract{Floor: bz.FloorID, Role: b.kindOf(bz).Job}
	b.Entities[me] = e
	b.now = tickAt(1, 6*60)
	ask := func(said string) (string, bool) {
		t.Helper()
		args, ok := TimeOffWords(said)
		if !ok {
			t.Fatal("not read:", said)
		}
		effect, no := b.planTimeOff(me, b.Entities[me], args)
		if no != nil {
			return no.message, false
		}
		b.Entities[me] = effect.entity
		if strings.ContainsAny(effect.message, "{}") {
			t.Fatal(effect.message)
		}
		return effect.message, true
	}
	works := func(from int64) int64 { // The next day they'd work with somebody to cover.
		for d := from; ; d++ {
			if !b.dayOff(me, d) && b.coverFor(me, d) {
				return d
			}
		}
	}
	day := works(3)
	said, ok := ask("time off " + strings.ToLower(b.dayWords(day)))
	t.Log(said)
	if !ok || !b.offWork(me, day) || b.timeOffLeft(me, day) != 29 {
		t.Fatal(said, b.Entities[me].TimeOff)
	}
	if said, ok := ask("day off " + b.calendarDay(day-1).DayMonth()); ok || !strings.Contains(said, "already") {
		t.Fatal(said)
	}
	for d := day; d < day+7; d++ {
		if b.dayOff(me, d) {
			if said, ok := ask("time off " + b.dayWords(d)); ok || !strings.Contains(said, "free day") {
				t.Fatal(said)
			}
			break
		}
	}
	if said, ok := ask("take time off 6 days from 14 July"); ok || !strings.Contains(said, "in a row") {
		t.Fatal(said)
	}
	for _, bad := range []string{"time off someday", "time off 0 days from tomorrow", "time off 99 days from tomorrow"} {
		if said, ok := ask(bad); ok || !strings.Contains(said, "Say which day") {
			t.Fatal(bad, said)
		}
	}
	if said, ok := ask("time off 29 february"); ok {
		t.Fatal(said)
	}
	booked := false
	for _, month := range []string{"april", "may", "june", "july", "august"} {
		if said, booked = ask("time off a week from 10 " + month); booked {
			break
		}
	}
	t.Log(said)
	if !booked || b.timeOffLeft(me, 1) != 24 {
		t.Fatal(said, b.Entities[me].TimeOff)
	}
	if said, ok := ask("cancel time off " + b.dayWords(day)); !ok || b.offWork(me, day) || b.timeOffLeft(me, 1) != 25 {
		t.Fatal(said, b.Entities[me].TimeOff)
	}
	if err := b.validTimeOff(me, b.Entities[me]); err != nil {
		t.Fatal(err)
	}
	// Paid for a day they're not there.
	if _, ok := ask("time off " + b.dayWords(day)); !ok {
		t.Fatal("can't have it back")
	}
	_, end := b.contractedHours(me, *e.Contract, bz)
	if fund := b.wageFund(bz); fund != nil {
		*fund = 10000
	}
	was := b.Entities[me].Money
	b.shiftPay(me, *e.Contract, tickAt(day, end))
	if b.hasMoney() && b.Entities[me].Money <= was {
		t.Fatal("not paid for a paid day off")
	}
	line, days, free := b.TimeOffNow(Scene{Observation: Observation{ObserverID: me}, tick: b.now})
	t.Log(line, days, free)
	if len(days) == 0 || len(free) == 0 || slices.ContainsFunc(free, func(d string) bool { return slices.Contains(days, d) }) {
		t.Fatal(line, days, free)
	}
}

// People talk of time off that's coming and that's been, and the lines fill in.
func TestTalkOfTimeOff(t *testing.T) {
	t.Parallel()
	b := townForTimeOff(t, RealSeason, 7).town
	seen := map[string]int{}
	for _, id := range b.sortedActors() {
		if id == b.playerID() || !b.worksShifts(id) {
			continue
		}
		for day := int64(1); day < 60; day++ {
			b.now = tickAt(day, 10*60)
			kind, keep := b.timeOffThread(id, b.threadKey(id, b.playerID()))
			if kind == "" {
				continue
			}
			if seen[kind]++; seen[kind] == 1 {
				t.Log(b.threadLine(kind, "open", id, keep))
			}
			for _, part := range threadParts {
				if line := b.threadLine(kind, part, id, keep); line == "" || strings.ContainsAny(line, "{}_") {
					t.Fatal("unfilled:", kind, part, line)
				}
			}
		}
	}
	t.Log(seen)
	if seen[threadOffSoon] == 0 || seen[threadOffBack] == 0 {
		t.Fatal(seen)
	}
}
