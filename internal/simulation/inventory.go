// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

func (b *Town) openContainerInReach(actorCell CellPosition, id string) bool {
	container := b.Entities[id]
	return container.Kind == Container && container.Open && inReach(actorCell, container.Placement.Cell)
}

func (b *Town) transferItem(actorID string, actorCell CellPosition, action ActionKind, args ActionArgs) (spatialEffect, *actionFailure) {
	item := b.Entities[args.Target]
	taking := action == ActionTake || action == ActionDiscreetTake
	if !taking && (item.Placement.HolderID != actorID || item.Kind != Item || !item.Portable) {
		return spatialEffect{}, b.targetUnavailable()
	}

	var kind, message string
	quiet := false
	switch action {
	case ActionTake, ActionDiscreetTake:
		from := item.Placement
		reachable := inReach(actorCell, from.Cell)
		if from.HolderID != "" {
			reachable = b.openContainerInReach(actorCell, from.HolderID)
		}
		if !reachable && from.HolderID == "" && item.Kind == Item && item.Portable { // Over to it first, as anyone would.
			if at, dir, walks := b.washStep(actorCell, from.Cell); walks {
				actor := b.Entities[actorID]
				actor.Seated = false
				walk := b.fillPhrase("take-walk", "You go over to the {item}.", map[string]string{"item": item.Name})
				return b.walkTowards(actorID, actor, at, dir, walk, walk, false)
			}
		}
		if !reachable {
			return spatialEffect{}, b.targetUnavailable()
		}
		if item.Kind != Item || !item.Portable {
			return spatialEffect{}, b.actionFail("not_portable", "fail-not-portable", "You can't pick that up.")
		}
		if failure := b.canCarryThing(actorID, args.Target, item, true); failure != nil {
			return spatialEffect{}, failure
		}
		item.Placement = Placement{HolderID: actorID}
		item.OnStall, item.Asking = "", 0 // Back off their own stall (market_stall.go).
		kind = "item_taken"
		message = b.takeItemMessage(item.Name, false)
		if action == ActionDiscreetTake {
			kind = "item_taken_discreetly"
			message = b.takeItemMessage(item.Name, true)
		}
	case ActionPut:
		if !b.openContainerInReach(actorCell, args.Container) {
			return spatialEffect{}, b.targetUnavailable()
		}
		item.Placement = Placement{HolderID: args.Container}
		kind = "item_put"
		message = b.putItemMessage(item.Name, b.Entities[args.Container].Name)
	case ActionDrop:
		quiet = b.setsDownQuietly(b.Entities[actorID], item)
		item.Placement = Placement{Cell: actorCell}
		kind = "item_dropped"
		message = b.dropItemMessage(item.Name, quiet)
		if !quiet {
			var hurt string
			item, hurt = b.droppedThing(b.Entities[actorID], args.Target, item) // condition.go
			message += hurt
		}
	default:
		return spatialEffect{}, b.invalidRequest("fail-unknown-item-action", "Unknown item action.")
	}
	payload := EventPayload{Target: args.Target, HolderID: item.Placement.HolderID, Destination: item.Placement.Cell, Quiet: quiet}
	return spatialEffect{kind: kind, payload: payload, message: message, entityID: args.Target, entity: item}, nil
}
