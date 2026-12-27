// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// After the first day's callers, one more a day looks in on the bereaved
// for a week: someone fond or warm who hasn't called, or nobody, when the
// link breaks (funeral_chain.go).
func TestWhosNextToCall(t *testing.T) {
	t.Parallel()
	looked, broke := 0, 0
	for seed := range int64(12) {
		c, found := untilFound(t, seed)
		if !found {
			continue
		}
		b := c.town
		m := b.Mystery
		if !m.Done || b.homeOf(m.Victim) == nil {
			continue
		}
		mourners := 0
		for _, id := range b.homeOf(m.Victim).household() {
			if b.mourns(id) != "" && !b.Entities[id].Dead {
				mourners++
			}
		}
		if mourners == 0 {
			continue
		}
		if b.nextCaller(b.Mystery.Passing, b.callingDay(b.Mystery.Passing)) != "" {
			t.Fatal(seed, "a next caller on the first day")
		}
		for day := b.callingDay(b.Mystery.Passing) + 1; day <= b.callingDay(b.Mystery.Passing)+int64(b.number(callingWeek)); day++ {
			who := b.nextCaller(b.Mystery.Passing, day)
			if who == "" {
				broke++
				continue
			}
			if b.mourns(who) != "" || who == m.Victim || b.isChild(who) {
				t.Fatal(seed, "a mourner or a child as the next caller")
			}
			if to := b.callOn(who, tickAt(day, 17*60)); to == "" || b.mourns(to) == "" {
				t.Fatal(seed, "the next caller has nobody to call on", day)
			}
			if b.callOn(who, tickAt(day+20, 17*60)) != "" {
				t.Fatal(seed, "still calling weeks on")
			}
			looked++
		}
		if b.nextCaller(b.Mystery.Passing, b.callingDay(b.Mystery.Passing)+int64(b.number(callingWeek))+1) != "" {
			t.Fatal(seed, "a caller after the week")
		}
	}
	if looked == 0 {
		t.Fatal("nobody ever looked in after the first day")
	}
	t.Log("looked in", looked, "nobody", broke)
}
