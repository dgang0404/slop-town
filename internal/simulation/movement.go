// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

type Direction string

const (
	North Direction = "north"
	South Direction = "south"
	East  Direction = "east"
	West  Direction = "west"
)

// NewTownCoordinator starts a village with its own clock and geography draw.
func NewTownCoordinator(scope Scope, seed int64) (*Coordinator, error) {
	return (TownSetup{Town: TownVillage}).NewCoordinator(scope, seed) // A new game is a full town; a village is the smallest.
}

func (setup TownSetup) NewCoordinator(scope Scope, seed int64) (*Coordinator, error) {
	c, err := NewCoordinator(scope, seed)
	if err != nil {
		return nil, err
	}
	c.town, err = setup.Generate(scope.WorldID, c.clock)
	if err != nil {
		return nil, err
	}
	return c, nil
}

type spatialEffect struct {
	yieldID  string
	yieldAt  CellPosition
	activity ActionKind // A pack's activity this is the start of, for a townsperson's turn (resident.go).
	kind     string
	payload  EventPayload
	message  string
	entityID string
	entity   SpatialEntity
	host     *doorHost // Who answers a knock, or nil (visit.go).
}

type actionFailure struct {
	code    string
	message string
}

// resolveSpatial plans an action against the actor's view before anyone moves.
func (b *Town) resolveSpatial(actorID string, p Proposal) (spatialEffect, *actionFailure) {
	effect, failure := b.resolveStep(actorID, p)
	if failure == nil {
		effect = b.strideOn(actorID, p, effect) // A runner goes further (running.go).
		if effect.entityID == actorID && effect.entity.Kind == Actor && effect.kind != "actor_moved" && b.limitsCrowds() {
			if fail := b.checkArrival(actorID, &effect); fail != nil {
				return spatialEffect{}, fail
			}
		}
		if effect.yieldID != "" {
			effect.message = "“Excuse me.” Someone steps aside to let you through. " + effect.message
		}
	}
	return effect, failure
}

func (b *Town) resolveStep(actorID string, p Proposal) (spatialEffect, *actionFailure) {
	if b.Entities[actorID].Dead {
		if ask := b.CarryOnAsk(); ask != "" && actorID == b.playerID() {
			return spatialEffect{}, &actionFailure{"actor_unavailable", ask} // carry_on.go
		}
		return spatialEffect{}, b.actionFail("actor_unavailable", "fail-actor-dead", "You can't do anything now.")
	}
	if selfOnly(p.Action) { // Same checks as Observe, without building the scene (test-speed.md).
		actor := b.Entities[actorID]
		if b == nil || !p.Scope.Valid() || p.Scope.WorldID != b.WorldID || actor.Kind != Actor || actor.Placement.HolderID != "" || !b.isFloorCell(actor.Placement.Cell) {
			return spatialEffect{}, b.invalidRequest("fail-invalid-actor", "Invalid acting character.")
		}
		return b.planSpatial(Observation{ObserverID: actorID}, p)
	}
	view, err := b.Observe(p.Scope, actorID)
	if err != nil {
		return spatialEffect{}, b.invalidRequest("fail-invalid-actor", "Invalid acting character.")
	}
	return b.planSpatial(view, p)
}

// selfOnly reports whether planning this action needs only who is acting,
// not what they see: a step, going in or out, travelling, sleeping. Building
// the whole scene for each of these was a fifth of a big town's turn.
func selfOnly(action ActionKind) bool {
	switch action {
	case ActionMove, ActionEnter, ActionGoHome, ActionGoOut, ActionTravel, ActionGoInto, ActionSleep, ActionNap:
		return true
	}
	return false
}

// planSpatial computes the effect without applying it. Discovery and submission
// use the same target selection, movement and interaction rules.
func (b *Town) planSpatial(view Observation, p Proposal) (spatialEffect, *actionFailure) {
	actor := b.Entities[view.ObserverID]
	action, args := p.Action, p.Args
	if actor.HeldUntil > 0 { // In the cell (arrest.go).
		if b.now > 0 && b.now >= actor.HeldUntil {
			return b.release(view.ObserverID, actor, action), nil
		}
		if !heldAllows(action) {
			return spatialEffect{}, b.actionFail("actor_unavailable", "fail-held", "The cell door is locked.")
		}
	}
	if actor.down() && !downAllows(action) {
		return spatialEffect{}, b.actionFail("actor_unavailable", "fail-down", "You're down, and can't get up yet.") // fight.go
	}
	if actor.away(b.now) {
		return b.breakMinute(view.ObserverID, actor), nil
	}
	if b.tableTurn(action) && b.gamePaused(view.ObserverID, b.now) {
		return spatialEffect{kind: "actor_waited", message: b.jobLine(view.ObserverID, "table-wait", nil), entityID: view.ObserverID, entity: actor}, nil
	}
	if kind := action.Hobby(); kind != "" {
		return b.planHobby(view.ObserverID, actor, p, kind)
	}
	if moves, ok := strings.CutPrefix(args.Body, "score"); action == ActionCabinet && ok && (moves == "" || moves[0] == ' ') && actor.Cabinet != nil {
		return b.planCabinetScore(view.ObserverID, moves) // The end of a go on the cabinet (job_cabinet.go); once it's in, the go carries on.
	}
	if effect, ok := b.busyMinute(view.ObserverID, action); ok {
		return effect, nil
	}
	if a, ok := b.extraActivity(action); ok {
		return b.planActivity(view.ObserverID, actor, p, a)
	}
	if action == ActionUse && p.ByName && args == (ActionArgs{Target: "mirror"}) && !b.carriesMirror(view.ObserverID) {
		return b.planWash(view.ObserverID, actor, ActionMirror, false) // The one on the wall (washing.go).
	}
	switch action {
	case ActionApply:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, &actionFailure{"invalid_request", b.jobLine(view.ObserverID, "apply-where", nil)}
		}
		return b.applyFor(view.ObserverID, b.now)
	case ActionTrain:
		return b.planTrain(view, p, actor) // master.go
	case ActionCall:
		return b.phoneCall(view, p)
	case ActionPost, ActionReadLetter:

		if action == ActionPost {
			return b.postLetter(view.ObserverID, p)
		}
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-read-letter-args", "Use read letter to open your next envelope.")
		}
		return b.readLetter(view.ObserverID)
	case ActionEmerge:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-emerge-args", "Come out takes no arguments.")
		}
		if actor.HiddenBehind == "" {
			return spatialEffect{}, b.actionUnavailable("fail-already-in-open", "You are already out in the open.")
		}
		cover := b.Entities[actor.HiddenBehind]
		actor.HiddenBehind = ""
		return spatialEffect{kind: "actor_emerged", message: b.emergeBesideMessage(cover.Name), entityID: view.ObserverID, entity: actor}, nil
	case ActionShout:
		return b.shout(view, p, actor) // alarm.go
	case ActionJoinLaw:
		return b.joinLaw(view, p, actor) // join_law.go
	case ActionRefuse:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-refuse-args", "Refuse takes no arguments.")
		}
		if actor.Demand != nil {
			return b.planAnswer(view.ObserverID, actor, false) // brawl_rackets.go
		}
		return b.refuse(view, actor) // rewind.go
	case ActionListen:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-listen-args", "Listen takes no arguments.")
		}

		if line, ok := b.hearWildlife(view.ObserverID, &actor); ok {
			return spatialEffect{kind: "actor_listened", message: line, entityID: view.ObserverID, entity: actor}, nil // An animal heard (wildlife_watch.go).
		}
		return spatialEffect{kind: "actor_listened", message: b.listenMomentMessage(), entityID: view.ObserverID, entity: actor}, nil
	case ActionWildlife:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.actionUnavailable("wild-inside", "Go outside to look for wildlife.")
		}
		effect, failure := b.watchWildlife(view.ObserverID)
		if failure == nil && effect.kind == "wildlife_watched" && b.bugPlace(view.ObserverID, view) != "" {
			// No animal about: perhaps a bug, though a look for bugs does better (wildlife_watch.go).
			if bug, fail := b.lookForBugsWith(view, effect.entity, -wildBugLess); fail == nil && bug.payload.Body != "" {
				return bug, nil
			}
		}
		return effect, failure
	case ActionYard:
		if p.ByName || args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.actionUnavailable("yard-wait", "There is no yard work here now.")
		}
		return b.yardAction(view.ObserverID, args.Body)
	case ActionCare:
		if p.ByName || args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.actionUnavailable("ward-unavailable", "That is unavailable.")
		}
		return b.careAction(view.ObserverID, args.Body)
	case ActionJobs:
		if p.ByName || args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.actionUnavailable("ward-unavailable", "That is unavailable.")
		}
		return b.jobsAction(view.ObserverID, args.Body)
	case ActionFuneral:
		if p.ByName || args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.actionUnavailable("ward-unavailable", "That is unavailable.")
		}
		return b.funeralAction(view.ObserverID, args.Body)
	case ActionDrill:
		if p.ByName || args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.actionUnavailable("bucket-drill-wait", "There is no drill here now.")
		}
		return b.drillAction(view.ObserverID, args.Body)
	case ActionHerbs:
		if p.ByName || args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.actionUnavailable("herb-missing", "You do not have what you need for that.")
		}
		return b.useHerbs(view.ObserverID, args.Body)
	case ActionFlowers:
		if p.ByName || args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.actionUnavailable("flower-busy", "This is a bad moment for flowers.")
		}
		return b.arrangeFlowers(view.ObserverID, args.Body)
	case ActionRename:
		if p.ByName || args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.actionUnavailable("rename-bad", "A name is letters, with spaces, hyphens or apostrophes between, up to 40 of them.")
		}
		return b.renameTo(view.ObserverID, args.Body)
	case ActionGarden:
		if p.ByName || args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.actionUnavailable("garden-fail", gardenFail)
		}
		return b.gardenAction(view.ObserverID, args.Body)
	case ActionPlot:
		if p.ByName || args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.actionUnavailable("plot-fail", plotFail)
		}
		return b.plotAction(view.ObserverID, args.Body)
	case ActionPet:
		if p.ByName || args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.actionUnavailable("pet-failed", petFail)
		}
		return b.petAction(view.ObserverID, args.Body)
	case ActionBugs:
		if args.Body != "" && !p.ByName && args == (ActionArgs{Body: args.Body}) {
			return b.bugAction(view.ObserverID, args.Body)
		}
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-search-args", "Search takes no arguments.")
		}
		return b.lookForBugs(view, actor) // bugs.go
	case ActionWalkWith: // walk_together.go
		if !p.ByName && args == (ActionArgs{Body: "part"}) {
			return b.walkAlone(view.ObserverID, actor)
		}
		if !validID(args.Target) || args != (ActionArgs{Target: args.Target, Body: args.Body}) || args.Body != "" && args.Body != "run" && args.Body != "hike" {
			return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
		}
		if args.Body == "hike" && actor.WalkWith != nil && slices.Contains(b.walkCompany(view.ObserverID), args.Target) {
			return b.planHikeWith(view, actor, args.Target) // hiking.go
		}
		if w := actor.WalkWith; w != nil && slices.Contains(b.walkCompany(view.ObserverID), args.Target) {
			return b.planWalkWith(view, actor, args.Target, args.Body == "run") // Even round a corner from them.
		}
	case ActionRun: // running.go
		if p.ByName || args != (ActionArgs{Body: args.Body}) || args.Body != "" && args.Body != "stop" {
			return spatialEffect{}, b.invalidRequest("fail-run-args", "Run takes no arguments, or stop.")
		}
		return b.planRun(view.ObserverID, actor, args.Body == "stop")
	case ActionToilet:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-toilet-args", "Going to the toilet takes no arguments.")
		}
		return b.goToToilet(view.ObserverID, actor) // toilet.go
	case ActionPlayPiece:
		if args.Target != "" { // Joining in with somebody (playing_together.go).
			if !validID(args.Target) || args != (ActionArgs{Target: args.Target}) {
				return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
			}
			break
		}
		if p.ByName || args.Body == "" || args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-piece-args", "Say play piece and its name.")
		}
		return b.planPiece(view.ObserverID, actor, args.Body) // playing_music.go
	case ActionPlaySong, ActionStopSong:
		if p.ByName || args != (ActionArgs{Body: args.Body}) || (args.Body == "") != (action == ActionStopSong) {
			return spatialEffect{}, b.invalidRequest("fail-song-args", "Say play song and its name, or stop the music.")
		}
		return b.planSong(view.ObserverID, actor, args.Body) // songs.go
	case ActionWash, ActionBathe, ActionMirror:
		if p.ByName || args != (ActionArgs{Body: args.Body}) || args.Body != "" && (action != ActionMirror || args.Body != "tidy") {
			return spatialEffect{}, b.invalidRequest("fail-wash-args", "Just say wash, have a bath, look at myself or tidy my hair.")
		}
		return b.planWash(view.ObserverID, actor, action, args.Body == "tidy") // washing.go
	case ActionSearch:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-search-args", "Search takes no arguments.")
		}
		return b.search(view, actor) // look_around.go
	case ActionWait:
		return b.planWait(view, p)
	case ActionRest:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-rest-args", "Rest takes no arguments.")
		}

		recovery := EventPayload{
			ReliefStarted:     actor.Fatigue == fatigueLimit,
			EndurancePractice: b.restLegs(&actor),
		}
		actor.Fatigue, actor.Strides, actor.Seated, actor.SeekingRestSpot = 0, 0, !actor.down(), false
		actor.HiddenBehind = ""
		var message string
		if actor.down() {
			message = b.phrase("rest-down", "You rest where you fell.")
		} else {
			message = b.restMessage(view.ObserverID) + b.washOffer(view.ObserverID, actor)
		}
		return spatialEffect{kind: "actor_rested", payload: recovery, message: message, entityID: view.ObserverID, entity: actor}, nil
	case ActionWork:
		if p.ByName || !validTaskMode(args.Stream) || args.Until != "" && args.Until != "shift" || args != (ActionArgs{Stream: args.Stream, Task: args.Task, Body: args.Body, Until: args.Until}) {
			return spatialEffect{}, b.namedActionFail("invalid_request", "fail-work-args", "Type work, or the work's own words, such as "+b.MakingWords()+".", b.makingWords(nil))
		}
		return b.doWork(actor, view, args) // work.go
	case ActionStudy:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-read-now", "You can't settle to read just now.")
		}
		return b.planStudy(view.ObserverID) // reading.go
	case ActionFootball:
		if args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-football", "Nobody here is free for a game.")
		}
		return b.planFootball(view.ObserverID, args.Body) // football.go
	case ActionSport:
		if p.ByName || args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, sportError()
		}
		return b.planSport(view.ObserverID, args.Body)
	case ActionCricket:
		if args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-cricket", "Nobody here is free for a game.")
		}
		return b.planCricket(view.ObserverID, args.Body) // cricket.go
	case ActionHike:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-hike-none", "There's no path out of town to walk.")
		}
		return b.planHike(view.ObserverID, actor) // hiking.go
	case ActionGoSpot:
		if p.ByName || args != (ActionArgs{Body: args.Body}) || args.Body != spotPlot && args.Body != spotPost && args.Body != spotLarder && args.Body != "boxing" {
			return spatialEffect{}, b.invalidRequest("fail-spot-post", "There's nowhere here that's yours to work at.")
		}
		return b.planOwnSpot(view.ObserverID, actor, args.Body) // day_blocks.go
	case ActionGoField:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-field", "There is no sports field here.")
		}
		return b.planField(view.ObserverID, actor) // cricket.go
	case ActionPoker:
		if args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-poker", "There is no table free for a hand of poker.")
		}
		return b.planPoker(view.ObserverID, args.Body) // holdem.go
	case ActionPerform:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-perform", "There isn't a chance for that just now.")
		}
		return b.planPerform(view.ObserverID) // hobby_show.go
	case ActionBridge:
		if args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-bridge", "There is no table free for cards.")
		}
		return b.planBridge(view.ObserverID, args.Body) // bridge_play.go
	case ActionCards:
		if args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-euchre", "There is no table free for cards.")
		}
		return b.planCards(view.ObserverID, args.Body) // cards.go
	case ActionDominoes:
		if args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-dominoes", "There is no table free for dominoes.")
		}
		return b.planDominoes(view.ObserverID, args.Body) // dominoes.go
	case ActionPitchIn:
		return b.planPitchIn(view.ObserverID) // shift_moments.go
	case ActionBank:
		if args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-bank-how", "Say how much: bank save 10, or bank take out 10.")
		}
		return b.planBank(view.ObserverID, args.Body) // bank.go
	case ActionInnRoom:
		if args != (ActionArgs{Target: args.Target}) {
			return spatialEffect{}, b.invalidRequest("fail-inn-args", "Use take a room, or take a room with NAME.")
		}
		return b.planInnRoom(view.ObserverID, args.Target) // inn.go
	case ActionEyeTest:
		if args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-eyes-args", "Use eye test, or have glasses made.")
		}
		return b.planEyeTest(view.ObserverID, args.Body) // spectacles.go
	case ActionDentist:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-tooth-shut", "You can do that at the dentist's, while it's open.")
		}
		return b.planDentist(view.ObserverID, actor) // teeth.go
	case ActionLaunder, ActionCollect:
		if args != (ActionArgs{Body: args.Body}) || action == ActionCollect && args.Body != "" {
			return spatialEffect{}, b.invalidRequest("fail-laundry-where", "You can wash your clothes at home, or at the laundry while it's open.")
		}
		if action == ActionCollect {
			return b.planCollect(view.ObserverID, actor)
		}
		return b.planLaunder(view.ObserverID, actor, args.Body) // laundry.go
	case ActionShiftTrade:
		if args != (ActionArgs{Target: args.Target, Body: args.Body, Stream: args.Stream, Place: args.Place}) || len(args.Body) > 60 || len(args.Place) > 80 || (args.Target == "") != slices.Contains([]string{coverYes, coverNo, coverOff}, args.Stream) || args.Target != "" && !validID(args.Target) {
			return spatialEffect{}, b.invalidRequest("fail-cover-args", "Say who, and which day: ask them to take my shift Thursday for 5, or take their shift Thursday.")
		}
		if args.Target == "" {
			return b.planShiftTrade(view, actor, args) // shift_trade.go
		}
	case ActionTimeOff:
		if args != (ActionArgs{Body: args.Body, Stream: args.Stream}) || len(args.Body) > 60 || args.Stream != "" && args.Stream != timeOffCancel {
			return spatialEffect{}, b.invalidRequest("fail-time-off-when", "Say which day: time off tomorrow, time off Thursday, or time off 3 days from 14 July.")
		}
		return b.planTimeOff(view.ObserverID, actor, args) // time_off.go
	case ActionSing:
		if args != (ActionArgs{Target: args.Target, Body: args.Body, Stream: args.Stream}) || args.Target != "" && !validID(args.Target) || args.Stream != "" && args.Stream != singStop {
			return spatialEffect{}, b.invalidRequest("fail-sing-unknown", "You don't know how that one goes.")
		}
		if args.Target == "" {
			return b.planSing(view.ObserverID, actor, args) // singing.go
		}
	case ActionLetIn, ActionLeaveDoor:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.actionFail("target_unavailable", "fail-door-nobody", "There's nobody at the door.")
		}
		return b.planAnswerDoor(view.ObserverID, actor, action) // door_knock.go
	case ActionWearGlasses:
		if args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-glasses-args", "Use take off my glasses, or put on my glasses.")
		}
		return b.planWearGlasses(view.ObserverID, args.Body) // glasses.go
	case ActionCabinet:
		if args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-cabinet-game", "The cabinet hasn't a game by that name.")
		}
		return b.planCabinet(view.ObserverID, strings.TrimSpace(strings.ToLower(args.Body))) // job_cabinet.go
	case ActionClass:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-class", "There's no class on here just now.")
		}
		return b.planClass(view.ObserverID, actor) // hall_class.go
	case ActionGift:
		if !validID(args.Container) || args.Target != "" && !validID(args.Target) || args != (ActionArgs{Target: args.Target, Container: args.Container}) {
			return spatialEffect{}, b.invalidRequest("fail-give-args", "Choose an item and someone to give it to.")
		}
		var failure *actionFailure
		if args.Container, failure = b.selectTarget(view, args.Container, p.ByName, p.Observed.Container); failure != nil {
			return spatialEffect{}, failure
		}
		if args.Target != "" {
			if args.Target, failure = b.selectTarget(view, args.Target, p.ByName, p.Observed.Target); failure != nil {
				return spatialEffect{}, failure
			}
		}
		return b.planGift(view.ObserverID, actor, args.Target, args.Container) // presents.go
	case ActionStall:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-stall", "You can rent a stall at the market hall, while it's open.")
		}
		return b.planStall(view.ObserverID, actor) // market_stall.go
	case ActionChainPart: // chain_parts.go
		if args != (ActionArgs{Body: args.Body}) || args.Body != partPack && args.Body != partPutOut {
			return spatialEffect{}, b.invalidRequest("fail-chain-part", "There's nothing of yours to do with that just now. “shift” says what's yours today.")
		}
		return b.planChainPart(view.ObserverID, actor, args.Body)
	case ActionBreakPart, ActionMendPart: // building_parts.go
		if args.Body == "" || args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("part-args", "Say which part of the building: the door, the window or the wall.")
		}
		if action == ActionMendPart {
			effect, no := b.planMendPart(view.ObserverID, actor, args.Body)
			return b.hammering(view.ObserverID, effect), no // building_noise.go
		}
		return b.planBreakPart(view.ObserverID, actor, args.Body)
	case ActionGather:
		if args.Body == "" || args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-gather-args", "Use gather and what you're after, where there is some.") // gathering.go
		}
		return b.planGather(view.ObserverID, actor, args.Body)
	case ActionTakeDown:
		if args != (ActionArgs{Body: args.Body}) || len(args.Body) > longestRuinName {
			return spatialEffect{}, b.invalidRequest("fail-ruin-where", "You'd need to be outside a house or a shop, at the door.") // building_ruin.go
		}
		effect, no := b.planTakeDown(view.ObserverID, actor, args.Body)
		return b.hammering(view.ObserverID, effect), no // building_noise.go
	case ActionMoveIn:
		if args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-move-in-none", "You've no new house to move into.") // building_home.go
		}
		return b.planMoveIn(view.ObserverID, actor)
	case ActionBuild:
		if args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-build-site", "You'd need to be at a plot of your own. They're asked for at the hall.") // building_site.go
		}
		effect, no := b.planBuild(view.ObserverID, actor, args.Body)
		return b.hammering(view.ObserverID, effect), no // building_noise.go
	case ActionMake:
		if args.Body == "" || args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-make-args", "Use make and what you want to make, at the bench for it.") // crafting.go
		}
		return b.planMake(view.ObserverID, actor, args.Body)
	case ActionMend:
		if !validID(args.Target) || args != (ActionArgs{Target: args.Target, Body: args.Body}) || args.Body != "" && args.Body != mendTrade {
			return spatialEffect{}, b.invalidRequest("fail-mend-args", "Use mend and a thing you have, or have a thing mended.") // condition.go
		}
	case ActionStallPut:
		if !validID(args.Target) || args != (ActionArgs{Target: args.Target, Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
		}
	case ActionStory, ActionSong:
		if args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-fire", "Stories and songs are for the inn, by the fire, of an evening.")
		}
		return b.planFireside(view.ObserverID, actor, p.Action) // fireside.go
	case ActionStargaze:
		if args != (ActionArgs{Target: args.Target, Body: args.Body}) || args.Target != "" && !validID(args.Target) {
			return spatialEffect{}, b.invalidRequest("fail-stars", "There's no telescope to look through here just now.")
		}
		if args.Target != "" {
			var failure *actionFailure
			if args.Target, failure = b.selectTarget(view, args.Target, p.ByName, p.Observed.Target); failure != nil {
				return spatialEffect{}, failure
			}
		}
		return b.planStargaze(view.ObserverID, actor, args.Target, args.Body) // night_sky.go
	case ActionSwim:
		if p.ByName || args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-swim", "There's nowhere to swim here just now.")
		}
		return b.planSwim(view.ObserverID, actor, args.Body) // swimming.go
	case ActionKitchen:
		if args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-kitchen", "The kitchen at the hall isn't serving just now.")
		}
		return b.planKitchen(view.ObserverID) // council_kitchen.go
	case ActionCouncil:
		if args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-council", "There's no meeting here just now.")
		}
		return b.planCouncil(view.ObserverID, args.Body) // council_meeting.go
	case ActionBingo:
		if args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-bingo", "Bingo isn't on here just now.")
		}
		return b.planBingo(view.ObserverID, args.Body) // bingo.go
	case ActionAskTable:
		if p.ByName || args != (ActionArgs{Speech: args.Speech}) {
			return spatialEffect{}, b.invalidRequest("fail-ask-table-args", "Choose a line to say to the group.")
		}
		return b.askTable(view, args.Speech)
	case ActionEnter:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-enter-args", "Enter takes no arguments.")
		}
		return b.enter(view.ObserverID, actor)
	case ActionGoHome, ActionGoOut:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-home-out-args", "Going home or out takes no arguments.")
		}
		if p.Action == ActionGoHome {
			return b.goHome(view.ObserverID, actor)
		}
		return b.goOut(view.ObserverID, actor)
	case ActionTravel:
		if p.ByName || args != (ActionArgs{Target: args.Target}) {
			return spatialEffect{}, b.invalidRequest("fail-travel-args", "Choose a place to travel to.")
		}
		return b.travel(view.ObserverID, actor, b.resolveWorkplace(args.Target))
	case ActionGoInto:
		if p.ByName || args != (ActionArgs{Target: args.Target}) {
			return spatialEffect{}, b.invalidRequest("fail-go-into-args", "Choose a place to go into.")
		}
		return b.goInto(view.ObserverID, actor, b.resolveWorkplace(args.Target))
	case ActionSleep, ActionNap:
		if p.ByName || args != (ActionArgs{Minutes: args.Minutes}) || (args.Minutes != 0 || action == ActionNap) && !b.sleepLengthOn() {
			if action == ActionNap {
				return spatialEffect{}, b.invalidRequest("fail-unknown-action", "Unknown spatial action.")
			}
			return spatialEffect{}, b.invalidRequest("fail-sleep-args", "Sleep takes no arguments.")
		}
		if failure := b.checkSleepLength(action, args.Minutes); failure != nil {
			return spatialEffect{}, failure
		}
		return b.sleep(view.ObserverID, actor, action == ActionNap)
	case ActionMove:
		if p.ByName || args != (ActionArgs{Direction: args.Direction}) {
			return spatialEffect{}, b.invalidRequest("fail-move-args", "Movement takes one direction.")
		}
		return b.move(view.ObserverID, actor, args.Direction)
	case ActionSpeak:
		args.Said = b.saidAllowed(args) // Own words the town doesn't take are left unsaid (everyday_voice.go).
		if !validID(args.Target) || args != (ActionArgs{Target: args.Target, Speech: args.Speech, Said: args.Said}) {
			return spatialEffect{}, b.invalidRequest("fail-speak-args", "Choose a listener and a line to say.")
		}
	case ActionPut:
		if !validID(args.Target) || !validID(args.Container) || args != (ActionArgs{Target: args.Target, Container: args.Container}) {
			return spatialEffect{}, b.invalidRequest("fail-put-args", "Choose an item and a destination container.")
		}
	case ActionGive, ActionSell:
		if !validID(args.Target) || !validID(args.Container) || args != (ActionArgs{Target: args.Target, Container: args.Container}) {
			return spatialEffect{}, b.invalidRequest("fail-give-args", "Choose an item and someone to give it to.")
		}
	case ActionAccuse:
		if !validID(args.Target) || args != (ActionArgs{Target: args.Target, Place: args.Place, Weapon: args.Weapon}) {
			return spatialEffect{}, b.invalidRequest("fail-accuse-args", "Accuse someone, saying where and with what.")
		}
	case ActionEat:
		if !b.eats() {
			return spatialEffect{}, b.invalidRequest("fail-unknown-action", "Unknown spatial action.")
		}
		if !validID(args.Target) || args != (ActionArgs{Target: args.Target}) {
			return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
		}
	case ActionUse, ActionRead:
		if !validID(args.Target) || args != (ActionArgs{Target: args.Target}) {
			return spatialEffect{}, b.invalidRequest("fail-use-args", "Choose one thing to use.")
		}

	case ActionAttack:
		if !validID(args.Target) || args != (ActionArgs{Target: args.Target, Body: args.Body}) || args.Body != "" && (args.Body != heavyBlow || !b.brawls()) {
			return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
		}
	case ActionCast:
		if !validID(args.Target) || args != (ActionArgs{Target: args.Target, Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
		}
	case ActionSwitch:
		if args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
		}
		return b.planSwitch(view.ObserverID, actor, args.Body) // brawl_magic.go
	case ActionPower:
		if args != (ActionArgs{Target: args.Target}) {
			return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
		}
		return b.planPower(view, actor, args.Target, p.ByName) // brawl_magic.go
	case ActionLand:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
		}
		return b.planLand(view.ObserverID, actor) // brawl_magic.go
	case ActionDefend:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
		}
		return b.planDefend(view.ObserverID, actor) // brawl.go
	case ActionPayUp:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
		}
		return b.planAnswer(view.ObserverID, actor, true) // brawl_rackets.go
	case ActionSmash:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
		}
		return b.planSmash(view.ObserverID, actor) // brawl_rackets.go
	case ActionRansack:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
		}
		return b.planRansack(view.ObserverID, actor) // brawl_burglars.go
	case ActionOpenChest:
		if p.ByName || args != (ActionArgs{Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
		}
		return b.planChest(view.ObserverID, actor, args.Body) // brawl_chests.go
	case ActionEnterRing, ActionGiveIn: // brawl_ring.go
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
		}
		if action == ActionGiveIn {
			return b.planGiveIn(view.ObserverID, actor)
		}
		return b.planEnterRing(view.ObserverID, actor)
	case ActionMusic:
		if args != (ActionArgs{Target: args.Target, Body: args.Body, Stream: args.Stream, Place: args.Place}) || args.Place != "" && args.Place != musicRecord || args.Target != "" && !validID(args.Target) ||
			args.Stream == musicOrder && (args.Target != "" || args.Body == "") || args.Stream != musicOrder && (args.Target == "" || args.Body == "") != (args.Stream == musicYes || args.Stream == musicNo) {
			return spatialEffect{}, b.invalidRequest("fail-music-args", "Say who, and which piece.")
		}
		if args.Target == "" {
			return b.planMusic(view, actor, args) // music_passed.go
		}
	case ActionBand:
		if args != (ActionArgs{Target: args.Target, Body: args.Body, Stream: args.Stream}) || args.Target != "" && !validID(args.Target) || args.Target == "" && (args.Stream == bandStart || args.Stream == bandAsk || args.Stream == bandOut || args.Stream == bandGig) {
			return spatialEffect{}, b.invalidRequest("fail-band-args", "Say start a band with somebody called a name, ask somebody to join the band, name the band, or leave it.")
		}
		if args.Target == "" {
			return b.planBand(view, actor, args) // bands.go
		}
	case ActionMeetPlay:
		if !validID(args.Target) || args.Body == "" || args.Place != meetHere && args.Place != meetHome || args != (ActionArgs{Target: args.Target, Body: args.Body, Until: args.Until, Place: args.Place}) {
			return spatialEffect{}, b.invalidRequest("fail-meet-play-args", "Say meet, their name, to play, the piece, when, and at home or here.")
		}
	case ActionBet, ActionTip, ActionLesson, ActionCoach, ActionAskPlay:
		if !validID(args.Target) || args != (ActionArgs{Target: args.Target, Body: args.Body}) {
			return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
		}
	case ActionTail: // brawl_tails.go
		if whom := b.tailing(view.ObserverID, args.Target); whom != "" {
			return b.planTail(view.ObserverID, actor, whom) // In sight or not.
		}
		if !validID(args.Target) || args != (ActionArgs{Target: args.Target}) {
			return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
		}
	case ActionInform: // They needn't be there (brawl_trade.go).
		return b.planTrade(view.ObserverID, actor, action, b.knownInTrade(view.ObserverID, args.Target))
	case ActionLeaveGang:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
		}
		return b.planLeaveGang(view.ObserverID, actor) // brawl_join.go
	case ActionGrab:
		if p.ByName || args != (ActionArgs{}) {
			return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
		}
		return b.planGrab(view.ObserverID, actor) // brawl_hand.go
	case ActionGoAlong, ActionDance, ActionRace, ActionDonate, ActionOpen, ActionClose, ActionKnock, ActionExamine, ActionWater, ActionHarvest, ActionTake, ActionDiscreetTake, ActionDrop, ActionIntroduce, ActionGreet, ActionAskHand, ActionApproach, ActionHide, ActionRob, ActionLean, ActionGoIn, ActionFetch, ActionHandOver, ActionBuyQuiet, ActionBreakIn, ActionPickLock, ActionAskPicks, ActionPickPocket, ActionJoinGang, ActionReady, ActionPutAway, ActionFaceOne, ActionArrest, ActionWalkOut, ActionBuy, ActionBorrow, ActionRepay:
		if action == ActionGreet {
			args.Said = b.saidAllowed(args)
		}
		if !validID(args.Target) || args != (ActionArgs{Target: args.Target, Said: args.Said}) {
			return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
		}
	default:
		return spatialEffect{}, b.invalidRequest("fail-unknown-action", "Unknown spatial action.")
	}
	if action == ActionApproach && strings.HasPrefix(args.Target, squarePrefix) {
		return b.approachSquare(view.ObserverID, args.Target) // A square in sight (square_walk.go).
	}
	var failure *actionFailure
	asked := args.Target
	args.Target, failure = b.selectTarget(view, args.Target, p.ByName, p.Observed.Target)
	if failure != nil && action == ActionApproach && b.onOtherFloorHere(view.ObserverID, asked) {
		args.Target, failure = asked, nil // Up or down the stairs at home, heard or known (upstairs.go).
	}
	if failure != nil {
		if action == ActionExamine && failure.code == "target_unavailable" {
			return spatialEffect{}, b.actionFail(failure.code, "fail-examine-not-here", "You can't see that here.")
		}
		return spatialEffect{}, failure
	}
	if action == ActionPut || action == ActionGive || action == ActionSell {
		args.Container, failure = b.selectTarget(view, args.Container, p.ByName, p.Observed.Container)
		if failure != nil {
			return spatialEffect{}, failure
		}
	}
	if action == ActionAccuse {
		return b.accuse(view, actor, args) // A mystery's ending (accuse.go).
	}
	if action == ActionGoAlong {
		return b.planGoAlong(view.ObserverID, actor, args.Target) // teeth.go
	}
	if action == ActionMend {
		return b.planMend(view.ObserverID, actor, args.Target, args.Body) // condition.go
	}
	if action == ActionStallPut {
		return b.planStallPut(view.ObserverID, args.Target, args.Body) // market_stall.go
	}
	if action == ActionBuy && b.Entities[args.Target].OnStall != "" {
		return b.planStallBuy(view.ObserverID, actor, args.Target)
	}
	if action == ActionBuy {
		return b.buy(view.ObserverID, actor, args.Target) // shops.go
	}
	if action == ActionBorrow {
		return b.borrow(view.ObserverID, actor, args.Target) // loans.go
	}
	if action == ActionRepay {
		return b.repay(view.ObserverID, actor, args.Target) // loans.go
	}
	if owner := b.Entities[args.Target].OnStall; (action == ActionTake || action == ActionDiscreetTake) && owner != "" && owner != view.ObserverID {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-stall-take", "That's on somebody's stall. Buy it instead.")
	}
	if (action == ActionTake || action == ActionDiscreetTake) && b.Entities[args.Target].ForSale != "" {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-take-for-sale", "That's for sale. Buy it instead.")
	}
	if action == ActionAttack {
		return b.attack(view, actor, args.Target, args.Body == heavyBlow) // fight.go
	}
	if action == ActionJoinGang {
		return b.planJoinGang(view, actor, args.Target) // brawl_join.go
	}
	if action == ActionTail {
		return b.planTail(view.ObserverID, actor, args.Target) // brawl_tails.go
	}
	if action == ActionFaceOne {
		return b.planFace(view.ObserverID, actor, args.Target)
	}
	if action == ActionReady {
		return b.planReady(view.ObserverID, actor, args.Target) // brawl_arms.go
	}
	if action == ActionPutAway {
		return b.planPutAway(view.ObserverID, actor, args.Target)
	}
	if action == ActionDonate {
		return b.planDonate(view.ObserverID, args.Target) // hall_jumble.go
	}
	if action == ActionRace {
		return b.planRace(view.ObserverID, actor, args.Target) // swimming.go
	}
	if action == ActionDance {
		return b.planDance(view.ObserverID, actor, args.Target) // hall_dance.go
	}
	if action == ActionLesson || action == ActionCoach {
		return b.planCoaching(view.ObserverID, actor, action, args.Target, args.Body) // coaching.go
	}
	if action == ActionSing {
		return b.planSing(view.ObserverID, actor, args) // singing.go
	}
	if action == ActionPlayPiece {
		return b.planJoinIn(view, actor, args.Target) // playing_together.go
	}
	if action == ActionShiftTrade {
		return b.planShiftTrade(view, actor, args) // shift_trade.go
	}
	if action == ActionMusic {
		return b.planMusic(view, actor, args) // music_passed.go
	}
	if action == ActionBand {
		return b.planBand(view, actor, args) // bands.go
	}
	if action == ActionMeetPlay {
		return b.planMeetPlay(view, actor, args) // meet_to_play.go
	}
	if action == ActionAskPlay {
		return b.planAskPlay(view, actor, args.Target, args.Body) // playing_together.go
	}
	if action == ActionTip {
		return b.planTip(view.ObserverID, actor, args.Target, args.Body) // hobby_earnings.go
	}
	if action == ActionBet {
		return b.planBet(view, actor, args.Target, args.Body) // brawl_ring.go
	}
	switch action {
	case ActionGoIn, ActionGetOn, ActionFetch, ActionHandOver, ActionBuyQuiet:
		return b.planTrade(view.ObserverID, actor, action, args.Target) // brawl_trade.go
	}
	if action == ActionLean {
		return b.planLean(view, actor, args.Target) // brawl_rackets.go
	}
	if action == ActionBreakIn {
		return b.planBreakIn(view, actor, args.Target) // brawl_burglars.go
	}
	if action == ActionPickLock {
		return b.planDoor(view, actor, args.Target, true) // brawl_locks.go
	}
	if action == ActionAskPicks {
		return b.planAskPicks(view, actor, args.Target) // brawl_locks.go
	}
	if action == ActionSell && b.rawBuyer(b.Entities[args.Target], args.Container) != nil && b.Entities[args.Target].Placement.HolderID == view.ObserverID && inReach(actor.Placement.Cell, b.Entities[args.Container].Placement.Cell) {
		return b.planSellRaw(view.ObserverID, actor, args.Target, args.Container) // gathering.go
	}
	if action == ActionSell {
		return b.planSell(view, actor, args.Target, args.Container) // brawl_burglars.go
	}
	if action == ActionPickPocket {
		return b.planPickPocket(view, actor, args.Target) // brawl_pockets.go
	}
	if action == ActionRob {
		return b.planRob(view, actor, args.Target) // brawl_town.go
	}
	if action == ActionCast {
		return b.planCast(view, actor, args.Target, args.Body) // brawl_magic.go
	}
	if action == ActionArrest {
		return b.arrestBy(view, actor, args.Target) // join_law.go
	}
	if action == ActionWalkWith && args.Body == "hike" {
		return b.planHikeWith(view, actor, args.Target) // hiking.go
	}
	if action == ActionWalkWith {
		return b.planWalkWith(view, actor, args.Target, args.Body == "run")
	}
	if action == ActionWalkOut {
		p.Args.Target = args.Target
		return b.planWalkOut(view, actor, p) // courtship.go
	}
	if action == ActionGive {
		return b.give(view.ObserverID, actor, args.Target, args.Container)
	}
	if action == ActionUse {
		return b.useItem(view.ObserverID, actor, args.Target)
	}
	if action == ActionEat {
		return b.eat(view.ObserverID, actor, args.Target) // eating.go
	}
	if action == ActionRead {
		return b.read(view.ObserverID, actor, args.Target)
	}
	if action == ActionAskHand {
		return b.planAskHand(view.ObserverID, args.Target) // shift_moments.go
	}
	if action == ActionGreet {
		effect, failure := b.greet(view, args.Target)
		if failure == nil {
			b.sayOwnWords(&effect, greetingLine, args.Said) // everyday_voice.go
		}
		return effect, failure
	}
	if action == ActionSpeak && args.Speech.Intent == FreeIntent {
		return b.freeLine(view, args.Target, args.Speech, args.Said) // free_lines.go
	}
	if action == ActionSpeak {
		effect, failure := b.speak(view, args.Target, args.Speech)
		if failure == nil {
			b.sayOwnWords(&effect, args.Speech, args.Said)
		}
		return effect, failure
	}
	if action == ActionApproach {
		return b.approach(view.ObserverID, args.Target)
	}
	if action == ActionHarvest {
		return b.harvest(view.ObserverID, args.Target)
	}
	if action == ActionWater {
		return b.water(actor, args.Target)
	}
	if action == ActionExamine {
		finding, detail := b.examination(view, args.Target)
		if line, found := b.closerLook(view.ObserverID, actor, args.Target); line != "" {
			finding += " " + line // Looking closer (closer_look.go).
			if found {
				actor.Noticed = append(slices.Clone(actor.Noticed), args.Target)
			}
		}
		payload := EventPayload{Target: args.Target}
		if known := b.bornKnown(view.ObserverID, args.Target); known != "" {
			finding += " " + known // What they've said of themselves (born_talk.go).
		}
		if known := b.favouriteKnown(view.ObserverID, args.Target); known != "" {
			finding += " " + known
		}
		if known := b.seenKnown(view.ObserverID, args.Target); known != "" {
			finding += " " + known // seen_where.go
		}
		if known := b.gangKnown(view.ObserverID, args.Target); known != "" {
			finding += " " + known // gang_talk.go
		}
		if b.Entities[args.Target].Kind == Actor {
			payload.PersonDetail = detail
		}
		return spatialEffect{kind: "target_examined", payload: payload, entityID: view.ObserverID, entity: actor, message: finding}, nil
	}
	if action == ActionKnock {
		door := b.Entities[args.Target]
		if door.Kind != Door || !inReach(actor.Placement.Cell, door.Placement.Cell) {
			return spatialEffect{}, b.actionFail("target_unavailable", "fail-need-door-knock", "You need a door within reach to knock on.")
		}
		effect := spatialEffect{kind: "door_knocked", payload: EventPayload{Target: args.Target}, entityID: view.ObserverID, entity: actor,
			message: b.knockOnMessage(door.Name)}
		b.letIn(view.ObserverID, args.Target, &effect) // Someone home may open up (visit.go).
		if !strings.Contains(effect.message, "\n") {
			effect.message += "\n" + b.knockUnansweredLine() // Said, so a knock isn't left hanging (readable.go).
		}
		return effect, nil
	}
	if action == ActionHide {
		if !b.canHideBehind(actor, args.Target) {
			return spatialEffect{}, b.actionUnavailable("fail-hide-cover", "You need to be beside something large enough to hide behind.")
		}
		if actor.HiddenBehind == args.Target {
			return spatialEffect{}, b.actionFail("already_in_state", "fail-already-crouching", "You are already crouching there.")
		}
		actor.HiddenBehind, actor.Seated = args.Target, false
		return spatialEffect{kind: "actor_hid", payload: EventPayload{Target: args.Target}, entityID: view.ObserverID, entity: actor,
			message: b.hideBehindMessage(b.Entities[args.Target].Name)}, nil
	}
	if action == ActionIntroduce {
		listener := b.Entities[args.Target]
		if !listener.aware() || !inReach(actor.Placement.Cell, listener.Placement.Cell) {
			return spatialEffect{}, b.walkOverFirst(view, args.Target)
		}
		if b.knowsGreeting(args.Target, view.ObserverID) ||
			b.introducedTo(args.Target, view.ObserverID) {
			return spatialEffect{}, b.introAlreadyKnowsFailure(args.Target)
		}
		target := b.theWho(listener.Name) // A name as it is, a role with "the".
		msg := b.fillPhrase("intro-self-to", "You introduce yourself to "+target+".", map[string]string{"target": target})
		if b.Arrival != nil && view.ObserverID == b.playerID() {
			msg += " " + b.Arrival.Told
		}
		return spatialEffect{kind: "actor_introduced", payload: EventPayload{Target: args.Target},
			entityID: view.ObserverID, entity: actor, message: msg}, nil
	}
	if action == ActionOpen || action == ActionClose {
		return b.setOpen(view.ObserverID, actor.Placement.Cell, args.Target, action == ActionOpen)
	}
	return b.transferItem(view.ObserverID, actor.Placement.Cell, action, args)
}

func (dest CellPosition) neighbor(dir Direction) (CellPosition, bool) {
	switch dir {
	case North:
		dest.Y--
	case South:
		dest.Y++
	case East:
		dest.X++
	case West:
		dest.X--
	default:
		return dest, false
	}
	return dest, true
}

func (b *Town) move(actorID string, actor SpatialEntity, dir Direction) (spatialEffect, *actionFailure) {
	dest, ok := b.stepFrom(actor.Placement.Cell, dir) // Across a junction too (side_streets.go), or a stair (stairs.go).
	if !ok && (dir == Up || dir == Down) {
		if next, way, found := b.innStairWay(actorID, actor.Placement.Cell, dir); found {
			return b.walkTowards(actorID, actor, next, way, "", "", false) // Over to the stair first (night_rooms.go).
		}
		return spatialEffect{}, b.actionFail("movement_blocked", "fail-no-stairs", "There are no stairs here.")
	}
	if !ok {
		return spatialEffect{}, b.invalidRequest("fail-move-direction", "Choose north, south, east or west.")
	}
	if dir == Up && !b.mayGoUp(actorID, actor.Placement.Cell) {
		return spatialEffect{}, &actionFailure{"movement_blocked", b.packLine("room-guests-only", "The rooms upstairs are for tonight's guests.")}
	}
	blocked := b.actionFail("movement_blocked", "fail-movement-blocked", "You can't move there.")
	if !b.isFloorCell(dest) {
		return spatialEffect{}, blocked
	}
	for _, id := range b.doorsOn(dest.FloorID) { // Only this floor's doors (observation.go), not everything in town.
		if entity := b.Entities[id]; entity.Kind == Door && entity.Placement.Cell == dest && !entity.Open {
			return spatialEffect{}, blocked
		}
	}
	from := actor.Placement.Cell
	yield, fail := b.passage(actorID, from, dest)
	if fail != nil {
		return spatialEffect{}, fail
	}
	actor.Placement.Cell = dest
	actor.HiddenBehind = ""

	if actor.Fighter != nil && b.flying(actorID) && b.outdoors(dest) {
		actor.Seated = false
		return spatialEffect{yieldID: yield, kind: "actor_moved", payload: EventPayload{Destination: dest},
			message: b.fillPhrase("spatial-fly-square", "You fly over there.", nil), entityID: actorID, entity: actor}, nil
	}
	if dest.FloorID == b.FloorID || b.onTrail(dest) { // Only the town's own floor and the trail out of it count: not a home or a shop.
		actor.walkStep(b.ContentVersion, dest, b.stridesOf(actor)) // A few steps around your own room don't train or tire you.
		if b.onTrail(dest) && b.heavyGoing(b.now) {
			actor.walkStep(b.ContentVersion, dest, b.stridesOf(actor)) // Mud, snow or frost underfoot (hiking.go).
		}
		if from.FloorID == b.FloorID && b.cellAt(dest).Level > b.cellAt(from).Level {
			actor.walkStep(b.ContentVersion, dest, b.stridesOf(actor)) // Uphill, tiring sooner (street_plan.go).
		}
		if actor.Hungry && b.hungerOn() {
			actor.walkStep(b.ContentVersion, dest, b.stridesOf(actor)) // Hungry, tiring sooner (hunger.go).
		}
		if b.exhausted(actor) {
			actor.walkStep(b.ContentVersion, dest, b.stridesOf(actor)) // Exhausted, tiring sooner (sleep_length.go).
		}
		if b.runs(actorID) {
			for range b.runCost(actorID) {
				actor.walkStep(b.ContentVersion, dest, b.stridesOf(actor)) // running.go
			}
		}
	}
	actor.Seated = false

	return spatialEffect{yieldID: yield, kind: "actor_moved", payload: EventPayload{Destination: dest},
		message: b.hillStepMessage(from, dest, dir), entityID: actorID, entity: actor}, nil
}

func inReach(a, b CellPosition) bool {
	return a.FloorID == b.FloorID && manhattanDistance(a, b) <= 1
}

func (b *Town) canHideBehind(actor SpatialEntity, id string) bool {
	cover := b.Entities[id]
	return cover.ProvidesCover &&
		inReach(actor.Placement.Cell, cover.Placement.Cell) && actor.Placement.Cell != cover.Placement.Cell
}

func manhattanDistance(a, b CellPosition) int {
	dx := max(a.X, b.X) - min(a.X, b.X)
	dy := max(a.Y, b.Y) - min(a.Y, b.Y)
	return dx + dy
}

func (b *Town) setOpen(actorID string, actorCell CellPosition, target string, open bool) (spatialEffect, *actionFailure) {
	entity := b.Entities[target]
	if entity.Kind != Door && entity.Kind != Container {
		return spatialEffect{}, b.targetUnavailable()
	}
	if !inReach(actorCell, entity.Placement.Cell) {
		return spatialEffect{}, b.walkOverTo(target)
	}
	name := entity.Name
	if entity.Kind == Door && !b.isFrontDoor(target) {
		name = "door"
	}
	if b.lockedTo(target, actorID) {
		return spatialEffect{}, b.namedActionFail("locked", "fail-locked", "The "+name+" is locked.", map[string]string{"name": name})
	}
	if entity.Open == open {
		return spatialEffect{}, b.namedActionFail("already_in_state", "fail-already-open-state", "The "+name+" is already in that position.", map[string]string{"name": name})
	}
	if entity.Kind == Door && !open {
		for id, occupant := range b.Entities {
			if id != target && occupant.Placement.Cell == entity.Placement.Cell {
				return spatialEffect{}, b.actionFail("doorway_occupied", "fail-doorway-occupied", "The doorway is occupied.")
			}
		}
	}
	entity.Open = open
	verb, kind := "close", string(entity.Kind)+"_closed"
	if open {
		verb, kind = "open", string(entity.Kind)+"_opened"
	}
	return spatialEffect{kind: kind, payload: EventPayload{Target: target},
		message: b.setEntityOpenMessage(verb, name), entityID: target, entity: entity}, nil
}
