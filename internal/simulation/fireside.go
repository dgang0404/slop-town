// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Stories and songs at the inn (docs/plans/workplaces-and-economy.md, "Places
// a town is still missing"; the owner's answers, 27 December 2026). Of an
// evening anyone downstairs may tell a story or sing a song by the fire, once
// an evening each. How it goes is a check: a way with people, and for a story
// a good head, and practice at it. Everyone there likes it more or less, each
// for themselves: some would sooner have a story, and some a song. Nobody
// thinks the less of anyone for one that falls flat. The same rules for
// townsfolk: some go along of an evening, and those who like company, or are
// good at it, take a turn.

const (
	ActionStory ActionKind = "tell_story"
	ActionSong  ActionKind = "sing_song"

	firesideKind  = "fireside_turn"
	storySkill    = "storytelling"
	songSkill     = "singing"
	fireWell      = "well" // In the event's Verdict.
	fireFair      = "fair"
	fireFlat      = "flat"
	firesideFrom  = 18 * 60 // Six in the evening.
	fireFairAt    = 7       // What the check has to reach to go well enough,
	fireWellAt    = 13      // and to have them all listening.
	fireLikedAt   = 9       // What a listener's own check has to reach to like it.
	fireNerveAt   = 12      // And for a townsperson to take a turn.
	fireWellAdds  = 4       // What a good turn adds to a listener's, and a flat one takes off.
	fireTasteAdds = 2       // What hearing the sort they like best adds.
)

// Seeded: each draws its own (seeded_number.go).
var (
	storyMinutes = seededNumber{"story minutes", 6, 12}
	songMinutes  = seededNumber{"song minutes", 3, 6}
	fireRegular  = seededNumber{"fireside regular", 10, 22} // Out of a hundred townsfolk, how many like an evening by the fire.
	fireEvening  = seededNumber{"fireside evening", 20, 50} // Out of a hundred, how likely one is to go on an evening.
	fireArrives  = seededNumber{"fireside arrives", 0, 90}  // Minutes after it starts.
	fireStays    = seededNumber{"fireside stays", 45, 110}
)

var firesideIDs = []string{"words-fire_tale", "words-fire_song", "words-fire_story_well", "words-fire_story_fair", "words-fire_story_flat",
	"words-fire_song_well", "words-fire_song_fair", "words-fire_song_flat", "words-fire_liked", "words-fire_liked_two", "words-fire_story_alone", "words-fire_song_alone",
	"words-fire_seen_story", "words-fire_seen_song", "fail-fire", "fail-fire-again", "observed-fireside-story", "observed-fireside-song"}

func init() {
	longActionMinutes[ActionStory], longActionVerb[ActionStory] = int64(storyMinutes.most), "telling a story"
	longActionMinutes[ActionSong], longActionVerb[ActionSong] = int64(songMinutes.most), "singing"
}

// firesideHere reports whether someone is by the inn's fire of an evening.
func (b *Town) firesideHere(id string) bool {
	bz := b.townInn()
	return bz != nil && b.MinuteClock && b.Entities[id].Placement.Cell.FloorID == bz.FloorID && b.ClockMinute(b.now) >= firesideFrom && b.shopOpen(bz, b.now)
}

// mayTakeTurn reports whether they could tell or sing something now.
func (b *Town) mayTakeTurn(id string) bool {
	e := b.Entities[id]
	return b.firesideHere(id) && e.FiresideDay != townDay(b.now) && !e.down() && b.footballFree(id, b.now)
}

// fireListeners are everyone there to hear it.
func (b *Town) fireListeners(id string) []string {
	return slices.DeleteFunc(b.peopleOn(b.Entities[id].Placement.Cell.FloorID), func(other string) bool { return other == id || !b.Entities[other].aware() })
}

// fireLiked reports whether one listener liked it.
func (b *Town) fireLiked(listener, id string, sort ActionKind, verdict string, tick int64) bool {
	adds := map[string]int{fireWell: fireWellAdds, fireFlat: -fireWellAdds}[verdict]
	best := ActionStory
	if b.chance("fire/taste/"+listener, 0, 2, 1) {
		best = ActionSong
	}
	if best == sort {
		adds += fireTasteAdds
	}
	return b.check("fire/liked/"+listener+"/"+id, uint64(tick), fireLikedAt, adds, modifier(b.Entities[listener].Warm), min(2, b.Entities[listener].Affection[id]))
}

func (b *Town) planFireside(id string, actor SpatialEntity, sort ActionKind) (spatialEffect, *actionFailure) {
	if b.firesideHere(id) && actor.FiresideDay == townDay(b.now) {
		return spatialEffect{}, b.actionUnavailable("fail-fire-again", "You've had your turn tonight. Let somebody else have the fire.")
	}
	if !b.mayTakeTurn(id) {
		return spatialEffect{}, b.actionUnavailable("fail-fire", "Stories and songs are for the inn, by the fire, of an evening.")
	}
	what, about, skill, takes := "story", "tale", b.skillOf(id, storySkill)+modifier(actor.Intellect), storyMinutes
	if sort == ActionSong {
		what, about, skill, takes = "song", "song", b.skillOf(id, songSkill), songMinutes
	}
	stream, verdict := "fire/turn/"+id, fireFlat
	switch charm := modifier(b.charmNow(actor)); { // One roll, against two marks.
	case b.check(stream, uint64(b.now), fireWellAt, charm, skill):
		verdict = fireWell
	case b.check(stream, uint64(b.now), fireFairAt, charm, skill):
		verdict = fireFair
	}
	key := fmt.Sprintf("%s/%d", id, b.now)
	there, how := b.fireListeners(id), verdict
	if len(there) == 0 {
		how = "alone"
	}
	line := fillVars(b.pickWord("fire_"+what+"_"+how, key), map[string]string{"about": b.pickWord("fire_"+about, key)})
	var liked []string
	for _, other := range there {
		if b.fireLiked(other, id, sort, verdict, b.now) {
			liked = append(liked, other)
		}
	}
	switch {
	case len(liked) == 1:
		line += " " + fillVars(b.pickWord("fire_liked", key), map[string]string{"One": capitalize(b.theName(liked[0]))})
	case len(liked) > 1:
		line += " " + fillVars(b.pickWord("fire_liked_two", key), map[string]string{"One": capitalize(b.theName(liked[0])), "other": b.theName(liked[1])})
	}
	b.finishStudy(id, &actor, b.now) // Reading put down first (reading.go).
	actor.BusyWith, actor.BusyUntil = sort, b.now+b.minutes(takes)-1
	return spatialEffect{kind: firesideKind, message: line, entityID: id, entity: actor, payload: EventPayload{Body: string(sort), Verdict: verdict}}, nil
}

// firesideTurned is what it leaves everyone with.
func (b *Town) firesideTurned(event Event) {
	if event.Kind != firesideKind {
		return
	}
	id, sort := event.ActorID, ActionKind(event.Payload.Body)
	pleased := event.Payload.Verdict == fireWell
	for _, other := range b.fireListeners(id) {
		if !b.fireLiked(other, id, sort, event.Payload.Verdict, event.Tick) {
			continue
		}
		pleased = true
		o := b.Entities[other]
		b.gladden(other, &o)
		b.Entities[other] = o
		b.warmTo(other, id)
	}
	e := b.Entities[id]
	e.FiresideDay = townDay(event.Tick)
	if pleased {
		b.gladden(id, &e)
	}
	b.Entities[id] = e
	skill := storySkill
	if sort == ActionSong {
		skill = songSkill
	}
	b.practiseSkill(id, skill, event.Tick, maxStat, false)
}

// firesideTonight is when a townsperson means to be at the inn this evening,
// if they do: the lodgers, who live there, and some who like it.
func (b *Town) firesideTonight(id string) (from, until int64, ok bool) {
	bz, day := b.townInn(), uint64(townDay(b.now))
	if bz == nil || !b.innCould(id) || b.employedAt(bz, id) || b.barred(id, bz, b.now) ||
		!slices.Contains(b.lodgers(), id) && !b.chance("fire/regular/"+id, 0, 100, int64(b.number(fireRegular))) ||
		!b.chance("fire/tonight/"+id, day, 100, int64(b.numberOf(id, fireEvening))) {
		return 0, 0, false
	}
	from = firesideFrom + int64(b.numberOf(id, fireArrives))
	return from, from + int64(b.numberOf(id, fireStays)), true
}

// fireTurn takes a townsperson to the inn for the evening, where they listen,
// and may take a turn of their own.
func (b *Town) fireTurn(scope Scope, id string, planned spatialEffect) spatialEffect {
	minute := b.ClockMinute(b.now)
	if !b.MinuteClock || minute < firesideFrom || id == b.playerID() {
		return planned
	}
	e := b.Entities[id]
	if e.TripKind != "" || e.WalkWith != nil || e.Asleep || !b.footballFree(id, b.now) {
		return planned
	}
	from, until, ok := b.firesideTonight(id)
	bz := b.townInn()
	if !ok || minute < from || minute >= until || !b.shopOpen(bz, b.now) {
		return planned
	}
	sort := ActionStory
	if b.chance("fire/sort/"+id, uint64(townDay(b.now)), 2, 1) {
		sort = ActionSong
	}
	if e.Placement.Cell.FloorID != bz.FloorID {
		return b.headInto(scope, id, bz, Proposal{Action: sort}, planned)
	}
	practised := max(b.skillOf(id, storySkill), b.skillOf(id, songSkill))
	if b.mayTakeTurn(id) && len(b.fireListeners(id)) > 0 && b.check("fire/nerve/"+id, uint64(townDay(b.now)), fireNerveAt, modifier(e.Outgoing), practised) {
		return b.headInto(scope, id, bz, Proposal{Action: sort}, planned)
	}
	if planned.entityID == id && planned.entity.Placement != e.Placement {
		return spatialEffect{kind: "actor_waited", entityID: id, entity: e} // Stopping where they are, to listen.
	}
	return planned
}

// firesideSeen is somebody else's turn, to the player there to hear it.
func (b *Town) firesideSeen(viewer string, e Event) string {
	if e.Kind != firesideKind || viewer == e.ActorID {
		return ""
	}
	view, err := b.sightOf(e.Scope, viewer)
	if err != nil || !view.hasTarget(e.ActorID) {
		return ""
	}
	line, about, key := "fire_seen_story", "fire_tale", fmt.Sprintf("%s/%d", e.ActorID, e.Tick)
	if ActionKind(e.Payload.Body) == ActionSong {
		line, about = "fire_seen_song", "fire_song"
	}
	return fillVars(b.pickWord(line, key), map[string]string{"One": capitalize(b.theName(e.ActorID)), "about": b.pickWord(about, key)})
}
