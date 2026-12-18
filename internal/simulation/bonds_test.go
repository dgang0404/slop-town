// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestBondAttractionAndConsent(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	a, z := b.playerID(), firstUnattached(b)
	withTraits(b, z, func(e *SpatialEntity) { e.Identity = "trans woman" })
	withTraits(b, a, func(e *SpatialEntity) { e.Attraction = "men"; e.DrawnTo = map[string]int{z: maxDrawn} })
	if b.willing(a, z, 1) {
		t.Fatal("incompatible")
	}
	withTraits(b, a, func(e *SpatialEntity) { e.Attraction = "women" })
	if !b.willing(a, z, 1) {
		t.Fatal("swept away")
	}
	withTraits(b, a, func(e *SpatialEntity) {
		e.Attraction = "no one"
		e.Affection = map[string]int{z: maxAffection}
		e.Trust = nil
	})
	if b.canFancy(a, z) || !b.willing(a, z, 1) {
		t.Fatal("companionship")
	}
	b.declined(a, z, 1)
	if b.willing(a, z, 2) {
		t.Fatal("ignored a refusal")
	}
	withTraits(b, z, func(e *SpatialEntity) { e.Parents = []string{a} })
	if b.willing(a, z, 100) || b.canFancy(z, a) {
		t.Fatal("family")
	}
}

func TestBondSharedTrip(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	for _, a := range []string{b.playerID(), b.TownsfolkID(2)} {
		z := b.TownsfolkID(1)
		b.now = 20
		b.arrangeTrip(a, z, "date", b.now)
		trip := b.Entities[z].OutTogether
		if b.businessOn(trip.Place) == nil {
			t.Fatal(trip)
		}
		b.finishTrip(a, z, true)
		for _, p := range [][2]string{{a, z}, {z, a}} {
			r := b.Entities[p[0]].Bonds[p[1]]
			if r.Outings != 1 || r.LastOuting != trip.Place {
				t.Fatal(r)
			}
		}
	}
}

func TestBondMovingIn(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	a, z := b.playerID(), firstUnattached(b)
	b.beginWalkingOut(a, z, 1)
	former := b.homeOf(z).FloorID
	b.moveTogether(a, z)
	if b.homeOf(a) != b.homeOf(z) || !b.homeOn(former).Vacant {
		t.Fatal("homes unchanged")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestFeltLossWeights(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	a, z := b.playerID(), firstUnattached(b)
	b.beginWalkingOut(a, z, 1)
	b.now = tickAt(2, 300)
	drift := b.lossWeight(a, z, "drift", true, false)
	b.now = tickAt(1500, 300)
	if b.lossWeight(a, z, "betrayal", false, false) <= drift || b.deathSteps(a, z, true) <= drift {
		t.Fatal("duration and ending had no effect")
	}
}

func TestBondSeededCoupleCanPart(t *testing.T) {
	for seed := int64(1); seed <= 12; seed++ {
		b := villageAt(t, Easy, seed).town
		for _, a := range b.sortedActors() {
			e := b.Entities[a]
			z := e.Partner
			if !e.Married {
				continue
			}
			b.separate(a, z, 1)
			if !b.Entities[z].Bonds[a].Separated {
				t.Fatal("not separated")
			}
			b.endTie(a, z, "divorce", 3)
			if b.Entities[z].Partner != "" || b.Entities[a].Married {
				t.Fatal("still together")
			}
			if err := b.Validate(); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatal("no married couple")
}

func TestSevenLove(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	a, z := b.playerID(), firstUnattached(b)
	for lean := range shadowCount {
		for _, scene := range []string{"draw", "flirt", "date", "outing", "quarrel", "mend", "split"} {
			if leanInfluence(lean, b.Entities[a], b.Entities[z], traitMiddle, scene) == 0 {
				t.Fatal(shadowNames[lean], scene)
			}
		}
	}
	b.Shadow.Counts = []int{shadowCount}
	b.Shadow.Rest = 1
	b.Shadow.Triggered = 1
	b.declined(a, z, 1)
	if b.willing(a, z, 1) {
		t.Fatal("leaning overrode refusal")
	}
}
