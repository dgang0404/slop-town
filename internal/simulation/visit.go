// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Visiting (docs/plans/murder-mystery.md, step 4). In a town the player
// sized, knocking on a home's front door brings whoever is in to open it,
// and they let the knocker in if they know them: a neighbour, since every
// townsperson knows the others in a small town, or anyone they recognize
// from an introduction. A stranger is left on the step. The same rule holds
// for everyone, so the player can visit people they have met, and anyone can
// go out again with “go out”.

// doorHost is what answering a knock does to the person who answers. The plan
// carries it and answerDoor applies it: the menu plans a knock to see whether
// it's possible, and that brings nobody to the door.
type doorHost struct {
	id          string
	out         *CellPosition // Where they step out to, or nil to stay in.
	pausedUntil int64
}

func (b *Town) answerDoor(h *doorHost) {
	if h == nil {
		return
	}
	host := b.Entities[h.id]
	if h.out != nil {
		host.Placement.Cell, host.Seated, host.HiddenBehind = *h.out, false, ""
	}
	host.PausedUntil = h.pausedUntil
	b.Entities[h.id] = host
}

// letIn plans letting a knocker into a home whose door they knocked on, if
// someone who knows them is in.
func (b *Town) letIn(knocker, door string, effect *spatialEffect) {
	home, ok := b.homeBehind(door)
	if !ok && b.Home != nil && b.Home.Door == door && b.askedRound(b.playerID(), knocker) {
		home, ok = b.Home, true // Asked round by the player (meet_to_play.go).
	}
	if !ok || home.livesIn(knocker) {
		return
	}
	for _, id := range home.household() {
		host := b.Entities[id]
		if !host.aware() || b.homeAt(host.Placement.Cell) != home {
			continue
		}
		if b.fears(id, knocker) && b.fearWayOf(id).shutsOut {
			effect.message += "\n" + capitalize(b.called(id)) + " opens the door a crack, sees it's you, and shuts it again." // fear.go
			return
		}
		if !b.isTownsfolk(knocker) && !b.recognizes(id, knocker) {
			if b.isTownsfolk(id) {
				// A stranger at the door: they step out to see who it is,
				// and stay a few minutes to talk (talk_pause.go).
				effect.host = &doorHost{id: id, out: &home.Outside, pausedUntil: b.now + b.minutes(talkPause)}
				effect.message += "\n" + capitalize(b.called(id)) + " opens the door and steps out to see who it is."
				return
			}
			effect.message += "\n" + capitalize(b.called(id)) + " opens the door, doesn't know you, and closes it again."
			return
		}
		actor := effect.entity
		actor.Placement.Cell, actor.HiddenBehind, actor.Seated = home.Entry, "", false
		effect.entity = actor
		effect.payload.Destination = home.Entry
		effect.message += "\n" + capitalize(b.called(id)) + " opens the door and lets you in."
		if b.isTownsfolk(id) {
			effect.host = &doorHost{id: id, pausedUntil: b.now + b.minutes(talkPause)} // A host stays with the visitor they let in (depth.go).
		}
		return
	}
}
