// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "net/url"

const streetFoodVersion = 117

// Stock a public food stand on the continuous street walk. It uses the
// ordinary container and item rules, including carrying and saving the food.
func (b *Bakery) addStreetFood() {
	foods := []string{"apple", "pear", "carrot"}
	food := foods[seededSample(b.Seed, "street/food", 0)%uint64(len(foods))]
	row := bakeryHeight + int(seededSample(b.Seed, "street/food-site", 0)%uint64(b.streetRows()))
	prefix := url.PathEscape(b.WorldID) + "/"
	stand := prefix + "food-stand"
	b.Entities[stand] = SpatialEntity{Name: "community food stand", Kind: Container, Open: true, Placement: Placement{Cell: CellPosition{b.FloorID, streetWalk, row}}, CloseDetail: "A sign reads: Take what you need."}
	b.Entities[prefix+"stand-food"] = SpatialEntity{Name: food, Kind: Item, Portable: true, Placement: Placement{HolderID: stand}}
}
