// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func runFade(b *Town, turns int) {
	for range turns {
		b.fadeRelationships()
	}
}

// Liking someone fades a step at a time, each step lasting the person's own
// seeded while (four to eight days in a full town), unless something renews
// it. Any change starts the timer again.
func TestAffectionFades(t *testing.T) {
	t.Parallel()
	const guest, clerk = "town/guest", "town/clerk"
	c := fullFeelingsTown(t, 1)
	b := c.town
	step := b.affectionStepOf(guest)
	if step < likingFadeMin || step > likingFadeMax {
		t.Fatal(step)
	}
	b.warmTo(guest, clerk)
	b.warmTo(guest, clerk)
	level := b.Entities[guest].Affection[clerk]
	if level < 2 || b.Entities[guest].AffectionFade[clerk] != step {
		t.Fatal(b.Entities[guest].Affection, b.Entities[guest].AffectionFade)
	}
	runFade(b, step-1)
	if b.Entities[guest].Affection[clerk] != level {
		t.Fatal("faded early", b.Entities[guest].Affection)
	}
	runFade(b, 1)
	if b.Entities[guest].Affection[clerk] != level-1 || b.Entities[guest].AffectionFade[clerk] != step {
		t.Fatal(b.Entities[guest].Affection, b.Entities[guest].AffectionFade)
	}
	// Being pleased again starts the timer over.
	runFade(b, step/2)
	b.warmTo(guest, clerk)
	level = b.Entities[guest].Affection[clerk]
	runFade(b, step-1)
	if b.Entities[guest].Affection[clerk] != level {
		t.Fatal("renewed affection faded early", b.Entities[guest].Affection)
	}
	runFade(b, 1+level*step)
	if b.Entities[guest].Affection != nil || b.Entities[guest].AffectionFade != nil {
		t.Fatal(b.Entities[guest].Affection, b.Entities[guest].AffectionFade)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Trust fades a step at a time, each step the person's own seeded while, and
// distrust fades back toward nothing the same way, so a lie is slowly
// forgiven.
func TestTrustAndDistrustFade(t *testing.T) {
	t.Parallel()
	const guest, clerk = "town/guest", "town/clerk"
	c := fullFeelingsTown(t, 1)
	b := c.town
	porter := workerID(t, b, 1)
	step := b.trustStepOf(guest)
	if step < trustFadeMin || step > trustFadeMax || step == b.affectionStepOf(guest) {
		t.Fatal(step, b.affectionStepOf(guest))
	}
	b.trustMore(guest, clerk)
	b.trustLess(guest, porter, lieCost)
	if b.Entities[guest].Trust[porter] != -2 || b.Entities[guest].TrustFade[porter] != step {
		t.Fatal(b.Entities[guest].Trust, b.Entities[guest].TrustFade)
	}
	runFade(b, step-1)
	if b.Entities[guest].Trust[clerk] != 1 || b.Entities[guest].Trust[porter] != -2 {
		t.Fatal("trust faded early", b.Entities[guest].Trust)
	}
	runFade(b, 1)
	if b.Entities[guest].Trust[clerk] != 0 || b.Entities[guest].Trust[porter] != -1 {
		t.Fatal(b.Entities[guest].Trust)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected the save")
	}
	runFade(b, step)
	if b.Entities[guest].Trust != nil || b.Entities[guest].TrustFade != nil {
		t.Fatal(b.Entities[guest].Trust, b.Entities[guest].TrustFade)
	}
}

// A level without a timer, or a timer without a level, is rejected.
func TestFadingIsValidated(t *testing.T) {
	t.Parallel()
	const guest, clerk = "town/guest", "town/clerk"
	for name, change := range map[string]func(*SpatialEntity){
		"level without timer": func(e *SpatialEntity) { e.Affection = map[string]int{clerk: 1} },
		"timer without level": func(e *SpatialEntity) { e.TrustFade = map[string]int{clerk: 5} },
		"timer too long": func(e *SpatialEntity) {
			e.Trust, e.TrustFade = map[string]int{clerk: 1}, map[string]int{clerk: trustFadeMax + 1}
		},
	} {
		c := fullFeelingsTown(t, 1)
		b := c.town
		e := b.Entities[guest]
		change(&e)
		b.Entities[guest] = e
		if b.Validate() == nil {
			t.Fatal("accepted", name)
		}
	}
}
