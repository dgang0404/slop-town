// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	_ "embed"
	"net/url"
	"strings"
)

// The target has been resolved in the actor's view. Sample its appearance
// before the workers take their turns and save the finding in the receipt.
func (b *Town) examination(view Observation, ref string) (finding, detail string) {
	target := b.Entities[ref]
	observer := b.Entities[view.ObserverID].Placement.Cell
	at, _ := b.PositionOf(ref) // Observe already resolved the visible target's position.
	_, _, state := b.spatialEntityAppearance(ref, target, true)
	switch target.Kind {
	case Container:
		if target.Open {
			var contents []string
			counts := map[string]int{}
			for _, seen := range view.Targets {
				if b.Entities[seen.Ref].Placement.HolderID == ref {
					if b.laysEggs() && counts[seen.Name] > 0 {
						counts[seen.Name]++ // Identical things, counted (counted.go).
						continue
					}
					counts[seen.Name] = 1
					contents = append(contents, "the "+seen.Name)
				}
			}
			counted := false
			for i, thing := range contents {
				if n := counts[thing[len("the "):]]; n > 1 {
					contents[i] = CountWord(n) + " " + Plural(thing[len("the "):])
					counted = true
				}
			}
			for i, thing := range contents { // A lone one among counted ones is “a” (egg_kinds.go).
				if name := thing[len("the "):]; counted && b.eggKindsOn() && counts[name] == 1 && strings.HasPrefix(thing, "the ") {
					contents[i] = indefinite(name) + " " + name
				}
			}
			switch len(contents) {
			case 0:
				state += b.examineContainerEmptySuffix()
			case 1:
				state += b.examineContainerOneSuffix(contents[0])
			default:
				last := len(contents) - 1
				state += b.examineContainerManySuffix(strings.Join(contents[:last], ", "), contents[last])
			}
		}
	case Item:
		if target.RequestedItem != "" {
			state = b.examineItemPinnedState()
			break
		}
		switch holder := target.Placement.HolderID; holder {
		case view.ObserverID:
			state = b.examineItemInHandState()
		case "":
			state = b.examineItemOnGroundState(observer, at)
		default:
			state = b.examineItemInHolderState(b.Entities[holder].Name)
		}
	}
	if landmark := b.landmarkFor(view.ObserverID, view.Landmarks[ref]); landmark != "" {
		state += b.examineLandmarkSuffix(landmark)
	}
	finding = b.examineFindPrefix(b.nameSeenBy(view.ObserverID, ref), state)
	bare := state == ""
	if target.Dead && inReach(observer, at) {
		finding += b.examineNotBreathingSuffix(b.notBreathing(ref))
	}
	if target.CloseDetail != "" && inReach(observer, at) && !b.dimAt(at) {
		detail = target.CloseDetail
		if target.Dead {
			finding += b.examineDetailThereSuffix(detail) // “They aren't breathing. There's a bruise on the brow.”
		} else {
			finding += b.examineDetailCommaSuffix(detail)
		}
	}
	if target.RequestedItem != "" && detail != "" {
		drawer := url.PathEscape(b.WorldID) + "/workbench"
		if view.hasTarget(drawer) && b.Entities[drawer].Open {
			if view.hasTarget(target.RequestedItem) && b.Entities[target.RequestedItem].Placement.HolderID == drawer {
				finding += b.examineToolInDrawerSuffix()
			} else {
				finding += b.examineToolMissingSuffix()
			}
		}
	}
	if look := b.weaponLook(target); look != "" && inReach(observer, at) {
		finding += b.examineWeaponLookSuffix(look) // Its build, to match against a wound (depth.go).
	}
	bare = bare && detail == "" && target.Kind != Actor
	finding += "."
	if line := b.closerAppearance(ref, at, inReach(observer, at)); line != "" {
		finding += " " + line
	}
	if target.Kind == Actor && !target.Dead && b.knewBefore(view.ObserverID, ref) {
		if tie := b.tieRole(ref); tie != "" {
			name := capitalized(b.theName(ref))
			finding += " " + b.AfterName(ref, b.fillPhrase("examine-known-tie", "{Name} is {tie}.", map[string]string{"Name": name, "tie": tie}))
		}
	}
	if inReach(observer, at) && !b.dimAt(at) {
		if target.Kind == Actor {
			if line := b.appearanceToday(ref); line != "" {
				finding += " " + b.AfterName(ref, line)
			}
			if line := b.glassesLook(ref); line != "" {
				finding += " " + b.AfterName(ref, line) // spectacles.go
			}
			if line := b.clothesLook(ref); line != "" {
				finding += " " + b.AfterName(ref, line) // laundry.go
			}
			if line := b.toothLook(ref); line != "" {
				finding += " " + b.AfterName(ref, line) // teeth.go
			}
			if line := b.armsLook(ref); line != "" {
				finding += " " + b.AfterName(ref, strings.TrimSpace(line)) // brawl_arms.go
			}
			if line := b.ringLook(ref); line != "" {
				finding += " " + b.AfterName(ref, line) // brawl_ring.go
			}
			if line := b.gangLook(ref); line != "" {
				finding += " " + b.AfterName(ref, line) // brawl_gangs.go
			}
			if line := b.fidgetLine(view.ObserverID, ref); line != "" {
				finding += " " + b.AfterName(ref, line) // toilet.go
			}
		}
		if line := b.materialLook(ref); line != "" {
			finding += " " + line // materials.go
			bare = false
		}
		if line := b.finishLook(ref); line != "" {
			finding += " " + line // condition.go
			bare = false
		}
		if line := b.conditionLook(ref); line != "" {
			finding += " " + line // condition.go
			bare = false
		}
		if target.Kind == Door {
			if plaque := b.doorText(ref); plaque != "" {
				finding += " " + plaque
			}
			if line := b.ruinLook(ref); line != "" {
				finding += " " + line // building_ruin.go
			}
			if line := b.tallLook(ref); line != "" && !b.ruined(ref) {
				finding += " " + line // building_tall.go
			}
			if line := b.buildingLook(ref); line != "" && !b.ruined(ref) {
				finding += " " + line // building_parts.go
			}
			if line := b.lockLook(view.ObserverID, ref); line != "" && !b.partDown(ref, "door") {
				finding += " " + line // brawl_locks.go
			}
		}
		if history := b.objectHistory(ref); history != "" {
			finding += " " + history
			bare = false
		}
	}
	// Never “You find the picture.” and no more: from across the room there
	// may be something to go closer for, and a plain thing is said to be plain.
	switch {
	case target.CloseDetail != "" && !inReach(observer, at):
		finding += " " + b.phrase("examine-go-closer", "You'd have to go closer to make out more.")
	case bare && b.dimAt(at):
		finding += " " + b.phrase("examine-too-dim", "It's too dark to make out more.")
	case bare:
		finding += " " + b.phrase("examine-plain", "There's nothing out of the ordinary about it.")
	}
	if quote := b.shopQuote(view.ObserverID, ref); quote != "" {
		finding += " " + b.fillPhrase("shop-for-sale", "For sale here: {wares}.", map[string]string{"wares": b.nameSeenBy(view.ObserverID, ref) + ", " + strings.TrimSuffix(quote, ".")})
	}
	return finding, detail
}
