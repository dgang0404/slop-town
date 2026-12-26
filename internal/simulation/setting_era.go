// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// The town's era (docs/plans/workplaces-and-economy.md, step 1). The owner,
// 14 December 2026: places "need to fit the town's time period and overall
// vibe", and "this should come from a seed, no hard-coded stuff in this game".
// The catalog lists settings, each present, historical or future, with the
// kinds of place it has and what they're called there. The seed picks one
// for a new town, and the town's street businesses are only those the
// setting has, under its names. The pick is saved, and the places with it,
// so a later catalog change doesn't touch a town in progress.
const (
	eraPresent    = "present"
	eraHistorical = "historical"
	eraFuture     = "future"
)

// inSetting picks the town's setting and keeps only the kinds it has.
func (b *Town) inSetting(setup TownSetup, kinds []BusinessKind) ([]BusinessKind, error) {
	if setup.Settings == nil {
		return kinds, nil
	}
	settings, err := setup.Settings()
	if err != nil {
		return nil, err
	}
	if err := b.pickClimate(setup.Climate); err != nil { // scenery.go
		return nil, err
	}
	regionNames, err := b.pickRegion(setup) // region.go
	if err != nil {
		return nil, err
	}
	// The era or setting asked for in the new-game menu, if one was.
	settings = slices.DeleteFunc(slices.Clone(settings), func(s catalog.Setting) bool {
		return setup.Setting != "" && s.ID != setup.Setting || setup.Era != "" && s.Era != setup.Era
	})
	if len(settings) == 0 {
		if setup.Setting != "" || setup.Era != "" {
			return nil, fmt.Errorf("no setting %q in era %q", setup.Setting, setup.Era)
		}
		return nil, fmt.Errorf("missing settings")
	}
	// The era first, then a setting in it, so a long list of one era doesn't
	// crowd out the others.
	var eras []string
	for _, s := range settings {
		if !slices.Contains(eras, s.Era) {
			eras = append(eras, s.Era)
		}
	}
	era := eras[seededSample(b.Seed, "setting/era", 0)%uint64(len(eras))]
	var inEra []catalog.Setting
	for _, s := range settings {
		if s.Era == era {
			inEra = append(inEra, s)
		}
	}
	s := inEra[seededSample(b.Seed, "setting/era/"+era, 0)%uint64(len(inEra))]
	if !validSetting(s) {
		return nil, fmt.Errorf("invalid setting %q", s.ID)
	}
	byKind := map[string]BusinessKind{}
	for _, k := range kinds {
		byKind[k.ID] = k
	}
	var kept []BusinessKind
	for _, p := range s.Places {
		if slices.Contains(setup.noPlaces, p.Kind) {
			continue // vegan.go
		}
		k, ok := byKind[p.Kind]
		if !ok {
			return nil, fmt.Errorf("setting %q has unknown place %q", s.ID, p.Kind)
		}
		if r, ok := regionNames[p.Kind]; ok { // The setting's own names win.
			k.Name, k.Job = cmp.Or(r.Name, k.Name), cmp.Or(r.Job, k.Job)
		}
		if p.Name != "" {
			k.Name = p.Name
		}
		if p.Job != "" {
			k.Job = p.Job
		}
		kept = append(kept, k)
		if names := s.Roles[p.Kind]; len(names) > 0 {
			if b.RoleNames == nil {
				b.RoleNames = map[string]map[string]string{}
			}
			b.RoleNames[p.Kind] = maps.Clone(names) // roles.go
		}
	}
	if len(kept) == 0 {
		return nil, fmt.Errorf("setting %q has no places", s.ID)
	}
	b.Era = s.Era
	b.Setting, b.SettingYears = s.ID, [2]int{s.OldestLeast, s.OldestMost}
	if len(s.Flavours) > 0 {
		f := s.Flavours[seededSample(b.Seed, "setting/flavour/"+s.ID, 0)%uint64(len(s.Flavours))]
		b.Flavour = f.ID
		for _, kind := range f.Places {
			if slices.ContainsFunc(kept, func(k BusinessKind) bool { return k.ID == kind }) {
				b.FlavourPlaces = append(b.FlavourPlaces, kind) // Only those the setting has.
			}
		}
	}
	b.pickClosedIn(setup, s) // closed_in.go
	return kept, nil
}

func validSetting(s catalog.Setting) bool {
	switch s.Era {
	case eraPresent, eraHistorical, eraFuture:
	default:
		return false
	}
	return s.ID != "" && plainText(s.Name, 80) && s.OldestLeast >= 5 && s.OldestMost >= s.OldestLeast && s.OldestMost < 200
}

// oldestYears is how long the town's oldest place has stood: the seed's pick
// in its setting's range, or forty to a hundred and twenty, by tens, as
// before there were settings.
func (b *Town) oldestYears() int {
	least, most := b.SettingYears[0], b.SettingYears[1]
	if least == 0 {
		return 40 + 10*int(seededSample(b.Seed, "setting/workplace-age", 0)%9)
	}
	return least + int(seededSample(b.Seed, "setting/workplace-age", 0)%uint64(most-least+1))
}

// flavourFirst puts the flavour's places and a pack's own, turn about, at the
// front of the seed's order of kinds. A harbour town has its fishmonger's, and
// a pack the player chose shows in the street, whatever else the town has.
func (b *Town) flavourFirst(kinds []BusinessKind, order []int) {
	var first, packs []string
	for _, i := range order { // The seed's order, so no pack place always leads.
		if slices.Contains(b.PackPlaces, kinds[i].ID) {
			packs = append(packs, kinds[i].ID)
		}
	}
	for i := range max(len(b.FlavourPlaces), len(packs)) {
		if i < len(b.FlavourPlaces) {
			first = append(first, b.FlavourPlaces[i])
		}
		if i < len(packs) {
			first = append(first, packs[i])
		}
	}
	front := 0
	for _, kind := range first {
		for i := front; i < len(order); i++ {
			if kinds[order[i]].ID == kind {
				order[front], order[i] = order[i], order[front]
				front++
				break
			}
		}
	}
}
