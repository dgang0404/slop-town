// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Farms and the mill, the first piece: the town's own crops
// (docs/plans/growing.md; owner, 25 December 2026). Each sized town on town
// time grows a seeded share of the catalog's real crops, from those that
// suit its climate: commoner crops come up more often than a speciality, so
// one town is all wheat and potatoes and another grows figs. Each crop
// grown has one of its named varieties where the catalog has some, so one
// town grows Bramleys and the next russets. A town that can grow any grain
// grows at least one, for the mill; the press only stands where an apple,
// pear or grape grows (farms.go).

// Seeded: each draws its own (seeded_number.go).
var townCrops = seededNumber{"town crops", 10, 16} // How many of the crops that suit it a town grows.

// TownCrop is one of the town's own crops, with its seeded variety.
type TownCrop struct {
	catalog.Crop
	Variety string `json:",omitempty"`
}

// suits is whether a crop grows in this climate.
func cropSuits(c catalog.Crop, climate string) bool {
	return slices.Contains(strings.Fields(c.Climates), climate)
}

// chooseCrops gives the town its share of the crops that suit it.
func (b *Town) chooseCrops(list []catalog.Crop) {
	if !b.MinuteClock || len(list) == 0 {
		return
	}
	climate := b.climate()
	fit := slices.DeleteFunc(slices.Clone(list), func(c catalog.Crop) bool { return !cropSuits(c, climate) })
	// A commoner crop's draw is smaller, so it comes up sooner.
	draw := func(c catalog.Crop) uint64 {
		return seededSample(b.Seed, "crops/pick/"+c.ID, 0) % 1000 * uint64(c.Rarity)
	}
	slices.SortStableFunc(fit, func(x, y catalog.Crop) int {
		if a, c := draw(x), draw(y); a != c {
			if a < c {
				return -1
			}
			return 1
		}
		return strings.Compare(x.ID, y.ID)
	})
	n := min(len(fit), b.number(townCrops))
	picked := slices.Clone(fit[:n])
	if !slices.ContainsFunc(picked, func(c catalog.Crop) bool { return c.Kind == "grain" }) {
		if i := slices.IndexFunc(fit, func(c catalog.Crop) bool { return c.Kind == "grain" }); i >= 0 {
			picked = append(picked, fit[i]) // The mill's.
		}
	}
	b.Crops = nil
	for _, c := range picked {
		crop := TownCrop{Crop: c}
		crop.Varieties = slices.Clone(c.Varieties)
		if len(c.Varieties) > 0 {
			crop.Variety = c.Varieties[seededSample(b.Seed, "crops/variety/"+c.ID, 0)%uint64(len(c.Varieties))]
		}
		b.Crops = append(b.Crops, crop)
	}
	slices.SortFunc(b.Crops, func(x, y TownCrop) int { return strings.Compare(x.ID, y.ID) })
}

// cropsGoingTo are the town's crops that go to a place: mill, press or greengrocer.
func (b *Town) cropsGoingTo(place string) []TownCrop {
	var out []TownCrop
	for _, c := range b.Crops {
		if c.GoesTo == place {
			out = append(out, c)
		}
	}
	return out
}

// cropName is how a crop is spoken of: its variety where it has one.
func (c TownCrop) cropName() string {
	if c.Variety != "" {
		return c.Variety + " " + c.Name
	}
	return c.Name
}

func (b *Town) validCrops() error {
	seen := map[string]bool{}
	seasons := []string{"spring", "summer", "autumn", "winter"}
	for _, c := range b.Crops {
		bad := c.ID == "" || seen[c.ID] || c.Name == "" || c.Yield == "" || c.Rarity < 1 || c.Rarity > 3 || c.Keeps < 1 ||
			!slices.Contains([]string{"mill", "press", "greengrocer"}, c.GoesTo) || !slices.Contains(seasons, c.Sown) ||
			c.Variety != "" && !slices.Contains(c.Varieties, c.Variety)
		for _, s := range strings.Fields(c.Harvest) {
			bad = bad || !slices.Contains(seasons, s)
		}
		if bad || c.Harvest == "" {
			return fmt.Errorf("invalid crop %q", c.ID)
		}
		seen[c.ID] = true
	}
	return nil
}
