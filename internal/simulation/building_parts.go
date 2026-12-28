// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Breaking and mending buildings, with the building pack (owner, 22 and 24
// December 2026; docs/plans/mods.md, "A building and construction pack"). Every
// home and business on a street has a door, a window and a wall that can be
// broken, by the same steps as anything else (condition.go): whole, worn,
// damaged, broken. Nobody asks first. Each blow is a check of strength, helped by
// something heavy in the hand, against what the part's made of; glass goes at
// one.
//
//   - A broken door locks nobody out of a shop. A broken door or window lets
//     the draught in on whoever sleeps there.
//   - Whoever sees it done, or is in there, thinks the worse of whoever did it.
//     The careful fetch the law. Those who live or work there keep it in mind until it's
//     put right (broke_sorry.go).
//   - Anyone can mend it, theirs or not, with the stuff it's made of: timber for a
//     door, a sheet of glass for a window, a block of stone for a wall. Some are
//     glad of that, and some would rather have been asked.
//   - Otherwise the builder's yard gets to it, and the crew comes out (yard.go).
//
// The player and the townsfolk go by the same rules.
const (
	ThemeBuilding = "building"

	ActionBreakPart ActionKind = "break_part"
	ActionMendPart  ActionKind = "mend_part"

	partHit    = "part_hit"
	partMended = "part_mended"

	glassHolds = 5  // To beat, to put a window through.
	woodHolds  = 12 // To beat, to get a blow home on a wooden door,
	metalHolds = 16 // on a metal one,
	stoneHolds = 18 // or on a wall.
	heavyHelps = 3  // What something heavy in the hand adds.
	unaskedAt  = 9  // To beat, to be glad somebody mended yours without asking.
)

// buildingPart is one of a building's parts: what mends it, and whose craft.
type buildingPart struct {
	id, stuff, craft, trade string // trade is the yard's hand who sees to it.
	high                    bool   // Out of reach of a blow: only the weather gets at it (building_roof.go).
}

var buildingParts = []buildingPart{
	{"door", "length of timber", "carpenter", "builder", false},
	{"window", "sheet of glass", "glazier", "glazier", false},
	{"wall", "block of stone", "mason", "builder", false},
	{"roof", "length of timber", "carpenter", "builder", true},
	{"chimney", "block of stone", "mason", "builder", true},
}

// BrokenPart is a part of a building that's less than whole.
type BrokenPart struct {
	Condition int
	By        string `json:",omitempty"` // Who last hit it.
	Tick      int64  `json:",omitempty"`
	MendDay   int64  `json:",omitempty"` // The day somebody last tried to mend it.
}

var buildingIDs = []string{"part-hit-held", "part-hit-worn", "part-hit-damaged", "part-hit-broken-door", "part-hit-broken-window", "part-hit-broken-wall",
	"part-look-worn", "part-look-damaged", "part-look-broken", "part-mended", "part-mend-slip", "part-mend-glad", "part-mend-unasked", "part-seen", "part-fault-door", "part-fault-window", "part-fault-wall",
	"fail-part-where", "fail-part-what", "fail-part-broken", "fail-part-whole", "fail-part-stuff", "fail-part-today", "part-args"}

var mendPartTakes = seededNumber{"mending a building takes", 40, 60}

func init() {
	longActionMinutes[ActionMendPart], longActionVerb[ActionMendPart] = int64(mendPartTakes.most), "mending"
}

func (b *Town) builds() bool { return b.allows(ThemeBuilding) }

func partNamed(name string) *buildingPart {
	for i := range buildingParts {
		if buildingParts[i].id == name {
			return &buildingParts[i]
		}
	}
	return nil
}

func partKey(door, part string) string { return door + "#" + part }

// isPartKey reports whether a key names a part of a building that's in town.
func (b *Town) isPartKey(key string) bool {
	door, part, ok := strings.Cut(key, "#")
	return ok && partNamed(part) != nil && b.Entities[door].Kind == Door
}

func (b *Town) partOf(door, part string) BrokenPart { return b.Parts[partKey(door, part)] }

// partDown reports whether a building's part is broken.
func (b *Town) partDown(door, part string) bool {
	return b.partOf(door, part).Condition == conditionBroken
}

func (b *Town) keepPart(door, part string, p BrokenPart) {
	next := maps.Clone(b.Parts)
	if next == nil {
		next = map[string]BrokenPart{}
	}
	if p.Condition == conditionWhole && p.MendDay == 0 {
		delete(next, partKey(door, part))
	} else {
		next[partKey(door, part)] = p
	}
	if len(next) == 0 {
		next = nil
	}
	b.Parts = next
}

// buildingAt is the front door of the building somebody's at: one in reach
// out of doors, or that of the place they're in.
func (b *Town) buildingAt(id string) string {
	at := b.Entities[id].Placement.Cell
	if !b.outdoors(at) {
		if h := b.homeAt(at); h != nil {
			return h.Door
		}
		if bz := b.businessAt(at); bz != nil && !b.notShop(bz) {
			return bz.Door
		}
		return ""
	}
	best, near, own := "", 0, ""
	if h := b.homeOf(id); h != nil {
		own = h.Door // As near as a neighbour's, it's their own they mean.
	}
	for _, door := range b.frontDoors() {
		cell, err := b.PositionOf(door)
		if err != nil || !inReach(at, cell) {
			continue
		}
		if floor, _, _, _ := b.placeBehind(door); floor == "" {
			continue
		}
		if d := chebyshev(at, cell); best == "" || d < near || d == near && (door == own || best != own && door < best) {
			best, near = door, d
		}
	}
	return best
}

// partHolds is what a blow has to beat.
func (b *Town) partHolds(door, part string) int {
	switch part {
	case "window":
		return glassHolds
	case "wall":
		return stoneHolds
	}
	if m := b.madeOf(door, b.Entities[door]); m != nil && m.Family == "metal" {
		return metalHolds
	}
	return woodHolds
}

// heavyInHand reports whether somebody's carrying something to hit it with.
func (b *Town) heavyInHand(id string) bool {
	for _, e := range b.Entities {
		if e.Kind == Item && !e.Gone && e.Placement.HolderID == id && e.Condition < conditionBroken && slices.Contains([]string{"axe", "pick", "hammer", "crowbar", "spade"}, thingHead(e.Name)) {
			return true
		}
	}
	return false
}

func (b *Town) partVars(door, part string) map[string]string {
	return map[string]string{"part": part, "stuff": partNamed(part).stuff}
}

// partFail refuses, when there's no building here or no such part.
func (b *Town) partFail(id, part string) (string, *actionFailure) {
	if !b.builds() {
		return "", b.invalidRequest("fail-unknown-action", "Unknown spatial action.")
	}
	if partNamed(part) == nil {
		return "", &actionFailure{"invalid_action", b.phrase("fail-part-what", "It's a door, a window or a wall you can break. Those can be mended, and so can a roof or a chimney.")}
	}
	door := b.buildingAt(id)
	if door == "" {
		return "", &actionFailure{"action_unavailable", b.phrase("fail-part-where", "Go up to a building first, or into it.")}
	}
	if b.ruined(door) {
		return "", &actionFailure{"action_unavailable", b.phrase("fail-ruin-part", "There isn't enough of it standing for that.")} // building_ruin.go
	}
	return door, nil
}

// planBreakPart is one blow at a building.
func (b *Town) planBreakPart(id string, actor SpatialEntity, part string) (spatialEffect, *actionFailure) {
	door, failure := b.partFail(id, part)
	if failure != nil {
		return spatialEffect{}, failure
	}
	was, vars := b.partOf(door, part), b.partVars(door, part)
	if partNamed(part).high {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase("fail-part-high", "The {part}'s well out of your reach.", vars)}
	}
	if was.Condition == conditionBroken {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase("fail-part-broken", "The {part}'s broken already.", vars)}
	}
	now, help := was.Condition, 0
	if b.heavyInHand(id) {
		help = heavyHelps
	}
	line, fallback := "part-hit-held", "You give the {part} everything you've got, and it holds."
	if b.check("part/"+id+"/"+door+"/"+part, uint64(b.now), b.partHolds(door, part), modifier(actor.Strength), help, b.BodyModifier(id, b.now)) {
		now++
		if part == "window" {
			now = conditionBroken
		}
		switch now {
		case conditionWorn:
			line, fallback = "part-hit-worn", "That left a mark on the {part}."
		case conditionDamaged:
			line, fallback = "part-hit-damaged", "Something in the {part} cracks. One more like that would do it."
		default:
			line, fallback = "part-hit-broken-"+part, "The {part} goes, all at once, and the whole street must have heard it."
		}
	}
	actor.Seated, actor.HiddenBehind = false, ""
	floor, _, _, _ := b.placeBehind(door)
	return spatialEffect{kind: partHit, payload: EventPayload{Target: door, Body: part, Value: uint64(now), HolderID: floor, Destination: actor.Placement.Cell}, entityID: id, entity: actor,
		message: b.fillPhrase(line, fallback, vars)}, nil
}

// planMendPart is mending part of a building, anybody's.
func (b *Town) planMendPart(id string, actor SpatialEntity, part string) (spatialEffect, *actionFailure) {
	door, failure := b.partFail(id, part)
	if failure != nil {
		return spatialEffect{}, failure
	}
	p, was, vars := partNamed(part), b.partOf(door, part), b.partVars(door, part)
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, vars)}
	}
	stuff := b.mendStuff(id, door, p.stuff) // building_neglect.go
	switch {
	case was.Condition == conditionWhole:
		return no("fail-part-whole", "There's nothing wrong with the {part}.")
	case was.MendDay == townDay(b.now):
		return no("fail-part-today", "The {part}'s been tried once today. Come back to it tomorrow.")
	case stuff == "":
		return no("fail-part-stuff", "You'd need a {stuff} to mend the {part} with.")
	}
	payload := EventPayload{Target: door, Body: part, Value: uint64(was.Condition)}
	line, fallback := "part-mend-slip", "You take it apart, and put it back, and it's no better. The {stuff} will do for another go."
	if b.check("part/mend/"+id+"/"+door+"/"+part, uint64(b.now), mendAt+mendHarder*(was.Condition-conditionWorn), modifier(actor.Coordination), b.skillOf(id, craftSkill(p.craft))/2, b.BodyModifier(id, b.now), b.upThere(p)) {
		payload.Value, payload.ItemID = conditionWhole, stuff
		line, fallback = "part-mended", "It takes the best part of an hour, and the whole of the {stuff}. The {part}'s sound again."
	}
	message := b.fillPhrase(line, fallback, vars)
	if payload.Value == conditionWhole {
		if owner := b.mindsBuilding(door, id); owner != "" && was.By != id && slices.Contains(b.onlookers(id), owner) {
			vars["Name"] = capitalize(b.theName(owner))
			if b.gladOfMending(owner, id) {
				message += " " + b.fillPhrase("part-mend-glad", "{Name} stops to look, and thanks you for it.", vars)
			} else {
				message += " " + b.fillPhrase("part-mend-unasked", "{Name} looks at the {part}, and then at you. “I'd have got to that.”", vars)
			}
		}
	}
	actor.BusyWith, actor.BusyUntil = ActionMendPart, b.now+b.minutesOf(id, mendPartTakes)-1
	return spatialEffect{kind: partMended, payload: payload, entityID: id, entity: actor, message: message}, nil
}

// mindsBuilding is who a building's breaking matters to most: the first who
// lives or works there, unless it's this person's own.
func (b *Town) mindsBuilding(door, by string) string {
	_, _, belong, _ := b.placeBehind(door)
	if slices.Contains(belong, by) {
		return ""
	}
	for _, id := range belong {
		if e := b.Entities[id]; !e.Dead && !b.isChild(id) {
			return id
		}
	}
	return ""
}

func (b *Town) gladOfMending(owner, by string) bool {
	return b.check("part/glad/"+owner+"/"+by, 0, unaskedAt, modifier(b.Entities[owner].Warm))
}

// buildingChanged is a blow or a mending, on the town (notebook.go).
func (b *Town) buildingChanged(event Event, e *SpatialEntity) {
	id, door, part := event.ActorID, event.Payload.Target, event.Payload.Body
	was, now := b.partOf(door, part), int(event.Payload.Value)
	owner := b.mindsBuilding(door, id)
	key := partKey(door, part)
	b.Entities[id] = *e
	defer func() { *e = b.Entities[id] }()
	if event.Kind == partMended {
		b.practiseSkill(id, craftSkill(partNamed(part).craft), event.Tick, maxStat, false)
		b.keepPart(door, part, BrokenPart{Condition: now, By: was.By, Tick: was.Tick, MendDay: townDay(event.Tick)})
		if now != conditionWhole {
			return
		}
		b.makeGone(event.Payload.ItemID) // It's in the building now.
		b.partPutRight(door, part)
		switch {
		case owner == "":
		case was.By == id || b.gladOfMending(owner, id):
			b.warmTo(owner, id)
		default:
			b.react(reaction{who: owner, about: id, feeling: feelIrritated, steps: 1})
		}
		return
	}
	hit := was
	hit.Condition, hit.By, hit.Tick = now, id, event.Tick
	if now != was.Condition {
		b.keepPart(door, part, hit)
	}
	if owner == "" {
		return // Their own.
	}
	b.buildingHarm(event, owner, func(who string) {
		if who == owner && now == conditionBroken {
			b.react(reaction{who: who, about: id, feeling: feelIrritated, steps: 2})
			b.keepBreakage(who, key, &Breakage{By: id, Name: part, Cost: b.coins(conditionBroken)})
		}
	})
}

// buildingHarm is what those who see somebody at a building make of it, or hear
// it from inside: they think less of them, and one may fetch the law.
func (b *Town) buildingHarm(event Event, owner string, minds func(who string)) {
	id := event.ActorID
	sees, told := b.onlookers(id), false
	for _, who := range b.sortedActors() {
		w := b.Entities[who]
		if who == id || !w.aware() || w.Dead || !slices.Contains(sees, who) && w.Placement.Cell.FloorID != event.Payload.HolderID {
			continue // Whoever's in there hears it, and comes to see.
		}
		if who == b.playerID() || b.isFamily(who, id) {
			continue
		}
		b.trustLess(who, id, 2)
		b.coolTo(who, id)
		if minds != nil {
			minds(who)
		}
		if !told && (b.isOfficer(who) || b.check("tells-law/"+who+"/"+id, uint64(event.Tick), 10, modifier(w.Careful), modifier(w.Outgoing))) {
			told = true // One blow is one offence, however many saw it.
			b.Fights = append(slices.Clip(b.Fights), Fight{Attacker: id, Victim: owner, At: event.Payload.Destination, Tick: event.Tick, Harm: 1})
			b.fetchLaw(event.Payload.Destination, who, event.Tick)
		}
	}
}

// partPutRight lets go of it with whoever minded.
func (b *Town) partPutRight(door, part string) {
	key := partKey(door, part)
	for _, who := range b.sortedActors() {
		if _, ok := b.Entities[who].Breakages[key]; ok {
			b.keepBreakage(who, key, nil)
		}
	}
}

// buildingLook is what's to be seen of a building's parts from its door.
func (b *Town) buildingLook(door string) string {
	out := strings.TrimSpace(b.emptyLook(door) + " " + b.extrasLook(door))
	for _, p := range buildingParts {
		line, fallback := "", ""
		switch b.partOf(door, p.id).Condition {
		case conditionWorn:
			line, fallback = "part-look-worn", "The {part}'s taken a knock."
		case conditionDamaged:
			line, fallback = "part-look-damaged", "The {part}'s cracked, and wouldn't stand another blow."
		case conditionBroken:
			line, fallback = "part-look-broken", "The {part}'s broken."
		}
		if line != "" {
			if out != "" {
				out += " "
			}
			out += b.fillPhrase(line, fallback, map[string]string{"part": p.id})
		}
	}
	return out
}

// draughty reports whether somebody's sleeping behind a broken door or window.
func (b *Town) draughty(id string) bool {
	h := b.homeAt(b.Entities[id].Placement.Cell)
	return h != nil && (b.partDown(h.Door, "door") || b.partDown(h.Door, "window") || b.leaking(h, b.now))
}

// canMendParts are the parts somebody could see to where they are.
func (b *Town) canMendParts(id string) (out []string) {
	if !b.builds() || len(b.Parts) == 0 {
		return nil
	}
	door := b.buildingAt(id)
	if door == "" {
		return nil
	}
	for _, p := range buildingParts {
		if was := b.partOf(door, p.id); was.Condition != conditionWhole && was.MendDay != townDay(b.now) {
			if b.mendStuff(id, door, p.stuff) != "" {
				out = append(out, p.id)
			}
		}
	}
	return out
}

// brokenForYard is the longest-standing broken part, for the yard to see to.
func (b *Town) brokenForYard() (door string, part *buildingPart) {
	oldest := int64(0)
	for _, d := range b.frontDoors() {
		if b.unlookedAfter(d) {
			continue // Nobody's asked (building_neglect.go).
		}
		for i := range buildingParts {
			if p := b.partOf(d, buildingParts[i].id); p.Condition == conditionBroken && (part == nil || p.Tick < oldest) {
				door, part, oldest = d, &buildingParts[i], p.Tick
			}
		}
	}
	return door, part
}

// buildingAddress is where a building is, for a work order: its number and street,
// or a shop's name.
func (b *Town) buildingAddress(door string) (address string, outside CellPosition) {
	if h, ok := b.homeBehind(door); ok {
		return strconv.Itoa(h.Number) + " " + b.streetNameOn(h.Outside), h.Outside
	}
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.Door == door {
			return "the " + b.shopName(bz), bz.Outside
		}
	}
	return "", CellPosition{}
}

// lashOut is somebody at the end of their tether, and not a careful person,
// putting the window through of someone who's lately crossed them.
func (b *Town) lashOut(id string, e SpatialEntity, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if !b.builds() || e.Irritated < maxFeeling || e.Careful > introvertedLevel || !b.outdoors(e.Placement.Cell) || b.isChild(id) || e.HeldUntil != 0 || b.isOfficer(id) {
		return spatialEffect{}, false
	}
	door := b.buildingAt(id)
	if door == "" || b.partDown(door, "window") {
		return spatialEffect{}, false
	}
	owner := b.mindsBuilding(door, id)
	if owner == "" || !b.freshRow(id, owner) || !b.chance("lash-out/"+id, uint64(townDay(b.now)), 4, 1) {
		return spatialEffect{}, false
	}
	effect := act(Proposal{Action: ActionBreakPart, Args: ActionArgs{Body: "window"}})
	return effect, effect.kind != ""
}

func (b *Town) validParts() bool {
	for _, p := range b.Parts {
		if p.Condition < conditionWhole || p.Condition > conditionBroken || p.Tick < 0 || p.MendDay < 0 {
			return false
		}
	}
	return true
}

// partTold is somebody going at a building where the player can see them.
func (b *Town) partTold(viewer string, e Event) string {
	if e.Kind != partHit || e.ActorID == viewer || !slices.Contains(b.onlookers(e.ActorID), viewer) {
		return ""
	}
	address, _ := b.buildingAddress(e.Payload.Target)
	return b.fillPhrase("part-seen", "{Name} goes at the {part} of {place}.", map[string]string{"Name": capitalize(b.theName(e.ActorID)), "part": e.Payload.Body, "place": address})
}
