// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Jobs as a chain: a day whose delivery never came is a slow one, and a
// carrier who keeps bringing it earns the trust of whoever takes it in
// (job_chain.go).
func TestJobsAsAChain(t *testing.T) {
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 4)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	var bz *Business
	for i := range b.Businesses {
		if z := &b.Businesses[i]; !b.notShop(z) {
			bz = z
			break
		}
	}
	b.now = tickAt(3, 11*60)
	if b.slowDay(bz) {
		t.Fatal("a slow day with nothing missing")
	}
	b.Shortages = append(b.Shortages, Shortage{Floor: bz.FloorID, Day: 3, Goods: "crate of cups", Other: "x"})
	if !b.slowDay(bz) {
		t.Fatal("no slow day when the delivery never came")
	}
	taker, carrier := bz.Worker, ""
	for _, id := range b.sortedActors() {
		if id != taker && !b.isChild(id) && id != b.playerID() {
			carrier = id
			break
		}
	}
	if b.trusts(taker, carrier) {
		t.Skip("already trusted")
	}
	for range b.numberOf(taker, broughtTrust) {
		b.broughtIn(taker, carrier)
	}
	if b.Entities[taker].Bonds[carrier].Brought != b.numberOf(taker, broughtTrust) {
		t.Fatal("deliveries not counted")
	}
	if b.Entities[taker].Trust[carrier] == 0 {
		t.Fatal("no trust earned by a carrier who keeps bringing it")
	}
}
