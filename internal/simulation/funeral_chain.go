// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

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
func (b *Town) nextCaller(day int64) string {
	m := b.Mystery
	if m == nil || !m.Done || day <= b.callingDay() || day > b.callingDay()+int64(b.number(callingWeek)) {
		return ""
	}
	if who, ok := b.nextCalled[day]; ok {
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
		if !b.isTownsfolk(id) || id == m.Victim || e.Dead || b.isChild(id) || b.mourns(id) != "" || slices.Contains(family, id) {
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
		pick := might[seededSample(b.Seed, "grief/next-caller", uint64(day))%uint64(len(might))]
		if b.check("grief/goes/"+pick, uint64(day), b.rangeFor("grief/goes/"+pick, 8, 13), modifier(b.Entities[pick].Warm)) {
			who = pick
		}
	}
	if b.nextCalled == nil {
		b.nextCalled = map[int64]string{}
	}
	b.nextCalled[day] = who
	return who
}
