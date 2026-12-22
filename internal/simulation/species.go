// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Species is the part of a documented specimen record used during play.
type Species struct {
	ID, Scientific, Common, Country, Group string
	Month                                  int
}

var speciesIDs = []string{"species-found", "species-record", "species-insect", "species-arachnid", "species-canada", "species-costa-rica", "species-months"}
var scientificName = regexp.MustCompile("^[A-Z][a-z]+ [a-z]+$")
var taxonID = regexp.MustCompile("^Q[1-9][0-9]*$")

func (s Species) Valid() bool {
	return taxonID.MatchString(s.ID) && scientificName.MatchString(s.Scientific) && len(s.Scientific) <= longestVoiceLine &&
		(s.Common == "" || plainText(s.Common, longestVoiceLine) && !strings.ContainsAny(s.Common, "{}|")) &&
		(s.Country == "CAN" || s.Country == "CR") && (s.Group == "Insecta" || s.Group == "Arachnida") && s.Month >= 1 && s.Month <= 12
}

func (c *TownContent) addSpecies(list []Species) error {
	if len(list) == 0 {
		return nil
	}
	if c.byCountry == nil {
		c.byCountry = map[string][]Species{}
	}
	seen := map[string]bool{}
	for _, group := range c.byCountry {
		for _, s := range group {
			seen[s.ID] = true
		}
	}
	for _, s := range list {
		if !s.Valid() || seen[s.ID] {
			return fmt.Errorf("invalid or duplicate species %q", s.ID)
		}
		seen[s.ID] = true
		if len(c.byCountry[s.Country]) == 0 {
			c.regions = append(c.regions, s.Country)
		}
		c.byCountry[s.Country] = append(c.byCountry[s.Country], s)
	}
	return nil
}

// The town calendar divides the year into four seasons starting in March.
func (s Species) season() string {
	return [...]string{"winter", "spring", "summer", "autumn"}[s.Month%12/3]
}

// Draw without replacement in time proportional to the town's sample.
// Only the sample survives in the town. The base creatures remain unchanged.
func (b *Town) addLocalSpecies() {
	if b.Content == nil || len(b.Content.regions) == 0 {
		return
	}
	c := b.Content
	region := c.regions[seededSample(b.Seed, "species/region", 0)%uint64(len(c.regions))]
	list := c.byCountry[region]
	// The town keeps its own copy of the lists without the whole table. Other
	// towns made from the same packs still need it.
	own := *c
	own.byCountry, own.regions = nil, nil
	b.Content = &own
	count := min(len(list), b.number(seededNumber{"local species", bugsLeast, bugsMost}))
	swaps := map[int]int{}
	at := func(i int) int {
		if j, ok := swaps[i]; ok {
			return j
		}
		return i
	}
	for i := range count {
		k := i + int(seededSample(b.Seed, "species/pick", uint64(i))%uint64(len(list)-i))
		s := list[at(k)]
		swaps[k] = at(i)
		name := s.Common
		if name == "" {
			name = s.Scientific
		}
		b.Bugs = append(b.Bugs, TownBug{Bug: catalog.Bug{ID: "taxon-" + s.ID, Name: name, Kind: s.Group, Seasons: s.season(), Rarity: 2}, Record: &s})
	}
}
func (b *Town) speciesName(s *Species) string {
	if s.Common != "" {
		return indefinite(strings.ToLower(s.Common)) + " " + s.Common
	}
	group := b.phrase("species-insect", "")
	if s.Group == "Arachnida" {
		group = b.phrase("species-arachnid", "")
	}
	return s.Scientific + " (" + group + ")"
}
func (b *Town) specimenFact(s *Species) string {
	country := b.phrase("species-canada", "")
	if s.Country == "CR" {
		country = b.phrase("species-costa-rica", "")
	}
	months := strings.Fields(b.phrase("species-months", ""))
	if s.Month < 1 || s.Month > len(months) {
		return ""
	}
	return b.fillPhrase("species-record", "", map[string]string{"scientific": s.Scientific, "genus": strings.Fields(s.Scientific)[0], "country": country, "month": months[s.Month-1]})
}
