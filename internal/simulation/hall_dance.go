// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strconv"
)

// The weekly dance at the village hall (docs/plans/pastimes.md, "Dance hall").
// One evening a week, never bingo's, anyone grown can go and ask somebody to
// dance. They say yes or no by how they feel about whoever asks, their nature
// and the seed, and it's one dance with each person of an evening, asked or
// refused. A dance takes a few minutes. It goes well or it goes wrong by the
// two of them, and either way it's time together: a good one warms both, and
// one gone wrong is mostly funny. The same rules for townsfolk, who come by
// their nature and ask each other; none of them asks the player, who can ask
// anybody.

const (
	ActionDance    ActionKind = "dance"
	dancedKind                = "danced"
	danceFrom                 = 19*60 + 30
	danceGoesAt               = 11 // To dance it without a stumble.
	danceAgreeAt              = 9  // To say yes.
	danceHobbyAdds            = 4  // What loving to dance adds to both.
)

// Seeded: each draws its own (seeded_number.go).
var (
	danceHabit   = seededNumber{"dance habit", 5, 20}  // Out of a hundred: who comes most weeks, before their nature.
	danceAsks    = seededNumber{"dance asks", 6, 20}   // Out of a hundred, each minute: how soon someone there asks somebody.
	danceMinutes = seededNumber{"dance minutes", 3, 6} // How long one dance is.
)

var danceIDs = []string{"dance-name", "words-dance_well", "words-dance_badly", "words-dance_no", "words-dance_seen", "fail-dance", "fail-dance-again", "fail-dance-far"}

func init() {
	longActionMinutes[ActionDance] = int64(danceMinutes.most)
	longActionVerb[ActionDance] = "dancing"
}

// danceWeekday is the evening of the week it's on: any but bingo's.
func (b *Town) danceWeekday() int64 {
	return (b.bingoWeekday() + 1 + int64(seededSample(b.Seed, "dance/day", 0)%6)) % 7
}

// danceHall is the hall while the dance is on, or nil.
func (b *Town) danceHall(tick int64) *Business {
	if !b.MinuteClock || (townDay(tick)-1)%7 != b.danceWeekday() || b.ClockMinute(tick) < danceFrom {
		return nil
	}
	return b.hallOn(tick)
}

// danceKind is the dance they're on now, by the era, and a new one each time
// somebody takes the floor.
func (b *Town) danceKind() string {
	return b.wordsAt(b.phraseBody("dance-name", "a waltz"), "dance", nil, wordMoment{tick: b.now, key: strconv.FormatInt(b.now, 10)})
}

// mayDance reports whether someone's at the dance and free to.
func (b *Town) mayDance(id string) bool {
	hall := b.danceHall(b.now)
	return hall != nil && b.Entities[id].Placement.Cell.FloorID == hall.FloorID && !b.isChild(id) && b.footballFree(id, b.now)
}

// askedTonight reports whether these two have danced, or not, this evening.
func (b *Town) askedTonight(id, other string) bool {
	e := b.Entities[id]
	return e.DanceDay == townDay(b.now) && slices.Contains(e.DancedWith, other)
}

func (b *Town) canDance(id, other string) bool {
	return id != other && b.mayDance(id) && b.mayDance(other) && !b.askedTonight(id, other) && inReach(b.Entities[id].Placement.Cell, b.Entities[other].Placement.Cell)
}

// agreesToDance is what somebody says when they're asked.
func (b *Town) agreesToDance(id, asker string) bool {
	if b.distrusts(id, asker) || b.Entities[id].Bonds[asker].Estranged {
		return false
	}
	loves := 0
	if b.hasHobby(id, "dancing") {
		loves = danceHobbyAdds
	}
	return b.check("dance/yes/"+id+"/"+asker, uint64(townDay(b.now)), danceAgreeAt, modifier(b.outgoingNow(id)), b.Entities[id].Affection[asker], loves)
}

func (b *Town) planDance(id string, actor SpatialEntity, other string) (spatialEffect, *actionFailure) {
	vars := map[string]string{"name": b.theName(other), "Name": capitalize(b.theName(other)), "dance": b.danceKind()}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, vars)}
	}
	switch {
	case !b.mayDance(id):
		return no("fail-dance", "There's no dance on here just now.")
	case b.askedTonight(id, other):
		return no("fail-dance-again", "You've asked {name} once tonight. Leave it till next week.")
	case !b.canDance(id, other):
		return no("fail-dance-far", "{Name} can't dance with you just now.")
	}
	effect := spatialEffect{kind: dancedKind, payload: EventPayload{Target: other, Verdict: "no"}, entityID: id, entity: actor}
	line := "dance_no"
	if b.agreesToDance(other, id) {
		line, effect.payload.Verdict = "dance_badly", "badly"
		skill := 0
		for _, who := range []string{id, other} {
			if b.hasHobby(who, "dancing") {
				skill += danceHobbyAdds
			}
		}
		if b.check("dance/goes/"+id+"/"+other, uint64(b.now), danceGoesAt, modifier(actor.Coordination), modifier(b.Entities[other].Coordination), skill) {
			line, effect.payload.Verdict = "dance_well", "well"
		}
		b.finishStudy(id, &actor, b.now)
		actor.BusyWith, actor.BusyUntil = ActionDance, b.now+b.minutes(danceMinutes)-1
		effect.entity = actor
	}
	effect.message = fillVars(b.pickWord(line, id+"/"+other), vars)
	return effect, nil
}

// danced is what comes of asking: the time it takes them both, and how they
// feel about it after.
func (b *Town) danced(event Event) {
	if event.Kind != dancedKind {
		return
	}
	id, other, day := event.ActorID, event.Payload.Target, townDay(event.Tick)
	for _, p := range [][2]string{{id, other}, {other, id}} {
		e := b.Entities[p[0]]
		if e.DanceDay != day {
			e.DanceDay, e.DancedWith = day, nil
		}
		e.DancedWith = append(slices.Clone(e.DancedWith), p[1])
		if event.Payload.Verdict != "no" {
			if p[0] == other {
				b.finishStudy(other, &e, event.Tick)
				e.BusyWith, e.BusyUntil = ActionDance, b.Entities[id].BusyUntil
			}
			b.gladden(p[0], &e)
		}
		b.Entities[p[0]] = e
	}
	if event.Payload.Verdict == "well" {
		b.warmTo(id, other)
		b.warmTo(other, id)
	}
	for _, who := range []string{id, other} {
		if event.Payload.Verdict != "no" && b.hasHobby(who, "dancing") {
			b.practiseSkill(who, "dancing", event.Tick, showSkill, false) // An evening's dancing only takes someone so far.
		}
	}
}

// danceGoer reports whether someone comes to the dance this week.
func (b *Town) danceGoer(id string) bool {
	if b.isChild(id) || b.Entities[id].Kind != Actor {
		return false
	}
	likes := b.numberOf(id, danceHabit) + 2*b.Entities[id].Outgoing
	if b.hasHobby(id, "dancing") {
		likes *= 2
	}
	return b.chance("dance/comes/"+id, uint64(townDay(b.now)), 100, int64(likes))
}

// danceTurn takes someone to the dance, and has them ask somebody.
func (b *Town) danceTurn(scope Scope, id string, planned spatialEffect) spatialEffect {
	hall := b.danceHall(b.now)
	if hall == nil || !b.danceGoer(id) || b.Entities[id].WalkWith != nil || !b.footballFree(id, b.now) {
		return planned
	}
	try := func(p Proposal) (spatialEffect, bool) {
		p.Scope = scope
		effect, failure := b.resolveSpatial(id, p)
		return effect, failure == nil && effect.kind != ""
	}
	if here := b.Entities[id].Placement.Cell; here.FloorID != hall.FloorID {
		if here.FloorID != b.FloorID {
			if effect, ok := try(Proposal{Action: ActionGoOut}); ok {
				return effect
			}
		}
		if effect, ok := try(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: hall.FloorID}}); ok {
			return effect
		}
		return planned
	}
	if !b.chance("dance/ask/"+id, uint64(b.now), 100, int64(b.numberOf(id, danceAsks))) {
		return spatialEffect{} // By the wall for now, watching.
	}
	best, most := "", -1
	for _, other := range b.peopleOn(hall.FloorID) {
		if other == id || other == b.playerID() || !b.mayDance(other) || b.askedTonight(id, other) || b.distrusts(id, other) {
			continue
		}
		n := 3*b.Entities[id].Affection[other] + int(seededSample(b.Seed, "dance/whom/"+id+"/"+other, uint64(townDay(b.now)))%10)
		if b.Entities[id].Partner == other {
			n += 10
		}
		if n > most {
			best, most = other, n
		}
	}
	if best == "" {
		return spatialEffect{}
	}
	action := ActionDance
	if !b.canDance(id, best) {
		action = ActionApproach
	}
	effect, _ := try(Proposal{Action: action, Args: ActionArgs{Target: best}})
	return effect
}

// danceSeen is two others taking the floor, to somebody there to see it.
func (b *Town) danceSeen(viewer string, e Event) string {
	if e.Kind != dancedKind || e.Payload.Verdict == "no" || viewer == e.ActorID || viewer == e.Payload.Target {
		return ""
	}
	view, err := b.sightOf(e.Scope, viewer)
	if err != nil || !view.hasTarget(e.ActorID) || !view.hasTarget(e.Payload.Target) {
		return ""
	}
	return fillVars(b.pickWord("dance_seen", e.ActorID+"/"+e.Payload.Target), map[string]string{"One": capitalize(b.theName(e.ActorID)), "other": b.theName(e.Payload.Target), "dance": b.danceKind()})
}

func (b *Town) validDance(e SpatialEntity) bool {
	return e.DanceDay >= 0 && (len(e.DancedWith) == 0 || e.Kind == Actor && e.DanceDay > 0)
}
