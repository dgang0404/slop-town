// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// A big decision (docs/plans/hidden-purposes.md, step 4). Someone who keeps a
// shop on their own is making up their mind about it: whether to close it for
// good, or whether to hand it on to the other person.
//   - They decide on a seeded day, after hours, whether or not anyone knows.
//   - Anyone who knows something about it can tell them what they think, and
//     can think again. It weighs with them as far as they like and trust
//     whoever says it. Townsfolk have their say as the player does.
//   - What they decide happens: the shop closes, changes hands or stays as
//     it was, and they'll talk about it afterwards.
//   - Only a shop that sells nothing to eat is closed, so nobody goes hungry.
const (
	swayIntent = "sway"
	swayKeep   = "keep"   // Leave things as they are.
	swayChange = "change" // Close it, or hand it on.

	endedKept    = "kept"
	endedChanged = "changed"

	decisionLeast, decisionMost = 8, 21 // Days into the story.
)

// Seeded: each draws its own (seeded_number.go).
var (
	decisionMinute = seededNumber{"decision minute", 19 * 60, 21*60 + 30} // The evening they make up their mind.
)

func (b *Town) handsOn(p Purpose) bool { return p.Story == "handon" }

// decidable reports whether this shop's keeper could decide this about it.
func (b *Town) decidable(p Purpose) bool {
	bz := b.workplaceOf(p.Keeper)
	if bz == nil || bz.Worker != p.Keeper || len(bz.Helpers) > 0 || b.notShop(bz) || b.Entities[p.Keeper].Dead || b.Entities[p.Keeper].HeldUntil != 0 {
		return false
	}
	if b.handsOn(p) {
		other := b.Entities[p.Other]
		return !b.worksShifts(p.Other) && !other.Dead && other.HeldUntil == 0
	}
	return !slices.ContainsFunc(b.waresOf(bz), func(w catalog.Ware) bool { return w.Food })
}

// swayLines are what someone who knows of it can say to the one deciding.
func (b *Town) swayLines(i int, speaker, listener string) []DialogueChoice {
	p := b.Purposes[i]
	if p.Kind != purposeDecision || p.Ended != "" || listener != p.Keeper || len(p.Known[speaker]) == 0 {
		return nil
	}
	var choices []DialogueChoice
	for _, side := range []string{swayKeep, swayChange} {
		if p.Sway[speaker] == swayOf(side) {
			continue // They've said so.
		}
		choices = append(choices, DialogueChoice{Line: SpeechLine{Topic: purposeTopic(i, side), Intent: swayIntent, Tone: "plain"},
			Words: b.purposeWords(p, side, speaker)})
	}
	return choices
}

func swayOf(side string) int {
	if side == swayChange {
		return 1
	}
	return -1
}

// answerSway is how the one deciding takes it.
func (b *Town) answerSway(listener, speaker string) string {
	if b.distrusts(listener, speaker) {
		return b.oldDaysWords("decision-shrug", listener, speaker, nil)
	}
	return b.oldDaysWords("decision-listen", listener, speaker, nil)
}

// residentSway is a townsperson saying what they think.
func (b *Town) residentSway(i int, id, other string) (spatialEffect, bool) {
	p := b.Purposes[i]
	key := fmt.Sprint("purpose/", i, "/sway/", id)
	if p.Sway[id] != 0 || !b.chance(key, uint64(townDay(b.now)), 100, int64(b.rangeFor(key+"/odds", 10, 35)+b.Entities[id].Outgoing)) {
		return spatialEffect{}, false
	}
	side := []string{swayKeep, swayChange}[seededSample(b.Seed, key+"/side", 0)%2]
	if id == p.Other { // The one it touches most.
		side = swayKeep
		if b.handsOn(p) {
			side = swayChange
		}
	}
	for _, c := range b.swayLines(i, id, other) {
		if c.Line.Topic == purposeTopic(i, side) {
			return b.socialEffect(id, other, Exchange{Words: c.Words, Reply: b.answerSway(other, id), Statement: c.Line}), true
		}
	}
	return spatialEffect{}, false
}

// noteSway keeps what someone told the one deciding.
func (b *Town) noteSway(i int, id, side string) {
	b.changePurpose(i, func(p *Purpose) {
		p.Sway = maps.Clone(p.Sway)
		if p.Sway == nil {
			p.Sway = map[string]int{}
		}
		p.Sway[id] = swayOf(side)
	})
}

// leaning is which way they lean now: above zero, toward the change.
func (b *Town) leaning(i int) int {
	p := b.Purposes[i]
	n := 2*b.rangeFor(fmt.Sprint("purpose/", i, "/lean"), -3, 2) + 1 // Never even.
	for id, side := range p.Sway {
		weight := 2
		switch {
		case b.distrusts(p.Keeper, id):
			weight = 0
		case b.likes(p.Keeper, id) && b.trusts(p.Keeper, id):
			weight = 6
		case b.likes(p.Keeper, id) || b.trusts(p.Keeper, id):
			weight = 4
		}
		n += side * weight
	}
	return n
}

// decide is the evening they make up their mind.
func (b *Town) decide(i int, tick int64) {
	p := b.Purposes[i]
	how := endedKept
	if b.leaning(i) > 0 && b.decidable(p) {
		how = endedChanged
		j := slices.IndexFunc(b.Businesses, func(bz Business) bool { return bz.FloorID == b.workplaceOf(p.Keeper).FloorID })
		b.Businesses = slices.Clone(b.Businesses)
		if b.handsOn(p) {
			b.Businesses[j].Worker = p.Other
			b.warmTo(p.Other, p.Keeper)
		} else {
			b.Businesses[j].Shut = true
			b.changePurpose(i, func(p *Purpose) {
				p.Reopens = b.reopenTick(fmt.Sprint("purpose/", i, "/reopens"), tick, reopenLeast, reopenMost)
			})
		}
	}
	b.changePurpose(i, func(p *Purpose) { p.Ended, p.EndTick = how, tick })
	door := b.Entities[p.Trace]
	door.CloseDetail = b.purposeWords(p, "sign-"+how, "")
	b.Entities[p.Trace] = door
}

func (b *Town) validDecision(p Purpose) error {
	decision := p.Kind == purposeDecision
	settled := p.Ended == endedKept || p.Ended == endedChanged
	if decision != (p.Decides != 0) || !decision && (settled || len(p.Sway) > 0) || decision && p.Ended != "" && !settled {
		return fmt.Errorf("invalid decision in %q", p.Story)
	}
	for id, side := range p.Sway {
		if b.Entities[id].Kind != Actor || side != 1 && side != -1 {
			return fmt.Errorf("invalid say in %q for %q", p.Story, id)
		}
	}
	return b.validReopening(p) // shop_reopen.go
}
