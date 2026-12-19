// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Two people who know each other, out and about within talking reach, come
// to trust each other after each one's seeded time together, once a day and
// only up to trusted; strangers don't. Whoever is helped trusts the helper
// (trust_earned.go).
func TestTrustEarnedByTimeAndHelp(t *testing.T) {
	t.Parallel()
	c := townOf(t, 7, TownLarge, 0, nil) // Big enough for real strangers.
	b := c.town
	upAndAbout(t, b)
	a, z, stranger := b.TownsfolkID(1), "", ""
	for n := 2; n <= b.townsfolkCount() && stranger == ""; n++ {
		id := b.TownsfolkID(n)
		switch {
		case b.isFamily(a, id) || b.Entities[id].Dead:
		case z == "" && !b.knowsForTalk(a, id):
			z = id
		case z != "" && !b.knowsForTalk(a, id) && !b.knowsForTalk(z, id):
			stranger = id
		}
	}
	ids := []string{a, z, stranger}
	street := b.Entities[guest].Placement.Cell
	for _, id := range ids {
		moveTo(b, id, Placement{Cell: street})
		e := b.Entities[id]
		e.Trust, e.TrustFade, e.Affection, e.AffectionFade = nil, nil, nil, nil
		e.SeenDays, e.SeenLast = nil, nil
		b.Entities[id] = e
	}
	if b.homeAt(street) != nil {
		t.Fatal("the test spot is someone's home")
	}
	e := b.Entities[a]
	e.Affection = map[string]int{z: 1} // a knows z, and z knows a through it.
	e.AffectionFade = map[string]int{z: b.affectionStepOf(a)}
	b.Entities[a] = e
	if stranger == "" || b.knowsForTalk(a, stranger) || b.knowsForTalk(z, stranger) {
		t.Fatal("no stranger to the two in a town of", b.townsfolkCount())
	}
	if need := b.togetherNeed(a); need < togetherTrustMin-togetherWatchful.most || need > togetherTrustMax+togetherWatchful.most {
		t.Fatal("time together out of range:", need)
	}
	day := int64(3)
	start := tickAt(day, 10*60)
	for tick := start; tick < start+6*60; tick += regularEvery {
		b.spendTimeTogether(tick)
	}
	if b.Entities[a].Trust[z] != 1 || b.Entities[z].Trust[a] != 1 {
		t.Fatal("six hours together, not a step each:", b.Entities[a].Trust, b.Entities[z].Trust)
	}
	if b.Entities[a].Trust[stranger] != 0 || b.Entities[stranger].Trust[a] != 0 {
		t.Fatal("strangers came to trust each other")
	}
	if !restores(t, b, c) {
		t.Fatal("doesn't restore:", b.Validate())
	}
	// Only up to trusted.
	e = b.Entities[a]
	e.Trust = map[string]int{z: trustedLevel}
	e.TrustFade = map[string]int{z: b.trustStepOf(a)}
	b.Entities[a] = e
	next := tickAt(day+1, 10*60)
	for tick := next; tick < next+6*60; tick += regularEvery {
		b.spendTimeTogether(tick)
	}
	if b.Entities[a].Trust[z] != trustedLevel || b.Entities[z].Trust[a] != 2 {
		t.Fatal("time together went past trusted, or stopped short the next day:", b.Entities[a].Trust[z], b.Entities[z].Trust[a])
	}
	// Help given.
	before := b.Entities[stranger].Trust[a]
	b.trustHelper(Event{Kind: "work_done", ActorID: a, Tick: next, Payload: EventPayload{WorkHelped: stranger}})
	if b.Entities[stranger].Trust[a] != before+1 {
		t.Fatal("help given didn't earn trust")
	}
}
