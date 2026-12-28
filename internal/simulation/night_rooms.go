// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strconv"
)

// Rooms upstairs at an inn, for a pack that switches on the night places. An
// inn has a landing and three rooms over its floor, up a stair. A grown-up
// takes one for the night with "activity room" and pays the inn for it. Only
// the people who work there and the night's guests go up.
//
// Someone can be asked up by whoever has the room. That ask has its own
// answer: a no is a no for the night, and a yes agrees only to going up. A
// private evening there is asked and answered as anywhere else
// (close_company.go). The same for the player and the townsfolk.

const roomActivity ActionKind = "activity-room"

// NightRoom is a room let until the next morning.
type NightRoom struct {
	Room  int    // From 1.
	Who   string // Who took it.
	With  string `json:",omitempty"` // Who said yes to coming up.
	Leave int64  // When a townsperson goes home from it.
	Until int64  // When it's anyone's again.
}

// Each room's fixture is its bed, and the way in is the head of the stair.
var roomsSpec = interiorSpec{MinWidth: 8, MaxWidth: 10, MinHeight: 4, MaxHeight: 5, Rooms: []roomSpec{
	{Tag: 'L'}, {Tag: '1', Fixtures: []byte{'a'}}, {Tag: '2', Fixtures: []byte{'b'}}, {Tag: '3', Fixtures: []byte{'c'}},
}}

var roomBeds = []byte{'a', 'b', 'c'}

var roomsOpenUntil = seededNumber{"rooms open until", 9 * 60, 11 * 60} // The next morning's hour a room is given up by.

func roomsFloor(bz *Business) string { return bz.FloorID + "-rooms" }

func (b *Town) roomsStairHead(bz *Business) (CellPosition, bool) {
	for _, s := range b.Stairs {
		if s.Head.FloorID == roomsFloor(bz) {
			return s.Head, true
		}
	}
	return CellPosition{}, false
}

func roomBedID(bz *Business, room int) string {
	return roomsFloor(bz) + "/bed-" + strconv.Itoa(room)
}

func (b *Town) roomsPlan(bz *Business) ([][]TownCell, map[byte]CellPosition, error) {
	spec := roomsSpec
	if bz.Kind == townInnKind {
		spec = innRoomsSpec // inn.go
	}
	return b.drawFloor(roomsFloor(bz), "inn/rooms/"+bz.FloorID, spec)
}

// bedsIn are the marks of an inn's beds, one a room.
func bedsIn(bz *Business) []byte {
	if bz.Kind == townInnKind {
		return innRoomBeds
	}
	return roomBeds
}

// spareSpot is the free square of a shop's floor furthest from its door.
func (b *Town) spareSpot(bz *Business, taken ...CellPosition) (CellPosition, bool) {
	cells, marks, err := b.shopFloor(bz.FloorID)
	if err != nil {
		return CellPosition{}, false
	}
	for _, at := range marks {
		taken = append(taken, at)
	}
	var best CellPosition
	found := false
	for y := range cells {
		for x := range cells[y] {
			at := CellPosition{FloorID: bz.FloorID, X: x, Y: y}
			if cells[y][x].Wall || slices.Contains(taken, at) {
				continue
			}
			if !found || manhattanDistance(at, bz.Entry) > manhattanDistance(best, bz.Entry) {
				best, found = at, true
			}
		}
	}
	return best, found
}

// addNightRooms gives each inn its upstairs: the town's own (inn.go), and a
// pack's.
func (b *Town) addNightRooms() error {
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if bz.Kind != townInnKind && (bz.Kind != "inn" || !b.nightPlaces()) || b.isWorkplace(bz) {
			continue
		}
		cells, marks, err := b.roomsPlan(bz)
		if err != nil {
			return err
		}
		foot, ok := b.spareSpot(bz)
		if !ok {
			return fmt.Errorf("no place for a stair in %s", bz.FloorID)
		}
		bz.Upstairs = cells
		if err := b.addStair(foot, marks['e']); err != nil {
			return err
		}
		for n, mark := range bedsIn(bz) {
			b.Entities[roomBedID(bz, n+1)] = SpatialEntity{Name: "bed", Kind: Bed, Placement: Placement{Cell: marks[mark]}}
		}
	}
	return nil
}

// roomGrown reports whether someone may have a room there: any grown-up at the
// town's own inn, even one who has died since taking it.
func (b *Town) roomGrown(bz *Business, id string) bool {
	if bz.Kind == townInnKind {
		return b.Entities[id].Kind == Actor && !b.isChild(id)
	}
	return b.drinkGrown(id)
}

func (b *Town) validNightRooms(bz *Business) error {
	if bz.Upstairs == nil {
		if len(bz.Rooms) > 0 {
			return fmt.Errorf("rooms let in %s, which has none", bz.FloorID)
		}
		return nil
	}
	cells, marks, err := b.roomsPlan(bz)
	if err != nil || !slices.EqualFunc(cells, bz.Upstairs, slices.Equal) {
		return fmt.Errorf("invalid rooms in %s", bz.FloorID)
	}
	if foot, ok := b.stairStep(marks['e'], Down); !ok || foot.FloorID != bz.FloorID {
		return fmt.Errorf("no stair to the rooms in %s", bz.FloorID)
	}
	for _, r := range bz.Rooms {
		if r.Room < 1 || r.Room > len(bedsIn(bz)) || !b.roomGrown(bz, r.Who) || r.With != "" && (r.With == r.Who || !b.roomGrown(bz, r.With)) {
			return fmt.Errorf("invalid room let in %s", bz.FloorID)
		}
	}
	return nil
}

// nightRoom is the room this person has tonight, as its taker or their guest.
func (b *Town) nightRoom(id string) (*Business, NightRoom, bool) {
	for i := range b.Businesses {
		for _, r := range b.Businesses[i].Rooms {
			if (r.Who == id || r.With == id) && b.now < r.Until {
				return &b.Businesses[i], r, true
			}
		}
	}
	return nil, NightRoom{}, false
}

// RoomWith is who said yes to coming up to this person's room tonight, if
// anyone: for the talk printouts, to follow them up (cmd/sloptown).
func (b *Town) RoomWith(id string) string {
	if _, r, ok := b.nightRoom(id); ok && r.Who == id {
		return r.With
	}
	return ""
}

// setNightRoom changes a let room, in a copy of the list.
func (b *Town) setNightRoom(bz *Business, r NightRoom) {
	rooms := slices.Clone(bz.Rooms)
	for i := range rooms {
		if rooms[i].Room == r.Room && rooms[i].Who == r.Who && rooms[i].Until == r.Until {
			rooms[i] = r
		}
	}
	bz.Rooms = rooms
}

// mayGoUp reports whether a stair is open to someone: an inn's is for the
// people who work there and the night's guests.
func (b *Town) mayGoUp(id string, foot CellPosition) bool {
	bz := b.businessOn(foot.FloorID)
	if bz == nil || bz.Upstairs == nil || foot.FloorID != bz.FloorID || b.employedAt(bz, id) {
		return true
	}
	at, _, ok := b.nightRoom(id)
	return ok && at.FloorID == bz.FloorID
}

// innStairWay is the next step to an inn's stair for someone with a room
// there, so that "go up" works from anywhere on its floor and "go down" from
// anywhere upstairs.
func (b *Town) innStairWay(id string, at CellPosition, dir Direction) (CellPosition, Direction, bool) {
	bz, _, ok := b.nightRoom(id)
	if !ok || dir == Up && at.FloorID != bz.FloorID || dir == Down && at.FloorID != roomsFloor(bz) {
		return CellPosition{}, "", false
	}
	return b.routeStep(at, func(c CellPosition) bool { _, here := b.stairStep(c, dir); return here })
}

// roomFree is the first room nobody has tonight.
func (b *Town) roomFree(bz *Business) (int, bool) {
	for n := 1; n <= len(roomBeds); n++ {
		if !slices.ContainsFunc(bz.Rooms, func(r NightRoom) bool { return r.Room == n && b.now < r.Until }) {
			return n, true
		}
	}
	return 0, false
}

func (b *Town) roomPrice(bz *Business) int64 {
	return b.coins(int64(b.rangeFor("night/room/"+bz.FloorID, 12, 30)))
}

// roomOffer is the room someone can take where they stand, and its price.
func (b *Town) roomOffer(id string, e SpatialEntity) (*Business, int, *actionFailure) {
	no := func(line, fallback string, vars map[string]string) (*Business, int, *actionFailure) {
		return nil, 0, &actionFailure{"action_unavailable", fillVars(b.packLine(line, fallback), vars)}
	}
	bz := b.businessOn(e.Placement.Cell.FloorID)
	if bz == nil || bz.Upstairs == nil || bz.Kind == townInnKind || e.Placement.Cell.FloorID != bz.FloorID || !b.drinkGrown(id) {
		return no("room-none-here", "There are no rooms to take here.", nil)
	}
	if _, _, ok := b.nightRoom(id); ok {
		return no("room-already", "You have a room for tonight already.", nil)
	}
	if b.barred(id, bz, b.now) {
		return nil, 0, b.turnedAway(id)
	}
	if !b.staffedNow(bz) {
		return nil, 0, b.actionFail("action_unavailable", "fail-nobody-to-pay", "There's nobody here to pay.")
	}
	n, ok := b.roomFree(bz)
	if !ok {
		return no("room-full", "Every room is taken tonight.", nil)
	}
	if price := b.roomPrice(bz); e.Money < price {
		return no("room-too-dear", "A room is {price}, and you have only {money}.", map[string]string{"price": b.amount(price), "money": b.amount(e.Money)})
	}
	return bz, n, nil
}

// planRoom is taking a room: who may, and what it costs.
func (b *Town) planRoom(id string, e SpatialEntity) (spatialEffect, *actionFailure) {
	bz, _, failure := b.roomOffer(id, e)
	if failure != nil {
		return spatialEffect{}, failure
	}
	message := fillVars(b.packLine("room-taken", "You take a room upstairs for {price}. It's yours until the morning."), map[string]string{"price": b.amount(b.roomPrice(bz))})
	return spatialEffect{kind: "actor_waited", activity: roomActivity, entityID: id, entity: e, message: message}, nil
}

// tookRoom pays the inn and lets the room, once the turn is taken.
func (b *Town) tookRoom(id string, e *SpatialEntity, action ActionKind, tick int64) {
	if action != roomActivity || !b.nightPlaces() {
		return
	}
	bz, n, failure := b.roomOffer(id, *e)
	if failure != nil {
		return
	}
	price := b.roomPrice(bz)
	e.Money -= price
	b.takeSale(bz, price) // taxes.go
	b.keepPokerPurse(id, -price)
	rooms := slices.DeleteFunc(slices.Clone(bz.Rooms), func(r NightRoom) bool { return r.Until <= tick })
	bz.Rooms = append(rooms, NightRoom{Room: n, Who: id, Leave: tick + int64(b.rangeFor("night/wait/"+id, 40, 80)),
		Until: townDay(tick)*minutesPerDay + b.minutes(roomsOpenUntil) - dayStartMinute})
}

// Asking someone up.

func roomTopic(topic string) bool {
	return topic == "room-ask" || topic == "room-yes" || topic == "room-no"
}

// roomAskReady reports whether someone may ask another up: they've a room to
// themselves, both are downstairs, and the two could be asked for a private
// evening but for the company around them.
func (b *Town) roomAskReady(a, z string) bool {
	bz, r, ok := b.nightRoom(a)
	if !ok || bz.Kind == townInnKind || r.Who != a || r.With != "" || !b.closeWilling(a, z) {
		return false
	}
	if _, _, has := b.nightRoom(z); has {
		return false
	}
	return b.Entities[a].Placement.Cell.FloorID == bz.FloorID && b.Entities[z].Placement.Cell.FloorID == bz.FloorID
}

func (b *Town) roomAnswerLines(speaker, listener string) []DialogueChoice {
	r := b.Entities[speaker].Bonds[listener]
	if !b.nightPlaces() || r.Offer != "room-ask" || townDay(r.OfferTick) != townDay(b.now) {
		return nil
	}
	return []DialogueChoice{
		{Line: SpeechLine{Topic: "room-yes", Intent: closeIntent, Tone: "yes"}, Words: b.closeLine("room-yes", "Yes, let's.")},
		{Line: SpeechLine{Topic: "room-no", Intent: closeIntent, Tone: "no"}, Words: b.closeLine("room-no", "No, I'll stay down here.")},
	}
}

func (b *Town) roomAskChoice() DialogueChoice {
	return DialogueChoice{Line: SpeechLine{Topic: "room-ask", Intent: closeIntent, Tone: "plain"}, Words: b.closeLine("room-ask", "I've taken a room. Would you like to come up, where it's quiet?")}
}

func (b *Town) roomSpeak(speaker, listener string, choice DialogueChoice) spatialEffect {
	x := Exchange{Statement: choice.Line, Words: choice.Words}
	switch choice.Line.Topic {
	case "room-ask":
		if listener == b.playerID() {
			x.Delivery = "pending"
			return b.socialEffect(speaker, listener, x)
		}
		if b.roomAskReady(speaker, listener) && b.closeSaysYes(listener, speaker) {
			x.Delivery, x.Reply = "yes", b.closeLine("room-yes", "Yes, let's.")
		} else {
			x.Delivery, x.Reply = "no", b.closeLine("room-no", "No, I'll stay down here.")
		}
	default:
		x.Delivery, x.Reply = choice.Line.Tone, choice.Words
	}
	return b.socialEffect(speaker, listener, x)
}

func (b *Town) applyRoom(e Event) {
	x := e.Payload.Dialogue
	a, z := e.ActorID, e.Payload.Target
	if x.Statement.Topic == "room-ask" {
		if x.Delivery == "pending" {
			b.changeBond(z, a, func(r *Bond) { r.Offer = "room-ask"; r.OfferTick = e.Tick })
			return
		}
		b.finishRoomAsk(a, z, x.Delivery == "yes", e.Tick)
		return
	}
	b.changeBond(a, z, func(r *Bond) { r.Offer = ""; r.OfferTick = 0 })
	b.finishRoomAsk(z, a, x.Statement.Topic == "room-yes", e.Tick)
}

func (b *Town) finishRoomAsk(asker, asked string, yes bool, tick int64) {
	if !yes { // A no for the night, to this and to what might have followed.
		b.changeBond(asked, asker, func(r *Bond) { r.CloseNo = townDay(tick) })
		return
	}
	bz, r, ok := b.nightRoom(asker)
	if !ok || r.Who != asker || r.With != "" || !b.closeAdults(asker, asked) || !b.canChoose(asker) || !b.canChoose(asked) {
		return
	}
	r.With, r.Leave = asked, tick+int64(b.rangeFor("night/stay/"+asker, 90, 180))
	b.setNightRoom(bz, r)
	for _, id := range []string{asker, asked} { // They go up now, not after the talk's pause.
		e := b.Entities[id]
		e.PausedUntil = 0
		b.Entities[id] = e
	}
}

// nightRoomTurn is a townsperson's move while they've a room: to whoever
// they mean to ask, then up, then home.
func (b *Town) nightRoomTurn(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if !b.nightPlaces() {
		return spatialEffect{}, false
	}
	bz, r, ok := b.nightRoom(id)
	if !ok || bz.Kind == townInnKind {
		return spatialEffect{}, false
	}
	at := e.Placement.Cell
	if at.FloorID != bz.FloorID && at.FloorID != roomsFloor(bz) {
		return spatialEffect{}, false // Gone off: on with the evening.
	}
	if tick >= r.Leave || r.With != "" && b.closeOf(r.Who, r.With) == nil && (b.Entities[r.Who].Bonds[r.With].CloseNo == townDay(tick) || b.Entities[r.With].Bonds[r.Who].CloseNo == townDay(tick)) {
		return act(Proposal{Action: ActionGoHome}), true
	}
	goal := b.Entities[roomBedID(bz, r.Room)].Placement.Cell
	if r.With != "" {
		other := r.Who
		if id == r.Who {
			other = r.With
		}
		if !inReach(at, b.Entities[other].Placement.Cell) {
			if head, ok := b.roomsStairHead(bz); ok {
				goal = head // Wait at the stair until the other is here.
			}
		}
	}
	if r.With == "" {
		other := b.nightTie(id)
		if other == "" {
			return spatialEffect{}, true
		}
		goal = b.Entities[other].Placement.Cell
		if inReach(at, goal) {
			if b.Entities[other].away(tick) || b.gameOf(other) != "" || b.Entities[other].Bonds[id].Offer == "room-ask" {
				return spatialEffect{}, true // Not while they're busy, and not twice.
			}
			return b.roomSpeak(id, other, b.roomAskChoice()), true
		}
	}
	if inReach(at, goal) {
		return spatialEffect{}, true // A free moment.
	}
	next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return inReach(c, goal) })
	if !ok {
		return spatialEffect{}, true
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	return effect, failure == nil
}

// nightTie is someone on the same floor this person could ask up.
func (b *Town) nightTie(id string) string {
	for _, other := range b.peopleOn(b.Entities[id].Placement.Cell.FloorID) {
		if other == id || !b.closeWilling(id, other) {
			continue
		}
		if _, _, has := b.nightRoom(other); !has {
			return other
		}
	}
	return ""
}
