// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Rules that once counted turns move onto town time one at a time. Each step
// raises ClockRules, so a minute-clock save keeps the rules it was made with.
const (
	routineOnTownTime = 1 // The workers' stations, shifts and check-ins.
	latestClockRules  = routineOnTownTime
)

// routineLeg is how long the workers stay with one station before switching.
// It was four turns. On town time it is fifteen minutes, so a round between
// the shopfront and the prep area takes half an hour.
func (b *Bakery) routineLeg() int64 {
	if b.MinuteClock && b.ClockRules >= routineOnTownTime {
		return 15
	}
	return 4
}

// A shift is eight legs: 32 turns, or two hours on town time. The baker's
// workroom round fills its last two legs.
func (b *Bakery) workShiftIndex(tick int64) int64 { return (tick - 1) / (8 * b.routineLeg()) }

func (b *Bakery) inWorkroomRound(tick int64) bool {
	return (tick-1)%(8*b.routineLeg()) >= 6*b.routineLeg()
}
