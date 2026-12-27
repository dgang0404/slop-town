// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Vegan-only towns (docs/plans/food-and-sleep.md; the owner, 14 and 17
// December 2026). A choice made with a new game: then all the food in town
// is vegan, for everyone in it.
//   - The coop's animals lay plant-food eggs: a cow's holds a bean burger, a
//     hen's chickpea nuggets (egg_kinds.go).
//   - What shops sell, what workplaces take in and keep, and the tasks at the
//     stove go by the catalog's vegan names for them (vegan_name, vegan_task).
//   - The kinds of place that are only for meat and fish aren't in town
//     (vegan_no_place).
//
// Any other town has something vegan to eat as it is: the stand's fruit, the
// greengrocer's, the bread. A pack's own foods are the pack's to name.

// useVeganFood has the setup's lists give their vegan names.
func (setup *TownSetup) useVeganFood() error {
	if setup.VeganFood == nil {
		return fmt.Errorf("missing vegan food catalog")
	}
	food, err := setup.VeganFood()
	if err != nil {
		return err
	}
	setup.noPlaces = food.NoPlaces
	named := func(name string) string {
		if vegan, ok := food.Names[name]; ok {
			return vegan
		}
		return name
	}
	if wares := setup.Wares; wares != nil {
		setup.Wares = func() ([]catalog.Ware, error) {
			list, err := wares()
			list = slices.DeleteFunc(slices.Clone(list), func(w catalog.Ware) bool { return slices.Contains(food.NoPlaces, w.Kind) })
			for i := range list {
				list[i].Name = named(list[i].Name)
			}
			return list, err
		}
	}
	if crops := setup.Crops; crops != nil {
		setup.Crops = func() ([]catalog.Crop, error) {
			list, err := crops()
			list = slices.Clone(list)
			for i := range list {
				list[i].Dish.Name = named(list[i].Dish.Name) // dining.go
			}
			return list, err
		}
	}
	if places := setup.StreetBusinesses; places != nil {
		setup.StreetBusinesses = func() ([]catalog.StreetBusiness, error) {
			rows, err := places()
			rows = slices.Clone(rows)
			for i := range rows {
				rows[i].Work = slices.Clone(rows[i].Work)
				for j := range rows[i].Work {
					if words, ok := food.Tasks[rows[i].ID][rows[i].Work[j].Duty.Action]; ok {
						rows[i].Work[j].Words = words
					}
				}
			}
			return rows, err
		}
	}
	if workplace := setup.Workplace; workplace != nil {
		setup.Workplace = func(kind string, draw func(string) uint64) (catalog.Workplace, error) {
			work, err := workplace(kind, draw)
			if err != nil {
				return work, err
			}
			work.Stock.Name = named(work.Stock.Name)
			work.Inputs = slices.DeleteFunc(slices.Clone(work.Inputs), func(in catalog.SupplyInput) bool { return slices.Contains(food.NoPlaces, in.Supplier) })
			for i := range work.Inputs {
				work.Inputs[i].Goods = named(work.Inputs[i].Goods)
			}
			for action, words := range food.Tasks[work.Kind] {
				if _, ok := work.Tasks[action]; ok {
					work.Tasks[action] = words // The catalog's copy for this call.
				}
			}
			return work, nil
		}
	}
	return nil
}

var veganPhraseIDs = []string{"vegan-town"}

// veganLine is what a look at a vegan-only town says of its food, or "".
func (b *Town) veganLine() string {
	if !b.Vegan {
		return ""
	}
	return b.phrase("vegan-town", "Everything eaten here is vegan, down to the eggs in the coop.")
}
