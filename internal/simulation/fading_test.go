// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func runFade(b *Town, turns int) {
	for range turns {
		b.fadeRelationships()
	}
}

// Liking someone fades a step every half day on town time unless something
// renews it. Any change starts the timer again.
func TestAffectionFades(t *testing.T) {
	t.Parallel()
	const guest, clerk = "town/guest", "town/clerk"
	c := feelingsTown(t, 1)
	b := c.town
	if b.ContentVersion != latestTableVersion || b.affectionStep() != 12*60 {
		t.Fatal(b.ContentVersion, b.affectionStep())
	}
	b.warmTo(guest, clerk)
	b.warmTo(guest, clerk)
	if b.Entities[guest].Affection[clerk] != 2 || b.Entities[guest].AffectionFade[clerk] != 12*60 {
		t.Fatal(b.Entities[guest].Affection, b.Entities[guest].AffectionFade)
	}
	runFade(b, 12*60-1)
	if b.Entities[guest].Affection[clerk] != 2 {
		t.Fatal("faded early", b.Entities[guest].Affection)
	}
	runFade(b, 1)
	if b.Entities[guest].Affection[clerk] != 1 || b.Entities[guest].AffectionFade[clerk] != 12*60 {
		t.Fatal(b.Entities[guest].Affection, b.Entities[guest].AffectionFade)
	}
	// Being pleased again starts the timer over.
	runFade(b, 600)
	b.warmTo(guest, clerk)
	runFade(b, 600)
	if b.Entities[guest].Affection[clerk] != 2 {
		t.Fatal("renewed affection faded early", b.Entities[guest].Affection)
	}
	runFade(b, 120+12*60)
	if b.Entities[guest].Affection != nil || b.Entities[guest].AffectionFade != nil {
		t.Fatal(b.Entities[guest].Affection, b.Entities[guest].AffectionFade)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Trust fades a step a day, and distrust fades back toward nothing the same
// way, so a lie is slowly forgiven.
func TestTrustAndDistrustFade(t *testing.T) {
	t.Parallel()
	const guest, clerk, porter = "town/guest", "town/clerk", "town/porter"
	c := feelingsTown(t, 1)
	b := c.town
	b.trustMore(guest, clerk)
	b.trustLess(guest, porter, lieCost)
	if b.Entities[guest].Trust[porter] != -2 || b.Entities[guest].TrustFade[porter] != 24*60 {
		t.Fatal(b.Entities[guest].Trust, b.Entities[guest].TrustFade)
	}
	runFade(b, 12*60)
	if b.Entities[guest].Trust[clerk] != 1 || b.Entities[guest].Trust[porter] != -2 {
		t.Fatal("trust faded at the affection rate", b.Entities[guest].Trust)
	}
	runFade(b, 12*60)
	if b.Entities[guest].Trust[clerk] != 0 || b.Entities[guest].Trust[porter] != -1 {
		t.Fatal(b.Entities[guest].Trust)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected the save")
	}
	runFade(b, 24*60)
	if b.Entities[guest].Trust != nil || b.Entities[guest].TrustFade != nil {
		t.Fatal(b.Entities[guest].Trust, b.Entities[guest].TrustFade)
	}
}

// Before version 57 nothing fades and there are no timers.
func TestNoFadingBeforeItsVersion(t *testing.T) {
	t.Parallel()
	const guest, clerk = "town/guest", "town/clerk"
	c := feelingsTown(t, 1)
	b := c.town
	b.ContentVersion = witnessReactsVersion
	b.warmTo(guest, clerk)
	b.trustLess(guest, clerk, lieCost)
	runFade(b, 24*60*2)
	if e := b.Entities[guest]; e.Affection[clerk] != 1 || e.Trust[clerk] != -2 || e.AffectionFade != nil || e.TrustFade != nil {
		t.Fatal(e.Affection, e.Trust, e.AffectionFade, e.TrustFade)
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
			e.Trust, e.TrustFade = map[string]int{clerk: 1}, map[string]int{clerk: 24*60 + 1}
		},
	} {
		c := feelingsTown(t, 1)
		b := c.town
		e := b.Entities[guest]
		change(&e)
		b.Entities[guest] = e
		if b.Validate() == nil {
			t.Fatal("accepted", name)
		}
	}
	c := feelingsTown(t, 1)
	b := c.town
	b.ContentVersion = witnessReactsVersion
	e := b.Entities[guest]
	e.Affection, e.AffectionFade = map[string]int{clerk: 1}, map[string]int{clerk: 5}
	b.Entities[guest] = e
	if b.Validate() == nil {
		t.Fatal("accepted timers before version 57")
	}
}
