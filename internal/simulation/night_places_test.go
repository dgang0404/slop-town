// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func nightPack() *TownContent {
	c, err := ComposeContent([]Pack{{
		Ref:    PackRef{"night-pack", 1},
		Themes: []string{ThemeCloseCompany, ThemeNightPlaces},
		Rules:  ActivityRules{Activities: map[string]Activity{"room": {Label: "a room", Minutes: 1}}},
		Businesses: &ListEdit[BusinessKind]{Entries: []BusinessKind{
			{ID: "cabaret", Name: "cabaret", Job: "host", Opens: 17, Closes: 22},
			{ID: "club", Name: "club", Job: "steward", Opens: 17, Closes: 22},
			{ID: "inn", Name: "inn", Job: "innkeeper", Opens: 11, Closes: 22},
		}},
	}})
	if err != nil {
		panic(err)
	}
	return c
}

func TestTheBaseTownHasNoNightPlaces(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.nightPlaces() {
		t.Fatal("the base town opened night places")
	}
	for i := range b.Businesses {
		if nightKind(b.Businesses[i].Kind) {
			t.Fatal("the base town has a night place", b.Businesses[i].Kind)
		}
	}
}

func TestATownCanHaveANightPlace(t *testing.T) {
	found := ""
	for seed := int64(1); seed <= 30 && found == ""; seed++ {
		b := townWith(t, seed, TownLarge, 0, -1, nightPack()).town
		for i := range b.Businesses {
			if nightKind(b.Businesses[i].Kind) {
				found = b.Businesses[i].Kind
				break
			}
		}
	}
	if found == "" {
		t.Fatal("no large town took a night place")
	}
}

func TestTownsfolkMayChooseANightPlace(t *testing.T) {
	chose := 0
	for seed := int64(1); seed <= 30; seed++ {
		b := townWith(t, seed, TownLarge, 0, -1, nightPack()).town
		has := false
		for i := range b.Businesses {
			if nightKind(b.Businesses[i].Kind) {
				has = true
			}
		}
		if !has {
			continue
		}
		for _, id := range b.closeGrown() {
			if id == b.playerID() || !b.wantsNight(id) || b.homeOf(id) == nil {
				continue
			}
			if _, _, _, _, ok := b.workShiftOf(id); ok {
				continue
			}
			place, ok := b.nightPlace(id, 1)
			if ok && place != "" {
				chose++
				break
			}
		}
	}
	if chose == 0 {
		t.Fatal("no townsperson chose a night place")
	}
}

func TestAChildIsLeftOutOfNightPlaces(t *testing.T) {
	b := townWith(t, 3, TownLarge, 0, -1, nightPack()).town
	for id := range b.Entities {
		if b.isChild(id) && b.wantsNight(id) {
			t.Fatal("a child wanted a night place", id)
		}
	}
}

func TestBeingAtANightPlaceIsNotConsent(t *testing.T) {
	b := townWith(t, 4, TownLarge, 0, -1, nightPack()).town
	var a, z string
	for _, id := range b.closeGrown() {
		if a == "" {
			a = id
			continue
		}
		z = id
		break
	}
	for _, pair := range [][2]string{{a, z}, {z, a}} {
		e := b.Entities[pair[0]]
		e.DrawnTo = map[string]int{}
		e.Partner = ""
		b.Entities[pair[0]] = e
	}
	if b.closeReady(a, z) || b.closeReady(z, a) {
		t.Fatal("being grown up was treated as consent")
	}
}
