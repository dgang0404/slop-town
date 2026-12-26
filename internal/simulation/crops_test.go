// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// TestTheTownsCrops (farms and the mill, docs/plans/growing.md): each
// sized town grows a seeded share of the real crops, only those that suit
// its climate, with a grain for the mill and a named variety where there
// are some. Towns of one climate grow different crops.
func TestTheTownsCrops(t *testing.T) {
	t.Parallel()
	for _, climate := range Climates() {
		sets := map[string]bool{}
		for seed := int64(1); seed <= 3; seed++ {
			c, err := fullTown(TownSetup{Climate: climate}).NewCoordinator(Scope{"town", "main"}, seed)
			if err != nil {
				t.Fatal(err)
			}
			b := c.town
			if len(b.Crops) < townCrops.least {
				t.Fatal(climate, "town grows only", len(b.Crops))
			}
			var ids []string
			grain, variety := false, false
			for _, crop := range b.Crops {
				if !cropSuits(crop.Crop, climate) {
					t.Fatal(crop.ID, "doesn't grow in a", climate, "town")
				}
				grain = grain || crop.Kind == "grain"
				variety = variety || crop.Variety != ""
				ids = append(ids, crop.ID)
			}
			if !grain {
				t.Fatal("no grain for the mill in a", climate, "town")
			}
			if climate == climateTemperate && !variety {
				t.Fatal("no named variety in a temperate town")
			}
			if err := b.Validate(); err != nil {
				t.Fatal(err)
			}
			b.Crops[0].Variety = "Nonesuch"
			if b.validCrops() == nil {
				t.Fatal("a made-up variety passed")
			}
			slices.Sort(ids)
			sets[strings.Join(ids, ",")] = true
		}
		if len(sets) < 2 {
			t.Fatal("every", climate, "town grows the same")
		}
	}
}

// TestFarmsOnTheTrail (farms and the mill, docs/plans/growing.md): a big
// town opens the growing places its crops call for, along the trail, each
// kept by someone, never the player's workplace, and still leaves half of
// those with no work free.
func TestFarmsOnTheTrail(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for seed := int64(1); seed <= 6; seed++ {
		c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		want := b.farmKindsFor()
		for i := range b.Businesses {
			bz := &b.Businesses[i]
			if !slices.Contains([]string{farmKind, orchardKind, millKind, pressKind}, bz.Kind) {
				continue
			}
			seen[bz.Kind] = true
			if !slices.Contains(want, bz.Kind) || !b.trailSite(bz) || bz.Worker == "" || !b.onTrail(bz.Outside) {
				t.Fatal("seed", seed, "a", bz.Kind, "not on the trail, kept, or called for by", want)
			}
		}
		if err := b.Validate(); err != nil {
			t.Fatal(err)
		}
	}
	for _, kind := range []string{farmKind, millKind} {
		if !seen[kind] {
			t.Fatal("no big town of six has a", kind)
		}
	}
}

// TestFarmDeliveriesFollowTheSeasons (farms and the mill, part 3): what a
// farm or orchard sends follows the calendar. Grain keeps, so the mill has
// some all year; apples and grapes are ripe only in the autumn and don't keep
// long, so the press goes short in spring; a named variety is carried by its
// name; and the farm chains reach the mill, the press and the greengrocer's.
func TestFarmDeliveriesFollowTheSeasons(t *testing.T) {
	t.Parallel()
	list, err := lexicon.Crops()
	if err != nil {
		t.Fatal(err)
	}
	b := &Town{Seed: 7}
	for _, c := range list {
		if slices.Contains([]string{"wheat", "apple", "grape", "potato", "strawberry"}, c.ID) {
			crop := TownCrop{Crop: c}
			if c.ID == "apple" {
				crop.Variety = "Bramley"
			}
			b.Crops = append(b.Crops, crop)
		}
	}
	day := func(season int) int64 { return int64(season*daysPerSeason + 3) }
	for season := range 4 {
		if _, ok := b.cropDelivery(farmKind, millKind, day(season)); !ok {
			t.Fatal("no grain for the mill in season", season)
		}
	}
	if _, ok := b.cropDelivery(orchardKind, pressKind, day(0)); ok {
		t.Fatal("the press got fruit in spring")
	}
	pressed, ok := b.cropDelivery(orchardKind, pressKind, day(2))
	if !ok || !strings.Contains(pressed, "Bramley apples") && !strings.Contains(pressed, "grapes") {
		t.Fatal("autumn's pressing:", pressed, ok)
	}
	if got, ok := b.cropDelivery(orchardKind, "greengrocer", day(1)); !ok || got != "tray of strawberries" {
		t.Fatal("summer's soft fruit for the greengrocer:", got, ok)
	}
	if _, ok := b.cropDelivery(orchardKind, "greengrocer", day(3)); ok {
		t.Fatal("strawberries in winter")
	}
	for _, id := range []string{"greengrocer-from-farm", "greengrocer-from-orchard", "mill-from-farm", "press-from-orchard"} {
		if !slices.ContainsFunc(supplyLinks, func(l SupplyLink) bool { return l.ID == id }) {
			t.Fatal("no link", id)
		}
	}
}

// TestFieldsThroughTheYear (farms and the mill, part 3): a crop is sown,
// grows, ripens and rests through its year, and each growing place in a big
// town reads by the season, with every slot filled.
func TestFieldsThroughTheYear(t *testing.T) {
	t.Parallel()
	wheat := TownCrop{Crop: catalog.Crop{ID: "wheat", Name: "wheat", Sown: "autumn", Harvest: "summer"}}
	for season, want := range map[string]string{"autumn": "sown", "winter": "growing", "spring": "growing", "summer": "ripe"} {
		if got := cropStage(wheat, season); got != want {
			t.Fatal("wheat in", season, "is", got, "not", want)
		}
	}
	potato := TownCrop{Crop: catalog.Crop{ID: "potato", Name: "potatoes", Sown: "spring", Harvest: "summer autumn"}}
	if got := cropStage(potato, "winter"); got != "bare" {
		t.Fatal("potatoes in winter:", got)
	}
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 2)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	seen := map[string]bool{}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if !farmPlace(bz) {
			continue
		}
		for season := range 4 {
			line := b.fieldLine(bz, int64(season*daysPerSeason+2))
			if strings.ContainsAny(line, "{}") || line == "" && bz.Kind != millKind {
				t.Fatalf("the %s in season %d: %q", bz.Kind, season, line)
			}
			seen[line] = true
		}
	}
	if len(seen) < 6 {
		t.Fatal("the growing places hardly change through the year:", seen)
	}
}

// TestFlourAndJuiceGoOn (farms and the mill, part 5): the mill sends flour
// of the grain it has in, the press what it makes of its fruit by the era,
// and the press has nothing to send out of season.
func TestFlourAndJuiceGoOn(t *testing.T) {
	t.Parallel()
	b := &Town{Seed: 3, Era: eraHistorical}
	b.Crops = []TownCrop{
		{Crop: catalog.Crop{ID: "oats", Kind: "grain", Name: "oats", GoesTo: millKind, Sown: "spring", Harvest: "summer", Keeps: 365}},
		{Crop: catalog.Crop{ID: "apple", Kind: "orchard", Name: "apples", GoesTo: pressKind, Sown: "winter", Harvest: "autumn", Keeps: 90}},
	}
	autumn := int64(2*daysPerSeason + 3)
	if got, ok := b.cropDelivery(millKind, "cookhouse", 3); !ok || got != "sack of oatmeal" {
		t.Fatal("the mill sent", got, ok)
	}
	if got, ok := b.cropDelivery(pressKind, "restaurant", autumn); !ok || got != "cask of cider" {
		t.Fatal("a historical press sent", got, ok)
	}
	b.Era = eraFuture
	if got, _ := b.cropDelivery(pressKind, "restaurant", autumn); got != "jug of apple juice" {
		t.Fatal("a future press sent", got)
	}
	if _, ok := b.cropDelivery(pressKind, "restaurant", 3); ok {
		t.Fatal("the press sent juice in spring")
	}
}
