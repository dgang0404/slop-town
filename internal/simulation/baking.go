// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Two qualifying kneads earn one lasting improvement in this bakery.
const trainedKneads = 2

// atPrepBench reports whether the actor stands at the prep bench, the only place
// kneading works, so the actions list offers it only there.
func (b *Bakery) atPrepBench(actorID string) bool {
	cell := b.Entities[actorID].Placement.Cell
	if !b.isFloorCell(cell) || b.Cells[cell.Y][cell.X].SpaceID != b.InteriorID {
		return false
	}
	if b.ContentVersion >= jobDutyVersion {
		return b.equipmentInReach("bench", cell)
	}
	if b.ContentVersion >= everydayVersion {
		return inReach(cell, b.PrepCell) // Beside the bench will do (everyday.go).
	}
	return cell == b.PrepCell
}

func (b *Bakery) knead(actor SpatialEntity, actorID string) (spatialEffect, *actionFailure) {
	if b.ContentVersion < bakingContentVersion || actor.Kind != Actor {
		return spatialEffect{}, &actionFailure{"action_unavailable", "You can't knead dough here."}
	}
	if !b.atPrepBench(actorID) {
		return spatialEffect{}, &actionFailure{"action_unavailable", "You need to stand at the prep bench to knead dough."}
	}
	light := actor.BakingBouts >= 1
	message := "You knead the dough into a dense loaf."
	if light {
		message = "You knead the dough until it feels light and springy."
	}
	practice := false
	if actor.BakingBouts < 1 && b.kneadCounts(actor) {
		if b.MinuteClock && b.ClockRules >= bakingOnTownTime {
			actor.KneadTick = b.now
		}
		actor.BakingKneads++
		if b.quickLearner(actor) {
			actor.BakingKneads = trainedKneads // A quick learner needs one session, not two.
		}
		if actor.BakingKneads >= trainedKneads {
			actor.BakingBouts = 1
			practice = true
		}
	}
	b.practiseStrength(&actor, b.now) // Kneading is hard work for the arms.
	return spatialEffect{
		kind:     "dough_kneaded",
		payload:  EventPayload{BakingPractice: practice},
		entityID: actorID,
		entity:   actor,
		message:  message,
	}, nil
}

func (b *Bakery) validateBaking(id string, actor SpatialEntity) error {
	onTownTime := b.MinuteClock && b.ClockRules >= bakingOnTownTime && b.ContentVersion >= bakingContentVersion && actor.Kind == Actor
	if actor.KneadTick < 0 || (actor.KneadTick != 0 && (!onTownTime || actor.BakingKneads == 0)) ||
		(onTownTime && actor.BakingKneads != 0 && actor.KneadTick == 0) {
		return fmt.Errorf("invalid knead time for %q", id)
	}
	if b.ContentVersion < bakingContentVersion {
		if actor.BakingBouts != 0 || actor.BakingKneads != 0 {
			return fmt.Errorf("unexpected baking practice for %q", id)
		}
		return nil
	}
	if actor.Kind != Actor {
		if actor.BakingBouts != 0 || actor.BakingKneads != 0 {
			return fmt.Errorf("unexpected baking practice for %q", id)
		}
		return nil
	}
	if actor.BakingBouts < 0 || actor.BakingBouts > 1 || actor.BakingKneads < 0 || actor.BakingKneads > trainedKneads {
		return fmt.Errorf("invalid baking practice for %q", id)
	}
	if actor.BakingKneads == trainedKneads && actor.BakingBouts != 1 {
		return fmt.Errorf("missing baking skill for %q", id)
	}
	if actor.BakingBouts == 0 && actor.BakingKneads == trainedKneads {
		return fmt.Errorf("invalid baking skill for %q", id)
	}
	return nil
}
