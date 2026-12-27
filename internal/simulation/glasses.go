// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// Glasses worn (spectacles.go has the eyes behind them, and the optician's).
// The player can pick a pair for their look, under what people notice, on the
// new-game screen; unless their eyes are weak, they're for show. Glasses can
// come off and go on again. A blow that hurts, or a rough game, can send them
// flying, and now and then that breaks them, and it's back to the optician's
// for another pair (owner, 27 December 2026). Townsfolk pick theirs up and put
// them back on once it's over.
const (
	ActionWearGlasses ActionKind = "wear_glasses" // Body is glassesOn or glassesOff.

	glassesOn, glassesOff = "on", "off"
	glassesFeature        = "glasses" // What a line of a look about them is about (glasses.sql).
)

// Seeded: each draws its own (seeded_number.go).
var (
	blowsPerKnock  = seededNumber{"blows per knock", 3, 5}   // One blow that hurts in this many sends them flying.
	playsPerKnock  = seededNumber{"plays per knock", 25, 40} // One turn of a rough game in this many.
	knocksPerBreak = seededNumber{"knocks per break", 4, 7}  // One time in this many, they break.
)

// roughSports are the ones a pair can be lost in.
var roughSports = []string{gridironName, "rugby"}

var glassesIDs = []string{"glasses-knocked", "glasses-broken", "glasses-on", "glasses-off", "glasses-off-weak", "fail-glasses-none", "fail-glasses-on", "fail-glasses-off", "fail-glasses-args"}

// looksGlasses reports whether someone's look has glasses in it.
func (b *Town) looksGlasses(id string) bool {
	if b.isChild(id) {
		return false // A child is told by less (looks.go).
	}
	for _, line := range b.markLines(id) {
		if b.lookFeature("mark", line) == glassesFeature {
			return true
		}
	}
	return false
}

// markLines are what people notice about someone, a line each: the player's
// own pick, or the seed's.
func (b *Town) markLines(id string) []string {
	if b.selfOf(id) == b.playerID() {
		if asked := b.asked().Look["mark"]; asked != "" {
			return LookLines(asked)
		}
	}
	if !b.manyLooksOn("mark") {
		return nil
	}
	return b.someLooks(id, "mark")
}

// marksBare are those lines with the glasses off.
func (b *Town) marksBare(id string) (lines []string) {
	for _, line := range b.markLines(id) {
		if b.lookFeature("mark", line) != glassesFeature {
			lines = append(lines, line)
		}
	}
	return lines
}

// wearOption is the way someone's glasses could go now, or "".
func (b *Town) wearOption(id string) string {
	switch e := b.Entities[id]; {
	case !e.Glasses:
		return ""
	case e.GlassesOff:
		return glassesOn
	}
	return glassesOff
}

func (b *Town) planWearGlasses(id, how string) (spatialEffect, *actionFailure) {
	e := b.Entities[id]
	switch {
	case how != glassesOn && how != glassesOff:
		return spatialEffect{}, b.invalidRequest("fail-glasses-args", "Use take off my glasses, or put on my glasses.")
	case !e.Glasses:
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-glasses-none", "You haven't got any glasses.")
	case how == glassesOn && !e.GlassesOff:
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-glasses-on", "They're on your nose already.")
	case how == glassesOff && e.GlassesOff:
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-glasses-off", "They're off already.")
	}
	squinted := e.squints()
	e.GlassesOff = how == glassesOff
	b.refocus(&e, squinted)
	message := b.phrase("glasses-on", "You put your glasses on.")
	if how == glassesOff {
		message = b.phrase("glasses-off", "You take your glasses off and put them away.")
		if e.WeakEyes > 0 {
			message = b.phrase("glasses-off-weak", "You take your glasses off, and everything past your own hand goes soft at the edges.")
		}
	}
	return spatialEffect{kind: "glasses_worn", payload: EventPayload{Body: how}, entityID: id, entity: e, message: message}, nil
}

// glassesKnocked is what a blow or a rough game does to a pair that's on
// (notebook.go).
func (b *Town) glassesKnocked(event Event) {
	var who []string
	per := blowsPerKnock
	switch p := event.Payload; {
	case event.Kind == "actor_attacked" && p.Delta > 0:
		who = []string{p.Target}
	case event.Kind == "sport_played" && p.Contest != nil && slices.Contains(roughSports, p.Contest.Name):
		who, per = p.Contest.Players[:], playsPerKnock
	}
	for _, id := range who {
		e := b.Entities[id]
		if !e.Glasses || e.GlassesOff || e.Dead || !b.chance("glasses/knock/"+id, event.Sequence, uint64(b.number(per)), 1) {
			continue
		}
		squinted := e.squints()
		e.GlassesOff, e.GlassesHit = true, event.Sequence
		if b.chance("glasses/break/"+id, event.Sequence, uint64(b.number(knocksPerBreak)), 1) {
			e.Glasses, e.GlassesOff = false, false
		}
		b.refocus(&e, squinted)
		b.Entities[id] = e
	}
}

// glassesTold is the player losing theirs to this.
func (b *Town) glassesTold(id string, event Event) string {
	e := b.Entities[id]
	switch {
	case event.Sequence == 0 || e.GlassesHit != event.Sequence:
		return ""
	case !e.Glasses:
		return b.phrase("glasses-broken", "Your glasses hit the ground, and something cracks. You'll need another pair.")
	}
	return b.phrase("glasses-knocked", "Your glasses go flying. You find them by feel. They're off till you put them back on.")
}

// glassesBack is a townsperson putting theirs back on, once nobody's at them.
func (b *Town) glassesBack(id string, e SpatialEntity, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if id == b.playerID() || !e.Glasses || !e.GlassesOff || !e.aware() || e.down() || b.underAttack(id) {
		return spatialEffect{}, false
	}
	effect := act(Proposal{Action: ActionWearGlasses, Args: ActionArgs{Body: glassesOn}})
	return effect, effect.kind != ""
}
