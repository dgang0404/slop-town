// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// An extra room on a home that's standing (the owner, 28 December 2026, by the
// question tool; docs/plans/mods.md, "Changes to a home that's standing"). It's
// asked for at the hall and goes to the meeting like a plot, by what it's to be:
// a bedroom, a workshop, a study or a storeroom. Then it's built at the front
// door an hour at a time, as a shed is (building_extras.go), and opens off the
// far end of the ground floor through a doorway, with nothing in it at all.
//
// A bedroom makes a small home big enough for a family. In a workshop those who
// live there can make anything, and an hour's reading in a study goes further.
const (
	extraRoom = "room"

	roomBedroom   = "bedroom"
	roomWorkshop  = "workshop"
	roomStudy     = "study"
	roomStoreroom = "storeroom"

	roomRows   = 3  // The new room's two rows and the wall beyond them.
	studyHelps = 10 // One minute more for every so many read in a study.
)

var roomKinds = []string{roomBedroom, roomWorkshop, roomStudy, roomStoreroom}

var roomIDs = []string{"room-asked", "room-matter", "room-lost", "room-yours", "room-carried", "room-done", "room-look", "extra-look-room", "fail-room-where", "fail-room-asked", "fail-room-home", "fail-room-what", "fail-room-leave"}

// RoomAsk is a room somebody has asked to build on.
type RoomAsk struct {
	Asker   string
	Door    string // The home's.
	What    string
	Asked   int64
	Given   int64 `json:",omitempty"`
	Refused int64 `json:",omitempty"`
}

// planRows is a home's ground floor as it should be: its kind's plan, with the
// extra room on the end.
func (h *Home) planRows(kind string) []string {
	plan := homeStyles[kind].plan
	rows := plan[:]
	if h.Inside != "" { // As drawn (building_inside.go), and any room on the end goes the whole way across.
		if rows = h.insideRows(); h.Room == "" {
			return rows
		}
		last := rows[len(rows)-1]
		way := max(strings.Index(last, "."), 0)
		wall, floor := strings.Repeat("#", len(last)), strings.Repeat(".", len(last))
		return append(rows, wall[:way]+"."+wall[way+1:], floor, floor, wall)
	}
	if h.Room == "" {
		return rows
	}
	if last := len(rows) - 1; !strings.Contains(rows[last], ".") {
		rows = rows[:last]
	}
	return append(slices.Clone(rows), "#.###", "#...#", "#...#", "#####")
}

// inRoom reports whether a square is in the home's extra room.
func (h *Home) inRoom(at CellPosition) bool {
	return h.Room != "" && at.FloorID == h.FloorID && at.Y >= len(h.Cells)-roomRows
}

// takesRoom reports whether a room could be built on: a home of its own on the
// street, with nothing added on the end of it yet.
func (b *Town) takesRoom(h *Home) bool {
	return b.builds() && h != nil && h.Door != "" && h.Host == "" && h.Over == "" && h.Room == "" && !h.Vacant && !b.ruined(h.Door) &&
		slices.Contains([]string{houseHome, apartmentHome, builtHome, builtTallHome}, h.Kind)
}

func (b *Town) roomAsk(door string) *RoomAsk {
	if b.Council == nil || door == "" {
		return nil
	}
	for i := range b.Council.Rooms {
		if x := &b.Council.Rooms[i]; x.Door == door {
			return x
		}
	}
	return nil
}

// roomGiven is what the council's said this home can have built on, or "".
func (b *Town) roomGiven(h *Home) string {
	if x := b.roomAsk(h.Door); x != nil && x.Given > 0 && h.Room == "" {
		return x.What
	}
	return ""
}

// roomOptions are the rooms somebody at the hall could ask for.
func (b *Town) roomOptions(id string) (out []string) {
	h := b.homeOf(id)
	if !b.takesRoom(h) || !b.atHallToAsk(id) {
		return nil
	}
	if x := b.roomAsk(h.Door); x != nil && (x.Refused == 0 || x.Refused == townDay(b.now)) {
		return nil
	}
	for _, k := range roomKinds {
		out = append(out, extraRoom+" "+k)
	}
	return out
}

func (b *Town) planExtraRoom(id, body string) (spatialEffect, *actionFailure) {
	refuse := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase(line, fallback)}
	}
	h, what := b.homeOf(id), strings.TrimSpace(strings.TrimPrefix(body, extraRoom))
	switch {
	case !b.atHallToAsk(id):
		return refuse("fail-room-where", "Rooms are asked for at the hall, while it's open.")
	case !b.takesRoom(h):
		return refuse("fail-room-home", "There's nowhere on your home for another room to go.")
	case !slices.Contains(roomKinds, what):
		return refuse("fail-room-what", "Say what it's for: “council room bedroom”, or a workshop, a study or a storeroom.")
	case len(b.roomOptions(id)) == 0:
		return refuse("fail-room-asked", "You've asked already. A yes means you can get on with it, and a no can be asked again another day.")
	}
	c := b.Council.clone()
	c.Rooms = slices.DeleteFunc(c.Rooms, func(x RoomAsk) bool { return x.Door == h.Door })
	c.Rooms = append(c.Rooms, RoomAsk{Asker: id, Door: h.Door, What: what, Asked: townDay(b.now)})
	if c.Wants == id {
		c.Wants = "" // building_own.go
	}
	return b.councilEffect(id, nil, c, b.fillPhrase("room-asked", "You ask to build a {room} on to your home. The clerk writes it down for the next meeting.", map[string]string{"room": what})), nil
}

// roomMatter is the longest-standing ask for a room, for a meeting.
func (b *Town) roomMatter() (CouncilMatter, bool) {
	if !b.builds() || b.Council == nil {
		return CouncilMatter{}, false
	}
	for _, x := range b.Council.Rooms {
		if h := b.homeOf(x.Asker); x.Given == 0 && x.Refused == 0 && !b.Entities[x.Asker].Dead && h != nil && h.Door == x.Door {
			return CouncilMatter{Kind: extraRoom, Subject: x.Asker}, true
		}
	}
	return CouncilMatter{}, false
}

func (b *Town) roomVars(asker string) map[string]string {
	vars := map[string]string{"name": b.theName(asker), "room": extraRoom}
	if h := b.homeOf(asker); h != nil {
		if x := b.roomAsk(h.Door); x != nil {
			vars["room"] = x.What
		}
	}
	return vars
}

func (b *Town) roomMatterWords(asker string) string {
	return b.fillPhrase("room-matter", "a {room} that {name} would like to build on at home", b.roomVars(asker))
}

func (b *Town) roomVoted(asker string, passed bool) string {
	vars := b.roomVars(asker)
	switch {
	case !passed:
		return b.fillPhrase("room-lost", "There'll be no {room} for now. It can be asked again.", vars)
	case asker == b.playerID():
		return b.fillPhrase("room-yours", "You can build your {room}, whenever you like.", vars)
	}
	return b.fillPhrase("room-carried", "{name} can go ahead with the {room}.", vars)
}

func (b *Town) roomDecided(c *Council, asker string, passed bool, day int64) {
	for i := range c.Rooms {
		if x := &c.Rooms[i]; x.Asker == asker && x.Given == 0 && x.Refused == 0 {
			if passed {
				x.Given = day
			} else {
				x.Refused = day
			}
		}
	}
}

// raiseRoom opens the new room off the end of the home.
func (b *Town) raiseRoom(door string) {
	x := b.roomAsk(door)
	if x == nil || !b.hasExtra(door, extraRoom) {
		return
	}
	open := func(h *Home) {
		h.Room = x.What
		h.Cells = b.roomCells(h)
	}
	if b.Home != nil && b.Home.Door == door {
		own := *b.Home
		open(&own)
		b.Home = &own
	}
	b.Homes = slices.Clone(b.Homes)
	for i := range b.Homes {
		if b.Homes[i].Door == door {
			open(&b.Homes[i])
		}
	}
	b.floorCache = nil
}

func (b *Town) roomCells(h *Home) (cells [][]TownCell) {
	for _, row := range h.planRows(h.Kind) {
		line := make([]TownCell, len(row))
		for x := range row {
			line[x] = TownCell{SpaceID: h.FloorID, Wall: row[x] == '#'}
		}
		cells = append(cells, line)
	}
	return cells
}

// roomHere is the extra room somebody who lives there is standing in, or "".
func (b *Town) roomHere(id string) string {
	at := b.Entities[id].Placement
	if h := b.homeOf(id); h != nil && h.Room != "" && at.HolderID == "" && h.inRoom(at.Cell) {
		return h.Room
	}
	return ""
}

// roomLook says which room it is, to anybody in it.
func (b *Town) roomLook(at CellPosition) string {
	if b.outdoors(at) {
		return ""
	}
	if h := b.homeAt(at); h != nil && h.inCellar(at) {
		return b.phrase("cellar-look", "It's the cellar: cool, dark and quiet, and nobody sees in.")
	} else if h != nil && h.Room != "" && h.inRoom(at) {
		return b.fillPhrase("room-look", "This is the {room} that was built on.", map[string]string{"room": h.Room})
	}
	return ""
}

func (b *Town) validRooms() bool {
	homes := b.Homes
	if b.Home != nil {
		homes = append(slices.Clip(homes), *b.Home)
	}
	for i := range homes {
		if h := &homes[i]; (h.Room != "") != b.hasExtra(h.Door, extraRoom) || h.Room != "" && (!slices.Contains(roomKinds, h.Room) || !slices.EqualFunc(h.Cells, b.roomCells(h), slices.Equal[[]TownCell])) {
			return false
		}
	}
	if b.Council == nil {
		return true
	}
	seen := map[string]bool{}
	for _, x := range b.Council.Rooms {
		if _, ok := b.homeBehind(x.Door); !ok || !b.builds() || seen[x.Door] || b.Entities[x.Asker].Kind != Actor || !slices.Contains(roomKinds, x.What) || x.Asked < 0 || x.Given < 0 || x.Refused < 0 || x.Given > 0 && x.Refused > 0 {
			return false
		}
		seen[x.Door] = true
	}
	return true
}
