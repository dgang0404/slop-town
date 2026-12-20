// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "maps"
import "slices"

// BreakUntil is exclusive. A paused task keeps its remaining minutes and
// its original effect. Declining a break silences that need for this task.
type Pause struct {
	Until   int64
	For     ActionKind
	Offered ActionKind
}

func (e SpatialEntity) away(tick int64) bool { return e.Pause.Until > tick }
func (b *Town) breakLength(id string, forWhat ActionKind) int64 {
	switch forWhat {
	case ActionToilet:
		return b.minutesOf(id, toiletTakes)
	case ActionRest:
		return b.longMinutes(ActionRest)
	case ActionWash:
		return 1
	case ActionBathe:
		return b.minutesOf(id, batheTakes)
	default:
		return int64(b.rangeFor("meal/duration/"+id, 9, 24))
	}
}
func (b *Town) pause(id string, e *SpatialEntity, reason ActionKind, tick int64) {
	span := b.breakLength(id, reason)
	e.Pause = Pause{Until: tick + span, For: reason}
	if e.BusyWith != "" && e.BusyUntil >= tick {
		e.BusyUntil += span
		if e.ReadingFrom != 0 {
			e.ReadingFrom += span
		}
	}
}
func (b *Town) breakNeed(id string, e SpatialEntity, tick int64, action ActionKind, between bool) ActionKind {
	a := b.activity(action)
	if e.away(tick) || e.Asleep || e.Dead || a.Leave == "turn" && !between {
		return ""
	}
	switch {
	case a.FarToilet && e.ToiletBy > 0 && e.ToiletBy <= e.BusyUntil:
		return ActionToilet
	case e.needsToilet(tick):
		return ActionToilet
	case e.Hungry || b.peckish(id, tick):
		return ActionEat
	case e.Fatigue >= fatigueLimit || b.exhausted(e):
		return ActionRest
	}
	for _, k := range slices.Sorted(maps.Keys(b.Rules.Needs)) {
		if b.needStage(e, k, tick).After != 0 {
			return b.Rules.Needs[k].Relief
		}
	}
	return ""
}
func (b *Town) exert(e *SpatialEntity, action ActionKind) {
	if n := b.activity(action).Exertion; n > 0 && !e.Seated && e.Fatigue < fatigueLimit {
		e.ActiveMinutes++
		if e.ActiveMinutes >= n {
			e.ActiveMinutes = 0
			e.Fatigue++
			if e.Fatigue == fatigueLimit {
				e.Strides = 0
			}
		}
	}
}
func (b *Town) breakPrompt(id string, e *SpatialEntity, action ActionKind, tick int64) string {
	if action == ActionRest || action == ActionSleep || action == ActionNap || action == ActionWait || action == ActionBathe {
		return ""
	}
	need := b.breakNeed(id, *e, tick, action, b.tableTurn(action) || b.betweenTurns(*e, action, tick))
	if need == "" || need == e.Pause.Offered {
		return ""
	}
	e.Pause.Offered = need
	key := "pause-rest"
	if need == ActionEat {
		key = "pause-eat"
	} else if need == ActionToilet {
		key = "pause-go"
	}
	return "\n" + b.jobLine(id, key, map[string]string{"toilet": b.toiletWord()})
}

// A submitted action during a break spends a minute. Repeating the original
// command after that resumes the task through busyMinute.
func (b *Town) breakMinute(id string, e SpatialEntity) spatialEffect {
	key := "away"
	if e.Pause.Until == b.now+1 {
		key = "back"
	}
	return spatialEffect{kind: "actor_waited", entityID: id, entity: e, message: b.jobLine(id, key, nil)}
}
func (b *Town) wantsBreak(id string, e SpatialEntity, tick int64) bool {
	delay := max(0, b.rangeFor("delay/"+id, 0, 2*traitMiddle)-e.Careful)
	return tick >= e.ToiletBy+int64(delay) || e.holdingOn(tick)
}
