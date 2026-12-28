// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"
)

// Taking a building down by hand, the rubble, and putting it back (docs/plans/
// mods.md, "Taking one down, settled"; the owner, 24 and 28 December 2026). It
// takes half as many goes as putting one up, an hour each.
//
//   - Anybody can do it, to anybody's home. Those who live there or see it mind as
//     they do a blow at a building, and more; the law is fetched (building_parts.go).
//   - A go nobody follows up is put right by the neighbours, one each morning.
//   - On the last go everyone inside gets out, with their things. They sleep at the
//     shelter, and stay angry with whoever did it.
//   - What was saved comes away in the hands. The rest is in the rubble, for anybody.
//   - A shop can come down too, with any flat over it (the owner, 28 December 2026).
//     It's shut till it's back, and some of those who work there come and help.
//   - The council moves the household into an empty home if there's one. Its crew
//     clears the rubble in a day or two, and puts the place back up; anybody can
//     lend a hand at that.
const (
	ActionTakeDown ActionKind = "take_down"

	ruinWorked = "ruin_worked"

	ruinSalvage     = "salvage"
	longestRuinName = 80
	ruinAgain       = "again" // Lending a hand to put it back.
	ruinHouse       = "house" // Pulling down the house here,
	ruinShop        = "shop"  // or whatever else is, where two share a step.

	downAtBeat = 9 // To beat, for a go at taking one down to get anywhere.
	savesAt    = 14
	fallsAt    = 3 // Under this, something comes down on you.
	downHalf   = 2 // It takes half as many goes as putting it up.
	angerSteps = 3 // How much further it goes with whoever lived there.
)

var (
	downTakes  = seededNumber{"a go at taking a building down takes", 50, 70}
	rubbleLies = seededNumber{"days before rubble is cleared", 1, 2}
	crewGoes   = seededNumber{"what the council's crew puts back in a day", 2, 3}
)

func init() {
	longActionMinutes[ActionTakeDown], longActionVerb[ActionTakeDown] = int64(downTakes.most), "working"
}

// Ruin is a building being taken down, or down, or on its way back up.
type Ruin struct {
	By   string // Who last went at it.
	Need int    // Goes to take it down, and to put it back.
	Goes int
	Last int64 // The day of the last go.
	Down int64 `json:",omitempty"` // The day it came down.
	Left int   `json:",omitempty"` // What there's still to salvage.
	Up   int   `json:",omitempty"` // How much of it is back.
}

var ruinIDs = []string{"ruin-go", "ruin-slow", "ruin-hurt", "ruin-saved", "ruin-down", "ruin-down-people", "ruin-salvaged", "ruin-nothing", "ruin-helped", "ruin-helped-slip", "ruin-look-going", "ruin-look-rubble", "ruin-look-up", "ruin-seen", "ruin-seen-again", "ruin-seen-salvage",
	"fail-ruin-where", "fail-ruin-needed", "fail-ruin-which", "fail-ruin-ground", "fail-ruin-shop-in", "fail-ruin-part", "fail-ruin-nowhere", "fail-ruin-already", "fail-ruin-salvage", "fail-ruin-again", "fail-ruin-dark", "fail-ruin-in"}

func (r Ruin) down() bool { return r.Down > 0 }

// ruinDoor is the door a building goes by: a flat over a shop comes down with it.
func (b *Town) ruinDoor(door string) string {
	if h, ok := b.homeBehind(door); ok {
		if bz := b.overShop(h); bz != nil {
			return bz.Door
		}
	}
	return door
}

// ruinAt is the building somebody's outside, by the door it goes by: any on the
// street, the town's own among them. The one whose step they're on comes first,
// then their own, then the nearest. Asked for a house, a shop or one by its name
// it's only that, and for rubble it's what's down, if anything is. With more
// than one as likely, on the two sides of a lane, the rest are given too.
func (b *Town) ruinAt(id, what string) (best string, others []string) {
	at := b.Entities[id].Placement.Cell
	if !b.outdoors(at) {
		return "", nil
	}
	own := ""
	if h := b.homeOf(id); h != nil {
		own = b.ruinDoor(h.Door)
	}
	least := 0
	for _, front := range b.frontDoors() {
		cell, err := b.PositionOf(front)
		if err != nil || !inReach(at, cell) {
			continue
		}
		door, step := b.ruinDoor(front), CellPosition{} // A flat over a shop is the shop's building.
		h, house := b.homeBehind(door)
		var shop *Business
		if house {
			step = h.Outside
		}
		for i := range b.Businesses {
			if bz := &b.Businesses[i]; bz.Door == door {
				step, shop = bz.Outside, bz
			}
		}
		switch what {
		case "":
		case ruinHouse:
			if !house {
				continue
			}
		case ruinShop:
			if shop == nil {
				continue
			}
		case ruinSalvage, ruinAgain:
			if !b.ruined(door) {
				continue
			}
		default:
			if !strings.EqualFold(what, b.ruinName(door)) && (shop == nil || !strings.EqualFold(what, b.kindOf(shop).Name)) {
				continue
			}
		}
		far := 4 * chebyshev(at, cell)
		if step != at {
			far += 2
		}
		if door != own {
			far++
		}
		if r := b.Ruins[door]; r.By == id && !r.down() {
			far -= 2 // They've begun on it.
		}
		switch {
		case door == best || slices.Contains(others, door):
		case best == "" || far < least:
			best, least, others = door, far, nil
		case far == least:
			others = append(others, door)
		}
	}
	return best, others
}

// ruinName is what to call the building behind a door: a shop's name, or the
// house's number.
func (b *Town) ruinName(door string) string {
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.Door == door {
			return b.shopName(bz)
		}
	}
	if h, ok := b.homeBehind(door); ok && h.Number > 0 {
		return fmt.Sprint("number ", h.Number)
	}
	return "house"
}

// ruinPlace is what's in the building with this door: a home, or a shop and
// whatever home is over it.
func (b *Town) ruinPlace(door string) (homes []*Home, shop *Business) {
	if door == "" {
		return nil, nil
	}
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.Door == door && b.comesDown(bz) {
			shop = bz
		}
	}
	for i := range b.Homes {
		if h := &b.Homes[i]; h.Door == door || shop != nil && h.Over == shop.FloorID {
			homes = append(homes, h)
		}
	}
	return homes, shop
}

// comesDown reports whether a place can come down at all: a shop, the workplace
// or one the town keeps, but never the hospital or the shelter, so there's
// always somewhere to go, nor the graveyard, which is ground.
func (b *Town) comesDown(bz *Business) bool {
	return !b.isGraveyard(bz) && !(bz.Service != nil && (bz.Kind == "hospital" || bz.Kind == shelterKind))
}

// ruinStaff is everyone who works at a place: the workplace's people are its
// posts and hands (workplace_staff.go).
func (b *Town) ruinStaff(bz *Business) []string {
	if !b.isWorkplace(bz) {
		return staffOf(bz)
	}
	var out []string
	for _, id := range b.sortedActors() {
		if b.isStaffMember(id) || b.handOf(id) != nil {
			out = append(out, id)
		}
	}
	return out
}

// workDown is the place somebody works, when it's down, or nil.
func (b *Town) workDown(id string) *Business {
	if len(b.Ruins) == 0 {
		return nil
	}
	place, _, _, _, ok := b.workShiftOf(id)
	if bz := b.businessOn(place); ok && b.shopDown(bz) {
		return bz
	}
	return nil
}

// standsAlone reports whether a shop is a building, and not ground with a gate.
func standsAlone(bz *Business) bool { return bz.Kind != allotmentsKind && !farmPlace(bz) }

// ruined reports whether the building behind this door is down.
func (b *Town) ruined(door string) bool {
	return len(b.Ruins) > 0 && door != "" && b.Ruins[b.ruinDoor(door)].down()
}

// shopDown reports whether a shop's building is down.
func (b *Town) shopDown(bz *Business) bool {
	return len(b.Ruins) > 0 && bz != nil && b.Ruins[bz.Door].down()
}

// homeRuined reports whether somebody's home is down.
func (b *Town) homeRuined(id string) bool {
	if len(b.Ruins) == 0 {
		return false
	}
	return b.homeDown(b.homeOf(id))
}

// homeDown reports whether a home is down, or whatever a basement is under.
func (b *Town) homeDown(h *Home) bool {
	if h == nil || len(b.Ruins) == 0 {
		return false
	}
	if b.ruined(h.Door) || h.Host == "" {
		return b.ruined(h.Door)
	}
	host := b.homeOf(h.Host)
	return host != nil && host != h && b.ruined(host.Door)
}

// hosts reports whether somebody's basement is under one of these homes.
func (b *Town) hosts(homes ...*Home) bool {
	return b.Home != nil && b.Home.Host != "" &&
		slices.ContainsFunc(homes, func(h *Home) bool { return h.livesIn(b.Home.Host) })
}

func (b *Town) keepRuin(door string, r *Ruin) {
	next := maps.Clone(b.Ruins)
	if next == nil {
		next = map[string]Ruin{}
	}
	if r == nil {
		delete(next, door)
	} else {
		next[door] = *r
	}
	if len(next) == 0 {
		next = nil
	}
	b.Ruins = next
}

// ruinNeed is how many goes a building takes, half what one its size takes to build.
func (b *Town) ruinNeed(homes []*Home, shop *Business) int {
	p := BuildPlan{Rooms: 1}
	if shop != nil {
		p.Rooms += fewestRooms + len(homes)
		return p.goes() / downHalf
	}
	h := homes[0]
	if x := b.buildOf(h.Owner); h.built() && x != nil {
		p = x.Plan
	} else if h.Kind == houseHome {
		p.Rooms = fewestRooms + 1
	}
	return p.goes() / downHalf
}

// ruinWork is what somebody could do at the building they're at the door of,
// besides taking it down, which is never suggested.
func (b *Town) ruinWork(id string) (out []string) {
	if len(b.Ruins) == 0 || !b.outdoors(b.Entities[id].Placement.Cell) || b.isChild(id) || b.siteDark(b.now) {
		return nil
	}
	door, _ := b.ruinAt(id, ruinAgain)
	switch r := b.Ruins[door]; {
	case !r.down():
	case r.Up == 0 && r.Left > 0:
		out = append(out, ruinSalvage)
	case r.Up > 0:
		out = append(out, ruinAgain)
	}
	return out
}

func (b *Town) planTakeDown(id string, actor SpatialEntity, what string) (spatialEffect, *actionFailure) {
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.phrase(line, fallback)}
	}
	if !b.builds() {
		return spatialEffect{}, b.invalidRequest("fail-unknown-action", "Unknown spatial action.")
	}
	door, others := b.ruinAt(id, what)
	homes, shop := b.ruinPlace(door)
	r, today := b.Ruins[door], townDay(b.now)
	switch {
	case len(others) > 0 && what != ruinSalvage && what != ruinAgain:
		var names []string
		for _, d := range append([]string{door}, others...) {
			names = append(names, b.ruinName(d))
		}
		slices.Sort(names)
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase("fail-ruin-which", "There's more than one here: {places}. Say which.", map[string]string{"places": joinAnd(names)})}
	case shop == nil && slices.ContainsFunc(b.Businesses, func(bz Business) bool { return door != "" && bz.Door == door && bz.Service != nil }):
		return no("fail-ruin-needed", "Not this one. Somebody's going to need it tonight.")
	case len(homes) == 0 && shop == nil:
		return no("fail-ruin-where", "You'd need to be outside a house or a shop, at the door.")
	case shop != nil && !standsAlone(shop):
		return no("fail-ruin-ground", "There's hardly a building here to take down.")
	case b.siteDark(b.now):
		return no("fail-ruin-dark", "It's too dark to see what would come down on you.")
	case what == ruinSalvage && (!r.down() || r.Left == 0 || r.Up > 0):
		return no("fail-ruin-salvage", "There's nothing here to save.")
	case what == ruinAgain && r.Up == 0:
		return no("fail-ruin-again", "Nobody's putting anything back up here yet.")
	}
	stat, help := b.strengthNow(actor), 0
	if b.heavyInHand(id) {
		help = heavyHelps
	}
	die := 1 + b.rangeFor(fmt.Sprintf("ruin/%s/%s/%d", id, what, b.now), 0, 19)
	total := die + modifier(stat) + help + b.BodyModifier(id, b.now)
	p, line := EventPayload{Target: door, Destination: actor.Placement.Cell}, ""
	if shop != nil {
		p.HolderID = shop.FloorID
	} else {
		p.HolderID = homes[0].FloorID
	}
	live := slices.ContainsFunc(homes, func(h *Home) bool { return len(h.household()) > 0 })
	give := func() {
		p.Body, line = b.savedThing(door, id), line+" "+b.phrase("ruin-saved", "A good piece comes away whole, and it's sound.")
	}
	switch what {
	case ruinSalvage:
		r.Left--
		line = b.phrase("ruin-nothing", "You turn over a good deal of it, and what you find comes apart in your hands.")
		if total >= downAtBeat {
			line = b.phrase("ruin-salvaged", "Under the dust there's something sound, and you work it free.")
			p.Body = b.savedThing(door, id)
		}
	case ruinAgain:
		line = b.phrase("ruin-helped-slip", "You hold what you're told to hold, and it's no quicker for having you there.")
		if total >= buildAt {
			r.Up++
			line = b.phrase("ruin-helped", "You take one end and somebody takes the other, and up it goes.")
		}
	default:
		if r.down() {
			return no("fail-ruin-already", "It's down already.")
		}
		live = live || b.hosts(homes...)
		if live && b.publicPlace(shelterKind) == nil {
			return no("fail-ruin-nowhere", "People live here, and there's nowhere in town for them to go.")
		}
		if r.Need == 0 {
			r.Need = b.ruinNeed(homes, shop)
		}
		r.By, r.Last = id, today
		line = b.phrase("ruin-slow", "You put your back into it for an hour, and it's still standing there.")
		if die == 20 || die != 1 && total >= downAtBeat {
			r.Goes++
			line = b.phrase("ruin-go", "Another piece of it comes away, and then a lot of dust.")
			if total >= savesAt {
				give()
			}
		} else if (die == 1 || total < fallsAt) && b.difficulty() != Easy && actor.Hurt+1 < downAt {
			actor.Hurt, actor.HurtTick = actor.Hurt+1, b.now
			line = b.phrase("ruin-hurt", "Something comes down that you weren't expecting, and some of it lands on you.")
		}
		if hands := b.downHands(id, homes, shop); len(hands) > 0 { // building_down_help.go
			p.Hands = strings.Join(hands, " ")
			r.Goes = min(r.Goes+len(hands), r.Need)
			line += " " + b.downHandsSaid(hands)
		}
		if r.Goes >= r.Need {
			r.Down, r.Left = today, r.Need
			line += " " + b.phrase("ruin-down", "Then the rest of it goes, all together, and there's sky where there was a roof.")
			if live || len(b.peopleOn(p.HolderID)) > 0 {
				line += " " + b.phrase("ruin-down-people", "Everyone's out. They stand in the road with what they could carry, looking at you.")
			}
		}
	}
	p.Ruin = &r
	actor.Seated, actor.HiddenBehind = false, ""
	actor.BusyWith, actor.BusyUntil = ActionTakeDown, b.now+b.minutesOf(id, downTakes)-1
	return spatialEffect{kind: ruinWorked, payload: p, entityID: id, entity: actor, message: line}, nil
}

// savedThing is what comes out of a building whole: what it's made of.
func (b *Town) savedThing(door, id string) string {
	return []string{"log", "block of stone"}[b.rangeFor(fmt.Sprintf("ruin/saved/%s/%s/%d", door, id, b.now), 0, 1)]
}

// workedOnRuin is what comes of a go (notebook.go).
func (b *Town) workedOnRuin(event Event, e *SpatialEntity) {
	id, door, r := event.ActorID, event.Payload.Target, event.Payload.Ruin
	if r == nil {
		return
	}
	was := b.Ruins[door]
	b.Entities[id] = *e
	defer func() { *e = b.Entities[id] }()
	if event.Payload.Body != "" {
		b.RawMade++
		item := SpatialEntity{Kind: Item, Name: event.Payload.Body, Portable: true, Gathered: true, Placement: Placement{HolderID: id}}
		key := fmt.Sprintf("%s/raw-%d", url.PathEscape(b.WorldID), b.RawMade)
		if b.canCarryThing(id, key, item, false) != nil {
			item.Placement = Placement{Cell: e.Placement.Cell} // At their feet: it's more than they can carry.
		}
		b.Entities[key] = item
	}
	keep := *r
	b.keepRuin(door, &keep)
	homes, shop := b.ruinPlace(door)
	ok := len(homes) > 0 || shop != nil
	if !ok || was.down() {
		if ok && keep.Up >= keep.Need {
			b.standAgain(door)
		}
		return
	}
	owner := b.mindsRuin(homes, shop, id)
	if owner != "" {
		b.buildingHarm(event, owner, nil)
	}
	b.lentHands(event, e, owner) // building_down_help.go
	if keep.down() {
		b.comeDown(homes, shop, id)
	}
}

// mindsRuin is who it's done to: one of the household, or anybody else who works
// there. Working somewhere doesn't make it yours to pull down.
func (b *Town) mindsRuin(homes []*Home, shop *Business, by string) string {
	var whose []string
	if shop != nil {
		whose = b.ruinStaff(shop)
	}
	for _, h := range homes {
		if !slices.Contains(h.household(), by) {
			whose = append(whose, h.household()...)
		}
	}
	for _, id := range whose {
		if e := b.Entities[id]; id != by && e.Kind == Actor && !e.Dead && !b.isChild(id) {
			return id
		}
	}
	return ""
}

// comeDown gets everyone out, and leaves those who lived or worked there angry.
func (b *Town) comeDown(homes []*Home, shop *Business, by string) {
	var angry []string
	out := func(outside CellPosition, inside func(floor string) bool) {
		for _, who := range b.sortedActors() {
			if w := b.Entities[who]; w.Placement.HolderID == "" && inside(w.Placement.Cell.FloorID) {
				w.HeldUntil = 0 // Nothing's left of the cell.
				w.Placement, w.Asleep, w.WakeAt, w.Seated, w.HiddenBehind, w.BusyWith, w.BusyUntil, w.GoingOut = Placement{Cell: outside}, false, 0, false, "", "", 0, false
				b.Entities[who] = w
			}
		}
	}
	for _, h := range homes {
		out(h.Outside, h.onFloor)
		if !slices.Contains(h.household(), by) {
			angry = append(angry, h.household()...)
		}
	}
	if h := b.Home; h != nil && h.Host != "" && b.homeDown(h) { // The basement goes too.
		out(h.Outside, h.onFloor)
		if !slices.Contains(h.household(), by) {
			angry = append(angry, h.household()...)
		}
	}
	if shop != nil {
		out(shop.Outside, func(floor string) bool {
			return floor == shop.FloorID || shop.Upstairs != nil && floor == roomsFloor(shop)
		})
		shop.Rooms = nil // Nobody has a room there tonight.
		angry = append(angry, b.ruinStaff(shop)...)
	}
	slices.Sort(angry)
	for _, who := range slices.Compact(angry) {
		if who == by || who == b.playerID() || b.Entities[who].Kind != Actor || b.Entities[who].Dead {
			continue // What the player feels is theirs.
		}
		b.trustLess(who, by, angerSteps)
		for range angerSteps {
			b.coolTo(who, by)
		}
		b.react(reaction{who: who, about: by, feeling: feelIrritated, steps: angerSteps})
	}
}

// ruinTurn is somebody whose workplace is down, on a morning they've made up
// their mind to help put it back: there, a go at a time.
func (b *Town) ruinTurn(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if minute := b.ClockMinute(tick); len(b.Ruins) == 0 || minute < dayOpens*60 || minute >= dayCloses*60 {
		return spatialEffect{}, false
	}
	bz := b.workDown(id)
	if bz == nil || b.Ruins[bz.Door].Up == 0 || b.isChild(id) || !b.check("ruin/comes/"+id, uint64(townDay(tick)), comesAt, modifier(e.Careful), modifier(e.Warm)) {
		return spatialEffect{}, false
	}
	if b.residentBusy(id, tick) {
		return spatialEffect{}, true
	}
	at := e.Placement.Cell
	if !b.outdoors(at) {
		return act(Proposal{Action: ActionGoOut}), true
	}
	if door, _ := b.ruinAt(id, ruinAgain); door == bz.Door {
		return act(Proposal{Action: ActionTakeDown, Args: ActionArgs{Body: ruinAgain}}), true
	}
	next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c == bz.Outside })
	if !ok {
		return spatialEffect{}, false
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	return effect, failure == nil
}

// ruinRounds is the morning at each: neighbours put a half-done one right, the
// council finds the household somewhere, and its crew clears up and builds.
func (b *Town) ruinRounds(today int64) {
	for _, door := range slices.Sorted(maps.Keys(b.Ruins)) {
		r := b.Ruins[door]
		homes, shop := b.ruinPlace(door)
		switch {
		case len(homes) == 0 && shop == nil:
			b.keepRuin(door, nil)
			continue
		case !r.down():
			if r.Last < today-1 {
				if r.Goes--; r.Goes <= 0 {
					b.keepRuin(door, nil)
					continue
				}
			}
		case r.Up > 0 || today >= r.Down+b.minutesOf(door, rubbleLies):
			r.Left = 0
			r.Up += b.rangeFor(fmt.Sprintf("number/%s/%s/%d", crewGoes.name, door, today), crewGoes.least, crewGoes.most)
			if r.Up >= r.Need {
				b.standAgain(door)
				continue
			}
		}
		b.keepRuin(door, &r)
		for _, h := range homes {
			if r.down() && len(h.household()) > 0 && !b.hosts(h) { // A basement goes with its house, so they wait for it.
				b.rehouse(h, today)
			}
		}
	}
}

// rehouse moves a household whose home is down into one the council has empty.
func (b *Town) rehouse(from *Home, today int64) {
	for i := range b.Homes {
		to := &b.Homes[i]
		if to.Left == 0 || !to.Vacant || to.Door == "" || b.ruined(to.Door) || len(from.household()) > 2 && to.Kind != houseHome && len(to.Above) == 0 {
			continue
		}
		b.giveHome(i, from.household(), today)
		return
	}
}

// standAgain is the place back as it was, for whoever lives there.
func (b *Town) standAgain(door string) {
	homes, _ := b.ruinPlace(door)
	b.keepRuin(door, nil)
	doors := []string{door}
	for _, h := range homes {
		doors = append(doors, h.Door)
	}
	for _, d := range doors {
		for _, p := range buildingParts {
			b.keepPart(d, p.id, BrokenPart{})
		}
	}
}

// ruinLook is what's to be seen of it from the street.
func (b *Town) ruinLook(door string) string {
	switch r, ok := b.Ruins[b.ruinDoor(door)]; {
	case !ok:
		return ""
	case !r.down():
		return b.phrase("ruin-look-going", "Part of it's been pulled down, and you can see the wallpaper.")
	case r.Up == 0:
		return b.phrase("ruin-look-rubble", "It's a heap of rubble with a doorstep in front.")
	}
	return b.phrase("ruin-look-up", "The council's crew is putting it back up, and it's past your knees already.")
}

// ruinSeen is somebody at it where the player can see.
func (b *Town) ruinSeen(viewer string, e Event) string {
	if e.Kind != ruinWorked || e.ActorID == viewer || e.Payload.Ruin == nil || !slices.Contains(b.onlookers(e.ActorID), viewer) {
		return ""
	}
	address, _ := b.buildingAddress(e.Payload.Target)
	vars := map[string]string{"Name": capitalize(b.theName(e.ActorID)), "place": address}
	switch r := e.Payload.Ruin; {
	case r.Up > 0:
		return b.fillPhrase("ruin-seen-again", "{Name} lends a hand putting {place} back up.", vars)
	case r.down() && r.Left < r.Need:
		return b.fillPhrase("ruin-seen-salvage", "{Name} is picking over what's left of {place}.", vars)
	}
	return b.fillPhrase("ruin-seen", "{Name} is pulling {place} apart.", vars)
}

func (b *Town) validRuins() bool {
	for door, r := range b.Ruins {
		if homes, shop := b.ruinPlace(door); len(homes) == 0 && shop == nil || door != b.ruinDoor(door) || !b.builds() || r.Need <= 0 || r.Goes < 0 || r.Goes > r.Need || r.Down < 0 || r.down() != (r.Goes == r.Need) || r.Left < 0 || r.Left > r.Need || r.Up < 0 || r.Up >= r.Need || !r.down() && r.Left+r.Up > 0 {
			return false
		}
	}
	return true
}
