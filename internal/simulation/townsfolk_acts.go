// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"strconv"
	"strings"
)

// Townsfolk choosing acts (docs/plans/rich-talk.md, step 7): the acts built
// for the player, taken by the townsfolk by the same rules, so their talk
// among themselves makes the same notes, follow-ups and lies. Telling, asking,
// confiding, telling on, passing on, coming back, joking and teasing were
// theirs already; these add the rest:
//   - Warning. Beside someone they're fond of, a townsperson may warn them
//     about a person they themselves distrust, have fallen out with, or can't
//     warm to (warnings.go), the fonder the likelier.
//   - Lying. One whose shadow side leans to denying things, and shows with
//     this listener, may make up a sighting of someone (lies_told.go), the more
//     outgoing the likelier. Never the prickly.
//   - Promising to pay back. Owing someone and beside them, a townsperson who
//     can't pay yet may promise to by the day it's due (promises.go); the
//     careful are the likelier.
// Each is a seeded chance a day per pair, so nothing comes on a timer, and
// taken at most once a day per pair (ActedOn), so a chance that comes up
// isn't taken again each minute they're together.

const townsfolkActOutOf = 48 // A day's chance of a townsperson's act is their own measure in this many.

// townsfolkCanAct is a townsperson free to start an act this minute.
func (b *Town) townsfolkCanAct(id string, tick int64, planned spatialEffect) bool {
	if planned.kind != "" || !b.isTownsfolk(id) {
		return false
	}
	return b.smallTalkFree(id, tick) && !b.onShift(id) && b.Entities[id].VisitUntil <= tick // Not seeking or visiting (seek.go).
}

// besideFor are the people beside someone, free to be talked to, and not
// chatted with too lately: an act is a chat, paced as small talk is (small_talk.go).
func (b *Town) besideFor(id string, tick int64) []string {
	e := b.Entities[id]
	var out []string
	for _, other := range b.sortedActors() {
		o := b.Entities[other]
		if last, ok := e.SmallTalked[other]; ok && tick-last < b.smallTalkGap(id, other, tick) || e.SmallTalkWith != "" || o.SmallTalkWith != "" {
			continue // Chatted too lately, or one is already on their way to a chat (small_talk.go).
		}
		if other != id && o.aware() && o.HeldUntil == 0 && inReach(e.Placement.Cell, o.Placement.Cell) && !b.talkedLately(id, other, tick) &&
			!b.onShift(other) && o.VisitUntil <= tick && (other == b.playerID() || b.smallTalkFree(other, tick)) { // Not someone at work, busy, seeking or visiting.
			out = append(out, other)
		}
	}
	return out
}

// warnTurn is a townsperson warning someone they're fond of.
func (b *Town) warnTurn(id string, tick int64, planned spatialEffect) spatialEffect {
	if !b.townsfolkCanAct(id, tick, planned) {
		return planned
	}
	e := b.Entities[id]
	day := uint64(townDay(tick))
	for _, other := range b.besideFor(id, tick) {
		if b.actedToday(id, "warn", other, tick) || e.Affection[other] < fondLevel || !b.knowsForTalk(id, other) {
			continue
		}
		about := b.warnable(id, other)
		if len(about) == 0 || !b.chance("warn/turn/"+id+"/"+other, day, townsfolkActOutOf, int64(e.Affection[other])) {
			continue
		}
		who := about[seededSample(b.Seed, "warn/who/"+id+"/"+other, day)%uint64(len(about))]
		taken := b.takesWarning(other, id)
		x := Exchange{Statement: SpeechLine{Intent: WarnIntent, Topic: who, Tone: "plain"}, Delivery: "shrugged",
			Words: b.warnWords("warn_about", "warn/words/"+id+"/"+who+"/"+strconv.FormatUint(day, 10), "Watch yourself around {name}.", b.Entities[who].Name)}
		if taken {
			x.Delivery = "taken"
		}
		if other != b.playerID() {
			x.Reply = b.warnReply(other, taken)
		}
		return b.socialEffect(id, other, x)
	}
	return planned
}

// lieTurn is a townsperson who leans to denying things making up a sighting.
func (b *Town) lieTurn(id string, tick int64, planned spatialEffect) spatialEffect {
	if !b.townsfolkCanAct(id, tick, planned) {
		return planned
	}
	e := b.Entities[id]
	day := uint64(townDay(tick))
	for _, other := range b.besideFor(id, tick) {
		if b.actedToday(id, "lie", other, tick) || !b.knowsForTalk(id, other) || !b.ShadowAt(id, other)[denial].Shows ||
			!b.chance("lie/turn/"+id+"/"+other, day, townsfolkActOutOf, int64(max(e.Outgoing, 1))) {
			continue
		}
		lines := b.lieLines(b.Notebooks[id], id, other)
		if len(lines) == 0 {
			continue
		}
		c := lines[seededSample(b.Seed, "lie/pick/"+id+"/"+other, day)%uint64(len(lines))]
		caught := b.seesThrough(other, id, c.Line.Topic)
		x := Exchange{Statement: c.Line, Words: c.Words, Delivery: "believed"}
		if caught {
			x.Delivery = "caught"
		}
		if other != b.playerID() {
			x.Reply = b.lieReply(other, caught)
		}
		return b.socialEffect(id, other, x)
	}
	return planned
}

// repayPromiseTurn is a townsperson who owes, and can't pay yet, promising to.
func (b *Town) repayPromiseTurn(id string, tick int64, planned spatialEffect) spatialEffect {
	if !b.townsfolkCanAct(id, tick, planned) || len(b.Debts) == 0 {
		return planned
	}
	e := b.Entities[id]
	day := uint64(townDay(tick))
	for _, other := range b.besideFor(id, tick) {
		i := b.owed(other, id)
		if i < 0 || b.actedToday(id, "repay", other, tick) || b.Debts[i].Promised || b.Debts[i].Due < townDay(tick) ||
			!b.chance("repay/turn/"+id+"/"+other, day, townsfolkActOutOf, int64(max(e.Careful, 1))) {
			continue
		}
		x := Exchange{Statement: SpeechLine{Intent: PromiseIntent, Topic: promiseRepay, Tone: "plain"}, Words: b.repayWords(id, b.Debts[i].Due)}
		if other != b.playerID() {
			x.Reply = b.bringReply(other)
		}
		return b.socialEffect(id, other, x)
	}
	return planned
}

// actedToday reports whether a townsperson has already taken this act with
// this person today.
func (b *Town) actedToday(id, act, other string, tick int64) bool {
	day, ok := b.Entities[id].ActedOn[act+"/"+other]
	return ok && day == townDay(tick)
}

// noteTownsfolkAct marks a townsperson's act as taken today, letting earlier days go.
func (b *Town) noteTownsfolkAct(event Event) {
	if event.Kind != "actors_conversed" || !b.isTownsfolk(event.ActorID) {
		return
	}
	act := ""
	switch st := event.Payload.Dialogue.Statement; {
	case st.Intent == WarnIntent:
		act = "warn"
	case st.Intent == LieIntent:
		act = "lie"
	case st.Intent == PromiseIntent && st.Topic == promiseRepay:
		act = "repay"
	default:
		return
	}
	e := b.Entities[event.ActorID]
	e.ActedOn = withActToday(e.ActedOn, act+"/"+event.Payload.Target, townDay(event.Tick))
	other := event.Payload.Target
	if other != b.playerID() && !b.isTownsfolk(other) {
		b.Entities[event.ActorID] = e
		return
	}
	e.SmallTalked = setDay(e.SmallTalked, other, max(event.Tick, 1)) // A chat, for pacing the next.
	b.Entities[event.ActorID] = e
	o := b.Entities[other]
	o.SmallTalked = setDay(o.SmallTalked, event.ActorID, max(event.Tick, 1))
	b.Entities[other] = o
}

// withActToday is the acts taken today with this one added, letting earlier days go.
func withActToday(acted map[string]int64, key string, today int64) map[string]int64 {
	acted = maps.Clone(acted)
	maps.DeleteFunc(acted, func(_ string, day int64) bool { return day != today })
	if acted == nil {
		acted = map[string]int64{}
	}
	acted[key] = today
	return acted
}

func validActedOn(b *Town, id string, e SpatialEntity) error {
	for key, day := range e.ActedOn {
		act, other, ok := strings.Cut(key, "/")
		if !ok || act != "warn" && act != "lie" && act != "repay" && act != "wrong" || b.Entities[other].Kind != Actor || day < 0 || e.Kind != Actor {
			return fmt.Errorf("invalid act taken by %q", id)
		}
	}
	return nil
}
