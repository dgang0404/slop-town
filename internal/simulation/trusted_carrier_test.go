// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// A supplier whose carrier is off asks someone they trust to take the
// delivery: a townsperson there may say yes and becomes its helper; the
// player hears it asking if they can help, and the shop's request is
// theirs. Nobody they don't trust is asked (trusted_carrier.go).
func TestASupplierAsksSomeoneTheyTrust(t *testing.T) {
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 4)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	var from, to *Business
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.Worker != "" && b.Entities[bz.Worker].Kind == Actor {
			if from == nil {
				from = bz
			} else if to == nil {
				to = bz
			}
		}
	}
	keeper := from.Worker
	var friend string
	for _, id := range b.sortedActors() {
		if id != keeper && id != b.playerID() && !b.isChild(id) && !worksAt(from, id) && !worksAt(to, id) {
			friend = id
			break
		}
	}
	day := int64(3)
	b.now = tickAt(day, 7*60) // Before anyone's shift.
	moveTo(b, keeper, Placement{Cell: from.Entry})
	moveTo(b, friend, Placement{Cell: from.Entry})
	moveTo(b, b.playerID(), Placement{Cell: from.Entry})
	for _, id := range []string{keeper, friend, b.playerID()} {
		withTraits(b, id, func(e *SpatialEntity) { e.Asleep, e.WakeAt, e.Carrying, e.HeldUntil = false, 0, "", 0 })
	}
	item := "town/delivery-test"
	b.Entities[item] = SpatialEntity{Name: "sack of flour", Kind: Item, Portable: true, Placement: Placement{Cell: from.Entry}}
	d := Delivery{Item: item, Carrier: keeper, To: to.FloorID, Until: b.now + 600, Waiting: true}

	b.askTrusted(&d, day)
	if d.Helper != "" || len(d.Asked) != 0 {
		t.Fatal("someone not trusted was asked")
	}
	if reply, _ := b.carryAsk(b.playerID(), keeper); reply != "" {
		t.Fatal("the player asked without being trusted")
	}
	withTraits(b, keeper, func(e *SpatialEntity) { e.Trust = map[string]int{friend: trustedLevel, b.playerID(): trustedLevel} })
	yes := false
	for n := int64(0); n < 40 && !yes; n++ {
		d.Asked, d.Helper = nil, ""
		b.askTrusted(&d, day+n)
		if len(d.Asked) != 1 || d.Asked[0] != friend {
			t.Fatal("the trusted townsperson wasn't asked:", d.Asked)
		}
		b.askTrusted(&d, day+n)
		if len(d.Asked) != 1 {
			t.Fatal("asked twice in a day")
		}
		yes = d.Helper == friend
	}
	if !yes {
		t.Fatal("asked forty times, never a yes")
	}

	// The player, with the shop's request open.
	d.Helper, d.Asked = "", nil
	b.Deliveries = []Delivery{d}
	q := Quest{ID: deliveryRequestID(to.FloorID, day), Giver: to.Worker, Want: deliveryWant + "sack of flour", Day: day, From: from.FloorID}
	b.Quests = append(b.Quests, q)
	reply, id := b.carryAsk(b.playerID(), keeper)
	if id != q.ID || !strings.Contains(reply, "sack of flour") {
		t.Fatal("the trusted player isn't asked to carry it:", reply, id)
	}
	if got, _ := b.helpReply(b.playerID(), keeper); got != reply {
		t.Fatal("asking if they can help doesn't bring it up:", got)
	}
	b.noteRequest(Event{ActorID: b.playerID(), Payload: EventPayload{Target: keeper, Dialogue: Exchange{Request: q.ID}}})
	if !b.askedFor(to.Worker, b.playerID(), item) && !strings.Contains(strings.Join(b.Quests[len(b.Quests)-1].Told, " "), b.playerID()) {
		t.Fatal("the shop's request isn't the player's")
	}
}
