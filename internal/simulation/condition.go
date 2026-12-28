// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Wear, breaking and mending (docs/plans/materials.md, steps 2 and 3; the
// owner's answers, 27 December 2026). A thing is whole, worn, damaged or
// broken. One rule moves it on: harm of some kind, and how badly that kind does
// for what the thing's made of. A drop breaks a china cup about one time in
// three; use wears a tool out over weeks; rain spoils what's left outside.
//
// Anything short of broken can be mended. Broken things can too, in a town
// that can't get slop material; in one that can, a broken thing is gone for
// good unless there's slop material in it. Whoever's trade it is mends it for
// money, and never fails. Anyone can try it themselves, at such a bench or at
// home, and make it worse.
const (
	conditionWhole = iota
	conditionWorn
	conditionDamaged
	conditionBroken
)

const (
	harmDrop = "drop"
	harmUse  = "use"
	harmWet  = "wet"

	ActionMend  ActionKind = "mend" // Body is "" to do it yourself, or mendTrade.
	mendTrade              = "trade"
	thingMended            = "thing_mended"

	slopFamily  = "slop" // The family of the materials that keep a broken thing from being lost.
	harmOutOf   = 15     // A material's harm is out of this.
	usesPerHarm = 3      // A day's use does a third of the harm a drop would.
	mendAt      = 9      // To beat, to mend something worn yourself.
	mindEven    = 10     // To beat, to laugh off a thing of your own that somebody broke.
	mendHarder  = 2      // More for each step worse than worn, and for doing it at home.
)

// mendTakes is how many minutes a mending takes, by the trade or by yourself.
var mendTakes = seededNumber{"mending takes", 20, 40}

var conditionIDs = []string{"thing-worn", "thing-damaged", "thing-broken", "thing-breaks", "thing-breaks-lost", "thing-chips", "mend-done", "mend-better", "mend-worse", "mend-trade", "mend-trade-free", "mend-put-right", "broke-minded", "broke-laughed",
	"fail-mend-whole", "fail-mend-hold", "fail-mend-bench", "fail-mend-trade", "fail-mend-dear", "fail-mend-today", "fail-mend-args", "fail-stall-broken"}

func init() {
	longActionMinutes[ActionMend], longActionVerb[ActionMend] = int64(mendTakes.most), "mending"
}

// mendersOf are the kinds of place that can mend a craft's things.
var mendersOf = map[string][]string{
	"carpenter": {"carpenter", "upholsterer", "builders-yard"}, "cooper": {"carpenter", "brewery"}, "basket maker": {"carpenter", "haberdasher"}, "painter": {"photographer", "carpenter"},
	"smithy": {"smithy", "locksmith", "hardware-shop"}, "mason": {"builders-yard"}, "glazier": {"builders-yard", "optician"}, "pottery": {"pottery"},
	"tailor": {"tailor", "haberdasher", "laundry"}, "haberdasher": {"haberdasher", "tailor"}, "milliner": {"milliner", "tailor"}, "ropemaker": {"haberdasher", "hardware-shop"},
	"cobbler": {"cobbler"}, "saddler": {"cobbler"}, "watchmaker": {"watchmaker", "jeweller"}, "jeweller": {"jeweller", "watchmaker"}, "optician": {"optician"},
	"bindery": {"bindery", "print-shop"}, "printer": {"print-shop", "bindery"}, "stationer": {"stationer", "bindery"}, "chandler": {"chandler", "hardware-shop"},
}

// getsSlop reports whether this town can get slop material: a pack brings it.
func (b *Town) getsSlop() bool {
	return slices.ContainsFunc(b.materialList(), func(m Material) bool { return m.Family == slopFamily })
}

// lostWhenBroken reports whether breaking is the end of a thing.
func (b *Town) lostWhenBroken(id string, e SpatialEntity) bool {
	m := b.madeOf(id, e)
	return b.getsSlop() && (m == nil || m.Family != slopFamily)
}

// harmed is a thing after one harm of a kind. outOf is what the material's
// harm is out of: harmOutOf for a knock, more for something gentler.
func (b *Town) harmed(id string, e SpatialEntity, kind string, outOf int, tick int64) SpatialEntity {
	m := b.madeOf(id, e)
	if m == nil || e.Condition >= conditionBroken || !b.chance("harm/"+kind+"/"+id, uint64(tick), uint64(outOf), int64(m.Harms[kind])) {
		return e
	}
	e.Condition++
	if m.Brittle && kind == harmDrop {
		e.Condition = conditionBroken
	}
	return e
}

// dropped is a thing let fall on purpose or not, and what whoever dropped it
// is told. Deft hands put things down without harm.
func (b *Town) droppedThing(actor SpatialEntity, id string, e SpatialEntity) (SpatialEntity, string) {
	if actor.Coordination >= deftLevel {
		return e, ""
	}
	was := e.Condition
	e = b.harmed(id, e, harmDrop, harmOutOf, b.now)
	vars := map[string]string{"thing": e.Name}
	switch {
	case e.Condition == was:
		return e, ""
	case e.Condition < conditionBroken:
		return e, " " + b.fillPhrase("thing-chips", "It lands badly, and the {thing} is the worse for it.", vars)
	case b.lostWhenBroken(id, e):
		return e, " " + b.fillPhrase("thing-breaks-lost", "The {thing} breaks. There's no putting it back together.", vars)
	}
	return e, " " + b.fillPhrase("thing-breaks", "The {thing} breaks. The pieces are all there: somebody might mend it.", vars)
}

// afterDrop is what follows a drop: a thing past mending is gone, and whoever
// it belonged to minds, or laughs, if they saw (notebook.go).
func (b *Town) afterDrop(event Event, e *SpatialEntity) {
	id := event.Payload.Target
	was := b.Entities[id].Condition
	if e.Condition == was || e.Condition < conditionBroken {
		return
	}
	if owner := b.ownerOf(id, *e); owner != "" && owner != event.ActorID && slices.Contains(b.onlookers(event.ActorID), owner) {
		b.mindsBroken(owner, event.ActorID, event.Tick)
		if b.minds(owner, event.ActorID) {
			b.keepBreakage(owner, id, &Breakage{By: event.ActorID, Name: e.Name, Cost: b.mendPrice(*e)})
		}
	}
	if b.lostWhenBroken(id, *e) {
		e.Gone, e.Placement, e.Condition = true, Placement{}, conditionWhole
	}
}

// brokeLine is how its owner takes a thing being broken, for whoever broke it
// (coordinator.go).
func (b *Town) brokeLine(before *Town, id, item string) string {
	was, e := before.Entities[item], b.Entities[item]
	owner := before.ownerOf(item, was)
	if was.Condition == conditionBroken || e.Condition != conditionBroken && !e.Gone || owner == "" || owner == id || !slices.Contains(b.onlookers(id), owner) {
		return ""
	}
	vars := map[string]string{"Name": capitalize(b.theName(owner))}
	if b.minds(owner, id) {
		return b.fillPhrase("broke-minded", "{Name} looks at the pieces, and then at you.", vars)
	}
	return b.fillPhrase("broke-laughed", "{Name} laughs. “I never liked it.”", vars)
}

// ownerOf is whose a thing is, when it's a shop's or a home's: whoever keeps
// the shop, or lives there.
func (b *Town) ownerOf(id string, e SpatialEntity) string {
	if bz := b.businessOn(e.ForSale); bz != nil {
		return bz.Worker
	}
	for i := range b.Businesses {
		if strings.HasPrefix(id, b.Businesses[i].FloorID+"/") {
			return b.Businesses[i].Worker
		}
	}
	for i := range b.Homes {
		if h := &b.Homes[i]; !h.Vacant && strings.HasPrefix(id, h.Entry.FloorID+"/") {
			for _, who := range b.sortedActors() {
				if b.homeOf(who) == h && !b.isChild(who) {
					return who
				}
			}
		}
	}
	return ""
}

// minds reports whether this person minds a thing of theirs broken by that
// one, by their nature: warm people laugh it off more often.
func (b *Town) minds(owner, by string) bool {
	return !b.check("broke/mind/"+owner+"/"+by, 0, mindEven, modifier(b.Entities[owner].Warm))
}

func (b *Town) mindsBroken(owner, by string, tick int64) {
	if b.minds(owner, by) {
		b.react(reaction{who: owner, about: by, feeling: feelIrritated, steps: 1})
		b.coolTo(owner, by)
		return
	}
	b.react(reaction{who: owner, about: by, feeling: feelPleased, steps: 1})
}

// usedThing is a day's use of something, at most once a day (work.go).
func (b *Town) usedThing(id string, tick int64) {
	e, ok := b.Entities[id]
	if day := townDay(tick); !ok || e.Kind != Item || e.Gone || e.UsedDay == day {
		return
	} else {
		e.UsedDay = day
	}
	if e.Condition < conditionDamaged { // Nobody works on with it till it falls apart.
		e = b.harmed(id, e, harmUse, harmOutOf*usesPerHarm, tick)
	}
	b.Entities[id] = e
}

// workTool is the tool of the place somebody works in.
func (b *Town) workTool(bz *Business) string {
	if bz == nil {
		return ""
	}
	if id := bz.FloorID + "/" + toolSlot; b.Entities[id].Kind == Item && !b.Entities[id].Gone {
		return id
	}
	return ""
}

// conditionRounds is the rain on things left lying outside, once an hour
// (changes.go).
func (b *Town) conditionRounds(tick int64) {
	if b.ClockMinute(tick)%60 != 0 || !b.hasSky() || !slices.Contains([]string{"rain", "snow"}, b.weatherAt(tick)) {
		return
	}
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
		e := b.Entities[id]
		if e.Kind != Item || e.Gone || !e.Portable || e.Placement.HolderID != "" || !b.outdoors(e.Placement.Cell) {
			continue
		}
		if after := b.harmed(id, e, harmWet, harmOutOf, tick); after.Condition != e.Condition {
			if after.Condition == conditionBroken && b.lostWhenBroken(id, after) {
				after.Gone, after.Placement, after.Condition = true, Placement{}, conditionWhole
			}
			b.Entities[id] = after
		}
	}
}

// conditionLook is how worn a thing looks, close to (examine.go).
func (b *Town) conditionLook(id string) string {
	switch b.Entities[id].Condition {
	case conditionWorn:
		return b.phrase("thing-worn", "It's worn, but there's plenty of use left in it.")
	case conditionDamaged:
		return b.phrase("thing-damaged", "It's damaged: one more knock, and that'd be it.")
	case conditionBroken:
		return b.phrase("thing-broken", "It's broken.")
	}
	return ""
}

// mendsAt reports whether a place can mend a thing, by its craft.
func (b *Town) mendsAt(bz *Business, item SpatialEntity) bool {
	kind := b.kindOfThing(item.Name)
	return bz != nil && kind != nil && slices.Contains(mendersOf[kind.Craft], bz.Kind)
}

func (b *Town) mendPrice(e SpatialEntity) int64 {
	if !b.hasMoney() {
		return 0
	}
	return b.coins(int64(e.Condition))
}

// wornPrice is a price for a thing in the state it's in.
func (b *Town) wornPrice(price int64, e SpatialEntity) int64 {
	return max(1, finishPrice(price, e)*int64(conditionBroken-e.Condition)/conditionBroken) // crafting.go
}

// craftSkill is the skill a craft grows (skills.go): its own name, as data in
// the skill list, so a pack's craft grows the same way.
func craftSkill(craft string) string { return strings.ReplaceAll(craft, " ", "-") }

// craftOf is the skill that makes and mends a thing, or "".
func (b *Town) craftOf(item SpatialEntity) string {
	if kind := b.kindOfThing(item.Name); kind != nil {
		return craftSkill(kind.Craft)
	}
	return ""
}

// tradeSkill is how good whoever keeps a trade already is at its craft.
var tradeSkill = seededNumber{"trade skill", 4, 8}

// seedCrafts gives whoever keeps a shop the skill of each craft it mends.
func (b *Town) seedCrafts() {
	for _, craft := range slices.Sorted(maps.Keys(mendersOf)) {
		for i := range b.Businesses {
			bz := &b.Businesses[i]
			e, ok := b.Entities[bz.Worker]
			if !ok || !slices.Contains(mendersOf[craft], bz.Kind) {
				continue
			}
			e.Record.Skills = maps.Clone(e.Record.Skills)
			if e.Record.Skills == nil {
				e.Record.Skills = map[string]Proficiency{}
			}
			e.Record.Skills[craftSkill(craft)] = Proficiency{Skill: b.numberOf(bz.Worker, tradeSkill)}
			b.Entities[bz.Worker] = e
		}
	}
}

// mendBench is whether somebody has somewhere to mend a thing: a bench of its
// trade, their own work's tool where they work, or their own home, which is
// harder.
func (b *Town) mendBench(id, itemID string) (ok, home bool) {
	at := b.Entities[id].Placement.Cell
	bz := b.businessAt(at)
	if bz != nil && (b.mendsAt(bz, b.Entities[itemID]) || b.employedAt(bz, id) && itemID == b.workTool(bz)) {
		return true, false
	}
	h := b.homeAt(at)
	return h != nil && h == b.homeOf(id), true
}

// mendable are the worn things somebody could see to where they are, and how.
func (b *Town) mendable(id string) []ActionArgs {
	var out []ActionArgs
	e := b.Entities[id]
	for _, item := range slices.Sorted(maps.Keys(b.Entities)) {
		thing := b.Entities[item]
		if thing.Placement.HolderID != id || thing.Condition == conditionWhole {
			continue
		}
		if ok, _ := b.mendBench(id, item); ok && thing.MendDay != townDay(b.now) {
			out = append(out, ActionArgs{Target: item})
		}
		if bz := b.businessAt(e.Placement.Cell); b.mendsAt(bz, thing) && !b.employedAt(bz, id) && b.shopOpen(bz, b.now) && b.staffedNow(bz) && e.Money >= b.mendPrice(thing) {
			out = append(out, ActionArgs{Target: item, Body: mendTrade})
		}
	}
	return out
}

// planMend is mending something, or having it mended.
func (b *Town) planMend(id string, actor SpatialEntity, itemID, how string) (spatialEffect, *actionFailure) {
	item := b.Entities[itemID]
	bz, price := b.businessAt(actor.Placement.Cell), b.mendPrice(item)
	vars := map[string]string{"thing": item.Name, "price": b.amount(price), "money": b.amount(actor.Money)}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, vars)}
	}
	own := bz != nil && b.employedAt(bz, id) && itemID == b.workTool(bz)
	switch {
	case item.Kind != Item || item.Gone || item.Placement.HolderID != id && !own:
		return no("fail-mend-hold", "You need to have it with you.")
	case item.Condition == conditionWhole:
		return no("fail-mend-whole", "There's nothing wrong with the {thing}.")
	}
	payload := EventPayload{Target: itemID, Body: how}
	line, fallback := "mend-trade", "They turn the {thing} over twice, and don't say anything until it's done. You'd have to look for the join. That's {price}."
	if price == 0 {
		line, fallback = "mend-trade-free", "They turn the {thing} over twice, and don't say anything until it's done. You'd have to look for the join."
	}
	if how == mendTrade {
		switch {
		case !b.mendsAt(bz, item) || !b.shopOpen(bz, b.now) || !b.staffedNow(bz):
			return no("fail-mend-trade", "Nobody here can mend the {thing} just now. It wants somebody whose trade it is.")
		case actor.Money < price:
			return no("fail-mend-dear", "Mending the {thing} is {price}, and you have only {money}.")
		}
		payload.Shop, payload.Delta = bz.FloorID, price
	} else {
		ok, home := b.mendBench(id, itemID)
		switch {
		case !ok:
			return no("fail-mend-bench", "You could try mending the {thing} at home, or at the bench of somebody whose trade it is.")
		case item.MendDay == townDay(b.now):
			return no("fail-mend-today", "You've done what you can with the {thing} today. Come back to it tomorrow.")
		}
		target := mendAt + mendHarder*(item.Condition-conditionWorn)
		if home {
			target += mendHarder
		}
		switch {
		case b.check("mend/"+itemID+"/"+id, uint64(b.now), target, modifier(actor.Coordination), b.skillOf(id, b.craftOf(item))/2):
			line, fallback = "mend-done", "It takes some patience, but the {thing} is sound again."
		case item.Condition == conditionBroken || b.check("mend/slip/"+itemID+"/"+id, uint64(b.now), mendAt, modifier(actor.Coordination)):
			line, fallback, payload.Value = "mend-better", "You try it three ways, and the {thing} is no better. It's no worse, either.", uint64(item.Condition)
		default:
			line, fallback, payload.Value = "mend-worse", "Something gives that shouldn't. The {thing} is worse than it was.", uint64(item.Condition)+1
		}
	}
	actor.BusyWith, actor.BusyUntil = ActionMend, b.now+b.minutesOf(id, mendTakes)-1
	message := b.fillPhrase(line, fallback, vars)
	if payload.Value == conditionWhole {
		if owner := b.ownerOf(itemID, item); owner != "" && b.Entities[owner].Breakages[itemID].By == id {
			message += " " + b.fillPhrase("mend-put-right", "{Name} will be glad of that.", map[string]string{"Name": capitalize(b.theName(owner))})
		}
	}
	return spatialEffect{kind: thingMended, payload: payload, entityID: id, entity: actor, message: message}, nil
}

// mended is what a mending leaves (notebook.go).
func (b *Town) mended(event Event, e *SpatialEntity) {
	id := event.Payload.Target
	item := b.Entities[id]
	if bz := b.businessOn(event.Payload.Shop); bz != nil && event.Payload.Delta > 0 && e.Money >= event.Payload.Delta {
		e.Money -= event.Payload.Delta
		b.takeSale(bz, event.Payload.Delta)
		b.keepPokerPurse(event.ActorID, -event.Payload.Delta)
	}
	owner := b.ownerOf(id, item)
	item.Condition, item.MendDay = int(event.Payload.Value), townDay(event.Tick)
	if craft := b.craftOf(item); craft != "" { // Whoever did the work is better at it for it.
		if bz := b.businessOn(event.Payload.Shop); bz != nil {
			b.practiseSkill(bz.Worker, craft, event.Tick, maxStat, false)
		} else {
			b.Entities[event.ActorID] = *e
			b.practiseSkill(event.ActorID, craft, event.Tick, maxStat, false)
			*e = b.Entities[event.ActorID]
		}
	}
	if item.Condition == conditionBroken && b.lostWhenBroken(id, item) {
		item.Gone, item.Placement, item.Condition = true, Placement{}, conditionWhole
	}
	b.Entities[id] = item
	if kept, ok := b.Entities[owner].Breakages[id]; ok && item.Condition == conditionWhole && !item.Gone {
		b.keepBreakage(owner, id, nil)
		if kept.By == event.ActorID && owner != event.ActorID {
			b.Entities[event.ActorID] = *e
			b.warmTo(owner, event.ActorID) // Put right.
			*e = b.Entities[event.ActorID]
		} else if owner == event.ActorID {
			e.Breakages = b.Entities[owner].Breakages
		}
	}
}

// mendTurn is somebody at work seeing to their own tool before it breaks,
// in place of a task (work.go).
func (b *Town) mendTurn(id string, actor SpatialEntity) (spatialEffect, bool) {
	bz := b.businessAt(actor.Placement.Cell)
	tool := b.workTool(bz)
	if id == b.playerID() || tool == "" || !b.employedAt(bz, id) || b.Entities[tool].Condition < conditionDamaged || b.Entities[tool].MendDay == townDay(b.now) {
		return spatialEffect{}, false
	}
	effect, no := b.planMend(id, actor, tool, "")
	return effect, no == nil
}

func (b *Town) validCondition(id string, e SpatialEntity) error {
	if e.Condition < conditionWhole || e.Condition > conditionBroken || e.UsedDay < 0 || e.MendDay < 0 ||
		e.Kind != Item && (e.Condition != 0 || e.UsedDay != 0 || e.MendDay != 0) {
		return fmt.Errorf("invalid condition for %q", id)
	}
	return nil
}
