// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Locked chests, with the brawler's pack (owner, 27 December 2026;
// docs/plans/mods.md, "Locks, lockpicks and chests"). The bank has one, and
// by the seed so do a few homes and the back rooms of some shops. Whoever has
// turned the place over finds it, and it has a lock of its own, one of the
// five. Forcing it goes by strength, and the banging carries out to the
// street. Picking it goes by deft and practised hands, makes no noise, and can
// cost the pick. Inside is money, or at home sometimes something worth more
// than what's left in a drawer. It belongs to whoever's place it is, so it's
// burglary like the rest, for the player and the town's burglars alike. There
// are none in the Underslop.
const (
	ActionOpenChest ActionKind = "open_chest" // Body is chestForce or chestPick.

	chestForce, chestPick = "force", "pick"
	chestTried            = "chest_tried"

	chestOpened = mostFinds + 1 // Finds, once it's open.
	chestSturdy = 1             // How much better its lock is than the door's might be.
	hearsChest  = 13            // What somebody in the street has to beat to hear one forced,
	chestCarry  = 6             // this many squares from the door at most.
)

// Seeded: each draws its own (seeded_number.go).
var (
	homesPerChest = seededNumber{"homes per chest", 5, 9}
	shopsPerChest = seededNumber{"shops per chest", 3, 6}
	chestShare    = seededNumber{"chest share", 40, 75} // Out of a hundred of what's kept there that's in it.
)

// chestLoot is what might be in one at home, from the best of what's stolen.
var chestLoot = []string{"brooch", "spoons", "watch"}

// chestIn reports whether a place has one.
func (b *Town) chestIn(floor string) bool {
	per := homesPerChest
	if bz := b.businessOn(floor); bz != nil {
		if bz.Kind == bankKind {
			return true
		}
		per = shopsPerChest
	}
	return seededSample(b.Seed, "chest/"+floor, 0)%uint64(b.number(per)) == 0
}

// chestLock is what its lock is to beat.
func (b *Town) chestLock(floor string) int {
	n := b.numberOf("chest/"+floor, lockHolds) + chestSturdy
	if bz := b.businessOn(floor); bz != nil && slices.Contains(guardedKinds, bz.Kind) {
		n += strongLock
	}
	return n
}

// chestLook is what's said of one when it's found, or "" for none.
func (b *Town) chestLook(floor string) string {
	if !b.chestIn(floor) {
		return ""
	}
	found := b.packLine("brawl-chest-home", "At the bottom of a cupboard, under some blankets, there's a locked chest.")
	if b.businessOn(floor) != nil {
		found = b.packLine("brawl-chest-shop", "In the back room, behind some boxes, there's a locked chest.")
	}
	return found + " " + b.lockWords(levelOf(b.chestLock(floor)))
}

// canOpenChest reports whether someone's found one here and it's still shut.
func (b *Town) canOpenChest(id string) bool {
	e := b.Entities[id]
	return b.brawls() && e.BrokeIn != "" && e.Finds == mostFinds && b.stillInside(e) && b.chestIn(e.BrokeIn)
}

func (b *Town) planChest(id string, actor SpatialEntity, how string) (spatialEffect, *actionFailure) {
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine(line, fallback)}
	}
	switch {
	case !b.brawls() || how != chestForce && how != chestPick:
		return spatialEffect{}, b.invalidRequest("fail-unknown-action", "Unknown spatial action.")
	case actor.BrokeIn != "" && actor.Finds == chestOpened:
		return no("fail-chest-open", "It's open, and there's nothing left in it.")
	case !b.canOpenChest(id):
		return no("fail-chest-none", "You haven't found a chest here.")
	case how == chestPick && b.lockpickOf(id) == "":
		return no("fail-pick-none", "You'd need a lockpick.")
	}
	floor := actor.BrokeIn
	_, outside := b.wayInto(floor)
	payload := EventPayload{HolderID: floor, Body: breakHeld, Destination: outside}
	die := 1 + int(seededSample(b.Seed, "chest/"+id+"/"+floor, uint64(b.now))%20)
	message, mods := b.packLine("brawl-chest-force-held", "You bring your heel down on the lid, and it holds. That was loud."), modifier(actor.Strength)
	if how == chestPick {
		payload.Verdict = lockPicked
		message, mods = b.packLine("brawl-chest-pick-held", "You kneel at the lock and feel about in it, and it doesn't turn."), modifier(actor.Coordination)+actor.Fingers/2
		b.practice(&actor.Fingers, &actor.FingersPractice, &actor.FingersTick, mostFingers, b.now)
	}
	result := func() (spatialEffect, *actionFailure) {
		return spatialEffect{kind: chestTried, payload: payload, entityID: id, entity: actor, message: message}, nil
	}
	if die == 1 || die != 20 && die+mods < b.chestLock(floor) {
		if how == chestPick && die <= pickSnaps {
			payload.ItemID = b.lockpickOf(id)
			message = b.packLine("brawl-pick-snapped", "It turns a little, and then the pick snaps off in your hand.")
		}
		return result()
	}
	payload.Body, actor.Finds = breakIn, chestOpened
	money := b.keptAt(floor, b.numberOf(floor, chestShare))
	if b.businessOn(floor) == nil && (money == 0 || seededSample(b.Seed, "chest/holds/"+floor, 0)%2 == 0) {
		payload.Target = chestLoot[seededSample(b.Seed, "chest/thing/"+floor, 0)%uint64(len(chestLoot))]
		thing := b.lootName(payload.Target)
		if failure := b.canCarry(id, SpatialEntity{Kind: Item, Name: thing, Weight: lootWeight}, true); failure != nil {
			return spatialEffect{}, failure
		}
		message = fillVars(b.packLine("brawl-chest-thing", "The lid comes up. There's a {thing} in there, wrapped in a cloth, and you take it."), map[string]string{"thing": thing})
		return result()
	}
	if money == 0 {
		message = b.packLine("brawl-chest-empty", "The lid comes up, on some old receipts and nothing else.")
		return result()
	}
	payload.Value = uint64(money)
	message = fillVars(b.packLine("brawl-chest-money", "The lid comes up. There's money in there, in a neat roll, and you take {amount}."), map[string]string{"amount": b.amount(money)})
	return result()
}

// wayInto is a place's front door, and the square outside it.
func (b *Town) wayInto(floor string) (door string, outside CellPosition) {
	if bz := b.businessOn(floor); bz != nil {
		return bz.Door, bz.Outside
	}
	if h := b.homeAt(CellPosition{FloorID: floor}); h != nil {
		return h.Door, h.Outside
	}
	return "", CellPosition{}
}

// chestHeard is what a try at one does to the town: what's taken, the pick
// that snapped, and somebody outside who hears one being forced.
func (b *Town) chestHeard(event Event) {
	if event.Kind != chestTried {
		return
	}
	p, thief, floor := event.Payload, event.ActorID, event.Payload.HolderID
	if p.ItemID != "" {
		b.makeGone(p.ItemID)
	}
	if belong := b.belongOn(floor); p.Verdict != lockPicked && len(belong) > 0 {
		for _, id := range b.sortedActors() {
			if !b.hearsForcing(id, event) || id == b.playerID() || b.sameGang(id, thief) || b.isFamily(id, thief) {
				continue
			}
			// They don't know who it is, only that somebody's in there.
			if b.isOfficer(id) || b.check("tells-law/"+id+"/"+thief, uint64(event.Tick), 10, modifier(b.Entities[id].Careful), modifier(b.Entities[id].Outgoing)) {
				b.Fights = append(slices.Clip(b.Fights), Fight{Attacker: thief, Victim: belong[0], At: p.Destination, Tick: event.Tick, Harm: 1})
				b.fetchLaw(p.Destination, id, event.Tick)
				break
			}
		}
	}
	i := b.burglaryBy(thief, floor)
	if p.Body != breakIn || i < 0 || p.Value == 0 && p.Target == "" {
		return
	}
	b.Burglaries = slices.Clone(b.Burglaries)
	g := &b.Burglaries[i]
	if p.Value > 0 {
		g.Money += b.takeKept(floor, thief, b.numberOf(floor, chestShare), int64(p.Value))
	}
	if p.Target != "" {
		name := b.takeLoot(floor, thief, p.Target)
		if g.Thing != "" {
			name = fillVars(b.packLine("brawl-chest-and", "{first} and the {second}"), map[string]string{"first": g.Thing, "second": name})
		}
		g.Thing = name
	}
	t := b.Entities[thief]
	t.WrongAt = event.Tick // Weighs on their night (sleep_quality.go).
	b.Entities[thief] = t
}

// hearsForcing is somebody in the street's roll to hear a chest forced.
func (b *Town) hearsForcing(id string, event Event) bool {
	e, at := b.Entities[id], event.Payload.Destination
	return id != event.ActorID && e.aware() && at.FloorID != "" && e.Placement.Cell.FloorID == at.FloorID && chebyshev(e.Placement.Cell, at) <= chestCarry &&
		b.check("hears-chest/"+id+"/"+event.ActorID, uint64(event.Tick), hearsChest, modifier(e.Perception))
}

// chestTold is the player outside, hearing one forced.
func (b *Town) chestTold(viewer string, e Event) string {
	if e.Kind != chestTried || e.Payload.Verdict == lockPicked || e.ActorID == viewer || !b.hearsForcing(viewer, e) {
		return ""
	}
	door, _ := b.wayInto(e.Payload.HolderID)
	return fillVars(b.packLine("brawl-chest-heard", "Something heavy bangs, twice, behind the {door}."), map[string]string{"door": b.Entities[door].Name})
}

// lockWords is a lock's level in words.
func (b *Town) lockWords(level int) string {
	words := []string{
		"The lock is a flimsy thing. A good shove might do it.",
		"The lock is a plain one, and not new.",
		"The lock is a decent one.",
		"The lock is a strong one, and somebody keeps it oiled.",
		"The lock is as good as they come.",
	}
	return b.packLine(fmt.Sprintf("brawl-lock-%d", level), words[level-1])
}

// levelOf is how good a lock is, from 1 to 5, by what it is to beat.
func levelOf(lock int) int { return min(lockLevels, 1+(lock-flimsyLock)/lockStep) }
