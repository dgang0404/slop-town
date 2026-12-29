// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// Looking around a room (docs/plans/depth.md, item 7, the rest of searching
// over time). In a sized town, anyone can search: look around the room
// they're in for a moment. Each furnishing in sight, in good light and in the
// same room, with a smaller detail they haven't found yet, may give it up:
// a seeded chance out of 32 equal to their noticing (twice their perception),
// a little less than looking closer at one thing (out of 24). It is never
// certain. What they find they keep, as with a closer look, and searching is
// perception practice. The same rule holds for everyone.

// ActionSearch looks around the room for smaller details.
const ActionSearch ActionKind = "search"

const searchHarder = 2 // From across the room, against a close look.

var lookAroundPhraseIDs = []string{"search-moment", "search-moment-out", "search-nothing", "search-found"}

// search is what looking around finds for this person now.
func (b *Town) search(view Observation, actor SpatialEntity) (spatialEffect, *actionFailure) {
	observer := view.ObserverID
	here := b.spaceAt(actor.Placement.Cell)
	var lines []string
	for _, target := range view.Targets {
		e := b.Entities[target.Ref]
		if e.SubtleDetail == "" || e.Placement.HolderID != "" || slices.Contains(actor.Noticed, target.Ref) ||
			b.spaceAt(e.Placement.Cell) != here || b.dimAt(e.Placement.Cell) {
			continue
		}
		if !b.check("look-around/"+observer+"/"+target.Ref, uint64(b.now), b.rangeFor("hides/"+target.Ref, 10, 16)+searchHarder, b.eye(observer)) {
			continue
		}
		actor.Noticed = append(slices.Clip(actor.Noticed), target.Ref)
		lines = append(lines, b.fillPhrase("search-found", "By the "+e.Name+", you notice "+e.SubtleDetail+".",
			map[string]string{"name": e.Name, "detail": e.SubtleDetail}))
	}
	living, alive := b.searchLiving(view, actor)
	if len(lines) == 0 && !alive && b.check("room/"+observer+"/"+here, uint64(b.now), b.rangeFor("hides/"+here, 10, 16)+searchHarder, b.eye(observer)) {
		if line := b.roomWords(actor.Placement.Cell, true); line != "" {
			lines = append(lines, line)
		}
	}
	message := b.phrase("search-moment", "You look around the room for a while.")
	if b.outdoors(actor.Placement.Cell) {
		message = b.phrase("search-moment-out", "You take a good look around.")
	}
	if len(lines) == 0 && !alive {
		message += " " + b.phrase("search-nothing", "Nothing new catches your eye.")
	}
	for _, line := range lines {
		message += "\n" + line
	}
	if alive {
		living.message = message + "\n" + living.message
		return living, nil
	}
	return spatialEffect{kind: "room_searched", message: message, entityID: observer, entity: actor}, nil
}

// searchLiving is a bug or a wild animal a search happens on out of doors (owner, 28
// December 2026: "search should turn up anything", and looking for one thing has
// better odds of finding it). Looking for bugs, or for wildlife, does without what a
// search takes off.
func (b *Town) searchLiving(view Observation, actor SpatialEntity) (spatialEffect, bool) {
	id := view.ObserverID
	animal := func() (spatialEffect, bool) {
		if !b.canWatchWildlife(id) || b.watching(id, b.now) != nil {
			return spatialEffect{}, false
		}
		found := b.lookForWildlife(id, actor, -wildBugLess)
		return found, found.kind == "wildlife_seen"
	}
	bug := func() (spatialEffect, bool) {
		if len(b.Bugs) == 0 || b.bugPlace(id, view) == "" {
			return spatialEffect{}, false
		}
		found, failure := b.lookForBugsWith(view, actor, -wildBugLess)
		return found, failure == nil && found.payload.Body != ""
	}
	ways := []func() (spatialEffect, bool){animal, bug}
	if seededSample(b.Seed, "search/living/"+id, uint64(b.now))%2 == 1 {
		ways[0], ways[1] = bug, animal
	}
	for _, way := range ways {
		if found, ok := way(); ok {
			return found, true
		}
	}
	return spatialEffect{}, false
}

// spaceAt is the room or space a floor cell belongs to.
func (b *Town) spaceAt(cell CellPosition) string {
	if !b.isFloorCell(cell) {
		return ""
	}
	return b.grid(cell.FloorID)[cell.Y][cell.X].SpaceID
}
