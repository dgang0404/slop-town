// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Going to see the person they're drawn to (docs/plans/relationships.md; the
// owner, 18 December 2026). By day most people are at work when others are
// out, so two who liked each other seldom met with time for a date. Now, on
// some evenings, a townsperson free for love sets off from home to find
// someone they're drawn to, the same way as anyone seeking someone out
// (seek.go): they don't know where the person is, and may miss them.
//
// Found, asking takes nerve, a check with modifiers. Without it, or before
// they like them enough to ask, they only talk. The other person answers as
// they would to anyone (casual.go): being sought out changes nothing about
// whether they can say yes. Nobody goes after someone who lately said no, or
// who they can tell could never fancy them.
const (
	heartFrom, heartSpread = 18 * 60, 75 // Minutes: they set off from 18:00 to 19:15, when people are home from work.
	heartLeast, heartMost  = 45, 75      // Minutes they'll spend looking.
)

// heartToSee is someone this person is drawn to and means to go and see
// this evening, or "".
func (b *Town) heartToSee(id string, day int64) string {
	e := b.Entities[id]
	if !b.courtshipFree(id) || len(b.Businesses) == 0 {
		return ""
	}
	chance := b.rangeFor("heart/go/"+id, 8, 20)
	if g, ok := b.hoping(id); ok && g.ID == goalLove {
		chance = b.rangeFor("heart/hoping/"+id, 35, 60)
	}
	chance += 2*modifier(e.Outgoing) + e.Mood
	if !b.chance("heart/day/"+id, uint64(day), 100, int64(max(1, chance))) {
		return ""
	}
	var drawn []string
	weight := 0
	for _, z := range b.sortedActors() {
		r := e.Bonds[z]
		if z == id || e.DrawnTo[z] == 0 || !b.canFancy(id, z) || !b.courtshipFree(z) || b.homeOf(z) == nil || b.homeOf(z) == b.homeOf(id) ||
			r.AtOdds || r.Estranged || day <= r.RefusedUntil || b.distrusts(id, z) || b.mourns(z) != "" || b.sensesNoHope(id, z) {
			continue
		}
		if z == b.playerID() && !b.openToDate(id, z, day) {
			continue // They come to the player's door only with something to ask.
		}
		drawn = append(drawn, z)
		weight += e.DrawnTo[z] + max(0, e.Affection[z])
	}
	if weight == 0 {
		return ""
	}
	pick := int(seededSample(b.Seed, "heart/who/"+id, uint64(day)) % uint64(weight))
	for _, z := range drawn {
		if pick -= e.DrawnTo[z] + max(0, e.Affection[z]); pick < 0 {
			return z
		}
	}
	return ""
}

// heartTurn is this person's move on an evening they go to see someone
// they're drawn to, or the decision to go.
func (b *Town) heartTurn(scope Scope, id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	day, minute := townDay(tick), b.ClockMinute(tick)
	if e.HeartFor == "" {
		start := heartFrom + int64(seededSample(b.Seed, "heart/start/"+id, uint64(day))%heartSpread)
		if e.HeartDay == day || minute < start || minute >= start+outingWindow || b.homeAt(e.Placement.Cell) != b.homeOf(id) ||
			b.grieving(id) || !b.freeForTrip(id) || e.TripKind != "" || e.StrollUntil > tick {
			return spatialEffect{}, false
		}
		if m := b.Mystery; m != nil && !m.Done && (m.Victim == id || m.Culprit == id) {
			return spatialEffect{}, false // The night of the crime goes as planned (crime.go).
		}
		e.HeartDay = day
		if e.HeartFor = b.heartToSee(id, day); e.HeartFor != "" {
			e.HeartUntil = tick + int64(b.rangeFor("heart/look/"+id, heartLeast, heartMost))
		}
		b.Entities[id] = e
		if e.HeartFor == "" {
			return spatialEffect{}, false
		}
	}
	target := e.HeartFor
	if tick >= e.HeartUntil || !b.freeForTrip(id) || !b.courtshipFree(id) || !b.courtshipFree(target) {
		b.heartDone(id)
		return spatialEffect{}, false
	}
	effect, state := b.seekStep(scope, id, target, tick, act)
	switch state {
	case seekGoing:
		return effect, true
	case seekMissed:
		b.heartDone(id)
		if effect.entityID == id {
			effect.entity.HeartFor, effect.entity.HeartUntil = "", 0
		}
		return effect, effect.kind != ""
	}
	if !b.Entities[target].aware() || b.residentBusy(target, tick) {
		return spatialEffect{}, true // Waiting for a moment with them.
	}
	b.heartDone(id)
	b.growClose(id, target, day) // courtship.go
	if b.canInviteOnDate(id, target) && b.findsNerve(id, target, day) {
		if r := b.Entities[target].Bonds[id]; target != b.playerID() || r.Offer == "" || townDay(r.OfferTick) != day {
			return b.personalExchange(id, target, b.invitation(id, target, "casual")), true
		}
	}
	if target == b.playerID() {
		words, why := b.cameToSeeWords(scope, id, target)
		return spatialEffect{kind: CameToSee, payload: EventPayload{Target: target, Body: words, Verdict: why}, entityID: id, entity: b.Entities[id], message: words}, true
	}
	talk := b.pairConversation(Event{Scope: scope, Tick: tick}, id, target)
	if talk.entityID != id || talk.payload.Target != target {
		return spatialEffect{}, true // Nothing comes to them to say.
	}
	return talk, true
}

// findsNerve is the check it takes to ask someone out, face to face.
func (b *Town) findsNerve(id, other string, day int64) bool {
	e := b.Entities[id]
	hoping := 0
	if g, ok := b.hoping(id); ok && g.ID == goalLove {
		hoping = b.rangeFor("hope/nerve/"+id, 1, 3)
	}
	return b.check("heart/nerve/"+id+"/"+other, uint64(day), b.rangeFor("heart/target/"+id, 8, 12)+modifier(e.Careful),
		min(e.DrawnTo[other], 5)/2, modifier(e.Outgoing), modifier(b.charmNow(e)), e.Mood, hoping)
}

func (b *Town) heartDone(id string) {
	e := b.Entities[id]
	e.HeartFor, e.HeartUntil = "", 0
	b.Entities[id] = e
}

// validHeartCall checks the evening's mark: townsfolk only, and whole.
func (b *Town) validHeartCall(id string, e SpatialEntity) error {
	if e.HeartDay == 0 && e.HeartFor == "" && e.HeartUntil == 0 {
		return nil
	}
	if e.Kind != Actor || id == b.playerID() || e.HeartDay < 1 || (e.HeartFor == "") != (e.HeartUntil == 0) || e.HeartUntil < 0 ||
		e.HeartFor != "" && (e.HeartFor == id || b.Entities[e.HeartFor].Kind != Actor) {
		return fmt.Errorf("invalid evening call for %q", id)
	}
	return nil
}
