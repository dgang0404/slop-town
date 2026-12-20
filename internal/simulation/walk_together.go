// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// Walking with someone (docs/plans/travel.md; owner, 20 December 2026). One
// person asks another to come along. They say yes or no by their nature, how
// well they know the one asking, how they feel and whether they're busy. Then
// they keep beside each other a step at a time, and talk on the way. Either
// can leave at any time, without a reason. The player and townsfolk ask,
// answer, lead and follow by the same rules.

// ActionWalkWith asks someone to walk along, or goes along with whoever is
// leading. With Body "part" it ends the walk.
const ActionWalkWith ActionKind = "walk_with"

// SharedWalk is one side of two people walking together.
type SharedWalk struct {
	Other  string
	Leads  bool   `json:",omitempty"`
	Place  string `json:",omitempty"` // Where they're headed, when a townsperson leads: a business's floor.
	Inside bool   `json:",omitempty"` // Headed in, not only to its door.
	From   string `json:",omitempty"` // The building they set out from.
	Since  int64
	Until  int64
	Apart  int64  `json:",omitempty"` // When they lost each other.
	Said   int64  `json:",omitempty"` // When this one last said something on the way.
	Passed string `json:",omitempty"` // The last place they remarked on.
}

// WalkAsk is a question the player hasn't answered yet.
type WalkAsk struct {
	From   string
	Place  string // Where they said they were going.
	Inside bool   `json:",omitempty"`
	Tick   int64
}

const walkTopic = "walk-" // Every line about walking together starts with this.

// The player's answers to being asked along.
var (
	WalkYesLine = SpeechLine{Intent: "personal", Topic: walkTopic + "yes", Tone: "plain"}
	WalkNoLine  = SpeechLine{Intent: "personal", Topic: walkTopic + "no", Tone: "plain"}
)

// walkFree reports whether someone could set off on a walk now.
func (b *Town) walkFree(id string) bool {
	e := b.Entities[id]
	if !e.aware() || e.HeldUntil != 0 || e.WalkWith != nil || e.Fatigue >= fatigueLimit || b.residentBusy(id, b.now) || b.playingSport(id) != "" || b.inFootball(id) {
		return false
	}
	if id == b.playerID() {
		return true // Being late for work is the player's own choice.
	}
	if m := b.Mystery; m != nil && !m.Done && (id == m.Victim || id == m.Culprit) {
		return false
	}
	return b.freeForTrip(id) && !b.famished(id) && !b.bedDue(id, e, b.now) && (b.isTownsfolk(id) || b.castAway(id, b.now))
}

// mayAskToWalk reports whether one could ask the other at all. A child walks
// only with family.
func (b *Town) mayAskToWalk(id, other string) bool {
	if id == other || b.Entities[other].Kind != Actor || !b.walkFree(id) || !b.Entities[other].aware() || b.Entities[other].WalkWith != nil || !b.knowsForTalk(id, other) {
		return false
	}
	return !b.isChild(id) && !b.isChild(other) || b.kin(id, other)
}

// walkAnswer is someone's answer to being asked: "yes", "no", or "busy". They
// mean it for an hour or more, however often they're asked.
func (b *Town) walkAnswer(id, asker string) string {
	if !b.walkFree(id) {
		return "busy"
	}
	e := b.Entities[id]
	if r := e.Bonds[asker]; r.AtOdds || r.Estranged || b.distrusts(id, asker) {
		return "no"
	}
	means := int64(b.rangeFor("walk/means/"+id, 60, 180))
	if b.check("walk/answer/"+id+"/"+asker, uint64(b.now/means), b.rangeFor("walk/target/"+id, 8, 13)+modifier(e.Careful),
		min(e.Affection[asker]/2, 4), e.Trust[asker]/2, modifier(e.Warm), modifier(b.outgoingNow(id)), modifier(b.charmNow(b.Entities[asker])), e.Mood, -e.Fatigue/2) {
		return "yes"
	}
	return "no"
}

// askedToWalk reports whether this person's question still waits for an answer.
func (b *Town) askedToWalk(id, by string) bool {
	a := b.Entities[id].WalkAsked
	return a != nil && a.From == by && b.now-a.Tick <= int64(b.rangeFor("walk/waits/"+by, 5, 10))
}

func (b *Town) walkLine(id, other, key, fallback string) string {
	vars := map[string]string{"who": capitalized(b.theName(other)), "place": ""}
	if w := b.Entities[id].WalkWith; w != nil && w.Place != "" {
		vars["place"] = b.placeName(w.Place)
	}
	return b.lineAt(walkTopic+key, fallback, vars, wordMoment{person: id, key: other, tick: b.now})
}

// walkChoices are the lines about walking together that fit now.
func (b *Town) walkChoices(id, other string) []DialogueChoice {
	line := func(key, fallback string) DialogueChoice {
		return DialogueChoice{Line: SpeechLine{Intent: "personal", Topic: walkTopic + key, Tone: "plain"}, Words: b.walkLine(id, other, key, fallback)}
	}
	if w := b.Entities[id].WalkWith; w != nil {
		if w.Other == other {
			return []DialogueChoice{line("part", "I'll leave you here.")}
		}
		return nil
	}
	if b.askedToWalk(id, other) {
		no := line("no", "Not just now, thanks.")
		if !b.walkFree(id) || !b.walkFree(other) {
			return []DialogueChoice{no}
		}
		return []DialogueChoice{line("yes", "Yes, let's walk."), no}
	}
	if b.mayAskToWalk(id, other) {
		return []DialogueChoice{b.walkAskChoice(id, other)}
	}
	return nil
}

// walkPlace is somewhere worth walking to from here: not the door they're
// standing at, nor where either works. They go in where there's a table and
// it's open; otherwise it's a walk as far as its door.
func (b *Town) walkPlace(id, other string, tick int64) (place string, inside bool) {
	at := b.Entities[id].Placement.Cell
	if bz := b.businessAt(at); bz != nil {
		at = bz.Outside
	}
	var places []string
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		near := bz.Outside.FloorID == at.FloorID && manhattanDistance(bz.Outside, at) <= 5
		if !near && !bz.Shut && !worksAt(bz, id) && !worksAt(bz, other) {
			places = append(places, bz.FloorID)
		}
	}
	if len(places) == 0 {
		return "", false
	}
	slices.Sort(places)
	place = places[seededSample(b.Seed, "walk/place/"+id+"/"+other, uint64(townDay(tick)))%uint64(len(places))]
	return place, b.hasTable(place) && b.placeOpen(place, tick)
}

func (b *Town) walkAskChoice(id, other string) DialogueChoice {
	c := DialogueChoice{Line: SpeechLine{Intent: "personal", Topic: walkTopic + "ask", Tone: "plain"}}
	if id == b.playerID() {
		c.Words = b.walkLine(id, other, "ask", "Will you walk with me?") // The player leads where they like.
		return c
	}
	place, _ := b.walkPlace(id, other, b.now)
	c.Words = b.lineAt(walkTopic+"ask-place", "Will you walk with me to {place}?", map[string]string{"place": b.placeName(place)}, wordMoment{person: id, key: other, tick: b.now})
	return c
}

// walkTalk is asking, answering, or parting.
func (b *Town) walkTalk(id, other string, c DialogueChoice) spatialEffect {
	x := Exchange{Statement: c.Line, Words: c.Words}
	told := ""
	player := b.playerID()
	switch c.Line.Topic {
	case walkTopic + "ask":
		if other == player {
			x.Delivery = "pending"
			break
		}
		x.Delivery = b.walkAnswer(other, id)
		switch x.Delivery {
		case "yes":
			x.Reply = b.walkLine(other, id, "yes", "Yes, let's walk.")
			told = b.walkLine(id, other, "beside", "{who} comes along beside you.")
		case "busy":
			x.Reply = b.walkLine(other, id, "busy", "I can't just now.")
		default:
			x.Reply = b.walkLine(other, id, "no", "Not just now, thanks.")
		}
	case walkTopic + "yes":
		place := ""
		if a := b.Entities[id].WalkAsked; a != nil {
			place = a.Place
		}
		x.Reply = b.walkLine(other, id, "off", "Good. Come on, then.")
		told = b.lineAt(walkTopic+"set-off", "You set off together for {place}. Walk with {who} to keep up.", map[string]string{"place": b.placeName(place), "who": b.theName(other)}, wordMoment{person: id, key: other, tick: b.now})
	case walkTopic + "no":
		x.Reply = b.walkLine(other, id, "fine", "Another time, then.")
	case walkTopic + "part":
		x.Reply = b.walkLine(other, id, "bye", "All right. See you.")
	}
	effect := b.socialEffect(id, other, x)
	if told != "" {
		effect.message += "\n" + told
	}
	return effect
}

// applyWalk is what a line about walking together changes.
func (b *Town) applyWalk(e Event) {
	x := e.Payload.Dialogue
	if x.Statement.Intent != "personal" || !strings.HasPrefix(x.Statement.Topic, walkTopic) {
		return
	}
	saved := b.now
	b.now = e.Tick // Who is busy or due at work is asked of this minute.
	defer func() { b.now = saved }()
	id, other := e.ActorID, e.Payload.Target
	answered := func() {
		me := b.Entities[id]
		me.WalkAsked = nil
		b.Entities[id] = me
	}
	switch x.Statement.Topic {
	case walkTopic + "ask":
		me := b.Entities[id]
		me.WalkAskDays = setDay(me.WalkAskDays, other, townDay(e.Tick))
		b.Entities[id] = me
		switch x.Delivery {
		case "pending":
			them := b.Entities[other]
			place, inside := b.walkPlace(id, other, e.Tick)
			them.WalkAsked = &WalkAsk{From: id, Place: place, Inside: inside, Tick: e.Tick}
			b.Entities[other] = them
		case "yes":
			place, inside := "", false
			if id != b.playerID() {
				place, inside = b.walkPlace(id, other, e.Tick)
			}
			b.startWalk(id, other, place, inside, e.Tick)
		}
	case walkTopic + "yes":
		asked := b.Entities[id].WalkAsked
		answered()
		if asked != nil && b.walkFree(id) && b.walkFree(other) {
			b.startWalk(other, id, asked.Place, asked.Inside, e.Tick)
		}
	case walkTopic + "no":
		answered()
	case walkTopic + "part":
		b.endWalk(id, other, e.Tick, true)
	}
}

func (b *Town) startWalk(leader, other, place string, inside bool, tick int64) {
	a, z := min(leader, other), max(leader, other)
	walk := SharedWalk{Since: tick, Until: tick + int64(b.rangeFor("walk/length/"+a+"/"+z, 25, 70)), Said: tick, From: b.building(b.Entities[leader].Placement.Cell), Place: place, Inside: inside}
	for _, id := range []string{leader, other} {
		w := walk
		w.Other, w.Leads = other, id == leader
		if id == other {
			w.Other = leader
		}
		e := b.Entities[id]
		e.WalkWith, e.WalkAsked, e.Seated = &w, nil, false
		b.Entities[id] = e
	}
}

// endWalk ends a walk for both. One of any length is time well spent, once a
// day with the same person.
func (b *Town) endWalk(id, other string, tick int64, together bool) {
	for _, p := range [][2]string{{id, other}, {other, id}} {
		e := b.Entities[p[0]]
		w := e.WalkWith
		if w == nil || w.Other != p[1] {
			continue
		}
		day := townDay(tick)
		enjoyed := together && !e.Dead && tick-w.Since >= int64(b.rangeFor("walk/enough/"+p[0], 8, 15)) && e.WalkDays[p[1]] != day
		e.WalkWith = nil
		if enjoyed {
			e.WalkDays = setDay(e.WalkDays, p[1], day)
		}
		b.Entities[p[0]] = e
		if enjoyed {
			b.warmTo(p[0], p[1])
		}
	}
}

// building is the home or business someone is in, or "" out of doors.
func (b *Town) building(at CellPosition) string {
	if h := b.homeAt(at); h != nil {
		return h.FloorID
	}
	if bz := b.businessAt(at); bz != nil {
		return bz.FloorID
	}
	return ""
}

// walkEnds is why a walk is over: "arrived", "due", "tired", "time", "home",
// "lost" or "gone", or "" while it goes on.
func (b *Town) walkEnds(id string, tick int64) string {
	w := b.Entities[id].WalkWith
	other := b.Entities[w.Other].WalkWith
	if other == nil || other.Other != id {
		return "gone"
	}
	for _, p := range []string{id, w.Other} {
		e := b.Entities[p]
		if !e.aware() || e.HeldUntil != 0 {
			return "gone"
		}
		if p == b.playerID() {
			continue // They leave when they like.
		}
		switch {
		case b.dueAtWork(p, tick) || b.onShift(p) || b.bedDue(p, e, tick):
			return "due"
		case e.Fatigue >= fatigueLimit:
			return "tired"
		}
	}
	mine, theirs := b.Entities[id].Placement.Cell, b.Entities[w.Other].Placement.Cell
	here, there := b.building(mine), b.building(theirs)
	for _, at := range []CellPosition{mine, theirs} {
		if h := b.homeAt(at); h != nil && h.FloorID != w.From {
			return "home" // One of them has gone in, and the other isn't asked in by walking there.
		}
	}
	switch {
	case here != "" && here == there && here != w.From:
		return "arrived"
	case w.Place != "" && !w.Inside && here == "" && there == "" && b.byDoorOf(w.Place, mine) && b.byDoorOf(w.Place, theirs):
		return "arrived"
	case tick >= w.Until:
		return "time"
	case w.Apart > 0 && tick-w.Apart >= int64(b.rangeFor("walk/lost/"+min(id, w.Other), 5, 12)):
		return "lost"
	}
	return ""
}

func (b *Town) byDoorOf(place string, at CellPosition) bool {
	bz := b.businessOn(place)
	return bz != nil && (at == bz.Outside || manhattanDistance(at, bz.Outside) <= 2 && at.FloorID == bz.Outside.FloorID)
}

// advanceWalks ends the walks that are over, and notices who has lost whom.
func (b *Town) advanceWalks(primary Event, events []Event, tick int64) []Event {
	for _, id := range b.sortedActors() {
		w := b.Entities[id].WalkWith
		if w == nil {
			continue
		}
		other := w.Other
		why := b.walkEnds(id, tick)
		if why == "" {
			mine, theirs := b.Entities[id].Placement.Cell, b.Entities[other].Placement.Cell
			apart := b.building(mine) != b.building(theirs) || mine.FloorID == theirs.FloorID && manhattanDistance(mine, theirs) > 8
			if apart != (w.Apart > 0) {
				next := *w
				next.Apart = 0
				if apart {
					next.Apart = tick
				}
				e := b.Entities[id]
				e.WalkWith = &next
				b.Entities[id] = e
			}
			continue
		}
		b.endWalk(id, other, tick, why != "lost" && why != "gone")
		if why == "arrived" {
			b.staysAwhile(id, tick)
			b.staysAwhile(other, tick)
		}
		actor, target := id, other
		if id == b.playerID() {
			actor, target = other, id
		}
		line := ""
		if target == b.playerID() {
			line = b.walkLine(target, actor, "end-"+why, map[string]string{
				"arrived": "You and {who} are there.", "due": "{who} has somewhere to be, and leaves you here.",
				"tired": "{who} is worn out, and stops here.", "time": "{who} has walked far enough, and says goodbye.",
				"home": "You part from {who} at the door.", "lost": "You've lost {who}.", "gone": "You're not walking with {who} any more.",
			}[why])
		}
		events = append(events, primary.child(primary.Sequence+uint64(len(events))+1, actor, "spatial", "walk_ended", EventPayload{Target: target, Body: line}))
	}
	return events
}

// staysAwhile keeps a townsperson who has walked to a shop or a café there
// for the usual length of a visit, instead of turning straight round.
func (b *Town) staysAwhile(id string, tick int64) {
	e := b.Entities[id]
	bz := b.businessAt(e.Placement.Cell)
	if bz == nil || !b.isTownsfolk(id) || id == b.playerID() || tick < e.VisitUntil {
		return
	}
	day := townDay(tick)
	e.Outing, e.OutingDay, e.VisitedDay, e.VisitUntil = bz.FloorID, day, day, tick+b.visitLength(id, day)
	b.Entities[id] = e
}

// walkTurn is a townsperson's minute on a walk: a step on, a wait for whoever
// is slower, or a few words.
func (b *Town) walkTurn(scope Scope, id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	w := e.WalkWith
	if w == nil || id == b.playerID() {
		return spatialEffect{}, false
	}
	at, theirs := e.Placement.Cell, b.Entities[w.Other].Placement.Cell
	beside := inReach(at, theirs)
	if beside && w.Other != b.playerID() && tick-w.Said >= b.walkSilence(id, w) {
		next := *w
		next.Said = tick
		e.WalkWith = &next
		b.Entities[id] = e
		me, them := b.Entities[id], b.Entities[w.Other]
		talk := b.pairConversation(Event{Scope: scope, Tick: tick}, id, w.Other)
		if talk.kind != "" && talk.entityID == id && talk.payload.Target == w.Other {
			return talk, true
		}
		b.Entities[id], b.Entities[w.Other] = me, them // Nothing new to say this time.
	}
	if !w.Leads {
		if beside {
			return spatialEffect{}, true
		}
		return b.catchUp(id, e, theirs, act), true
	}
	if !beside && (b.building(at) != b.building(theirs) || manhattanDistance(at, theirs) > 2) {
		return spatialEffect{}, true // Waits for them.
	}
	bz := b.businessOn(w.Place)
	if bz == nil || b.building(at) == w.Place {
		return spatialEffect{}, true
	}
	if b.building(at) != "" {
		return act(Proposal{Action: ActionGoOut}), true
	}
	if w.Inside {
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: w.Place}}), true
	}
	next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c == bz.Outside })
	if !ok {
		return spatialEffect{}, true
	}
	effect, _ := b.walkTowards(id, e, next, dir, "", "", false)
	return effect, true
}

// walkSilence is how long someone goes between remarks: less for the outgoing.
func (b *Town) walkSilence(id string, w *SharedWalk) int64 {
	return int64(b.rangeFor("walk/quiet/"+id, 4, 9) - modifier(b.outgoingNow(id)))
}

// catchUp goes after whoever they're walking with, hurrying when they've
// fallen behind: as far in a minute as the other may have come.
func (b *Town) catchUp(id string, e SpatialEntity, theirs CellPosition, act func(Proposal) spatialEffect) spatialEffect {
	at := e.Placement.Cell
	if here, there := b.building(at), b.building(theirs); here != there {
		if here != "" {
			return act(Proposal{Action: ActionGoOut})
		}
		if b.homeAt(theirs) != nil {
			return spatialEffect{}
		}
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: there}})
	}
	squares := 2
	if e.WalkWith.Other == b.playerID() {
		squares = max(squares, b.travelSquares()+1)
	}
	var effect spatialEffect
	for range squares {
		step, ok := b.walkUpTo(id, e, theirs)
		if !ok {
			break
		}
		effect, e = step, step.entity
		if step.kind != "actor_moved" || inReach(e.Placement.Cell, theirs) {
			break // A door opened takes the minute.
		}
	}
	return effect
}

// walkAskTurn is a townsperson with a free minute asking someone along.
func (b *Town) walkAskTurn(id, listener string, tick int64, planned spatialEffect) spatialEffect {
	if planned.kind != "" || !b.smallTalkFree(id, tick) ||
		!b.chance("walk/try/"+id, uint64(tick), uint64(1000), int64(max(1, b.smallTalkChance(id)/4))) || !b.walkFree(id) || len(b.Businesses) == 0 {
		return planned
	}
	e, day := b.Entities[id], townDay(tick)
	if b.homeAt(e.Placement.Cell) != nil {
		return planned
	}
	var near []string
	for _, other := range b.sortedActors() {
		if other == id || !inReach(e.Placement.Cell, b.Entities[other].Placement.Cell) || other == b.playerID() && other != listener {
			continue
		}
		if e.WalkAskDays[other] == day || !b.mayAskToWalk(id, other) || b.avoids(id, other) || b.distrusts(id, other) {
			continue
		}
		if r := e.Bonds[other]; r.AtOdds || r.Estranged {
			continue
		}
		near = append(near, other)
	}
	if len(near) == 0 {
		return planned
	}
	other := near[seededSample(b.Seed, "walk/who/"+id, uint64(tick))%uint64(len(near))]
	if place, _ := b.walkPlace(id, other, tick); place == "" {
		return planned
	}
	return b.walkTalk(id, other, b.walkAskChoice(id, other))
}

// planWalkWith is the walk command: asking someone, saying yes to someone who
// asked, or keeping up with whoever is leading.
func (b *Town) planWalkWith(view Observation, actor SpatialEntity, other string) (spatialEffect, *actionFailure) {
	id := view.ObserverID
	none := func() (spatialEffect, *actionFailure) {
		return spatialEffect{}, b.actionUnavailable("fail-walk-with", "There's nobody here to walk with.")
	}
	if b.Entities[other].Kind != Actor || other == id {
		return none()
	}
	if w := actor.WalkWith; w != nil {
		if w.Other != other {
			return spatialEffect{}, b.actionUnavailable("fail-walk-taken", "You're already walking with someone.")
		}
		if w.Leads {
			return spatialEffect{}, b.actionUnavailable("fail-walk-leading", "You're already walking together. Go where you like, and they'll come along.")
		}
		return b.walkAlong(id, actor), nil
	}
	if !b.canTalk(view, other) {
		return spatialEffect{}, b.walkOverFirst(view, other)
	}
	choices := b.walkChoices(id, other)
	if len(choices) == 0 || choices[0].Line.Topic == walkTopic+"no" {
		return none()
	}
	return b.walkTalk(id, other, choices[0]), nil // Asking, or the yes they're waiting for.
}

// walkAlong is a minute of the player keeping beside whoever leads.
func (b *Town) walkAlong(id string, actor SpatialEntity) spatialEffect {
	other := actor.WalkWith.Other
	theirs := b.Entities[other].Placement.Cell
	act := func(p Proposal) spatialEffect {
		p.Scope = Scope{WorldID: b.WorldID}
		effect, _ := b.planSpatial(Observation{ObserverID: id}, p)
		return effect
	}
	effect := spatialEffect{}
	if !inReach(actor.Placement.Cell, theirs) {
		effect = b.catchUp(id, actor, theirs, act)
	}
	if effect.kind == "" {
		effect = spatialEffect{kind: "actor_waited", entityID: id, entity: actor}
	}
	effect.message = b.walkLine(id, other, "along", "You walk along with {who}.")
	return effect
}

// walkAlone is the player going on alone.
func (b *Town) walkAlone(id string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	w := actor.WalkWith
	if w == nil {
		return spatialEffect{}, b.actionUnavailable("fail-walk-alone", "You aren't walking with anyone.")
	}
	if inReach(actor.Placement.Cell, b.Entities[w.Other].Placement.Cell) && b.Entities[w.Other].aware() {
		return b.walkTalk(id, w.Other, b.walkChoices(id, w.Other)[0]), nil
	}
	message := b.walkLine(id, w.Other, "alone", "You go on alone.")
	actor.WalkWith = nil // The other side ends this same minute (advanceWalks).
	return spatialEffect{kind: "actor_waited", message: message, entityID: id, entity: actor}, nil
}

// walkRemark is what the one walking with the player says on the way. It
// takes nobody's turn and doesn't stop the walk.
func (b *Town) walkRemark(before *Town, player string, tick int64) string {
	w := b.Entities[player].WalkWith
	if w == nil || b.Entities[player].Placement.Cell == before.Entities[player].Placement.Cell {
		return ""
	}
	id := w.Other
	e := b.Entities[id]
	theirs := e.WalkWith
	if theirs == nil || !inReach(e.Placement.Cell, b.Entities[player].Placement.Cell) || tick-theirs.Said < b.walkSilence(id, theirs) {
		return ""
	}
	next := *theirs
	next.Said = tick
	m := wordMoment{person: id, key: player, tick: tick}
	words := ""
	if bz := b.passing(e.Placement.Cell); bz != nil && bz.FloorID != next.Passed && b.building(e.Placement.Cell) == "" {
		next.Passed = bz.FloorID
		words = b.lineAt(walkTopic+"passing", b.oneOf(walkPassing, id, tick), map[string]string{"place": b.placeName(bz.FloorID)}, m)
	} else {
		words = b.lineAt(walkTopic+"remark", b.oneOf(walkRemarks, id, tick), nil, m)
	}
	e.WalkWith = &next
	b.Entities[id] = e
	return b.lineAt(walkTopic+"says", "As you walk, {who} says, “{words}”", map[string]string{"who": b.theName(id), "words": words}, m)
}

// What a companion says in a save made before walking.sql, which keeps its
// own wording.
var (
	walkPassing = []string{"I always slow down going past {place}.", "Somebody ought to wash the step at {place}.", "I can tell the time by who's outside {place}.", "I never know whether to go into {place}."}
	walkRemarks = []string{"It's good to get out.", "I notice more on foot. Doorsteps, mostly.", "You've a longer stride than I have.", "I think better when I'm walking.", "Somebody's cooking onions.", "I used to count the paving stones along here.", "My left shoe squeaks. You'll have noticed."}
)

func (b *Town) oneOf(lines []string, id string, tick int64) string {
	return lines[seededSample(b.Seed, "walk/says/"+id, uint64(tick))%uint64(len(lines))]
}

// passing is the business whose door they're going by.
func (b *Town) passing(at CellPosition) *Business {
	for i := range b.Businesses {
		if out := b.Businesses[i].Outside; out.FloorID == at.FloorID && manhattanDistance(out, at) <= 2 {
			return &b.Businesses[i]
		}
	}
	return nil
}

func (b *Town) validWalk(id string, e SpatialEntity) bool {
	person := func(z string) bool { return z != id && b.Entities[z].Kind == Actor }
	if a := e.WalkAsked; a != nil && (e.Kind != Actor || !person(a.From) || a.Tick <= 0 || b.businessOn(a.Place) == nil) {
		return false
	}
	for _, days := range []map[string]int64{e.WalkDays, e.WalkAskDays} {
		for z, day := range days {
			if !person(z) || day < 1 {
				return false
			}
		}
	}
	w := e.WalkWith
	if w == nil {
		return true
	}
	if e.Kind != Actor || !person(w.Other) || w.Since <= 0 || w.Until <= w.Since || w.Apart < 0 || w.Said < 0 || w.Place != "" && b.businessOn(w.Place) == nil {
		return false
	}
	back := b.Entities[w.Other].WalkWith
	return back != nil && back.Other == id && back.Leads != w.Leads
}

// notAboutWalking leaves out lines only walkAskTurn chooses for townsfolk.
func notAboutWalking(choices []DialogueChoice) []DialogueChoice {
	return slices.DeleteFunc(choices, func(c DialogueChoice) bool { return strings.HasPrefix(c.Line.Topic, walkTopic) })
}
