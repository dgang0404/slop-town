// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
)

// Needing the toilet (docs/plans/food-and-sleep.md; the owner, 14 December
// 2026). Everyone needs to go, the player and the townsfolk by the same
// rules, and it's kept gentle: only that someone needs to go, and goes.
//   - When. On waking, a while after a meal, and sooner after a drink, each
//     by a seeded range.
//   - Where. At home, or in a home you're a guest in; at work; as a customer
//     where you can sit down to eat or drink; and at a big town's public
//     conveniences. One person at a time: someone else may be in there.
//   - Putting it off. After a while of it, someone is a point less charming
//     and a point less strong until they go, which puts it right at once. It
//     never goes further than discomfort.
//   - Who can tell. The player feels their own need. Nobody sees another's,
//     though a friend looking closely may notice someone fidgeting.
//
// Townsfolk go as their day takes them past one, and head for the public
// conveniences when they're caught out on the main street.

// ActionToilet goes to the toilet, where there is one to use.
const ActionToilet ActionKind = "toilet"

var toiletTakes = seededNumber{"toilet takes", 2, 4} // Minutes someone is in there.

// customerToiletKinds are the places with one for their customers: wherever
// they can sit down.
var customerToiletKinds = tableKinds

var toiletPhraseIDs = []string{"toilet-word", "toilet-need", "toilet-need-badly", "toilet-go", "toilet-fidget", "conveniences-name",
	"conveniences-detail", "fail-toilet-none", "fail-toilet-none-public", "fail-toilet-not-needed", "fail-toilet-taken", "fail-toilet-args"}

// toiletWord is what this town calls it: one pick for the town, fitting its era.
func (b *Town) toiletWord() string { return b.lineAt("toilet-word", "toilet", nil, wordMoment{}) }

func (b *Town) toiletLine(id, fallback string) string {
	word := b.toiletWord()
	return b.fillPhrase(id, fillVars(fallback, map[string]string{"toilet": word}), map[string]string{"toilet": word})
}

// needsToilet and holdingOn are how someone stands at this minute.
func (e SpatialEntity) needsToilet(tick int64) bool {
	return e.ToiletBy > 0 && tick >= e.ToiletBy && !e.Dead && !e.Asleep
}
func (e SpatialEntity) holdingOn(tick int64) bool {
	return e.needsToilet(tick) && tick >= e.ToiletWorse
}

// toiletSoon has someone needing to go so many minutes from now, by a seeded
// range, unless they will sooner already.
func (b *Town) toiletSoon(id string, e *SpatialEntity, why string, tick int64, least, most uint64) {
	by := tick + int64(least+seededSample(b.Seed, "toilet/"+why+"/"+id, uint64(tick))%(most-least+1))
	if e.ToiletBy > 0 && e.ToiletBy <= by {
		return
	}
	e.ToiletBy, e.ToiletWorse = by, by+int64(b.rangeFor("toilet/holds/"+id, 40, 90))
}

// The three things that bring it on.
func (b *Town) toiletAfterWaking(id string, e *SpatialEntity, tick int64) {
	e.ToiletBy = 0 // The morning's, whatever the night left.
	b.toiletSoon(id, e, "waking", tick, 1, 30)
}
func (b *Town) toiletAfterMeal(id string, e *SpatialEntity, drink bool, tick int64) {
	if drink {
		b.toiletSoon(id, e, "drink", tick, 30, 90)
		return
	}
	b.toiletSoon(id, e, "meal", tick, 120, 300)
}

// charmNow is how charming someone can be at this minute: a point less while
// they're putting it off. What they can lift goes the same way (hunger.go).
func (b *Town) charmNow(e SpatialEntity) int {
	charm := e.Charm
	if charm > 0 {
		charm = min(charm+b.glow(e), maxCharm)                 // presents.go
		charm = max(1, min(charm+b.clothesCharm(e), maxCharm)) // laundry.go
	}
	if e.holdingOn(b.now) && charm > 1 {
		return charm - 1
	}
	return charm
}

// fitStrength is strengthNow for a lasting judgement, such as whether someone
// is fit for the law: needing the toilet at that minute doesn't count.
func (b *Town) fitStrength(e SpatialEntity) int {
	e.ToiletBy = 0
	return b.strengthNow(e)
}

func (b *Town) conveniencesID() string { return url.PathEscape(b.WorldID) + "/conveniences" }

// addConveniences gives a big town its public conveniences, on the main
// street once everything else there has its square.
func (b *Town) addConveniences() {
	free := b.freeStreetSquares()
	if !b.bigTown() || len(free) == 0 {
		return
	}
	b.Entities[b.conveniencesID()] = SpatialEntity{Name: b.phrase("conveniences-name", "public conveniences"), Kind: Bench,
		CloseDetail: b.phrase("conveniences-detail", "two green doors and a brass slot for a penny nobody asks for"),
		Placement:   Placement{Cell: free[seededSample(b.Seed, "street/conveniences", 0)%uint64(len(free))]}}
}

// toiletHere reports whether there is one this person may use where they are.
func (b *Town) toiletHere(id string) bool {
	e := b.Entities[id]
	at := e.Placement.Cell
	if b.activity(e.BusyWith).FarToilet && e.BusyUntil >= b.now {
		return true
	}
	if e.HeldUntil > 0 {
		return true // Every cell has one.
	}
	c, public := b.Entities[b.conveniencesID()]
	if h := b.homeAt(at); h != nil {
		if public && b.homeLacks(h, fitDrain) {
			return false // building_fit.go. With none in town, a neighbour lends theirs.
		}
		return h == b.homeOf(id) || slices.ContainsFunc(h.household(), func(who string) bool {
			o := b.Entities[who]
			return o.aware() && b.homeAt(o.Placement.Cell) == h // A guest, with someone in.
		})
	}
	if b.atWork(at) && (b.isStaffMember(id) || id == b.playerID() || b.workplaceOpen(b.now) && slices.Contains(customerToiletKinds, b.workplaceKind())) {
		return true
	}
	if bz := b.businessAt(at); bz != nil {
		return b.employedAt(bz, id) || slices.Contains(customerToiletKinds, bz.Kind) && b.placeOpen(bz.FloorID, b.now)
	}
	return public && inReach(at, c.Placement.Cell)
}

// toiletTaken reports whether someone else here is in there.
func (b *Town) toiletTaken(id string, tick int64) bool {
	at := b.Entities[id].Placement.Cell
	for other, o := range b.Entities {
		if other == id || o.ToiletWent == 0 || tick+1-o.ToiletWent >= b.minutesOf(other, toiletTakes) || o.Placement.Cell.FloorID != at.FloorID {
			continue
		}
		if !b.outdoors(at) || inReach(at, o.Placement.Cell) {
			return true
		}
	}
	return false
}

func beenToToilet(e *SpatialEntity, tick int64) {
	e.ToiletBy, e.ToiletWorse, e.ToiletWent, e.HandsDirty = 0, 0, tick+1, tick+1 // washing.go
}

// goToToilet plans going, or says why not.
func (b *Town) goToToilet(id string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	switch {
	case !actor.needsToilet(b.now) && !(b.activity(actor.BusyWith).FarToilet && actor.ToiletBy > 0 && actor.ToiletBy <= actor.BusyUntil):
		return spatialEffect{}, &actionFailure{"action_unavailable", b.toiletLine("fail-toilet-not-needed", "You don't need the {toilet} just now.")}
	case !b.toiletHere(id):
		line, fallback := "fail-toilet-none", "There's no {toilet} for you here. There's one at home, one at work, and one for customers wherever you can sit down to eat or drink."
		if _, ok := b.Entities[b.conveniencesID()]; ok {
			line, fallback = "fail-toilet-none-public", "There's no {toilet} for you here. There's one at home, one at work, one for customers wherever you can sit down to eat or drink, and the public conveniences on the main street."
		}
		return spatialEffect{}, &actionFailure{"target_unavailable", b.toiletLine(line, fallback)}
	case b.toiletTaken(id, b.now):
		return spatialEffect{}, &actionFailure{"target_unavailable", b.toiletLine("fail-toilet-taken", "Someone's in there. You'll have to wait a minute.")}
	}
	if next, dir, ok := b.toiletStep(actor.Placement.Cell); ok {
		actor.Seated = false
		walk := b.toiletLine("toilet-walk", "You head for the {toilet}.")
		return b.walkTowards(id, actor, next, dir, walk, walk, false)
	}
	beenToToilet(&actor, b.now)
	return spatialEffect{kind: "toilet_used", entityID: id, entity: actor, message: b.toiletLine("toilet-go", "You go to the {toilet}. That's better.")}, nil
}

// toiletNeedLine is how the player feels it, or "".
func (b *Town) toiletNeedLine(e SpatialEntity, tick int64) string {
	switch {
	case e.holdingOn(tick):
		return b.toiletLine("toilet-need-badly", "You badly need the {toilet}.")
	case e.needsToilet(tick):
		return b.toiletLine("toilet-need", "You need the {toilet}.")
	}
	return ""
}

// ToiletNow is what this person knows of their own need: this town's word for
// it, whether they need to go, and whether there's one they can use here.
func (b *Town) ToiletNow(scene Scene) (word string, need, here bool) {
	at := *b
	at.now = scene.tick // The live town's own clock is unset between turns.
	return at.toiletWord(), at.Entities[scene.ObserverID].needsToilet(scene.tick), at.toiletHere(scene.ObserverID)
}

// fidgetLine is what a friend looking closely at someone may notice.
func (b *Town) fidgetLine(observer, id string) string {
	if !b.Entities[id].holdingOn(b.now) || !b.likes(observer, id) && !b.isFamily(observer, id) {
		return ""
	}
	name := capitalize(b.theName(id))
	return b.fillPhrase("toilet-fidget", name+" can't seem to stand still.", map[string]string{"Name": name})
}

// toiletRounds lets townsfolk who need to go do so as soon as their day has
// them somewhere with one, one at a time: a step a minute over to it, then in.
func (b *Town) toiletRounds(tick int64) {
	saved := b.now
	b.now = tick
	defer func() { b.now = saved }()
	var need []string
	for id, e := range b.Entities {
		if e.Kind == Actor && !e.Dead && id != b.playerID() && e.needsToilet(tick) {
			need = append(need, id)
		}
	}
	slices.Sort(need)
	for _, id := range need {
		e := b.Entities[id]
		going := e.away(tick) && e.Pause.For == ActionToilet // On the way there already.
		if !going && (e.away(tick) || !b.wantsBreak(id, e, tick) || !b.betweenTurns(e, e.BusyWith, tick)) || !b.toiletHere(id) || b.toiletTaken(id, tick) {
			continue
		}
		if next, _, ok := b.toiletStep(e.Placement.Cell); ok && b.gameOf(id) == "" { // Walked to, as the player does; a hand of cards waits where it is.
			e.Placement.Cell, e.Seated, e.HiddenBehind = next, false, ""
			e.Pause.Until, e.Pause.For = tick+2, ActionToilet
			if e.BusyWith != "" && e.BusyUntil >= tick {
				e.BusyUntil++
				if e.ReadingFrom != 0 {
					e.ReadingFrom++
				}
			}
			b.Entities[id] = e
			continue
		}
		b.pause(id, &e, ActionToilet, tick)
		b.relieve(&e, ActionToilet, tick)
		beenToToilet(&e, tick)
		if b.mindsWashing(id, "hands", e.HandsDirty) {
			washHands(&e, tick) // In the same few minutes.
		}
		b.Entities[id] = e
	}
}

// toiletTurn is a townsperson caught out on the main street heading for the
// public conveniences, once they're putting it off.
func (b *Town) toiletTurn(id string, tick int64) (spatialEffect, bool) {
	e := b.Entities[id]
	c, ok := b.Entities[b.conveniencesID()]
	if !ok || !e.holdingOn(tick) || inReach(e.Placement.Cell, c.Placement.Cell) {
		return spatialEffect{}, false
	}
	if e.Placement.Cell.FloorID != c.Placement.Cell.FloorID {
		return b.drainlessTurn(id, c.Placement.Cell) // building_fit.go
	}
	return b.walkUpTo(id, e, c.Placement.Cell) // seek.go
}

// validToilet checks the marks: people only, and in order.
func (b *Town) validToilet(id string, e SpatialEntity) error {
	if e.ToiletBy == 0 && e.ToiletWorse == 0 && e.ToiletWent == 0 {
		return nil
	}
	if e.Kind != Actor || e.ToiletBy < 0 || e.ToiletWent < 0 || e.ToiletWorse < e.ToiletBy || e.ToiletBy == 0 && e.ToiletWorse != 0 {
		return fmt.Errorf("invalid toilet marks for %q", id)
	}
	return nil
}
