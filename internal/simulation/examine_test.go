// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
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
	moveTo(c.town, player, c.town.Entities[porter].Placement) // Beside them at work.
	examine := spatialProposal(c, "from-street", ActionExamine, ActionArgs{Target: porter})
	want := named(c.town, "You find the second worker standing.")
	if line := c.town.closerAppearance(porter, c.town.Entities[porter].Placement.Cell, true); line != "" {
		want += " " + line
	}
	first := c.Submit(player, examine)
	if first.Status != "accepted" || first.Message != want ||
		!inReach(c.town.Entities[player].Placement.Cell, c.town.Entities[porter].Placement.Cell) {
		t.Fatal(first)
	}
	// Up close a look finds a detail, when the person has one.
	withTraits(c.town, porter, func(e *SpatialEntity) { e.CloseDetail = "one sleeve frayed at the seam" })
	second := c.Submit(player, spatialProposal(c, "up-close", ActionExamine, examine.Args))
	if second.Status != "accepted" || !strings.HasPrefix(second.Message, named(c.town, "You find the second worker standing, one sleeve frayed at the seam.")) {
		t.Fatal(second)
	}
	if retry := submitUnchanged(t, c, player, examine); retry.Message != first.Message {
		t.Fatal("retry used the second worker's later position", retry)
	}
}

func TestWorkerExaminesOnlyVisibleContents(t *testing.T) {
	t.Parallel()
	// The workplace's own floor is lit; dim light was the corner room's
	// with its street door shut (workplace_floor.go).
	for _, tc := range []struct {
		name    string
		open    bool
		finding string
	}{
		{"shut lid", false, "closed, its hinges freshly oiled"},
		{"open", true, "open with the flour tin and the %s inside, its hinges freshly oiled"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
			if err != nil {
				t.Fatal(err)
			}
			baker, crate := workerID(t, c.town, 0), c.town.supplyHolderID()
			b := c.town
			box := b.Entities[crate]
			box.Open = tc.open
			b.Entities[crate] = box
			moveTo(b, baker, Placement{Cell: b.dutySpot("supplies")}) // Beside the crate.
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
			history := b.objectHistory(crate)
			if history == "" || !strings.HasSuffix(result.Message, " "+history) {
				t.Fatal("missing history", result.Message)
			}
			oiled := strings.HasSuffix(strings.TrimSuffix(result.Message, " "+history), ", its hinges freshly oiled. "+b.materialLook(crate))
			if result.Status != "accepted" || !strings.HasPrefix(result.Message, want) || oiled != strings.Contains(finding, "oiled") ||
				strings.Contains(result.Message, "brass key") || strings.Contains(result.Message, "red pencil") ||
				(tc.open && (!strings.Contains(result.Message, "the flour tin") || !strings.Contains(result.Message, "the "+tool))) {
				t.Fatal(result)
			}
		})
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
	if r := submitUnchanged(t, c, player, choice); r.Code != "target_unavailable" || strings.Contains(r.Message, "stained blue") {
		t.Fatal("the other spoon or a private detail slipped into the answer", r)
	}
	// The spoon's private detail, not any blue: eyes can be grey-blue (word batch 17).
	person := c.Submit(player, spatialProposal(c, "see-baker", ActionExamine, ActionArgs{Target: baker}))
	if person.Status != "accepted" || strings.Contains(person.Message, "spoon") || strings.Contains(person.Message, "stained blue") {
		t.Fatal("examining the baker disclosed a private possession", person)
	}
	choice.Observed.Target = first
	if r := c.Submit(player, choice); r.Status != "accepted" || !strings.Contains(r.Message, "its handle worn smooth from use") || strings.Contains(r.Message, "stained blue") {
		t.Fatal("the remaining spoon lost its own mark", r)
	}
}

func TestExamineSomeoneDown(t *testing.T) {
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	other := b.TownsfolkID(1)
	moveTo(b, player, b.Entities[other].Placement)
	for _, pair := range [][2]string{{player, other}, {other, player}} {
		observer, target := pair[0], pair[1]
		original := b.Entities[target]
		e := original
		e.Hurt = downAt
		e.Asleep, e.Seated = false, true
		e.BusyWith, e.BusyUntil = ActionWork, b.now+1
		b.Entities[target] = e
		for _, viewer := range []string{observer, target} {
			v, err := c.Squares(viewer)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, thing := range v.Squares[v.You.Y][v.You.X].Things {
				if thing.Ref == target {
					found = thing.State == StateDown
				}
			}
			if !found {
				t.Fatal("missing down posture", viewer, target)
			}
		}
		rest, failure := b.planSpatial(Observation{ObserverID: target}, Proposal{Action: ActionRest})
		if failure != nil || rest.entity.Seated || !rest.entity.down() || !strings.Contains(rest.message, "rest") {
			t.Fatal("resting while down", failure, rest.message)
		}
		if b.doing(target, e) != "" || b.appearanceToday(target) != "" {
			t.Fatal("still shown doing a task while down", target)
		}
		for range 2 {
			line, _ := b.examination(Observation{ObserverID: observer}, target)
			if !strings.Contains(line, " down") || strings.Contains(line, " standing") {
				t.Fatal(line)
			}
		}
		b.Entities[target] = original
	}
}
