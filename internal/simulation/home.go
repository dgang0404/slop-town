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
const (
	apartmentHome = "apartment"
	vanHome       = "van"
	goHomeMessage = "You head home to your apartment."
	goOutMessage  = "You go out onto the street."
)

// homeStyle is what makes one kind of home different from another.
type homeStyle struct {
	plan             [bakeryHeight]string
	store, storeName string // The container kept at home.
	place            PerceptionKind
	goHome, goOut    string
}

// homeStyles are the kinds of home, each a small floor plan with walls all
// round it. Rows run north to south. “e” is where the owner arrives and “c”
// is the place's container.
var homeStyles = map[string]homeStyle{
	apartmentHome: {
		plan:  [bakeryHeight]string{"#####", "#e..#", "#..c#", "#####"},
		store: "cupboard", storeName: "cupboard", place: InApartment, goHome: goHomeMessage, goOut: goOutMessage,
	},
	vanHome: {
		plan:  [bakeryHeight]string{"#####", "#####", "#ec##", "#####"},
		store: "storage-box", storeName: "storage box", place: InVan,
		goHome: "You climb into your van.", goOut: "You climb out onto the street.",
	},
}

// homeFor is the kind of home a level gives the player, if any yet.
func homeFor(difficulty string) string {
	switch difficulty {
	case "":
		return apartmentHome
	case Hard:
		return vanHome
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
	Outside CellPosition // Where on the street they come out.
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
	home := &Home{Kind: kind, Owner: prefix + "player", FloorID: prefix + kind,
		Outside: b.Entities[prefix+"player"].Placement.Cell}
	for y, line := range style.plan {
		for x, tile := range line {
			home.Cells[y][x] = BakeryCell{SpaceID: home.FloorID, Wall: tile == '#'}
			at := CellPosition{FloorID: home.FloorID, X: x, Y: y}
			switch tile {
			case 'e':
				home.Entry = at
			case 'c':
				b.Entities[prefix+style.store] = SpatialEntity{Name: style.storeName, Kind: Container, Placement: Placement{Cell: at}}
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
	if b.cellAt(at).SpaceID != b.StreetID {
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
	for _, row := range h.Cells {
		for _, cell := range row {
			if cell.SpaceID != h.FloorID {
				return fmt.Errorf("invalid home floor plan")
			}
		}
	}
	if !b.isFloorCell(h.Entry) || !b.atHome(h.Entry) || !b.isFloorCell(h.Outside) || b.cellAt(h.Outside).SpaceID != b.StreetID {
		return fmt.Errorf("invalid way into the home")
	}
	return nil
}
