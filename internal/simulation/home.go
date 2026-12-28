// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// A place to live (docs/plans/difficulty.md, owner decision of 30 November
// 2026). Each level gives the player somewhere of their own: a house on easy,
// an apartment on medium, a van on hard and a basement from super hard. The
// apartment comes first.
//
// A home is its own small floor plan, apart from the street and the workplace.
// Nobody outside can see or hear into it, and nobody inside can see or hear
// out. Its owner goes home from anywhere on the street, and goes out again to
// the spot on the street where the home is. Only the owner can use it; the
// same rule holds for residents, who have no homes yet.
//
// On hard the home is a van parked in town: two squares, with a storage box
// at the back. It works the same way as the apartment.
//
// On easy the home is a house: the whole floor plan, with a living room and a
// bedroom joined by a gap in the wall between them, a pantry and a wardrobe.
//
// From super hard up the player stays in a resident's basement, down on
// their luck. Whose basement it is comes from the town's seed, and so does
// the reason the player is there. The host has known the player a while, and
// the player knows them. A basement under the workplace is reached from
// inside it, so its door has to be open to get home. Anyone else's is reached
// from the street, and named for them ("You go down to Oskar Nakamura's
// basement."). Basements are dim.
const (
	apartmentHome = "apartment"
	flatHome      = "flat" // A townsperson's flat over a shop (upstairs.go).
	vanHome       = "van"
	basementHome  = "basement"
	houseHome     = "house"
	goHomeMessage = "You head home to your apartment."
	goOutMessage  = "You go out onto the street."
)

// homeStyle is what makes one kind of home different from another.
type homeStyle struct {
	plan             [roomHeight]string
	otherPlan        [roomHeight]string // The other floor of a two-floor home (upstairs.go); “u” marks the stair's end on each floor.
	otherRooms       [roomHeight]string // Which room each square of the other floor is in.
	otherBelow       bool               // The other floor is below: a flat's hall, at the street door.
	store, storeName string             // The container kept at home, on the “c” tile.
	store2, name2    string             // A second container, on the “d” tile, for a bigger home.
	bedName          string             // The bed, on the “b” tile, or on the arrival square for “B”.
	place            PerceptionKind
	rooms            [roomHeight]string      // For a home with several rooms: which room each square is in.
	roomPlaces       map[byte]PerceptionKind // How each room in rooms reads.
	hosted           bool                    // It is a resident's place; the player stays there.
	underWorkplace   bool                    // Reached from inside the workplace, not the street.
	dim              bool                    // Daylight doesn't reach it.
}

// homeStyles are the kinds of home, each a small floor plan with walls all
// round it. Rows run north to south. “e” is where the owner arrives and “c”
// is the place's container.
var homeStyles = map[string]homeStyle{
	houseHome: {
		plan:      [roomHeight]string{"eu...", "..#..", "..#..", "d.#.."},
		otherPlan: [roomHeight]string{"#####", "#u.c#", "#..b#", "#####"},
		store:     "wardrobe", storeName: "wardrobe", store2: "pantry", name2: "pantry", bedName: "bed", place: InHouse,
		rooms:      [roomHeight]string{"LLLLL", "LL#LL", "LL#LL", "LL#LL"}, // The stairs come down by the front door, in sight of the pantry.
		otherRooms: [roomHeight]string{"#####", "#BBB#", "#BBB#", "#####"},
		roomPlaces: map[byte]PerceptionKind{'L': InLivingRoom, 'B': InBedroom},
	},
	flatHome: { // Over a shop: the hall at the street door, the flat up the stairs (upstairs.go).
		plan:      [roomHeight]string{"#####", "#u.b#", "#..c#", "#####"},
		otherPlan: [roomHeight]string{"#####", "#eu##", "#####", "#####"},
		store:     "cupboard", storeName: "cupboard", bedName: "bed", place: InApartment, otherBelow: true,
	},
	apartmentHome: {
		plan:  [roomHeight]string{"#####", "#e.b#", "#..c#", "#####"},
		store: "cupboard", storeName: "cupboard", bedName: "bed", place: InApartment,
	},
	vanHome: {
		plan:  [roomHeight]string{"#####", "#####", "#Bc##", "#####"},
		store: "storage-box", storeName: "storage box", bedName: "mattress", place: InVan,
	},
	basementHome: {
		plan:  [roomHeight]string{"#####", "#e.b#", "#.c.#", "#####"},
		store: "trunk", storeName: "old trunk", bedName: "cot", place: InBasement,
		hosted: true, dim: true,
	},
}

// homeFor is the kind of home a level gives the player, if any yet.
// homeTakesPlot is whether a kind of home stands on a plot of the street.
func homeTakesPlot(kind string) bool {
	return kind != "" && !homeStyles[kind].hosted && !homeStyles[kind].underWorkplace
}

func homeFor(difficulty string) string {
	switch LevelName(difficulty) {
	case Easy:
		return houseHome
	case "":
		return apartmentHome
	case Hard:
		return vanHome
	case SuperHard, SuperDuperHard, SuperDuperDuperHard, SuperDuperDuperDuperHard:
		return basementHome
	}
	return ""
}

// Home is one person's place to live, on a floor of its own.
type Home struct {
	Vacant       bool   `json:",omitempty"`
	Kind         string // What sort of home it is: “apartment” for now.
	Owner        string // Whose home it is.
	FloorID      string // The home's own floor plan.
	Cells        [][]TownCell
	Entry        CellPosition   // Where the owner arrives when they go home.
	Outside      CellPosition   // Where they come out: on the street, or inside the workplace for a basement.
	Host         string         `json:",omitempty"` // The resident whose place it is, for a basement.
	Reason       string         `json:",omitempty"` // Why the player is staying there: the ID of a hard-luck reason.
	Number       int            `json:",omitempty"` // A townsperson's house number on the street.
	Door         string         `json:",omitempty"` // A townsperson's front door.
	Members      []string       `json:",omitempty"` // Everyone who lives there, Owner first, when more than one does.
	OpenHouse    bool           `json:",omitempty"` // The household agreed that more than two grown-ups may live here.
	Left         int64          `json:",omitempty"` // The day its people moved to a house they built (building_home.go),
	Given        int64          `json:",omitempty"` // and the day the council gave it to somebody else (building_given.go).
	SeeOut       bool           `json:",omitempty"` // The household agreed that someone may see a person who does not live here.
	OtherFloorID string         `json:",omitempty"` // Upstairs, in a two-floor home (upstairs.go).
	OtherCells   [][]TownCell   `json:",omitempty"`
	Over         string         `json:",omitempty"` // The shop a flat is over: its floor (upstairs.go).
	Inside       string         `json:",omitempty"` // A built house's ground floor, as drawn (building_inside.go).
	Above        [][][]TownCell `json:",omitempty"` // Floors on top of the usual, in a built house (building_tall.go).
	Cellar       [][]TownCell   `json:",omitempty"` // Under a built house, once it's dug (building_cellar.go).
	Room         string         `json:",omitempty"` // What the room built on at the back is (building_room.go).
	Post         CellPosition   `json:",omitzero"`  // Where the guest or the clerk spends the day: their seat at the table (cast_homes.go).
}

// hardLuck is one reason the player is down on their luck and staying in
// someone's basement. Its ID is what a save records, so a mod's list can
// stand in for the base game's later (docs/plans/mods.md). “{host}” is the
// host's name.
type HardLuck struct{ ID, Story string }

// basementReasons are the base game's reasons. Wholesome Whimsy keeps them
// gentle; darker or magical reasons belong to mods.
var basementReasons = []HardLuck{
	{"flood", "The spring floods took your old cottage, and the {host} offered you their basement until you find your feet."},
	{"shop-closed", "The shop you worked at closed its doors, and the {host}, an old friend of the family, took you in."},
	{"building-sold", "Your landlord sold the building you lived in, and the {host} said their basement was yours for as long as you need it."},
	{"fresh-start", "You came to town with one suitcase and a fresh start in mind, and the {host} was the only one with a spare room, down the stairs."},
	{"storm", "A storm blew the roof off your little house, and the {host} took you in while it's mended."},
	{"savings", "Your savings ran out sooner than you planned, and the {host} lets you stay in their basement for a little help around the place."},
	{"cousin", "The {host} is a distant cousin who answered your letter, and their basement is the best they could offer."},
	{"rainy-day", "After a run of bad luck, the {host} found you sitting on your suitcase in the rain and brought you home."},
}

// homeStyle is how this town's home looks and works, including whose it is.
func (b *Town) homeStyle() homeStyle {
	style := homeStyles[b.Home.Kind]
	if style.hosted {
		style.place = InHostedBasement
		return style
	}
	return style
}

// hostedIn reports whether this home is the player's, in someone else's
// basement that isn't under the workplace.
func (b *Town) hostedIn(home *Home) bool {
	return home == b.Home && b.Home.Host != "" && !b.styleOf(home).underWorkplace
}

// hostName is the player's host as a sentence names them: their own name,
// or "the …" for someone without one.
func (b *Town) hostName() string {
	if b.Home == nil || b.Home.Host == "" {
		return ""
	}
	return b.theWho(b.Entities[b.Home.Host].Name)
}

func (b *Town) homeStoryText(r HardLuck) string {
	story := r.Story
	// The catalog's words, with the host's slot kept for now.
	story = b.fillPhrase("basement-reason-"+r.ID, story, map[string]string{"host": "{host}"})

	if b.isTownsfolk(b.Home.Host) { // A host with a name of their own takes no "the".
		story = strings.NewReplacer("the {host}", "{host}", "The {host}", "{host}").Replace(story)
	}
	return strings.ReplaceAll(story, "{host}", b.Entities[b.Home.Host].Name)
}

// HomeStory is why the player lives where they do, if their home has a story.
func (b *Town) HomeStory(actor string) string {
	if b.Home == nil || b.Home.Owner != actor || b.Home.Reason == "" {
		return ""
	}
	for _, r := range b.reasonList() {
		if r.ID == b.Home.Reason {
			return b.homeStoryText(r)
		}
	}
	return ""
}

// homeOutside is where the owner comes out of this kind of home: the spot
// where they started on the street, or just inside the workplace door.
func (b *Town) homeOutside(style homeStyle) CellPosition {
	prefix := url.PathEscape(b.WorldID) + "/"
	if style.underWorkplace {
		return b.frontCell() // Just inside the workplace's door (workplace_floor.go).
	}
	return b.Entities[prefix+"player"].Placement.Cell
}

// grid is the floor plan a floor ID names, or nil.
func (b *Town) grid(floor string) [][]TownCell {
	switch {
	case floor == b.FloorID:
		return b.Cells
	case b.sideStreetOn(floor) != nil:
		return b.sideStreetOn(floor).Cells
	case b.Trail != nil && floor == b.Trail.FloorID:
		return b.Trail.Cells // trail.go
	case b.Home != nil && b.Home.onFloor(floor):
		return b.Home.floorCells(floor)
	}
	if h := b.homeOnFloor(floor); h != nil {
		return h.floorCells(floor)
	}
	if bz := b.businessOn(floor); bz != nil {
		if floor != bz.FloorID {
			return bz.Upstairs // night_rooms.go
		}
		return bz.Cells
	}
	return nil
}

// homeOnFloor is the townsperson's home on this floor, or nil. Where each
// home sits in the list is remembered, and checked on every use, so a home
// added or a list rebuilt only means looking again.
func (b *Town) homeOnFloor(floor string) *Home {
	i, ok := b.homeIndex[floor]
	if ok && i < len(b.Homes) && b.Homes[i].onFloor(floor) {
		return &b.Homes[i]
	}
	if ok || b.homeIndex == nil || b.homesIndexed != len(b.Homes) { // Stale, or homes added: index them again.
		b.homeIndex, b.homesIndexed = make(map[string]int, len(b.Homes)), len(b.Homes)
		for i := range b.Homes {
			b.homeIndex[b.Homes[i].FloorID] = i
			if up := b.Homes[i].OtherFloorID; up != "" {
				b.homeIndex[up] = i
			}
			for n := range b.Homes[i].Above {
				b.homeIndex[aboveID(&b.Homes[i], n)] = i
			}
			if b.Homes[i].Cellar != nil {
				b.homeIndex[cellarID(&b.Homes[i])] = i
			}
		}
	}
	if i, ok := b.homeIndex[floor]; ok {
		return &b.Homes[i]
	}
	return nil // Homes are only ever added, never swapped, so a miss is a miss.
}

// cellAt is the cell at this position on whichever floor it is on.
func (b *Town) cellAt(cell CellPosition) TownCell {
	if g := b.grid(cell.FloorID); cell.Y >= 0 && cell.Y < len(g) && cell.X >= 0 && cell.X < len(g[cell.Y]) {
		return g[cell.Y][cell.X]
	}
	return TownCell{}
}

func (b *Town) atHome(cell CellPosition) bool {
	return b.homeAt(cell) != nil
}

// homeAt is the home whose floor plan this square is on: the player's, or a
// townsperson's (town.go), or nil.
func (b *Town) homeAt(cell CellPosition) *Home {
	if b.Home != nil && b.Home.onFloor(cell.FloorID) {
		return b.Home
	}
	return b.homeOnFloor(cell.FloorID)
}

// homeOf is the home this person lives in, or nil. Where each person's home
// sits in the list is remembered, as homes by floor are, and checked on
// every use; households are only made with the town (family.go), and
// whatever changes one in play must reset the index.
func (b *Town) homeOf(id string) *Home {
	if b.Home != nil && b.Home.livesIn(id) {
		return b.Home
	}
	i, ok := b.residentIndex[id]
	if ok && i < len(b.Homes) && b.Homes[i].livesIn(id) {
		return &b.Homes[i]
	}
	if ok || b.residentIndex == nil || b.residentsIndexed != len(b.Homes) { // Stale, or homes added.
		index := make(map[string]int, len(b.Homes)*2)
		for i := range b.Homes {
			for _, member := range b.Homes[i].household() {
				if _, seen := index[member]; !seen {
					index[member] = i // The first home that has them, as the search did.
				}
			}
		}
		b.residentIndex, b.residentsIndexed = index, len(b.Homes)
	}
	if i, ok := b.residentIndex[id]; ok {
		return &b.Homes[i]
	}
	return nil
}

// styleOf is how a home looks and works: the player's, with its host, or a
// townsperson's own.
func (b *Town) styleOf(h *Home) homeStyle {
	if h == b.Home {
		return b.homeStyle()
	}
	return homeStyles[h.Kind]
}

// homePlace is how being at this square of the home reads: the room it is
// in, for a home with several rooms, or the home itself.
func (b *Town) homePlace(cell CellPosition) PerceptionKind {
	home := b.homeAt(cell)
	style := b.styleOf(home)
	rooms := style.rooms
	if home.OtherFloorID != "" && cell.FloorID == home.OtherFloorID {
		rooms = style.otherRooms
	}
	if home.inCellar(cell) || home.aboveOn(cell.FloorID) >= 0 {
		return style.place // building_cellar.go
	}
	if home.inRoom(cell) { // building_room.go
		if home.Room == roomBedroom {
			return InBedroom
		}
		return style.place
	}
	if home.Inside != "" && cell.FloorID == home.FloorID && len(rooms) > 0 {
		return InLivingRoom // Downstairs, however it's divided (building_inside.go).
	}
	if cell.Y >= len(rooms) {
		return style.place // The doorway through to it.
	}
	if row := rooms[cell.Y]; cell.X < len(row) {
		if room, ok := style.roomPlaces[row[cell.X]]; ok {
			return room
		}
	}
	return style.place
}

// addHome gives the player the home their level comes with.
func (b *Town) addHome() {
	kind := b.playerHome()
	if kind == "" {
		return
	}
	style := homeStyles[kind]
	prefix := url.PathEscape(b.WorldID) + "/"
	home := &Home{Kind: kind, Owner: prefix + "player", FloorID: prefix + kind}
	home.Outside = b.homeOutside(style)
	if p := b.homePlot; p != nil && !style.hosted {
		// A plot of its own on the street, like the townsfolk's homes
		// (varied layouts, piece 1b). A van parks by the kerb in front of an
		// empty one, which keeps its wall.
		home.Number, home.Outside = p.number, b.outsideOf(*p)
		if kind != vanHome {
			b.openDoorway(*p)
			home.Door = home.Owner + "-door"
			b.Entities[home.Door] = SpatialEntity{Name: b.doorName(home), Kind: Door, Placement: Placement{Cell: p.door}}
		}
	}
	if style.hosted {
		// The seed chooses whose basement it is and why the player is there.
		var hosts []string

		for _, h := range b.Homes {
			for _, id := range h.household() {
				if b.Entities[id].aware() && !b.isChild(id) {
					hosts = append(hosts, id)
				}
			}
		}

		if len(hosts) == 0 {
			return
		}
		home.Host = hosts[seededSample(b.Seed, "basement-host", 0)%uint64(len(hosts))]
		reasons := b.reasonList()
		home.Reason = reasons[seededSample(b.Seed, "basement-reason", 0)%uint64(len(reasons))].ID

		home.Outside = b.homeOf(home.Host).Outside
	}
	mark := func(tile byte, at CellPosition) {
		switch tile {
		case 'B':
			home.Entry = at
			fallthrough
		case 'b':
			b.Entities[prefix+"bed"] = SpatialEntity{Name: style.bedName, Kind: Bed, Placement: Placement{Cell: at}}
		case 'e':
			home.Entry = at
		case 'c':
			b.Entities[prefix+style.store] = SpatialEntity{Name: style.storeName, Kind: Container, Placement: Placement{Cell: at}}
		case 'd':
			b.Entities[prefix+style.store2] = SpatialEntity{Name: style.name2, Kind: Container, Placement: Placement{Cell: at}}
		}
	}
	home.Cells = planCells(style.plan, home.FloorID, mark)
	b.Home = home
	b.addUpstairs(home, mark) // The bedroom, in a house (upstairs.go); checked with the home (validUpstairs).
}

// goHome takes one step of the owner's way home: a walk to the home's
// entrance, opening any door on the way, then in.
func (b *Town) goHome(actorID string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	home := b.homeOf(actorID)
	if home == nil {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-no-home-here", "You have no home to go to here.")
	}
	if b.homeDown(home) {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-ruin-in", "There's only rubble there now. The shelter has a bed for you.")
	}
	at := actor.Placement.Cell
	if b.atHome(at) {
		return spatialEffect{}, b.actionFail("already_in_state", "fail-already-home", "You are already home.")
	}
	if bz := b.businessAt(at); bz != nil && bz.FloorID != b.FloorID {
		return b.goOut(actorID, actor) // Out of the shop first: a route keeps to one floor (long_wait.go).
	}
	if at != home.Outside {
		arrived := func(c CellPosition) bool { return c == home.Outside }
		next, dir, ok := b.routeStep(at, arrived)
		if !ok {
			return spatialEffect{}, b.actionFail("route_blocked", "fail-route-home", "You can't find your way home from here.")
		}
		homeWalk := b.headHomeWalkingMessage()
		return b.walkTowards(actorID, actor, next, dir, homeWalk, homeWalk, false)
	}
	actor.Placement.Cell, actor.HiddenBehind, actor.Seated, actor.GoingOut = home.Entry, "", false, false
	return spatialEffect{kind: "actor_went_home", payload: EventPayload{Destination: home.Entry},
		message: b.homeEnterMessage(home), entityID: actorID, entity: actor}, nil
}

// goOut takes the owner from their home back out onto the street.
func (b *Town) goOut(actorID string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	home := b.homeAt(actor.Placement.Cell)
	if bz := b.businessAt(actor.Placement.Cell); bz != nil {
		if actor.Placement.Cell.FloorID != bz.FloorID { // Upstairs at an inn: down first (night_rooms.go).
			if _, dir, ok := b.routeStep(actor.Placement.Cell, func(c CellPosition) bool { return c.FloorID == bz.FloorID }); ok {
				return b.move(actorID, actor, dir)
			}
		}
		actor.Placement.Cell, actor.HiddenBehind, actor.Seated = bz.Outside, "", false
		return spatialEffect{kind: "actor_went_out", payload: EventPayload{Destination: bz.Outside, Target: b.placeLeft(bz.FloorID)},
			message: b.goOutTo(bz.Outside), entityID: actorID, entity: actor}, nil
	}
	if home == nil {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-cant-go-out-from-here", "You aren't inside anywhere you can go out from.")
	}
	if at := actor.Placement.Cell; at.FloorID != home.Entry.FloorID { // Upstairs: down to the door first (upstairs.go).
		if _, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c.FloorID == home.Entry.FloorID }); ok {
			actor.GoingOut = true
			return b.move(actorID, actor, dir)
		}
	}
	actor.GoingOut = false
	actor.Placement.Cell, actor.HiddenBehind, actor.Seated = home.Outside, "", false
	return spatialEffect{kind: "actor_went_out", payload: EventPayload{Destination: home.Outside, Target: b.placeLeft(home.FloorID)},
		message: b.homeExitMessage(home), entityID: actorID, entity: actor}, nil
}

func (b *Town) validHome() error {
	h := b.Home
	if h == nil {
		if b.playerHome() != "" {
			return fmt.Errorf("missing player home")
		}
		return nil
	}
	prefix := url.PathEscape(b.WorldID) + "/"
	if h.Kind == "" || h.Kind != b.playerHome() || h.Owner != prefix+"player" && !b.livedBefore(h.Owner) || b.Entities[h.Owner].Kind != Actor ||
		h.FloorID != prefix+h.Kind || h.FloorID == b.FloorID {
		return fmt.Errorf("invalid home")
	}
	if homeStyles[h.Kind].hosted {
		hostHome := b.homeOf(h.Host)
		known := hostHome != nil && hostHome != h && hostHome.Outside == h.Outside && !b.isChild(h.Host) && b.townsperson(h.Host)

		if !known || b.Entities[h.Host].Kind != Actor || !slices.ContainsFunc(b.reasonList(), func(r HardLuck) bool { return r.ID == h.Reason }) {
			return fmt.Errorf("invalid host for the home")
		}
	} else if h.Host != "" || h.Reason != "" {
		return fmt.Errorf("invalid host for the home")
	}
	outsideSpace := b.StreetID
	if b.homeStyle().underWorkplace {
		outsideSpace = b.InteriorID
	}
	for _, row := range h.Cells {
		for _, cell := range row {
			if cell.SpaceID != h.FloorID {
				return fmt.Errorf("invalid home floor plan")
			}
		}
	}
	if err := b.validUpstairs(h); err != nil { // upstairs.go
		return err
	}
	if !b.isFloorCell(h.Entry) || !b.atHome(h.Entry) || !b.isFloorCell(h.Outside) || b.atHome(h.Outside) || b.cellAt(h.Outside).SpaceID != outsideSpace {
		return fmt.Errorf("invalid way into the home")
	}
	return nil
}

// Sleeping (owner request, 30 November 2026). Each home has a bed: a bed in
// the house and the apartment, a mattress in the van and a cot in the
// basement. Its owner can sleep in it, beside it at home. Sleep is a long
// action of eight hours on town time, or a single turn on the 24-turn day.
// Lying down does everything resting does, and the owner wakes when the time
// is up, or sooner if someone speaks to them.
const (
	sleepMessage = "You lie down and go to sleep."
	wakeMessage  = "You wake up."
)

func (b *Town) sleep(actorID string, actor SpatialEntity, nap bool) (spatialEffect, *actionFailure) {
	bed, mat := b.Entities[url.PathEscape(b.WorldID)+"/bed"], false
	if bz, r, ok := b.nightRoom(actorID); ok && b.businessAt(actor.Placement.Cell) == bz {
		bed = b.Entities[roomBedID(bz, r.Room)] // The room they've taken for the night (night_rooms.go).
	} else if b.atShelter(actorID) && (!b.isChild(actorID) || b.homeRuined(actorID)) {
		spot, ok := b.shelterSpot(actorID) // shelter.go
		bed.Placement.Cell, mat = spot, !ok
		if next, dir, ok := b.routeStep(actor.Placement.Cell, func(c CellPosition) bool { return c == spot }); ok && actor.Placement.Cell != spot {
			bedWalk := b.headToBedMessage()
			return b.walkTowards(actorID, actor, next, dir, bedWalk, bedWalk, false)
		}
	} else if h := b.ownHome(); (len(b.Lives) > 0 || h != b.Home) && actorID == b.playerID() && h != nil && b.homeAt(actor.Placement.Cell) == h {
		bed = b.livedBed(actor.Placement.Cell) // carry_on.go
	} else if b.Home == nil || b.Home.Owner != actorID || !b.atHome(actor.Placement.Cell) {
		if z := b.publicPlace(shelterKind); z != nil {
			name := b.kindOf(z).Name
			return spatialEffect{}, b.namedActionFail("action_unavailable", "fail-sleep-or-shelter", "You can sleep in your own bed at home, or in a free one at the "+name+".", map[string]string{"place": name})
		}
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-sleep-only-home", "You can only sleep in your own bed, at home.")
	}
	if !inReach(actor.Placement.Cell, bed.Placement.Cell) {
		// At home, going to sleep walks you to your bed first, in whichever room (readable.go).
		next, dir, ok := b.routeStep(actor.Placement.Cell, func(c CellPosition) bool { return inReach(c, bed.Placement.Cell) })
		if ok {
			bedWalk := b.headToBedMessage()
			return b.walkTowards(actorID, actor, next, dir, bedWalk, bedWalk, false)
		}
	}
	if !inReach(actor.Placement.Cell, bed.Placement.Cell) {
		return spatialEffect{}, b.namedActionFail("action_unavailable", "fail-walk-to-bed", "Walk to the "+bed.Name+" first.", map[string]string{"name": bed.Name})
	}
	if nap {
		b.layDown(&actor, b.now) // A nap isn't a night: the day goes on (sleep_length.go).
	} else {
		b.lieDown(actorID, &actor, b.now) // Before resting clears the day (sleep_quality.go).
	}
	recovery := EventPayload{
		ReliefStarted:     actor.Fatigue == fatigueLimit,
		EndurancePractice: b.restLegs(&actor),
	}
	actor.Fatigue, actor.Strides, actor.Seated, actor.SeekingRestSpot, actor.HiddenBehind = 0, 0, false, false, ""
	actor.Asleep = b.nightOn() // Asleep, as anyone is (night.go).
	if nap {
		return spatialEffect{kind: "actor_napped", payload: recovery, message: b.napBeginMessage(), entityID: actorID, entity: actor}, nil
	}
	actor.restSocially() // A night's sleep clears the strain of people.
	message := b.sleepBeginMessage()
	if mat {
		message = b.phrase("shelter-mat", "Every bed is taken, so a mat is unrolled for you by the wall.") + " " + message
	}
	return spatialEffect{kind: "actor_slept", payload: recovery, message: message, entityID: actorID, entity: actor}, nil
}

func (b *Town) validBed() error {
	prefix := url.PathEscape(b.WorldID) + "/"
	bed, ok := b.Entities[prefix+"bed"]
	if !ok {
		return nil
	}
	if b.Home == nil || bed.Kind != Bed || bed.Placement.HolderID != "" || !b.atHome(bed.Placement.Cell) || !b.isFloorCell(bed.Placement.Cell) ||
		bed.Name != homeStyles[b.Home.Kind].bedName {
		return fmt.Errorf("invalid bed")
	}
	return nil
}
