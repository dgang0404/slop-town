// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"slices"
	"strings"
)

// What the town sounds like from where somebody is (docs/plans/sound.md, step 1 of
// the ambience): the weather, birds, footsteps, talk, a dog, building, water. Only
// what's really there and near enough is heard, by the rule everything else heard
// goes by (listen.go), and nothing is said of who or what it is that isn't told in
// words. It changes nothing in the town. What makes the noise is internal/sound,
// whose kinds these are.

// HeardSound is one sound somebody can hear.
type HeardSound struct {
	Kind string `json:"kind"`
	Near int    `json:"near"` // MusicFaint, MusicNextRoom or MusicHere (songs.go).
	Seed uint32 `json:"seed"` // The same thing always sounds the same.
}

const (
	closeBy   = 3  // Squares within which a sound's as loud as it gets.
	busyRoom  = 6  // People in hearing who make a room busy, once some of them talk.
	talkLasts = 2  // Minutes after something's said that they still count as talking.
	barks     = 15 // A dog barks about once in this many minutes.
)

var birdKinds = strings.Fields("sparrow pigeon blackbird robin starling magpie crow gull")

// Sounds is what somebody hears now, the nearest first. was is where people stood
// the last time it was asked, from what it gave then: whoever has moved since is
// heard walking.
func (b *Town) Sounds(id string, tick int64, was map[string]CellPosition) (heard []HeardSound, now map[string]CellPosition) {
	me, ok := b.Entities[id]
	now = map[string]CellPosition{}
	if !ok || me.Asleep || me.Dead {
		return nil, now
	}
	at := me.Placement.Cell
	add := func(kind string, near int, from string) {
		if i := slices.IndexFunc(heard, func(h HeardSound) bool { return h.Kind == kind }); i >= 0 {
			heard[i].Near = max(heard[i].Near, near)
			return
		}
		heard = append(heard, HeardSound{kind, near, uint32(seededSample(b.Seed, "sound/"+kind+"/"+from, 0))})
	}
	// near is how near a square sounds, or 0 out of hearing.
	near := func(from CellPosition) int {
		switch {
		case !b.withinEarshot(id, from, murmurReach):
			return 0
		case manhattanDistance(from, at) <= closeBy:
			return MusicHere
		case manhattanDistance(from, at) <= fragmentReach:
			return MusicNextRoom
		}
		return MusicFaint
	}
	outside := b.outdoors(at)
	weather := ""
	if b.hasSky() {
		weather = b.weatherAt(tick)
		sky := MusicFaint // Through the walls.
		if outside {
			sky = MusicHere
		}
		if weather == "rain" || weather == "wind" {
			add(weather, sky, "")
		}
	}
	if outside && weather != "" {
		b.wildSoundsOf(at, tick, weather, add)
	}

	talking, about := 0, 0
	loudest := 0
	step := "steps-stone"
	switch {
	case outside && weather == "snow":
		step = "steps-snow"
	case outside && weather == "rain":
		step = "steps-puddles"
	case b.onTrail(at):
		step = "steps-soft"
	}
	for who, e := range b.Entities {
		if who == id || e.Kind != Actor || e.Dead || e.Asleep || e.Placement.Cell.FloorID != at.FloorID || manhattanDistance(e.Placement.Cell, at) > murmurReach+2 {
			continue
		}
		now[who] = e.Placement.Cell
		loud := near(e.Placement.Cell)
		if loud == 0 {
			continue
		}
		about++
		if e.TalkedTo != "" && tick-e.TalkedAt < talkLasts {
			talking++
			loudest = max(loudest, loud)
		}
		if from, seen := was[who]; seen && from != e.Placement.Cell && !(e.Fighter != nil && e.Fighter.Kind == kindGas && e.Fighter.PowerUntil > tick && b.outdoors(e.Placement.Cell)) {
			add(step, loud, "") // Not whose they are.
		}
		if tick <= e.BusyUntil {
			switch e.BusyWith {
			case ActionBuild:
				add("hammering", loud, "")
			case ActionBathe:
				add("water", loud, "")
			}
		}
	}
	if talking > 0 && about >= busyRoom {
		add("voices-many", loudest, at.FloorID)
	} else if talking > 0 {
		add("voices-few", loudest, at.FloorID)
	}
	for _, p := range b.Pets {
		if p.Kind == "dog" && seededSample(b.Seed, "sound/bark/"+p.Name, uint64(tick))%barks == 0 {
			if loud := near(b.petAt(p)); loud > 0 {
				add("dog", loud, p.Name)
			}
		}
	}
	slices.SortFunc(heard, func(x, y HeardSound) int {
		return cmp.Or(cmp.Compare(y.Near, x.Near), strings.Compare(x.Kind, y.Kind))
	})
	return heard, now
}

// SoundsIn is Sounds for whoever's looking at a scene.
func (b *Town) SoundsIn(scene Scene, was map[string]CellPosition) ([]HeardSound, map[string]CellPosition) {
	return b.Sounds(scene.ObserverID, scene.tick, was)
}

// wildSoundsOf are the birds and the crickets, never saying which birds: that's for
// listening to find out (wildlife_watch.go). They keep quiet in rain and fog.
func (b *Town) wildSoundsOf(at CellPosition, tick int64, weather string, add func(string, int, string)) {
	if weather == "rain" || weather == "fog" || weather == "snow" {
		return
	}
	part, season := b.timeOfDay(tick), b.dateAt(tick).Season
	if season == "summer" && weather != "wind" && (part == "late evening" || part == "night") {
		add("crickets", MusicNextRoom, at.FloorID)
	}
	if !slices.ContainsFunc(b.wildResidentsAt(at.FloorID), func(a wildRoutine) bool {
		return slices.Contains(birdKinds, a.kind) && slices.Contains(a.active, part)
	}) {
		return
	}
	switch {
	case part == "early morning" && (season == "spring" || season == "summer"):
		add("dawn", MusicHere, at.FloorID)
	case season == "winter":
		add("birds", MusicFaint, at.FloorID)
	default:
		add("birds", MusicNextRoom, at.FloorID)
	}
}
