// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// The square view says what kind of place the character is in, and marks
// the graveyard's gate and a grave, so a client needn't read the wording.
func TestSquaresNameThePlace(t *testing.T) {
	t.Parallel()
	for seed := range int64(6) {
		c := mysteryTown(t, seed)
		b := c.town
		g := b.graveyard()
		if g == nil {
			continue
		}
		detailOf := func(v SquareView, ref string) string {
			for _, row := range v.Squares {
				for _, sq := range row {
					if i := slices.IndexFunc(sq.Things, func(x ObservedThing) bool { return x.Ref == ref }); i >= 0 {
						return sq.Things[i].Detail
					}
				}
			}
			return "unseen"
		}
		me := b.Entities["town/player"]
		me.Placement.Cell, me.Seated, me.HiddenBehind = g.Outside, false, ""
		b.Entities["town/player"] = me
		v, err := b.Squares(c.scope, "town/player")
		if err != nil || v.Place != PlaceStreet || detailOf(v, g.Door) != DetailGate {
			t.Fatal(seed, "the street, by the gate:", err, v.Place, detailOf(v, g.Door))
		}
		me.Placement.Cell = g.Entry
		b.Entities["town/player"] = me
		b.Entities[b.graveID()] = SpatialEntity{Kind: Item, Name: "grave of someone", Placement: Placement{Cell: g.Entry}}
		v, err = b.Squares(c.scope, "town/player")
		if err != nil || v.Place != graveyardKind.ID || detailOf(v, b.graveID()) != DetailGrave {
			t.Fatal(seed, "in the graveyard:", err, v.Place, detailOf(v, b.graveID()))
		}
		home := b.homeOf("town/player")
		if home == nil {
			return
		}
		me.Placement.Cell = home.Entry
		b.Entities["town/player"] = me
		if v, _ = b.Squares(c.scope, "town/player"); v.Place != PlaceHome {
			t.Fatal(seed, "at home:", v.Place)
		}
		return
	}
	t.Fatal("no mystery town with a graveyard")
}
