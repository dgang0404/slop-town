// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Locks and lockpicks, with the brawler's pack (owner, 27 December 2026;
// docs/plans/mods.md, "Locks, lockpicks and chests"). Every door's lock is
// one of five, from flimsy to very strong, by the seed; the places with most
// to lose have the best. A close look tells which. There are two ways
// through one. Forcing it goes by strength, needs nothing, and is noticed.
// Picking it goes by deft and practised hands, needs a lockpick, and is
// quiet, and a bad try can snap the pick. The locksmith makes them, and the
// fence has some for those who know to ask. The player and the town's
// burglars go by the same rules.
const (
	ActionPickLock ActionKind = "pick_lock"
	ActionAskPicks ActionKind = "ask_lockpicks"

	lockpick   = "lockpick"
	wareCrook  = "crook"  // What such a ware is for (shop_needs.go).
	lockPicked = "picked" // A door_forced's verdict, when it was a pick that did it.

	pickQuiet   = 5  // How much harder it is to notice a lock being picked than a door forced.
	pickSnaps   = 4  // A try that fails with the die at this or under breaks the pick.
	strongLock  = 5  // What a place with more to lose adds to its lock.
	lockLevels  = 5  // From flimsy to very strong,
	lockStep    = 2  // each this much harder than the last,
	flimsyLock  = 9  // from this, the least a lock can be.
	picksLeast  = 8  // What a pick costs at the locksmith's,
	picksMost   = 16 // at the most.
	picksWeight = 1
)

// Seeded: it draws its own (seeded_number.go).
var fenceAsks = seededNumber{"fence asks", 130, 200} // Out of a hundred of the shop's price: what the fence wants for one.

// guardedKinds are the places with most to lose.
var guardedKinds = []string{"bank", "jeweller", "pawnshop", "casino", "locksmith"}

// lockOf is what getting through a door has to beat.
func (b *Town) lockOf(door string) int {
	n := b.numberOf(door, lockHolds)
	if _, _, _, shop := b.placeBehind(door); shop != nil && slices.Contains(guardedKinds, shop.Kind) {
		n += strongLock
	}
	return n
}

// lockLevel is how good a door's lock is, from 1 to 5.
func (b *Town) lockLevel(door string) int {
	return min(lockLevels, 1+(b.lockOf(door)-flimsyLock)/lockStep)
}

// lockLook is what a close look at a door says of its lock, to anyone who
// doesn't live or work behind it.
func (b *Town) lockLook(id, door string) string {
	floor, _, belong, _ := b.placeBehind(door)
	if !b.brawls() || floor == "" || slices.Contains(belong, id) {
		return ""
	}
	words := []string{
		"The lock is a flimsy thing. A good shove might do it.",
		"The lock is a plain one, and not new.",
		"The lock is a decent one.",
		"The lock is a strong one, and somebody keeps it oiled.",
		"The lock is as good as they come.",
	}
	level := b.lockLevel(door)
	return b.packLine(fmt.Sprintf("brawl-lock-%d", level), words[level-1])
}

// lockpickOf is a lockpick somebody's carrying, or "".
func (b *Town) lockpickOf(id string) (best string) {
	for item, e := range b.Entities {
		if e.Placement.HolderID == id && !e.Gone && e.wareName() == lockpick && (best == "" || item < best) {
			best = item
		}
	}
	return best
}

// makeLockpick puts a new one in somebody's pocket.
func (b *Town) makeLockpick(id string) {
	b.WaresMade++
	b.Entities[fmt.Sprintf("%s/ware-%d", url.PathEscape(b.WorldID), b.WaresMade)] = SpatialEntity{Name: lockpick, Kind: Item, Portable: true, Weight: picksWeight, Placement: Placement{HolderID: id}}
}

// stockLockpicks has the locksmith sell them, in a town with one.
func (b *Town) stockLockpicks() {
	if slices.ContainsFunc(b.Businesses, func(bz Business) bool { return bz.Kind == "locksmith" }) {
		b.CatalogWares = append(slices.Clip(b.CatalogWares), catalog.Ware{Kind: "locksmith", Name: lockpick, Least: picksLeast, Most: picksMost, Use: wareCrook})
	}
}

// canAskPicks reports whether someone could ask another, here, for a lockpick.
func (b *Town) canAskPicks(id, who string) bool {
	e, them := b.Entities[id], b.Entities[who]
	return b.brawls() && id != who && them.Kind == Actor && them.aware() && !b.isChild(who) && inReach(e.Placement.Cell, them.Placement.Cell)
}

// planAskPicks is asking somebody for a lockpick on the quiet: the fence has
// one, at a price, and anyone else wonders why.
func (b *Town) planAskPicks(view Observation, actor SpatialEntity, who string) (spatialEffect, *actionFailure) {
	id, them := view.ObserverID, b.Entities[who]
	if !b.brawls() {
		return spatialEffect{}, b.invalidRequest("fail-unknown-action", "Unknown spatial action.")
	}
	price := b.coinsBetween("lockpick/fence", 0, picksLeast, picksMost) * int64(b.numberOf(who, fenceAsks)) / 100
	vars := map[string]string{"Name": capitalize(b.theName(who)), "name": b.theName(who), "amount": b.amount(price)}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", fillVars(b.packLine(line, fallback), vars)}
	}
	switch {
	case them.Kind != Actor || who == id || b.isChild(who):
		return no("fail-sell-who", "Not to them.")
	case !inReach(actor.Placement.Cell, them.Placement.Cell):
		return spatialEffect{}, b.walkOverFirst(view, who)
	case !them.aware():
		return no("fail-picks-awake", "{Name} is in no state to answer.")
	case them.Crook != crookFence && actor.OfferedTo == who:
		return no("fail-sell-asked", "You've had your answer from {name}.")
	case them.Crook != crookFence:
		actor.OfferedTo = who
		return spatialEffect{kind: "picks_asked", payload: EventPayload{Target: who}, entityID: id, entity: actor,
			message: fillVars(b.packLine("brawl-picks-refused", "{Name} looks at you. “And what would you want one of those for?”"), vars)}, nil
	case actor.Money < price:
		return no("fail-picks-dear", "“{amount},” says {name}, and you haven't got it.")
	}
	if failure := b.canCarry(id, SpatialEntity{Kind: Item, Name: lockpick, Weight: picksWeight}, true); failure != nil {
		return spatialEffect{}, failure
	}
	return spatialEffect{kind: "picks_bought", payload: EventPayload{Target: who, Value: uint64(price)}, entityID: id, entity: actor,
		message: fillVars(b.packLine("brawl-picks-bought", "{Name} looks past you at the door, and takes {amount}. There's a lockpick in your hand, and nobody said anything."), vars)}, nil
}

// askedPicks moves the money and the pick, or what someone makes of being
// asked.
func (b *Town) askedPicks(event Event) {
	id, who := event.ActorID, event.Payload.Target
	switch event.Kind {
	case "picks_bought":
		e, f := b.Entities[id], b.Entities[who]
		pays := min(int64(event.Payload.Value), max(0, e.Money))
		e.Money, f.Money = e.Money-pays, f.Money+pays
		b.Entities[id], b.Entities[who] = e, f
		b.makeLockpick(id)
	case "picks_asked":
		b.trustLess(who, id, 1)
	}
}
