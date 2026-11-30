// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
)

// A place to live (docs/plans/difficulty.md, owner decision of 30 November
// 2026). Each level gives the player somewhere of their own: a house on easy,
// an apartment on medium, a van on hard and a basement from super hard. The
// apartment comes first.
//
// A home is its own small floor plan, apart from the street and the bakery.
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
// From super hard up the player stays in the baker's basement, under the
// bakery. It is reached from inside the bakery rather than the street, so the
// bakery door has to be open to get home, and going out comes up the stairs
// into the shop. The basement is dim. The baker is its host, but the player
// is the one who lives there.
const (
	apartmentHome = "apartment"
	vanHome       = "van"
	basementHome  = "basement"
	houseHome     = "house"
	goHomeMessage = "You head home to your apartment."
	goOutMessage  = "You go out onto the street."
)

// homeStyle is what makes one kind of home different from another.
type homeStyle struct {
	plan             [bakeryHeight]string
	store, storeName string // The container kept at home, on the “c” tile.
	store2, name2    string // A second container, on the “d” tile, for a bigger home.
	bedName          string // The bed, on the “b” tile, or on the arrival square for “B”.
	place            PerceptionKind
	goHome, goOut    string
	host             string // The resident whose place it is, if not the player's own.
	underBakery      bool   // Reached from inside the bakery, not the street.
	dim              bool   // Daylight doesn't reach it.
}

// homeStyles are the kinds of home, each a small floor plan with walls all
// round it. Rows run north to south. “e” is where the owner arrives and “c”
// is the place's container.
var homeStyles = map[string]homeStyle{
	houseHome: {
		plan:  [bakeryHeight]string{"e...c", "..#..", "..#.b", "d.#.."},
		store: "wardrobe", storeName: "wardrobe", store2: "pantry", name2: "pantry", bedName: "bed", place: InHouse,
		goHome: "You head home to your house.", goOut: goOutMessage,
	},
	apartmentHome: {
		plan:  [bakeryHeight]string{"#####", "#e.b#", "#..c#", "#####"},
		store: "cupboard", storeName: "cupboard", bedName: "bed", place: InApartment, goHome: goHomeMessage, goOut: goOutMessage,
	},
	vanHome: {
		plan:  [bakeryHeight]string{"#####", "#####", "#Bc##", "#####"},
		store: "storage-box", storeName: "storage box", bedName: "mattress", place: InVan,
		goHome: "You climb into your van.", goOut: "You climb out onto the street.",
	},
	basementHome: {
		plan:  [bakeryHeight]string{"#####", "#e.b#", "#.c.#", "#####"},
		store: "trunk", storeName: "old trunk", bedName: "cot", place: InBasement,
		goHome: "You go down to the basement.", goOut: "You climb the stairs into the bakery.",
		host: "baker", underBakery: true, dim: true,
	},
}

// homeFor is the kind of home a level gives the player, if any yet.
func homeFor(difficulty string) string {
	switch difficulty {
	case Easy:
		return houseHome
	case "":
		return apartmentHome
	case Hard:
		return vanHome
	case SuperHard, SuperHard50, SuperHard40, SuperHard30:
		return basementHome
	}
	return ""
}

// Home is one person's place to live, on a floor of its own.
type Home struct {
	Kind    string // What sort of home it is: “apartment” for now.
	Owner   string // Whose home it is.
	FloorID string // The home's own floor plan.
	Cells   [bakeryHeight][bakeryWidth]BakeryCell
	Entry   CellPosition // Where the owner arrives when they go home.
	Outside CellPosition // Where they come out: on the street, or inside the bakery for a basement.
	Host    string       `json:",omitempty"` // The resident whose place it is, for a basement.
}

// homeOutside is where the owner comes out of this kind of home: the spot
// where they started on the street, or just inside the bakery door.
func (b *Bakery) homeOutside(style homeStyle) CellPosition {
	prefix := url.PathEscape(b.WorldID) + "/"
	if style.underBakery {
		inside := b.Entities[prefix+"door"].Placement.Cell
		inside.X++
		return inside
	}
	return b.Entities[prefix+"player"].Placement.Cell
}

// grid is the floor plan a floor ID names, or nil.
func (b *Bakery) grid(floor string) *[bakeryHeight][bakeryWidth]BakeryCell {
	switch {
	case floor == b.FloorID:
		return &b.Cells
	case b.Home != nil && floor == b.Home.FloorID:
		return &b.Home.Cells
	}
	return nil
}

// cellAt is the cell at this position on whichever floor it is on.
func (b *Bakery) cellAt(cell CellPosition) BakeryCell {
	if g := b.grid(cell.FloorID); g != nil && cell.X >= 0 && cell.X < bakeryWidth && cell.Y >= 0 && cell.Y < bakeryHeight {
		return g[cell.Y][cell.X]
	}
	return BakeryCell{}
}

func (b *Bakery) atHome(cell CellPosition) bool {
	return b.Home != nil && cell.FloorID == b.Home.FloorID
}

// homePlace is how being inside the home reads.
func (b *Bakery) homePlace() PerceptionKind { return homeStyles[b.Home.Kind].place }

// addHome gives the player the home their level comes with.
func (b *Bakery) addHome() {
	kind := homeFor(b.Difficulty)
	if kind == "" || b.ContentVersion < relationshipContentVersion {
		return
	}
	style := homeStyles[kind]
	prefix := url.PathEscape(b.WorldID) + "/"
	home := &Home{Kind: kind, Owner: prefix + "player", FloorID: prefix + kind, Outside: b.homeOutside(style)}
	if style.host != "" {
		home.Host = prefix + style.host
	}
	for y, line := range style.plan {
		for x, tile := range line {
			home.Cells[y][x] = BakeryCell{SpaceID: home.FloorID, Wall: tile == '#'}
			at := CellPosition{FloorID: home.FloorID, X: x, Y: y}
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
	}
	b.Home = home
}

// goHome takes the owner from the street into their home.
func (b *Bakery) goHome(actorID string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	if b.Home == nil || b.Home.Owner != actorID {
		return spatialEffect{}, &actionFailure{"action_unavailable", "You have no home to go to here."}
	}
	at := actor.Placement.Cell
	if b.atHome(at) {
		return spatialEffect{}, &actionFailure{"already_in_state", "You are already home."}
	}
	if homeStyles[b.Home.Kind].underBakery {
		if b.cellAt(at).SpaceID != b.InteriorID || at == b.Entities[b.streetDoorID()].Placement.Cell {
			return spatialEffect{}, &actionFailure{"action_unavailable", "The basement is under the bakery. Go inside first."}
		}
	} else if b.cellAt(at).SpaceID != b.StreetID {
		return spatialEffect{}, &actionFailure{"action_unavailable", "Go out to the street first."}
	}
	actor.Placement.Cell, actor.HiddenBehind, actor.Seated = b.Home.Entry, "", false
	return spatialEffect{kind: "actor_went_home", payload: EventPayload{Destination: b.Home.Entry},
		message: homeStyles[b.Home.Kind].goHome, entityID: actorID, entity: actor}, nil
}

// goOut takes the owner from their home back out onto the street.
func (b *Bakery) goOut(actorID string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	if b.Home == nil || !b.atHome(actor.Placement.Cell) {
		return spatialEffect{}, &actionFailure{"action_unavailable", "You aren't inside anywhere you can go out from."}
	}
	actor.Placement.Cell, actor.HiddenBehind, actor.Seated = b.Home.Outside, "", false
	return spatialEffect{kind: "actor_went_out", payload: EventPayload{Destination: b.Home.Outside},
		message: homeStyles[b.Home.Kind].goOut, entityID: actorID, entity: actor}, nil
}

func (b *Bakery) validHome() error {
	h := b.Home
	if h == nil {
		return nil
	}
	prefix := url.PathEscape(b.WorldID) + "/"
	if h.Kind == "" || h.Kind != homeFor(b.Difficulty) || h.Owner != prefix+"player" || b.Entities[h.Owner].Kind != Actor ||
		h.FloorID != prefix+h.Kind || h.FloorID == b.FloorID {
		return fmt.Errorf("invalid home")
	}
	style := homeStyles[h.Kind]
	if (style.host == "" && h.Host != "") || (style.host != "" && (h.Host != prefix+style.host || b.Entities[h.Host].Kind != Actor)) {
		return fmt.Errorf("invalid host for the home")
	}
	outsideSpace := b.StreetID
	if style.underBakery {
		outsideSpace = b.InteriorID
	}
	for _, row := range h.Cells {
		for _, cell := range row {
			if cell.SpaceID != h.FloorID {
				return fmt.Errorf("invalid home floor plan")
			}
		}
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

func (b *Bakery) sleep(actorID string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	if b.Home == nil || b.Home.Owner != actorID || !b.atHome(actor.Placement.Cell) {
		return spatialEffect{}, &actionFailure{"action_unavailable", "You can only sleep in your own bed, at home."}
	}
	bed := b.Entities[url.PathEscape(b.WorldID)+"/bed"]
	if !inReach(actor.Placement.Cell, bed.Placement.Cell) {
		return spatialEffect{}, &actionFailure{"action_unavailable", "Walk to the " + bed.Name + " first."}
	}
	recovery := EventPayload{
		ReliefStarted:     b.ContentVersion >= emotionContentVersion && actor.Fatigue == fatigueLimit,
		EndurancePractice: actor.recoverEndurance(),
	}
	actor.Fatigue, actor.Strides, actor.Seated, actor.SeekingRestSpot, actor.HiddenBehind = 0, 0, false, false, ""
	return spatialEffect{kind: "actor_slept", payload: recovery, message: sleepMessage, entityID: actorID, entity: actor}, nil
}

func (b *Bakery) validBed() error {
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
