// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// NotebookEntry records firsthand observations and reports received in conversation.
// SourceSequence identifies the observation or exchange on the owner's timeline.
type NotebookEntry struct {
	Tick           int64         `json:"tick"`
	Feeling        string        `json:"feeling,omitempty"`  // How this owner felt about it (memories.go).
	Strength       int           `json:"strength,omitempty"` // How strongly, from 1 to 10.
	SourceSequence uint64        `json:"source_sequence"`
	Subject        string        `json:"subject"`
	Action         ActionKind    `json:"action"`
	Expression     string        `json:"expression,omitempty"` // A change in someone's face this owner saw.
	Target         string        `json:"target,omitempty"`
	Reported       uint64        `json:"reported,omitempty"`  // Entry in the immediate teller's notebook.
	Condition      workCondition `json:"condition,omitempty"` // Listener's answer during this owner's own exchange.
	Overheard      bool          `json:"overheard,omitempty"` // This owner saw the exchange without taking part.
	Open           bool          `json:"open,omitempty"`      // The question was heard and has not been answered by the person asked.
	Answered       bool          `json:"answered,omitempty"`  // This owner answered a question addressed to someone else.
	Heard          bool          `json:"heard,omitempty"`     // This owner heard someone else answer a question addressed to them.
	Aside          bool          `json:"aside,omitempty"`     // This owner heard a separate circle they did not join.
	Yielded        bool          `json:"yielded,omitempty"`   // The other person at that table let the speaker go first.
	Missed         bool          `json:"missed,omitempty"`    // Both started, so this owner missed the words.
	Elsewhere      bool          `json:"elsewhere,omitempty"` // Attention was on another circle, so the words were missed.
	Fragment       bool          `json:"fragment,omitempty"`  // Words heard without knowing who spoke.
	Murmur         bool          `json:"murmur,omitempty"`    // Atmosphere only. The words were not made out.
	Bridged        bool          `json:"bridged,omitempty"`   // This owner already gave a light answer to this circle.
	// Joined: this owner was at the table. For the speaker, Subject is the person addressed and
	// Target is the owner. For the person addressed, Subject and Target are the speaker. For
	// anyone else at the table, Subject is the speaker and Target is the person addressed.
	GroupQuestion string `json:"group_question,omitempty"` // A public question heard nearby.
	Joined        bool   `json:"joined,omitempty"`
	Complaint     bool   `json:"complaint,omitempty"` // What was said at the table was a complaint.
	// A rumor: Subject said Witness told them they saw About sit down. It may be made up.
	Witness string `json:"witness,omitempty"`
	About   string `json:"about,omitempty"`
	From    string `json:"from,omitempty"` // A passed-on rumor: Subject said this person told them.
	// Checked: this owner asked Subject, the witness, about the rumor at this sequence.
	// Denied: the witness didn't remember seeing it. Otherwise Reported is their sighting.
	// Corrected: this owner, the witness, told Subject the rumor at Checked wasn't true.
	Checked   uint64 `json:"checked,omitempty"`
	Denied    bool   `json:"denied,omitempty"`
	Corrected bool   `json:"corrected,omitempty"`
	Alibi     bool   `json:"alibi,omitempty"` // A mystery's culprit said Witness saw them at home last evening (clues.go).
	// Confronted: this owner told Subject that their claim at this sequence wasn't
	// true. ConfrontedBy: Subject told this owner so. Response: what the person
	// confronted did (confront.go).
	Confronted   uint64         `json:"confronted,omitempty"`
	ConfrontedBy bool           `json:"confronted_by,omitempty"`
	Response     string         `json:"response,omitempty"`
	Asked        bool           `json:"asked,omitempty"`
	Container    string         `json:"container,omitempty"` // Visible destination of a put or landmark for a hand movement.
	Sound        PerceptionKind `json:"sound,omitempty"`     // The listener recalls the sound alone.
	Confessed    string         `json:"confessed,omitempty"` // Heard a culprit confess to killing this person (confide.go).
	Sky          string         `json:"sky,omitempty"`       // What was found through the telescope (outing_news.go).
	Sympathy     string         `json:"sympathy,omitempty"`  // Heard sympathy offered for this person's death (grief.go).
}

// Observe a take before the item enters a private inventory. A drop or put
// becomes visible on placement, before anyone else can act on the same tick.
// A qualifying discreet take records the actor's practice on its event.
func (b *Town) applySpatial(event *Event, effect spatialEffect, clock *Timeline) error {
	if effect.yieldID != "" {
		e := b.Entities[effect.yieldID]
		e.Placement.Cell = effect.yieldAt
		if e.Placement.Cell.FloorID == "" {
			e.Placement.Cell = b.Entities[event.ActorID].Placement.Cell
		}
		e.HiddenBehind = ""
		b.Entities[effect.yieldID] = e
	}
	b.answerDoor(effect.host) // visit.go
	if event.Payload.Euchre != nil {
		b.installEuchre(event.Payload.Euchre, event.Tick) // cards.go
		if event.ActorID != "" && b.Entities[event.ActorID].Kind == Actor {
			effect.entityID = event.ActorID
			effect.entity = b.Entities[event.ActorID]
		}
	}
	if event.Payload.Bridge != nil {
		b.installBridge(event.Payload.Bridge, event.Tick) // bridge_play.go
		if event.ActorID != "" && b.Entities[event.ActorID].Kind == Actor {
			effect.entityID = event.ActorID
			effect.entity = b.Entities[event.ActorID]
		}
	}
	if event.Payload.Occasion != nil {
		b.installOccasion(event.Payload.Occasion, event.Tick) // hobby_show.go
	}
	if event.Payload.Football != nil {
		b.installFootball(event.Payload.Football, event.Tick) // football.go
		if event.ActorID != "" && b.Entities[event.ActorID].Kind == Actor {
			effect.entityID = event.ActorID
			effect.entity = b.Entities[event.ActorID]
		}
	}
	if event.Payload.Cricket != nil {
		b.installCricket(event.Payload.Cricket, event.Tick) // cricket.go
		if event.ActorID != "" && b.Entities[event.ActorID].Kind == Actor {
			effect.entityID = event.ActorID
			effect.entity = b.Entities[event.ActorID]
		}
	}
	if game := event.Payload.Contest; game != nil {
		b.installContest(*game)
	}
	if event.Payload.Poker != nil {
		b.installPoker(event.Payload.Poker, event.Tick) // holdem.go
		if event.ActorID != "" && b.Entities[event.ActorID].Kind == Actor {
			effect.entityID = event.ActorID
			effect.entity = b.Entities[event.ActorID]
		}
	}
	if event.Payload.Dominoes != nil {
		b.installDominoes(event.Payload.Dominoes, event.Tick) // dominoes.go
	}
	if event.Payload.Meeting != nil || event.Payload.Council != nil {
		b.installCouncil(event.Payload) // council_meeting.go
	}
	if event.Payload.Bingo != nil {
		b.installBingo(event.Payload.Bingo, event.Tick) // bingo.go
		if b.Entities[effect.entityID].Kind == Actor {
			effect.entity = b.Entities[effect.entityID] // With the stake or the prize in their purse.
		}
	}
	firstMeeting := event.Kind == "actor_introduced" && !b.recognizes(event.Payload.Target, event.ActorID)
	placesItem := event.Kind == "item_put" || event.Kind == "item_dropped"
	if event.Kind == "item_taken_discreetly" {
		if err := b.observeDiscreetTake(event, clock); err != nil {
			return err
		}
	} else if !placesItem {
		b.recordWitnesses(*event)
	}
	if event.Kind != "actor_went_home" {
		b.eveningSighting(*event) // A mystery's evening (clues.go).
	}
	b.woken(*event) // building_noise.go
	switch event.Kind {
	case "show_entered":
		if err := b.installEntry(*event); err != nil { // allotment_show.go
			return err
		}
	case "plot_swapped":
		if err := b.installSwap(*event); err != nil { // plot_swaps.go
			return err
		}
		effect.entity = b.Entities[event.ActorID]
	case "plot_picked":
		c, ok := b.plotCrop(event.Payload.Body)
		if _, exists := b.Entities[event.Payload.ItemID]; exists || !ok {
			return fmt.Errorf("bad picking %q", event.Payload.ItemID)
		}
		b.Entities[event.Payload.ItemID] = SpatialEntity{Kind: Item, Portable: true, Food: true, Name: b.plotBag(c), Placement: Placement{HolderID: event.ActorID}}
	case "garden_picked":
		key := event.Payload.ItemID
		if _, exists := b.Entities[key]; exists {
			return fmt.Errorf("duplicate harvest %q", key)
		}
		name, _ := b.cropData(event.Payload.Body, event.Tick)
		b.Entities[key] = SpatialEntity{Kind: Item, Portable: true, Food: !b.planted(name), Name: name, Placement: Placement{HolderID: event.ActorID}}
		b.Entities[key] = b.cutFlower(b.Entities[key], key, event.Tick)
	case "pet_cared":
		b.applyPet(*event)
	case "item_eaten":
		b.ate(*event, &effect.entity) // eating.go
	case "name_changed":
		b.renamed(*event, &effect.entity) // rename.go
	case "money_saved", "money_taken_out":
		b.banked(*event, &effect.entity) // bank.go
	case innRoomLet:
		b.innLet(*event, &effect.entity) // inn.go
	case dentistSeen:
		b.sawDentist(*event, &effect.entity) // teeth.go
	case dentistTogether, dentistDeclined:
		b.wentAlong(*event, &effect.entity)
	case launderKind:
		b.laundryPaid(*event, &effect.entity) // laundry.go
	case eyesTested:
		b.sawBetter(*event, &effect.entity) // spectacles.go
	case "kitchen_meal":
		b.ateAtKitchen(*event, &effect.entity) // council_kitchen.go
	case "shift_moment":
		if x := event.Payload.Shift; x != nil {
			b.Entities[effect.entityID] = effect.entity
			b.applyShiftMoment(*x, event.Tick) // shift_moments.go
			effect.entity = b.Entities[effect.entityID]
		}
	case "crime_committed":
		b.commitCrime(*event) // A mystery's crime (crime.go).
		b.sawFall(*event)     // fear.go
	case "item_dropped":
		b.noteDisposal(*event)              // fear.go
		b.afterDrop(*event, &effect.entity) // condition.go
	case thingsDug:
		b.gathered(*event, &effect.entity) // gathering.go
	case chainPartDone:
		b.chainPartKept(*event) // chain_parts.go
	case partHit, partMended:
		b.buildingChanged(*event, &effect.entity) // building_parts.go
	case insideWorked:
		b.changeInside(event.Payload.Target, event.Payload.Body) // building_inside.go
	case extraWorked:
		b.workedOnExtra(*event, &effect.entity) // building_extras.go
	case ruinWorked:
		b.workedOnRuin(*event, &effect.entity) // building_ruin.go
	case movedIn:
		b.Entities[event.ActorID] = effect.entity
		b.moveIn(event.ActorID, event.Payload.HolderID) // building_home.go
		effect.entity = b.Entities[event.ActorID]
	case siteWorked:
		b.workedOnSite(*event, &effect.entity) // building_site.go
	case siteFed:
		b.fedOnSite(*event, &effect.entity) // building_day.go
	case thingMade:
		b.madeThing(*event, &effect.entity) // crafting.go
	case rawSold:
		b.soldRaw(*event, &effect.entity)
	case thingMended:
		b.mended(*event, &effect.entity)
	case "mystery_accused":
		b.recordAccusation(*event) // accuse.go
	case "actors_conversed":
		x := event.Payload.Dialogue
		b.noteFear(*event)       // fear.go
		b.noteConfidence(*event) // confide.go
		b.noteManners(*event)    // manners.go
		b.noteRequest(*event)
		b.smoothOver(*event)
		b.console(*event)    // ways.go
		b.plainTrust(*event) // ways.go
		if x.ContactGiver != "" {
			owner := event.ActorID
			if owner == x.ContactGiver {
				owner = event.Payload.Target
			}
			b.Contacts = append(slices.Clip(b.Contacts), sharedContact{Owner: owner, Person: x.ContactGiver, Address: x.Address, Number: x.Number, Tick: event.Tick, Sequence: event.Sequence})
		}
	case "letter_posted":
		p := event.Payload
		b.Letters = append(b.Letters, letter{Post: event.Sequence, From: event.ActorID, To: p.Target, Address: p.Address, Body: p.Body, Tick: event.Tick, ReplyTo: p.LetterSequence})
	case "letter_read":
		for i := range b.Letters {
			if b.Letters[i].Post == event.Payload.LetterSequence {
				b.Letters[i].ReadTick = event.Tick
				break
			}
		}
	case "plant_harvested":
		b.fineWork(event.ActorID, event.Tick)
		id := event.Payload.ItemID
		if _, exists := b.Entities[id]; exists {
			return fmt.Errorf("harvested item %q already exists", id)
		}
		b.Entities[id] = SpatialEntity{Kind: Item, Name: "mint sprig", Portable: true, Placement: Placement{HolderID: event.Payload.HolderID}}

		sprig := b.Entities[id]
		sprig.PickedTick = event.Tick // It wilts a day later (changes.go).
		b.Entities[id] = sprig

		plant := effect.entity
		plant.Growth.HarvestTick = event.Tick
		plant.Growth.HarvestSequence = event.Sequence
		effect.entity = plant

	case "plant_watered":
		effect.entity.Growth = plantGrowth{WateredTick: event.Tick, WateredSequence: event.Sequence}
	case "actor_listened", "target_examined", "room_searched":
		b.lookClosely(&effect.entity, event.Tick) // The actor's own effect: looking and listening closely.
		if event.Kind == "target_examined" {
			b.notePurpose(*event) // purposes.go
		}
	case "item_taken", "item_taken_discreetly":
		b.Entities[effect.entityID] = effect.entity
		b.haul(event.ActorID, effect.entityID, event.Tick)
		if event.Kind == "item_taken_discreetly" {
			b.fineWork(event.ActorID, event.Tick)
		}
	case "yard_take", "yard_mend", "yard_slip", "yard_fixed", "yard_lesson", "yard_refuse", "yard_known":
		effect.entity = b.finishYardTurn(*event)
	case "ward_seen", "ward_treat", "ward_visit", "ward_ask", "ward_carry", "ward_round":
		effect.entity = b.finishCare(*event)
	case "bucket_start", "bucket_pass", "bucket_watch", "bucket_slip", "bucket_done":
		effect.entity = b.finishDrillTurn(*event)
	case "herb_story":
		effect.entity = b.Entities[event.ActorID]
		effect.entity.LoreDay = townDay(event.Tick)
	case "herb_lesson", "herb_brew", "herb_spill":
		updated, err := b.finishBrew(*event)
		if err != nil {
			return err
		}
		effect.entity = updated
	case "remedy_taken":
		item := b.Entities[event.Payload.Target]
		if item.Placement.HolderID != event.ActorID || item.Gone || b.remedy(item.Name) != event.Payload.Body {
			return fmt.Errorf("missing remedy")
		}
		b.makeGone(event.Payload.Target)
		effect.entity, _ = b.remedyEffect(event.ActorID, event.Payload.Body, b.Entities[event.ActorID], event.Tick)
	case "flower_explained":
		effect.entity = b.Entities[event.ActorID]
		effect.entity.AskedFlower = townDay(event.Tick)
	case "flowers_declined":
		b.receivedFlowers(*event)
	case "item_given":
		b.Entities[effect.entityID] = effect.entity // The thing changes hands before the reward does.
		b.completeQuest(*event)
		b.receivedFlowers(*event)
		b.receivedGift(*event) // shop_needs.go
		b.iceGiven(*event)     // ice_cream.go
	case "money_lent":
		b.lend(event.Payload.Target, event.ActorID, event.Payload.Delta, event.Tick) // loans.go
		effect.entity = b.Entities[event.ActorID]
	case "money_repaid":
		b.paidBack(event.ActorID, event.Payload.Target, event.Payload.Delta, event.Tick) // loans.go
		effect.entity = b.Entities[event.ActorID]
	case stallPut, stallBought:
		b.Entities[effect.entityID] = effect.entity
		b.stallEvent(*event) // market_stall.go
	case stallRented:
		b.stallEvent(*event)
		effect.entity = b.Entities[event.ActorID]
	case donatedKind:
		b.Entities[effect.entityID] = effect.entity
		b.donated(*event) // hall_jumble.go
	case "item_bought":
		b.Entities[effect.entityID] = effect.entity
		b.settleSale(*event) // shops.go
	case "cabinet_played":
		b.Entities[effect.entityID] = effect.entity
		b.payCabinet(*event) // job_cabinet.go
		effect.entity = b.Entities[event.ActorID]
	case "cabinet_scored":
		b.recordCabinetScore(*event) // job_cabinet.go
	case "funeral_certify", "funeral_prepare", "funeral_sign":
		effect.entity = b.finishFuneralRequest(*event)
	case "job_left":
		b.releasePost(event.ActorID, effect.entity)
	case "job_asked":
		b.changePost(event.ActorID, effect.entity)
	case "work_done":
		b.thankForWork(*event) // lend_a_hand.go
	}
	b.Entities[effect.entityID] = effect.entity
	if event.Kind == "work_done" {
		b.afterTask(event.ActorID, event.Tick)
		b.usedThing(b.workTool(b.businessAt(b.Entities[event.ActorID].Placement.Cell)), event.Tick) // condition.go
	}
	if event.Kind == "actors_conversed" && event.Payload.Euchre != nil && event.Payload.Euchre.Speaker != "" {
		event.ActorID = event.Payload.Euchre.Speaker // The person at the table who spoke (cards.go).
		event.Payload.Target = event.Payload.Euchre.SpokenTo
	}
	if event.Kind == "actors_conversed" && event.Payload.Bridge != nil && event.Payload.Bridge.Speaker != "" {
		event.ActorID = event.Payload.Bridge.Speaker // The person at the table who spoke (bridge_play.go).
		event.Payload.Target = event.Payload.Bridge.SpokenTo
	}
	b.keptBringing(*event) // A thing promised, given (promises.go).
	if event.Kind == "actor_introduced" {
		b.noteGreeted(*event) // An introduction is a hello too (talk_acts.go).
	}
	if event.Kind == "actors_conversed" {
		b.takeOnWork(*event)   // After the speaker's own effect (lend_a_hand.go).
		b.noteMention(*event)  // follow_up.go
		b.askedThing(*event)   // follow_up_thing.go
		b.hearGoodTurn(*event) // reputation.go
		b.hearFight(*event)    // fight.go
		b.hearCrime(*event)    // crime_talk.go
		b.hearArrest(*event)   // arrest.go
		if event.Payload.Dialogue.Statement.Intent == walkOutIntent {
			b.declined(event.ActorID, event.Payload.Target, townDay(event.Tick))
		}
		b.applyBond(*event)
		b.applyWalk(*event)    // walk_together.go
		b.applyTelling(*event) // telling.go
		b.applyClose(*event)   // close_company.go
		b.applyOpen(*event)    // open_company.go
		b.rememberExplanation(*event)
		b.notePurpose(*event) // purposes.go
		b.rememberJoke(*event)
		b.noteTalk(*event) // connected_beats.go
		b.noteHobbyShare(*event)
		b.notePromise(*event) // promises.go
		b.noteLie(*event)     // lies_told.go
		b.keepSecret(*event)  // confidences.go
		b.noteToldOn(*event)
		b.noteMissed(*event)       // follow_ups.go
		b.noteWarning(*event)      // warnings.go
		b.noteFreeLine(*event)     // free_lines.go
		b.noteThanks(*event)       // thanks.go
		b.noteBreakageTalk(*event) // broke_sorry.go
		b.noteGreeted(*event)      // talk_acts.go
		b.noteThankKind(*event)    // kindness.go
		b.noteFeelTell(*event)     // feelings_told.go
		b.noteGangTalk(*event)     // gang_talk.go
		b.noteBorn(*event)         // born_talk.go
		b.noteSeenTold(*event)     // seen_where.go
		b.noteOpinion(*event)      // opinions.go
		b.noteNightTalk(*event)    // night_talk.go
		b.noteView(*event)         // views.go
		b.noteShowTalk(*event)     // show_talk.go
		b.noteTownsfolkAct(*event) // townsfolk_acts.go
		b.noteAskedWrong(*event)   // wrong.go
		b.noteHobbyShow(*event)    // hobby_show.go
	}
	if event.Kind == "walked_out" {
		b.beginWalkingOut(event.ActorID, event.Payload.Target, townDay(event.Tick))
	}
	b.comicWitnesses(*event)
	b.witnessGoodTurn(*event) // reputation.go
	b.trustHelper(*event)     // trust_earned.go
	b.struck(*event)          // fight.go
	b.mendedBySlop(*event)    // brawl_magic.go
	b.blasted(*event)         // brawl_magic.go
	b.robbed(*event)          // brawl_town.go
	b.stirred(*event)         // brawl_gangs.go
	b.glassesKnocked(*event)  // glasses.go
	b.gangChanged(*event)     // brawl_join.go
	b.picked(*event)          // brawl_pockets.go
	b.burgled(*event)         // brawl_burglars.go
	b.askedPicks(*event)      // brawl_locks.go
	b.ringed(*event)          // brawl_ring.go
	b.noteTails(*event)       // brawl_tails.go
	b.leaned(*event)          // brawl_rackets.go
	b.sold(*event)            // brawl_burglars.go
	b.traded(*event)          // brawl_trade.go
	b.tipped(*event)          // hobby_earnings.go
	b.coached(*event)         // coaching.go
	b.answeredToPlay(*event)  // playing_together.go
	b.agreedToPlay(*event)    // meet_to_play.go
	b.bandChanged(*event)     // bands.go
	b.musicMoved(*event)      // music_passed.go
	b.shiftsAgreed(*event)    // shift_trade.go
	b.orderMade(*event)       // music_orders.go
	b.sang(*event)            // singing.go
	b.doorKnocked(*event)     // door_knock.go
	b.doorAnswered(*event)    // door_knock.go
	b.joinedIn(*event)        // playing_together.go
	b.tookUpPart(*event)      // playing_together.go
	b.danced(*event)          // hall_dance.go
	b.swam(*event)            // swimming.go
	b.stargazed(*event)       // night_sky.go
	b.firesideTurned(*event)  // fireside.go
	b.classTaken(*event)      // hall_class.go
	b.takenAway(*event)       // arrest.go
	b.carried(*event)         // laying_out.go
	b.toGraveyard(*event)     // funeral.go
	b.buriedApply(*event)     // funeral.go
	b.refused(*event)         // rewind.go
	b.endMystery(*event)      // mystery_law.go
	b.taught(*event)          // master.go
	b.gymPaid(*event)         // brawl_gym.go
	b.sworn(*event)           // join_law.go
	if event.Kind == "station_answered" && event.Payload.Verdict == "fight" {
		b.fetchLaw(b.Entities[event.ActorID].Placement.Cell, event.ActorID, event.Tick)
	}
	b.witnessFight(*event)
	defer b.noticeArms(*event) // Last, after anything else noted of it (brawl_arms.go).
	b.refuseService(*event)
	if event.Kind == "actor_went_home" {
		b.eveningSighting(*event) // Seen arriving.
	}
	b.firstImpression(*event, firstMeeting)
	if event.Kind == "actors_conversed" && event.Payload.Dialogue.Statement.Intent == "answer_first" {
		for _, id := range []string{event.ActorID, event.Payload.Target} {
			if id == event.Payload.Target && !b.carriesTheNews(id, event.Payload.Dialogue.Statement.Topic) {
				continue
			}
			person := b.Entities[id]
			if person.Kind != Actor {
				continue
			}
			person.Occupied = true
			person.WeightTurns = b.weightLength()
			if id == event.ActorID {
				person.Attention = event.Payload.Target
			} else {
				person.Attention = event.ActorID
			}
			b.Entities[id] = person
		}
	}
	if event.Kind == "actors_conversed" && event.Payload.Dialogue.Condition == doingFine {
		person := b.Entities[event.Payload.Target]
		if person.Kind == Actor {
			person.Occupied = false
			person.WeightTurns = 0
			person.Attention = ""
			b.Entities[event.Payload.Target] = person
		}
	}
	if placesItem {
		b.recordWitnesses(*event)
	}
	return nil
}

func (b *Town) recordOpenCheckIn(event Event) {
	entry := NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Action: ActionSpeak, Open: true, Subject: event.Payload.Target, Asked: true}
	b.appendSighting(event.ActorID, entry)
	entry.Subject, entry.Asked = event.ActorID, false
	b.appendSighting(event.Payload.Target, entry)
	heard := entry
	heard.Overheard, heard.Asked = true, false
	heard.Subject, heard.Target = event.ActorID, event.Payload.Target
	for id, e := range b.Entities {
		if !e.aware() || id == event.ActorID || id == event.Payload.Target {
			continue
		}
		view, err := b.sightOf(event.Scope, id)
		if err != nil || !view.hasTarget(event.ActorID) || !view.hasTarget(event.Payload.Target) {
			continue
		}
		b.appendSighting(id, heard)
	}
}

func (b *Town) recordAnswerFirst(event Event) {
	about := event.Payload.Dialogue.Statement.Topic
	b.appendSighting(event.ActorID, NotebookEntry{
		Tick: event.Tick, SourceSequence: event.Sequence, Subject: about, Action: ActionSpeak, Condition: resting, Answered: true,
	})
	b.appendSighting(event.Payload.Target, NotebookEntry{
		Tick: event.Tick, SourceSequence: event.Sequence, Subject: event.ActorID, Action: ActionSpeak, Reported: event.Payload.Dialogue.Statement.Source,
	})
	seen, err := b.sightOf(event.Scope, about)
	if err == nil && seen.hasTarget(event.ActorID) && seen.hasTarget(event.Payload.Target) {
		b.appendSighting(about, NotebookEntry{
			Tick: event.Tick, SourceSequence: event.Sequence, Subject: event.ActorID, Action: ActionSpeak, Condition: resting, Heard: true,
		})
	}
}

// Keep the public question so either conversation can be picked up next
// turn. No private words, unseen speakers or second-hand facts are copied.
func (b *Town) hearGroupQuestion(event Event) {
	x := event.Payload.Dialogue
	if !publicQuestion(x) {
		return
	}
	speaker := event.ActorID
	for id, e := range b.Entities {
		if id == event.Payload.Target || !b.besideSpeaker(id, speaker) || e.Occupied ||
			(e.Attention != "" && e.Attention != speaker && e.Attention != event.Payload.Target) {
			continue
		}
		view, err := b.sightOf(event.Scope, id)
		if err != nil || !view.hasTarget(speaker) || !view.hasTarget(event.Payload.Target) ||
			!b.withinEarshot(id, b.Entities[speaker].Placement.Cell, conversationReach) ||
			(b.missesWords(id, event.Sequence) && !b.listeningToCircle(id, event)) {
			continue
		}
		b.appendSighting(id, NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Action: ActionSpeak,
			Subject: speaker, Target: event.Payload.Target, Joined: true, GroupQuestion: x.Words})
	}
}

func (b *Town) recordAside(event Event) {
	speaker := b.Entities[event.ActorID].Placement.Cell
	if event.Payload.Dialogue.Statement.Topic == tableTopic {
		// Both people at the table keep their own side of the exchange.
		at := NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Action: ActionSpeak, Target: event.ActorID, Joined: true, Complaint: event.Payload.Dialogue.Complaint}
		at.Witness, at.About, at.From = rumorFields(event)
		at.Subject = event.Payload.Target
		b.appendSighting(event.ActorID, at)
		at.Subject = event.ActorID
		b.appendSighting(event.Payload.Target, at)
	}
	table := b.Entities[event.Payload.Target].Placement.Cell
	for id, e := range b.Entities {
		if !e.aware() || id == event.ActorID || id == event.Payload.Target {
			continue
		}
		if event.Payload.Dialogue.Statement.Topic == tableTopic && e.Placement.HolderID == "" && e.Placement.Cell == table {
			// Someone at the table is part of the exchange, not a bystander.
			b.appendSighting(id, NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Action: ActionSpeak,
				Subject: event.ActorID, Target: event.Payload.Target, Joined: true, Complaint: event.Payload.Dialogue.Complaint,
				Witness: event.Payload.Dialogue.RumorWitness, About: rumorAbout(event), From: event.Payload.Dialogue.RumorFrom})
			continue
		}
		view, err := b.sightOf(event.Scope, id)
		if err != nil {
			continue
		}
		seesSpeaker := view.hasTarget(event.ActorID)
		if b.overTheWall(id, event.ActorID) {
			continue // Behind their own garden wall. Shouts and children's safety aren't this rule's (building_extras.go).
		}
		// A voice can carry past a corner as a fragment after the speaker is out of sight.
		// Farther than that, the sound is only a murmur.
		if !seesSpeaker && b.soundReaches(speaker, e.Placement.Cell, fragmentReach) {
			b.appendSighting(id, NotebookEntry{
				Tick: event.Tick, SourceSequence: event.Sequence, Action: ActionSpeak, Fragment: true,
			})
			continue
		}
		if !seesSpeaker && b.soundReaches(speaker, e.Placement.Cell, murmurReach) {
			b.appendSighting(id, NotebookEntry{
				Tick: event.Tick, SourceSequence: event.Sequence, Action: ActionSpeak, Murmur: true,
			})
			continue
		}
		reach := conversationReach
		focused := b.listeningToCircle(id, event)
		if focused {
			reach = fragmentReach
		}
		if !seesSpeaker || !view.hasTarget(event.Payload.Target) || !b.withinEarshot(id, speaker, reach) {
			continue
		}
		occupied := e.Occupied
		elsewhere := e.Attention != "" && e.Attention != event.ActorID && e.Attention != event.Payload.Target
		if occupied {
			e.Occupied = false
			e.WeightTurns = 0
			e.Attention = ""
			b.Entities[id] = e
		}
		// Only a circle that started at the same moment as an answer can overlap or yield.
		together := event.Payload.Dialogue.Statement.Topic != tableTopic
		tired := b.missesWords(id, event.Sequence) // Exhausted, missing half of what's said (sleep_length.go).
		aside := NotebookEntry{
			Tick: event.Tick, SourceSequence: event.Sequence, Subject: event.ActorID, Target: event.Payload.Target, Action: ActionSpeak, Aside: true, Complaint: event.Payload.Dialogue.Complaint,
			Yielded: together && event.Payload.Dialogue.Reply == "" && !occupied && !elsewhere && !tired, Missed: (together && event.Payload.Dialogue.Reply != "") || occupied || elsewhere || tired, Elsewhere: elsewhere,
		}
		if focused && !occupied && !elsewhere {
			aside.Missed = false
		}
		if !aside.Missed {
			aside.Witness, aside.About, aside.From = rumorFields(event)
		}
		b.appendSighting(id, aside)
	}
}

func (b *Town) recordPickedUp(event Event) {
	entry := NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Action: ActionSpeak, Condition: event.Payload.Dialogue.Condition, Subject: event.ActorID, Asked: true}
	b.appendSighting(event.Payload.Target, entry)
	entry.Subject, entry.Asked = event.Payload.Target, false
	b.appendSighting(event.ActorID, entry)
	heard := entry
	heard.Overheard, heard.Asked = true, false
	heard.Subject, heard.Target = event.Payload.Target, event.ActorID
	for id, e := range b.Entities {
		if !e.aware() || id == event.ActorID || id == event.Payload.Target {
			continue
		}
		view, err := b.sightOf(event.Scope, id)
		if err != nil || !view.hasTarget(event.ActorID) || !view.hasTarget(event.Payload.Target) {
			continue
		}
		b.appendSighting(id, heard)
	}
}

func (b *Town) openQuestionTo(owner string, before uint64) (NotebookEntry, bool) {
	for i := len(b.Notebooks[owner]) - 1; i >= 0; i-- {
		e := b.Notebooks[owner][i]
		if e.SourceSequence >= before {
			continue
		}
		if e.Open && !e.Overheard && !e.Asked {
			return e, true
		}
	}
	return NotebookEntry{}, false
}

func (b *Town) openCheckInAbout(owner, about string, before uint64) (NotebookEntry, bool) {
	for i := len(b.Notebooks[owner]) - 1; i >= 0; i-- {
		e := b.Notebooks[owner][i]
		if e.SourceSequence >= before {
			continue
		}
		if e.Overheard && e.Open && e.Target == about {
			return e, true
		}
	}
	return NotebookEntry{}, false
}

func (b *Town) overhearCheckIn(event Event, heard NotebookEntry) {
	heard.Overheard = true
	heard.Asked = false
	heard.Target = event.Payload.Target
	heard.Subject = event.ActorID
	for id, e := range b.Entities {
		if !e.aware() || id == event.ActorID || id == event.Payload.Target {
			continue
		}
		view, err := b.sightOf(event.Scope, id)
		if err != nil || !view.hasTarget(event.ActorID) || !view.hasTarget(event.Payload.Target) {
			continue
		}
		b.appendSighting(id, heard)
	}
}

func (b *Town) recordWitnesses(event Event) {
	entry := NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: event.ActorID, Target: event.Payload.Target}
	b.noteGameWitnesses(event) // A game played to the end (shared_events.go).
	switch event.Kind {
	case "actors_conversed", "call_answered":
		x := event.Payload.Dialogue
		if x.Open {
			b.recordOpenCheckIn(event)
			return
		}
		if x.Statement.Intent == "answer_first" {
			b.recordAnswerFirst(event)
			return
		}
		if x.Statement.Intent == "pick_up" || x.Statement.Intent == "respond" {
			b.recordPickedUp(event)
			return
		}
		if x.Statement.Intent == "aside" {
			b.recordAside(event)
			return
		}
		b.hearGroupQuestion(event)
		if b.recordRumor(event) {
			return
		}
		if x.Fragment {
			b.appendSighting(event.ActorID, NotebookEntry{
				Tick: event.Tick, SourceSequence: event.Sequence, Action: ActionSpeak, Fragment: true,
			})
			return
		}
		if x.Statement.Intent == "both" {
			b.appendSighting(event.ActorID, NotebookEntry{
				Tick: event.Tick, SourceSequence: event.Sequence, Subject: event.Payload.Target, Action: ActionSpeak, Bridged: true,
			})
			b.weighDeliveryTime(event)
			return
		}
		if x.Condition != "" {
			entry.Subject, entry.Target, entry.Action = event.Payload.Target, "", ActionSpeak
			entry.Condition, entry.Asked = x.Condition, true
			b.appendSighting(event.ActorID, entry)
			entry.Subject, entry.Asked = event.ActorID, false
			b.appendSighting(event.Payload.Target, entry)

			b.overhearCheckIn(event, entry)

			return
		}
		heard := func(owner, speaker string, source uint64) {
			if source != 0 {
				b.appendSighting(owner, NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: speaker, Action: ActionSpeak, Reported: source})
			}
		}
		heard(entry.Target, entry.Subject, x.SpeakerSource)
		heard(entry.Subject, entry.Target, x.ReplySource)
		b.settleFollowUps(event) // follow_ups.go
		return
	case "actor_introduced":
		b.toldName(entry.Target, entry.Subject, event.Tick) // To give their own in turn (intro_back.go).
		// Familiarity starts with the person addressed. Keep the source of
		// their first introduction even if the speaker repeats it later.
		if !b.recognizes(entry.Target, entry.Subject) {
			entry.Action = ActionIntroduce
			b.appendSighting(entry.Target, entry)
		}
		return
	case "walked_out":
		entry.Action = ActionWalkOut // courtship.go
	case "studied":
		entry.Action = ActionStudy // reading.go
	case "hobby_practised":
		entry.Action = hobbyAction(event.Payload.Body)
		if entry.Action.Hobby() == "music" {
			return
		} // Earshot is sampled separately.
	case piecePlayed: // Heard, not seen.
		return
	case "hobby_shown":
		b.noteShowWitnesses(event) // hobby_show.go
		return
	case faceSeenKind:
		for _, viewer := range strings.Fields(event.Payload.Viewers) {
			b.appendSighting(viewer, NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: event.ActorID, Action: SightFace})
		}
		return
	case "actor_rested":
		if b.Entities[event.ActorID].Seated {
			return // Only sitting down is observable.
		}
		entry.Action = ActionRest
	case "bug_handled":
		if event.Payload.Body != "bug-caught" {
			return
		}
		entry.Action = SightBugCatch // bug_catches.go
	case "cabinet_scored":
		if event.Payload.Value != 1 {
			return // Only topping the board is worth a look.
		}
		entry.Action = SightCabinetBest // job_cabinet.go
	case racedKind, dancedKind, swamKind, stargazedKind, firesideKind, siteWorked, ruinWorked:
		b.noteOuting(event) // outing_news.go
		return
	case "actor_hid":
		entry.Action = ActionHide // The witness sees the actor duck before cover blocks the view.
	case "plant_harvested":
		entry.Action = ActionHarvest
	case "item_eaten":
		entry.Action = ActionEat // eating.go
	case "door_knocked":
		entry.Action = ActionKnock
	case "door_opened", "container_opened":
		entry.Action = ActionOpen
	case "door_closed", "container_closed":
		entry.Action = ActionClose
	case "item_taken":

		entry.Action = ActionTake
	case "item_dropped":
		entry.Action = ActionDrop
	case "item_put":
		entry.Action, entry.Container = ActionPut, event.Payload.HolderID
	default:
		return
	}
	for id, e := range b.Entities {
		if !e.aware() || id == event.ActorID || (entry.Action == ActionWalkOut && id == entry.Target) {
			continue
		}
		view, err := b.sightOf(event.Scope, id)
		// What someone eats is seen as they eat it, though what they carry isn't (eating.go).
		if err != nil || !view.hasTarget(entry.Subject) || (entry.Target != "" && entry.Action != ActionEat && !view.hasTarget(entry.Target)) ||
			(entry.Container != "" && !view.hasTarget(entry.Container)) {
			continue
		}
		if (entry.Action.Hobby() != "" || entry.Action == ActionStudy) && b.sawPracticeLately(id, entry) {
			continue // Still at it: seen once (hobby_trip.go).
		}
		b.appendSighting(id, entry)
	}
}

func (b *Town) appendSighting(owner string, entry NotebookEntry) {
	if b.Notebooks == nil {
		b.Notebooks = make(map[string][]NotebookEntry)
	}
	// A staged timeline shares its old pages with the committed one.
	if b.Entities[owner].Dead {
		return
	}
	b.Notebooks[owner] = append(slices.Clip(b.Notebooks[owner]), entry)
}

func (b *Town) entryAt(owner string, sequence uint64) (NotebookEntry, bool) {
	entries := b.Notebooks[owner]
	i, found := slices.BinarySearchFunc(entries, sequence, func(entry NotebookEntry, seq uint64) int {
		return cmp.Compare(entry.SourceSequence, seq)
	})
	if !found {
		return NotebookEntry{}, false
	}
	return entries[i], true
}

// firsthandAt looks up a participant or eyewitness memory by event sequence.
func (b *Town) firsthandAt(owner string, sequence uint64) (NotebookEntry, bool) {
	e, found := b.entryAt(owner, sequence)
	if e.Reported != 0 {
		return NotebookEntry{}, false
	}
	return e, found
}

// The listener's first introduction is the durable source of familiarity.
func (b *Town) recognizes(listener, speaker string) bool {
	return b.knewBefore(listener, speaker) || slices.ContainsFunc(b.Notebooks[listener], func(e NotebookEntry) bool {
		return e.Action == ActionIntroduce && e.Subject == speaker
	})
}

// Notebook returns one actor's own observations for read-only inspection.
func (b *Town) Notebook(actor string) ([]NotebookEntry, error) {
	if b == nil {
		return nil, fmt.Errorf("this timeline has no notebooks")
	}
	if b.Entities[actor].Kind != Actor {
		return nil, fmt.Errorf("unknown notebook owner %q", actor)
	}
	return slices.Clone(b.Notebooks[actor]), nil
}

func (b *Town) validateNotebooks(tick int64) error {
	for owner, entries := range b.Notebooks {
		if b.Entities[owner].Kind != Actor || len(entries) == 0 {
			return fmt.Errorf("invalid saved notebook for %q", owner)
		}
		introduced := make(map[string]bool)
		var prev NotebookEntry
		for _, e := range entries {
			if e.Tick <= 0 || e.Tick < prev.Tick || e.Tick > tick || e.SourceSequence <= prev.SourceSequence ||
				(e.Action != ActionSpeak && (e.Reported != 0 || e.Condition != "")) || (e.Asked && e.Condition == "" && !e.Open) ||
				(e.Container != "" && e.Action != ActionPut && e.Action != SightHandMovement) || e.Subject == owner ||
				(e.Action != ActionListen && e.Sound != "") ||
				(e.Action != ActionListen && e.Action != SightHandMovement && !e.Fragment && !e.Murmur && b.Entities[e.Subject].Kind != Actor) {
				return fmt.Errorf("invalid notebook sighting for %q at sequence %d", owner, e.SourceSequence)
			}
			if err := b.validClueNote(owner, e); err != nil {
				return err
			}
			if err := b.validRumorNote(owner, e); err != nil {
				return err
			}
			if err := b.validConfrontNote(owner, e); err != nil {
				return err
			}
			if e.Sympathy != "" && (!b.hasGrief() || !e.Aside || e.Action != ActionSpeak || b.Entities[e.Sympathy].Kind != Actor) {
				return fmt.Errorf("invalid sympathy heard for %q at sequence %d", owner, e.SourceSequence)
			}
			if !b.validConfession(owner, e) {
				return fmt.Errorf("invalid confession memory for %q at sequence %d", owner, e.SourceSequence)
			}
			if (e.Feeling != "" || e.Strength != 0) && (!b.keepsMemories() || e.Strength < 1 || e.Strength > maxFelt ||
				!slices.Contains([]string{feelPleased, feelIrritated, feelLow, feelEmbarrassed}, e.Feeling)) {
				return fmt.Errorf("invalid remembered feeling for %q at sequence %d", owner, e.SourceSequence)
			}
			if e.GroupQuestion != "" && (e.Action != ActionSpeak || !e.Joined || e.Subject == e.Target || e.Target == owner || e.Complaint) {
				return fmt.Errorf("invalid group question for %q at sequence %d", owner, e.SourceSequence)
			}
			if e.Complaint && (e.Action != ActionSpeak || (!e.Aside && !e.Joined)) {
				return fmt.Errorf("invalid complaint memory for %q at sequence %d", owner, e.SourceSequence)
			}
			if (e.Expression != "") != (e.Action == SightExpression) {
				return fmt.Errorf("invalid expression sighting for %q at sequence %d", owner, e.SourceSequence)
			}
			switch e.Action {
			case SightExpression:
				if !validExpression(e.Expression) || e.Target != "" || e.Container != "" {
					return fmt.Errorf("invalid expression sighting for %q at sequence %d", owner, e.SourceSequence)
				}
			case ActionListen:
				if e.Subject != "" || e.Target != "" || e.Sound.SoundPhrase() == "" {
					return fmt.Errorf("invalid sound memory for %q at sequence %d", owner, e.SourceSequence)
				}
			case SightKindness:
				if err := b.validKindnessSighting(owner, e); err != nil {
					return err
				}
			case SightRobbery, SightPick, SightBreakIn, SightDemand, SightSmash, SightArmed, SightBout:
				if err := b.validCrimeSighting(owner, e); err != nil {
					return err
				}
			case SightAttack:
				if err := b.validFightSighting(owner, e); err != nil {
					return err
				}
			case SightArrest:
				if err := b.validArrestSighting(owner, e); err != nil {
					return err
				}
			case SightCarried:
				if err := b.validCarriedSighting(owner, e); err != nil {
					return err
				}
			case SightBody:
				if err := b.validBodySighting(owner, e); err != nil {
					return err
				}
			case SightBurial:
				if err := b.validBurialSighting(owner, e); err != nil {
					return err
				}
			case hobbyAction("painting"), hobbyAction("yo-yo"), hobbyAction("dancing"), hobbyAction("whittling"), SightForms, ActionStudy:
				if b.Entities[e.Subject].Kind != Actor || e.Subject == owner || e.Target != "" {
					return fmt.Errorf("invalid forms sighting for %q at sequence %d", owner, e.SourceSequence)
				}
			case ActionWalkOut:
				if b.Entities[e.Subject].Kind != Actor || e.Subject == owner || e.Target == "" || e.Target == owner ||
					b.Entities[e.Target].Kind != Actor {
					return fmt.Errorf("invalid walking-out sighting for %q at sequence %d", owner, e.SourceSequence)
				}
			case performAction("painting"), performAction("yo-yo"), performAction("dancing"), performAction("whittling"), performAction("music"):
				if b.Entities[e.Subject].Kind != Actor || e.Subject == owner ||
					e.Target != "" && (e.Target == e.Subject || e.Target == owner || b.Entities[e.Target].Kind != Actor) {
					return fmt.Errorf("invalid performance sighting for %q at sequence %d", owner, e.SourceSequence)
				}
			case SightFace:
				if b.Entities[e.Subject].Kind != Actor || e.Subject == owner || e.Target != "" {
					return fmt.Errorf("invalid face sighting for %q at sequence %d", owner, e.SourceSequence) // faces_met.go
				}
			case ActionCards, ActionFootball, ActionCricket, ActionPoker:
				if b.Entities[e.Subject].Kind != Actor || e.Subject == owner ||
					e.Target != "" && (e.Target == e.Subject || e.Target == owner || b.Entities[e.Target].Kind != Actor) {
					return fmt.Errorf("invalid game sighting for %q at sequence %d", owner, e.SourceSequence) // shared_events.go
				}
			case SightFall:
				if p, ok := b.deathOf(e.Subject); !ok || e.Target != "" && e.Target != b.killerOf(p) {
					return fmt.Errorf("invalid fall sighting for %q at sequence %d", owner, e.SourceSequence)
				}
			case SightHandMovement:
				if e.Subject != "" || e.Target != "" ||
					(e.Container != "" && b.Entities[e.Container].Kind != Container) {
					return fmt.Errorf("invalid hand movement sighting for %q at sequence %d", owner, e.SourceSequence)
				}
			case ActionSpeak:
				if e.Fragment || e.Murmur {
					if e.Fragment && e.Murmur || e.Subject != "" || e.Target != "" || e.Condition != "" || e.Reported != 0 || e.Aside || e.Overheard || e.Open || e.Answered || e.Heard || e.Asked || e.Yielded || e.Missed || e.Elsewhere || e.Bridged {
						return fmt.Errorf("invalid fragment for %q at sequence %d", owner, e.SourceSequence)
					}
					break
				}
				if (e.Yielded && !e.Aside) || (e.Missed && (!e.Aside || e.Yielded)) || (e.Elsewhere && (!e.Aside || !e.Missed || e.Yielded)) {
					return fmt.Errorf("invalid yield for %q at sequence %d", owner, e.SourceSequence)
				}
				if e.Joined {
					if e.Condition != "" || e.Reported != 0 || e.Overheard || e.Open || e.Answered || e.Heard || e.Aside || e.Asked ||
						e.Yielded || e.Missed || e.Elsewhere || e.Bridged || b.Entities[e.Subject].Kind != Actor || (e.Target != owner && b.Entities[e.Target].Kind != Actor) {
						return fmt.Errorf("invalid table memory for %q at sequence %d", owner, e.SourceSequence)
					}
					break
				}
				if e.Bridged {
					if e.Condition != "" || e.Reported != 0 || e.Overheard || e.Open || e.Answered || e.Heard || e.Aside || e.Asked || e.Yielded || e.Missed || b.Entities[e.Subject].Kind != Actor {
						return fmt.Errorf("invalid bridge for %q at sequence %d", owner, e.SourceSequence)
					}
					break
				}
				if e.Aside {
					if e.Condition != "" || e.Reported != 0 || e.Overheard || e.Open || e.Answered || e.Heard || e.Asked || e.Target == "" ||
						b.Entities[e.Subject].Kind != Actor || b.Entities[e.Target].Kind != Actor {
						return fmt.Errorf("invalid aside for %q at sequence %d", owner, e.SourceSequence)
					}
					break
				}
				if e.Open {
					if e.Condition != "" || e.Reported != 0 || e.Answered {
						return fmt.Errorf("invalid open check-in for %q at sequence %d", owner, e.SourceSequence)
					}
					if e.Overheard {
						asker, heardAsker := b.firsthandAt(e.Subject, e.SourceSequence)
						listener, heardListener := b.firsthandAt(e.Target, e.SourceSequence)
						if e.Asked || e.Target == "" || !heardAsker || !heardListener || !asker.Open || !asker.Asked || asker.Overheard || asker.Subject != e.Target ||
							!listener.Open || listener.Asked || listener.Overheard || listener.Subject != e.Subject {
							return fmt.Errorf("invalid open check-in for %q at sequence %d", owner, e.SourceSequence)
						}
						break
					}
					other, found := b.firsthandAt(e.Subject, e.SourceSequence)
					if e.Target != "" || !found || !other.Open || other.Overheard || other.Asked == e.Asked || other.Subject != owner {
						return fmt.Errorf("invalid open check-in for %q at sequence %d", owner, e.SourceSequence)
					}
					break
				}
				if e.Answered {
					_, heard := b.openCheckInAbout(owner, e.Subject, e.SourceSequence)
					if !b.validCheckInCondition(e.Condition) || e.Condition != resting || e.Asked || e.Overheard || e.Reported != 0 || e.Target != "" || !heard {
						return fmt.Errorf("invalid early answer for %q at sequence %d", owner, e.SourceSequence)
					}
					break
				}
				if e.Heard {
					answer, found := b.entryAt(e.Subject, e.SourceSequence)
					_, asked := b.openQuestionTo(owner, e.SourceSequence)
					if e.Condition != resting || e.Asked || e.Overheard || e.Answered || e.Open || e.Reported != 0 || e.Target != "" ||
						!found || !answer.Answered || answer.Subject != owner || answer.Condition != resting || !asked {
						return fmt.Errorf("invalid heard answer for %q at sequence %d", owner, e.SourceSequence)
					}
					break
				}
				if e.Overheard {
					asker, heardAsker := b.firsthandAt(e.Subject, e.SourceSequence)
					listener, heardListener := b.firsthandAt(e.Target, e.SourceSequence)
					if !b.validCheckInCondition(e.Condition) || e.Asked || e.Reported != 0 || e.Target == "" ||
						!heardAsker || !heardListener || !asker.Asked || asker.Subject != e.Target || listener.Asked || listener.Subject != e.Subject ||
						asker.Condition != e.Condition || listener.Condition != e.Condition {
						return fmt.Errorf("invalid overheard check-in for %q at sequence %d", owner, e.SourceSequence)
					}
					break
				}
				if e.Condition != "" {
					other, found := b.firsthandAt(e.Subject, e.SourceSequence)
					if !b.validCheckInCondition(e.Condition) || e.Reported != 0 || e.Target != "" ||
						!found || other.Subject != owner || other.Tick != e.Tick || other.Condition != e.Condition || other.Asked == e.Asked {
						return fmt.Errorf("invalid check-in for %q at sequence %d", owner, e.SourceSequence)
					}
					break
				}
				if e.Witness != "" || e.Denied {
					if e.Target != "" {
						return fmt.Errorf("invalid rumor for %q at sequence %d", owner, e.SourceSequence)
					}
					break // Checked by validRumorNote.
				}
				if e.Response != "" {
					break // A confrontation, checked by validConfrontNote.
				}
				if e.Confessed != "" {
					break // A confidence told, checked by validConfession (confide.go).
				}
				fact, ok := b.entryAt(e.Subject, e.Reported)
				if ok && fact.Reported != 0 {
					// Passed on again: an account of a sighting, or of a check-in overheard.
					_, observed := b.reportedObservation(fact)
					_, overheard := b.overheardReport(fact)
					ok = observed || overheard
				}
				if !ok || fact.Tick > e.Tick || e.Reported >= e.SourceSequence || e.Target != "" {
					return fmt.Errorf("invalid reported sighting for %q at sequence %d", owner, e.SourceSequence)
				}
			case ActionIntroduce:
				if e.Target != owner || introduced[e.Subject] {
					return fmt.Errorf("invalid introduction for %q at sequence %d", owner, e.SourceSequence)
				}
				introduced[e.Subject] = true
			case ActionGoOut, ActionGoHome, ActionMove:
				// Checked by validClueNote.
			case SightRace, SightDive, SightFlop, SightDancing, SightRareSky, SightStory, SightSong, SightHouseUp, SightDown:
				if err := b.validOutingSeen(e); err != nil {
					return err
				}
			case ActionRest, SightBugCatch, SightCabinetBest:
				if e.Target != "" {
					return fmt.Errorf("unexpected target in a rest or bug-catch sighting")
				}
			case ActionHide:
				if !b.Entities[e.Target].ProvidesCover {
					return fmt.Errorf("invalid hiding place in a notebook sighting")
				}
			case ActionHarvest:
				if !b.Entities[e.Target].Growth.Harvested || b.Entities[e.Target].Kind != Planter {
					return fmt.Errorf("invalid harvested planter in a notebook sighting")
				}
			case ActionKnock:
				if b.Entities[e.Target].Kind != Door {
					return fmt.Errorf("invalid door in a notebook sighting")
				}
			case ActionOpen, ActionClose:
				if kind := b.Entities[e.Target].Kind; kind != Door && kind != Container {
					return fmt.Errorf("invalid target in a notebook sighting")
				}
			case ActionEat:
				if !b.sawEaten(e) {
					return fmt.Errorf("invalid eating sighting for %q at sequence %d", owner, e.SourceSequence)
				}
			case ActionTake, ActionDrop, ActionPut:
				item := b.Entities[e.Target]
				if item.Kind != Item || !item.Portable ||
					(e.Action == ActionPut && b.Entities[e.Container].Kind != Container) {
					return fmt.Errorf("invalid item transfer sighting for %q at sequence %d", owner, e.SourceSequence)
				}
			default:
				return fmt.Errorf("unknown notebook action %q", e.Action)
			}
			prev = e
		}
	}
	return nil
}
