// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Wildlife follow-ups (docs/plans/follow-ups.md, part 3; owner, 20 and 21
// December 2026: "I saw a fox and it just said I saw a fox, no follow up or
// resolution"; every discovery gets a little follow-up, even only words).
// A sighting is the start of a short watch, the same for townsfolk and the
// player:
//   - Watching on. Looking again while the animal is still about follows
//     the same one: what it does next, if they keep track of it (a check
//     with their eye; they may lose sight of it).
//   - An ending. Then it goes, and where: under a gate, up a tree, over a
//     roof. Whoever saw it go knows its haunt on that street from then on:
//     the next sighting there is easier, and told as back at its place.
//   - Seen by others. Anyone there sees someone stop to watch, and what.
// All the words are seeded word lists by kind, in wildlife.sql.

const (
	wildWatchGap  = 10 // Minutes a watch keeps: look again within them to follow the same animal.
	wildKeepTrack = 8  // The number to beat, on a d20, to keep track of it.
	wildHauntHelp = 3  // What knowing its haunt adds to spotting it there.
	mostHaunts    = 24 // Haunts anyone keeps: the oldest go first.
)

var wildFollowIDs = []string{"wild-next", "wild-lost", "wild-leaves", "wild-back", "wild-seen-by", "wild-follows-by"}

// WildWatch is an animal someone is watching: its kind, the street, and
// how far along the watch is.
type WildWatch struct {
	Kind  string
	Floor string
	Step  int
	At    int64
}

// hauntKey names an animal's haunt on a street, as someone knows it.
func hauntKey(floor, kind string) string { return floor + "|" + kind }

// wildHaunt is where an animal of this kind lives on a street: the seed's
// pick from its kind's list.
func (b *Town) wildHaunt(floor, kind string) string {
	haunts := b.wordList("wild_haunt_" + kind)
	return haunts[seededSample(b.Seed, "wild/haunt/"+floor+"/"+kind, 0)%uint64(len(haunts))]
}

// knowsHaunt reports whether someone knows where this animal lives here.
func (e SpatialEntity) knowsHaunt(floor, kind string) bool {
	return slices.Contains(e.Haunts, hauntKey(floor, kind))
}

// watching is the watch someone can follow on now, if any.
func (b *Town) watching(id string, tick int64) *WildWatch {
	e := b.Entities[id]
	w := e.Watch
	if w == nil || w.Floor != e.Placement.Cell.FloorID || tick-w.At > wildWatchGap {
		return nil
	}
	return w
}

// followWatch is the next step of a watch: what the animal does next, or
// its going, with where it goes. It changes the watcher.
func (b *Town) followWatch(id string, e *SpatialEntity, w WildWatch) spatialEffect {
	pick := func(list string) string { // From the kind's own list, by the seed and the minute.
		words := b.wordList(list + w.Kind)
		return words[seededSample(b.Seed, "wild/"+list+id, uint64(b.now))%uint64(len(words))]
	}
	vars := map[string]string{"kind": w.Kind, "haunt": b.wildHaunt(w.Floor, w.Kind), "next": pick("wild_next_"), "leaves": pick("wild_leaves_")}
	result := spatialEffect{entityID: id, kind: "wildlife_followed", payload: EventPayload{Body: w.Kind}}
	if !b.check(fmt.Sprintf("wild/track/%s/%s", id, w.Kind), uint64(b.now), wildKeepTrack, b.eye(id), modifier(e.Careful)) {
		e.Watch = nil
		result.message = b.fillPhrase("wild-lost", "You look away for a moment, and the {kind} is gone.", vars)
		return result
	}
	if w.Step == 0 {
		w.Step, w.At = 1, b.now
		e.Watch = &w
		result.message = b.fillPhrase("wild-next", "The {kind} {next}.", vars)
		return result
	}
	e.Watch = nil
	if key := hauntKey(w.Floor, w.Kind); !slices.Contains(e.Haunts, key) {
		e.Haunts = append(slices.Clone(e.Haunts), key)
		if len(e.Haunts) > mostHaunts {
			e.Haunts = e.Haunts[1:]
		}
	}
	result.payload.Address = vars["haunt"]
	result.message = b.fillPhrase("wild-leaves", "The {kind} {leaves} {haunt}, and is gone.", vars)
	return result
}

// wildSeenBy is someone else's watching, as one there sees it.
func (b *Town) wildSeenBy(viewer string, e Event) string {
	if e.ActorID == viewer || e.Payload.Body == "" || !b.Entities[viewer].aware() || b.Entities[viewer].Placement.Cell.FloorID != b.Entities[e.ActorID].Placement.Cell.FloorID {
		return ""
	}
	vars := map[string]string{"name": capitalize(b.theName(e.ActorID)), "kind": e.Payload.Body}
	switch e.Kind {
	case "wildlife_seen":
		return b.fillPhrase("wild-seen-by", "{name} stops to watch a {kind}.", vars)
	case "wildlife_followed":
		if e.Payload.Address != "" {
			return b.fillPhrase("wild-follows-by", "{name} watches the {kind} go.", vars)
		}
	}
	return ""
}

// validWildWatch checks a watch and the haunts someone knows.
func (b *Town) validWildWatch(id string, e SpatialEntity) error {
	if w := e.Watch; w != nil && (e.Kind != Actor || w.Kind == "" || w.Floor == "" || w.Step < 0 || w.Step > 1) {
		return fmt.Errorf("invalid wildlife watch for %q", id)
	}
	for _, key := range e.Haunts {
		if floor, kind, ok := strings.Cut(key, "|"); !ok || floor == "" || kind == "" {
			return fmt.Errorf("invalid haunt known to %q", id)
		}
	}
	if len(e.Haunts) > mostHaunts {
		return fmt.Errorf("too many haunts known to %q", id)
	}
	return nil
}
