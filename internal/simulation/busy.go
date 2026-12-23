// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strconv"
	"strings"
)

// What people are busy with (docs/plans/rich-talk.md, "a busier town", piece
// 1; owner, 22 December 2026: "town folk need to do more in general, I don't
// see them doing stuff"). Someone in sight is said to be doing what they're
// doing this minute, as anyone looking would see it: resting, at work,
// reading, eating, at a hobby, looking for bugs. Never where they're going or
// why. The words come from a list for each thing, picked by the seed for each
// person each day (busy.sql).

var busyPhraseIDs = []string{"scene-doing", "scene-doing-many", "narr-person-doing",
	"words-doing_rest", "words-doing_sit", "words-doing_visit", "words-doing_work", "words-doing_water", "words-doing_study", "words-doing_eat", "words-doing_wash",
	"words-doing_bugs", "words-doing_wildlife", "words-doing_garden", "words-doing_pet",
	"words-doing_yo_yo", "words-doing_music", "words-doing_dancing", "words-doing_whittling", "words-doing_painting"}

// doing is what someone is plainly doing this minute, worded, or nothing: a
// long action they're at, else working in their own place, sitting, or
// looking round a place they're visiting.
func (b *Town) doing(id string, e SpatialEntity) string {
	if e.Kind != Actor || e.Dead || e.Asleep {
		return ""
	}
	if e.BusyWith == "" || e.BusyUntil < b.now {
		bz := b.businessOn(e.Placement.Cell.FloorID)
		switch {
		case e.Collecting != nil && (e.Collecting.Caught != "" || e.Collecting.Until >= b.now):
			return b.doingWords(id, "bugs") // A bug spotted, or one in hand (bug_catches.go).
		case b.watching(id, b.now) != nil:
			return b.doingWords(id, "wildlife") // wildlife_watch.go
		case bz != nil && worksAt(bz, id) || b.atWork(e.Placement.Cell) && b.onShift(id):
			return b.doingWords(id, "work")
		case e.Seated:
			return b.doingWords(id, "sit")
		case bz != nil && !bz.Shut:
			return b.doingWords(id, "visit")
		}
		return ""
	}
	kind := string(e.BusyWith)
	if hobby := e.BusyWith.Hobby(); hobby != "" {
		kind = hobby
	}
	switch e.BusyWith {
	case ActionBathe, ActionMirror:
		kind = "wash"
	case ActionRead:
		kind = "study"
	}
	switch kind {
	case "study", "eat", "wash":
		if b.outdoors(e.Placement.Cell) {
			return "" // Still at it by the clock, but out walking: not what's seen.
		}
	}
	return b.doingWords(id, kind)
}

// doingWords are the words for one thing someone can be doing.
func (b *Town) doingWords(id, kind string) string {
	list := "doing_" + strings.ReplaceAll(kind, "-", "_")
	if !b.hasWordList(list) {
		return doingPlain[kind] // A town saved before the lists came (busy.sql).
	}
	return b.fillSlots("{~"+list+"}", "doing/"+id+"/"+strconv.FormatInt(townDay(b.now), 10))
}

// doingPlain are the plain words for each thing, for a town saved before its
// lists came.
var doingPlain = map[string]string{"rest": "resting", "sit": "sitting at a table", "visit": "taking a look round", "work": "busy at work",
	"water": "watering the plants", "study": "reading", "eat": "eating", "wash": "washing", "bugs": "looking for bugs",
	"wildlife": "watching for wildlife", "garden": "gardening", "pet": "fussing over a pet", "yo-yo": "playing with a yo-yo",
	"music": "playing music", "dancing": "dancing", "whittling": "whittling", "painting": "painting"}
