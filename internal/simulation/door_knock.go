// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
)

// A knock on the player's own door (docs/plans/sound.md, "A time to meet"; owner, 28
// December 2026: "you're told, and you pick"). Townsfolk open to whoever they know
// (visit.go). The player, in and awake, is told who it is, and lets them in or leaves
// it. Whoever's knocked waits a few minutes on the step, then goes, and some of them
// mind. Somebody asked round is let straight in (meet_to_play.go).

const (
	ActionLetIn     ActionKind = "let_in"         // Whoever's at the door.
	ActionLeaveDoor ActionKind = "leave_the_door" // Not answering it.

	letInKind   = "let_in"
	doorLeft    = "door_left"     // By the player, telling them nobody's coming.
	gaveUpKnock = "gave_up_knock" // By whoever knocked, its Target the player.
)

var (
	doorWait  = seededNumber{"waits at the door, in minutes", 4, 9}
	doorMinds = seededNumber{"minds not being let in", 15, 45} // Out of a hundred; twice as likely for the prickly.
)

var doorPhraseIDs = []string{"door-knock", "door-knock-stranger", "door-let-in", "door-leave", "door-gave-up", "fail-door-nobody"}

// DoorKnock is somebody on the player's doorstep.
type DoorKnock struct {
	Who   string
	Until int64
}

// knockedHere is a townsperson's knock the player can answer.
func (b *Town) knockedHere(event Event) bool {
	me := b.playerID()
	return event.Kind == "door_knocked" && event.Payload.Destination.FloorID == "" && b.Home != nil && b.Home.Door != "" && event.Payload.Target == b.Home.Door &&
		b.isTownsfolk(event.ActorID) && me != "" && b.Entities[me].aware() && b.homeAt(b.Entities[me].Placement.Cell) == b.Home
}

// doorKnocked has them wait on the step for an answer.
func (b *Town) doorKnocked(event Event) {
	if !b.knockedHere(event) || b.AtDoor != nil {
		return
	}
	b.AtDoor = &DoorKnock{event.ActorID, event.Tick + b.minutesOf(event.ActorID, doorWait)}
	e := b.Entities[event.ActorID]
	b.waitAbout(event.ActorID, &e, b.AtDoor.Until+1) // Until they've given up (doorstep).
	b.Entities[event.ActorID] = e
}

// atMyDoor is whoever's still waiting there, or nobody.
func (b *Town) atMyDoor(id string) string {
	if b.AtDoor == nil || id != b.playerID() || b.homeAt(b.Entities[id].Placement.Cell) != b.Home || b.Entities[b.AtDoor.Who].Placement.Cell != b.Home.Outside {
		return ""
	}
	return b.AtDoor.Who
}

// AtTheDoor is whoever's waiting at the player's door, by name, or nobody.
func (b *Town) AtTheDoor(id string) string {
	who := b.atMyDoor(id)
	if who == "" {
		return ""
	}
	return b.callerName(who)
}

func (b *Town) callerName(who string) string {
	if b.recognizes(b.playerID(), who) {
		return b.theName(who)
	}
	return "somebody"
}

func (b *Town) planAnswerDoor(id string, actor SpatialEntity, action ActionKind) (spatialEffect, *actionFailure) {
	who := b.atMyDoor(id)
	if who == "" {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-door-nobody", "There's nobody at the door.")
	}
	words := map[string]string{"name": b.callerName(who), "Name": capitalize(b.callerName(who))}
	kind, line, fallback := letInKind, "door-let-in", "You open the door, and {name} comes in."
	if action == ActionLeaveDoor {
		kind, line, fallback = doorLeft, "door-leave", "You keep quiet, and don't answer it."
	}
	return spatialEffect{kind: kind, message: b.fillPhrase(line, fallback, words), entityID: id, entity: actor, payload: EventPayload{Target: who}}, nil
}

// doorAnswered is whoever knocked coming in, to see the player for a while, or not.
func (b *Town) doorAnswered(event Event) {
	who := event.Payload.Target
	switch event.Kind {
	case letInKind:
		day := townDay(event.Tick)
		e := b.Entities[who]
		e.Placement, e.HiddenBehind, e.Seated = Placement{Cell: b.Home.Entry}, "", false
		e.Outing, e.OutingDay, e.VisitedDay, e.VisitUntil = seekPrefix+event.ActorID, day, day, event.Tick+b.visitLength(who, day)
		e.PausedUntil = event.Tick + b.minutes(talkPause)
		b.Entities[who], b.AtDoor = e, nil
		b.growClose(who, event.ActorID, day)
		words, why := b.cameToSeeWords(event.Scope, who, event.ActorID)
		b.note(who, CameToSee, EventPayload{Target: event.ActorID, Body: words, Verdict: why})
	case doorLeft:
		b.leavesDoor(event.Tick)
	}
}

// doorstep is somebody giving up when nobody's come (changes.go).
func (b *Town) doorstep(tick int64) {
	switch {
	case b.AtDoor == nil:
	case b.atMyDoor(b.playerID()) == "":
		b.AtDoor = nil // They've met on the step, or something's called them away.
	case tick >= b.AtDoor.Until:
		b.leavesDoor(tick)
	}
}

func (b *Town) leavesDoor(tick int64) {
	who := b.AtDoor.Who
	b.AtDoor = nil
	e := b.Entities[who]
	e.PausedUntil = min(e.PausedUntil, tick)
	minds := int64(b.numberOf(who, doorMinds))
	if b.prickly(who) {
		minds *= 2
	}
	if b.chance("door/minds/"+who, uint64(tick), 100, minds) {
		b.irritate(&e, who, 1)
	}
	b.Entities[who] = e
	b.note(who, gaveUpKnock, EventPayload{Target: b.playerID()})
}

// doorLine is what the player's told: a knock, or whoever it was going away.
func (b *Town) doorLine(viewer string, event Event) string {
	if viewer != b.playerID() {
		return ""
	}
	name := b.callerName(event.ActorID)
	words := map[string]string{"name": name, "Name": capitalize(name)}
	switch {
	case event.Kind == gaveUpKnock:
		return b.fillPhrase("door-gave-up", "{Name} gives up, and goes away.", words)
	case !b.knockedHere(event) || b.AtDoor == nil || b.AtDoor.Who != event.ActorID:
		return ""
	case name == "somebody":
		return b.phrase("door-knock-stranger", "There's a knock at the door. It's nobody you know.")
	}
	return b.fillPhrase("door-knock", "There's a knock at the door. It's {name}.", words)
}

func (b *Town) validDoor() error {
	if b.AtDoor != nil && (!b.isTownsfolk(b.AtDoor.Who) || b.AtDoor.Until <= 0) {
		return fmt.Errorf("invalid caller at the door")
	}
	return nil
}

// DoorWords reads the ways of answering the door, or not.
func DoorWords(said string) (ActionKind, bool) {
	switch strings.TrimSpace(said) {
	case "answer the door", "answer door", "open the front door", "let them in", "let someone in", "let somebody in", "let in":
		return ActionLetIn, true
	case "leave the door", "don't answer the door", "don’t answer the door", "don't answer", "ignore the door", "ignore the knock":
		return ActionLeaveDoor, true
	}
	return "", false
}
