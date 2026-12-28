// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "errors"

// sight answers who a character can see without building their whole scene.
// Witnesses, overhearers and residents deciding whether to talk ask this many
// times a turn; building the scene's text each time was most of a turn's cost.
// It follows exactly the same rules as observe: the same floor, a clear line
// past walls and closed doors, cover on either side, and what is visible
// inside containers.
type sight struct {
	b       *Town
	actorID string
	at      CellPosition
	opaque  cellMask
}

// sightOf prepares an actor's line of sight. It fails exactly when Observe would.
func (b *Town) sightOf(scope Scope, actorID string) (sight, error) {
	if b == nil || !scope.Valid() || scope.WorldID != b.WorldID {
		return sight{}, errors.New("there is no spatial scene")
	}
	actor := b.Entities[actorID]
	at := actor.Placement.Cell
	if actor.Kind != Actor || actor.Placement.HolderID != "" || !b.isFloorCell(at) {
		return sight{}, errors.New("invalid observing character")
	}
	return sight{b: b, actorID: actorID, at: at, opaque: b.withCover(b.opaqueCells(at.FloorID), actor.HiddenBehind)}, nil
}

// hasTarget reports whether the actor can see this entity, as their scene would list it.
func (s sight) hasTarget(id string) bool {
	b := s.b
	if id == s.actorID || b.Entities[s.actorID].Asleep {
		return false // Asleep, nobody sees anything (night.go).
	}
	if _, ok := b.Entities[id]; !ok {
		return false
	}
	pos, err := b.PositionOf(id)
	if err != nil || pos.FloorID != s.at.FloorID || !s.opaque.canSee(s.at.X, s.at.Y, pos.X, pos.Y) || !b.contentsVisible(id, s.actorID) {
		return false
	}
	if b.Entities[id].Kind == Actor && b.overTheWall(s.actorID, id) {
		return false // building_extras.go
	}
	if cover := b.Entities[id].HiddenBehind; cover != "" {
		hidden := b.withCover(s.opaque, cover)
		if !hidden.canSee(s.at.X, s.at.Y, pos.X, pos.Y) && !b.spotsHidden(s.actorID, s.at, pos) {
			return false
		}
	}
	return true
}
