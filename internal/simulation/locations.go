// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Location identifies one place in the generated town.
type Location struct {
	ID   string
	Kind string
}

// Locations enumerates the places actually present in this town.
func (b *Town) Locations() []Location {
	places := []Location{{b.StreetID, "street"}}
	if b.InteriorID != "" {
		places = append(places, Location{b.InteriorID, b.workplaceKind()})
	}
	for _, shop := range b.Businesses {
		if b.isWorkplace(&shop) {
			continue // Listed above.
		}
		places = append(places, Location{shop.FloorID, shop.Kind})
	}
	if b.Home != nil {
		places = append(places, Location{b.Home.FloorID, b.Home.Kind})
	}
	for _, home := range b.Homes {
		places = append(places, Location{home.FloorID, home.Kind})
	}
	return places
}

// LocationAt maps a valid floor cell to its containing location. The
// workroom shares the bakery's ground floor and location.
func (b *Town) LocationAt(cell CellPosition) string {
	if b.sideStreetOn(cell.FloorID) != nil {
		return b.StreetID // A side street is the street too (side_streets.go).
	}
	if cell.FloorID != b.FloorID {
		return cell.FloorID
	}
	if b.Cells[cell.Y][cell.X].SpaceID == b.StreetID {
		return b.StreetID
	}
	return b.InteriorID
}
