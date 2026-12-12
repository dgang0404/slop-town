// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

var sceneLocationPhraseIDs = []string{
	"scene-carry-line", "scene-inventory-location",
	"visible-location-here", "visible-location-to",
	"examine-container-empty", "examine-container-one", "examine-container-many",
	"examine-item-pinned", "examine-item-in-hand", "examine-item-on-ground", "examine-item-in-holder",
}

func locationBearing(from, to CellPosition) string {
	ns := [...]string{"north", "", "south"}
	ew := [...]string{"west", "", "east"}
	return ns[sign(to.Y-from.Y)+1] + ew[sign(to.X-from.X)+1]
}

func relativeLocation(from, to CellPosition) string {
	if from == to {
		return "here"
	}
	return "to the " + locationBearing(from, to)
}

func (b *Town) relativeLocationPhrase(from, to CellPosition) string {
	if from == to {
		return b.phrase("visible-location-here", "here")
	}
	bearing := locationBearing(from, to)
	fallback := "to the " + bearing
	return b.fillPhrase("visible-location-to", fallback, map[string]string{"bearing": bearing})
}

func (b *Town) sceneCarryLine(name string) string {
	return b.fillPhrase("scene-carry-line", "You carry the "+name+".", map[string]string{"name": name})
}

func (b *Town) sceneInventoryLocation() string {
	return b.phrase("scene-inventory-location", "in your inventory")
}

func (b *Town) examineContainerEmptySuffix() string {
	return b.phrase("examine-container-empty", " with nothing visible inside")
}

func (b *Town) examineContainerOneSuffix(item string) string {
	return b.fillPhrase("examine-container-one", " with "+item+" inside", map[string]string{"item": item})
}

func (b *Town) examineContainerManySuffix(items, last string) string {
	return b.fillPhrase("examine-container-many", " with "+items+" and "+last+" inside", map[string]string{"items": items, "last": last})
}

func (b *Town) examineItemPinnedState() string {
	return b.phrase("examine-item-pinned", "pinned to the workbench")
}

func (b *Town) examineItemInHandState() string {
	return b.phrase("examine-item-in-hand", "in hand")
}

func (b *Town) examineItemOnGroundState(from, to CellPosition) string {
	location := b.relativeLocationPhrase(from, to)
	if g := b.graveyard(); g != nil && to.FloorID == g.FloorID {
		return b.fillPhrase("examine-item-on-ground", "on the ground "+location, map[string]string{"location": location}) // Out of doors (graveyard.go).
	}
	if b.sized() && b.isFloorCell(to) && b.cellAt(to).SpaceID != b.StreetID {
		return b.fillPhrase("examine-item-on-floor", "on the floor "+location, map[string]string{"location": location}) // mystery_replay.go
	}
	return b.fillPhrase("examine-item-on-ground", "on the ground "+location, map[string]string{"location": location})
}

func (b *Town) examineItemInHolderState(holder string) string {
	return b.fillPhrase("examine-item-in-holder", "in the "+holder, map[string]string{"holder": holder})
}

func matchesWalkWithinReach(line, name string) bool {
	const prefix = "You are within reach of the "
	return strings.HasPrefix(line, prefix) && strings.HasSuffix(line, ".") && line[len(prefix):len(line)-1] == name
}
