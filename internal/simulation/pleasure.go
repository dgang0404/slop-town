// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Pleasure differs by person (docs/plans/depth.md, feelings audit item 3).
// Warm people carry it longer; prickly people sometimes shrug off thanks.
// Reaching a goal lifts each person by their nature and the seed. The same
// rules apply to the player and residents, without using a random stream.
const pleasureVersion = 111

func (b *Bakery) pleasedStepFor(id string) int {
	step := b.pleasedStep()
	if b.ContentVersion < pleasureVersion {
		return step
	}
	pace := 100
	switch {
	case b.warm(id):
		pace = 150
	case b.prickly(id):
		pace = 70
	}
	lean := 80 + int(seededSample(b.Seed, "pleasure-pace/"+id, 0)%41)
	return max(1, step*pace/100*lean/100)
}

// A feeling can outlast a change in warmth, so validation allows the longest
// pace it could have been given rather than only the person's current pace.
func (b *Bakery) mostPleasedStep() int {
	if b.ContentVersion < pleasureVersion {
		return b.pleasedStep()
	}
	return max(1, b.pleasedStep()*180/100)
}

func (b *Bakery) thanksPleases(e Event) bool {
	return b.ContentVersion < pleasureVersion || !b.prickly(e.ActorID) ||
		seededSample(b.Seed, "pleasure-thanks/"+e.ActorID, e.Sequence)%2 == 0
}

func (b *Bakery) goalJoyFor(id string) int {
	if b.ContentVersion < pleasureVersion {
		return goalJoy
	}
	// Reaching a goal is always enough to keep as a memory. Warmth leans
	// the lift toward three steps, but even equally warm people differ.
	inFour := uint64(2)
	switch {
	case b.warm(id):
		inFour = 3
	case b.prickly(id):
		inFour = 1
	}
	if seededSample(b.Seed, "pleasure-goal/"+id, 0)%4 < inFour {
		return 3
	}
	return 2
}

// PleasureOf describes a character's pleasure for developer tools only.
// Zeros mean this town predates per-person pleasure.
func (b *Bakery) PleasureOf(id string) (pace, goal int) {
	if b.ContentVersion < pleasureVersion {
		return 0, 0
	}
	return b.pleasedStepFor(id), b.goalJoyFor(id)
}
