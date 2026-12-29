// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// bandTown is a town with the player and somebody else in a band, each with something
// to carry and play.
func bandTown(t *testing.T) (c *Coordinator, friend string) {
	t.Helper()
	c = townWithDuets(t)
	atHomeAwake(t, c)
	b := c.town
	for _, id := range b.sortedActors() {
		if b.isTownsfolk(id) && !b.isChild(id) {
			friend = id
			break
		}
	}
	for i, id := range []string{player, friend} {
		on := []string{"violin", "cello"}[i]
		b.Entities[instrumentID(id)] = SpatialEntity{Name: on, Kind: Item, Portable: true, Weight: instrumentWeights[on], Placement: Placement{HolderID: id}}
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Sheets = []Sheet{{Song: duets()[40]}} })
	b.Bands = BandsTown{List: []Band{{Name: "The Test Kettles", Members: []string{player, friend}, Plays: 9, Last: 1}}}
	return c, friend
}

func TestTheBandstand(t *testing.T) {
	t.Parallel()
	c, _ := bandTown(t)
	b := c.town
	at := b.freeStreetSquares()[0]
	b.Entities[b.bandstandID()] = SpatialEntity{Name: "bandstand", Kind: Item, Placement: Placement{Cell: at}}
	stand := ActionArgs{Stream: bandStand}
	if r := c.Submit(player, spatialProposal(c, "far", ActionBand, stand)); r.Status == "accepted" {
		t.Fatal("booked from indoors", r)
	}
	withTraits(c.town, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: at} })
	r := c.Submit(player, spatialProposal(c, "near", ActionBand, stand))
	if r.Status != "accepted" {
		t.Fatal(r)
	}
	t.Log(r.Message)
	gig := c.town.Bands.List[0].Gig
	if gig == nil || !gig.Stand || (townDay(gig.Meet)-1)%weekLength != sunday || c.town.Entities[player].PlayDate == nil {
		t.Fatal(gig)
	}
	if !restores(t, c.town, c) {
		t.Fatal("it doesn't restore")
	}
	if meet := c.town.nextSunday(c.clock.Tick()); meet <= gig.Meet {
		t.Fatal("two bands on one Sunday", meet, gig.Meet)
	}
}

func TestTheHallAsksForABand(t *testing.T) {
	t.Parallel()
	c, _ := bandTown(t)
	b := c.town
	hall := &b.Businesses[0]
	x := &b.Bands.List[0]
	x.Offer = &Gig{Place: hall.FloorID, Meet: c.clock.Tick() + minutesPerDay, Fee: 20}
	if line := b.danceOfferLine(player, Event{Kind: danceOffer, Payload: EventPayload{Target: player, Body: x.Name, Delta: 20}}); !strings.Contains(line, "The Test Kettles") || strings.ContainsAny(line, "{}") {
		t.Fatal(line)
	}
	r := c.Submit(player, spatialProposal(c, "yes", ActionBand, ActionArgs{Stream: bandAccept}))
	if r.Status != "accepted" || c.town.Bands.List[0].Gig == nil || c.town.Bands.List[0].Offer != nil {
		t.Fatal(r, c.town.Bands.List[0])
	}
	t.Log(r.Message)
	if again := c.Submit(player, spatialProposal(c, "again", ActionBand, ActionArgs{Stream: bandDecline})); again.Status == "accepted" {
		t.Fatal("answered twice", again)
	}
}

// Somebody says what's wrong before they go, stays if it's put right, and goes if not.
func TestLeavingABandForAReason(t *testing.T) {
	t.Parallel()
	c, friend := bandTown(t)
	b := c.town
	b.notes = nil
	tick := int64(60 * minutesPerDay)
	b.now = tick
	b.bandMoods(tick)
	warned, ok := b.Bands.List[0].Warned[friend]
	if !ok || warned.Why != leaveIdle || len(b.notes) != 1 {
		t.Fatal("nothing said about never playing", b.Bands.List[0], b.notes)
	}
	line := b.bandWarnedLine(player, Event{ActorID: friend, Kind: b.notes[0].kind, Payload: b.notes[0].payload}, false)
	t.Log(line)
	if line == "" || strings.ContainsAny(line, "{}") {
		t.Fatal(line)
	}
	b.playedTogether(player, &Performance{With: []PlayedPart{{Who: friend}}})
	b.bandMoods(tick + minutesPerDay)
	if len(b.Bands.List) != 1 || b.Bands.List[0].Warned != nil {
		t.Fatal("put right, and still grumbling", b.Bands.List)
	}
	for range 5 {
		b.missedBand(player, friend)
	}
	b.bandMoods(tick + 2*minutesPerDay)
	if b.Bands.List[0].Warned[friend].Why != leaveMissing {
		t.Fatal(b.Bands.List[0])
	}
	b.bandMoods(tick + 20*minutesPerDay)
	if len(b.Bands.List) != 0 {
		t.Fatal("still there", b.Bands.List)
	}
}
