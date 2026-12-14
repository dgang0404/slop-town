// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// familyTown is a seeded town that has a family with children, a married
// couple without, and a couple dating, found by trying seeds in order.
func familyTown(t *testing.T) *Coordinator {
	t.Helper()
	for seed := range int64(50) {
		c := townWith(t, seed, TownTown, 0, -1, nil)
		b := c.town
		var family, couple, dating bool
		for _, h := range b.Homes {
			family = family || len(h.household()) > 2
			couple = couple || len(h.household()) == 2
		}
		for n := 1; n <= b.townsfolkCount(); n++ {
			e := b.Entities[b.TownsfolkID(n)]
			dating = dating || e.Partner != "" && !e.Married
		}
		if family && couple && dating {
			return c
		}
	}
	t.Fatal("no seed has every kind of household")
	return nil
}

// The seed makes households: some live alone, some date, some are married,
// some have children. Families share a home and a family name.
func TestFamiliesFromTheSeed(t *testing.T) {
	t.Parallel()
	kinds := map[string]int{}
	for seed := range int64(30) {
		b := townWith(t, seed, TownTown, 0, -1, nil).town
		names := map[string]bool{}
		for _, h := range b.Homes {
			members := h.household()
			switch {
			case len(members) == 1:
				kinds["alone"]++
			case len(members) == 2:
				kinds["couple"]++
			default:
				kinds["family"]++
				if h.Kind != houseHome {
					t.Fatal(seed, "a family in an", h.Kind)
				}
			}
			if len(members) > 1 {
				_, family, _ := strings.Cut(b.Entities[members[0]].Name, " ")
				for _, m := range members {
					if !strings.HasSuffix(b.Entities[m].Name, " "+family) {
						t.Fatal(seed, b.Entities[m].Name, "doesn't share the family name", family)
					}
				}
			}
		}
		for n := 1; n <= b.townsfolkCount(); n++ {
			id := b.TownsfolkID(n)
			e := b.Entities[id]
			if names[e.Name] {
				t.Fatal(seed, "two people called", e.Name)
			}
			names[e.Name] = true
			if e.Partner != "" && !e.Married {
				kinds["dating"]++
				if b.homeOf(id) == b.homeOf(e.Partner) {
					t.Fatal(seed, "a couple dating live together")
				}
			}
			if b.isChild(id) && b.workplaceOf(id) != nil {
				t.Fatal(seed, "a child works")
			}
		}
		if err := b.Validate(); err != nil {
			t.Fatal(seed, err)
		}
	}
	for _, kind := range []string{"alone", "couple", "family", "dating"} {
		if kinds[kind] == 0 {
			t.Fatal("no", kind, "in 30 towns", kinds)
		}
	}
}

// Partners and families like and trust each other from the start; a
// family's affection fades no further than fond, and anyone else's fades as
// it always has.
func TestFamilyBonds(t *testing.T) {
	t.Parallel()
	c := familyTown(t)
	b := c.town
	var spouse, child, date string
	var parent string
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		e := b.Entities[id]
		switch {
		case e.Married && spouse == "":
			spouse = id
		case len(e.Parents) > 0 && child == "":
			child, parent = id, e.Parents[0]
		case e.Partner != "" && !e.Married && date == "":
			date = id
		}
	}
	s, d := b.Entities[spouse], b.Entities[date]
	// The bonds start here; favours before the story (history.go) may have raised them.
	if s.Affection[s.Partner] < 8 || s.Trust[s.Partner] < 8 || d.Affection[d.Partner] < 7 ||
		b.Entities[child].Affection[parent] < 9 || b.Entities[parent].Affection[child] < 9 {
		t.Fatal(s.Affection, d.Affection, b.Entities[child].Affection)
	}
	if b.lockedTo(b.homeOf(spouse).Door, s.Partner) || !b.lockedTo(b.homeOf(spouse).Door, date) && !b.homeOf(spouse).livesIn(date) {
		t.Fatal("a front door isn't kept for its household")
	}
	if !strings.Contains(b.Ties(spouse), "married to "+b.Entities[s.Partner].Name) || !strings.Contains(b.Ties(child), "child of ") ||
		!strings.Contains(b.Ties(parent), "parent of "+b.Entities[child].Name) || !strings.Contains(b.Ties(date), "dating ") {
		t.Fatal(b.Ties(spouse), b.Ties(child), b.Ties(parent), b.Ties(date))
	}
	for minute := range 3 * minutesPerDay {
		c.Submit("town/player", spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{}))
		if minute%(6*60) == 0 && !restores(t, c.town, c) {
			t.Fatal("doesn't restore at minute", minute, c.town.Validate())
		}
	}
	b = c.town
	s, d = b.Entities[spouse], b.Entities[date]
	// Liking lasts a day or two a step in a sized town (fading.go), so in
	// three days a family may not have cooled to its floor yet, and a couple
	// who live apart keep warm by visiting (visit_warmth.go). The floor holds.
	if s.Affection[s.Partner] < familyFondness || b.Entities[child].Affection[parent] < familyFondness || d.Affection[d.Partner] < 1 {
		t.Fatal(s.Affection, b.Entities[child].Affection, d.Affection)
	}
}

// A tampered family is rejected.
func TestBrokenFamilyIsRejected(t *testing.T) {
	t.Parallel()
	find := func(b *Town, ok func(SpatialEntity) bool) string {
		for n := 1; n <= b.townsfolkCount(); n++ {
			if ok(b.Entities[b.TownsfolkID(n)]) {
				return b.TownsfolkID(n)
			}
		}
		t.Fatal("not found")
		return ""
	}
	married := func(e SpatialEntity) bool { return e.Married }
	child := func(e SpatialEntity) bool { return len(e.Parents) > 0 }
	alone := func(e SpatialEntity) bool { return e.Partner == "" && len(e.Parents) == 0 }
	for name, breakIt := range map[string]func(*Town){
		"one-sided": func(b *Town) {
			withTraits(b, find(b, married), func(e *SpatialEntity) { e.Partner = find(b, alone) })
		},
		"married apart": func(b *Town) {
			withTraits(b, find(b, func(e SpatialEntity) bool { return e.Partner != "" && !e.Married }), func(e *SpatialEntity) { e.Married = true })
		},
		"orphaned": func(b *Town) { withTraits(b, find(b, child), func(e *SpatialEntity) { e.Parents = nil }) },
		"wrong parents": func(b *Town) {
			withTraits(b, find(b, alone), func(e *SpatialEntity) { e.Parents = b.Entities[find(b, child)].Parents })
		},
		"baker's partner": func(b *Town) {
			withTraits(b, b.firstWorker("baker"), func(e *SpatialEntity) { e.Partner = find(b, alone) })
		},
		"working child": func(b *Town) { b.Businesses[0].Worker = find(b, child) },
		"lodger": func(b *Town) {
			for i := range b.Homes {
				if len(b.Homes[i].household()) > 2 {
					b.Homes[i].Members = append(b.Homes[i].Members, find(b, alone))
					return
				}
			}
		},
		"two homes": func(b *Town) {
			for i := range b.Homes {
				if len(b.Homes[i].household()) == 1 {
					b.Homes[i].Members = []string{b.Homes[i].Owner, find(b, married)}
					return
				}
			}
		},
	} {
		b := familyTown(t).town
		breakIt(b)
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
	if b := familyTown(t).town; !slices.ContainsFunc(b.Census(), func(r Resident) bool { return strings.HasPrefix(r.Ties, "married to ") }) {
		t.Fatal("the census doesn't say who is married")
	}
}
