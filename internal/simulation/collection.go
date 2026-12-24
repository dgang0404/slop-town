// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"slices"
)

// The collection viewer (owner, 22 December 2026, by the question tool;
// docs/plans/pastimes.md): the things a character has, for a client to show
// one at a time in its small window, the one the card games and chess use
// (owner, 24 December 2026: "the window will be used for the mini games like
// chess and cards"). A bug caught or kept for good, and the keepsakes they
// carry or keep at home. Only what's theirs and what they know of it: a
// bug's name as they'd say it, where it is. Food and tools aren't shown.

// Where a collected thing is, as a client may say it.
const (
	KeptInHand  = "in hand"
	KeptInJar   = "in the jar"
	KeptForGood = "kept for good"
	KeptCarried = "carried"
	KeptAtHome  = "at home"
)

// CollectedThing is one thing a character has.
type CollectedThing struct {
	Ref   string `json:"ref"`
	Kind  string `json:"kind"`          // "bug", or what the thing is by its picture: "book", "cards" (thing_looks.go).
	Name  string `json:"name"`          // As the character would say it.
	Where string `json:"where"`         // One of the Kept words.
	Bug   string `json:"bug,omitempty"` // A bug's own kind in the catalog, for a client's picture of it.
}

// viewedLooks are the kinds of carried thing worth a look in the viewer.
var viewedLooks = []string{"book", "paper", "jewellery", "hat", "clothes", "candle", "clock", "pen", "music", "cards", "toy", "sewing", "flowers"}

// Collection is what a character has, bugs first, for the viewer.
func (b *Town) Collection(actorID string) []CollectedThing {
	e, ok := b.Entities[actorID]
	if !ok {
		return nil
	}
	var things []CollectedThing
	if c := e.Collecting; c != nil {
		if c.Caught != "" {
			where := KeptInHand
			if c.InJar {
				where = KeptInJar
			}
			things = append(things, b.collectedBug(c.Caught, where))
		}
		for _, id := range c.Collection {
			things = append(things, b.collectedBug(id, KeptForGood))
		}
	}
	home := b.homeOf(actorID)
	var kept []CollectedThing
	for id, item := range b.Entities {
		if item.Kind != Item || item.Gone || item.Egg != "" || bugTool(item.wareName()) {
			continue
		}
		look := itemLook(item.Name)
		if !slices.Contains(viewedLooks, look) {
			continue
		}
		where := ""
		at, err := b.PositionOf(id)
		switch {
		case b.carriedBy(id, actorID):
			where = KeptCarried
		case err == nil && home != nil && b.homeAt(at) == home:
			where = KeptAtHome
		default:
			continue
		}
		kept = append(kept, CollectedThing{Ref: id, Kind: look, Name: item.Name, Where: where})
	}
	slices.SortFunc(kept, func(x, y CollectedThing) int {
		return cmp.Or(cmp.Compare(x.Where, y.Where), cmp.Compare(x.Name, y.Name), cmp.Compare(x.Ref, y.Ref))
	})
	return append(things, kept...)
}

// carriedBy is whether a thing is in someone's hands or pockets, or in
// something they carry.
func (b *Town) carriedBy(id, actorID string) bool {
	for steps := 0; steps <= len(b.Entities); steps++ {
		holder := b.Entities[id].Placement.HolderID
		switch holder {
		case "":
			return false
		case actorID:
			return true
		}
		id = holder
	}
	return false
}

// collectedBug is a bug of the town's own, as its finder names it.
func (b *Town) collectedBug(id, where string) CollectedThing {
	thing := CollectedThing{Ref: "bug/" + id, Kind: "bug", Where: where}
	for _, g := range b.Bugs {
		if g.ID != id {
			continue
		}
		if g.Record != nil { // A species from a pack's data: its own name, no picture here.
			thing.Name = b.speciesName(g.Record)
			return thing
		}
		thing.Name, thing.Bug = g.Detail+" "+g.Name, g.ID
		return thing
	}
	return thing
}
