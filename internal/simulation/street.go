// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strconv"
)

// Homes on the street (docs/plans/procedural-towns.md, step 2). In a town the
// player sized, the street runs on south past the corner where the guest and
// the clerk sit, with the townsfolk's homes on both sides of it. Each home is
// a building with a front door on the street, numbered the usual way: odd
// numbers on the west side and even on the east, counting from the corner.
// The seed names the street, from a list packs can change, and decides who
// lives at which number. A plot nobody lives on is a hedge.
//
// A front door is locked to everyone but whoever lives there, by the same
// rule for everyone. Anyone can knock. Each day the townsfolk come out of
// their own doors to visit the workplace (outings.go).
//
// The street's squares beyond the first four rows don't count toward the
// walking that trains endurance: that still comes from the workplace's own
// squares.

// streetNames are the base game's street names.
var streetNames = []NameEntry{
	{ID: "puddle-lane", Name: "Puddle Lane"}, {ID: "honeysuckle-row", Name: "Honeysuckle Row"}, {ID: "crumpet-street", Name: "Crumpet Street"},
	{ID: "thimble-lane", Name: "Thimble Lane"}, {ID: "bramblewood-road", Name: "Bramblewood Road"}, {ID: "teacup-lane", Name: "Teacup Lane"},
	{ID: "marmalade-row", Name: "Marmalade Row"}, {ID: "willowbank-street", Name: "Willowbank Street"},
}

func (b *Town) streetNameList() []NameEntry {
	if b.Content != nil && len(b.Content.StreetNames) > 0 {
		return regional(b, b.Content.StreetNames, streetNames, midwestStreetNames) // region.go
	}
	return regional(b, streetNames, streetNames, midwestStreetNames)
}

// StreetName is the name of the town's street, or "".
func (b *Town) StreetName() string {
	for _, s := range b.streetNameList() {
		if s.ID == b.Street {
			return s.Name
		}
	}
	return ""
}

// streetRows is how many rows the street adds south of the corner.
func (b *Town) streetRows() int {
	if !b.sized() || b.Town == "" {
		return 0
	}
	if len(b.SideStreets) > 0 {
		return mainStreetRows // The rest stand on side streets (side_streets.go).
	}
	return (len(b.Homes) + len(b.Businesses) - b.trailSiteCount() + b.playerPlots() - b.endPlaces() - b.publicRows() + 1) / 2 // The public places have a row each, and the graveyard and the hall share the far row (town_services.go, council.go).
}

// playerPlots is 1 when the player's home stands on a plot of its own: a
// house, an apartment or the van's spot by the kerb. A basement is under its
// host's home (home.go).
func (b *Town) playerPlots() int {
	if b.Home != nil && b.Home.Number != 0 || b.Home == nil && homeTakesPlot(b.homeKind) {
		return 1
	}
	return 0
}

// plot is one place a home can stand: its door's square and its number.
type plot struct {
	door   CellPosition
	front  CellPosition // The square in front of the door: the walk's, or the pavement's.
	along  CellPosition // The walk square the door stands along (street_plan.go).
	number int
}

// plots are the places homes can stand on the main street, in house-number
// order, junctions to side streets included.
func (b *Town) plots() []plot { return b.streetPlan(b.streetStations()).plots } // street_plan.go

// allPlots are every plot in town where a home or business can stand: the
// main street's, but for side streets' junctions, then each side street's.
func (b *Town) allPlots() []plot {
	var plots []plot
	for _, p := range b.plots() {
		if !slices.ContainsFunc(b.SideStreets, func(s SideStreet) bool { return s.Corner == p.door }) {
			plots = append(plots, p)
		}
	}
	for i := range b.SideStreets {
		plots = append(plots, sidePlots(&b.SideStreets[i])...)
	}
	return plots
}

// outsideOf is the square in front of a plot's door.
func (b *Town) outsideOf(p plot) CellPosition { return p.front }

// plotAt finds the plot with this number on the street of this square.
func plotAt(plots []plot, street string, number int) int {
	return slices.IndexFunc(plots, func(p plot) bool { return p.number == number && p.door.FloorID == street })
}

// openDoorway clears the wall where a plot's door stands.
func (b *Town) openDoorway(p plot) { b.grid(p.door.FloorID)[p.door.Y][p.door.X].Wall = false }

// addStreet lays the street out, and gives each townsperson's home a door on it.
func (b *Town) addStreet() {
	names := b.streetNameList()
	b.Street = names[seededSample(b.Seed, "street/name", 0)%uint64(len(names))].ID
	// The street's shape, by the seed (street_plan.go). A town with side
	// streets needs enough plots facing east or west for their junctions.
	need := len(b.Homes) + len(b.Businesses) - b.trailSiteCount() + len(b.castIDs()) + b.playerPlots() // The sites stand on the trail (trail_sites.go).
	b.StreetShape, b.planCache = b.drawStreetShape(), nil
	if needsSideStreets(need) > 0 && len(b.junctionPlots()) < min(sideStreetCount(needsSideStreets(need)), mostJunctions) {
		b.StreetShape, b.planCache = StreetShape{Kind: straightStreet, Width: b.StreetShape.Width}, nil
	}
	b.shiftGround(b.StreetShape.headOffset())
	// A town too big for one street has side streets (side_streets.go).
	var plots []plot
	if needsSideStreets(need) > 0 {
		b.growStreet(mainStreetRows)
		plots = b.addSideStreets(need)
	} else {
		b.growStreet(b.streetRows())
		plots = b.plots()
	}
	// The seed decides who lives at which number.
	for i := len(plots) - 1; i > 0; i-- {
		j := int(seededSample(b.Seed, "street/plots", uint64(i)) % uint64(i+1))
		plots[i], plots[j] = plots[j], plots[i]
	}
	flats := b.besideShops(plots, b.flatsOverShops()) // Some flats over shops, their doors beside the shops' (flats.go).
	for i := range b.Homes {
		home := &b.Homes[i]
		p := plots[i]
		b.openDoorway(p)
		home.Door, home.Number = home.Owner+"-door", p.number
		home.Outside = b.outsideOf(p)
		b.Entities[home.Door] = SpatialEntity{Name: "door of number " + strconv.Itoa(p.number), Kind: Door, Placement: Placement{Cell: p.door}}
	}
	// The businesses take the next plots in the seed's order (business.go).
	k := 0
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if b.trailSite(bz) {
			continue // Its gate is on the trail (trail_sites.go).
		}
		p := plots[len(b.Homes)+k]
		k++
		b.openDoorway(p)
		bz.Door, bz.Number = bz.FloorID+"-door", p.number
		bz.Outside = b.outsideOf(p)
		b.Entities[bz.Door] = SpatialEntity{Name: b.businessDoorName(bz), Kind: Door, Placement: Placement{Cell: p.door}}
	}
	for _, f := range flats {
		b.makeFlat(&b.Homes[f.home], &b.Businesses[f.shop]) // Checked with the town (validFlat).
	}
	// The player's home takes the next (home.go).
	if b.playerPlots() == 1 {
		p := plots[len(b.Homes)+k]
		b.homePlot = &p
	}
}

// businessDoorName is how a business's front door reads: “door of the bookshop”.
func (b *Town) businessDoorName(bz *Business) string {
	if b.isGraveyard(bz) {
		return "graveyard gate" // graveyard.go
	}
	if b.isHall(bz) {
		return "door of the " + b.hallKind().Name // council.go
	}
	if b.trailSite(bz) {
		return "gate into the " + b.shopName(bz) // trail_sites.go
	}
	return "door of the " + b.shopName(bz)
}

// homeBehind is the home whose front door this is, if it is one.
func (b *Town) homeBehind(door string) (*Home, bool) {
	for i := range b.Homes {
		if b.Homes[i].Door != "" && b.Homes[i].Door == door {
			return &b.Homes[i], true
		}
	}
	return nil, false
}

// isFrontDoor reports whether a door is a home's or a business's on the street.
func (b *Town) isFrontDoor(door string) bool {
	if _, ok := b.homeBehind(door); ok {
		return true
	}
	return slices.ContainsFunc(b.Businesses, func(bz Business) bool { return bz.Door == door })
}

// lockedTo reports whether a door is locked to this person: someone else's
// front door, or a business's out of hours to all but who works there.
func (b *Town) lockedTo(door, actorID string) bool {
	if home, ok := b.homeBehind(door); ok {
		return !home.livesIn(actorID)
	}
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.Door == door {
			return !worksAt(bz, actorID) && !(b.isWorkplace(bz) && (b.isStaffMember(actorID) || b.handOf(actorID) != nil)) && !b.openAt(bz, b.now)
		}
	}
	return false
}

// Address is where a townsperson lives, such as “3 Puddle Lane”, or "".
func (b *Town) Address(id string) string {
	if h := b.homeOf(id); h != nil && h.Number != 0 {
		return strconv.Itoa(h.Number) + " " + b.streetNameOn(h.Outside)
	}
	return ""
}

func (b *Town) validStreet() error {
	if !b.StreetShape.valid() {
		return fmt.Errorf("invalid street shape")
	}
	plan := b.streetPlan(b.streetStations())
	if b.streetRows() > 0 && len(b.Cells) != plan.height {
		return fmt.Errorf("invalid floor plan size")
	}
	for _, row := range b.Cells {
		if len(row) != len(b.Cells[0]) || b.streetRows() > 0 && len(row) != plan.width {
			return fmt.Errorf("invalid floor plan size")
		}
	}
	if b.streetRows() == 0 {
		if b.Street != "" {
			return fmt.Errorf("a street name without a street")
		}
		for _, h := range b.Homes {
			if h.Door != "" || h.Number != 0 {
				return fmt.Errorf("a front door without a street")
			}
		}
		if len(b.Businesses) != 0 {
			return fmt.Errorf("businesses without a street")
		}
		return nil
	}
	if b.StreetName() == "" {
		return fmt.Errorf("unknown street %q", b.Street)
	}
	doors := map[CellPosition]bool{}
	numbers := map[plot]bool{} // A number is unique on its own street.
	plots := b.allPlots()
	for _, h := range b.Homes {
		i := plotAt(plots, h.Outside.FloorID, h.Number)
		door := b.Entities[h.Door]
		if i < 0 || numbers[plots[i]] || h.Door != h.Owner+"-door" || door.Kind != Door || door.Placement != (Placement{Cell: plots[i].door}) ||
			door.Name != b.doorName(&b.Homes[slices.IndexFunc(b.Homes, func(x Home) bool { return x.Owner == h.Owner })]) || h.Outside != b.outsideOf(plots[i]) {
			return fmt.Errorf("invalid front door for %q", h.Owner)
		}
		numbers[plots[i]], doors[plots[i].door] = true, true
	}
	for j := range b.Businesses {
		bz := &b.Businesses[j]
		if b.trailSite(bz) {
			continue // Checked with the trail (trail_sites.go).
		}
		i := plotAt(plots, bz.Outside.FloorID, bz.Number)
		door := b.Entities[bz.Door]
		if i < 0 || numbers[plots[i]] || bz.Door != bz.FloorID+"-door" || door.Kind != Door || door.Placement != (Placement{Cell: plots[i].door}) ||
			door.Name != b.businessDoorName(bz) || bz.Outside != b.outsideOf(plots[i]) {
			return fmt.Errorf("invalid front door for %q", bz.Kind)
		}
		numbers[plots[i]], doors[plots[i].door] = true, true
	}
	if h := b.Home; h != nil && h.Number != 0 { // The player's, on a plot of its own (home.go).
		i := plotAt(plots, h.Outside.FloorID, h.Number)
		if i < 0 || numbers[plots[i]] || !homeTakesPlot(h.Kind) || h.Outside != b.outsideOf(plots[i]) {
			return fmt.Errorf("invalid plot for the player's home")
		}
		numbers[plots[i]] = true
		door := b.Entities[h.Door]
		switch {
		case h.Kind == vanHome && h.Door != "": // Parked by the kerb: no door.
			return fmt.Errorf("invalid front door for the player's van")
		case h.Kind != vanHome && (h.Door != h.Owner+"-door" || door.Kind != Door || door.Placement != (Placement{Cell: plots[i].door}) || door.Name != b.doorName(h)):
			return fmt.Errorf("invalid front door for the player's home")
		case h.Kind != vanHome:
			doors[plots[i].door] = true
		}
	}
	for _, s := range b.SideStreets {
		doors[s.Corner] = true // A junction is open, like a doorway.
	}
	for y, row := range b.Cells {
		for x, cell := range row {
			at := CellPosition{FloorID: b.FloorID, X: x, Y: y}
			if y < roomHeight && x >= plan.head[0] && x < plan.head[0]+plan.head[1] {
				continue // The head of the street (street_plan.go).
			}
			if cell.SpaceID != b.StreetID || cell.Wall != (!plan.isWalk(at) && !doors[at]) || cell.Water != plan.water(at) || cell.Level != plan.level(y) || cell.Steps != plan.steps(at) {
				return fmt.Errorf("invalid street square (%d,%d)", x, y)
			}
		}
	}
	if err := b.validTrail(); err != nil { // trail.go
		return err
	}
	return b.validSideStreets(doors)
}
