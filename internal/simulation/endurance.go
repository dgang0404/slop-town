// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"hash/fnv"
	"math/bits"
)

// Walking practice: walking until your legs are tired, over at least four
// squares, then sitting down earns a bout. Each bit stands for a square
// reached since the actor last sat down, anywhere in town (varied layouts:
// the old corner's squares no longer stand apart).
const trainedBouts = 2

// walkingCell is a square's bit. The squares of a floor wrap onto an eight by
// four grid of bits, shifted by the floor, so any eight squares along and
// four across have bits of their own: walking round a block counts every
// square, and pacing between two counts two.
func walkingCell(cell CellPosition) uint32 {
	h := fnv.New32a()
	h.Write([]byte(cell.FloorID))
	return uint32(1) << ((h.Sum32() + uint32(cell.X) + 8*uint32(cell.Y)) % 32)
}

func (actor *SpatialEntity) walkStep(version int, dest CellPosition, perLevel int) {
	if version >= practiceContentVersion {
		if actor.Walking > 0 || actor.EnduranceBouts < trainedBouts {
			actor.WalkedCells |= walkingCell(dest)
		} else if actor.Seated {
			return // The first step after recovery costs a trained walker no fatigue.
		}
	}
	if perLevel > 1 && actor.Fatigue < fatigueLimit {
		if actor.Strides++; actor.Strides < perLevel {
			return
		}
		actor.Strides = 0
	}
	actor.Fatigue = min(actor.Fatigue+1, fatigueLimit)
}

func (actor *SpatialEntity) recoverEndurance() bool {
	qualified := actor.Fatigue == fatigueLimit && bits.OnesCount32(actor.WalkedCells) >= 4
	actor.WalkedCells = 0
	if qualified && actor.Walking == 0 {
		actor.EnduranceBouts++
	}
	return qualified
}

func (b *Town) validatePractice(id string, actor SpatialEntity) error {
	if actor.Kind != Actor {
		if actor.EnduranceBouts != 0 || actor.WalkedCells != 0 || actor.Hikes != 0 || actor.LostUntil != 0 {
			return fmt.Errorf("unexpected endurance practice for %q", id)
		}
		return nil
	}
	if actor.EnduranceBouts < 0 || actor.EnduranceBouts > trainedBouts {
		return fmt.Errorf("invalid endurance practice for %q", id)
	}
	if actor.Hikes < 0 || actor.Hikes > hikesKnown || actor.LostUntil < 0 || actor.LostUntil != 0 && b.Trail == nil {
		return fmt.Errorf("invalid hiking for %q", id) // hiking.go
	}
	perLevel := b.stridesOf(actor)
	if actor.Strides < 0 || actor.Strides >= perLevel || (actor.Strides != 0 && (perLevel == 1 || actor.Fatigue == fatigueLimit)) {
		return fmt.Errorf("invalid strides for %q", id)
	}
	walked := actor.Fatigue != 0 || actor.Strides != 0
	if actor.WalkedCells == 0 {
		return nil // Tiredness from before the last rest, or from walking a trained walker's legs.
	}
	// Doors and stairs carry someone onto a square they didn't step to, so
	// where they stand needn't be among the squares walked.
	if actor.EnduranceBouts == trainedBouts || !walked ||
		(actor.Fatigue < fatigueLimit && bits.OnesCount32(actor.WalkedCells) > b.stepsSinceRest(actor)) {
		return fmt.Errorf("invalid walking route for %q", id)
	}
	return nil
}
