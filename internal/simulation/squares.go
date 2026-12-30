// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Squares is what a character sees, square by square, for a client that
// draws the town rather than writing it out (the art agent's tile view,
// docs/plans/tile-view.md; 11 December 2026). It's made in the same pass
// as the observation's text, so it holds exactly what the character can
// see and nothing more: out of sight is only “not in sight”, a closed
// container keeps its contents to itself, and someone crouching unseen
// behind cover isn't there.
//
// Kinds and states are stable words for a client to key its art on, taken
// from the world, never from the wording or the text map's symbols, so a
// change of either leaves the tiles alone. Names are as the character
// knows them. A pack's new things arrive with a general kind, such as
// item, so a client can always draw them.
type SquareView struct {
	Floor   string             `json:"floor"`
	Place   string             `json:"place,omitempty"` // The kind of place the character is in: a Place word, or a business's kind.
	You     CellPosition       `json:"you"`
	Squares [][]ObservedSquare `json:"squares"` // Rows, north to south; squares west to east.
	Carried []ObservedThing    `json:"carried,omitempty"`
	Beyond  []BeyondBuilding   `json:"beyond,omitempty"` // Out of doors, buildings past the edge of these squares (building_fronts.go).
	// Out of doors, what the town plainly is to anyone standing in it, for a
	// client that draws its houses and its trees to suit.
	Setting string `json:"setting,omitempty"`
	Climate string `json:"climate,omitempty"`
	Season  string `json:"season,omitempty"`
}

// ObservedSquare is one square of the character's floor.
type ObservedSquare struct {
	InSight  bool              `json:"in_sight"`
	Ground   string            `json:"ground,omitempty"` // GroundWall or GroundFloor, when in sight.
	Things   []ObservedThing   `json:"things,omitempty"`
	WayOut   bool              `json:"way_out,omitempty"`   // Indoors, the square by the door you came in at: going out leaves from here.
	YourDoor bool              `json:"your_door,omitempty"` // Out of doors, your own front door, drawn in its own colour (owner, 22 December 2026).
	Building *ObservedBuilding `json:"building,omitempty"`  // Out of doors, a house or shop behind a front door in sight (building_fronts.go).
}

// ObservedThing is one thing the character sees on a square.
type ObservedThing struct {
	Ref    string `json:"ref"`
	Name   string `json:"name"`
	Kind   string `json:"kind"`             // The world's kind: actor, door, container, item, planter, bed, telephone, bench.
	Detail string `json:"detail,omitempty"` // More particular, where it can be seen: food, an egg, or the player.
	State  string `json:"state,omitempty"`  // One of the State words below.
	In     string `json:"in,omitempty"`     // The container or person it's in or held by.
	Look   string `json:"look,omitempty"`   // What a fixed thing is, in a plain word: toilet, seat, cupboard (thing_looks.go).
}

// The ground of a square in sight.
const (
	GroundWall  = "wall"
	GroundFloor = "floor"
)

// The stable states a thing can be seen in.
const (
	StateOpen       = "open"
	StateClosed     = "closed"
	StateStanding   = "standing"
	StateDown       = "down"
	StateSitting    = "sitting"
	StateAtTable    = "at_table"
	StateCrouching  = "crouching"
	StateAsleep     = "asleep"
	StateLyingStill = "lying_still"
	StateLaidOut    = "laid_out"
	StateWorking    = "working"
	StateCutOff     = "disconnected"
)

// The more particular things a client may draw apart.
const (
	DetailYou   = "you"
	DetailFood  = "food"
	DetailEgg   = "egg"
	DetailGate  = "gate"  // The graveyard's gate (graveyard.go).
	DetailGrave = "grave" // A grave in the graveyard (funeral.go).
)

// A place indoors that is neither a home nor a business, such as the workplace
// of a small test town. The street and a home are PlaceStreet and PlaceHome
// (mystery.go).
const PlaceInside = "inside"

// Squares is what this character sees, square by square.
func (c *Coordinator) Squares(actorID string) (SquareView, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.town.Squares(c.scope, actorID)
}

// Squares is what this character sees in the town, square by square.
func (b *Town) Squares(scope Scope, actorID string) (SquareView, error) {
	var seen SquareView
	if _, err := b.observeInto(scope, actorID, nil, &seen); err != nil {
		return SquareView{}, err
	}
	me := b.Entities[actorID] // The character, on their own square.
	here := &seen.Squares[seen.You.Y][seen.You.X]
	here.Things = append([]ObservedThing{{Ref: actorID, Name: me.Name, Kind: string(Actor), Detail: DetailYou, State: b.seenState(actorID, me)}}, here.Things...)
	if held, ok := b.heldBug(actorID, me); ok {
		here.Things = append([]ObservedThing{here.Things[0], held}, here.Things[1:]...)
	}
	seen.Place = b.placeKind(me.Placement.Cell)
	if seen.Place == PlaceStreet && b.MinuteClock {
		seen.Setting, seen.Climate, seen.Season = b.Setting, b.climate(), b.season(townDay(b.now)-1)
	}
	return seen, nil
}

// placeKind is the kind of place a square is in, as a client may draw it:
// the street, a home, or a business by its kind, the graveyard included.
func (b *Town) placeKind(at CellPosition) string {
	switch {
	case b.inPlace(at, b.StreetID):
		return PlaceStreet
	case b.homeOn(at.FloorID) != nil, b.Home != nil && b.Home.FloorID == at.FloorID:
		return PlaceHome
	}
	if bz := b.businessOn(at.FloorID); bz != nil {
		return bz.Kind
	}
	return PlaceInside
}

// groundOf lays out the character's floor: walls and floor in sight, and
// the rest unknown.
func (v *SquareView) groundOf(b *Town, actorID string, at CellPosition, visible [][]bool) {
	if v == nil {
		return
	}
	v.Floor, v.You = at.FloorID, at
	v.Squares = make([][]ObservedSquare, len(visible))
	grid := b.grid(at.FloorID)
	for y := range visible {
		v.Squares[y] = make([]ObservedSquare, len(visible[y]))
		for x, seen := range visible[y] {
			if !seen || y >= len(grid) || x >= len(grid[y]) {
				continue
			}
			v.Squares[y][x] = ObservedSquare{InSight: true, Ground: GroundFloor}
			if grid[y][x].Wall {
				v.Squares[y][x].Ground = GroundWall
			}
		}
	}
	if way, ok := b.wayOut(at); ok && way.Y < len(v.Squares) && way.X < len(v.Squares[way.Y]) && v.Squares[way.Y][way.X].InSight {
		v.Squares[way.Y][way.X].WayOut = true
	}
	if h := b.homeOf(actorID); h != nil && h.Door != "" {
		if door := b.Entities[h.Door].Placement.Cell; door.FloorID == at.FloorID && door.Y < len(v.Squares) && door.X < len(v.Squares[door.Y]) && v.Squares[door.Y][door.X].InSight {
			v.Squares[door.Y][door.X].YourDoor = true
		}
	}
	v.addBuildings(b, actorID, at) // building_fronts.go
}

// wayOut is where the door out of an indoor place is, as the map shows it:
// the square someone arrives at inside (owner, 22 December 2026: "i dont see
// the door way to go outside"). Going out leaves from anywhere inside.
func (b *Town) wayOut(at CellPosition) (CellPosition, bool) {
	if bz := b.businessOn(at.FloorID); bz != nil && bz.Entry.FloorID == at.FloorID {
		return bz.Entry, true
	}
	if h := b.homeAt(at); h != nil && h.Entry.FloorID == at.FloorID { // As going out finds it (home.go).
		return h.Entry, true
	}
	return CellPosition{}, false
}

// add puts one thing the character sees on its square, or among what they carry.
func (v *SquareView) add(b *Town, actorID, id string, e SpatialEntity, at CellPosition) {
	if v == nil {
		return
	}
	thing := ObservedThing{Ref: id, Name: e.Name, Kind: string(e.Kind), State: b.seenState(id, e), In: e.Placement.HolderID}
	if !e.Portable && e.Kind != Actor {
		thing.Look = fixedLook(id)
	}
	if e.Kind == Item && e.Egg == "" {
		thing.Look = itemLook(e.Name) // A loaf, a book, a hat (thing_looks.go).
	}
	if e.Kind == Item && e.wareName() == "bug jar" {
		thing.Look = b.jarLook(e.Placement.HolderID)
	}
	switch {
	case e.Egg != "":
		thing.Detail = DetailEgg
	case e.Food:
		thing.Detail = DetailFood
	case b.isGrave(id):
		thing.Detail = DetailGrave
	case e.Kind == Door:
		if g := b.graveyard(); g != nil && g.Door == id {
			thing.Detail = DetailGate
		}
	}
	if e.Placement.HolderID == actorID {
		v.Carried = append(v.Carried, thing)
		return
	}
	if at.Y < len(v.Squares) && at.X < len(v.Squares[at.Y]) {
		v.Squares[at.Y][at.X].Things = append(v.Squares[at.Y][at.X].Things, thing)
		if held, ok := b.heldBug(id, e); ok {
			v.Squares[at.Y][at.X].Things = append(v.Squares[at.Y][at.X].Things, held)
		}
	}
}

// A caught bug can be seen in its jar, or held in the hand or the net
// (bug_catches.go): the map draws the jar with the bug in it, or the bug
// beside whoever holds it.
func (b *Town) jarLook(holder string) string {
	if c := b.Entities[holder].Collecting; holder != "" && c != nil && c.Caught != "" && c.InJar {
		return "jar-full"
	}
	return "jar"
}

func (b *Town) heldBug(id string, e SpatialEntity) (ObservedThing, bool) {
	if e.Kind != Actor || e.Collecting == nil || e.Collecting.Caught == "" || e.Collecting.InJar {
		return ObservedThing{}, false
	}
	return ObservedThing{Ref: id + "/catch", Name: "a caught bug", Kind: "bug", Look: "held", In: id}, true
}

// seenState is the state a thing is seen in, as a stable word.
func (b *Town) seenState(id string, e SpatialEntity) string {
	switch e.Kind {
	case Door, Container:
		if e.Open {
			return StateOpen
		}
		return StateClosed
	case Planter:
		return string(e.Growth.condition(true))
	case Telephone:
		if e.Disconnected {
			return StateCutOff
		}
		return StateWorking
	case Actor:
		switch {
		case e.Dead && b.deadLaidOut(id):
			return StateLaidOut // laying_out.go
		case e.Dead:
			return StateLyingStill
		case e.down():
			return StateDown
		case e.Asleep && b.nightOn():
			return StateAsleep
		case e.HiddenBehind != "":
			return StateCrouching
		case b.atTheTable(e):
			return StateAtTable
		case e.Seated:
			return StateSitting
		}
		return StateStanding
	}
	return ""
}

// validSquareView is for tests: every thing sits on a square in sight.
func (v SquareView) validSquareView() error {
	for y, row := range v.Squares {
		for x, sq := range row {
			if len(sq.Things) > 0 && !sq.InSight {
				return fmt.Errorf("things on an unseen square at %d,%d", x, y)
			}
		}
	}
	return nil
}
