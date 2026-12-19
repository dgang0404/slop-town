// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strconv"
	"testing"
)

// What can be typed is offered too, only when it would be allowed, and
// looking at the list changes nothing.
func TestMoreActionsAreOffered(t *testing.T) {
	t.Parallel()
	rules := ActivityRules{Activities: map[string]Activity{"kites": {Label: "flying a kite", Minutes: 20}}}
	content, err := ComposeContent([]Pack{{Ref: PackRef{"kites", 1}, Rules: rules}})
	if err != nil {
		t.Fatal(err)
	}
	c := townWith(t, 42, TownVillage, 0, -1, content)
	b, id := c.town, c.town.playerID()
	before, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	options, err := c.AvailableActions(id)
	if err != nil {
		t.Fatal(err)
	}
	has := func(a ActionKind) bool {
		return slices.ContainsFunc(options, func(o ActionOption) bool { return o.Action == a })
	}
	if !has(ActionShout) || !has("activity-kites") || has(ActionTurnBack) || has(ActionRefuse) || has(ActionAccuse) || has(ActionArrest) {
		t.Fatal(options)
	}
	if after, err := b.Snapshot(); err != nil || string(after) != string(before) {
		t.Fatal("looking at the choices changed the town", err)
	}
	if b.GameChoices(id) != nil {
		t.Fatal("card choices away from a table")
	}
	g := &EuchreTable{Phase: "ask", Asked: id}
	b.Euchre = g
	if got := b.GameChoices(id); len(got) != 2 || got[0].Body != "yes" || got[1].Body != "no" || got[0].Action != ActionCards {
		t.Fatal(got)
	}
}

// The way to the sports field starts indoors too, upstairs included.
func TestTheFieldIsReachedFromHome(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b, id := c.town, c.town.playerID()
	if !b.atHome(b.Entities[id].Placement.Cell) {
		t.Fatal("the game doesn't begin at home")
	}
	for i := 0; i < 40 && !c.town.onField(id); i++ {
		if r := c.Submit(id, spatialProposal(c, "field-"+strconv.Itoa(i), ActionGoField, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(i, r)
		}
	}
	if !c.town.onField(id) {
		t.Fatal("never got there")
	}
}
