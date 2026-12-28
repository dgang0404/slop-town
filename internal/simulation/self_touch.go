// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// Touching oneself belongs to the grown-up pack. There are several ways:
// by hand, with fingers, against a thigh, and with a toy when they have one.
// Alone, it is done at home or in a room taken for the night, with nobody
// else on the floor. With someone, it is part of a private evening, and only
// while the two are alone. It is not done in public, even where a pack lets
// an evening go on with other grown-ups nearby. A child near stops it, and
// nothing of it is shown. A no or a stop still ends the evening. The same
// for the player and the townsfolk. Someone too far gone to choose is left
// out.

const selfTouchVersion = 284

var touchWays = []string{"hand", "fingers", "thigh", "toy"}

const (
	touchSelf  = "touch-self"
	touchWatch = "touch-watch"
	touchBoth  = "touch-both"
	touchHelp  = "touch-help"
)

func touchTopic(topic string) bool {
	return slices.Contains([]string{touchSelf, touchWatch, touchBoth, touchHelp}, topic)
}

func (b *Town) selfTouch() bool {
	return b.closeCompany() && b.ContentVersion >= selfTouchVersion
}

func (b *Town) touchWay(action ActionKind) string {
	key, ok := strings.CutPrefix(string(action), "activity-")
	if !ok || !slices.Contains(touchWays, key) {
		return ""
	}
	return key
}

func (b *Town) touchActivity(way string) ActionKind {
	return ActionKind("activity-" + way)
}

// touchAlone is a grown-up who may touch themselves now: at home or in a
// room, alone on the floor, no child near, able to choose.
func (b *Town) touchAlone(id string) bool {
	if !b.selfTouch() || !b.drinkGrown(id) || !b.canChoose(id) || b.inAnyClose(id) {
		return false
	}
	if !b.touchPlace(id) || !b.aloneOnFloor(id) || b.touchChildNear(id) {
		return false
	}
	return true
}

func (b *Town) touchPlace(id string) bool {
	if b.atHome(b.Entities[id].Placement.Cell) {
		return true
	}
	at := b.Entities[id].Placement.Cell
	for i := range b.Businesses {
		if at.FloorID == roomsFloor(&b.Businesses[i]) {
			return true
		}
	}
	return false
}

func (b *Town) aloneOnFloor(id string) bool {
	floor := b.Entities[id].Placement.Cell.FloorID
	for other, e := range b.Entities {
		if other == id || e.Kind != Actor || e.Dead || e.Gone {
			continue
		}
		if e.Placement.HolderID == "" && e.Placement.Cell.FloorID == floor {
			return false
		}
	}
	return true
}

func (b *Town) touchChildNear(id string) bool {
	here := b.Entities[id].Placement.Cell
	for other, e := range b.Entities {
		if other == id || e.Kind != Actor || e.Dead || !e.aware() || !b.isChild(other) {
			continue
		}
		if b.withinEarshot(other, here, childFar) {
			return true
		}
	}
	return false
}

func (b *Town) planTouch(id string, e SpatialEntity, way string) (spatialEffect, *actionFailure) {
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine(line, fallback)}
	}
	switch {
	case !b.selfTouch() || !b.drinkGrown(id):
		return no("touch-no", "Not here.")
	case !b.canChoose(id):
		return no("touch-gone", "You're in no state to choose that.")
	case !b.touchPlace(id) || !b.aloneOnFloor(id) || b.touchChildNear(id):
		return no("touch-public", "Not here. Somewhere private, and alone.")
	case way == "toy" && !b.hasToy(id):
		return no("touch-no-toy", "You haven't a toy for that.")
	case e.BusyWith == b.touchActivity(way) && e.BusyUntil >= b.now:
		return spatialEffect{kind: "actor_waited", activity: b.touchActivity(way), entityID: id, entity: e, message: b.touchCarry(id, way)}, nil
	}
	return spatialEffect{kind: "actor_waited", activity: b.touchActivity(way), entityID: id, entity: e, message: b.touchStart(id, way)}, nil
}

func (b *Town) touchStart(id, way string) string {
	if id != b.playerID() {
		return ""
	}
	if b.ScenesFull {
		if line := b.packLine("touch-start-"+way, ""); line != "" {
			return line
		}
	}
	return b.packLine("touch-start", "You take a while to yourself.")
}

func (b *Town) touchCarry(id, way string) string {
	if id != b.playerID() {
		return ""
	}
	return b.packLine("touch-carry", "You keep on.")
}

func (b *Town) touchFinish(id, way string) string {
	if id != b.playerID() {
		return ""
	}
	if b.ScenesFull {
		if line := b.packLine("touch-finish-"+way, ""); line != "" {
			return line
		}
	}
	return b.packLine("touch-finish", "That's done. You settle.")
}

func (b *Town) touchFinishMessage(id string, action ActionKind) string {
	way := b.touchWay(action)
	if way == "" {
		return ""
	}
	return b.touchFinish(id, way)
}

// touchTogetherReady is two in a private evening, alone, with no child near.
// Other grown-ups nearby are enough to keep this out, even with open company.
func (b *Town) touchTogetherReady(a, z string) bool {
	return b.selfTouch() && b.closeOf(a, z) != nil && b.closePrivate(a, z) && b.canChoose(a) && b.canChoose(z) && b.touchPlace(a) && b.touchPlace(z)
}

func (b *Town) touchLines(speaker, listener string) []DialogueChoice {
	s := b.closeOf(speaker, listener)
	if s == nil || !b.touchTogetherReady(speaker, listener) {
		return nil
	}
	var out []DialogueChoice
	add := func(topic, fallback string) {
		if s.closeSaid(speaker, topic) {
			return
		}
		words := b.closeLine(topic, fallback)
		if words == "" {
			return
		}
		out = append(out, DialogueChoice{Line: SpeechLine{Topic: topic, Intent: closeIntent, Tone: "plain"}, Words: words})
	}
	add(touchSelf, "I'm going to touch myself.")
	add(touchWatch, "Touch yourself. I want to watch.")
	add(touchBoth, "Let's both.")
	add(touchHelp, "Hands on each other, like that.")
	return out
}

func (b *Town) touchReply(listener, speaker, topic string) string {
	switch topic {
	case touchSelf:
		return b.closeLine("touch-self-back", "Yes. Let me see.")
	case touchWatch:
		return b.closeLine("touch-watch-back", "All right. Watch.")
	case touchBoth:
		return b.closeLine("touch-both-back", "Yes. Together.")
	case touchHelp:
		return b.closeLine("touch-help-back", "Yes. Like that.")
	}
	return b.closeLine("close-stay-back", "Yes. Stay.")
}

func (b *Town) touchTold(speaker, listener, topic string) string {
	if !b.ScenesFull || b.closeChildNear(speaker, listener) {
		return ""
	}
	return b.closeWords(speaker, listener, b.closeLine(topic+"-told", ""))
}

// touchRounds lets a grown-up touch themselves alone at home of an evening,
// once a day, off screen. It also stops anyone whose privacy has gone.
func (b *Town) touchRounds(tick int64) {
	if !b.selfTouch() {
		return
	}
	saved := b.now
	b.now = tick
	defer func() { b.now = saved }()
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if way := b.touchWay(e.BusyWith); way != "" && e.BusyUntil >= tick {
			if !b.touchAlone(id) && !b.inAnyClose(id) {
				e.BusyWith, e.BusyUntil = "", 0
				b.Entities[id] = e
			}
		}
	}
	minute := b.ClockMinute(tick)
	if minute < 20*60 || minute >= 23*60 {
		return
	}
	day := townDay(tick)
	for _, id := range b.sortedActors() {
		if id == b.playerID() || !b.touchAlone(id) || b.residentBusy(id, tick) {
			continue
		}
		if b.SelfUsedDay[id] == day+1 {
			continue
		}
		if !b.wantsTouch(id) {
			continue
		}
		if seededSample(b.Seed, "touch/alone/"+id, uint64(day))%uint64(b.rangeFor("touch/alone-in/"+id, 2, 5)) != 0 {
			continue
		}
		if minute < 20*60+int64(seededSample(b.Seed, "touch/when/"+id, uint64(day))%150) {
			continue
		}
		way := b.touchPick(id)
		if way == "" {
			continue
		}
		if b.SelfUsedDay == nil {
			b.SelfUsedDay = map[string]int64{}
		}
		b.SelfUsedDay[id] = day + 1
		e := b.Entities[id]
		e.BusyWith, e.BusyUntil = b.touchActivity(way), tick+int64(b.Rules.Activities[way].Minutes)-1
		b.Entities[id] = e
		b.note(id, "self_touched", EventPayload{Body: way})
	}
}

func (b *Town) wantsTouch(id string) bool {
	e := b.Entities[id]
	n := b.rangeFor("touch/want/"+id, 0, 10)
	if e.Curious >= 7 {
		n++
	}
	if e.Outgoing >= 7 {
		n++
	}
	if e.Careful >= 8 {
		n--
	}
	return n >= 6
}

func (b *Town) touchPick(id string) string {
	ways := []string{"hand", "fingers", "thigh"}
	if b.hasToy(id) {
		ways = append(ways, "toy")
	}
	var ok []string
	for _, way := range ways {
		if b.Rules.Activities != nil && b.Rules.Activities[way].Minutes > 0 {
			ok = append(ok, way)
		}
	}
	if len(ok) == 0 {
		return ""
	}
	return ok[seededSample(b.Seed, "touch/way/"+id, uint64(townDay(b.now)))%uint64(len(ok))]
}
