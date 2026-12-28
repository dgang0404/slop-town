// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Weak eyes, and eye tests at the optician's (docs/plans/workplaces-and-economy.md,
// "More places and jobs": someone who needed glasses sees further). In a town
// with an optician, a few grown-ups have weak eyes, from the seed, the player
// as likely as anyone unless they chose (Self.Eyesight). The owner's rules
// (27 December 2026):
//   - With no glasses on, weak eyes notice one less. With a pair on they see as
//     well as anybody, and have one more intellect.
//   - So that it's a fair trade, the player starts without a pair, and has to
//     have their eyes tested and pay for one; a hard blow or a rough game can
//     knock a pair off, or break it (glasses.go).
//   - Good eyes get neither, the player's or anyone's: glasses on them are a
//     plain pair, for the look of it. Any pair can break.
//
// Townsfolk whose look has glasses in it have weak eyes and bought theirs
// before. The rest find their way to the optician's on a day of their own,
// once they can pay.
const (
	ActionEyeTest ActionKind = "eye_test" // Body is glassesMade for having a pair made up.

	glassesMade  = "glasses"
	eyesTested   = "eyes_tested"
	opticianKind = "optician"
	glassesWare  = "pair of reading glasses" // What a pair costs is the shop's price for these.
	eyeTestTakes = 10                        // Minutes.
	glassesBonus = 1                         // How much more intellect glasses give weak eyes, while they are on.
	weakEyesMiss = 1                         // How much less they notice with none on.

	EyesightGood = "good" // Self.Eyesight.
	EyesightWeak = "weak"
)

// Seeded: each draws its own (seeded_number.go).
var (
	weakEyesOneIn = seededNumber{"weak eyes one in", 6, 10}
	eyesGoOnDay   = seededNumber{"eyes go on day", 2, 20} // The day a townsperson has had enough of squinting.
	eyesSpare     = seededNumber{"eyes spare", 3, 5}      // They go once they've this many times the price.
)

var spectaclesIDs = []string{"eyes-fine", "eyes-weak", "eyes-had", "eyes-pair", "eyes-plain", "eyes-wears", "fail-eyes-shut", "fail-eyes-untested", "fail-eyes-had", "fail-eyes-dear", "fail-eyes-args"}

func init() {
	longActionMinutes[ActionEyeTest], longActionVerb[ActionEyeTest] = eyeTestTakes, "waiting at the optician's"
}

// optician is the town's, or nil.
func (b *Town) optician() *Business {
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.Kind == opticianKind && !bz.Shut {
			return bz
		}
	}
	return nil
}

// giveWeakEyes gives some of a new town's grown-ups weak eyes: townsfolk who
// look as if they wear glasses, who have a pair; a few more by the seed, where
// there's an optician to help; and the player, if they asked for them. Those
// who work at the optician's have had theirs seen to.
func (b *Town) giveWeakEyes() {
	bz := b.optician()
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if b.isChild(id) || e.Dead || e.Perception == 0 {
			continue
		}
		has := b.looksGlasses(id)
		weak := bz != nil && b.hasMoney() && !worksAt(bz, id) && seededSample(b.Seed, "eyes/weak/"+id, 0)%uint64(b.number(weakEyesOneIn)) == 0
		if id != b.playerID() {
			weak = weak || has
		} else {
			switch b.asked().Eyesight {
			case EyesightGood:
				weak = false
			case EyesightWeak:
				weak = true
			default:
				weak = weak && !has // Glasses picked for a look are for show.
			}
			has = has && !weak // Weak eyes start without a pair.
		}
		e.Glasses, e.EyesTested = has, has
		if weak {
			e.Perception = max(1+weakEyesMiss, e.Perception)
			e.WeakEyes = weakEyesMiss
			if e.squints() {
				e.Perception -= e.WeakEyes
			} else if e.Intellect > 0 {
				e.Intellect = min(maxIntellect, e.Intellect+glassesBonus)
			}
		}
		b.Entities[id] = e
	}
}

// squints reports whether somebody has weak eyes and no glasses on.
func (e SpatialEntity) squints() bool { return e.WeakEyes > 0 && (!e.Glasses || e.GlassesOff) }

// refocus is what glasses going on or coming off does for weak eyes: what
// they notice, and the glasses' own bonus. Squinted is whether they did
// before.
func (b *Town) refocus(e *SpatialEntity, squinted bool) {
	switch {
	case e.squints() == squinted:
	case squinted:
		e.Perception = min(maxPerception, e.Perception+e.WeakEyes)
		if e.Intellect > 0 {
			e.Intellect = min(maxIntellect, e.Intellect+glassesBonus)
			e.IntellectPractice = min(e.IntellectPractice, b.abilitySessions(e.Intellect)-1)
		}
	default:
		e.Perception = max(1, e.Perception-e.WeakEyes)
		e.PerceptionPractice = min(e.PerceptionPractice, b.abilitySessions(e.Perception)-1)
		if e.Intellect > 1 {
			e.Intellect -= glassesBonus
			e.IntellectPractice = min(e.IntellectPractice, b.abilitySessions(e.Intellect)-1)
		}
	}
}

// eyeTestHere is the optician's someone is in, if it's open and staffed.
func (b *Town) eyeTestHere(id string) *Business {
	e := b.Entities[id]
	bz := b.businessAt(e.Placement.Cell)
	if bz == nil || bz.Kind != opticianKind || bz.Shut || !b.hasMoney() || b.isChild(id) || !e.aware() || worksAt(bz, id) || !b.shopOpen(bz, b.now) || !b.staffedNow(bz) {
		return nil
	}
	return bz
}

// eyeTestOptions are what someone can have done here now.
func (b *Town) eyeTestOptions(id string) []ActionArgs {
	bz, e := b.eyeTestHere(id), b.Entities[id]
	switch {
	case bz == nil || e.Glasses:
		return nil
	case !e.EyesTested:
		return []ActionArgs{{}}
	case e.Money >= b.glassesPrice(bz):
		return []ActionArgs{{Body: glassesMade}}
	}
	return nil
}

func (b *Town) glassesPrice(bz *Business) int64 {
	return max(1, b.priceOf(bz, glassesWare, townDay(b.now)))
}

// planEyeTest is having your eyes tested, or a pair made up afterwards.
func (b *Town) planEyeTest(id, body string) (spatialEffect, *actionFailure) {
	bz, e := b.eyeTestHere(id), b.Entities[id]
	if bz == nil {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-eyes-shut", "You can do that at the optician's, while it's open.")
	}
	price := b.glassesPrice(bz)
	vars := map[string]string{"amount": b.amount(price)}
	done := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{kind: eyesTested, payload: EventPayload{Body: body, Shop: bz.FloorID}, entityID: id, entity: e, message: b.fillPhrase(line, fillVars(fallback, vars), vars)}, nil
	}
	switch body {
	case "":
		if e.Glasses {
			return done("eyes-had", "You read the card to the bottom row, and the maker's name under it. Your glasses are doing their job.")
		}
		e.EyesTested = true
		e.BusyWith, e.BusyUntil = ActionEyeTest, b.now+eyeTestTakes-1
		if e.WeakEyes == 0 {
			return done("eyes-fine", "You read the card down to the smallest row. There's nothing wrong with your eyes.")
		}
		return done("eyes-weak", "Halfway down the card the letters turn into beetles. You need glasses. A pair would be {amount}.")
	case glassesMade:
		switch {
		case e.Glasses:
			return spatialEffect{}, b.actionFail("action_unavailable", "fail-eyes-had", "You've got your glasses.")
		case !e.EyesTested:
			return spatialEffect{}, b.actionFail("action_unavailable", "fail-eyes-untested", "Have your eyes tested first.")
		case e.Money < price:
			return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase("fail-eyes-dear", "A pair is {amount}, and you haven't got it on you.", vars)}
		}
		effect, _ := done("eyes-pair", "You put them on, and look out of the window. There are leaves on the trees, one at a time. You pay {amount}.")
		if e.WeakEyes == 0 { // A plain pair, that does nothing for good eyes.
			effect, _ = done("eyes-plain", "There's only plain glass in them, but they suit you. You pay {amount}.")
		}
		effect.payload.Value = uint64(price)
		return effect, nil
	}
	return spatialEffect{}, b.invalidRequest("fail-eyes-args", "Use eye test, or have glasses made.")
}

// sawBetter pays for a pair and puts it on, once it's done (notebook.go).
func (b *Town) sawBetter(event Event, e *SpatialEntity) {
	price := int64(event.Payload.Value)
	bz := b.businessOn(event.Payload.Shop)
	if price == 0 || bz == nil || e.Money < price {
		return
	}
	e.Money -= price
	bz.Money += price
	squinted := e.squints()
	e.Glasses, e.GlassesOff = true, false
	b.refocus(e, squinted)
	b.keepPokerPurse(event.ActorID, -price)
}

// eyesNeed is whether a townsperson is off to the optician's.
func (b *Town) eyesNeed(id string, day int64) bool {
	e := b.Entities[id]
	return id != b.playerID() && e.WeakEyes > 0 && !e.Glasses && !e.Dead && !b.isChild(id) && day >= b.minutesOf(id, eyesGoOnDay)
}

// eyesErrand is the optician's, as where someone goes today.
func (b *Town) eyesErrand(id string, tick int64) string {
	bz := b.optician()
	if !b.eyesNeed(id, townDay(tick)) || bz == nil || !b.shopOpen(bz, tick) || !b.shopOpen(bz, tick+leastLeft) || b.Entities[id].Money < int64(b.numberOf(id, eyesSpare))*b.glassesPrice(bz) {
		return ""
	}
	return bz.FloorID
}

// eyesTurn is a townsperson there: the test, then the pair.
func (b *Town) eyesTurn(id, place string, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	bz := b.eyeTestHere(id)
	if bz == nil || bz.FloorID != place || !b.eyesNeed(id, townDay(b.now)) {
		return spatialEffect{}, false
	}
	for _, args := range b.eyeTestOptions(id) {
		effect := act(Proposal{Action: ActionEyeTest, Args: args})
		return effect, effect.kind != ""
	}
	return spatialEffect{}, false
}

// glassesLook is what anyone can see of it.
func (b *Town) glassesLook(id string) string {
	if e := b.Entities[id]; e.Glasses && !e.GlassesOff && !b.looksGlasses(id) { // Their look says it already.
		return b.fillPhrase("eyes-wears", capitalize(b.theName(id))+" is wearing glasses.", map[string]string{"Name": capitalize(b.theName(id))})
	}
	return ""
}

func (b *Town) validEyes(id string, e SpatialEntity) error {
	if e.WeakEyes < 0 || e.WeakEyes >= maxPerception || e.Kind != Actor && (e.WeakEyes != 0 || e.Glasses || e.EyesTested) || e.Glasses && !e.EyesTested || e.GlassesOff && !e.Glasses {
		return fmt.Errorf("invalid eyes for %q", id)
	}
	return nil
}
