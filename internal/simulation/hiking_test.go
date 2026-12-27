// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// A hike walks out along the trail to its end, tiring the hiker as they go;
// mud, snow and frost tire them sooner; worn out, they stop short and say
// so; and the trail's weather is told along the way (hiking.go).
func TestHiking(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 2)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	if b.Trail == nil {
		t.Fatal("no trail")
	}
	e := b.Entities[player]
	e.Asleep, e.Fatigue = false, 0
	b.Entities[player] = e
	if !b.hikeOffered(player) {
		t.Fatal("a hike not offered at home")
	}
	var last Result
	rested := false
	for i := 0; ; i++ {
		last = c.Submit(player, spatialProposal(c, fmt.Sprint("hike-", i), ActionHike, ActionArgs{}))
		if last.Status != "accepted" || !last.ContinueWalk {
			if e := c.town.Entities[player]; !rested && e.Fatigue >= fatigueLimit && e.Placement.Cell != c.town.Trail.far() {
				rested, e.Fatigue = true, 0 // From a home far from the trail, one rest on the way.
				c.town.Entities[player] = e
				continue
			}
			break
		}
		if i > 400 {
			t.Fatal("the hike never ended")
		}
	}
	b = c.town
	end := b.Entities[player]
	if end.Placement.Cell != b.Trail.far() || end.Fatigue == 0 && !rested || b.hikeOffered(player) || end.Hikes != 1 {
		t.Fatal("the hike didn't end at the trail's end, tired:", last.Message, end.Placement.Cell, end.Fatigue)
	}
	if r := c.Submit(player, spatialProposal(c, "hike-again", ActionHike, ActionArgs{})); r.Status == "accepted" {
		t.Fatal("hiked on from the end")
	}

	// Worn out short of the end.
	moveTo(b, player, Placement{Cell: b.Trail.mouth()})
	e = b.Entities[player]
	e.Fatigue, e.Strides = fatigueLimit-1, 11
	b.Entities[player] = e
	for i := 0; ; i++ {
		last = c.Submit(player, spatialProposal(c, fmt.Sprint("spent-", i), ActionHike, ActionArgs{}))
		if last.Status != "accepted" || !last.ContinueWalk || i > 400 {
			break
		}
	}
	if at := c.town.Entities[player].Placement.Cell; at == c.town.Trail.far() || last.Message == "" || c.town.hikeOffered(player) {
		t.Fatal("a worn-out hiker went on, or wasn't told:", last.Message, at)
	}
	if r := c.Submit(player, spatialProposal(c, "spent-again", ActionHike, ActionArgs{})); r.Status == "accepted" {
		t.Fatal("hiked on worn out")
	}

	// Heavy going: a rainy, snowy or frosty hour costs more than a dry one.
	b = c.town
	var wet, dry int64 = -1, -1
	for tick := int64(0); tick < 60*24*120 && (wet < 0 || dry < 0); tick += 60 {
		switch b.weatherAt(tick) {
		case "rain", "snow", "frost":
			if wet < 0 {
				wet = tick
			}
		case "clear":
			if dry < 0 {
				dry = tick
			}
		}
	}
	if wet < 0 || dry < 0 || !b.heavyGoing(wet) || b.heavyGoing(dry) {
		t.Fatal("no wet and dry hours found", wet, dry)
	}
	strides := func(tick int64) int {
		saved := b.now
		defer func() { b.now = saved }()
		b.now = tick
		e := b.Entities[player]
		e.Fatigue, e.Strides, e.Placement.Cell, e.Seated = 0, 0, b.Trail.mouth(), false
		for range 8 {
			effect, fail := b.move(player, e, b.Trail.Way)
			if fail != nil {
				t.Fatal(fail.message)
			}
			e = effect.entity
		}
		return e.Fatigue*b.stridesOf(e) + e.Strides
	}
	if strides(wet) <= strides(dry) {
		t.Fatal("heavy going costs no more:", strides(wet), strides(dry))
	}
	if line := b.trailWeather(b.Trail.square(3), wet); line == "" {
		t.Fatal("no weather on the trail")
	}
	if line := b.trailWeather(b.Homes[0].Outside, wet); line != "" {
		t.Fatal("the trail's weather on the street:", line)
	}
}

// Getting lost: on easy in clear weather nobody loses the path; in fog on a
// hard level hikers do, are told, look for it for a few minutes, find it and
// go on to the end; knowing the way and a careful eye make it rarer
// (hiking.go).
func TestGettingLostOnAHike(t *testing.T) {
	t.Parallel()
	hike := func(level string, weather func(string) bool, seed int64) (lost, end, tried bool) {
		c, err := fullTown(TownSetup{Town: TownLarge, Difficulty: level}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		start := int64(-1)
		for tick := int64(6 * 60); tick < 60*24*200; tick += 60 {
			if weather(b.weatherAt(tick)) {
				start = tick
				break
			}
		}
		if start < 0 {
			return false, false, false // No such weather in this town's first months.
		}
		b.now = start
		moveTo(b, player, Placement{Cell: b.Trail.mouth()})
		e := b.Entities[player]
		e.Asleep, e.Walking, e.WalkingPractice = false, maxWalking, 0
		for i := 0; i < 300; i++ {
			e.Fatigue, e.Strides, e.Exhausted, e.Hungry = 0, 0, false, false // Fresh legs: only the path is being tested.
			b.Entities[player] = e
			effect, fail := b.planHike(player, e)
			if fail != nil {
				t.Log(level, seed, fail.message)
				break
			}
			e = effect.entity
			b.now++
			lost = lost || e.LostUntil != 0
			if e.Placement.Cell == b.Trail.far() {
				return lost, true, true
			}
		}
		return lost, false, true
	}
	lostOnce, foggy := false, 0
	for seed := int64(1); seed <= 4; seed++ {
		if lost, end, _ := hike(Easy, func(w string) bool { return w == "clear" }, seed); lost || !end {
			t.Fatal("lost on easy in clear weather, or never got there, seed", seed, lost, end)
		}
		lost, end, tried := hike(SuperHard, func(w string) bool { return w == "fog" }, seed)
		if tried && !end {
			t.Fatal("never found the path again, seed", seed)
		}
		if tried {
			foggy++
		}
		lostOnce = lostOnce || lost
	}
	if foggy == 0 {
		t.Fatal("no foggy hour in any town")
	}
	if !lostOnce {
		t.Fatal("nobody lost the path in fog on super hard")
	}
}

// Out along the trail there are creatures of its own in the long grass, more
// kinds of animal than in town, and the rare ones turn up more often; the
// town's own are as they were (hiking.go, bugs.go, wildlife.go).
func TestWildlifeOnTheTrail(t *testing.T) {
	t.Parallel()
	rareTown, rareTrail := 0, 0
	for seed := int64(1); seed <= 6; seed++ {
		c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		at := b.Trail.square(3)
		moveTo(b, player, Placement{Cell: at})
		if place := b.bugPlace(player, Observation{ObserverID: player}); place != bugsWild {
			t.Fatal("not the long grass on the trail:", place)
		}
		found := false
		for day := int64(150); day < 240 && !found; day += 3 {
			found = len(b.bugsAbout(bugsWild, tickAt(day, 12*60))) > 0
		}
		if !found {
			t.Fatal("nothing in the long grass all summer, seed", seed)
		}
		town, trail := b.wildResidentsAt(b.FloorID), b.wildResidentsAt(b.Trail.FloorID)
		if len(trail) <= len(town) {
			t.Fatal("no more kinds on the trail than in town", len(trail), len(town))
		}
		rarity := b.phraseBody("wild-rarity", "")
		for _, list := range []struct {
			animals []wildRoutine
			n       *int
		}{{town, &rareTown}, {trail, &rareTrail}} {
			for _, a := range list.animals {
				if strings.Contains(rarity, a.kind+":rare") {
					*list.n++
				}
			}
		}
	}
	if rareTrail <= rareTown {
		t.Fatal("the rare ones no commoner on the trail", rareTrail, rareTown)
	}
}

// Townsfolk hike on their days off: the keen ones only, on a free day, and
// out along the trail by the same hike, resting when their legs give out,
// until they reach its end (hiking.go).
func TestTownsfolkHikeOnDaysOff(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 2)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	hiker, keen := "", 0
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if !b.hiker(id) {
			if b.hikeOuting(id, tickAt(3, 9*60)) {
				t.Fatal("someone who isn't keen went hiking", id)
			}
			continue
		}
		keen++
		if hiker == "" {
			hiker = id
		}
	}
	if keen == 0 || keen == b.townsfolkCount() {
		t.Fatal("hikers:", keen, "of", b.townsfolkCount())
	}
	went := int64(-1)
	for day := int64(1); day <= 60 && went < 0; day++ {
		tick := tickAt(day, 9*60)
		withTraits(b, hiker, func(e *SpatialEntity) {
			e.Asleep, e.Fatigue, e.Strides, e.Exhausted, e.Hungry = false, 0, 0, false, false
		})
		b.now = tick
		if b.hikeOuting(hiker, tick) {
			if !b.dayOff(hiker, day) {
				t.Fatal("a hike on a working day")
			}
			went = day
		}
	}
	if went < 0 {
		t.Fatal("a keen hiker never went in sixty days")
	}
	moveTo(b, hiker, Placement{Cell: b.Trail.mouth()})
	b.now = tickAt(went, 9*60)
	rested := false
	act := func(p Proposal) spatialEffect {
		effect, fail := b.resolveSpatial(hiker, Proposal{Scope: c.scope, Action: p.Action, Args: p.Args})
		if fail != nil {
			return spatialEffect{}
		}
		return effect
	}
	for i := 0; i < 400; i++ {
		e := b.Entities[hiker]
		if b.outingThere(outingHike, e.Placement.Cell) {
			break
		}
		effect, ok := b.hikeStep(hiker, e, act)
		if !ok {
			t.Fatal("the hike stopped short:", e.Placement.Cell, e.Fatigue)
		}
		rested = rested || effect.kind == "actor_rested"
		b.Entities[hiker] = effect.entity
		b.now++
		if i%3 == 0 { // Tire them quickly, so they have to rest on the way.
			withTraits(b, hiker, func(e *SpatialEntity) { e.Fatigue = min(e.Fatigue+2, fatigueLimit) })
		}
	}
	if !b.outingThere(outingHike, b.Entities[hiker].Placement.Cell) || !rested {
		t.Fatal("never reached the end, or never rested:", b.Entities[hiker].Placement.Cell, rested)
	}
}

// Hiking together: "hike with NAME" asks, a friend who's keen says yes, and
// they keep beside the player out along the trail to its end, talking on the
// way; a townsperson can ask the player too, and lead (hiking.go).
func TestHikingTogether(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 2)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	c.clock.tick = tickAt(1, 10*60)
	b.now = c.clock.tick
	me, other := b.playerID(), ""
	for n := 1; n <= b.townsfolkCount() && other == ""; n++ {
		if id := b.TownsfolkID(n); !b.isChild(id) && !b.worksShifts(id) && !b.isStaffMember(id) && !b.onShift(id) {
			other = id
		}
	}
	if other == "" {
		t.Fatal("nobody free")
	}
	start := b.Trail.mouth()
	for id, with := range map[string]string{me: other, other: me} {
		moveTo(b, id, Placement{Cell: start})
		withTraits(b, id, func(e *SpatialEntity) {
			e.Asleep, e.WakeAt, e.Seated, e.Fatigue, e.Strides, e.Exhausted, e.Hungry = false, 0, false, 0, 0, false, false
			e.Strength, e.Walking, e.WalkingPractice, e.SocialWear = 10, maxWalking, 0, 0
		})
		for range 2 * maxAffection {
			b.warmTo(id, with)
			b.trustMore(id, with)
		}
	}
	for b.hikeAnswer(other, me) != "yes" { // Their answer holds for an hour or more.
		if c.clock.tick += 60; c.clock.tick > tickAt(1, 18*60) {
			t.Fatal("a keen close friend never says yes to a hike")
		}
		b.now = c.clock.tick
	}
	r := walkTurnOf(t, c, me, 0, ActionWalkWith, ActionArgs{Target: other, Body: "hike"})
	w := c.town.Entities[other].WalkWith
	if r.Status != "accepted" || w == nil || w.Other != me || !w.Hike || !strings.Contains(r.Message, "beside you") {
		t.Fatal("not hiking together:", r.Message)
	}
	beside := 0
	for i := 1; i <= 120 && c.town.Entities[me].Placement.Cell != c.town.Trail.far(); i++ {
		walkTurnOf(t, c, me, i, ActionHike, ActionArgs{})
		withTraits(c.town, me, func(e *SpatialEntity) { e.Fatigue, e.Strides, e.WalkedCells = 0, 0, 0 })
		if manhattanDistance(c.town.Entities[me].Placement.Cell, c.town.Entities[other].Placement.Cell) <= 2 {
			beside++
		}
	}
	if c.town.Entities[me].Placement.Cell != c.town.Trail.far() || beside < 10 || !c.town.onTrail(c.town.Entities[other].Placement.Cell) {
		t.Fatal("didn't hike together to the end:", beside, c.town.Entities[other].Placement.Cell)
	}
	if strings.Contains(r.Message, "walk-") || strings.Contains(b.hikeAskChoice(me, other).Words, "walk-") {
		t.Fatal("a line not filled:", r.Message, b.hikeAskChoice(me, other).Words)
	}

	// A townsperson asks, and leads.
	b = c.town
	b.now = c.clock.Tick()
	b.endWalk(other, me, b.now, true)
	moveTo(b, me, Placement{Cell: start})
	moveTo(b, other, Placement{Cell: start})
	ask := b.hikeAskChoice(other, me)
	effect := b.walkTalk(other, me, ask)
	event := Event{Kind: effect.kind, ActorID: other, Tick: b.now, Scope: c.scope, Payload: effect.payload}
	b.applySpatial(&event, effect, c.clock)
	if a := b.Entities[me].WalkAsked; a == nil || !a.Hike {
		t.Fatal("the player wasn't asked on a hike")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	yes := b.walkChoices(me, other)
	if len(yes) == 0 || yes[0].Line.Topic != walkTopic+"yes" {
		t.Fatal("no yes to a hike:", yes)
	}
	r = walkTurnOf(t, c, me, 200, ActionWalkWith, ActionArgs{Target: other, Body: "hike"})
	if w := c.town.Entities[other].WalkWith; r.Status != "accepted" || w == nil || !w.Leads || !w.Hike {
		t.Fatal("the townsperson isn't leading a hike:", r.Message)
	}
	b = c.town
	act := func(p Proposal) spatialEffect {
		effect, fail := b.resolveSpatial(other, Proposal{Scope: c.scope, Action: p.Action, Args: p.Args})
		if fail != nil {
			return spatialEffect{}
		}
		return effect
	}
	lead, ok := b.hikeLead(other, b.Entities[other], act)
	if !ok || lead.kind != "actor_moved" || !b.onTrail(lead.entity.Placement.Cell) {
		t.Fatal("the leader doesn't go on along the trail:", lead.kind)
	}
}
