// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// The observatory (docs/plans/pastimes.md, "Observatory"). A big town has one
// with a telescope anyone may look through, for nothing, on a clear evening
// once it's dark. What's up there goes by the season, as it does over any
// town as far north as England or the Midwest, and the rare things are rare:
// most evenings it's the moon, and once in a long while a comet. Finding
// anything takes a check, eased by knowing the sky. What someone has seen is
// theirs to keep. Two can look together, and like each other the more for it.
// The same rules for townsfolk, some of whom are star-gazers.

const (
	ActionStargaze  ActionKind = "stargaze"
	stargazedKind              = "stargazed"
	observatoryKind            = "observatory"
	starsSkill                 = "stars"
	starsBody                  = "seen"  // `stars`: what they've seen so far.
	nothingFound               = "blank" // In a stargaze event's Verdict.
	saidNo                     = "no"
	starsGoesAt                = 9 // What a check has to reach to find anything.
	starsAgreeAt               = 8 // And for somebody to come and look too.
	planetIn                   = 2 // A planet is up in one season of this many.
)

// Seeded: each draws its own (seeded_number.go).
var (
	starMinutes = seededNumber{"star minutes", 10, 20}
	starRegular = seededNumber{"star regular", 6, 14}  // Out of a hundred townsfolk, how many are star-gazers.
	starEvening = seededNumber{"star evening", 20, 45} // Out of a hundred, how likely one is to go on a clear evening.
)

// darkFrom is the hour it's dark enough, by season.
var darkFrom = map[string]int64{"winter": 17, "autumn": 19, "spring": 20, "summer": 21}

// skySight is something the telescope can find. Its lines are the word list
// "sky_" and its key.
type skySight struct {
	key, name string
	seasons   []string // None: any.
	rarity    string
	planet    bool // Comes and goes with the years.
}

var skySights = []skySight{
	{"moon", "the moon", nil, rarityCommon, false},
	{"pole", "the Pole Star", nil, rarityCommon, false},
	{"jupiter", "Jupiter", nil, rarityUncommon, true},
	{"saturn", "Saturn", nil, rarityUncommon, true},
	{"mars", "Mars", nil, rarityUncommon, true},
	{"comet", "a comet", nil, rarityVeryRare, false},
	{"orion", "Orion", []string{"winter"}, rarityCommon, false},
	{"sirius", "Sirius", []string{"winter"}, rarityCommon, false},
	{"twins", "Castor and Pollux", []string{"winter", "spring"}, rarityUncommon, false},
	{"pleiades", "the Pleiades", []string{"autumn", "winter"}, rarityUncommon, false},
	{"orion-cloud", "the cloud in Orion's sword", []string{"winter"}, rarityRare, false},
	{"geminids", "the Geminid shooting stars", []string{"winter"}, rarityRare, false},
	{"plough", "the Plough", []string{"spring", "summer"}, rarityCommon, false},
	{"lion", "the Lion", []string{"spring"}, rarityCommon, false},
	{"arcturus", "Arcturus", []string{"spring", "summer"}, rarityUncommon, false},
	{"beehive", "the Beehive", []string{"spring"}, rarityUncommon, false},
	{"lyrids", "the Lyrid shooting stars", []string{"spring"}, rarityRare, false},
	{"vega", "Vega", []string{"summer", "autumn"}, rarityCommon, false},
	{"swan", "the Swan", []string{"summer", "autumn"}, rarityCommon, false},
	{"albireo", "Albireo", []string{"summer", "autumn"}, rarityUncommon, false},
	{"antares", "Antares", []string{"summer"}, rarityUncommon, false},
	{"perseids", "the Perseid shooting stars", []string{"summer"}, rarityRare, false},
	{"pegasus", "the Great Square of Pegasus", []string{"autumn"}, rarityCommon, false},
	{"cassiopeia", "Cassiopeia", []string{"autumn", "winter"}, rarityCommon, false},
	{"andromeda", "the Andromeda galaxy", []string{"autumn"}, rarityRare, false},
	{"orionids", "the Orionid shooting stars", []string{"autumn"}, rarityRare, false},
}

var starIDs = func() []string {
	ids := []string{"words-stars_blank", "words-stars_again", "words-stars_with", "words-stars_no", "words-stars_seen", "words-stars_seen_two",
		"stars-list", "stars-none", "fail-stars", "fail-stars-light", "fail-stars-cloud", "fail-stars-with"}
	for _, s := range skySights {
		ids = append(ids, "words-sky_"+s.key)
	}
	return ids
}()

func init() {
	longActionMinutes[ActionStargaze], longActionVerb[ActionStargaze] = int64(starMinutes.most), "looking at the stars"
}

func skySightOf(key string) (skySight, bool) {
	i := slices.IndexFunc(skySights, func(s skySight) bool { return s.key == key })
	if i < 0 {
		return skySight{}, false
	}
	return skySights[i], true
}

// starsOut reports whether it's dark and clear enough to see any.
func (b *Town) starsOut(tick int64) (dark, clear bool) {
	if !b.MinuteClock {
		return false, false
	}
	day, minute := minuteClockDay(tick)
	weather := b.weatherAt(tick)
	return minute >= darkFrom[b.season(day)]*60, weather == "clear" || weather == "frost"
}

// starsUp are the things that can be found on this evening.
func (b *Town) starsUp(tick int64) []skySight {
	day, _ := minuteClockDay(tick)
	count, _ := b.seasonAt(day)
	season := b.seasonNamed(count)
	var up []skySight
	for _, s := range skySights {
		if len(s.seasons) > 0 && !slices.Contains(s.seasons, season) {
			continue
		}
		if s.planet && seededSample(b.Seed, "stars/planet/"+s.key+"/"+season, uint64(count))%planetIn != 0 {
			continue
		}
		up = append(up, s)
	}
	return up
}

// skyFind is what someone's look finds, the common things more often.
func (b *Town) skyFind(id string) skySight {
	up, total := b.starsUp(b.now), uint64(0)
	for _, s := range up {
		total += rarityWeight[s.rarity]
	}
	at := seededSample(b.Seed, "stars/find/"+id, uint64(b.now)) % total
	for _, s := range up {
		if at < rarityWeight[s.rarity] {
			return s
		}
		at -= rarityWeight[s.rarity]
	}
	return up[0]
}

// observatoryHere is the open observatory someone is standing in, or nil.
func (b *Town) observatoryHere(id string) *Business {
	at := b.Entities[id].Placement.Cell
	bz := b.businessAt(at)
	if bz == nil || at.FloorID != bz.FloorID || bz.Kind != observatoryKind || !b.shopOpen(bz, b.now) {
		return nil
	}
	return bz
}

// canStargaze reports whether someone could look through the telescope now.
func (b *Town) canStargaze(id string) bool {
	if b.observatoryHere(id) == nil || b.Entities[id].down() || !b.footballFree(id, b.now) {
		return false
	}
	dark, clear := b.starsOut(b.now)
	return dark && clear
}

// canStargazeWith reports whether they could ask somebody to look too: once
// an evening for each of them.
func (b *Town) canStargazeWith(id, other string) bool {
	today := townDay(b.now)
	return id != other && b.canStargaze(id) && b.canStargaze(other) && b.Entities[id].SkySharedDay != today && b.Entities[other].SkySharedDay != today &&
		inReach(b.Entities[id].Placement.Cell, b.Entities[other].Placement.Cell)
}

func (b *Town) planStargaze(id string, actor SpatialEntity, other, body string) (spatialEffect, *actionFailure) {
	if body == starsBody && other == "" {
		return b.starsSoFar(id, actor), nil
	}
	dark, clear := b.starsOut(b.now)
	switch {
	case body != "" || b.observatoryHere(id) == nil:
		return spatialEffect{}, b.actionUnavailable("fail-stars", "There's no telescope to look through here just now.")
	case !dark:
		return spatialEffect{}, b.actionUnavailable("fail-stars-light", "It's too light yet. Come back when it's dark.")
	case !clear:
		return spatialEffect{}, b.actionUnavailable("fail-stars-cloud", "There's nothing up there tonight but weather.")
	case !b.canStargaze(id):
		return spatialEffect{}, b.actionUnavailable("fail-stars", "There's no telescope to look through here just now.")
	}
	vars := map[string]string{}
	if other != "" {
		vars["name"], vars["Name"] = b.theName(other), capitalize(b.theName(other))
		if !b.canStargazeWith(id, other) {
			return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase("fail-stars-with", "{Name} can't look with you just now.", vars)}
		}
		// The answer holds all evening, however often they're asked.
		if b.distrusts(other, id) || b.Entities[other].Bonds[id].Estranged ||
			!b.check("stars/yes/"+other+"/"+id, uint64(townDay(b.now)), starsAgreeAt, modifier(b.Entities[other].Curious), b.Entities[other].Affection[id]) {
			return spatialEffect{kind: stargazedKind, entityID: id, entity: actor, payload: EventPayload{Target: other, Verdict: saidNo},
				message: fillVars(b.pickWord("stars_no", id+"/"+other), vars)}, nil
		}
	}
	key := fmt.Sprintf("%s/%d", id, b.now)
	verdict, line := nothingFound, b.pickWord("stars_blank", key)
	if b.check("stars/look/"+id, uint64(b.now), starsGoesAt, modifier(actor.Perception), b.skillOf(id, starsSkill)) {
		found := b.skyFind(id)
		verdict, line = found.key, b.pickWord("sky_"+found.key, key)
		if slices.Contains(actor.Skies, found.key) {
			line += " " + b.pickWord("stars_again", key)
		}
	}
	if other != "" {
		line += " " + fillVars(b.pickWord("stars_with", key), vars)
	}
	b.finishStudy(id, &actor, b.now) // Reading put down first (reading.go).
	actor.BusyWith, actor.BusyUntil = ActionStargaze, b.now+b.minutes(starMinutes)-1
	return spatialEffect{kind: stargazedKind, message: line, entityID: id, entity: actor, payload: EventPayload{Target: other, Verdict: verdict}}, nil
}

// starsSoFar is what someone has seen through the telescope.
func (b *Town) starsSoFar(id string, actor SpatialEntity) spatialEffect {
	var seen []string
	for _, s := range skySights { // In one order, whenever they were found.
		if slices.Contains(actor.Skies, s.key) {
			seen = append(seen, s.name)
		}
	}
	message := b.phrase("stars-none", "You haven't seen anything through a telescope yet.")
	if len(seen) > 0 {
		message = b.fillPhrase("stars-list", "Through the telescope you've seen {list}.", map[string]string{"list": joinAnd(seen)})
	}
	return spatialEffect{kind: "stars_recalled", message: message, entityID: id, entity: actor}
}

// stargazed is what an evening's look leaves someone with.
func (b *Town) stargazed(event Event) {
	if event.Kind != stargazedKind || event.Payload.Verdict == saidNo {
		return
	}
	id, other, day := event.ActorID, event.Payload.Target, townDay(event.Tick)
	for _, who := range []string{id, other} {
		if who == "" {
			continue
		}
		e := b.Entities[who]
		e.SkyDay = day
		if other != "" {
			e.SkySharedDay = day
		}
		if who == other {
			b.finishStudy(other, &e, event.Tick)
			e.BusyWith, e.BusyUntil = ActionStargaze, b.Entities[id].BusyUntil
		}
		if s, ok := skySightOf(event.Payload.Verdict); ok {
			if !slices.Contains(e.Skies, s.key) {
				e.Skies = append(slices.Clone(e.Skies), s.key)
			}
			b.gladden(who, &e)
		}
		b.Entities[who] = e
		b.practiseSkill(who, starsSkill, event.Tick, maxStat, false)
	}
	if other != "" {
		b.warmTo(id, other)
		b.warmTo(other, id)
	}
}

// starGazer reports whether this townsperson is one.
func (b *Town) starGazer(id string) bool {
	return b.isTownsfolk(id) && !b.isChild(id) && b.chance("stars/regular/"+id, 0, 100, int64(b.number(starRegular)))
}

// starTurn takes a star-gazer to the telescope on a clear evening, and has
// them look, with somebody they like if there's anyone there.
func (b *Town) starTurn(scope Scope, id string, planned spatialEffect) spatialEffect {
	e, today := b.Entities[id], townDay(b.now)
	if e.SkyDay == today || !b.starGazer(id) || !b.chance("stars/tonight/"+id, uint64(today), 100, int64(b.numberOf(id, starEvening))) {
		return planned
	}
	if dark, clear := b.starsOut(b.now); !dark || !clear || e.WalkWith != nil || !b.footballFree(id, b.now) {
		return planned
	}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if bz.Kind != observatoryKind || !b.shopOpen(bz, b.now) || b.employedAt(bz, id) || b.barred(id, bz, b.now) {
			continue
		}
		look := Proposal{Action: ActionStargaze}
		for _, other := range b.peopleOn(bz.FloorID) {
			if other != b.playerID() && b.likes(id, other) && b.canStargazeWith(id, other) { // The player's asked by nobody, and can ask anyone.
				look.Args.Target = other
				break
			}
		}
		return b.headInto(scope, id, bz, look, planned)
	}
	return planned
}

// headInto takes someone a step nearer a place's inside, and once there has
// them do what they came for.
func (b *Town) headInto(scope Scope, id string, bz *Business, there Proposal, planned spatialEffect) spatialEffect {
	tries := []Proposal{there}
	if here := b.Entities[id].Placement.Cell.FloorID; here != bz.FloorID {
		tries = []Proposal{{Action: ActionGoInto, Args: ActionArgs{Target: bz.FloorID}}}
		if here != b.FloorID {
			tries = slices.Insert(tries, 0, Proposal{Action: ActionGoOut})
		}
	}
	for _, p := range tries {
		p.Scope = scope
		if effect, failure := b.resolveSpatial(id, p); failure == nil && effect.kind != "" {
			return effect
		}
	}
	return planned
}

// starsSeen is somebody else at the telescope, to someone there to see it.
func (b *Town) starsSeen(viewer string, e Event) string {
	if e.Kind != stargazedKind || e.Payload.Verdict == saidNo || viewer == e.ActorID || viewer == e.Payload.Target {
		return ""
	}
	view, err := b.sightOf(e.Scope, viewer)
	if err != nil || !view.hasTarget(e.ActorID) {
		return ""
	}
	line, vars := "stars_seen", map[string]string{"One": capitalize(b.theName(e.ActorID))}
	if e.Payload.Target != "" {
		line, vars["other"] = "stars_seen_two", b.theName(e.Payload.Target)
	}
	return fillVars(b.pickWord(line, e.ActorID+"/"+e.Payload.Target), vars)
}

func (b *Town) validSkies(e SpatialEntity) bool {
	if e.SkyDay < 0 || e.SkySharedDay < 0 || e.Kind != Actor && (e.SkyDay > 0 || e.SkySharedDay > 0 || len(e.Skies) > 0) {
		return false
	}
	for i, key := range e.Skies {
		if _, ok := skySightOf(key); !ok || slices.Contains(e.Skies[:i], key) {
			return false
		}
	}
	return true
}
