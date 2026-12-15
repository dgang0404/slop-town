// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

func TestExamineSamplesBeforeThePorterMoves(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	porter := workerID(t, c.town, 1)
	const player = "town/player"
	examine := spatialProposal(c, "from-street", ActionExamine, ActionArgs{Target: porter})
	first := c.Submit(player, examine)
	if first.Status != "accepted" || first.Message != "You find the porter standing." ||
		!inReach(c.town.Entities[player].Placement.Cell, c.town.Entities[porter].Placement.Cell) {
		t.Fatal(first)
	}
	// Up close a look finds a detail, when the person has one (full-town
	// people don't yet: full-town-cleanup.md).
	withTraits(c.town, porter, func(e *SpatialEntity) { e.CloseDetail = "one sleeve frayed at the seam" })
	second := c.Submit(player, spatialProposal(c, "up-close", ActionExamine, examine.Args))
	if second.Status != "accepted" || !strings.HasPrefix(second.Message, "You find the porter standing, one sleeve frayed at the seam.") {
		t.Fatal(second)
	}
	if retry := submitUnchanged(t, c, player, examine); retry.Message != first.Message {
		t.Fatal("retry used the porter's later position", retry)
	}
}

func TestBakerExaminesOnlyVisibleContents(t *testing.T) {
	t.Parallel()
	const door = "town/door"
	for _, tc := range []struct {
		name           string
		daylight, open bool
		finding        string
	}{
		{"shut lid", true, false, "closed, its hinges freshly oiled"},
		{"open in daylight", true, true, "open with the flour tin and the %s inside, its hinges freshly oiled"},
		{"open in dim light", false, true, "open with the flour tin and the %s inside"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
			if err != nil {
				t.Fatal(err)
			}
			baker, crate := workerID(t, c.town, 0), c.town.supplyHolderID()
			b := c.town
			box, entrance := b.Entities[crate], b.Entities[door]
			box.Open, entrance.Open = tc.open, tc.daylight
			b.Entities[crate], b.Entities[door] = box, entrance
			b.Entities["town/flour-tin"] = SpatialEntity{Kind: Container, Name: "flour tin", Placement: Placement{HolderID: crate}}
			b.Entities["town/key"] = SpatialEntity{Kind: Item, Name: "brass key", Placement: Placement{HolderID: "town/flour-tin"}}
			b.Entities["town/pencil"] = SpatialEntity{Kind: Item, Name: "red pencil", Placement: Placement{HolderID: "town/player"}}
			for _, ref := range []string{"town/key", "town/pencil"} {
				if r := submitUnchanged(t, c, baker, spatialProposal(c, ref, ActionExamine, ActionArgs{Target: ref})); r.Code != "target_unavailable" {
					t.Fatal(r)
				}
			}
			menu, err := c.AvailableActions(baker)
			if err != nil {
				t.Fatal(err)
			}
			tool := utensilName(b)
			for _, o := range menu {
				if o.Action == ActionExamine && (o.Args.Target == "brass key" || o.Args.Target == "red pencil" || (!tc.open && o.Args.Target == tool)) {
					t.Fatal("menu exposed a hidden target", o)
				}
			}
			result := c.Submit(baker, spatialProposal(c, "crate", ActionExamine, ActionArgs{Target: crate}))
			finding := tc.finding
			if strings.Contains(finding, "%s") {
				finding = strings.ReplaceAll(finding, "%s", tool)
			}
			// The full town's own supplies are listed too, so check what must
			// and mustn't be there.
			want := "You find the " + holderName(b) + " " + strings.SplitN(finding, " ", 2)[0]
			oiled := strings.HasSuffix(result.Message, ", its hinges freshly oiled.")
			if result.Status != "accepted" || !strings.HasPrefix(result.Message, want) || oiled != strings.Contains(finding, "oiled") ||
				strings.Contains(result.Message, "brass key") || strings.Contains(result.Message, "red pencil") ||
				(tc.open && (!strings.Contains(result.Message, "the flour tin") || !strings.Contains(result.Message, "the "+tool))) {
				t.Fatal(result)
			}
		})
	}
}

func TestEarlierPracticeSaveKeepsItsActionMenu(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 43)
	if err != nil {
		t.Fatal(err)
	}
	usePracticeVersion(c.town, knockContentVersion)
	const player = "town/player"
	options, err := c.AvailableActions(player)
	if err != nil || slices.ContainsFunc(options, func(o ActionOption) bool { return o.Action == ActionExamine }) {
		t.Fatal(options, err)
	}
	p := spatialProposal(c, "try-examine", ActionExamine, ActionArgs{Target: "town/door"})
	if r := submitUnchanged(t, c, player, p); r.Code != "action_unavailable" {
		t.Fatal(r)
	}
}

func TestExamineKeepsTheChosenSpoon(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	const second = "town/other-spoon"
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 43)
	if err != nil {
		t.Fatal(err)
	}
	baker, first := workerID(t, c.town, 0), c.town.startingUtensilID()
	b := c.town
	item, worker := b.Entities[first], b.Entities[baker]
	worker.Placement = b.Entities[player].Placement
	item.Placement = worker.Placement
	b.Entities[baker], b.Entities[first] = worker, item
	item.CloseDetail = "its handle stained blue"
	b.Entities[second] = item
	choice := spatialProposal(c, "which-spoon", ActionExamine, ActionArgs{Target: item.Name})
	choice.ByName = true
	if r := submitUnchanged(t, c, player, choice); r.Code != "ambiguous_target" {
		t.Fatal(r)
	}
	choice.Observed.Target = second
	take := c.Submit(baker, spatialProposal(c, "take-blue", ActionTake, ActionArgs{Target: second}))
	if take.Status != "accepted" {
		t.Fatal(take)
	}
	if r := submitUnchanged(t, c, player, choice); r.Code != "target_unavailable" || strings.Contains(r.Message, "blue") {
		t.Fatal("the other spoon or a private detail slipped into the answer", r)
	}
	person := c.Submit(player, spatialProposal(c, "see-baker", ActionExamine, ActionArgs{Target: baker}))
	if person.Status != "accepted" || strings.Contains(person.Message, "spoon") || strings.Contains(person.Message, "blue") {
		t.Fatal("examining the baker disclosed a private possession", person)
	}
	choice.Observed.Target = first
	if r := c.Submit(player, choice); r.Status != "accepted" || !strings.Contains(r.Message, "its handle worn smooth from use") || strings.Contains(r.Message, "blue") {
		t.Fatal("the remaining spoon lost its own mark", r)
	}
}
