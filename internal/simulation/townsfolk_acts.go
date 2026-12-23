// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strconv"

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
// Each is a seeded chance a day per pair, so nothing comes on a timer.

const townsfolkActOutOf = 48 // A day's chance of a townsperson's act is their own measure in this many.

// townsfolkCanAct is a townsperson free to start an act this minute.
func (b *Town) townsfolkCanAct(id string, tick int64, planned spatialEffect) bool {
	if planned.kind != "" || !b.isTownsfolk(id) {
		return false
	}
	e := b.Entities[id]
	return e.aware() && e.HeldUntil == 0 && e.PausedUntil <= tick && !b.residentBusy(id, tick) && !b.onShift(id)
}

// besideFor are the people beside someone, free to be talked to.
func (b *Town) besideFor(id string) []string {
	e := b.Entities[id]
	var out []string
	for _, other := range b.sortedActors() {
		o := b.Entities[other]
		if other != id && o.aware() && o.HeldUntil == 0 && inReach(e.Placement.Cell, o.Placement.Cell) {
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
	for _, other := range b.besideFor(id) {
		if e.Affection[other] < fondLevel || !b.knowsForTalk(id, other) {
			continue
		}
		about := b.warnable(id, other)
		if len(about) == 0 || !b.chance("warn/turn/"+id+"/"+other, day, townsfolkActOutOf, int64(e.Affection[other])) {
			continue
		}
		who := about[seededSample(b.Seed, "warn/who/"+id+"/"+other, day)%uint64(len(about))]
		taken := b.takesWarning(other, id)
		x := Exchange{Statement: SpeechLine{Intent: WarnIntent, Topic: who, Tone: "low"}, Delivery: "shrugged",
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
	for _, other := range b.besideFor(id) {
		if !b.knowsForTalk(id, other) || !b.ShadowAt(id, other)[denial].Shows ||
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
	for _, other := range b.besideFor(id) {
		i := b.owed(other, id)
		if i < 0 || b.Debts[i].Promised || b.Debts[i].Due < townDay(tick) ||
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
