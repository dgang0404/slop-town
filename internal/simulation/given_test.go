package simulation

import "testing"

// People given from outside are townsfolk like anyone else: they keep what
// the seed gave them apart from what was asked, act by the same rules, and
// save and reload (docs/plans/full-town-cleanup.md, step 1).
func TestGivenPeople(t *testing.T) {
	t.Parallel()
	shopKind := streetKind(t, TownSetup{Town: TownTown}, 42)
	setup := townCatalog(TownSetup{Town: TownTown, Given: []GivenPerson{
		{Key: "customer", Name: "Wren Ashdown", Pronouns: "they", Traits: map[string]int{"warm": 9, "outgoing": 2}, At: "street"},
		{Key: "reader", At: shopKind},
		{Key: "friend", With: "customer", Seated: true},
		{Key: "by the coop", With: "town/laying-coop"},
	}})
	c, err := setup.NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	customer, reader := b.GivenID("customer"), b.GivenID("reader")
	if customer == "" || reader == "" || customer == reader || !b.isTownsfolk(customer) || !b.isTownsfolk(reader) {
		t.Fatal("given people aren't townsfolk:", customer, reader)
	}
	e := b.Entities[customer]
	if e.Name != "Wren Ashdown" || e.PronounSubject != "they" || e.Warm != 9 || e.Outgoing != 2 || e.Curious == 0 {
		t.Fatalf("the customer isn't as asked, or lost what the seed gave: %+v", e)
	}
	if e.Placement.Cell != b.Entities[b.playerID()].Placement.Cell {
		t.Fatal("the customer isn't on the street with the player")
	}
	if b.homeOf(customer) == nil || b.workplaceOf(customer) != nil {
		t.Fatal("a given person keeps their home and takes nobody's job")
	}
	if f := b.Entities[b.GivenID("friend")]; f.Placement.Cell != e.Placement.Cell || !f.Seated {
		t.Fatal("the friend isn't seated beside the customer")
	}
	if b.Entities[b.GivenID("by the coop")].Placement.Cell != b.Entities["town/laying-coop"].Placement.Cell {
		t.Fatal("not beside the coop")
	}
	shop := b.Entities[reader].Placement.Cell
	if bz := b.businessOn(shop.FloorID); bz == nil || bz.Kind != shopKind {
		t.Fatal("the reader isn't in the", shopKind, shop)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}

	// Same seed, same people: the town around them is the seed's.
	again, err := setup.NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil || again.town.GivenID("customer") != customer {
		t.Fatal("the same seed gave someone else", err)
	}

	// They act by the same rules as anyone.
	if r := c.Submit(customer, spatialProposal(c, "wait", ActionWait, ActionArgs{})); r.Status != "accepted" {
		t.Fatal("a given person can't act:", r)
	}

	// Saved and reloaded.
	saved, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(saved, "town", c.clock)
	if err != nil || restored.GivenID("customer") != customer || restored.Entities[customer].Name != "Wren Ashdown" {
		t.Fatal("given people didn't reload", err)
	}

	// Asking for the impossible is refused.
	for name, bad := range map[string][]GivenPerson{
		"no key":        {{Name: "Ana Example"}},
		"same key":      {{Key: "a"}, {Key: "a"}},
		"taken name":    {{Key: "a", Name: b.Entities[b.TownsfolkID(1)].Name}},
		"bad pronouns":  {{Key: "a", Pronouns: "xe"}},
		"bad trait":     {{Key: "a", Traits: map[string]int{"tall": 3}}},
		"missing place": {{Key: "a", At: "lighthouse"}},
		"beside nobody": {{Key: "a", With: "b"}},
		"beside itself": {{Key: "a", With: "a"}},
	} {
		s := setup
		s.Given = bad
		if _, err := s.NewCoordinator(Scope{"town", "main"}, 42); err == nil {
			t.Error("accepted:", name)
		}
	}
}
