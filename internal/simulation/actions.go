// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
)

// ActionOption names its targets as they appear in the actor's current view.
type ActionOption struct {
	Action ActionKind
	Args   ActionArgs
}

func (c *Coordinator) AvailableActions(actorID string) ([]ActionOption, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.town.AvailableActionsAt(c.scope, actorID, c.clock.Tick())
}

// AvailableActionsAt checks opening hours against the saved clock, at the
// minute a choice would be acted on: a turn moves the clock on one before it
// acts (coordinator.go, Resolve), so a door that locks on the hour isn't
// offered the minute before and then refused. The live town's temporary
// action clock is normally unset between turns.
func (b *Town) AvailableActionsAt(scope Scope, actorID string, tick int64) ([]ActionOption, error) {
	copy := *b
	copy.now = tick + 1
	return copy.AvailableActions(scope, actorID)
}

// AvailableActions lists executable commands in stable order. The caller must
// submit its choice against the scene that exists when the actor acts.
func (b *Town) AvailableActions(scope Scope, actorID string) ([]ActionOption, error) {
	if b.Entities[actorID].Dead {
		return b.carryOnOptions(), nil // carry_on.go
	}
	view, err := b.Observe(scope, actorID)
	if err != nil {
		return nil, err
	}
	var options []ActionOption
	seen := make(map[ActionOption]bool)
	me := b.Entities[actorID]
	held := me.HeldUntil > 0 && (b.now == 0 || b.now < me.HeldUntil)
	add := func(action ActionKind, args ActionArgs) {
		if me.down() && !downAllows(action) || held && !heldAllows(action) {
			return // It would only be refused (fight.go, arrest.go).
		}
		switch {
		case action == ActionGoInto:
			args.Target = b.placeName(args.Target)[len("the "):] // A place, named as the player would say it.
		case action == ActionCall && b.Law != nil && args.Target == b.stationPhoneID():
			args.Target = b.Law.Name // “call the police station” (law.go).
		case args.Target != "":
			args.Target = b.nameSeenBy(actorID, args.Target)
		}
		if args.Container != "" {
			args.Container = b.nameSeenBy(actorID, args.Container)
		}
		option := ActionOption{Action: action, Args: args}
		if !seen[option] {
			options = append(options, option)
			seen[option] = true
		}
	}
	offer := func(action ActionKind, args ActionArgs) {
		if effect, failure := b.planSpatial(view, Proposal{Action: action, Args: args}); failure == nil {
			if (action == ActionTake || action == ActionDiscreetTake) && effect.kind != "item_taken" && effect.kind != "item_taken_discreetly" && b.outdoors(b.Entities[actorID].Placement.Cell) {
				return // Anything lying along the street could be walked to: only what's near is listed.
			}
			add(action, args)
		}
	}
	if g, ok := b.Contests[b.playingSport(actorID)]; ok {
		for _, move := range g.choices() {
			add(ActionSport, ActionArgs{Body: g.Name + " " + move})
		}
		return options, nil
	}
	if b.inDominoes(actorID) {
		for _, c := range b.withAuto(b.dominoChoices(b.Dominoes, actorID)) {
			add(ActionDominoes, ActionArgs{Body: c.Token})
		}
		return options, nil
	}
	if b.inBingo(actorID) {
		for _, c := range b.withAuto(b.bingoChoices(b.Bingo, actorID)) {
			add(ActionBingo, ActionArgs{Body: c.Token})
		}
		return options, nil
	}
	here := b.Entities[actorID].Placement.Cell
	ways := append([]Direction{North, East, South, West}, b.stairWays(here)...)
	for _, d := range []Direction{Up, Down} {
		if _, _, ok := b.innStairWay(actorID, here, d); ok && !slices.Contains(ways, d) {
			ways = append(ways, d) // To the room they've taken (night_rooms.go).
		}
	}
	for _, d := range ways {
		offer(ActionMove, ActionArgs{Direction: d})
	}
	offer(ActionEnter, ActionArgs{})
	offer(ActionGoHome, ActionArgs{})
	for _, space := range b.perceivedDestinations(view) {
		offer(ActionGoInto, ActionArgs{Target: space})
	}
	offer(ActionGoOut, ActionArgs{})
	for _, h := range b.Entities[actorID].Hobbies {
		offer(hobbyAction(h.Kind), ActionArgs{})
	}
	if b.cardsOffered(actorID) {
		add(ActionCards, ActionArgs{}) // cards.go
	}
	if b.bridgeOffered(actorID) {
		add(ActionBridge, ActionArgs{}) // bridge_play.go
	}
	offer(ActionSleep, ActionArgs{})
	offer(ActionNap, ActionArgs{}) // sleep_length.go
	for _, target := range view.Targets {
		args := ActionArgs{Target: target.Ref}
		offer(ActionApproach, args)

		add(ActionExamine, args) // Any target in this actor's view can be examined.

		switch b.Entities[target.Ref].Kind {
		case Planter:
			offer(ActionWater, args)
			offer(ActionHarvest, args)
		case Actor:
			if b.hasMoney() {
				offer(ActionBorrow, args) // loans.go: only when running short, and asked of anyone in reach.
				offer(ActionRepay, args)
			}
			if b.familiarGreeting(actorID, target.Ref) && !b.greetedNow(actorID, target.Ref) {
				offer(ActionGreet, args)
			}
			if b.handOffered(actorID, target.Ref) {
				offer(ActionAskHand, args) // shift_moments.go
			}
			if !b.familiar(target.Ref, actorID) {
				offer(ActionIntroduce, args)
			}
			if lines := b.dialogueChoices(view, target.Ref, true); len(lines) > 0 {
				add(ActionSpeak, ActionArgs{Target: target.Ref, Speech: lines[0].Line})

				for _, choice := range b.contactChoices(actorID, target.Ref) {
					if choice.Line.Topic == "phone" && !slices.Contains(lines, choice) {
						add(ActionSpeak, ActionArgs{Target: target.Ref, Speech: choice.Line})
					}
				}
			}
		case Door, Container:
			offer(ActionOpen, args)
			offer(ActionClose, args)
			if b.Entities[target.Ref].Kind == Door {
				offer(ActionKnock, args)
			}
			if b.Entities[target.Ref].ProvidesCover {
				offer(ActionHide, args)
			}
		case Item:
			if owner := b.Entities[target.Ref].OnStall; owner != "" && owner != actorID {
				if b.hasStall(owner, b.now) {
					offer(ActionBuy, args) // market_stall.go
				}
				continue
			}
			if b.Entities[target.Ref].ForSale != "" {
				offer(ActionBuy, args) // shops.go
				continue
			}
			if b.eats() {
				offer(ActionEat, args) // eating.go
			}
			if b.Entities[target.Ref].Placement.HolderID == actorID {
				offer(ActionUse, args)
				offer(ActionRead, args)
				if b.brawls() {
					offer(ActionReady, args) // brawl_arms.go
					offer(ActionPutAway, args)
				}
			}
			offer(ActionTake, args)
			offer(ActionDiscreetTake, args)
			offer(ActionDrop, args)
			if b.canDonate(actorID, target.Ref) {
				offer(ActionDonate, args) // hall_jumble.go
			}
			if b.canStall(actorID, target.Ref) { // market_stall.go
				for _, how := range []string{"", stallCheap, stallDear} {
					offer(ActionStallPut, ActionArgs{Target: target.Ref, Body: how})
				}
			}
			for _, dest := range view.Targets {
				if b.Entities[dest.Ref].Kind == Container {
					offer(ActionPut, ActionArgs{Target: target.Ref, Container: dest.Ref})
				}
				// The same handover is possible with or without a request.
				if b.Entities[dest.Ref].Kind == Actor && b.Entities[target.Ref].Placement.HolderID == actorID {
					offer(ActionGive, ActionArgs{Target: target.Ref, Container: dest.Ref})
					if b.canGift(actorID, target.Ref, dest.Ref) {
						offer(ActionGift, ActionArgs{Target: target.Ref, Container: dest.Ref}) // presents.go
					}
					if b.canSell(actorID, target.Ref, dest.Ref) || b.canSellRaw(actorID, target.Ref, dest.Ref) { // gathering.go
						offer(ActionSell, ActionArgs{Target: target.Ref, Container: dest.Ref}) // brawl_burglars.go
					}
				}
			}
		}
	}
	if len(b.tableMembers(view)) >= 2 {
		add(ActionAskTable, ActionArgs{})
	}
	for _, person := range b.contactBook(actorID, ActionPost).People {
		add(ActionPost, ActionArgs{Target: person.Ref, Body: LetterWords})
	}
	for _, person := range b.contactBook(actorID, ActionCall).People {
		_, destination := b.phoneLine(person.Ref)
		if b.outgoingPhone(view, destination) != "" {
			add(ActionCall, ActionArgs{Target: person.Ref})
		}
	}
	if len(b.Letters) > 0 {
		offer(ActionReadLetter, ActionArgs{})
	}
	offer(ActionWait, ActionArgs{})
	offer(ActionRest, ActionArgs{})
	offer(ActionListen, ActionArgs{})

	offer(ActionSearch, ActionArgs{}) // look_around.go

	if b.canWatchWildlife(actorID) {
		offer(ActionWildlife, ActionArgs{})
	}
	for _, cmd := range b.yardOptions(actorID) {
		offer(ActionYard, ActionArgs{Body: cmd})
	}
	for _, cmd := range b.treatGameOptions(actorID) {
		offer(ActionCare, ActionArgs{Body: cmd})
	}
	for _, cmd := range b.careOptions(actorID) {
		offer(ActionCare, ActionArgs{Body: cmd})
	}
	for _, cmd := range b.jobsOptions(actorID) {
		offer(ActionJobs, ActionArgs{Body: cmd})
	}
	for _, cmd := range b.funeralOptions(actorID) {
		offer(ActionFuneral, ActionArgs{Body: cmd})
	}
	for _, cmd := range b.drillOptions(actorID) {
		offer(ActionDrill, ActionArgs{Body: cmd})
	}
	for _, cmd := range b.herbOptions(actorID) {
		offer(ActionHerbs, ActionArgs{Body: cmd})
	}
	for _, cmd := range b.flowerCommands(actorID) {
		offer(ActionFlowers, ActionArgs{Body: cmd})
	}
	if b.AtNameDesk(actorID) && b.Entities[actorID].Money >= b.NameFee() {
		add(ActionRename, ActionArgs{}) // The new name is typed (rename.go).
	}
	for _, choice := range b.gardenOptions(actorID) {
		offer(ActionGarden, ActionArgs{Body: choice})
	}
	for _, choice := range b.plotOptions(actorID) {
		offer(ActionPlot, ActionArgs{Body: choice}) // plots.go
	}
	for _, choice := range b.petOptions(actorID) {
		add(ActionPet, ActionArgs{Body: choice.command()})
	}
	if len(b.Bugs) > 0 && b.bugPlace(actorID, view) != "" {
		offer(ActionBugs, ActionArgs{}) // bugs.go
	}
	for _, move := range b.bugChoices(actorID) {
		offer(ActionBugs, ActionArgs{Body: move})
	}
	if b.businessAt(b.Entities[actorID].Placement.Cell) != nil {
		offer(ActionApply, ActionArgs{})
	}
	for _, d := range b.tasksInReach(actorID) { // Each task whose station is in reach (work.go).
		offer(ActionWork, ActionArgs{Task: d.Action})
	}
	if b.Entities[actorID].HiddenBehind != "" {
		offer(ActionEmerge, ActionArgs{})
	}
	if b.performOffered(actorID) {
		add(ActionPerform, ActionArgs{}) // hobby_show.go. Last, so it does not renumber the others.
	}
	if b.footballOffered(actorID) {
		add(ActionFootball, ActionArgs{}) // football.go. Last, so it does not renumber the others.
	}
	if b.ringPublic() {
		offer(ActionGoSpot, ActionArgs{Body: "boxing"})
	}
	offer(ActionGoSpot, ActionArgs{Body: spotPlot}) // day_blocks.go
	offer(ActionGoSpot, ActionArgs{Body: spotPost})
	offer(ActionGoSpot, ActionArgs{Body: spotLarder})
	if b.fieldOffered(actorID) {
		offer(ActionGoField, ActionArgs{}) // cricket.go
	}
	if b.hikeOffered(actorID) {
		offer(ActionHike, ActionArgs{}) // hiking.go
	}
	if words := b.pokerMenu(actorID); len(words) > 0 {
		for _, word := range words {
			add(ActionPoker, ActionArgs{Body: word}) // holdem.go
		}
	} else if b.pokerOffered(actorID) {
		add(ActionPoker, ActionArgs{})
	}
	for _, name := range sportNames {
		if b.canWatchSport(actorID, name) {
			add(ActionSport, ActionArgs{Body: name + " watch"})
		}
		if b.sportOffered(actorID, name) && (soloSport(name) || b.sportPartner(actorID, name, b.now) != "") {
			add(ActionSport, ActionArgs{Body: name})
		}
	}
	if b.dominoesOffered(actorID) {
		add(ActionDominoes, ActionArgs{}) // dominoes.go
	}
	if b.bingoOffered(actorID) {
		add(ActionBingo, ActionArgs{}) // bingo.go
	}
	if b.councilOffered(actorID) {
		add(ActionCouncil, ActionArgs{}) // council_meeting.go
		for _, c := range b.councilChoices(actorID) {
			add(ActionCouncil, ActionArgs{Body: c.Token})
		}
	}
	if b.kitchenOffered(actorID) {
		add(ActionKitchen, ActionArgs{}) // council_kitchen.go
	}
	for _, a := range b.bankOptions(actorID) {
		add(ActionBank, a) // bank.go
	}
	for _, with := range b.innRoomOptions(actorID) {
		add(ActionInnRoom, ActionArgs{Target: with}) // inn.go
	}
	for _, a := range b.eyeTestOptions(actorID) {
		add(ActionEyeTest, a) // spectacles.go
	}
	for _, g := range b.canGather(actorID) {
		add(ActionGather, ActionArgs{Body: g.ID}) // gathering.go
	}
	if b.onShiftHere(actorID) {
		offer(ActionChainPart, ActionArgs{Body: partPack}) // chain_parts.go
		offer(ActionChainPart, ActionArgs{Body: partPutOut})
	}
	for _, part := range b.canMendParts(actorID) {
		add(ActionMendPart, ActionArgs{Body: part}) // building_parts.go
	}
	if b.canMoveIn(actorID) {
		add(ActionMoveIn, ActionArgs{}) // building_home.go
	}
	for _, body := range b.ruinWork(actorID) {
		add(ActionTakeDown, ActionArgs{Body: body}) // building_ruin.go
	}
	for _, body := range b.insideWork(actorID) {
		add(ActionBuild, ActionArgs{Body: body}) // building_inside.go
	}
	for _, body := range b.buildingWork(actorID) {
		add(ActionBuild, ActionArgs{Body: body}) // building_site.go
	}
	for _, a := range b.makeable(actorID) {
		add(ActionMake, a) // crafting.go
	}
	for _, a := range b.mendable(actorID) {
		add(ActionMend, a) // condition.go
	}
	if b.canSeeDentist(actorID) {
		add(ActionDentist, ActionArgs{}) // teeth.go
	}
	for _, a := range b.launderOptions(actorID) {
		add(ActionLaunder, a) // laundry.go
	}
	if b.canCollect(actorID) {
		add(ActionCollect, ActionArgs{})
	}
	if how := b.wearOption(actorID); how != "" {
		add(ActionWearGlasses, ActionArgs{Body: how}) // glasses.go
	}
	if b.Entities[actorID].HandAsk != "" {
		add(ActionPitchIn, ActionArgs{}) // shift_moments.go
	}
	for _, body := range b.buildOptions(actorID) {
		add(ActionCouncil, ActionArgs{Body: body}) // building_plots.go
	}
	for _, body := range b.roomOptions(actorID) {
		add(ActionCouncil, ActionArgs{Body: body}) // building_room.go
	}
	if b.standOffered(actorID) {
		add(ActionCouncil, ActionArgs{Body: "stand"}) // council_seat.go
	}
	if b.cricketOffered(actorID) {
		if b.Cricket != nil && b.Cricket.Phase == "ask" && b.Cricket.Asked == actorID {
			add(ActionCricket, ActionArgs{Body: "yes"}) // cricket.go. Up and down can accept or refuse.
			add(ActionCricket, ActionArgs{Body: "no"})
		} else {
			add(ActionCricket, ActionArgs{})
		}
	}
	if b.readingSpot(actorID, b.Entities[actorID]) && b.readingFree(actorID) {
		add(ActionStudy, ActionArgs{}) // reading.go. Last, so it does not renumber the others.
	}
	offer(ActionToilet, ActionArgs{}) // toilet.go. Last, so it does not renumber the others.
	b.moreActions(view, add, offer)   // more_actions.go
	offer(ActionWash, ActionArgs{})   // washing.go
	offer(ActionBathe, ActionArgs{})
	offer(ActionMirror, ActionArgs{})
	offer(ActionMirror, ActionArgs{Body: "tidy"})
	offer(ActionSing, ActionArgs{}) // singing.go
	offer(ActionSing, ActionArgs{Stream: singStop})
	offer(ActionLetIn, ActionArgs{}) // door_knock.go
	offer(ActionLeaveDoor, ActionArgs{})
	for _, sheet := range b.Entities[actorID].Sheets { // playing_music.go
		offer(ActionPlayPiece, ActionArgs{Body: sheet.ID})
		for _, t := range view.Targets {
			if sheet.Parts != "" && b.canAskToPlay(actorID, t.Ref, sheet.Song) {
				offer(ActionAskPlay, ActionArgs{Target: t.Ref, Body: sheet.ID}) // playing_together.go
			}
			if sheet.Parts != "" && b.Entities[t.Ref].Kind == Actor && b.knowsTheyPlay(actorID, t.Ref) {
				for _, when := range meetTimes { // meet_to_play.go
					for _, place := range []string{meetHere, meetHome} {
						offer(ActionMeetPlay, ActionArgs{Target: t.Ref, Body: sheet.ID, Until: when, Place: place})
					}
				}
			}
		}
	}
	var near []string
	for _, t := range view.Targets {
		if b.Entities[t.Ref].Kind == Actor {
			near = append(near, t.Ref)
		}
	}
	b.shiftOffers(actorID, near, func(kind ActionKind, args ActionArgs) { offer(kind, args) }) // shift_trade.go
	b.musicOffers(actorID, near, func(kind ActionKind, args ActionArgs) { offer(kind, args) }) // music_passed.go
	mine := b.bandOf(actorID)
	if mine >= 0 { // bands.go
		offer(ActionBand, ActionArgs{Stream: bandLeave})
		if b.canTakeStand(actorID) {
			offer(ActionBand, ActionArgs{Stream: bandStand}) // bandstand.go
		}
		if b.Bands.List[mine].Offer != nil {
			offer(ActionBand, ActionArgs{Stream: bandAccept})
			offer(ActionBand, ActionArgs{Stream: bandDecline})
		}
	}
	for _, t := range view.Targets {
		if b.canAskGig(actorID, t.Ref) {
			offer(ActionBand, ActionArgs{Target: t.Ref, Stream: bandGig}) // gigs.go
		}
		switch {
		case mine >= 0 && slices.Contains(b.Bands.List[mine].Members, t.Ref):
			offer(ActionBand, ActionArgs{Target: t.Ref, Stream: bandOut})
		case !b.canBeAsked(actorID, t.Ref):
		case mine >= 0:
			offer(ActionBand, ActionArgs{Target: t.Ref, Stream: bandAsk})
		default:
			for _, name := range b.BandNames(actorID, bandNamesOffered) {
				offer(ActionBand, ActionArgs{Target: t.Ref, Stream: bandStart, Body: name})
			}
		}
		if b.Entities[t.Ref].Kind == Actor && b.canSingWith(actorID, t.Ref) {
			offer(ActionSing, ActionArgs{Target: t.Ref}) // singing.go
		}
		if b.canJoinIn(actorID, t.Ref) {
			offer(ActionPlayPiece, ActionArgs{Target: t.Ref}) // playing_together.go
		}
	}
	if ref, machine, ok := b.songPlayerFor(actorID); ok { // songs.go
		for _, song := range b.songsFor(ref, machine) {
			offer(ActionPlaySong, ActionArgs{Body: song.ID})
		}
		offer(ActionStopSong, ActionArgs{})
	}
	return options, nil
}
