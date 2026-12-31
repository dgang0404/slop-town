// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"slices"
	"strings"
)

// Workers take at most one spatial action in this fixed order, after the
// primary actor. A break decision is logged immediately before its effect.
func (b *Town) advanceResidents(clock *Timeline, primary Event, listener string) ([]Event, []heardSound, error) {
	// Station moves use the same clock as the break that interrupted them.
	saved := b.now
	b.now = clock.Tick()
	defer func() { b.now = saved }()
	posts := b.staffPosts()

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
		if id == primary.ActorID || (primary.Kind == "call_answered" && primary.Payload.Target == id) {
			continue
		}
		if _, r, has := b.nightRoom(id); !has || r.With == "" {
			if b.residentBusy(id, clock.Tick()) || b.castAway(id, clock.Tick()) {
				continue
			}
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
		if did := residentLongAction[effect.kind]; effect.activity == "" {
			b.trackResidentAction(id, did, clock.Tick())
		} else {
			b.trackResidentAction(id, effect.activity, clock.Tick()) // A pack's (activity_time.go).
		}
		if choice != nil && effect.kind != "actor_rested" {
			worker := b.Entities[id]
			worker.SeekingRestSpot = true
			b.Entities[id] = worker
		}
		events = append(events, action)
	}
	// A free spell belongs to the workers only when both finished their other
	// business. Neither gives up movement, an introduction or a needed rest.
	if len(events) == 0 {
		effect := b.residentConversation(primary)
		if effect.kind != "" {
			action := primary.child(primary.Sequence+1, effect.entityID, "spatial", effect.kind, effect.payload)
			if err := b.applySpatial(&action, effect, clock); err != nil {
				return nil, nil, err
			}
			events = append(events, action)
		}
		// The town's tables carry on during the same turn (table_seats.go).
		// While both workers are on, they keep the workers' rhythm; when one
		// is off, or the shift is over, each keeps its own round (step 3,
		// part 3).
		if together := b.workersWorking(primary.Tick) >= 2; effect.kind != "" || !together {
			for _, t := range b.tables() {
				if first, second, ok := b.tablePair(primary, t); !together && (!ok || b.recentConversation(first, second, primary.Tick) || b.recentConversation(second, first, primary.Tick) || b.talkedLately(first, second, primary.Tick) || b.talkedLately(second, first, primary.Tick)) {
					continue
				}
				talk := b.tableTalk(primary, t)
				if talk.kind == "" {
					continue
				}
				action := primary.child(primary.Sequence+uint64(len(events))+1, talk.entityID, "spatial", talk.kind, talk.payload)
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
	goal, station := b.shiftStation(id, clock.Tick())
	actor := b.Entities[id]
	if effect, ok := b.heldAnswerTurn(scope, id); ok {
		return effect, nil, nil // An answer held back a moment ago (held_answer.go).
	}
	if effect, ok := b.introBackTurn(scope, id, clock.Tick()); ok {
		return effect, nil, nil // Their own name, in turn (intro_back.go).
	}
	if effect, ok := b.undertakingTurn(id); ok {
		return effect, nil, nil
	}
	if effect, ok := b.careTurn(id); ok {
		return effect, nil, nil
	}
	if effect, ok := b.yardTurn(id); ok {
		return effect, nil, nil
	}
	if effect, ok := b.drillTurn(id); ok {
		return effect, nil, nil
	}
	if actor.aware() {
		act := func(p Proposal) spatialEffect {
			p.Scope = scope
			effect, failure := b.resolveSpatial(id, p)
			if failure != nil {
				return spatialEffect{}
			}
			return effect
		}
		if effect, ok := b.nightRoomTurn(id, actor, clock.Tick(), act); ok {
			return effect, nil, nil // A room at the inn (night_rooms.go).
		}
	}
	if station != "" && (b.InteriorKind == "fire-station" || b.InteriorKind == "builders-yard") && b.outdoors(actor.Placement.Cell) {
		effect, _ := b.goInto(id, actor, b.InteriorID)
		return effect, nil, nil
	}
	if station == "" {
		return b.afterClosing(scope, id), nil, nil
	}
	if b.InteriorKind == "herb-shop" && actor.Placement.Cell == goal {
		if effect, ok := b.benchTurn(id, actor, clock.Tick()); ok {
			return effect, nil, nil
		}
	}
	if actor.Fatigue < fatigueLimit {
		// The baker checks the workbench during the last quarter of each shift.
		// The visit happens even if nobody filled the order.
		if actor.Placement.Cell == goal && goal == b.frontCell() && !actor.Seated {
			return b.shopfrontIntroduction(scope, id), nil, nil
		}
		return b.stepToward(scope, id, goal), nil, nil
	}
	goal = b.restCell() // The resting place, away from the door (workplace_floor.go).
	return b.restTurn(scope, id, role, clock, goal, b.stepToward(scope, id, goal))
}

// After closing, each worker goes to the resting place behind the prep area
// and sits there until the workplace opens. Getting up in the morning is the
// first step of the routine.
func (b *Town) afterClosing(scope Scope, id string) spatialEffect {
	actor := b.Entities[id]
	if actor.Seated {
		return spatialEffect{}
	}
	back := b.restCell()
	if actor.Placement.Cell != back || actor.Placement.HolderID != "" {
		return b.stepToward(scope, id, back)
	}
	rest, _ := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionRest})
	return rest
}

func (b *Town) restTurn(scope Scope, id, role string, clock *Timeline, goal CellPosition, step spatialEffect) (spatialEffect, *EventPayload, error) {
	actor := b.Entities[id]
	rest, failure := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionRest})
	if failure != nil {
		return step, nil, nil
	}
	if step.kind == "" {
		return rest, nil, nil
	}
	if actor.SeekingRestSpot {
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

// stepToward is one step of a worker's way across the workplace's floor,
// round its walls.
func (b *Town) stepToward(scope Scope, id string, goal CellPosition) spatialEffect {
	at := b.Entities[id].Placement.Cell
	if at == goal {
		return spatialEffect{}
	}
	_, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c == goal })
	if !ok {
		return spatialEffect{}
	}
	effect, _ := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionMove, Args: ActionArgs{Direction: dir}})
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
	if primary.Kind != "actors_conversed" || primary.Payload.Dialogue.Statement.Intent != "answer_first" {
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
		if !b.soundReaches(here, e.Placement.Cell, murmurReach) {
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
	if event.Payload.Dialogue.Statement.Topic != "noon" {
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
	aside, asideLine := heard, b.lineAt("shift-noon", "", nil, wordMoment{person: speaker, tick: b.now})
	if !hasHeard {
		aside, asideLine = missed, b.repeatWords()
	}
	say := func(to, words string) spatialEffect {
		if !b.Entities[to].aware() || !b.soundReaches(b.Entities[speaker].Placement.Cell, b.Entities[to].Placement.Cell, conversationReach) {
			return spatialEffect{}
		}
		if b.alreadyBridged(speaker, to) {
			return spatialEffect{}
		}
		x := Exchange{Words: words, Statement: SpeechLine{Intent: "both"}}
		if hasHeard && words == asideLine {
			x.Statement.Topic = "noon"
		}
		return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: to, Dialogue: x},
			message: b.dialogueMessage(x, b.Entities[to].Name), entityID: speaker, entity: b.Entities[speaker]}
	}
	var effects []spatialEffect
	if b.shiftTalkTo(checkIn.Subject) { // A coworker's check-in, not one overheard from outside (shift_talk.go).
		if effect := say(checkIn.Subject, b.shiftAnswer(speaker)); effect.kind != "" {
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
	if b.famished(speaker) {
		return b.askForFood(speaker, listener, b.askFoodChoice(speaker)) // Talk narrows to asking for food (famished.go).
	}
	if b.famished(listener) {
		return spatialEffect{} // They have only one thing to say, on their own turn.
	}
	if effect, ok := b.playResident(speaker, listener); ok {
		return effect // Agreed play, off screen (agreed_play.go).
	}
	if effect, ok := b.closeResident(speaker, listener); ok {
		return effect // A private evening, off screen (close_company.go).
	}
	if effect, ok := b.openResident(speaker, listener); ok {
		return effect // An open agreement, by the same rules (open_company.go).
	}
	if line, words := b.roughChoice(speaker, listener); words != "" {
		x := Exchange{Words: words, Reply: b.roughReply(speaker, listener), Statement: line}
		return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: listener, Dialogue: x},
			message: b.dialogueMessage(x, b.Entities[listener].Name), entityID: speaker, entity: b.Entities[speaker]}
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

	if effect := b.residentReport(primary.Scope, speaker, listener); effect.kind != "" {
		return effect
	}
	if effect := b.residentReport(primary.Scope, listener, speaker); effect.kind != "" {
		return effect
	}

	view, err := b.Observe(primary.Scope, speaker)
	if err != nil {
		return spatialEffect{}
	}
	if b.canTalk(view, listener) && !b.famished(speaker) {
		if b.Entities[speaker].Outgoing > 0 && b.chance("table/way/"+speaker, uint64(primary.Tick), noticeOutOf, int64(b.Entities[speaker].Careful)) {
			if members := b.tableMembers(view); len(members) >= 2 {
				ways := b.tableWays(speaker, members)
				if len(ways) > 0 {
					line := ways[seededSample(b.Seed, "table/pick/"+speaker, uint64(primary.Tick))%uint64(len(ways))].Line
					switch line.Intent {
					case "ask", "listen_circle", "wait_gap", askQuietlyIntent, drawInIntent, cutInIntent:
						if effect, fail := b.askTable(view, line); fail == nil {
							return effect
						}
					}
				}
			}
		}
		if effect, ok := b.purposeTalk(speaker, listener); ok {
			return effect // The old days, between people who trust each other (purposes.go).
		}
		if c, ok := b.residentSocial(speaker, listener); ok {
			return b.personalExchange(speaker, listener, c)
		}
		if c := b.asideFor(speaker, listener); c.Words != "" {
			return b.sayAside(speaker, listener, c)
		}
	}
	if effect, ok := b.residentFollowUp(view, listener, primary.Tick); ok {
		return effect // What's on their mind, and the thread from it (resident_follow_up.go).
	}
	if c, ok := b.feelBackChoice(speaker, listener); ok {
		return b.feelBack(speaker, listener, c) // Asking after someone who was low (feel_back.go).
	}
	if c, ok := b.worryEndChoice(speaker, listener); ok {
		return b.worryEnd(speaker, listener, c) // Telling how a worry ended (worry.go).
	}
	if c, ok := b.dishChoice(speaker, listener); ok {
		return b.dishBack(speaker, listener, c) // Asking about a meal they saw eaten (dish_back.go).
	}
	if c, ok := b.lookBackChoice(speaker, listener); ok {
		return b.lookBack(speaker, listener, c) // Asking whether a change seen is better (look_back.go).
	}
	if effect, ok := b.wildNews(speaker, listener); ok {
		return effect // An animal seen going home, and where (wildlife_watch.go).
	}
	effect, failure := b.checkIn(view, listener)
	if failure == nil {
		b.residentDelivery(view, listener, &effect)
	}
	return effect
}

func (b *Town) recentConversation(actor, other string, tick int64) bool {
	entries := b.Notebooks[actor]
	// The workers check in at most once per round: eight turns, or half an hour on town time.
	for i := len(entries) - 1; i >= 0 && tick-entries[i].Tick < 2*b.routineLeg(); i-- {
		e := entries[i]
		if e.Subject == other && !e.Overheard && (e.Condition != "" || e.Checked != 0 || e.Witness != "" || (e.Reported != 0)) {
			return true
		}
	}
	return false
}

// talkedLately reports whether these two have spoken together this round
// (half an hour on town time), whatever was said: a pair sitting at a table
// over a game doesn't go over the same ground every minute. The two who keep
// the table have their check-ins to pace them (recentConversation).
func (b *Town) talkedLately(actor, other string, tick int64) bool {
	prefix := url.PathEscape(b.WorldID) + "/"
	if slices.Contains(tableRoles, strings.TrimPrefix(actor, prefix)) || slices.Contains(tableRoles, strings.TrimPrefix(other, prefix)) {
		return false
	}
	entries := b.Notebooks[actor]
	for i := len(entries) - 1; i >= 0 && tick-entries[i].Tick < 2*b.routineLeg(); i-- {
		if e := entries[i]; e.Action == ActionSpeak && !e.Overheard && (e.Subject == other || e.Target == other) {
			return true
		}
	}
	return false
}

// workersWorking is how many of the workplace's staff are working now: in
// their shift's hours, and not on a day off.
func (b *Town) workersWorking(tick int64) int {
	n := 0
	for _, post := range b.staffPosts() {
		id := url.PathEscape(b.WorldID) + "/" + post.LocalID()
		start, end := int64(openingMinute), int64(closingMinute)
		if job, ok := b.WorkJobs[post.Role]; ok {
			start, end = job.Start, job.End
		}
		if minute := b.ClockMinute(tick); minute >= start && minute < end && !b.offWork(id, townDay(tick)) {
			n++
		}
	}
	return n
}
