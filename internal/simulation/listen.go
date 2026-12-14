// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
)

// Sample each listener before the next actor moves. The cause stays in the
// replay history; the listener's notebook carries only the sound.
type heardSound struct {
	listener string
	kind     PerceptionKind
	cause    Event
}

func (b *Town) soundsDuringAction(heard []heardSound, primary, event Event) []heardSound {
	var sound PerceptionKind
	var source CellPosition
	var reach int
	switch event.Kind {
	case "hobby_practised":
		if event.Payload.Body != "music" {
			return heard
		}
		sound, source, reach = Music, b.Entities[event.ActorID].Placement.Cell, 4
	case "hobby_shown":
		if event.Payload.Body != "music" || event.Payload.Verdict != "shown" {
			return heard
		}
		sound, source, reach = Music, b.Entities[event.ActorID].Placement.Cell, showEarshot(int(event.Payload.Value))
	case "door_knocked":
		sound, source, reach = Knock, b.Entities[event.Payload.Target].Placement.Cell, 4
	case "crime_committed":
		sound, source, reach = Thud, b.Entities[event.Payload.Target].Placement.Cell, 3
	case "actor_attacked":
		sound, source, reach = Scuffle, event.Payload.Destination, 5 // fight.go
	case "alarm_raised":
		sound, source, reach = ShoutForHelp, event.Payload.Destination, shoutReach // alarm.go
	case "item_dropped":
		if b.ContentVersion >= dropSoundContentVersion && !event.Payload.Quiet {
			sound, source, reach = b.Entities[event.Payload.Target].DropSound, event.Payload.Destination, 3
		}
	default:
		if primary.Kind != "actor_listened" {
			return heard
		}
		sound = b.audibleAction(primary.ActorID, event)
		if sound != "" && !slices.ContainsFunc(heard, func(h heardSound) bool { return h.listener == primary.ActorID && h.kind == sound }) {
			heard = append(heard, heardSound{primary.ActorID, sound, primary})
		}
		return heard
	}
	if sound == "" {
		return heard
	}
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
		// The knocker, or whoever struck, already knows what they did.
		if (sound == Music || sound == Knock || sound == Thud || sound == ShoutForHelp || sound == Scuffle) && id == event.ActorID || sound == Scuffle && id == event.Payload.Target {
			continue
		}
		if !b.Entities[id].aware() && !(b.Entities[id].Asleep && b.withinEarshot(id, source, reach) && b.wokenBy(id, sound)) {
			continue // Asleep, only a light sleeper wakes to a loud sound (night.go).
		}
		if b.withinEarshot(id, source, reach) {
			heard = append(heard, heardSound{id, sound, event})
		}
	}
	return heard
}

// Sample the room when the effect occurs. Another worker may move or open a
// door later on the same turn. Only the kind of sound enters the receipt.
func (b *Town) audibleAction(listener string, event Event) PerceptionKind {
	if listener == event.ActorID {
		return ""
	}
	var sound PerceptionKind
	var source CellPosition
	var reach int
	switch event.Kind {
	case "actor_moved":
		sound, source, reach = Footsteps, event.Payload.Destination, 3
	case "door_opened", "door_closed":
		sound, source, reach = DoorCreak, b.Entities[event.Payload.Target].Placement.Cell, 4
	default:
		return ""
	}
	if b.withinEarshot(listener, source, reach) {
		return sound
	}
	return ""
}

// Conversation carries a shorter way than a knock. Skill adds at most one step.
// A fragment can pass out of sight a little farther. Beyond that, only a murmur remains.
const (
	conversationReach = 2
	fragmentReach     = conversationReach + 3
	murmurReach       = conversationReach + 6
)

func (b *Town) withinEarshot(listener string, source CellPosition, reach int) bool {
	if b.noticing(listener) >= 2*keenEarsLevel {
		reach++
	}
	if b.curious(listener) {
		reach++ // A curious person notices more.
	}
	return b.soundReaches(source, b.Entities[listener].Placement.Cell, reach)
}

// Sound travels through adjacent floor cells and around corners. A closed
// door blocks a sound passing through it. Creaks and knocks start on the door.
func (b *Town) soundReaches(source, listener CellPosition, reach int) bool {
	if !b.isFloorCell(source) || !b.isFloorCell(listener) || source.FloorID != listener.FloorID || manhattanDistance(source, listener) > reach {
		return false
	}
	blocked := b.opaqueCells(source.FloorID)
	blocked[source.Y][source.X] = true // Mark visited cells as we enqueue them.
	type step struct {
		cell     CellPosition
		distance int
	}
	queue := []step{{cell: source}}
	for i := 0; i < len(queue); i++ {
		current := queue[i]
		if current.cell == listener {
			return true
		}
		if current.distance == reach {
			continue
		}
		for _, direction := range []Direction{North, East, South, West} {
			next, _ := current.cell.neighbor(direction)
			if b.isFloorCell(next) && !blocked[next.Y][next.X] {
				blocked[next.Y][next.X] = true
				queue = append(queue, step{next, current.distance + 1})
			}
		}
	}
	return false
}
