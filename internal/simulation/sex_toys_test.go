// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func toysPack() *TownContent {
	c, err := ComposeContent([]Pack{{
		Ref:    PackRef{"grown-up", 1},
		Themes: []string{ThemeCloseCompany},
		Adult:  true,
	}, {
		Ref:    PackRef{"toys", 1},
		Themes: []string{ThemeSexToys},
		Adult:  true,
		Businesses: &ListEdit[BusinessKind]{Entries: []BusinessKind{
			{ID: "sex-shop", Name: "sex shop", Job: "shopkeeper", Opens: 10, Closes: 18},
		}},
		Wares: &ListEdit[PackWare]{Entries: []PackWare{
			{ID: "vibrator", Kind: "sex-shop", Name: "vibrator", Least: 12, Most: 22, Use: wareToy},
			{ID: "dildo", Kind: "sex-shop", Name: "dildo", Least: 10, Most: 20, Use: wareToy},
		}},
		Lines: map[string]string{
			"toy-told":   "{name} brings out the {toy}.",
			"toy-told-3": "The {toy} goes where {name} asked.",
		},
	}})
	if err != nil {
		panic(err)
	}
	return c
}

func townWithToys(t *testing.T, seed int64) *Town {
	t.Helper()
	return townWith(t, seed, TownLarge, 0, -1, toysPack()).town
}

func sexShopOf(b *Town) *Business {
	for i := range b.Businesses {
		if b.Businesses[i].Kind == sexShopKind {
			return &b.Businesses[i]
		}
	}
	return nil
}

func TestTheBaseTownHasNoSexShop(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.sexToys() {
		t.Fatal("the base town opened sex toys")
	}
	if sexShopOf(b) != nil {
		t.Fatal("the base town has a sex shop")
	}
}

func TestATownCanHaveASexShop(t *testing.T) {
	found := false
	for seed := int64(1); seed <= 20 && !found; seed++ {
		b := townWithToys(t, seed)
		if bz := sexShopOf(b); bz != nil {
			found = true
			if len(b.waresOf(bz)) == 0 {
				t.Fatal("the sex shop has nothing for sale")
			}
		}
	}
	if !found {
		t.Fatal("no large town took a sex shop")
	}
}

func TestToyWantFollowsNature(t *testing.T) {
	b := townWithToys(t, 4)
	var keen, cool string
	for _, id := range b.closeGrown() {
		if id == b.playerID() {
			continue
		}
		if keen == "" {
			keen = id
			continue
		}
		cool = id
		break
	}
	if keen == "" || cool == "" {
		t.Fatal("too few grown-ups")
	}
	b.setNature(keen, Nature{Curious: 9, Outgoing: 8, Careful: 2, Toys: 9})
	b.setNature(cool, Nature{Curious: 2, Outgoing: 3, Careful: 9, Toys: 2})
	if !b.wantsToys(keen) {
		t.Fatal("a curious outgoing grown-up did not want toys")
	}
	if b.wantsToys(cool) {
		t.Fatal("a careful grown-up wanted toys")
	}
}

func TestAChildIsLeftOutOfToys(t *testing.T) {
	b := townWithToys(t, 3)
	for id := range b.Entities {
		if b.isChild(id) && (b.wantsToys(id) || b.grownForToys(id)) {
			t.Fatal("a child was let into toys", id)
		}
	}
	bz := sexShopOf(b)
	if bz == nil {
		t.Skip("this seed has no sex shop")
	}
	for tick := int64(0); tick < minutesPerDay; tick++ {
		if b.shopOpen(bz, tick) {
			b.now = tick
			break
		}
	}
	for id := range b.Entities {
		if !b.isChild(id) {
			continue
		}
		e := b.Entities[id]
		e.Placement.Cell = bz.Outside
		b.Entities[id] = e
		if _, fail := b.enterBusiness(id, e, bz); fail == nil {
			t.Fatal("a child went into the sex shop")
		}
		return
	}
}

func TestToysComeIntoAFullEvening(t *testing.T) {
	b := townWithToys(t, 5)
	var a, z string
	for _, id := range b.closeGrown() {
		if a == "" {
			a = id
			continue
		}
		z = id
		break
	}
	b.setNature(a, Nature{Toys: 9})
	b.setNature(z, Nature{Toys: 9})
	b.giveToy(a, "vibrator")
	b.Closes = []CloseScene{{A: a, Z: z, Full: true, Step: 3}}
	if told := b.closeToyTold(a, z, 3, "", ""); told == "" {
		t.Fatal("a full evening with toys told nothing of them")
	}
	if b.closeToyTold(a, z, 3, "Use your tongue.", "") != "" {
		t.Fatal("a toy took over a mouth")
	}
	if b.closeToyTold(a, z, 2, "", "you taste them, slow") != "" {
		t.Fatal("a toy followed a taste")
	}
	if b.closeToyTold(a, z, 7, "", "") != "" {
		t.Fatal("a toy came back while settling")
	}
	b.setNature(a, Nature{Toys: 2})
	b.setNature(z, Nature{Toys: 2})
	if b.closeToyTold(a, z, 3, "", "") != "" {
		t.Fatal("toys came into an evening neither wanted")
	}
}

func TestAToyDoesNotSaySomeoneCameAfterAHold(t *testing.T) {
	c, err := ComposeContent([]Pack{{
		Ref:    PackRef{"grown-up", 1},
		Themes: []string{ThemeCloseCompany},
		Adult:  true,
	}, {
		Ref:    PackRef{"toys", 1},
		Themes: []string{ThemeSexToys},
		Adult:  true,
		Wares: &ListEdit[PackWare]{Entries: []PackWare{
			{ID: "plug", Kind: "sex-shop", Name: "plug", Least: 8, Most: 16, Use: wareToy},
		}},
		Lines: map[string]string{
			"toy-told-5": "{name} comes with the {toy} still there.",
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	b := townWith(t, 5, TownLarge, 0, -1, c).town
	var a, z string
	for _, id := range b.closeGrown() {
		if a == "" {
			a = id
			continue
		}
		z = id
		break
	}
	b.setNature(a, Nature{Toys: 9})
	b.setNature(z, Nature{Toys: 9})
	b.giveToy(a, "plug")
	b.Closes = []CloseScene{{A: a, Z: z, Full: true, Step: 5}}
	if told := b.closeToyTold(a, z, 5, "", ""); told == "" {
		t.Fatal("coming without a hold told nothing of the toy")
	}
	b.Closes[0].Held = []string{a, z}
	if b.closeToyTold(a, z, 5, "", "You both hold.") != "" {
		t.Fatal("a toy said someone came after a hold")
	}
}
