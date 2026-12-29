// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// Jobs as a chain (supply chains, "chains beyond goods", jobs first; owner,
// 24 December 2026): every job is a link, with someone before it and someone
// who depends on it.
//   - A slow day. Where the day's delivery never came, there's little to do:
//     the staff have a slow hour of it, and chat (shift_moments.go). They
//     already say why when asked (shortageWords).
//   - Brought, and counted on. Whoever takes a delivery in counts the times
//     its carrier brought it; every few, they trust the carrier a step more.
//     Help with a delivery that didn't come already earns the trust of the
//     one helped (trust_earned.go).
// The same for the player as for anyone.

var broughtTrust = seededNumber{"brought trust", 3, 6} // Deliveries brought before the one taking them in trusts the carrier a step more.

// slowDay reports whether a business's delivery never came today.
func (b *Town) slowDay(bz *Business) bool {
	day := townDay(b.now)
	return slices.ContainsFunc(b.Shortages, func(s Shortage) bool { return s.Floor == bz.FloorID && s.Day == day && !s.Short })
}

// broughtIn counts a delivery brought to whoever took it in, and trusts the
// carrier a step more every few.
func (b *Town) broughtIn(taker, carrier string) {
	if taker == "" || carrier == "" || taker == carrier || b.Entities[taker].Kind != Actor {
		return
	}
	b.tipFor(taker, carrier, "delivery") // job_tips.go
	n := 0
	b.changeBond(taker, carrier, func(r *Bond) {
		r.Brought++
		n = r.Brought
	})
	if n%b.numberOf(taker, broughtTrust) == 0 {
		b.trustMore(taker, carrier)
	}
}
