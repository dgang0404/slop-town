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
	bugLookHelp   = 4  // What looking for bugs and nothing else adds to finding one (owner, 28 December 2026).
	wildBugLess   = 4  // What looking for anything wild takes off finding a bug, beside looking for bugs.
)

var wildFollowIDs = []string{"wild-next", "wild-lost", "wild-leaves", "wild-back", "wild-seen-by", "wild-follows-by"}

// WildWatch is an animal someone is watching: its kind, the street, and
// how far along the watch is.
type WildWatch struct {
	Kind  string
	Floor string
	Step  int
	At    int64
	Spot  *CellPosition `json:",omitempty"` // The square it was seen on, for the map (sightings.go).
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
	e.WildNews, e.WildNewsDay = hauntKey(w.Floor, w.Kind), townDay(b.now) // Something to tell (wildNews).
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
	vars := map[string]string{"name": capitalize(b.theName(e.ActorID)), "kind": e.Payload.Body, "a": indefinite(e.Payload.Body)}
	switch e.Kind {
	case "wildlife_seen":
		return b.fillPhrase("wild-seen-by", "{name} stops to watch {a} {kind}.", vars)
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
	if h := e.Heard; h != nil && (e.Kind != Actor || h.Kind == "" || h.Floor == "" || h.Step != 0) {
		return fmt.Errorf("invalid wildlife heard by %q", id)
	}
	for _, key := range e.Haunts {
		if floor, kind, ok := strings.Cut(key, "|"); !ok || floor == "" || kind == "" {
			return fmt.Errorf("invalid haunt known to %q", id)
		}
	}
	if len(e.Haunts) > mostHaunts {
		return fmt.Errorf("too many haunts known to %q", id)
	}
	if floor, kind, ok := strings.Cut(e.WildNews, "|"); e.WildNews != "" && (!ok || floor == "" || kind == "") || e.WildNewsDay < 0 || e.WildNews == "" && e.WildNewsDay != 0 {
		return fmt.Errorf("invalid wildlife news kept by %q", id)
	}
	return nil
}

// Listening (owner, 21 December 2026): some animals can be heard before
// they're seen. Listening out of doors may catch one that's about on the
// street, by a check with the listener's ear, without saying what it is.
// Looking for wildlife (or investigating) soon after goes after that sound
// and always finds what it was; the watch goes on from there. Only kinds with sounds
// in the catalog can be heard: a pack adds its own.
var wildHearIDs = []string{"wild-heard", "wild-tracked"}

// wildSounds are the sounds a kind makes, or none.
func (b *Town) wildSounds(kind string) []string {
	if b.Phrases[wordListPrefix+"wild_sound_"+kind] == "" {
		return nil
	}
	return b.wordList("wild_sound_" + kind)
}

// hearWildlife is listening out of doors: an animal heard, if any, and the
// line for it.
func (b *Town) hearWildlife(id string, e *SpatialEntity) (string, bool) {
	if !b.canWatchWildlife(id) {
		return "", false
	}
	floor := e.Placement.Cell.FloorID
	for _, a := range b.wildResidentsAt(floor) {
		sounds := b.wildSounds(a.kind)
		if len(sounds) == 0 || !slices.Contains(a.active, b.timeOfDay(b.now)) {
			continue // Silent, or not about at this hour.
		}
		if !b.check("wild/hear/"+id+"/"+a.kind, uint64(b.now), b.numberOf(a.kind, seededNumber{"wild caution", 9, 16}), b.eye(id), modifier(e.Careful)) {
			continue
		}
		sound := sounds[seededSample(b.Seed, "wild/sound/"+id+"/"+a.kind, uint64(b.now))%uint64(len(sounds))]
		e.Heard = &WildWatch{Kind: a.kind, Floor: floor, At: b.now}
		return b.fillPhrase("wild-heard", "You hear {sound}, somewhere close by.", map[string]string{"sound": sound}), true
	}
	return "", false
}

// heardHere is a sound someone heard on this street lately, to go after.
func (b *Town) heardHere(id string, tick int64) *WildWatch {
	e := b.Entities[id]
	h := e.Heard
	if h == nil || h.Floor != e.Placement.Cell.FloorID || tick-h.At > wildWatchGap {
		return nil
	}
	return h
}

// wildFound is what someone sees of an animal they went after by its sound
// and found keeping out of sight: one of its seen stages, by the seed.
func (b *Town) wildFound(a wildRoutine, id string) string {
	var seen []string
	for _, stage := range a.stages {
		if stage != "-" {
			seen = append(seen, stage)
		}
	}
	if len(seen) == 0 {
		return ""
	}
	return seen[seededSample(b.Seed, "wild/found/"+id+"/"+a.kind, uint64(b.now))%uint64(len(seen))]
}

// Telling of it (follow-ups.md, part 3: townsfolk who saw an animal mention
// it later). Someone who saw an animal go home in the last day or so may
// tell someone they're talking with, who doesn't know of it, where it lives;
// and then they know too, so word of a fox's den goes round the town.
// Their answer is their own, from a seeded list.
const wildNewsDays = 2 // Town days a sighting stays worth telling.

var wildNewsIDs = []string{"wild-news"}

// wildNews is a sighting someone may tell another now, and its words.
func (b *Town) wildNews(id, other string) (spatialEffect, bool) {
	e, o := b.Entities[id], b.Entities[other]
	if e.WildNews == "" || townDay(b.now)-e.WildNewsDay >= wildNewsDays || slices.Contains(o.Haunts, e.WildNews) || b.isChild(other) && !b.isChild(id) {
		return spatialEffect{}, false
	}
	floor, kind, _ := strings.Cut(e.WildNews, "|")
	words := b.fillPhrase("wild-news", "I saw {a} {kind} go into {haunt}, on {street}.", map[string]string{"kind": kind, "a": indefinite(kind), "haunt": b.wildHaunt(floor, kind), "street": b.streetNameOnFloor(floor)})
	replies := b.wordList("wild_news_reply")
	reply := replies[seededSample(b.Seed, "wild/news/reply/"+other, uint64(b.now))%uint64(len(replies))]
	o.Haunts = append(slices.Clone(o.Haunts), e.WildNews) // Now they know where it lives too.
	if len(o.Haunts) > mostHaunts {
		o.Haunts = o.Haunts[1:]
	}
	b.Entities[other] = o
	return b.socialEffect(id, other, Exchange{Statement: SpeechLine{Topic: "wildlife", Intent: "wild_news", Tone: "plain"}, Words: words, Reply: reply}), true
}
