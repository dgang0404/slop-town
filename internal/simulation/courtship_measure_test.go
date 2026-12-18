// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
	"time"
)

// A matched cohort, including towns without a hopeful. Use the ordinary
// resolver and long waits, discarding receipts only after each commit.
func TestCourtshipOverThreeWeeks(t *testing.T) {
	scenario(t)
	for seed := int64(1); seed <= 32; seed++ {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			started := time.Now()
			c := townWith(t, seed, TownTown, 0, -1, nil)
			s := State{Clock: c.clock, Town: c.town}
			ids := c.town.sortedActors()
			hopes := map[string]int64{}
			for _, id := range ids {
				a := s.Town.Entities[id]
				if a.Kind == Actor && !a.Dead && !s.Town.isChild(id) && a.Goal == goalLove && a.GoalMet == 0 && a.Partner == "" {
					hopes[id] = 0
				}
			}
			type pair = [2]string
			formed, split, rows, mended := map[pair]bool{}, map[pair]bool{}, map[pair]bool{}, map[pair]bool{}
			casual := map[pair]bool{}
			dated := map[string]bool{}
			outings := 0
			var seq uint64
			var left int
			scenes := map[string]bool{}
			for tick := 0; tick < 21*minutesPerDay; tick++ {
				if left == 0 {
					left = min(21*minutesPerDay-tick, maxWaitMinutes)
				}
				p := spatialProposal(c, fmt.Sprint("long-wait-", tick), ActionWait, ActionArgs{Minutes: left})
				r, next := s.Resolve(c.scope, seq, player, p, nil)
				if next == nil {
					t.Fatal(tick, r.Status, r.Message)
				}
				seq += uint64(len(next.Events))
				left--
				if !r.ContinueWalk {
					left = 0
				}
				for _, e := range next.Events {
					x := e.Payload.Dialogue
					if x.Statement.Intent != "bond" && e.Kind != "walked_out" {
						continue
					}
					a, b := e.ActorID, e.Payload.Target
					key := pair{min(a, b), max(a, b)}
					if trip := s.Town.Entities[a].OutTogether; x.Statement.Topic == "outing" && trip != nil && trip.Topic == "casual" && trip.Other == b {
						casual[key] = true
						outings++
						for _, id := range []string{a, b} {
							if _, ok := hopes[id]; ok {
								dated[id] = true
							}
						}
					}
					if s.Town.Entities[a].Partner == b {
						switch x.Statement.Topic {
						case "quarrel":
							rows[key] = true
						case "mend":
							if x.Delivery == "yes" {
								mended[key] = true
							}
						}
					}
					tag := x.Statement.Topic + "/" + x.Delivery
					if !scenes[tag] && x.Reply != "" {
						t.Logf("scene %d tick=%d %s %s / %s · %s / %s", seed, tick+1, tag, s.Town.Entities[a].Name, s.Town.Entities[b].Name, x.Words, x.Reply)
						scenes[tag] = true
					}
				}
				for _, id := range ids {
					before, after := s.Town.Entities[id].Partner, next.Town.Entities[id].Partner
					if before == after {
						continue
					}
					if before != "" {
						split[pair{min(id, before), max(id, before)}] = true
					}
					if after != "" {
						formed[pair{min(id, after), max(id, after)}] = true
						if day, ok := hopes[id]; ok && day == 0 {
							hopes[id] = townDay(int64(tick + 1))
						}
					}
				}
				s = next.State
				if (tick+1)%(7*minutesPerDay) == 0 {
					t.Logf("seed %d day %d elapsed %s", seed, (tick+1)/minutesPerDay, time.Since(started))
				}
			}
			var days []int64
			end := 0
			for _, id := range ids {
				if day := hopes[id]; day > 0 {
					days = append(days, day)
					if s.Town.Entities[id].Partner != "" {
						end++
					}
				}
			}
			t.Logf("dates seed=%d casual=%d outings=%d dated=%d", seed, len(casual), outings, len(dated))
			t.Logf("cohort seed=%d hopeful=%d found=%d end=%d formed=%d rows=%d mended=%d split=%d days=%v elapsed=%s", seed, len(hopes), len(days), end, len(formed), len(rows), len(mended), len(split), days, time.Since(started))
			if err := s.Town.Validate(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// How often is there even a possible match at the start? Count eligibility
// only, without guessing who will actually meet, feel anything or agree.
func TestCourtshipOpportunities(t *testing.T) {
	scenario(t)
	total, possible, autonomous := 0, 0, 0
	for seed := int64(1); seed <= 32; seed++ {
		b := townWith(t, seed, TownTown, 0, -1, nil).town
		compatible := func(id, z string) bool {
			pref := b.Entities[id].Attraction
			return b.courtshipFree(id) && b.adults(id, z) && (b.canFancy(id, z) || pref == "no one" || pref == "none")
		}
		for _, id := range b.sortedActors() {
			e := b.Entities[id]
			if !b.courtshipFree(id) || e.Goal != goalLove || e.GoalMet != 0 {
				continue
			}
			total++
			all, npcs := 0, 0
			for _, z := range b.sortedActors() {
				if !compatible(id, z) || !compatible(z, id) {
					continue
				}
				all++
				if z != b.playerID() && id != b.playerID() {
					npcs++
				}
			}
			if all > 0 {
				possible++
			}
			if npcs > 0 {
				autonomous++
			}
			t.Logf("seed %d %s candidates %d without player input %d", seed, e.Name, all, npcs)
		}
	}
	t.Logf("hopefuls %d possible %d without player input %d", total, possible, autonomous)
}
