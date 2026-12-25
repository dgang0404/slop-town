// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// A round that didn't go can be taken out late by someone at the post
// office on shift: its waiting letters then go from that minute, walked like
// any round, and the save checks (missed_round.go).
func TestAMissedRoundTakenOn(t *testing.T) {
	t.Parallel()
	for seed := int64(1); seed < 40; seed++ {
		b := townWith(t, seed, TownLarge, 0, -1, nil).town
		po := b.postOffice()
		if po == nil {
			continue
		}
		for day := int64(2); day < 60; day++ {
			rounds := b.postRoundsOn(po, day)
			for i, r := range rounds {
				if r.carrier != "" {
					continue
				}
				tick := tickOf(day, r.minute) + 15
				if i+1 < len(rounds) && b.ClockMinute(tick) >= rounds[i+1].minute-int64(b.number(postWalk)) {
					continue
				}
				var who string
				for _, id := range staffOf(po) {
					if _, _, start, end, ok := b.workShiftOf(id); ok && start <= b.ClockMinute(tick) && b.ClockMinute(tick) < end && !b.offWork(id, day) {
						who = id
						break
					}
				}
				if who == "" {
					continue
				}
				b.now = tick
				withTraits(b, who, func(e *SpatialEntity) { e.Asleep, e.WakeAt = false, 0 }) // Awake on the day, whatever the town's first morning.
				if _, ok := b.missedRound(who, tick); ok {
					t.Fatal(seed, "a missed round to take with no letters waiting")
				}
				var to string
				for _, id := range b.sortedActors() {
					if !worksAt(po, id) && b.homeAddress(id) != "" {
						to = id
						break
					}
				}
				l := letter{Post: 1 << 40, From: b.playerID(), To: to, Address: b.homeAddress(to), Body: "Hello.", Tick: tick - 60}
				before := b.letterArrives(l)
				b.Letters = append(b.Letters, l)
				m, ok := b.missedRound(who, tick)
				if !ok || m.name != r.name {
					t.Fatal(seed, "the missed round isn't there to take")
				}
				b.takeRound(who, m, tick)
				if _, ok := b.missedRound(who, tick); ok {
					t.Fatal(seed, "the round still missed once taken")
				}
				after := b.letterArrives(l)
				if after != tick+b.stopMinute(l.Address) || after >= before {
					t.Fatal(seed, "the letter doesn't go with the round taken late:", before, after, tick)
				}
				if _, set, ok := b.roundUnderway(who, tick); !ok || set != tick {
					t.Fatal(seed, "the taken round isn't under way in their hands")
				}
				if err := b.validTakenRounds(); err != nil {
					t.Fatal(seed, err)
				}
				b.TakenRounds = append(b.TakenRounds, b.TakenRounds[0])
				if b.validTakenRounds() == nil {
					t.Fatal(seed, "one round taken twice passes")
				}
				return
			}
		}
	}
	t.Skip("no missed round with someone on shift to take it")
}
