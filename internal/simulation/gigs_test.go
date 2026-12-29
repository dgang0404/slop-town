// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// A band asks a pub for an evening, turns up and plays, and is paid by the place.
func TestABandsEvening(t *testing.T) {
	t.Parallel()
	var c *Coordinator
	var bz *Business
	for seed := int64(1); bz == nil && seed < 40; seed++ { // A town with somewhere to play.
		town, err := fullTown(TownSetup{Songs: duets()}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		c = town
		for i := range c.town.Businesses {
			if x := &c.town.Businesses[i]; !x.Shut && x.Worker != "" && slices.Contains(tableKinds, x.Kind) && c.town.gigTime(x, 1) > 0 {
				bz = x
				break
			}
		}
	}
	if bz == nil {
		t.Fatal("nowhere to play in any town")
	}
	b := c.town
	bz.Money = 100000
	// Two people, with something each to carry and play a part on.
	var members []string
	for _, id := range b.sortedActors() {
		if b.isTownsfolk(id) && !b.isChild(id) && !b.employedAt(bz, id) && b.homeOf(id) != nil && len(members) < 2 {
			on := []string{"violin", "cello"}[len(members)]
			b.Entities[instrumentID(id)] = SpatialEntity{Name: on, Kind: Item, Portable: true, Weight: instrumentWeights[on], Placement: Placement{HolderID: id}}
			members = append(members, id)
		}
	}
	song := duets()[40]
	if len(members) != 2 {
		t.Fatal("nobody to make a band of")
	}
	b.Bands = BandsTown{List: []Band{{Name: "The Test Kettles", Members: members, Plays: 30}}}
	withTraits(b, members[0], func(e *SpatialEntity) { e.Sheets = []Sheet{{Song: song}} })
	yes, now := 0, c.clock.Tick()
	for i := range int64(300) {
		b.now = now + i
		if b.takesBand(bz, bz.Worker, members[0], b.Bands.List[0]) {
			yes++
		}
	}
	b.now = 0
	t.Log("yes", yes, "of 300")
	if yes < 30 || yes > 290 {
		t.Fatal("the answer isn't a roll")
	}
	meet := b.gigTime(bz, now)
	b.changeBand(0, func(x *Band) { x.Gig = &Gig{Place: bz.FloorID, Meet: meet, Fee: 40} })
	b.bookGig(0, members[0], song, bz.Entry, meet)
	if err := b.validBands(); err != nil {
		t.Fatal(err)
	}
	// On the night: there with their instruments, they play one piece after another.
	for _, id := range members {
		withTraits(b, id, func(e *SpatialEntity) {
			e.Asleep, e.HeldUntil, e.PausedUntil, e.BusyWith, e.BusyUntil = false, 0, 0, "", 0
			e.Placement = Placement{Cell: bz.Entry}
			d := *e.PlayDate
			d.Coming, d.Late = true, 0
			e.PlayDate = &d
		})
		thing := b.Entities[instrumentID(id)]
		thing.Placement = Placement{HolderID: id}
		b.Entities[instrumentID(id)] = thing
	}
	had, most := b.Entities[members[0]].Money, 0
	for tick := meet; tick < meet+gigLasts+5 && b.Bands.List[0].Gig != nil; tick++ {
		b.now = tick
		for _, id := range members {
			if effect, ok := b.playDateTurn(Scope{"town", "main"}, id, tick); ok && effect.kind != "" {
				b.Entities[id] = effect.entity
				event := Event{Tick: tick, Kind: effect.kind, ActorID: id, Payload: effect.payload}
				b.joinedIn(event)
			} else if g := b.Bands.List[0].Gig; !ok && g.Pieces > 0 && !b.residentBusy(id, tick) {
				t.Fatal(id, "wanders off after", g.Pieces)
			}
		}
		b.gigNights(tick)
		if g := b.Bands.List[0].Gig; g != nil {
			most = g.Pieces
		}
	}
	t.Log("pieces", most, "paid", b.Entities[members[0]].Money-had)
	if most < 2 || b.Bands.List[0].Gig != nil || b.Entities[members[0]].Money <= had || b.Entities[members[1]].PlayDate != nil {
		t.Fatalf("the evening: %d pieces, %+v, %+v", most, b.Bands.List[0], b.Entities[members[0]].PlayWith)
	}

	// Nobody plays, and they aren't asked back.
	b.changeBand(0, func(x *Band) { x.Gig = &Gig{Place: bz.FloorID, Meet: b.now + 1, Fee: 40} })
	b.now += 1 + gigLasts
	b.gigNights(b.now)
	if b.Bands.Answered[bz.Worker+"/"+members[0]] <= b.now {
		t.Fatal("forgiven at once")
	}
}
