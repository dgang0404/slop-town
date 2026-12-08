// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// Looking around a room (docs/plans/depth.md, item 7, the rest of searching
// over time). From lookAroundVersion anyone can search: look around the room
// they're in for a moment. Each furnishing in sight, in good light and in the
// same room, with a smaller detail they haven't found yet, may give it up:
// a seeded chance out of 32 equal to their noticing (twice their perception),
// a little less than looking closer at one thing (out of 24). It is never
// certain. What they find they keep, as with a closer look, and searching is
// perception practice. The same rule holds for everyone.
const lookAroundVersion = 204

// ActionSearch looks around the room for smaller details.
const ActionSearch ActionKind = "search"

const searchOutOf = 32

var lookAroundPhraseIDs = []string{"search-moment", "search-nothing", "search-found"}

// search is what looking around finds for this person now.
func (b *Town) search(view Observation, actor SpatialEntity) (spatialEffect, *actionFailure) {
	if b.ContentVersion < lookAroundVersion {
		return spatialEffect{}, b.actionUnavailable("fail-search-unavailable", "Searching is unavailable here.")
	}
	observer := view.ObserverID
	here := b.spaceAt(actor.Placement.Cell)
	var lines []string
	for _, target := range view.Targets {
		e := b.Entities[target.Ref]
		if e.SubtleDetail == "" || e.Placement.HolderID != "" || slices.Contains(actor.Noticed, target.Ref) ||
			b.spaceAt(e.Placement.Cell) != here || b.dimAt(e.Placement.Cell) {
			continue
		}
		if int(seededSample(b.Seed, "look-around/"+observer+"/"+target.Ref, uint64(b.now))%searchOutOf) >= b.noticing(observer) {
			continue
		}
		actor.Noticed = append(slices.Clip(actor.Noticed), target.Ref)
		lines = append(lines, b.fillPhrase("search-found", "By the "+e.Name+", you notice "+e.SubtleDetail+".",
			map[string]string{"name": e.Name, "detail": e.SubtleDetail}))
	}
	message := b.phrase("search-moment", "You look around the room for a while.")
	if len(lines) == 0 {
		message += " " + b.phrase("search-nothing", "Nothing new catches your eye.")
	}
	for _, line := range lines {
		message += "\n" + line
	}
	return spatialEffect{kind: "room_searched", message: message, entityID: observer, entity: actor}, nil
}

// spaceAt is the room or space a floor cell belongs to.
func (b *Town) spaceAt(cell CellPosition) string {
	if !b.isFloorCell(cell) {
		return ""
	}
	return b.grid(cell.FloorID)[cell.Y][cell.X].SpaceID
}
