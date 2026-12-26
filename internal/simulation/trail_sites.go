// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// The sites at the edge of town (owner, 25 December 2026, by the question
// tool: "workers now, gathering later"; travel.md). The wood, the quarry, the
// mine and the clay pit stand along the trail out of town (trail.go), each a
// place like any other, with its keeper and hands, shifts, moments and job
// games (edge_sites.sql). Which a town has comes from why nobody leaves it:
// an island has a wood and a clay pit, a crater a quarry and a mine
// (closed_in.go); the seed takes some or all of them. They're drawn after
// every other place, so no other town's places change, and they're never the
// player's workplace. Felling, quarrying and what they give wait for step
// 13's shared systems (gathering.md).

var trailSiteKinds = []string{"wood", "quarry", "mine", "clay-pit", farmKind, orchardKind, millKind, pressKind} // The last four from the town's crops (farms.go).

// trailSite reports whether a place stands on the trail.
func (b *Town) trailSite(bz *Business) bool {
	return bz != nil && bz.Service == nil && slices.Contains(trailSiteKinds, bz.Kind)
}

// goOutTo is going out of a place onto the street, or onto the trail
// from a site.
func (b *Town) goOutTo(at CellPosition) string {
	if b.onTrail(at) {
		return b.fillPhrase("trail-go-out", "You go out onto {trail}.", map[string]string{"trail": b.trailName()})
	}
	return b.homeExitStreetMessage()
}

// trailSiteCount is how many places stand on the trail.
func (b *Town) trailSiteCount() int {
	n := 0
	for i := range b.Businesses {
		if b.trailSite(&b.Businesses[i]) {
			n++
		}
	}
	return n
}

// addTrailSites opens the sites the town's edge allows, a seeded one or
// more of them, each kept by a grown townsperson with no other work. They
// leave at least half of those with no work free.
func (b *Town) addTrailSites() error {
	if b.ClosedIn == nil || !b.sized() || !b.bigTown() {
		return nil // A big town's: a smaller one needs its few free hands.
	}
	var kinds []BusinessKind
	for _, id := range b.ClosedIn.Sites {
		if i := slices.IndexFunc(b.businessList(), func(k BusinessKind) bool { return k.ID == id }); i >= 0 {
			kinds = append(kinds, b.businessList()[i])
		}
	}
	workers := b.freeAdults()
	if len(kinds) == 0 || len(workers) < 2 {
		return nil
	}
	shuffle(b.Seed, "trail/site-kinds", kinds)
	shuffle(b.Seed, "trail/site-workers", workers)
	n := min(b.rangeFor("trail/sites", 1, len(kinds)), len(workers)/2) // At least half of those free stay free, for a walk or a game.
	return b.openTrailSites(kinds[:n], workers)
}

// freeAdults are the grown townsfolk with no work, in town order.
func (b *Town) freeAdults() []string {
	working := map[string]bool{}
	for i := range b.Businesses {
		working[b.Businesses[i].Worker] = true
		for _, h := range b.Businesses[i].Helpers {
			working[h] = true // The law's officers, among them (law.go).
		}
	}
	var workers []string
	for i := 1; i <= b.townsfolkCount(); i++ {
		id := b.TownsfolkID(i)
		if !b.isChild(id) && !slices.Contains(b.lawOfficers, i) && !b.isStaffMember(id) && !working[id] && id != "" {
			workers = append(workers, id)
		}
	}
	return workers
}

// openTrailSites opens each kind with the next of the workers as its keeper.
func (b *Town) openTrailSites(kinds []BusinessKind, workers []string) error {
	for i, kind := range kinds {
		bz := Business{Kind: kind.ID, FloorID: b.shopFloorID(len(b.Businesses), kind.ID), Worker: workers[i]}
		cells, marks, err := b.shopFloor(bz.FloorID)
		if err != nil {
			return err
		}
		bz.Cells, bz.Entry = cells, marks['e']
		b.Businesses = append(b.Businesses, bz)
	}
	return nil
}

// placeTrailSites gives each site its way in along the trail, spaced out
// from the street's end to the edge, on the side the seed picks.
func (b *Town) placeTrailSites(t *Trail) {
	var sites []int
	for i := range b.Businesses {
		if b.trailSite(&b.Businesses[i]) {
			sites = append(sites, i)
		}
	}
	for j, i := range sites {
		bz := &b.Businesses[i]
		front := t.square((j + 1) * t.along() / (len(sites) + 1))
		door := trailSide(t, front, b.rangeFor("trail/side/"+bz.Kind, 0, 1) == 0)
		t.Cells[door.Y][door.X].Wall = false
		bz.Door, bz.Number, bz.Outside = bz.FloorID+"-door", j+1, front
		b.Entities[bz.Door] = SpatialEntity{Name: b.businessDoorName(bz), Kind: Door, Placement: Placement{Cell: door}}
	}
}

// trailSide is the square beside the path, on one side or the other.
func trailSide(t *Trail, front CellPosition, first bool) CellPosition {
	side := 2
	if first {
		side = 0
	}
	if t.Way == North || t.Way == South {
		front.X = side
	} else {
		front.Y = side
	}
	return front
}

// validTrailSites checks the sites: on a trail, each with its way in beside
// the path, numbered in order along it.
func (b *Town) validTrailSites() (map[CellPosition]bool, error) {
	doors := map[CellPosition]bool{}
	n := 0
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if !b.trailSite(bz) {
			continue
		}
		n++
		t := b.Trail
		door := b.Entities[bz.Door]
		if t == nil || bz.Number != n || bz.Door != bz.FloorID+"-door" || door.Kind != Door || door.Name != b.businessDoorName(bz) ||
			!b.onTrail(bz.Outside) || !b.onTrail(door.Placement.Cell) || manhattanDistance(bz.Outside, door.Placement.Cell) != 1 {
			return nil, fmt.Errorf("invalid way into the %q", bz.Kind)
		}
		doors[door.Placement.Cell] = true
	}
	return doors, nil
}
