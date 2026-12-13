// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// Faces seen where people meet (the owner's decision, 13 December 2026).
// Trust grows when someone tells you about something you saw yourself, and
// friends who met at the café had nothing in common to tell. Now, out and
// about, each townsperson notes the people they know by name whom they see
// at the same place, once a day each, as the regulars sweep finds them
// (regulars.go). Each person seen makes one event, so everyone who saw them
// in the same sweep shares it. A face is worth mentioning only to someone the
// speaker saw there at the same time, "I saw Wei out and about" to a friend
// who was at the café too; then it checks out, and trust grows. Strangers
// aren't noted, since they couldn't be named. The player doesn't note faces
// yet: their own view already lists the familiar faces around them.

const (
	SightFace    ActionKind = "sight_face"
	faceSeenKind            = "face_seen"
)

// applyFaces adds an event for each person seen this sweep by someone who
// knows them, in a fixed order.
func (b *Town) applyFaces(primary Event, events []Event, clock *Timeline, faces map[string][]string) ([]Event, error) {
	seen := make([]string, 0, len(faces))
	for id := range faces {
		seen = append(seen, id)
	}
	slices.SortFunc(seen, strings.Compare)
	for _, id := range seen {
		viewers := slices.Clone(faces[id])
		slices.Sort(viewers)
		payload := EventPayload{Viewers: strings.Join(viewers, " ")}
		effect := spatialEffect{kind: faceSeenKind, payload: payload, entityID: id, entity: b.Entities[id]}
		action := primary.child(primary.Sequence+uint64(len(events))+1, id, "spatial", faceSeenKind, payload)
		if err := b.applySpatial(&action, effect, clock); err != nil {
			return nil, err
		}
		events = append(events, action)
	}
	return events, nil
}

// sawThemThen reports whether id noted other's face in the same sweep as
// something seen at tick: the two were in the same place then.
func (b *Town) sawThemThen(id, other string, tick int64) bool {
	entries := b.Notebooks[id]
	for i := len(entries) - 1; i >= 0 && entries[i].Tick >= tick; i-- {
		if e := entries[i]; e.Tick == tick && e.Action == SightFace && e.Subject == other {
			return true
		}
	}
	return false
}
