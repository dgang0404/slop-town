// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
)

// Talk on a night out, for a pack that switches on the night places and
// brings the words (the clubs pack; night_places.go). The base game has the
// rules and no words, so without such a pack none of this is offered.
//   - Dancing: at a cabaret, club or inn of an evening, a grown-up may ask
//     another there to dance, once a night. The answer is a check on the
//     other's nature and how they feel about the one asking; a yes is told
//     as it goes, warms both, and draws closer two who are drawn to each
//     other. A no is a no for the night.
//   - The music: most evenings a band plays from seven; someone may remark
//     on it, and the other likes it or doesn't by their own seeded taste.
//   - At the door: the keeper on shift can be asked whether it's busy, and
//     who's in, and answers from who's there.
// The same for the player and the townsfolk, though townsfolk ask the player
// to dance only when the player can answer (offers.go): for now they ask
// each other.

const (
	danceTopic     = "night-dance"
	musicTopic     = "night-music"
	doorTopic      = "night-door/" // And what's asked: busy, who.
	musicFrom      = 19 * 60       // The band starts by this minute of the day.
	danceTarget    = 11            // A yes to a dance: a d20 check against this.
	nightBusyCount = 6             // Grown-ups in, besides the keeper, for a place to be packed.
)

// nightTalkIDs are the lines a pack brings for a night out (pack_lines.go); the base has none.
var nightTalkIDs = []string{"words-night_dance_ask", "words-night_dance_yes", "words-night_dance_no", "words-night_dance_told",
	"words-night_music", "words-night_music_like", "words-night_music_not",
	"words-night_door_busy", "words-night_door_who", "words-night_door_packed", "words-night_door_some", "words-night_door_quiet",
	"words-night_door_in", "words-night_door_nobody"}

// nightFloor is the night place both are on, if they're grown-ups there.
func (b *Town) nightFloor(id, other string) (*Business, bool) {
	if !b.nightPlaces() || !b.drinkGrown(id) || !b.drinkGrown(other) {
		return nil, false
	}
	at := b.Entities[id].Placement.Cell
	bz := b.businessAt(at)
	if bz == nil || !nightKind(bz.Kind) || at.FloorID != bz.FloorID || b.Entities[other].Placement.Cell.FloorID != at.FloorID {
		return nil, false
	}
	return bz, true
}

// keeperOf reports whether id keeps this night place and is there, awake,
// while it's open.
func (b *Town) keeperOf(id string, bz *Business) bool {
	w, e := b.workplaceOf(id), b.Entities[id]
	return w != nil && w.FloorID == bz.FloorID && e.aware() && e.Placement.Cell.FloorID == bz.FloorID && b.openAt(bz, b.now)
}

// bandPlaying is whether a band plays at this place tonight, now: most
// evenings, by the place and the day.
func (b *Town) bandPlaying(bz *Business) bool {
	if b.ClockMinute(b.now) < musicFrom || !b.openAt(bz, b.now) {
		return false
	}
	return seededSample(b.Seed, "night/band/"+bz.FloorID, uint64(townDay(b.now)))%4 != 0
}

// nightTalkChoices are what can be said on a night out, to this person.
func (b *Town) nightTalkChoices(id, other string) []DialogueChoice {
	bz, ok := b.nightFloor(id, other)
	if !ok {
		return nil
	}
	key := fmt.Sprintf("%s/%s/%d", id, other, townDay(b.now))
	say := func(topic, list, tone string) []DialogueChoice {
		if !b.hasWordList(list) {
			return nil
		}
		return []DialogueChoice{{Line: SpeechLine{Topic: topic, Intent: "personal", Tone: tone}, Words: b.pickWord(list, key)}}
	}
	var out []DialogueChoice
	if b.keeperOf(other, bz) {
		out = append(out, say(doorTopic+"busy", "night_door_busy", "curious")...)
		out = append(out, say(doorTopic+"who", "night_door_who", "curious")...)
		return out // The keeper is working: asked about the night, not to dance.
	}
	if b.keeperOf(id, bz) {
		return nil
	}
	if b.bandPlaying(bz) {
		out = append(out, say(musicTopic, "night_music", "plain")...)
	}
	asked := b.Entities[id].Bonds[other].DanceDay == townDay(b.now) || b.Entities[other].Bonds[id].DanceDay == townDay(b.now)
	if !asked && b.knowsForTalk(id, other) && (id == b.playerID() || other != b.playerID()) {
		out = append(out, say(danceTopic, "night_dance_ask", "warm")...)
	}
	return out
}

func nightTalkLine(line SpeechLine) bool {
	return line.Topic == danceTopic || line.Topic == musicTopic || strings.HasPrefix(line.Topic, doorTopic)
}

// nightTalk is the answer.
func (b *Town) nightTalk(id, other string, c DialogueChoice) spatialEffect {
	bz, ok := b.nightFloor(id, other)
	x := Exchange{Statement: c.Line, Words: c.Words}
	if !ok {
		return b.socialEffect(id, other, x)
	}
	key := fmt.Sprintf("%s/%s/%d", other, id, b.now)
	pick := func(list string, vars map[string]string) string {
		if !b.hasWordList(list) {
			return ""
		}
		return fillVars(b.pickWord(list, key), vars)
	}
	switch {
	case c.Line.Topic == musicTopic:
		list := "night_music_not"
		if b.rangeFor("music/likes/"+other, 0, 10)+modifier(b.Entities[other].Outgoing) >= 4 {
			list = "night_music_like"
		}
		x.Reply = pick(list, nil)
	case c.Line.Topic == doorTopic+"busy":
		list := "night_door_quiet"
		switch n := len(b.nightGuests(bz, other)); {
		case n >= nightBusyCount:
			list = "night_door_packed"
		case n >= 2:
			list = "night_door_some"
		}
		x.Reply = pick(list, nil)
	case c.Line.Topic == doorTopic+"who":
		var known []string
		for _, g := range b.nightGuests(bz, other) {
			if g != id && b.knowsForTalk(other, g) && len(known) < 2 {
				known = append(known, capitalized(b.theName(g)))
			}
		}
		switch len(known) {
		case 0:
			x.Reply = pick("night_door_nobody", nil)
		case 1:
			x.Reply = pick("night_door_in", map[string]string{"who": known[0]})
		default:
			x.Reply = pick("night_door_in", map[string]string{"who": known[0] + " and " + known[1]})
		}
	case c.Line.Topic == danceTopic:
		yes := b.dancesWith(other, id)
		x.Delivery = "no"
		x.Reply = pick("night_dance_no", nil)
		if yes {
			x.Delivery = "yes"
			x.Reply = pick("night_dance_yes", nil)
		}
		effect := b.socialEffect(id, other, x)
		if told := pick("night_dance_told", map[string]string{"who": b.theName(other)}); yes && told != "" && id == b.playerID() {
			effect.message += "\n" + capitalize(told)
		}
		return effect
	}
	return b.socialEffect(id, other, x)
}

// nightGuests are the grown-ups awake on a night place's floor, but its keeper.
func (b *Town) nightGuests(bz *Business, keeper string) []string {
	var out []string
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if id != keeper && e.Placement.Cell.FloorID == bz.FloorID && !e.Asleep && !e.Dead && !e.Gone && b.drinkGrown(id) {
			out = append(out, id)
		}
	}
	return out
}

// dancesWith is a check on whether one asked to dance says yes: the
// outgoing and those fond of or drawn to the asker sooner, the low later.
func (b *Town) dancesWith(id, asker string) bool {
	e := b.Entities[id]
	bonus := modifier(e.Outgoing) + e.DrawnTo[asker]/2
	if b.fond(id, asker) {
		bonus += 3
	}
	if b.distrusts(id, asker) {
		bonus -= 4
	}
	if b.feelsLow(e) {
		bonus -= 2
	}
	return b.check("night/dance/"+id+"/"+asker, uint64(townDay(b.now)), danceTarget, modifier(e.Warm), bonus)
}

// noteNightTalk keeps that a dance was asked tonight; danced, the two warm
// to each other, and two drawn to each other grow closer.
func (b *Town) noteNightTalk(event Event) {
	x := event.Payload.Dialogue
	if x.Statement.Topic != danceTopic {
		return
	}
	id, other := event.ActorID, event.Payload.Target
	if b.Entities[id].Kind != Actor || b.Entities[other].Kind != Actor {
		return
	}
	day := townDay(event.Tick)
	b.changeBond(id, other, func(r *Bond) { r.DanceDay = day })
	if x.Delivery != "yes" {
		return
	}
	b.warmTo(id, other)
	b.warmTo(other, id)
	for _, p := range [][2]string{{id, other}, {other, id}} {
		if b.Entities[p[0]].DrawnTo[p[1]] > 0 {
			b.growClose(p[0], p[1], day)
		}
	}
}
