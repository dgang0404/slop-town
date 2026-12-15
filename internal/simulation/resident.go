// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"slices"
)

// Workers take at most one spatial action in this fixed order, after the
// primary actor. A break decision is logged immediately before its effect.
func (b *Town) advanceResidents(clock *Timeline, primary Event, listener string) ([]Event, []heardSound, error) {
	if b.ContentVersion < residentContentVersion {
		return nil, nil, nil
	}
	posts := b.staffPosts()
	if b.ContentVersion < personalityContentVersion {
		posts = posts[:1]
	}
	var events []Event
	heard := b.soundsDuringAction(nil, primary, primary)
	if effect := b.secondCircle(primary); effect.kind != "" {
		action := primary.child(primary.Sequence+1, effect.entityID, "spatial", effect.kind, effect.payload)
		if err := b.applySpatial(&action, effect, clock); err != nil {
			return nil, nil, err
		}
		events = append(events, action)
	}
	var spoke string
	for _, post := range posts {
		id := url.PathEscape(b.WorldID) + "/" + post.LocalID()
		if !b.sized() && !b.hasPracticeRoster() && id != b.firstWorker("porter") {
			continue
		}
		if id == primary.ActorID || b.castAway(id, clock.Tick()) || !(b.holdsBothCircles(id) || b.missedTheOtherCircle(id)) {
			continue
		}
		for _, effect := range b.residentBothCircles(id) {
			action := primary.child(primary.Sequence+uint64(len(events))+1, id, "spatial", effect.kind, effect.payload)
			if err := b.applySpatial(&action, effect, clock); err != nil {
				return nil, nil, err
			}
			events = append(events, action)
			spoke = id
		}
		if spoke != "" {
			break
		}
	}
	for _, post := range posts {
		role := post.LocalID()
		id := url.PathEscape(b.WorldID) + "/" + role
		if spoke == id {
			continue
		}
		if id == primary.ActorID || (primary.Kind == "call_answered" && primary.Payload.Target == id) || b.residentBusy(id, clock.Tick()) || b.castAway(id, clock.Tick()) {
			continue
		}
		effect, choice, err := b.residentTurn(primary.Scope, role, clock)
		if err != nil {
			return nil, nil, err
		}
		if effect.kind == "" && len(b.Letters) > 0 {
			effect = b.residentMail(id)
		}
		if effect.kind == "" {
			continue
		}
		parent := primary
		if choice != nil {
			parent = primary.child(primary.Sequence+uint64(len(events))+1, id, "personality", "rest_place_chosen", *choice)
			events = append(events, parent)
		}
		action := parent.child(primary.Sequence+uint64(len(events))+1, id, "spatial", effect.kind, effect.payload)
		if err := b.applySpatial(&action, effect, clock); err != nil {
			return nil, nil, err
		}
		heard = b.soundsDuringAction(heard, primary, action)
		b.trackResidentAction(id, residentLongAction[effect.kind], clock.Tick())
		if choice != nil && effect.kind != "actor_rested" {
			worker := b.Entities[id]
			worker.SeekingRestSpot = true
			b.Entities[id] = worker
		}
		events = append(events, action)
	}
	// A free spell belongs to the workers only when both finished their other
	// business. Neither gives up movement, an introduction or a needed rest.
	if b.ContentVersion >= conversationContentVersion && len(events) == 0 {
		if effect := b.residentConversation(primary); effect.kind != "" {
			action := primary.child(primary.Sequence+1, effect.entityID, "spatial", effect.kind, effect.payload)
			if err := b.applySpatial(&action, effect, clock); err != nil {
				return nil, nil, err
			}
			events = append(events, action)
			// The other table carries on during the same turn.
			if talk := b.tableTalk(primary); talk.kind != "" {
				action := primary.child(primary.Sequence+2, talk.entityID, "spatial", talk.kind, talk.payload)
				if err := b.applySpatial(&action, talk, clock); err != nil {
					return nil, nil, err
				}
				events = append(events, action)
			}
		}
	}
	// The townsfolk come and go after everyone else (outings.go).
	return b.advanceTownsfolk(primary, events, heard, clock, listener)
}

// Workers know the route between the shopfront and the prep area. Each leg
// of the routine (four turns, or fifteen minutes on town time) sets the destination. Opening a door costs a turn.
func (b *Town) residentTurn(scope Scope, role string, clock *Timeline) (spatialEffect, *EventPayload, error) {
	id := url.PathEscape(scope.WorldID) + "/" + role
	doorID := url.PathEscape(scope.WorldID) + "/door"
	door := b.Entities[doorID].Placement.Cell
	goal, station := b.shiftStation(id, clock.Tick())
	actor := b.Entities[id]
	if station == "" {
		return b.afterClosing(scope, id, doorID, door), nil, nil
	}
	if b.ContentVersion < restContentVersion || actor.Fatigue < fatigueLimit {
		// The baker checks the workbench during the last quarter of each shift.
		// The visit happens even if nobody filled the order.
		if b.startsWithBaking(b.role(id)) && b.GeneratorVersion >= 4 && b.ContentVersion >= workroomRoundsVersion && b.inWorkroomRound(clock.Tick()) {
			return b.workroomRound(scope, id, doorID, clock), nil, nil
		}
		if b.ContentVersion >= relationshipContentVersion && actor.Placement.Cell == goal && goal.X == door.X-1 && !actor.Seated {
			return b.shopfrontIntroduction(scope, id), nil, nil
		}
		return b.stepToward(scope, id, goal, doorID), nil, nil
	}
	goal.X = door.X + 2 // The resting place behind the prep area.
	return b.restTurn(scope, id, role, clock, goal, b.stepToward(scope, id, goal, doorID))
}

// After closing, each worker goes to the resting place behind the prep area
// and sits there until the bakery opens. Getting up in the morning is the
// first step of the routine.
func (b *Town) afterClosing(scope Scope, id, doorID string, door CellPosition) spatialEffect {
	actor := b.Entities[id]
	if actor.Seated {
		return spatialEffect{}
	}
	back := door
	back.X += 2
	if actor.Placement.Cell != back || actor.Placement.HolderID != "" {
		return b.stepToward(scope, id, back, doorID)
	}
	rest, _ := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionRest})
	return rest
}

// Approach along the main aisle before turning toward the inner door.
func (b *Town) workroomRound(scope Scope, baker, frontDoor string, clock *Timeline) spatialEffect {
	prefix := url.PathEscape(scope.WorldID) + "/"
	inner := prefix + "workroom-door"
	drawer := prefix + "workbench"
	tool := b.Entities[prefix+"order"].RequestedItem
	tick := clock.Tick()

	if b.ContentVersion >= workroomToolUseVersion {
		if b.Entities[tool].Placement.HolderID == baker {
			return b.workroomWithTool(scope, baker, frontDoor, inner, drawer, tool, tick)
		}
		if b.bakerUsedToolThisShift(baker, tick) && b.Entities[tool].Placement.HolderID == drawer {
			if b.actorInWorkroom(baker, prefix) {
				entry := b.Entities[inner].Placement.Cell
				at := b.Entities[baker].Placement.Cell
				if at != entry {
					return b.stepToward(scope, baker, entry, inner)
				}
				p := Proposal{Scope: scope, Action: ActionOpen, Args: ActionArgs{Target: inner}}
				if !b.Entities[inner].Open {
					effect, _ := b.resolveSpatial(baker, p)
					return effect
				}
				aisle := b.Entities[frontDoor].Placement.Cell
				aisle.X = entry.X
				if at != aisle {
					return b.stepToward(scope, baker, aisle, frontDoor)
				}
			}
			return spatialEffect{}
		}
	}

	entry := b.Entities[inner].Placement.Cell
	at := b.Entities[baker].Placement.Cell
	if at.X != entry.X {
		aisle := b.Entities[frontDoor].Placement.Cell
		aisle.X = entry.X
		return b.stepToward(scope, baker, aisle, frontDoor)
	}
	if at != entry {
		return b.stepToward(scope, baker, entry, inner)
	}
	p := Proposal{Scope: scope, Action: ActionOpen, Args: ActionArgs{Target: drawer}}
	if b.Entities[drawer].Open {
		if b.Entities[tool].Placement.HolderID != drawer {
			return spatialEffect{}
		}
		p.Action, p.Args.Target = ActionTake, tool
	}
	effect, _ := b.resolveSpatial(baker, p)
	return effect
}

func workStation(door CellPosition, tick, leg int64) CellPosition {
	if (tick-1)/leg%2 == 1 {
		door.X++
	} else {
		door.X--
	}
	return door
}

func (b *Town) restTurn(scope Scope, id, role string, clock *Timeline, goal CellPosition, step spatialEffect) (spatialEffect, *EventPayload, error) {
	actor := b.Entities[id]
	rest, failure := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionRest})
	if failure != nil {
		return step, nil, nil
	}
	if step.kind == "" && actor.Placement.Cell != goal && b.ContentVersion < personalityContentVersion {
		return step, nil, nil // Historical routine waits for its route to clear.
	}
	if step.kind == "" {
		return rest, nil, nil
	}
	if b.ContentVersion < personalityContentVersion || actor.SeekingRestSpot {
		return step, nil, nil
	}
	// Both resting here and taking a step toward the back are possible.
	stream := "rest-place/" + role
	draw, err := clock.Draw(stream)
	if err != nil {
		return spatialEffect{}, nil, err
	}
	choice := &EventPayload{Stream: stream, Value: draw % 100, Destination: goal}
	if int(choice.Value) < actor.RestInPlacePercent {
		choice.Destination = actor.Placement.Cell
		return rest, choice, nil
	}
	return step, choice, nil
}

func (b *Town) stepToward(scope Scope, id string, goal CellPosition, doorID string) spatialEffect {
	at := b.Entities[id].Placement.Cell
	var dir Direction
	switch {
	case at.Y < goal.Y:
		dir = South
	case at.Y > goal.Y:
		dir = North
	case at.X < goal.X:
		dir = East
	case at.X > goal.X:
		dir = West
	default:
		return spatialEffect{}
	}
	p := Proposal{Scope: scope, Action: ActionMove, Args: ActionArgs{Direction: dir}}
	effect, failure := b.resolveSpatial(id, p)
	if failure != nil && failure.code == "movement_blocked" {
		if next, _ := at.neighbor(dir); next == b.Entities[doorID].Placement.Cell {
			p.Action, p.Args = ActionOpen, ActionArgs{Target: doorID}
			effect, _ = b.resolveSpatial(id, p)
		}
	}
	return effect
}

// A worker with a free turn at the shopfront can introduce themselves to
// someone sharing the spot. Work, travel and fatigue keep their priority.
func (b *Town) shopfrontIntroduction(scope Scope, speaker string) spatialEffect {
	at := b.Entities[speaker].Placement
	var listener string
	for id, e := range b.Entities {
		if id == speaker || e.Kind != Actor || e.Placement != at || e.Seated || b.recognizes(speaker, id) || b.recognizes(id, speaker) {
			continue
		}
		if listener == "" || id < listener {
			listener = id
		}
	}
	if listener == "" {
		return spatialEffect{}
	}
	effect, _ := b.resolveSpatial(speaker, Proposal{Scope: scope, Action: ActionIntroduce, Args: ActionArgs{Target: listener}})
	return effect
}

// Familiar coworkers can talk during a lull. One conversation per pair in
// each round leaves room for the two legs of their work routine.
func (b *Town) secondCircle(primary Event) spatialEffect {
	if b.ContentVersion < answerFirstVersion || primary.Kind != "actors_conversed" || primary.Payload.Dialogue.Statement.Intent != "answer_first" {
		return spatialEffect{}
	}
	busy := map[string]bool{primary.ActorID: true, primary.Payload.Target: true}
	here := b.Entities[primary.ActorID].Placement.Cell
	var idle []string
	for id, e := range b.Entities {
		if !e.aware() || busy[id] {
			continue
		}
		// The other table is nearby: within a murmur of the first circle, not
		// anyone anywhere in town.
		if b.sized() && !b.soundReaches(here, e.Placement.Cell, murmurReach) {
			continue
		}
		idle = append(idle, id)
	}
	slices.Sort(idle)
	var speaker, listener string
	found := false
	for i := 0; i < len(idle) && !found; i++ {
		for j := i + 1; j < len(idle); j++ {
			if b.apartFrom(primary, idle[i], idle[j]) {
				speaker, listener, found = idle[i], idle[j], true
				break
			}
		}
	}
	if !found {
		return spatialEffect{}
	}
	// Both start together. A person already sitting starts too, and the words overlap.
	reply := ""
	if b.Entities[listener].Seated {
		reply = "Hello."
	}
	x := Exchange{Words: "Hello from the other table.", Reply: reply, Statement: SpeechLine{Intent: "aside"}}
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: listener, Dialogue: x},
		message: b.dialogueMessage(x, b.Entities[listener].Name), entityID: speaker, entity: b.Entities[speaker]}
}

func (b *Town) alreadyBridged(owner, to string) bool {
	for _, e := range b.Notebooks[owner] {
		if e.Bridged && e.Subject == to {
			return true
		}
	}
	return false
}

// “At noon” is a light reply for the porter and a heavy one for the baker who hears it.
func (b *Town) weighDeliveryTime(event Event) {
	if b.ContentVersion < answerFirstVersion || event.Payload.Dialogue.Words != "At noon." {
		return
	}
	speaker := b.Entities[event.ActorID].Placement.Cell
	for _, post := range b.staffPosts() {
		id := url.PathEscape(b.WorldID) + "/" + post.LocalID()
		listener := b.Entities[id]
		if id == event.ActorID || !b.supplyContact(id) || !listener.aware() || !b.soundReaches(speaker, listener.Placement.Cell, conversationReach) {
			continue
		}
		listener.Occupied = true
		listener.WeightTurns = b.weightLength()
		b.Entities[id] = listener
	}
}

// A rested resident who can hear both circles answers each one once.
func (b *Town) residentBothCircles(speaker string) []spatialEffect {
	var checkIn, heard, missed NotebookEntry
	var hasCheckIn, hasHeard, hasMissed bool
	for i := len(b.Notebooks[speaker]) - 1; i >= 0; i-- {
		e := b.Notebooks[speaker][i]
		if !hasHeard && e.Aside && !e.Missed {
			heard, hasHeard = e, true
		}
		if !hasMissed && e.Aside && e.Missed {
			missed, hasMissed = e, true
		}
		if !hasCheckIn && e.Overheard && e.Open {
			checkIn, hasCheckIn = e, true
		}
	}
	if !hasCheckIn || (!hasHeard && !hasMissed) {
		return nil
	}
	aside, asideLine := heard, "At noon."
	if !hasHeard {
		aside, asideLine = missed, b.repeatWords()
	}
	say := func(to, words string) spatialEffect {
		if b.sized() && (!b.Entities[to].aware() || !b.soundReaches(b.Entities[speaker].Placement.Cell, b.Entities[to].Placement.Cell, conversationReach)) {
			return spatialEffect{}
		}
		if b.alreadyBridged(speaker, to) {
			return spatialEffect{}
		}
		x := Exchange{Words: words, Statement: SpeechLine{Intent: "both"}}
		return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: to, Dialogue: x},
			message: b.dialogueMessage(x, b.Entities[to].Name), entityID: speaker, entity: b.Entities[speaker]}
	}
	var effects []spatialEffect
	if b.shiftTalkTo(checkIn.Subject) { // A coworker's check-in, not one overheard from outside (shift_talk.go).
		if effect := say(checkIn.Subject, "Two trays."); effect.kind != "" {
			effects = append(effects, effect)
		}
	}
	if effect := say(aside.Subject, asideLine); effect.kind != "" {
		effects = append(effects, effect)
	}
	return effects
}

func (b *Town) apartFrom(primary Event, speaker, listener string) bool {
	speakerView, err := b.sightOf(primary.Scope, speaker)
	if err != nil || !speakerView.hasTarget(listener) || speakerView.hasTarget(primary.ActorID) || speakerView.hasTarget(primary.Payload.Target) {
		return false
	}
	listenerView, err := b.sightOf(primary.Scope, listener)
	if err != nil || !listenerView.hasTarget(speaker) || listenerView.hasTarget(primary.ActorID) || listenerView.hasTarget(primary.Payload.Target) {
		return false
	}
	return true
}

func (b *Town) residentConversation(primary Event) spatialEffect {
	prefix := url.PathEscape(b.WorldID) + "/"
	if b.sized() || b.hasPracticeRoster() {
		var available []string
		for _, post := range b.staffPosts() {
			id := prefix + post.LocalID()
			if id == primary.ActorID || id == primary.Payload.Target || b.onDutyAt(id, primary.Tick) == "" || b.residentBusy(id, primary.Tick) {
				continue
			}
			for _, other := range available {
				if b.Entities[other].Placement.Cell == b.Entities[id].Placement.Cell {
					if effect := b.coworkerConversation(primary, other, id); effect.kind != "" {
						return effect
					}
				}
			}
			available = append(available, id)
		}
		return spatialEffect{}
	}
	baker, porter := b.firstWorker("baker"), b.firstWorker("porter")
	if primary.ActorID == baker || primary.ActorID == porter {
		return spatialEffect{}
	}
	if (primary.Kind == "actors_conversed" || primary.Kind == "call_answered" || primary.Kind == "actor_introduced") &&
		(primary.Payload.Target == baker || primary.Payload.Target == porter) {
		return spatialEffect{}
	}
	station := workStation(b.Entities[prefix+"door"].Placement.Cell, primary.Tick, b.routineLeg())
	if b.Entities[baker].Placement.Cell != station || b.Entities[porter].Placement.Cell != station {
		return spatialEffect{}
	}
	return b.coworkerConversation(primary, baker, porter)
}

func (b *Town) coworkerConversation(primary Event, speaker, listener string) spatialEffect {
	if !b.recognizes(speaker, listener) {
		speaker, listener = listener, speaker
		if !b.recognizes(speaker, listener) {
			return spatialEffect{}
		}
	}
	return b.pairConversation(primary, speaker, listener)
}

// pairConversation is what two people who know each other say when they
// talk: a rumour checked or corrected, a lie confronted, a rumour passed on,
// news, what's on their mind, or how they are. Not again within the round.
func (b *Town) pairConversation(primary Event, speaker, listener string) spatialEffect {
	if b.recentConversation(speaker, listener, primary.Tick) || b.recentConversation(listener, speaker, primary.Tick) {
		return spatialEffect{}
	}
	if effect := b.followUpRumor(primary.Scope, speaker, listener); effect.kind != "" {
		return effect
	}
	if effect := b.followUpRumor(primary.Scope, listener, speaker); effect.kind != "" {
		return effect
	}
	if effect := b.residentCorrection(speaker, listener); effect.kind != "" {
		return effect
	}
	if effect := b.residentCorrection(listener, speaker); effect.kind != "" {
		return effect
	}
	if effect := b.residentConfront(speaker, listener); effect.kind != "" {
		return effect // A lie found out, told to the teller (confront.go).
	}
	if effect := b.residentConfront(listener, speaker); effect.kind != "" {
		return effect
	}
	if b.checksInAfterLoss(speaker, listener, primary.Tick) {
		if view, err := b.Observe(primary.Scope, speaker); err == nil {
			if effect, failure := b.checkIn(view, listener); failure == nil {
				return effect
			}
		}
	}
	for _, pair := range [][2]string{{speaker, listener}, {listener, speaker}} {
		if pass, ok := b.residentPassRumor(pair[0], pair[1], primary.Tick); ok {
			x := Exchange{Statement: SpeechLine{Topic: pass.Witness, Intent: passRumorIntent, Tone: "plain", Source: pass.SourceSequence}, Reply: b.rumorReplyFor(pass.Witness)}
			b.fillPassedRumor(&x, pass, pair[0], pair[1])
			return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: pair[1], Dialogue: x},
				message: b.dialogueMessage(x, b.Entities[pair[1]].Name), entityID: pair[0], entity: b.Entities[pair[0]]}
		}
	}
	if b.ContentVersion >= reportContentVersion {
		if effect := b.residentReport(primary.Scope, speaker, listener); effect.kind != "" {
			return effect
		}
		if effect := b.residentReport(primary.Scope, listener, speaker); effect.kind != "" {
			return effect
		}
	}
	view, err := b.Observe(primary.Scope, speaker)
	if err != nil {
		return spatialEffect{}
	}
	if effect, ok := b.residentFollowUp(view, listener, primary.Tick); ok {
		return effect // What's on their mind, and the thread from it (resident_follow_up.go).
	}
	effect, _ := b.checkIn(view, listener)
	return effect
}

func (b *Town) recentConversation(actor, other string, tick int64) bool {
	entries := b.Notebooks[actor]
	// The workers check in at most once per round: eight turns, or half an hour on town time.
	for i := len(entries) - 1; i >= 0 && tick-entries[i].Tick < 2*b.routineLeg(); i-- {
		e := entries[i]
		if e.Subject == other && !e.Overheard && (e.Condition != "" || e.Checked != 0 || e.Witness != "" || (b.ContentVersion >= reportContentVersion && e.Reported != 0)) {
			return true
		}
	}
	return false
}
