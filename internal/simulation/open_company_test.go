// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func openPair(t *testing.T, b *Town) (string, string) {
	t.Helper()
	a, z := closePair(t, b)
	return a, z
}

func TestOpenAgreementNeedsBothToSayYes(t *testing.T) {
	plain := townWith(t, 42, TownVillage, 0, -1, nil).town
	if len(plain.openLines(plain.playerID(), "nobody")) != 0 {
		t.Fatal("the base town offered an open agreement")
	}
	agreed, refused := 0, 0
	for seed := int64(1); seed <= 24; seed++ {
		b := closeTown(t, seed)
		if !hasClosePair(b) {
			continue
		}
		a, z := openPair(t, b)
		if !b.wantsOpen(a) || !b.wantsOpen(z) {
			b.applyOpen(Event{ActorID: a, Tick: b.now, Payload: EventPayload{Target: z, Dialogue: Exchange{
				Statement: SpeechLine{Topic: "ask", Intent: openIntent}, Delivery: "no",
			}}})
			if b.openAgreed(a, z) {
				t.Fatal("a no opened the agreement", seed)
			}
			refused++
			continue
		}
		b.finishOpen(a, z, "ask", true, b.now)
		if !b.openAgreed(a, z) {
			t.Fatal("two yeses did not open the agreement", seed)
		}
		agreed++
		// A date inside the agreement is not a secret.
		if !b.openAllowsDate(a, z) {
			t.Fatal("partners lost their own agreement", seed)
		}
	}
	if agreed == 0 || refused == 0 {
		t.Fatalf("want and exclusivity did not both appear: agreed %d refused %d", agreed, refused)
	}
}

func TestASecretDateStaysCheatingWithoutAnAgreement(t *testing.T) {
	b := closeTown(t, 7)
	if !hasClosePair(b) {
		t.Skip("no pair")
	}
	a, z := openPair(t, b)
	other := ""
	for _, id := range b.closeGrown() {
		if id != a && id != z && b.closeAdults(a, id) {
			other = id
			break
		}
	}
	if other == "" {
		t.Fatal("no third grown-up")
	}
	if b.openAllowsDate(a, other) {
		t.Fatal("a date outside the couple was allowed with no agreement")
	}
	b.finishOpen(a, z, "ask", true, b.now)
	if !b.openAllowsDate(a, other) {
		t.Fatal("an agreed date was still treated as outside")
	}
	b.changeBond(a, z, func(r *Bond) { r.OpenOut = other })
	if b.openAllowsDate(a, other) {
		t.Fatal("a ruled-out person was still allowed")
	}
}

func TestAHouseholdOfThreeNeedsEveryYes(t *testing.T) {
	b := closeTown(t, 4)
	if !hasClosePair(b) {
		t.Skip("no pair")
	}
	a, z := "", ""
	grown := b.closeGrown()
	for i, id := range grown {
		for _, other := range grown[i+1:] {
			if a == "" && b.closeFancy(id, other) && b.closeFancy(other, id) && b.canShareHome(id, other) {
				a, z = id, other
			}
		}
	}
	if a == "" {
		t.Skip("no two living alone who can fancy each other")
	}
	b.moveTogether(a, z)
	if b.homeOf(a) != b.homeOf(z) {
		t.Fatal("the pair did not share a home")
	}
	guest := ""
	for _, id := range b.closeGrown() {
		if id != a && id != z && b.closeAdults(a, id) && b.closeAdults(z, id) && b.homeOf(id) != nil && len(b.homeOf(id).household()) == 1 {
			guest = id
			break
		}
	}
	if guest == "" {
		t.Skip("no one living alone")
	}
	if b.joinOpenHome(a, guest) {
		t.Fatal("someone joined before the household agreed")
	}
	b.agreeHouse(a, z)
	if !b.joinOpenHome(a, guest) {
		t.Fatal("the household agreed and the newcomer still could not join")
	}
	if len(b.homeOf(a).household()) < 3 {
		t.Fatal("the household did not grow", b.homeOf(a).household())
	}
	if err := b.validHousehold(b.homeOf(a).household()); err != nil {
		t.Fatal(err)
	}
	for _, id := range b.homeOf(a).household() {
		if b.isChild(id) {
			t.Fatal("a child was in the grown-up household")
		}
	}
}

func TestTownsfolkCanAgreeOrRefuse(t *testing.T) {
	asked := 0
	for seed := int64(1); seed <= 20; seed++ {
		b := closeTown(t, seed)
		var a, z string
		for i, id := range b.closeGrown() {
			if id == b.playerID() {
				continue
			}
			for _, other := range b.closeGrown()[i+1:] {
				if other != b.playerID() && b.closeFancy(id, other) && b.closeFancy(other, id) {
					a, z = id, other
					break
				}
			}
			if a != "" {
				break
			}
		}
		if a == "" {
			continue
		}
		for _, p := range [][2]string{{a, z}, {z, a}} {
			e := b.Entities[p[0]]
			e.Partner = p[1]
			e.Asleep = false
			b.Entities[p[0]] = e
		}
		b.now = 8 * 60
		if effect, ok := b.openResident(a, z); ok {
			b.applyOpen(Event{ActorID: effect.entityID, Tick: b.now, Payload: effect.payload})
			asked++
		}
	}
	if asked == 0 {
		t.Fatal("townsfolk never asked or answered")
	}
}

// A no to an open agreement, or to someone else living there, holds for the
// rest of the day whoever asks, and a yes isn't asked for again.
func TestAnOpenNoHoldsForTheDay(t *testing.T) {
	for seed := int64(1); seed <= 40; seed++ {
		b := closeTown(t, seed)
		for _, h := range b.Homes {
			home := h.household()
			if len(home) < 2 || b.Entities[home[0]].Partner != home[1] || !b.wantsOpen(home[0]) || !b.closeAdults(home[0], home[1]) {
				continue
			}
			a, z := home[0], home[1]
			b.now = 14 * 60
			if len(b.openLines(a, z)) == 0 {
				t.Fatal(seed, "nothing to ask")
			}
			b.finishOpen(a, z, "ask", false, b.now)
			if len(b.openLines(a, z)) != 0 || len(b.openLines(z, a)) != 0 {
				t.Fatal(seed, "asked again on the day of a no")
			}
			b.now += 24 * 60
			if len(b.openLines(a, z)) == 0 {
				t.Fatal(seed, "never asked again")
			}
			b.finishOpen(a, z, "ask", true, b.now)
			if !b.canAskHouse(a, z) {
				t.Fatal(seed, "couldn't ask about the house")
			}
			b.finishOpen(a, z, "house", true, b.now)
			if b.canAskHouse(a, z) {
				t.Fatal(seed, "asked about the house after a yes")
			}
			return
		}
	}
	t.Fatal("no couple to ask")
}
