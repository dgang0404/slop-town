// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Visiting (docs/plans/murder-mystery.md, step 4). In a town the player
// sized, knocking on a home's front door brings whoever is in to open it,
// and they let the knocker in if they know them: a neighbour, since every
// townsperson knows the others in a small town, or anyone they recognize
// from an introduction. A stranger is left on the step. The same rule holds
// for everyone, so the player can visit people they have met, and anyone can
// go out again with “go out”.
const visitVersion = 80

// letIn lets a knocker into a home whose door they knocked on, if someone
// who knows them is in.
func (b *Bakery) letIn(knocker, door string, effect *spatialEffect) {
	if b.ContentVersion < visitVersion {
		return
	}
	home, ok := b.homeBehind(door)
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
			if b.ContentVersion >= talkPauseVersion && b.isTownsfolk(id) {
				// A stranger at the door: they step out to see who it is,
				// and stay a few minutes to talk (talk_pause.go).
				host.Placement.Cell, host.Seated, host.HiddenBehind = home.Outside, false, ""
				host.PausedUntil = b.now + talkPause
				b.Entities[id] = host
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
		if b.ContentVersion >= hostVersion && b.isTownsfolk(id) {
			host.PausedUntil = b.now + talkPause // A host stays with the visitor they let in (depth.go).
			b.Entities[id] = host
		}
		return
	}
}
