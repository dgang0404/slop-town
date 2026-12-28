// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
)

// Making things at home (docs/plans/materials.md, “Crafting”). Work that only
// wants a pair of hands and a table can be done there: sewing, paper, baskets.
//
// Townsfolk do it too. Some are crafty. When one of them means to give somebody
// a present, they'd sooner buy cloth, paper or willow and make it themselves,
// at home that evening, and hand it over when next they meet. A present made by
// whoever gives it can please more, by the nature of who's given it.
const (
	makingNeed = 4 // Beside the other needs in wareNeed (shop_needs.go).
	madeAt     = 9
	madeFine   = 3
)

// craftyOf: whoever draws the least is crafty, and so is whoever draws one
// more and is careful too (seeded_number.go).
var craftyOf = seededNumber{"crafty", 1, 6}

// homeCrafts are the crafts that can be done at home.
var homeCrafts = []string{"tailor", "haberdasher", "milliner", "basket maker", "ropemaker", "bindery", "stationer"}

// homeProjects are what a present might be made into, by what it's made from.
var homeProjects = map[string][]string{
	"bolt of cloth":    {"blanket", "string bag", "kite", "apron", "shirt", "hat"},
	"ream of paper":    {"notebook", "bookmark"},
	"bundle of willow": {"basket", "picnic basket"},
}

// homeIdeas are the things to make at home that have no recipe of their own.
func homeIdeas() []string {
	var out []string
	for _, part := range slices.Sorted(maps.Keys(homeProjects)) {
		out = append(out, homeProjects[part]...)
	}
	return out
}

// crafty reports whether a townsperson likes making things.
func (b *Town) crafty(id string) bool {
	n := b.numberOf(id, craftyOf)
	return id != b.playerID() && !b.isChild(id) && b.homeOf(id) != nil &&
		(n == craftyOf.least || n == craftyOf.least+1 && b.Entities[id].Careful >= outgoingLevel)
}

// wantsToMake reports whether they'd buy this to make somebody a present of.
func (b *Town) wantsToMake(id, name string, day int64) bool {
	return len(homeProjects[name]) > 0 && b.crafty(id) && !b.carriesGift(id) && b.giftFor(id, day) != ""
}

// homeMaking is a townsperson's evening at the kitchen table, making the
// present they bought the stuff for. They answer no choices: it goes by the
// same check as anybody's.
func (b *Town) homeMaking(id string, e SpatialEntity) spatialEffect {
	if b.makingNow(id) != nil {
		effect, _ := b.planMake(id, e, makeAuto)
		return effect
	}
	if !e.Shopping {
		return spatialEffect{}
	}
	for _, item := range slices.Sorted(maps.Keys(b.Entities)) {
		it := b.Entities[item]
		ideas := homeProjects[it.Name]
		if it.Placement.HolderID != id || it.GiftFor == "" || it.Gone || len(ideas) == 0 {
			continue
		}
		effect, _ := b.planMake(id, e, ideas[seededSample(b.Seed, "make/idea/"+item, 0)%uint64(len(ideas))])
		return effect
	}
	return spatialEffect{}
}

// madePresent is a present whoever gave it made themselves: it may warm the
// one given it a second time (shop_needs.go).
func (b *Town) madePresent(giver, to string, event Event) {
	item := b.Entities[event.Payload.Target]
	if item.MadeBy != giver {
		return
	}
	mods := []int{modifier(b.Entities[to].Warm)}
	if item.Finish == finishFine {
		mods = append(mods, madeFine)
	}
	if b.check("present/made/"+to+"/"+giver, uint64(event.Tick), madeAt, mods...) {
		b.warmTo(to, giver)
	}
}
