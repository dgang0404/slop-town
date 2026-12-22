// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Going days without food (docs/plans/food-and-sleep.md; the owner, 15 and
// 17 December 2026). Hunger, once a day, is an ailment (hunger.go); when it
// goes on, it takes over:
//   - Days count up. Each waking with no meal since the last adds a day;
//     eating anything puts the count back to nothing.
//   - From the third day, hunger is in everything: every action the player
//     takes brings a line saying so, a seeded draw from the catalog's lines
//     for their nature, never the same line twice running; and talk narrows
//     to asking for something to eat.
//   - Whoever is asked answers by their nature and what they have: they hand
//     over food they're carrying, or point to the coop's eggs, or have
//     nothing; someone prickly who doesn't like the asker may turn them away.
//     Being fed warms the asker to them; being turned away cools them.
//   - The same for townsfolk: famished, they eat food they carry, or go up to
//     whoever is near and ask.
//
// Nobody starves: the base game goes no further. The free kitchen waits for
// the council (roadmap step 12).

// famishedFrom is how many days without food before it takes over: the
// owner's three.
const famishedFrom = 3

// askFoodIntent is asking for something to eat.
const askFoodIntent = "ask_food"

// famished reports whether someone has gone days enough without food.
func (b *Town) famished(id string) bool {
	return b.hungerOn() && b.Entities[id].DaysUnfed >= famishedFrom
}

// countUnfed marks a waking on the count of days without food.
func countUnfed(e *SpatialEntity) {
	if e.WokeAt > 0 && e.AteBy <= e.WokeAt {
		e.DaysUnfed++
	} else {
		e.DaysUnfed = 0
	}
}

// famishedLines are the catalog's lines for hunger that has taken over, by
// nature: the nervy feel it in their nerves, the rest in their stomach.
var famishedLines = map[bool][]string{
	false: {"famished-stomach", "famished-bread", "famished-smell", "famished-weak", "famished-thoughts"},
	true:  {"famished-nervy-shaky", "famished-nervy-dread", "famished-nervy-hollow"},
}

var famishedFallbacks = map[string]string{
	"famished-stomach":      "Your stomach won't {~f_quiet}.",
	"famished-bread":        "Your thoughts keep drifting to {~f_food_thought}.",
	"famished-smell":        "A smell of {~f_cooking} from somewhere stops you in your tracks.",
	"famished-weak":         "Your legs feel {~f_weak}; it's been days since you ate.",
	"famished-thoughts":     "You can't think of much but {~f_food}.",
	"famished-nervy-shaky":  "Your hands are {~f_shaking} with hunger.",
	"famished-nervy-dread":  "A dull {~f_dread} sits where your last meal should be.",
	"famished-nervy-hollow": "You feel {~f_hollow} and {~f_light_headed}.",
}

// famishedLine is the line someone famished hears after an action, or "";
// it marks which line it was, so the next is another.
func (b *Town) famishedLine(id string, tick int64) string {
	if !b.famished(id) {
		return ""
	}
	e := b.Entities[id]
	lines := famishedLines[b.traitHigh(e.Nerves)]
	k := int(seededSample(b.Seed, "famished/"+id, uint64(tick)) % uint64(len(lines)))
	if lines[k] == e.FamishedLine {
		k = (k + 1) % len(lines) // Never the same twice running.
	}
	e.FamishedLine = lines[k]
	b.Entities[id] = e
	return b.phrase(lines[k], famishedFallbacks[lines[k]])
}

// askFoodChoice is the one thing a famished person can say.
func (b *Town) askFoodChoice(speaker string) DialogueChoice {
	line := SpeechLine{Topic: "food", Intent: askFoodIntent, Tone: "plain"}
	if b.traitLow(b.Entities[speaker].Outgoing) {
		return DialogueChoice{Line: line, Words: b.phrase("ask-food-shy", "Sorry, I hate to ask. Have you anything to eat?")}
	}
	return DialogueChoice{Line: line, Words: b.phrase("ask-food", "I haven't eaten in days. Could you spare something to eat?")}
}

// carriedFood is food someone carries, the first by its ID, or "".
func (b *Town) carriedFood(id string) string {
	var food []string
	for fid, f := range b.Entities {
		if f.Placement.HolderID == id && f.Food && !f.Gone {
			food = append(food, fid)
		}
	}
	slices.Sort(food)
	if len(food) == 0 {
		return ""
	}
	return food[0]
}

// coopHasFood reports whether the coop has eggs in it.
func (b *Town) coopHasFood() bool {
	coop := b.coopID()
	for _, f := range b.Entities {
		if f.Placement.HolderID == coop && f.Food && !f.Gone {
			return true
		}
	}
	return false
}

// askForFood is asking someone for something to eat, and their answer.
func (b *Town) askForFood(speaker, listener string, choice DialogueChoice) spatialEffect {
	x := Exchange{Words: choice.Words, Statement: choice.Line}
	name := b.theWhoCap(b.Entities[listener].Name)
	food := b.carriedFood(listener)
	switch {
	case food != "" && b.prickly(listener) && !b.likes(listener, speaker):
		x.Reply, x.TurnedAway = b.fillPhrase("ask-food-refused", name+" turns away. “I've nothing for you.”", map[string]string{"name": name}), true
	case food != "":
		x.Reply, x.FedWith = b.fillPhrase("ask-food-given", name+" hands you something. “Here. Eat this.”", map[string]string{"name": name}), food
	case b.coopHasFood():
		x.Reply = b.fillPhrase("ask-food-coop", name+" points down the street. “There are eggs in the coop. Take one.”", map[string]string{"name": name})
	default:
		x.Reply = b.fillPhrase("ask-food-none", name+" shakes their head. “I've nothing on me, I'm sorry.”", map[string]string{"name": name})
	}
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: listener, Dialogue: x},
		message: x.Words + "\n" + x.Reply, entityID: speaker, entity: b.Entities[speaker]}
}

// advanceFeeding hands over food given to someone who asked, and leaves
// the asker warmer toward whoever fed them, cooler toward whoever turned
// them away.
func (b *Town) advanceFeeding(events []Event) {
	for _, e := range events {
		if e.Kind != "actors_conversed" {
			continue
		}
		asker, asked, x := e.ActorID, e.Payload.Target, e.Payload.Dialogue
		switch {
		case x.FedWith != "":
			if food := b.Entities[x.FedWith]; food.Placement.HolderID == asked && !food.Gone {
				food.Placement = Placement{HolderID: asker}
				b.Entities[x.FedWith] = food
			}
			b.warmTo(asker, asked)
		case x.TurnedAway:
			b.coolTo(asker, asked)
		}
	}
}

// famishedTurn is a famished townsperson's move: eat what they carry, or
// go up to someone near and ask.
func (b *Town) famishedTurn(scope Scope, id string, tick int64) spatialEffect {
	if !b.famished(id) || !b.isTownsfolk(id) {
		return spatialEffect{}
	}
	e := b.Entities[id]
	if food := b.carriedFood(id); food != "" {
		effect, failure := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionEat, Args: ActionArgs{Target: food}})
		if failure == nil {
			return effect
		}
	}
	view, err := b.Observe(scope, id)
	if err != nil {
		return spatialEffect{}
	}
	best, far := "", 0
	for other, o := range b.Entities {
		if other == id || o.Kind != Actor || o.Dead || !o.aware() || !view.hasTarget(other) || b.talkedLately(id, other, tick) {
			continue
		}
		if d := chebyshev(e.Placement.Cell, o.Placement.Cell); best == "" || d < far || d == far && other < best {
			best, far = other, d
		}
	}
	if best == "" {
		return spatialEffect{}
	}
	if !inReach(e.Placement.Cell, b.Entities[best].Placement.Cell) {
		if effect, ok := b.walkUpTo(id, e, b.Entities[best].Placement.Cell); ok {
			return effect
		}
		return spatialEffect{}
	}
	return b.askForFood(id, best, b.askFoodChoice(id))
}

// validFamished checks the count of days without food.
func (b *Town) validFamished(id string, e SpatialEntity) error {
	if (e.DaysUnfed != 0 || e.FamishedLine != "") && (!b.hungerOn() || e.Kind != Actor || e.DaysUnfed < 0) {
		return fmt.Errorf("invalid days without food for %q", id)
	}
	return nil
}

var famishedPhraseIDs = []string{
	"famished-stomach", "famished-bread", "famished-smell", "famished-weak", "famished-thoughts",
	"famished-nervy-shaky", "famished-nervy-dread", "famished-nervy-hollow",
	"ask-food", "ask-food-shy", "ask-food-refused", "ask-food-given", "ask-food-coop", "ask-food-none",
}
