// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"
)

// Gathering (docs/plans/gathering.md; the owner's answers of 16 and 27
// December 2026). Out at the wood, the quarry, the mine and the clay pit,
// anybody can gather a little for themselves while the place is open: a log, a
// block of stone, a lump of ore, a sack of coal, a bucket of clay. It takes
// most of an hour, and how it goes is a check of strength, endurance and
// practice. Bare hands get one at best. The right tool makes it likelier and
// can get two, and wears for it (condition.go).
//
// What's gathered is a thing like any other, made of a real material and as
// heavy as it is. A trade that uses it buys it over the counter, gladly and
// for more on a day its own delivery didn't come; or it goes on a market stall.
const (
	ActionGather ActionKind = "gather"
	thingsDug               = "gathered"
	rawSold                 = "raw_sold"

	gatherSkill = "gathering"
	gatherAt    = 10  // To beat with bare hands.
	gatherTool  = 4   // What the right tool adds.
	gatherTwo   = 14  // To beat, with a tool, for a second one.
	rawPays     = 2   // Coins a trade gives for each point of weight.
	rawNeeded   = 150 // In a hundred, what it gives on a day it went without.
)

var (
	gatherTakes = seededNumber{"gathering takes", 40, 70}
	gatherShare = seededNumber{"gathering share", 2, 4} // How many times in a day anybody may.
)

var gatherIDs = []string{"gather-done", "gather-two", "gather-none", "raw-sold", "raw-sold-needed", "gather-here",
	"fail-gather-place", "fail-gather-shut", "fail-gather-share", "fail-gather-hands", "fail-gather-args", "fail-raw-shut", "fail-raw-broke"}

func init() {
	longActionMinutes[ActionGather], longActionVerb[ActionGather] = int64(gatherTakes.most), "gathering"
}

// Gathering is one raw thing the land gives.
type Gathering struct {
	ID     string   `json:"id"`
	Site   string   `json:"site"`   // The kind of place it's gathered at.
	Name   string   `json:"name"`   // What you come away with: one of the kinds of thing.
	Tool   string   `json:"tool"`   // The tool's last word, such as "axe".
	Buyers []string `json:"buyers"` // The trades that use it.
}

var gatherings = []Gathering{
	{"wood", "wood", "log", "axe", []string{"carpenter", "builders-yard", "upholsterer", "stationer"}},
	{"bark", "wood", "bundle of bark", "axe", []string{"cobbler", "bindery"}},
	{"willow", "wood", "bundle of willow", "sickle", []string{"carpenter", "haberdasher"}},
	{"stone", "quarry", "block of stone", "pick", []string{"builders-yard"}},
	{"ore", "mine", "lump of ore", "pick", []string{"smithy", "locksmith"}},
	{"coal", "mine", "sack of coal", "pick", []string{"smithy", "pottery", "chandler"}},
	{"copper", "mine", "lump of copper ore", "pick", []string{"watchmaker", "jeweller", "smithy"}},
	{"sand", "clay-pit", "bucket of sand", "spade", []string{"builders-yard", "optician"}},
	{"flax", "farm", "sheaf of flax", "sickle", []string{"haberdasher", "tailor", "milliner"}},
	{"beeswax", "orchard", "cake of beeswax", "", []string{"chandler", "hardware-shop"}},
	{"clay", "clay-pit", "bucket of clay", "spade", []string{"pottery", "builders-yard"}},
}

// gatherHere is what can be gathered where somebody stands.
func (b *Town) gatherHere(id string) []Gathering {
	bz := b.businessAt(b.Entities[id].Placement.Cell)
	if bz == nil {
		return nil
	}
	var out []Gathering
	for _, g := range gatherings {
		if g.Site == bz.Kind {
			out = append(out, g)
		}
	}
	return out
}

// rawThing is what kind of gathered thing this is, or nil.
func rawThing(e SpatialEntity) *Gathering {
	for i := range gatherings {
		if e.Kind == Item && !e.Gone && e.Gathered && e.Name == gatherings[i].Name {
			return &gatherings[i]
		}
	}
	return nil
}

// toolFor is a tool somebody carries for this, not broken, or "".
func (b *Town) toolFor(id string, g Gathering) string {
	for _, item := range slices.Sorted(maps.Keys(b.Entities)) {
		e := b.Entities[item]
		if words := strings.Fields(e.Name); e.Placement.HolderID == id && e.Kind == Item && !e.Gone && e.Condition < conditionBroken && len(words) > 0 && words[len(words)-1] == g.Tool {
			return item
		}
	}
	return ""
}

// gatherLeft is how many more times somebody may gather today.
func (b *Town) gatherLeft(id string) int {
	e := b.Entities[id]
	if e.GatherDay != townDay(b.now) {
		return b.numberOf(id, gatherShare)
	}
	return max(0, b.numberOf(id, gatherShare)-e.GatherTimes)
}

func (b *Town) canGather(id string) []Gathering {
	if b.isChild(id) || b.gatherLeft(id) == 0 {
		return nil
	}
	if bz := b.businessAt(b.Entities[id].Placement.Cell); bz == nil || !b.shopOpen(bz, b.now) {
		return nil
	}
	return b.gatherHere(id)
}

// planGather is an hour or so's work at it.
func (b *Town) planGather(id string, actor SpatialEntity, what string) (spatialEffect, *actionFailure) {
	here := b.gatherHere(id)
	i := slices.IndexFunc(here, func(g Gathering) bool { return g.ID == what })
	vars := map[string]string{"what": what}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, vars)}
	}
	switch {
	case i < 0:
		return no("fail-gather-place", "There's no {what} to be had here.")
	case !b.shopOpen(b.businessAt(actor.Placement.Cell), b.now) || b.isChild(id):
		return no("fail-gather-shut", "It isn't safe with nobody about. Come back while they're working.")
	case b.gatherLeft(id) == 0:
		return no("fail-gather-share", "You've had your share for today. Leave some for everybody else.")
	}
	g := here[i]
	made := func(n uint64) (string, SpatialEntity) {
		return fmt.Sprintf("%s/raw-%d", url.PathEscape(b.WorldID), b.RawMade+n), SpatialEntity{Kind: Item, Name: g.Name, Portable: true, Gathered: true, Placement: Placement{HolderID: id}}
	}
	first, item := made(1)
	vars["thing"] = g.Name
	if b.canCarryThing(id, first, item, true) != nil {
		return no("fail-gather-hands", "You couldn't carry a {thing} as well as what you have.")
	}
	tool := b.toolFor(id, g)
	mods := []int{modifier(b.strengthNow(actor)), b.skillOf(id, gatherSkill) / 2, b.BodyModifier(id, b.now)}
	if tool != "" {
		mods = append(mods, gatherTool)
	}
	line, fallback, n := "gather-none", "You work at it till your arms ache, and there's nothing worth carrying at the end of it.", uint64(0)
	if b.check("gather/"+id, uint64(b.now), gatherAt, mods...) {
		line, fallback, n = "gather-done", "It comes away at last: a {thing}, and nobody could say you hadn't earned it.", 1
		second, more := made(2)
		if tool != "" && b.load(id)+b.weightOf(first, item)+b.weightOf(second, more) <= b.strengthNow(actor) && b.check("gather/two/"+id, uint64(b.now), gatherTwo, mods...) {
			line, fallback, n = "gather-two", "The work goes well, and you've time for another: two of them, and each a {thing} worth having.", 2
		}
	}
	actor.BusyWith, actor.BusyUntil = ActionGather, b.now+b.minutesOf(id, gatherTakes)-1
	return spatialEffect{kind: thingsDug, payload: EventPayload{Body: g.ID, Value: n, Target: tool}, entityID: id, entity: actor, message: b.fillPhrase(line, fallback, vars)}, nil
}

// gathered is what comes of it (notebook.go).
func (b *Town) gathered(event Event, e *SpatialEntity) {
	i := slices.IndexFunc(gatherings, func(g Gathering) bool { return g.ID == event.Payload.Body })
	if i < 0 {
		return
	}
	if day := townDay(event.Tick); e.GatherDay != day {
		e.GatherDay, e.GatherTimes = day, 0
	}
	e.GatherTimes++
	for range event.Payload.Value {
		b.RawMade++
		b.Entities[fmt.Sprintf("%s/raw-%d", url.PathEscape(b.WorldID), b.RawMade)] = SpatialEntity{Kind: Item, Name: gatherings[i].Name, Portable: true, Gathered: true, Placement: Placement{HolderID: event.ActorID}}
	}
	if event.Payload.Target != "" {
		b.usedThing(event.Payload.Target, event.Tick) // The tool wears.
	}
	b.Entities[event.ActorID] = *e
	b.practiseSkill(event.ActorID, gatherSkill, event.Tick, maxStat, false)
	*e = b.Entities[event.ActorID]
}

// wentWithoutToday reports whether a business's delivery didn't come today.
func (b *Town) wentWithoutToday(bz *Business) bool {
	return slices.ContainsFunc(b.Shortages, func(s Shortage) bool { return s.Floor == bz.FloorID && !s.Short && s.Day == townDay(b.now) })
}

// rawBuyer is the trade this person works at, if it buys this thing.
func (b *Town) rawBuyer(item SpatialEntity, to string) *Business {
	g := rawThing(item)
	bz := b.businessAt(b.Entities[to].Placement.Cell)
	if g == nil || bz == nil || !worksAt(bz, to) || !slices.Contains(g.Buyers, bz.Kind) || !b.hasMoney() {
		return nil
	}
	return bz
}

// rawPrice is what a trade gives for a gathered thing: by its weight, and more
// on a day it went without.
func (b *Town) rawPrice(bz *Business, id string) int64 {
	price := b.coins(rawPays * int64(b.weightOf(id, b.Entities[id])))
	if b.wentWithoutToday(bz) {
		price = price * rawNeeded / 100
	}
	return max(1, b.wornPrice(price, b.Entities[id]))
}

func (b *Town) canSellRaw(id, item, to string) bool {
	bz := b.rawBuyer(b.Entities[item], to)
	return bz != nil && b.Entities[item].Placement.HolderID == id && !b.employedAt(bz, id) && b.shopOpen(bz, b.now) && b.Entities[to].aware() && bz.Money >= b.rawPrice(bz, item)
}

// planSellRaw is selling what you gathered to a trade, over its counter.
func (b *Town) planSellRaw(id string, actor SpatialEntity, itemID, to string) (spatialEffect, *actionFailure) {
	item := b.Entities[itemID]
	bz := b.rawBuyer(item, to)
	price := b.rawPrice(bz, itemID)
	vars := map[string]string{"thing": item.Name, "price": b.amount(price), "Name": capitalize(b.theName(to))}
	switch {
	case !b.shopOpen(bz, b.now) || !b.Entities[to].aware():
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase("fail-raw-shut", "{Name} isn't buying just now.", vars)}
	case bz.Money < price:
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase("fail-raw-broke", "{Name} would take the {thing}, but there isn't the money in the till today.", vars)}
	}
	line, fallback := "raw-sold", "{Name} turns the {thing} over, nods, and counts out {price}."
	if b.wentWithoutToday(bz) {
		line, fallback = "raw-sold-needed", "{Name} nearly takes your hand off. “Nothing came today. You've saved me.” That's {price} for the {thing}."
	}
	return spatialEffect{kind: rawSold, payload: EventPayload{Target: itemID, HolderID: to, Shop: bz.FloorID, Delta: price}, entityID: id, entity: actor, message: b.fillPhrase(line, fallback, vars)}, nil
}

// soldRaw moves the money and uses the thing up in the day's work
// (notebook.go).
func (b *Town) soldRaw(event Event, e *SpatialEntity) {
	bz, price := b.businessOn(event.Payload.Shop), event.Payload.Delta
	if bz == nil || bz.Money < price {
		return
	}
	needed := b.wentWithoutToday(bz)
	bz.Money -= price
	e.Money += price
	b.keepPokerPurse(event.ActorID, price)
	b.makeGone(event.Payload.Target)
	if !needed {
		return
	}
	b.Shortages = slices.DeleteFunc(slices.Clone(b.Shortages), func(s Shortage) bool { return s.Floor == bz.FloorID && !s.Short }) // They have what they needed.
	if len(b.Shortages) == 0 {
		b.Shortages = nil
	}
	b.Entities[event.ActorID] = *e
	b.warmTo(event.Payload.HolderID, event.ActorID)
	*e = b.Entities[event.ActorID]
}

func (b *Town) validGathered(id string, e SpatialEntity) error {
	if e.GatherDay < 0 || e.GatherTimes < 0 || e.Kind != Actor && (e.GatherDay != 0 || e.GatherTimes != 0) || e.Gathered && e.Kind != Item {
		return fmt.Errorf("invalid gathering for %q", id)
	}
	return nil
}
