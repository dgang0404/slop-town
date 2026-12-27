// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Emotional endurance (docs/plans/stats.md, owner decisions of 30 November
// 2026). It is one level, 1 to 10, that decides how much listening, conflict
// and crowds a character can take before people wear on them. Like physical
// endurance it is spent, recovers and grows with use, and the same rules hold
// for residents and the player.
//
// Spending, per exchange:
//   - Listening: being spoken to, or introduced to, costs a point.
//   - Conflict: being talked over, cut in on, or hearing a complaint costs a point more.
//   - Crowds: an exchange at a table of four or more costs everyone else
//     sitting there a point.
//
// Recovering: a point every half hour on town time without new strain.
// Introverts (outgoing 3 or less) recover only when nobody is in sight;
// outgoing people (7 or more) recover twice as fast with company; everyone
// else recovers either way. A night's sleep clears it.
//
// Worn out, when the strain reaches the level: the character warms to nobody
// and is a step less ready to speak. Being worn out and then recovering fully
// raises the level by one, up to 10.
//
// The player's level comes from the difficulty; residents' from the seed.
const (
	maxEmotionalEndurance = 10
	socialStepMinutes     = 30
)

// Seeded: each draws its own (seeded_number.go).
var (
	crowdSize = seededNumber{"crowd size", 3, 5} // A table of this many or more is a crowd.
)

// startingEmotionalEndurance is where the player starts on each level.
func startingEmotionalEndurance(difficulty string) int {
	switch LevelName(difficulty) {
	case Easy:
		return 8
	case Hard:
		return 5
	case SuperHard:
		return 4
	case SuperDuperHard, SuperDuperDuperHard, SuperDuperDuperDuperHard:
		return 3
	}
	return 6
}

func (b *Town) socialStep() int {
	if b.MinuteClock && b.ClockRules >= feelingsOnTownTime {
		return socialStepMinutes
	}
	return 1
}

// giveEmotionalEndurance sets everyone's starting level in a new town.
func (b *Town) giveEmotionalEndurance() {
	for id, e := range b.Entities {
		if e.Kind != Actor {
			continue
		}
		e.EmotionalEndurance = 3 + int(seededSample(b.Seed, "emotional-endurance/"+id, 0)%6)
		if id == b.playerID() && !b.seedsPlayerStats() {
			e.EmotionalEndurance = startingEmotionalEndurance(b.Difficulty)
		}
		b.Entities[id] = e
	}
}

// wornOut reports whether people have worn this character out for now.
func (b *Town) wornOut(e SpatialEntity) bool {
	return e.EmotionalEndurance > 0 && e.SocialWear >= e.EmotionalEndurance
}

// strain spends some of a character's emotional endurance.
func (b *Town) strain(id string, points int) {
	e := b.Entities[id]
	if e.Kind != Actor || e.EmotionalEndurance == 0 || points <= 0 {
		return
	}
	e.SocialWear = min(e.SocialWear+points, e.EmotionalEndurance)
	e.SocialWearFade = b.socialStep()
	if e.SocialWear == e.EmotionalEndurance {
		e.SocialWornOut = true
	}
	b.Entities[id] = e
}

// recoverSocially lets a character's strain ease, and trains them once they
// recover fully from being worn out.
func (e *SpatialEntity) recoverSocially(points, step int) {
	if e.SocialWear == 0 || points <= 0 {
		return
	}
	if e.SocialWearFade -= points; e.SocialWearFade > 0 {
		return
	}
	e.SocialWear--
	e.SocialWearFade = step
	if e.SocialWear > 0 {
		return
	}
	e.SocialWearFade = 0
	if e.SocialWornOut {
		e.SocialWornOut = false
		if e.EmotionalEndurance+1 < averageAbility {
			e.EmotionalEndurance++ // Low, it grows twice as fast (strength.go).
		}
		e.EmotionalEndurance = min(e.EmotionalEndurance+1, maxEmotionalEndurance)
	}
}

// restSocially clears a character's strain, as a night's sleep does.
func (e *SpatialEntity) restSocially() {
	if e.SocialWear == 0 {
		return
	}
	e.SocialWear, e.SocialWearFade = 1, 1
	e.recoverSocially(1, 1)
}

// advanceEmotionalEndurance lets everyone recover a turn, then spends what
// this turn's exchanges cost.
func (b *Town) advanceEmotionalEndurance(scope Scope, events []Event) {
	for id, e := range b.Entities {
		if e.Kind != Actor || e.SocialWear == 0 {
			continue
		}
		company := false
		if view, err := b.sightOf(scope, id); err == nil {
			for other, o := range b.Entities {
				if o.Kind == Actor && other != id && view.hasTarget(other) {
					company = true
					break
				}
			}
		}
		before := e.EmotionalEndurance
		e.recoverSocially(recoveryRate(e, company), b.socialStep())
		if e.EmotionalEndurance > before && b.careful(id) {
			e.EmotionalEndurance = min(e.EmotionalEndurance+1, maxEmotionalEndurance) // A careful person gets more from practice.
		}
		b.Entities[id] = e
	}
	for _, ev := range events {
		x := ev.Payload.Dialogue
		switch ev.Kind {
		case "actor_introduced":
			b.strain(ev.Payload.Target, 1)
		case "actors_conversed":
			listener := ev.Payload.Target
			if x.Statement.Intent != shortIntent || !b.hasWays() { // Kept short, it costs nothing (ways.go).
				b.strain(listener, 1)
			}
			if x.Complaint {
				b.conflict(listener)
			}
			if x.CutIn != "" {
				b.conflict(x.CutIn)
			}
			if x.TalkedOverBy != "" {
				b.conflict(ev.ActorID)
			}
			circle := b.circleOf(ev.ActorID) // The table where it was said.
			if len(circle) >= b.number(crowdSize) && (contains(circle, ev.ActorID) || contains(circle, listener)) {
				for _, seated := range circle {
					if seated != ev.ActorID && seated != listener {
						b.strain(seated, 1)
					}
				}
			}
		}
	}
}

// recoveryRate is how fast strain eases: introverts only alone, outgoing
// people twice as fast in company, everyone else either way.
func recoveryRate(e SpatialEntity, company bool) int {
	switch {
	case e.Outgoing > 0 && e.Outgoing <= introvertedLevel && company:
		return 0
	case e.Outgoing >= outgoingLevel && company:
		return 2
	}
	return 1
}

// EmotionalStrain is a character's emotional endurance and the strain they
// carry now, for developer tools.
func (b *Town) EmotionalStrain(id string) (level, strain int) {
	e := b.Entities[id]
	return e.EmotionalEndurance, e.SocialWear
}

// conflict costs a point more, unless the person is easygoing and shrugs it off.
func (b *Town) conflict(id string) {
	if !b.easygoing(id) {
		b.strain(id, 1)
	}
}

func contains(ids []string, id string) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

func (b *Town) validEmotionalEndurance(id string, e SpatialEntity) error {
	if e.EmotionalEndurance == 0 {
		if e.SocialWear != 0 || e.SocialWearFade != 0 || e.SocialWornOut {
			return fmt.Errorf("unexpected strain for %q", id)
		}
		return nil
	}
	// Like the traits, it may be carried by a town replayed under older rules, where it does nothing.
	if e.Kind != Actor || e.EmotionalEndurance < 1 || e.EmotionalEndurance > maxEmotionalEndurance ||
		e.SocialWear < 0 || e.SocialWear > e.EmotionalEndurance || (e.SocialWear == 0) != (e.SocialWearFade == 0) ||
		e.SocialWearFade < 0 || e.SocialWearFade > b.socialStep() || (e.SocialWornOut && e.SocialWear == 0) {
		return fmt.Errorf("invalid emotional endurance for %q", id)
	}
	return nil
}
