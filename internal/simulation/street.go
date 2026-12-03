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
// their own doors to visit the bakery (outings.go).
//
// The street's squares beyond the first four rows don't count toward the
// walking that trains endurance: that still comes from the bakery's own
// squares.
const (
	streetVersion = 74
	streetWalk    = 1 // The column the street runs down.
	westPlots     = 0 // The column of the west side's front doors.
	eastPlots     = 2 // The column of the east side's front doors.
)

// streetNames are the base game's street names.
var streetNames = []NameEntry{
	{"puddle-lane", "Puddle Lane"}, {"honeysuckle-row", "Honeysuckle Row"}, {"crumpet-street", "Crumpet Street"},
	{"thimble-lane", "Thimble Lane"}, {"bramblewood-road", "Bramblewood Road"}, {"teacup-lane", "Teacup Lane"},
	{"marmalade-row", "Marmalade Row"}, {"willowbank-street", "Willowbank Street"},
}

func (b *Bakery) streetNameList() []NameEntry {
	if b.Content != nil && len(b.Content.StreetNames) > 0 {
		return b.Content.StreetNames
	}
	return streetNames
}

// StreetName is the name of the town's street, or "".
func (b *Bakery) StreetName() string {
	for _, s := range b.streetNameList() {
		if s.ID == b.Street {
			return s.Name
		}
	}
	return ""
}

// streetRows is how many rows the street adds south of the corner.
func (b *Bakery) streetRows() int {
	if b.ContentVersion < streetVersion || b.Town == "" {
		return 0
	}
	return (len(b.Homes) + len(b.Businesses) + 1) / 2
}

// plot is one place a home can stand: its door's square and its number.
type plot struct {
	door   CellPosition
	number int
}

// plots are the places homes can stand, in house-number order.
func (b *Bakery) plots() []plot {
	var plots []plot
	for r := range b.streetRows() {
		y := bakeryHeight + r
		plots = append(plots,
			plot{CellPosition{FloorID: b.FloorID, X: westPlots, Y: y}, 2*r + 1},
			plot{CellPosition{FloorID: b.FloorID, X: eastPlots, Y: y}, 2*r + 2})
	}
	return plots
}

// streetRow is one row of the street: walls either side of the walk.
func (b *Bakery) streetRow() []BakeryCell {
	row := make([]BakeryCell, bakeryWidth)
	for x := range row {
		row[x] = BakeryCell{SpaceID: b.StreetID, Wall: x != streetWalk}
	}
	return row
}

// addStreet lays the street out, and gives each townsperson's home a door on it.
func (b *Bakery) addStreet() {
	b.ContentVersion = max(b.ContentVersion, streetVersion)
	names := b.streetNameList()
	b.Street = names[seededSample(b.Seed, "street/name", 0)%uint64(len(names))].ID
	for range b.streetRows() {
		b.Cells = append(b.Cells, b.streetRow())
	}
	plots := b.plots()
	// The seed decides who lives at which number.
	for i := len(plots) - 1; i > 0; i-- {
		j := int(seededSample(b.Seed, "street/plots", uint64(i)) % uint64(i+1))
		plots[i], plots[j] = plots[j], plots[i]
	}
	for i := range b.Homes {
		home := &b.Homes[i]
		p := plots[i]
		b.Cells[p.door.Y][p.door.X].Wall = false
		home.Door, home.Number = home.Owner+"-door", p.number
		home.Outside = CellPosition{FloorID: b.FloorID, X: streetWalk, Y: p.door.Y}
		b.Entities[home.Door] = SpatialEntity{Name: "door of number " + strconv.Itoa(p.number), Kind: Door, Placement: Placement{Cell: p.door}}
	}
	// The businesses take the next plots in the seed's order (business.go).
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		p := plots[len(b.Homes)+i]
		b.Cells[p.door.Y][p.door.X].Wall = false
		bz.Door, bz.Number = bz.FloorID+"-door", p.number
		bz.Outside = CellPosition{FloorID: b.FloorID, X: streetWalk, Y: p.door.Y}
		b.Entities[bz.Door] = SpatialEntity{Name: b.businessDoorName(bz), Kind: Door, Placement: Placement{Cell: p.door}}
	}
}

// businessDoorName is how a business's front door reads: “door of the bookshop”.
func (b *Bakery) businessDoorName(bz *Business) string { return "door of the " + b.shopName(bz) }

// homeBehind is the home whose front door this is, if it is one.
func (b *Bakery) homeBehind(door string) (*Home, bool) {
	for i := range b.Homes {
		if b.Homes[i].Door != "" && b.Homes[i].Door == door {
			return &b.Homes[i], true
		}
	}
	return nil, false
}

// isFrontDoor reports whether a door is a home's or a business's on the street.
func (b *Bakery) isFrontDoor(door string) bool {
	if _, ok := b.homeBehind(door); ok {
		return true
	}
	return slices.ContainsFunc(b.Businesses, func(bz Business) bool { return bz.Door == door })
}

// lockedTo reports whether a door is locked to this person: someone else's
// front door, or a business's out of hours to all but who works there.
func (b *Bakery) lockedTo(door, actorID string) bool {
	if home, ok := b.homeBehind(door); ok {
		return !home.livesIn(actorID)
	}
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.Door == door {
			return bz.Worker != actorID && !b.openAt(bz, b.now)
		}
	}
	return false
}

// Address is where a townsperson lives, such as “3 Puddle Lane”, or "".
func (b *Bakery) Address(id string) string {
	if h := b.homeOf(id); h != nil && h.Number != 0 {
		return strconv.Itoa(h.Number) + " " + b.StreetName()
	}
	return ""
}

func (b *Bakery) validStreet() error {
	if len(b.Cells) != bakeryHeight+b.streetRows() {
		return fmt.Errorf("invalid floor plan size")
	}
	for _, row := range b.Cells {
		if len(row) != bakeryWidth {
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
	numbers := map[int]bool{}
	plots := b.plots()
	for _, h := range b.Homes {
		i := slices.IndexFunc(plots, func(p plot) bool { return p.number == h.Number })
		door := b.Entities[h.Door]
		if i < 0 || numbers[h.Number] || h.Door != h.Owner+"-door" || door.Kind != Door || door.Placement != (Placement{Cell: plots[i].door}) ||
			door.Name != b.doorName(&b.Homes[slices.IndexFunc(b.Homes, func(x Home) bool { return x.Owner == h.Owner })]) || h.Outside != (CellPosition{FloorID: b.FloorID, X: streetWalk, Y: plots[i].door.Y}) {
			return fmt.Errorf("invalid front door for %q", h.Owner)
		}
		numbers[h.Number], doors[plots[i].door] = true, true
	}
	for j := range b.Businesses {
		bz := &b.Businesses[j]
		i := slices.IndexFunc(plots, func(p plot) bool { return p.number == bz.Number })
		door := b.Entities[bz.Door]
		if i < 0 || numbers[bz.Number] || bz.Door != bz.FloorID+"-door" || door.Kind != Door || door.Placement != (Placement{Cell: plots[i].door}) ||
			door.Name != b.businessDoorName(bz) || bz.Outside != (CellPosition{FloorID: b.FloorID, X: streetWalk, Y: plots[i].door.Y}) {
			return fmt.Errorf("invalid front door for %q", bz.Kind)
		}
		numbers[bz.Number], doors[plots[i].door] = true, true
	}
	for y := bakeryHeight; y < len(b.Cells); y++ {
		for x, cell := range b.Cells[y] {
			at := CellPosition{FloorID: b.FloorID, X: x, Y: y}
			if cell.SpaceID != b.StreetID || cell.Wall != (x != streetWalk && !doors[at]) {
				return fmt.Errorf("invalid street square (%d,%d)", x, y)
			}
		}
	}
	return nil
}
