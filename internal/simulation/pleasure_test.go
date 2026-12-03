// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestPleasureDiffersByPerson(t *testing.T) {
	var warm, prickly []int
	paces, joys, warmJoys := map[int]bool{}, map[int]bool{}, map[int]bool{}
	for seed := range int64(40) {
		b := &Bakery{Seed: seed, ContentVersion: pleasureVersion, MinuteClock: true, ClockRules: feelingsOnTownTime,
			Entities: map[string]SpatialEntity{}}
		for _, id := range []string{player, "bakery/guest"} {
			for _, warmth := range []int{2, 5, 8} {
				b.Entities[id] = SpatialEntity{Kind: Actor, Warm: warmth}
				pace, joy := b.PleasureOf(id)
				if pace < 1 || pace > b.mostPleasedStep() || joy < 1 || joy > maxFeeling {
					t.Fatal(seed, id, pace, joy)
				}
				paces[pace], joys[joy] = true, true
				if warmth == 8 {
					warm = append(warm, pace)
					warmJoys[joy] = true
				} else if warmth == 2 {
					prickly = append(prickly, pace)
				}
				// It changes the actual feeling, not just the developer description.
				b.react(reaction{who: id, feeling: feelPleased, steps: joy})
				if e := b.Entities[id]; e.Pleased != joy || e.PleasedFade != pace {
					t.Fatal(seed, id, e.Pleased, e.PleasedFade, pace, joy)
				}
			}
		}
	}
	if len(paces) < 10 || len(joys) != 2 || len(warmJoys) != 2 || mean(warm) <= mean(prickly) {
		t.Fatal("pleasure doesn't differ by nature and seed", len(paces), joys, mean(warm), mean(prickly))
	}
}

func TestThanksCanLeaveSomeoneUnmoved(t *testing.T) {
	c := townWith(t, 1, TownVillage, 0, 0, nil)
	b := c.bakery
	for _, id := range []string{player, "bakery/guest"} {
		withTraits(b, id, func(e *SpatialEntity) { e.Warm = 2 })
		moved, unmoved := 0, 0
		for seq := uint64(1); seq <= 40; seq++ {
			withTraits(b, id, func(e *SpatialEntity) {
				e.Pleased, e.PleasedFade, e.Embarrassed, e.EmbarrassedFade = 0, 0, 0, 0
			})
			events := []Event{{Sequence: seq, Kind: "actors_conversed", ActorID: id,
				Payload: EventPayload{Dialogue: Exchange{Reply: "Thank you."}}}}
			want := b.thanksPleases(events[0])
			b.advanceGroupFeelings(events)
			if got := b.Entities[id].Pleased > 0; got != want {
				t.Fatal(id, seq, "thanks didn't follow the person's response", got, want)
			}
			if want {
				moved++
			} else {
				unmoved++
				if events[0].Payload.Felt != "" {
					t.Fatal("an unfelt pleasure was announced", events[0])
				}
			}
			if b.thanksPleases(events[0]) != want {
				t.Fatal("retry changed the response")
			}
		}
		if moved == 0 || unmoved == 0 {
			t.Fatal(id, moved, unmoved)
		}
		withTraits(b, id, func(e *SpatialEntity) { e.Warm = 8 })
		if !b.thanksPleases(Event{ActorID: id}) {
			t.Fatal("warm person shrugged off thanks")
		}
	}
}

func TestPleasureFadesAndRestoresAtItsOwnPace(t *testing.T) {
	c := townWith(t, 1, TownVillage, 0, 0, nil)
	b := c.bakery
	b.react(reaction{who: player, feeling: feelPleased, steps: 2})
	pace := b.pleasedStepFor(player)
	if !restores(t, b, c) {
		t.Fatal(b.Validate())
	}
	for range pace {
		b.advanceGroupFeelings(nil)
	}
	if e := b.Entities[player]; e.Pleased != 1 || e.PleasedFade != pace {
		t.Fatal("pleasure didn't fade at its own pace", e.Pleased, e.PleasedFade)
	}
	for range pace {
		b.advanceGroupFeelings(nil)
	}
	if e := b.Entities[player]; e.Pleased != 0 || e.PleasedFade != 0 {
		t.Fatal("pleasure didn't pass", e.Pleased, e.PleasedFade)
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Pleased, e.PleasedFade = 1, b.mostPleasedStep()+1 })
	if b.Validate() == nil {
		t.Fatal("accepted an impossible pleasure duration")
	}
}

func TestOlderTownsKeepTheirPleasureRules(t *testing.T) {
	c := townWith(t, 1, TownVillage, 0, 0, nil)
	b := c.bakery
	b.ContentVersion = pleasureVersion - 1
	for _, warmth := range []int{2, 8} {
		withTraits(b, player, func(e *SpatialEntity) { e.Warm = warmth })
		if b.pleasedStepFor(player) != 60 || b.goalJoyFor(player) != goalJoy || !b.thanksPleases(Event{ActorID: player}) {
			t.Fatal("older town's pleasure changed")
		}
	}
	if pace, joy := b.PleasureOf(player); pace != 0 || joy != 0 {
		t.Fatal("new pleasure profile in an older town")
	}
}
