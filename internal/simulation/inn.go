// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// The inn (docs/plans/workplaces-and-economy.md, "Places a town is still
// missing"; the owner's answers, 27 December 2026). A big town has one, added
// like the allotments so no other place is lost to it. Downstairs there's
// supper, ale and tea at a table, and pub games. Upstairs are rooms, let by
// the night with breakfast, on the same landing and list as a pack's inn
// (night_rooms.go). A room is let for the room alone: there's nothing else
// anyone can pay for.
//
// Who stays there, besides the player:
//   - one or two lodgers, who live there and have a chair by the fire;
//   - somebody at odds with someone they live with, some nights;
//   - somebody who's had enough of people, or likes quiet and has none at
//     home, now and then;
//   - a couple, for a treat, once in a while.
//
// A bed there is a better one than in a van or a basement, and no better than
// anybody else's.

const (
	townInnKind = "town-inn" // A pack's grown-up inn is of kind "inn", and another place.

	ActionInnRoom ActionKind = "take_a_room"

	innRoomLet = "inn_room_let"
)

// Why a townsperson sleeps at the inn.
const (
	innLodger = "lodger"
	innRow    = "row"
	innQuiet  = "quiet"
	innTreat  = "treat"
)

// Seeded: each draws its own (seeded_number.go).
var (
	innLodgers    = seededNumber{"inn lodgers", 1, 2}
	innLodgerPays = seededNumber{"inn lodger pays", 4, 6}    // A lodger's night is a room's price over this.
	innRowNights  = seededNumber{"inn after a row", 8, 25}   // Out of a hundred, a night they're at odds with someone at home.
	innWornNights = seededNumber{"inn when worn out", 6, 18} // Out of a hundred, a night they've had enough of people.
	innQuietOne   = seededNumber{"inn for quiet", 40, 90}    // One night in this many, for somebody introverted in a full house.
	innTreatOne   = seededNumber{"inn for a treat", 30, 70}  // One night in this many, for a couple.
	innBreakfast  = seededNumber{"inn breakfast ends", 10 * 60, 11 * 60}
)

// innRoomsSpec is the landing upstairs, with five rooms off it.
var innRoomsSpec = interiorSpec{MinWidth: 12, MaxWidth: 14, MinHeight: 4, MaxHeight: 5, Rooms: []roomSpec{
	{Tag: 'L'}, {Tag: '1', Fixtures: []byte{'a'}}, {Tag: '2', Fixtures: []byte{'b'}}, {Tag: '3', Fixtures: []byte{'c'}}, {Tag: '4', Fixtures: []byte{'d'}}, {Tag: '5', Fixtures: []byte{'f'}},
}}

var innRoomBeds = []byte{'a', 'b', 'c', 'd', 'f'} // 'e' is the way in.

var innIDs = []string{"inn-look", "inn-look-summer", "inn-full", "inn-lodger", "inn-taken", "inn-taken-with", "inn-with-no", "inn-breakfast",
	"fail-inn-here", "fail-inn-already", "fail-inn-full", "fail-inn-dear", "fail-inn-who", "fail-inn-args"}

// townInn is the town's inn, or nil.
func (b *Town) townInn() *Business {
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.Kind == townInnKind && !bz.Shut && bz.Upstairs != nil && !b.shopDown(bz) {
			return bz
		}
	}
	return nil
}

// innRoomFree is the first room nobody else has tonight. The lodgers' are
// kept for them.
func (b *Town) innRoomFree(bz *Business, id string) (int, bool) {
	kept := 0
	for _, l := range b.lodgers() {
		if _, _, has := b.nightRoom(l); l != id && !has {
			kept++
		}
	}
	free, first := 0, 0
	for n := len(innRoomBeds); n >= 1; n-- {
		if !slices.ContainsFunc(bz.Rooms, func(r NightRoom) bool { return r.Room == n && b.now < r.Until }) {
			free, first = free+1, n
		}
	}
	return first, free > kept
}

func (b *Town) innPrice(bz *Business, id string) int64 {
	price := b.roomPrice(bz)
	if slices.Contains(b.lodgers(), id) {
		price /= int64(b.number(innLodgerPays))
	}
	return max(1, price)
}

// innPair reports whether two people are together, grown up and both here.
func (b *Town) innPair(id, other string) bool {
	e, o := b.Entities[id], b.Entities[other]
	return other != "" && other != id && e.Partner == other && o.Partner == id && !b.isChild(id) && !b.isChild(other) &&
		o.aware() && o.Placement.HolderID == "" && o.Placement.Cell.FloorID == e.Placement.Cell.FloorID
}

// planInnRoom is taking a room for the night, alone or with a partner.
func (b *Town) planInnRoom(id string, with string) (spatialEffect, *actionFailure) {
	e, bz := b.Entities[id], b.townInn()
	if bz == nil || e.Placement.Cell.FloorID != bz.FloorID || b.isChild(id) {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-inn-here", "There are no rooms to take here.")
	}
	if _, _, has := b.nightRoom(id); has {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-inn-already", "You've a room for tonight already.")
	}
	if b.barred(id, bz, b.now) {
		return spatialEffect{}, b.turnedAway(id)
	}
	room, ok := b.innRoomFree(bz, id)
	if !ok {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-inn-full", "Every room is taken tonight.")
	}
	price := b.innPrice(bz, id)
	vars := map[string]string{"price": b.amount(price), "money": b.amount(e.Money)}
	if e.Money < price {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase("fail-inn-dear", "A room is {price}, and you have only {money}.", vars)}
	}
	line, fallback := "inn-taken", "You take a room upstairs for {price}. It's yours until the morning, and breakfast is part of it."
	if with != "" {
		_, _, has := b.nightRoom(with)
		if !b.innPair(id, with) || has {
			return spatialEffect{}, b.actionFail("action_unavailable", "fail-inn-who", "You can share a room with somebody you're together with, if they're here.")
		}
		vars["name"], vars["Name"] = b.theName(with), capitalize(b.theName(with))
		if !b.innYes(with, id) { // Nothing's paid, and nothing's held against anyone.
			return spatialEffect{kind: "actor_waited", entityID: id, entity: e, message: b.fillPhrase("inn-with-no", "{Name} smiles, but it isn't the night for it.", vars)}, nil
		}
		line, fallback = "inn-taken-with", "You take a room upstairs for you and {name}, for {price}. The door shuts on the rest of the town, and the evening's your own."
	}
	return spatialEffect{kind: innRoomLet, payload: EventPayload{Target: with, Shop: bz.FloorID, Value: uint64(price), Delta: int64(room)},
		entityID: id, entity: e, message: b.fillPhrase(line, fillVars(fallback, vars), vars)}, nil
}

// innYes is a partner's answer, the same all evening however often it's asked.
func (b *Town) innYes(id, asker string) bool {
	if id == b.playerID() || !b.likes(id, asker) || b.grieving(id) || b.Entities[id].SocialWornOut {
		return false
	}
	return b.check("inn/yes/"+id+"/"+asker, uint64(b.eveningOf(b.now)), 10, modifier(b.Entities[id].Affection[asker]), modifier(b.Entities[id].Warm))
}

// innLet pays for a room and hands over the key (notebook.go).
func (b *Town) innLet(event Event, e *SpatialEntity) {
	p := event.Payload
	bz, price := b.businessOn(p.Shop), int64(p.Value)
	if bz == nil || e.Money < price {
		return
	}
	e.Money -= price
	b.takeSale(bz, price) // taxes.go
	b.keepPokerPurse(event.ActorID, -price)
	rooms := slices.DeleteFunc(slices.Clone(bz.Rooms), func(r NightRoom) bool { return r.Until <= event.Tick })
	night := townDay(event.Tick)
	if b.ClockMinute(event.Tick) < earliestInnBreakfast {
		night-- // Still last night's.
	}
	until := tickAt(night+1, b.minutes(roomsOpenUntil))
	bz.Rooms = append(rooms, NightRoom{Room: int(p.Delta), Who: event.ActorID, With: p.Target, Leave: until, Until: until})
	if p.Target != "" {
		b.gladden(event.ActorID, e)
		o := b.Entities[p.Target]
		b.gladden(p.Target, &o)
		b.Entities[p.Target] = o
	}
}

// innRoomOptions are the rooms someone could take where they stand.
func (b *Town) innRoomOptions(id string) []string {
	if _, failure := b.planInnRoom(id, ""); failure != nil {
		return nil
	}
	if with := b.Entities[id].Partner; b.innPair(id, with) {
		return []string{"", with}
	}
	return []string{""}
}

// innUpstairs is the inn whose rooms this square is among, or nil.
func (b *Town) innUpstairs(at CellPosition) *Business {
	if bz := b.townInn(); bz != nil && at.FloorID == roomsFloor(bz) {
		return bz
	}
	return nil
}

// innBed reports whether a night here is better than one in this person's
// own bed: they live in a van or a basement.
func (b *Town) innBed(id string, e SpatialEntity) bool {
	home := b.homeOf(id)
	return b.innUpstairs(e.Placement.Cell) != nil && (home == nil || home.Kind == vanHome || home.Kind == basementHome)
}

// innMorning gives a guest who's just woken their breakfast (hunger.go).
func (b *Town) innMorning(id string, e *SpatialEntity, tick int64) {
	bz, minute := b.innUpstairs(e.Placement.Cell), b.ClockMinute(tick)
	if bz == nil || minute < earliestInnBreakfast || minute >= b.minutes(innBreakfast) ||
		!slices.ContainsFunc(bz.Rooms, func(r NightRoom) bool { return r.Who == id || r.With == id }) {
		return
	}
	e.AteBy, e.Hungry, e.DaysUnfed = tick+1, false, 0
}

const earliestInnBreakfast = 5 * 60 // Nobody's cooking before.

// innWaking is what's added as the player wakes there.
func (b *Town) innWaking(e SpatialEntity) string {
	if b.innUpstairs(e.Placement.Cell) == nil || e.AteBy != e.WokeAt+1 {
		return ""
	}
	return " " + b.phrase("inn-breakfast", "Breakfast is waiting downstairs, and somebody else has cooked it.")
}

// lodgers are the one or two who live at the inn: grown-ups who'd otherwise
// live alone, by the seed. Their own place stays theirs, and empty.
func (b *Town) lodgers() []string {
	if b.townInn() == nil {
		return nil
	}
	var who []string
	for _, id := range b.sortedActors() {
		if b.innCould(id) && b.livesAlone(id) && !b.rehomed(id) && !b.shelterRegularOf(id) {
			who = append(who, id)
		}
	}
	draw := func(id string) uint64 { return seededSample(b.Seed, "inn/lodger/"+id, 0) }
	slices.SortFunc(who, func(x, y string) int {
		switch {
		case draw(x) < draw(y):
			return -1
		case draw(x) > draw(y):
			return 1
		}
		return strings.Compare(x, y)
	})
	return who[:min(len(who), b.number(innLodgers))]
}

// innCould reports whether a townsperson might ever sleep at the inn: not on
// a shift that's timed from their own door, and not in the middle of the
// town's mystery, which counts on them at home (crime.go).
func (b *Town) innCould(id string) bool {
	if m := b.Mystery; m != nil && !m.Done && (id == m.Victim || id == m.Culprit) {
		return false
	}
	return b.isTownsfolk(id) && id != b.playerID() && !b.Entities[id].Dead && !b.isChild(id) && !b.worksShifts(id) && !b.isStaffMember(id) && b.homeOf(id) != nil
}

// innReason is why a townsperson sleeps at the inn on a day's night, or "".
func (b *Town) innReason(id string, day int64) string {
	bz := b.townInn()
	if bz == nil || !b.hasMoney() || !b.innCould(id) || b.employedAt(bz, id) {
		return ""
	}
	if b.livesAlone(id) && slices.Contains(b.lodgers(), id) {
		return innLodger
	}
	e, home := b.Entities[id], b.homeOf(id).household()
	if len(home) < 2 || e.Money-b.innPrice(bz, id) < b.moneyKeptBack(id) {
		return ""
	}
	tonight := func(why string, outOf, in int) bool {
		return b.chance("inn/"+why+"/"+id, uint64(day), uint64(outOf), int64(in))
	}
	if slices.ContainsFunc(home, func(other string) bool { return other != id && !b.isChild(other) && e.Affection[other] < 0 }) &&
		tonight(innRow, 100, b.numberOf(id, innRowNights)) {
		return innRow
	}
	if e.SocialWornOut && tonight(innQuiet, 100, b.numberOf(id, innWornNights)) ||
		e.Outgoing > 0 && e.Outgoing <= introvertedLevel && tonight(innQuiet, b.numberOf(id, innQuietOne), 1) {
		return innQuiet
	}
	if b.innTreatNight(id, day) {
		return innTreat
	}
	return ""
}

// innTreatNight reports whether a couple have a night at the inn, which both
// of them come to by the same draw. Nobody's children are left at home.
func (b *Town) innTreatNight(id string, day int64) bool {
	other := b.Entities[id].Partner
	if other == "" || b.Entities[other].Partner != id || !b.innCould(other) || !b.likes(id, other) || !b.likes(other, id) ||
		slices.ContainsFunc(b.homeOf(id).household(), b.isChild) || slices.ContainsFunc(b.homeOf(other).household(), b.isChild) {
		return false
	}
	pair := min(id, other) + "+" + max(id, other)
	return b.chance("inn/treat/"+pair, uint64(day), uint64(b.numberOf(pair, innTreatOne)), 1)
}

// innBedtime is a guest's way to bed at the inn, once it's their bedtime: in
// at the door, a key, up the stair and to sleep (night.go).
func (b *Town) innBedtime(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	day := b.eveningOf(tick)
	at := e.Placement.Cell
	bz, r, has := b.nightRoom(id)
	if has && bz.Kind != townInnKind {
		return spatialEffect{}, false
	}
	if !has {
		if b.innReason(id, day) == "" {
			return spatialEffect{}, false
		}
		if bz = b.townInn(); at.FloorID == bz.FloorID {
			args := ActionArgs{}
			if with := e.Partner; b.innTreatNight(id, day) && b.innPair(id, with) {
				if _, _, taken := b.nightRoom(with); !taken {
					args.Target = with
				}
			}
			if effect := act(Proposal{Action: ActionInnRoom, Args: args}); effect.kind == innRoomLet {
				return effect, true
			}
			if args.Target != "" { // They'd rather not tonight, so it's a room each.
				if effect := act(Proposal{Action: ActionInnRoom}); effect.kind == innRoomLet {
					return effect, true
				}
			}
			return spatialEffect{}, false // Full: home, as anyone.
		}
	}
	if at.FloorID != bz.FloorID && at.FloorID != roomsFloor(bz) {
		if _, free := b.innRoomFree(bz, id); !has && !free {
			return spatialEffect{}, false
		}
		if b.homeAt(at) != nil || b.businessAt(at) != nil {
			return act(Proposal{Action: ActionGoOut}), true
		}
		effect := act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: bz.FloorID}})
		return effect, effect.kind != "" // No way there: home, as anyone.
	}
	bed := b.Entities[roomBedID(bz, r.Room)].Placement.Cell
	if !inReach(at, bed) {
		next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return inReach(c, bed) })
		if !ok {
			return spatialEffect{}, false
		}
		effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
		return effect, failure == nil
	}
	b.lieDown(id, &e, tick) // sleep_quality.go
	e.Asleep, e.WakeAt, e.SleptNight = true, b.wakeTick(id, day), day
	return spatialEffect{kind: "actor_slept", entityID: id, entity: e}, true
}

// innLines is how the inn looks to someone downstairs.
func (b *Town) innLines(id string, bz *Business, tick int64) []string {
	if bz == nil || bz.Kind != townInnKind || b.Entities[id].Placement.Cell.FloorID != bz.FloorID {
		return nil
	}
	var lines []string
	if _, free := b.innRoomFree(bz, id); !free {
		lines = append(lines, b.phrase("inn-full", "Every hook behind the bar is empty. They're full tonight."))
	} else {
		line, fallback := "inn-look", "There's a fire going, a pot on it, and a row of keys behind the bar. A room is {price} for the night, with breakfast."
		if calendarDay(townDay(tick)-1).Season == "summer" || b.climate() == climateHot {
			line, fallback = "inn-look-summer", "The windows are open, supper's chalked on a board, and there's a row of keys behind the bar. A room is {price} for the night, with breakfast."
		}
		vars := map[string]string{"price": b.amount(b.innPrice(bz, id))}
		lines = append(lines, b.fillPhrase(line, fillVars(fallback, vars), vars))
	}
	for _, l := range b.lodgers() {
		if l != id && b.Entities[l].Placement.Cell.FloorID == bz.FloorID && b.Entities[l].Placement.HolderID == "" {
			vars := map[string]string{"Name": capitalize(b.theName(l))}
			lines = append(lines, b.fillPhrase("inn-lodger", fillVars("{Name} lodges upstairs, and has a chair of their own by the fire.", vars), vars))
		}
	}
	return lines
}
