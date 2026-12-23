// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// A Midwest town (owner, 21 December 2026): its places go by their Midwest
// names unless the setting names them for its time, its streets are Midwest
// streets, and it counts in dollars (owner, 23 December 2026). An English
// town is as before, and the seed picks either.
func TestAMidwestTown(t *testing.T) {
	t.Parallel()
	mid, err := fullTown(TownSetup{Region: regionMidwest, Setting: "present-day"}).NewCoordinator(Scope{"town", "main"}, 7)
	if err != nil {
		t.Fatal(err)
	}
	eng, err := fullTown(TownSetup{Region: regionEnglish, Setting: "present-day"}).NewCoordinator(Scope{"town", "main"}, 7)
	if err != nil {
		t.Fatal(err)
	}
	m, e := mid.town, eng.town
	if m.region() != regionMidwest || e.region() != regionEnglish {
		t.Fatal(m.Region, e.Region)
	}
	if nameIn(m.StreetName(), streetNames) || !nameIn(m.StreetName(), midwestStreetNames) {
		t.Fatal("a Midwest town's street:", m.StreetName())
	}
	for _, s := range m.SideStreets {
		if name := m.sideStreetName(s.Name); nameIn(name, sideStreetNames) || name == "" {
			t.Fatal("a Midwest side street:", name)
		}
	}
	if got := m.amount(3); got != "3 dollars" || m.amount(1) != "1 dollar" {
		t.Fatal(got)
	}
	if strings.Contains(e.amount(3), "dollar") {
		t.Fatal("an English town counts in dollars")
	}
	english := map[string]string{"tea-room": "tea room", "greengrocer": "greengrocer's", "pharmacy": "pharmacy", "fishmonger": "fishmonger's", "pub": "pub"}
	midwest := map[string]string{"tea-room": "diner", "greengrocer": "grocery store", "pharmacy": "drugstore", "fishmonger": "bait and tackle shop", "pub": "tavern"}
	seen := 0
	for _, biz := range m.Businesses {
		if want, ok := midwest[biz.Kind]; ok {
			seen++
			if !strings.Contains(m.kindOf(&biz).Name, want) {
				t.Fatalf("a Midwest %s is called %q", biz.Kind, m.kindOf(&biz).Name)
			}
		}
	}
	for _, biz := range e.Businesses {
		if want, ok := english[biz.Kind]; ok && !strings.Contains(e.kindOf(&biz).Name, want) {
			t.Fatalf("an English %s is called %q", biz.Kind, e.kindOf(&biz).Name)
		}
	}
	if seen == 0 {
		t.Log("none of the renamed kinds in this town")
	}
	regions := map[string]bool{}
	for seed := int64(1); seed <= 12; seed++ {
		town := &Town{Seed: seed}
		if _, err := town.pickRegion(TownSetup{}); err != nil {
			t.Fatal(err)
		}
		regions[town.Region] = true
	}
	if len(regions) != 2 {
		t.Fatal("the seed always picks the same region:", regions)
	}
	if _, err := (&Town{Seed: 1}).pickRegion(TownSetup{Region: "lapland"}); err == nil {
		t.Fatal("an unknown region was taken")
	}
	if (&Town{}).region() != regionEnglish {
		t.Fatal("a town from before regions isn't English")
	}
}

func nameIn(name string, list []NameEntry) bool {
	for _, n := range list {
		if n.Name == name {
			return true
		}
	}
	return false
}

// A pack's lists start from the base game's English ones: a Midwest town
// swaps those for its own and keeps what the pack added, and a pack that
// replaced a list keeps its own.
func TestRegionKeepsAPacksOwn(t *testing.T) {
	t.Parallel()
	b := &Town{Region: regionMidwest}
	mine := NameEntry{ID: "moon-street", Name: "Moon Street"}
	got := regional(b, append(slices.Clone(streetNames), mine), streetNames, midwestStreetNames)
	if !slices.Contains(got, mine) || !slices.Contains(got, midwestStreetNames[0]) || slices.Contains(got, streetNames[0]) {
		t.Fatal(got)
	}
	if got := regional(b, []NameEntry{mine}, streetNames, midwestStreetNames); !slices.Equal(got, []NameEntry{mine}) {
		t.Fatal("a pack's own list was changed:", got)
	}
	shells := Currency{"shell", "shell", "shells"}
	b.Content = &TownContent{Currencies: append(slices.Clone(currencies), shells)}
	if list := b.currencyList(); !slices.Contains(list, dollars) || !slices.Contains(list, shells) || slices.Contains(list, currencies[0]) {
		t.Fatal(list)
	}
	if got := regional(&Town{}, streetNames, streetNames, midwestStreetNames); !slices.Equal(got, streetNames) {
		t.Fatal("an English town's list changed")
	}
}
