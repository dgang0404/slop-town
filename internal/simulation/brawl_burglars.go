// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"net/url"
	"slices"
)

// Burglars and fences, with the brawler's pack (owner, 22 December 2026;
// docs/plans/mods.md, "A brawler's pack"). A seeded few, from their nature,
// and nothing shown says who. Anyone can do either, the player too.
//
//   - Breaking in. At a home's front door, or a shop's when it's shut: a
//     shoulder against the lock, or a pick in it (brawl_locks.go), once a day.
//     Whoever's looking may see it, and the careful fetch the law.
//   - Turning the place over, a minute at a time: first money, then something
//     that can be sold. A place done over lately has nothing left worth it.
//     Anyone in there awake finds them at it, as they would a blow.
//   - Those who live or work there find it out when they're next in, and never
//     who did it.
//   - The fence. What's stolen can only be sold to one, who pays part of what
//     it's worth. Other crooks and gang members know who that is; anyone else
//     offered it thinks the worse of whoever's selling.
const (
	ActionBreakIn ActionKind = "break_in"
	ActionRansack ActionKind = "ransack"
	ActionSell    ActionKind = "sell"

	crookBurglar, crookFence = "burglar", "fence"

	breakIn, breakHeld = "in", "held"

	seesBreakFrom = 12 // What an onlooker has to beat to see a door forced.
	findsFrom     = 9  // What turning a place over has to beat.
	mostFinds     = 2  // Money, then a thing.
	lootWeight    = 2
	keptBurglary  = 30 // Days the town keeps one.
)

// Seeded: each draws its own (seeded_number.go).
var (
	peoplePerBurglar = seededNumber{"people per burglar", 60, 100}
	peoplePerFence   = seededNumber{"people per fence", 120, 200}
	lockHolds        = seededNumber{"lock holds", 9, 15}      // What getting through a door has to beat (brawl_locks.go).
	doneOver         = seededNumber{"done over", 8, 16}       // Days before a place is worth it again.
	burglesEvery     = seededNumber{"burgles every", 4, 10}   // Days, on average, between a burglar's jobs.
	burglesFrom      = seededNumber{"burgles from", 600, 840} // The minute of the day they set out.
	tinShare         = seededNumber{"tin share", 10, 35}      // Out of a hundred of what's kept at home that's found.
	fencePays        = seededNumber{"fence pays", 30, 55}     // Out of a hundred of what a thing's worth.
)

// loot is what's taken from homes: a name, and what it's worth as a share, out
// of a hundred, of a middling day's pay in the town.
var loot = []struct {
	id, name string
	worth    int64
}{
	{"clock", "mantel clock", 240}, {"frame", "silver picture frame", 180}, {"candlesticks", "pair of candlesticks", 200},
	{"brooch", "brooch", 300}, {"spoons", "case of silver spoons", 320}, {"watch", "good watch", 400},
}

// Burglary is one break-in, as the town keeps it.
type Burglary struct {
	Floor string // The home's or the shop's.
	Thief string
	Tick  int64
	Money int64  `json:",omitempty"`
	Thing string `json:",omitempty"`
	Found int64  `json:",omitempty"` // When someone who belongs there found out.
}

// placeBehind is whose door this is: a home's floor or a business's, where it
// comes in, and who belongs there.
func (b *Town) placeBehind(door string) (floor string, entry CellPosition, belong []string, shop *Business) {
	if h, ok := b.homeBehind(door); ok {
		return h.FloorID, h.Entry, h.household(), nil
	}
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.Door == door && !b.notShop(bz) && !bz.Shut {
			return bz.FloorID, bz.Entry, staffOf(bz), bz
		}
	}
	return "", CellPosition{}, nil, nil
}

// belongOn is who belongs at a burgled place.
func (b *Town) belongOn(floor string) []string {
	if bz := b.businessOn(floor); bz != nil {
		return staffOf(bz)
	}
	if h := b.homeAt(CellPosition{FloorID: floor}); h != nil {
		return h.household()
	}
	return nil
}

func (b *Town) canBreakIn(id, door string) bool {
	e := b.Entities[id]
	floor, _, belong, shop := b.placeBehind(door)
	at, err := b.PositionOf(door)
	return b.brawls() && !b.ruined(door) && err == nil && floor != "" && !slices.Contains(belong, id) && (shop == nil || !b.openAt(shop, b.now)) &&
		b.outdoors(e.Placement.Cell) && inReach(e.Placement.Cell, at) && e.BrokeDay != townDay(b.now) && e.HeldUntil == 0
}

func (b *Town) planBreakIn(view Observation, actor SpatialEntity, door string) (spatialEffect, *actionFailure) {
	return b.planDoor(view, actor, door, false)
}

// planDoor is getting through a locked door: forced by strength, or picked by
// deft and practised hands with a lockpick.
func (b *Town) planDoor(view Observation, actor SpatialEntity, door string, picking bool) (spatialEffect, *actionFailure) {
	id := view.ObserverID
	if !b.brawls() {
		return spatialEffect{}, b.invalidRequest("fail-unknown-action", "Unknown spatial action.")
	}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine(line, fallback)}
	}
	floor, entry, belong, shop := b.placeBehind(door)
	at, err := b.PositionOf(door)
	switch {
	case floor == "" || err != nil:
		return no("fail-break-what", "That's not a door worth forcing.")
	case slices.Contains(belong, id):
		return no("fail-break-own", "You've every right to walk in there.")
	case shop != nil && b.openAt(shop, b.now):
		return no("fail-break-open", "It's open. You could just go in.")
	case !b.outdoors(actor.Placement.Cell) || !inReach(actor.Placement.Cell, at):
		return no("fail-break-far", "Go up to the door first.")
	case actor.BrokeDay == townDay(b.now):
		return no("fail-break-again", "You've tried your luck with one door today.")
	case picking && b.lockpickOf(id) == "":
		return no("fail-pick-none", "You'd need a lockpick.")
	}
	from := actor.Placement.Cell
	die := 1 + int(seededSample(b.Seed, "break/"+id+"/"+door, uint64(b.now))%20)
	payload := EventPayload{Target: door, Body: breakHeld, HolderID: floor, Destination: from}
	message, mods := b.packLine("brawl-break-held", "You put your shoulder to it, twice, and it holds."), modifier(actor.Strength)
	if picking {
		payload.Verdict = lockPicked
		message, mods = b.packLine("brawl-pick-held", "You feel about in the lock for a good while, and it doesn't turn."), modifier(actor.Coordination)+actor.Fingers/2
		b.practice(&actor.Fingers, &actor.FingersPractice, &actor.FingersTick, mostFingers, b.now)
	}
	actor.BrokeDay, actor.Seated, actor.HiddenBehind = townDay(b.now), false, ""
	switch {
	case die == 20 || die != 1 && die+mods >= b.lockOf(door):
		payload.Body, message = breakIn, b.packLine("brawl-break-in", "Something gives, and you're in. Turn the place over, or go out while you can.")
		if picking {
			message = b.packLine("brawl-pick-in", "It turns, with hardly a sound, and you're in. Turn the place over, or go out while you can.")
		}
		actor.Placement.Cell, actor.BrokeIn, actor.Finds, actor.GoingOut = entry, floor, 0, false
	case picking && die <= pickSnaps:
		payload.ItemID = b.lockpickOf(id)
		message = b.packLine("brawl-pick-snapped", "It turns a little, and then the pick snaps off in your hand.")
	}
	return spatialEffect{kind: "door_forced", payload: payload, message: message, entityID: id, entity: actor}, nil
}

// lately is the last break-in at a place, if it was too lately for another to
// be worth it.
func (b *Town) lately(floor string) bool {
	return slices.ContainsFunc(b.Burglaries, func(g Burglary) bool {
		return g.Floor == floor && (g.Money > 0 || g.Thing != "") && townDay(b.now)-townDay(g.Tick) < b.minutesOf(floor, doneOver)
	})
}

// inTheTin is what a place has put by that a burglar would find: a shop's
// till, or what those at home keep there.
func (b *Town) inTheTin(floor string) int64 { return b.keptAt(floor, b.numberOf(floor, tinShare)) }

// keptAt is a share, out of a hundred, of the money at a place.
func (b *Town) keptAt(floor string, share int) (total int64) {
	if bz := b.businessOn(floor); bz != nil {
		return max(0, bz.Money) * int64(share) / 100
	}
	for _, id := range b.belongOn(floor) {
		if e := b.Entities[id]; !b.isChild(id) && !e.Dead {
			total += max(0, e.Money-b.inPockets(id)) * int64(share) / 100
		}
	}
	return total
}

// takeKept moves that share to a thief, from a shop no more than most, and
// from each at home out of what they'd put by. It's how much was taken.
func (b *Town) takeKept(floor, thief string, share int, most int64) (took int64) {
	if bz := b.businessOn(floor); bz != nil {
		took = min(most, max(0, bz.Money))
		bz.Money -= took
	} else {
		for _, id := range b.belongOn(floor) {
			e := b.Entities[id]
			if b.isChild(id) || e.Dead {
				continue
			}
			part := max(0, e.Money-b.inPockets(id)) * int64(share) / 100
			e.Money -= part
			took += part
			b.Entities[id] = e
		}
	}
	t := b.Entities[thief]
	t.Money += took
	b.Entities[thief] = t
	return took
}

// takeLoot puts something stolen from a home in a thief's hands, and is its
// name.
func (b *Town) takeLoot(floor, thief, kind string) string {
	b.WaresMade++
	name := b.lootName(kind)
	b.Entities[fmt.Sprintf("%s/ware-%d", url.PathEscape(b.WorldID), b.WaresMade)] = SpatialEntity{Name: name, Kind: Item, Portable: true, Weight: lootWeight,
		Hot: floor, Worth: b.lootWorth(kind), Placement: Placement{HolderID: thief}}
	return name
}

// burglaryBy is somebody's latest break-in at a place, or -1.
func (b *Town) burglaryBy(thief, floor string) int {
	for i := len(b.Burglaries) - 1; i >= 0; i-- {
		if g := b.Burglaries[i]; g.Floor == floor && g.Thief == thief {
			return i
		}
	}
	return -1
}

// planRansack is turning the place over: money, then a thing, and with both
// found, the chest if there is one (brawl_chests.go).
func (b *Town) planRansack(id string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	effect, failure := b.planSearch(id, actor)
	if failure == nil && effect.entity.Finds == mostFinds {
		if chest := b.chestLook(actor.BrokeIn); chest != "" {
			effect.message += " " + chest
		}
	}
	return effect, failure
}

func (b *Town) planSearch(id string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	if !b.brawls() {
		return spatialEffect{}, b.invalidRequest("fail-unknown-action", "Unknown spatial action.")
	}
	floor := actor.BrokeIn
	if floor == "" || !b.stillInside(actor) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine("fail-ransack-where", "You'd have to have broken in somewhere.")}
	}
	if actor.Finds >= mostFinds || actor.Finds == 0 && b.lately(floor) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine("fail-ransack-bare", "There's nothing left here worth the risk.")}
	}
	payload := EventPayload{HolderID: floor, Destination: actor.Placement.Cell}
	if !b.check("ransack/"+id, uint64(b.now), findsFrom, modifier(actor.Perception), actor.Fingers/2) {
		return spatialEffect{kind: "place_ransacked", payload: payload, entityID: id, entity: actor, message: b.packLine("brawl-ransack-none", "You go through a drawer, and then another. Nothing yet.")}, nil
	}
	actor.Finds++
	if tin := b.inTheTin(floor); actor.Finds == 1 && tin > 0 {
		payload.Value = uint64(tin)
		return spatialEffect{kind: "place_ransacked", payload: payload, entityID: id, entity: actor,
			message: fillVars(b.packLine("brawl-ransack-money", "There's money put by, at the back where people think nobody looks. You take {amount}."), map[string]string{"amount": b.amount(tin)})}, nil
	}
	actor.Finds = mostFinds
	if bz := b.businessOn(floor); bz != nil { // Something off the shelf.
		ware := b.dearestWare(bz)
		if ware == "" {
			return spatialEffect{kind: "place_ransacked", payload: payload, entityID: id, entity: actor, message: b.packLine("brawl-ransack-shelves", "There's nothing on the shelves worth carrying.")}, nil
		}
		if failure := b.canCarryThing(id, ware, b.Entities[ware], true); failure != nil {
			return spatialEffect{}, failure
		}
		payload.Target = ware
		return spatialEffect{kind: "place_ransacked", payload: payload, entityID: id, entity: actor,
			message: fillVars(b.packLine("brawl-ransack-thing", "The {thing} will fetch something, from the right person. You take it."), map[string]string{"thing": b.Entities[ware].Name})}, nil
	}
	l := loot[seededSample(b.Seed, "loot/"+floor, uint64(b.now))%uint64(len(loot))]
	name := b.packLine("loot-"+l.id, l.name)
	if failure := b.canCarry(id, SpatialEntity{Kind: Item, Name: name, Weight: lootWeight}, true); failure != nil {
		return spatialEffect{}, failure
	}
	payload.Body = l.id
	return spatialEffect{kind: "place_ransacked", payload: payload, entityID: id, entity: actor,
		message: fillVars(b.packLine("brawl-ransack-thing", "The {thing} will fetch something, from the right person. You take it."), map[string]string{"thing": name})}, nil
}

// dearestWare is what's worth most on a shop's shelves, or "".
func (b *Town) dearestWare(bz *Business) (best string) {
	most, stock := int64(0), b.stockOf(bz)
	for _, name := range slices.Sorted(maps.Keys(stock)) {
		if price := b.priceOf(bz, name, townDay(b.now)); price > most {
			best, most = stock[name][0], price
		}
	}
	return best
}

// stillInside reports whether someone's in the place they broke into.
func (b *Town) stillInside(e SpatialEntity) bool {
	if h := b.homeAt(e.Placement.Cell); h != nil {
		return h.onFloor(e.BrokeIn)
	}
	return e.Placement.Cell.FloorID == e.BrokeIn
}

// lootWorth is what a thing would fetch honestly.
func (b *Town) lootWorth(id string) int64 {
	i := slices.IndexFunc(loot, func(l struct {
		id, name string
		worth    int64
	}) bool {
		return l.id == id
	})
	return max(1, b.coinsBetween("loot/worth/"+id, 0, wageLeast, wageMost)*loot[i].worth/100)
}

// burgled is a forced door or a ransacking, on the town.
func (b *Town) burgled(event Event) {
	b.chestHeard(event) // brawl_chests.go
	thief, floor := event.ActorID, event.Payload.HolderID
	switch event.Kind {
	case "door_forced":
		if event.Payload.ItemID != "" {
			b.makeGone(event.Payload.ItemID) // The pick snapped.
		}
		belong := b.belongOn(floor)
		if len(belong) == 0 {
			return
		}
		for _, id := range b.sortedActors() {
			if id == thief || !b.seesBreak(id, event) {
				continue
			}
			b.sawCrime(id, event, event.Payload.Target, SightBreakIn) // crime_talk.go
			if id == b.playerID() || b.sameGang(id, thief) || b.isFamily(id, thief) {
				continue
			}
			b.trustLess(id, thief, 2)
			b.coolTo(id, thief)
			if b.isOfficer(id) || b.check("tells-law/"+id+"/"+thief, uint64(event.Tick), 10, modifier(b.Entities[id].Careful), modifier(b.Entities[id].Outgoing)) {
				b.Fights = append(slices.Clip(b.Fights), Fight{Attacker: thief, Victim: belong[0], At: event.Payload.Destination, Tick: event.Tick, Harm: 1})
				b.fetchLaw(event.Payload.Destination, id, event.Tick)
			}
		}
		if event.Payload.Body == breakIn {
			b.Burglaries = append(slices.DeleteFunc(slices.Clone(b.Burglaries), func(g Burglary) bool { return townDay(event.Tick)-townDay(g.Tick) > keptBurglary }),
				Burglary{Floor: floor, Thief: thief, Tick: event.Tick})
		}
	case "place_ransacked":
		i := b.burglaryBy(thief, floor)
		if i < 0 {
			return
		}
		next := slices.Clone(b.Burglaries)
		if event.Payload.Value > 0 {
			next[i].Money += b.takeKept(floor, thief, b.numberOf(floor, tinShare), int64(event.Payload.Value))
		}
		t := b.Entities[thief]
		t.WrongAt = event.Tick // Weighs on their night (sleep_quality.go).
		b.Entities[thief] = t
		if ware := event.Payload.Target; ware != "" {
			e := b.Entities[ware]
			if bz := b.businessOn(floor); bz != nil {
				e.Worth = b.priceOf(bz, e.wareName(), townDay(event.Tick))
			}
			e.Hot, e.ForSale, e.Placement = floor, "", Placement{HolderID: thief}
			b.Entities[ware] = e
			next[i].Thing = e.Name
		}
		if event.Payload.Body != "" {
			next[i].Thing = b.takeLoot(floor, thief, event.Payload.Body)
		}
		b.Burglaries = next
	}
}

func (b *Town) lootName(id string) string {
	for _, l := range loot {
		if l.id == id {
			return b.packLine("loot-"+id, l.name)
		}
	}
	return id
}

// seesBreak is an onlooker's roll to see a door forced.
func (b *Town) seesBreak(id string, event Event) bool {
	e, at, from := b.Entities[id], event.Payload.Destination, seesBreakFrom
	if event.Payload.Verdict == lockPicked {
		from += pickQuiet
	}
	return e.aware() && e.Placement.Cell.FloorID == at.FloorID && chebyshev(e.Placement.Cell, at) <= 2*pickSight &&
		b.opaqueCells(at.FloorID).canSee(e.Placement.Cell.X, e.Placement.Cell.Y, at.X, at.Y) &&
		b.check("sees-break/"+id+"/"+event.ActorID, uint64(event.Tick), from+b.cover(event.ActorID, event.ActorID), modifier(e.Perception))
}

// watchHouses is each minute's look round the places broken into: those who
// belong finding someone at it, or finding it done.
func (b *Town) watchHouses(tick int64) {
	if !b.brawls() {
		return
	}
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if e.BrokeIn == "" {
			continue
		}
		if !b.stillInside(e) {
			e.BrokeIn, e.Finds, e.FoundOut = "", 0, false
			b.Entities[id] = e
			continue
		}
		if e.FoundOut {
			continue
		}
		for _, who := range b.belongOn(e.BrokeIn) {
			if w := b.Entities[who]; !w.aware() || w.Placement.Cell.FloorID != e.Placement.Cell.FloorID {
				continue
			}
			e.FoundOut = true
			b.Entities[id] = e
			b.trustLess(who, id, 3)
			b.coolTo(who, id)
			b.Fights = append(slices.Clip(b.Fights), Fight{Attacker: id, Victim: who, At: b.Entities[who].Placement.Cell, Tick: tick, Harm: 1})
			b.reactToFight(who, id, who, tick)
		}
	}
	for i, g := range b.Burglaries {
		if g.Found != 0 || g.Money == 0 && g.Thing == "" {
			continue
		}
		if t := b.Entities[g.Thief]; t.BrokeIn == g.Floor {
			continue // Still at it.
		}
		for _, who := range b.belongOn(g.Floor) {
			w := b.Entities[who]
			if !w.aware() || w.Placement.Cell.FloorID != g.Floor {
				continue
			}
			if b.Burglaries[i].Found == 0 {
				b.Burglaries = slices.Clone(b.Burglaries)
				b.Burglaries[i].Found = tick
			}
			b.irritate(&w, who, 3)
			b.Entities[who] = w
		}
	}
}

// burgledTold is the player finding their own place done over, or somebody in
// it, this minute.
func (b *Town) burgledTold(id string, tick int64) string {
	at := b.Entities[id].Placement.Cell
	for _, other := range b.sortedActors() {
		o := b.Entities[other]
		if other != id && o.FoundOut && o.BrokeIn != "" && slices.Contains(b.belongOn(o.BrokeIn), id) && o.Placement.Cell.FloorID == at.FloorID &&
			slices.ContainsFunc(b.Fights, func(f Fight) bool { return f.Attacker == other && f.Victim == id && f.Tick == tick }) {
			return fillVars(b.packLine("brawl-burglar-here", "{Name} is in here, with a drawer open, and hadn't expected you."), map[string]string{"Name": capitalize(b.theName(other))})
		}
	}
	for _, g := range b.Burglaries {
		if g.Found != tick || at.FloorID != g.Floor || !slices.Contains(b.belongOn(g.Floor), id) {
			continue
		}
		vars := map[string]string{"amount": b.amount(g.Money), "thing": g.Thing}
		switch {
		case g.Thing == "":
			return fillVars(b.packLine("brawl-burgled-money", "Somebody's been in. The drawers are out, and {amount} is gone."), vars)
		case g.Money == 0:
			return fillVars(b.packLine("brawl-burgled-thing", "Somebody's been in. The drawers are out, and the {thing} is gone."), vars)
		}
		return fillVars(b.packLine("brawl-burgled-both", "Somebody's been in. The drawers are out, and {amount} and the {thing} are gone."), vars)
	}
	return ""
}

// forcedTold is a door forced where the player can see it.
func (b *Town) forcedTold(viewer string, sees bool, e Event) string {
	if e.Kind != "door_forced" || e.ActorID == viewer || !b.seesBreak(viewer, e) {
		return ""
	}
	vars := map[string]string{"Name": capitalize(b.theName(e.ActorID)), "door": b.Entities[e.Payload.Target].Name}
	if e.Payload.Verdict == lockPicked {
		if e.Payload.Body == breakIn {
			return fillVars(b.packLine("brawl-picked-in", "{Name} bends to the lock of the {door} as if they'd dropped something, and is gone inside."), vars)
		}
		return fillVars(b.packLine("brawl-picked-held", "{Name} is bent over the lock of the {door}, and it isn't a key they're using."), vars)
	}
	if e.Payload.Body == breakIn {
		return fillVars(b.packLine("brawl-forced-in", "{Name} puts a shoulder to the {door}, looks round, and slips inside."), vars)
	}
	return fillVars(b.packLine("brawl-forced-held", "{Name} is working at the {door}. It holds."), vars)
}

// fence is the town's nearest thing to a buyer of stolen goods, or "".
func (b *Town) fence() string {
	for _, id := range b.sortedActors() {
		if e := b.Entities[id]; e.Crook == crookFence && !e.Dead {
			return id
		}
	}
	return ""
}

// knowsFence is whether someone could say who buys: another crook, or one of
// a gang.
func (b *Town) knowsFence(id string) bool {
	return b.Entities[id].Crook != "" || b.gangOf(id) >= 0
}

func (b *Town) canSell(id, item, to string) bool {
	e, thing, them := b.Entities[id], b.Entities[item], b.Entities[to]
	return b.brawls() && thing.Hot != "" && !thing.Gone && thing.Placement.HolderID == id && id != to && them.aware() && !b.isChild(to) &&
		inReach(e.Placement.Cell, them.Placement.Cell) && e.OfferedTo != to
}

// planSell is offering something stolen to someone.
func (b *Town) planSell(view Observation, actor SpatialEntity, item, to string) (spatialEffect, *actionFailure) {
	id := view.ObserverID
	thing, them := b.Entities[item], b.Entities[to]
	vars := map[string]string{"Name": capitalize(b.theName(to)), "name": b.theName(to), "thing": thing.Name}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", fillVars(b.packLine(line, fallback), vars)}
	}
	switch {
	case !b.brawls():
		return spatialEffect{}, b.invalidRequest("fail-unknown-action", "Unknown spatial action.")
	case thing.Kind != Item || thing.Placement.HolderID != id:
		return no("fail-sell-yours", "You're not holding that.")
	case thing.Hot == "":
		return no("fail-sell-plain", "Nobody's buying that from you on the quiet.")
	case them.Kind != Actor || to == id || b.isChild(to):
		return no("fail-sell-who", "Not to them.")
	case !inReach(actor.Placement.Cell, them.Placement.Cell):
		return spatialEffect{}, b.walkOverFirst(view, to)
	case !them.aware():
		return no("fail-sell-awake", "{Name} is in no state to buy anything.")
	case actor.OfferedTo == to && them.Crook != crookFence:
		return no("fail-sell-asked", "You've had your answer from {name}.")
	}
	if them.Crook == crookFence {
		pays := min(them.Money, max(1, thing.Worth*int64(b.numberOf(to, fencePays))/100))
		if pays <= 0 {
			return no("fail-sell-broke", "{Name} likes the look of it, and hasn't the money today.")
		}
		vars["amount"] = b.amount(pays)
		return spatialEffect{kind: "hot_sold", payload: EventPayload{Target: item, HolderID: to, Value: uint64(pays)}, entityID: id, entity: actor,
			message: fillVars(b.packLine("brawl-sold", "{Name} turns the {thing} over once, puts it out of sight, and counts {amount} into your hand."), vars)}, nil
	}
	actor.OfferedTo = to
	who := b.fence()
	if b.knowsFence(to) && who != "" && !b.distrusts(to, id) {
		vars["fence"] = b.theName(who)
		return spatialEffect{kind: "hot_offered", payload: EventPayload{Target: item, HolderID: to, Body: "told"}, entityID: id, entity: actor,
			message: fillVars(b.packLine("brawl-sell-told", "{Name} doesn't touch the {thing}. “Not me. Try {fence}, and keep my name out of it.”"), vars)}, nil
	}
	return spatialEffect{kind: "hot_offered", payload: EventPayload{Target: item, HolderID: to, Body: "refused"}, entityID: id, entity: actor,
		message: fillVars(b.packLine("brawl-sell-refused", "{Name} looks at the {thing}, and then at you. “And where did you come by that?”"), vars)}, nil
}

// sold moves the money and the goods, or what someone makes of being asked.
func (b *Town) sold(event Event) {
	item, to := event.Payload.Target, event.Payload.HolderID
	switch event.Kind {
	case "hot_sold":
		s, f, pays := b.Entities[event.ActorID], b.Entities[to], int64(event.Payload.Value)
		pays = min(pays, max(0, f.Money))
		s.Money, f.Money = s.Money+pays, f.Money-pays+b.Entities[item].Worth // It's sold on, quietly, for what it's worth.
		b.Entities[event.ActorID], b.Entities[to] = s, f
		b.makeGone(item)
		b.warmTo(to, event.ActorID)
	case "hot_offered":
		if event.Payload.Body == "refused" {
			b.trustLess(to, event.ActorID, 1)
			b.coolTo(to, event.ActorID)
		}
	}
}

// seedBurglars picks the burglars and the fences, after the pickpockets, from
// those left in the order they're bent. A fence keeps or works in a shop.
func (b *Town) seedBurglars(could []string) {
	burglars, fences := b.townsfolkCount()/b.number(peoplePerBurglar), 0
	if burglars > 0 {
		fences = max(1, b.townsfolkCount()/b.number(peoplePerFence))
	}
	for _, id := range could {
		e := b.Entities[id]
		bz := b.workplaceOf(id)
		switch {
		case e.Crook != "":
			continue
		case fences > 0 && bz != nil && !b.notShop(bz):
			e.Crook = crookFence
			fences--
		case burglars > 0:
			e.Crook, e.Fingers = crookBurglar, b.numberOf(id, thiefFingers)
			b.makeLockpick(id)
			burglars--
		}
		b.Entities[id] = e
	}
}

// burglarTurn is a burglar's move: a job every few days, and a visit to the
// fence with what came of it.
func (b *Town) burglarTurn(id string, e SpatialEntity, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if e.Crook != crookBurglar {
		return spatialEffect{}, false
	}
	done := func(p Proposal) (spatialEffect, bool) {
		effect := act(p)
		return effect, effect.kind != ""
	}
	if e.BrokeIn != "" && b.stillInside(e) {
		if !e.FoundOut && e.Finds < mostFinds && !b.lostNerve(id, e) {
			if effect, ok := done(Proposal{Action: ActionRansack}); ok {
				return effect, true
			}
		}
		if !e.FoundOut && b.canOpenChest(id) && !b.lostNerve(id, e) { // brawl_chests.go
			how := chestForce
			if b.lockpickOf(id) != "" {
				how = chestPick
			}
			if effect, ok := done(Proposal{Action: ActionOpenChest, Args: ActionArgs{Body: how}}); ok {
				return effect, true
			}
		}
		return done(Proposal{Action: ActionGoOut})
	}
	day, minute := townDay(b.now), b.ClockMinute(b.now)
	if e.HeldUntil != 0 || b.grieving(id) || !b.freeForTrip(id) || b.underAttack(id) {
		return spatialEffect{}, false
	}
	if b.canAskPicks(id, b.fence()) && b.lockpickOf(id) == "" { // While they're there (brawl_locks.go).
		if effect, ok := done(Proposal{Action: ActionAskPicks, Args: ActionArgs{Target: b.fence()}}); ok {
			return effect, true
		}
	}
	if hot := b.carriesHot(id); hot != "" {
		return b.toTheFence(id, e, hot, done)
	}
	if e.BrokeDay == day {
		e.Casing = ""
		b.Entities[id] = e
		return spatialEffect{}, false
	}
	if e.Casing == "" {
		if e.CasedDay == day || minute < b.minutesOf(id, burglesFrom) || minute >= tripFrom {
			return spatialEffect{}, false
		}
		e.CasedDay = day
		if b.chance("burgles/"+id, uint64(day), uint64(b.numberOf(id, burglesEvery)), 1) {
			e.Casing = b.casing(id, day)
		}
		b.Entities[id] = e
		if e.Casing == "" {
			return spatialEffect{}, false
		}
	}
	giveUp := func() (spatialEffect, bool) {
		e.Casing = ""
		b.Entities[id] = e
		return spatialEffect{}, false
	}
	at := e.Placement.Cell
	if b.homeAt(at) != nil || b.businessAt(at) != nil {
		return done(Proposal{Action: ActionGoOut})
	}
	h, ok := b.homeBehind(e.Casing)
	if !ok || minute >= tripFrom {
		return giveUp()
	}
	if at != h.Outside {
		next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c == h.Outside })
		if !ok {
			return giveUp()
		}
		effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
		if failure != nil {
			return giveUp()
		}
		return effect, true
	}
	if slices.ContainsFunc(h.household(), func(m string) bool { return h.onFloor(b.Entities[m].Placement.Cell.FloorID) }) {
		return giveUp() // Somebody's in: it shows, from the step.
	}
	if b.lockpickOf(id) != "" {
		return done(Proposal{Action: ActionPickLock, Args: ActionArgs{Target: e.Casing}})
	}
	return done(Proposal{Action: ActionBreakIn, Args: ActionArgs{Target: e.Casing}})
}

// lostNerve is a burglar who has been in there long enough.
func (b *Town) lostNerve(id string, e SpatialEntity) bool {
	for _, g := range b.Burglaries {
		if g.Thief == id && g.Floor == e.BrokeIn && b.now-g.Tick > int64(5+b.rangeFor("nerve/"+id, 0, 10)) && townDay(g.Tick) == townDay(b.now) {
			return true
		}
	}
	return false
}

// casing is the front door of a home a burglar has their eye on: not a
// friend's, not one of their own's, and not one done over lately.
func (b *Town) casing(id string, day int64) string {
	var doors []string
	for i := range b.Homes {
		h := &b.Homes[i]
		if h.Vacant || h.Door == "" || h.livesIn(id) || b.lately(h.FloorID) || slices.ContainsFunc(h.household(), func(m string) bool {
			return b.likes(id, m) || b.isFamily(id, m) || b.sameGang(id, m) || b.isOfficer(m)
		}) {
			continue
		}
		doors = append(doors, h.Door)
	}
	if h := b.Home; h != nil && h.Door != "" && !b.lately(h.FloorID) && !b.likes(id, h.Owner) && !b.sameGang(id, h.Owner) {
		doors = append(doors, h.Door)
	}
	if len(doors) == 0 {
		return ""
	}
	return doors[seededSample(b.Seed, "casing/"+id, uint64(day))%uint64(len(doors))]
}

func (b *Town) carriesHot(id string) string {
	for n := range b.WaresMade + 1 {
		item := fmt.Sprintf("%s/ware-%d", url.PathEscape(b.WorldID), n)
		if e := b.Entities[item]; e.Hot != "" && !e.Gone && e.Placement.HolderID == id {
			return item
		}
	}
	return ""
}

// toTheFence is a burglar with something to sell going where the fence works.
func (b *Town) toTheFence(id string, e SpatialEntity, hot string, done func(Proposal) (spatialEffect, bool)) (spatialEffect, bool) {
	who := b.fence()
	if who == "" {
		return spatialEffect{}, false
	}
	if b.canSell(id, hot, who) && b.Entities[who].Money > 0 {
		return done(Proposal{Action: ActionSell, Args: ActionArgs{Target: hot, Container: who}})
	}
	shop := b.workplaceOf(who)
	if shop == nil || !b.openAt(shop, b.now) || b.Entities[who].Placement.Cell.FloorID != shop.FloorID {
		return spatialEffect{}, false
	}
	if at := e.Placement.Cell; at.FloorID == shop.FloorID {
		next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return inReach(c, b.Entities[who].Placement.Cell) })
		if !ok {
			return spatialEffect{}, false
		}
		effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
		return effect, failure == nil
	} else if b.homeAt(at) != nil || b.businessAt(at) != nil {
		return done(Proposal{Action: ActionGoOut})
	}
	return done(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: shop.FloorID}})
}

func (b *Town) validBurglary(id string, e SpatialEntity) error {
	if (e.Hot != "" || e.Worth != 0) && (e.Kind != Item || !b.brawls() || e.Worth < 0) || (e.BrokeIn != "" || e.Casing != "" || e.Finds != 0) && (e.Kind != Actor || !b.brawls() || e.Finds < 0 || e.Finds > chestOpened) {
		return fmt.Errorf("invalid burglary for %q", id)
	}
	return nil
}
