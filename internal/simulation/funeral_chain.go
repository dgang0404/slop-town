// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strconv"
)

// Funerals as a chain (supply chains, "chains beyond goods", funerals third;
// owner, 24 December 2026): a death, the undertaker's and the graveyard, and
// the mourners and callers, with the chain saying who's next. Already there:
// the callers of the day after the death, the condolence book, the funeral
// and the graveside (grief.go, undertaker.go, graveside.go). New:
//   - Who's next. For a seeded week after that first day, one more caller a
//     day looks in on the bereaved: someone fond of the dead or of the
//     family, or warm, who hasn't called yet, picked by the seed.
//   - A link can break. The one whose day it is may not go, by their
//     nature; that day nobody calls.

var callingWeek = seededNumber{"calling week", 5, 8} // Days after the first that one more caller a day looks in.

// nextCaller is who looks in on the bereaved on a day after the first, or ""
// for nobody: picked once a day from those who might, and going by their
// nature.
func (b *Town) nextCaller(m Passing, day int64) string {
	if !m.Done || day <= b.callingDay(m) || day > b.callingDay(m)+int64(b.number(callingWeek)) {
		return ""
	}
	key := m.Victim + "/" + strconv.FormatInt(day, 10)
	if who, ok := b.nextCalled[key]; ok {
		return who
	}
	home := b.homeOf(m.Victim)
	if home == nil {
		return ""
	}
	family := home.household()
	var might []string
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if !b.isTownsfolk(id) || id == m.Victim || e.Dead || b.isChild(id) || b.mournsFor(id, m.Victim) || !b.ofMystery(m) && id == m.By || slices.Contains(family, id) {
			continue
		}
		called := slices.ContainsFunc(family, func(f string) bool { return slices.Contains(b.Entities[f].Condoled, id) })
		fond := b.likes(id, m.Victim) || slices.ContainsFunc(family, func(f string) bool { return b.likes(id, f) })
		if !called && (fond || b.warm(id)) {
			might = append(might, id)
		}
	}
	who := ""
	if len(might) > 0 {
		pick := might[seededSample(b.Seed, b.passingKey(m, "grief/next-caller"), uint64(day))%uint64(len(might))]
		if b.check(b.passingKey(m, "grief/goes/"+pick), uint64(day), b.rangeFor("grief/goes/"+pick, 8, 13), modifier(b.Entities[pick].Warm)) {
			who = pick
		}
	}
	if b.nextCalled == nil {
		b.nextCalled = map[string]string{}
	}
	b.nextCalled[key] = who
	return who
}
