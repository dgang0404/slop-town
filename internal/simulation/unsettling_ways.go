// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Embarrassment and irritation differ by person (docs/plans/depth.md, feelings
// audit). Nerves and warmth, with a seeded lean drawn once per person, decide
// whether a trigger lands, how many steps it brings and how long each lasts.
// The same rules apply to the player and residents:
//   - Embarrassment. A calm person shrugs off half of what would embarrass
//     them. Half of the nervous flush two steps at once, as do a few others.
//   - Irritation. A warm person lets half of it go. Half of the prickly
//     bristle two steps at once, as do a few others.
//   - Length. Each person's steps last 80 to 120 per cent of the length
//     their nerves and mood give.
const unsettlingWaysVersion = 196

// embarrassSteps is how many steps of embarrassment this trigger brings.
func (b *Town) embarrassSteps(id string, seq uint64) int {
	if b.ContentVersion < unsettlingWaysVersion {
		return 1
	}
	e := b.Entities[id]
	calm := e.Nerves > 0 && e.Nerves <= calmLevel
	if calm && seededSample(b.Seed, "embarrass-shrug/"+id, seq)%2 == 0 {
		return 0
	}
	inFour := uint64(1)
	switch {
	case e.Nerves >= focusedLevel:
		inFour = 2
	case calm:
		inFour = 0
	}
	if seededSample(b.Seed, "embarrass-strength/"+id, 0)%4 < inFour {
		return 2
	}
	return 1
}

// irritateSteps is how many steps of irritation this trigger brings.
func (b *Town) irritateSteps(id string, seq uint64) int {
	if b.ContentVersion < unsettlingWaysVersion {
		return 1
	}
	if b.warm(id) && seededSample(b.Seed, "irritate-let-go/"+id, seq)%2 == 0 {
		return 0
	}
	inFour := uint64(1)
	switch {
	case b.prickly(id):
		inFour = 2
	case b.warm(id):
		inFour = 0
	}
	if seededSample(b.Seed, "irritate-strength/"+id, 0)%4 < inFour {
		return 2
	}
	return 1
}

// unsettledLean stretches or shortens a step of embarrassment or irritation
// for this person, from 80 to 120 per cent.
func (b *Town) unsettledLean(id string, step int) int {
	if b.ContentVersion < unsettlingWaysVersion || id == "" {
		return step
	}
	lean := 80 + int(seededSample(b.Seed, "unsettled-pace/"+id, 0)%41)
	return max(1, step*lean/100)
}

// mostUnsettledStep is the longest a leaned step could be, for validation.
func (b *Town) mostUnsettledStep(step int) int {
	if b.ContentVersion < unsettlingWaysVersion {
		return step
	}
	return step * 120 / 100
}

// irritate adds steps of irritation and says how it changed.
func (b *Town) irritate(p *SpatialEntity, id string, steps int) FeltChange {
	if steps <= 0 {
		return ""
	}
	felt := FeltIrritated
	if p.Irritated > 0 {
		felt = FeltMoreIrritated
	}
	p.Irritated, p.IrritatedFade = min(p.Irritated+steps, maxFeeling), b.irritatedStepOf(id, *p)
	return felt
}

// embarrass adds steps of embarrassment and says how it changed.
func (b *Town) embarrass(p *SpatialEntity, id string, steps int) FeltChange {
	var felt FeltChange
	for range steps {
		felt = feel(&p.Embarrassed, &p.EmbarrassedFade, &p.Pleased, &p.PleasedFade, b.embarrassedStepOf(id, *p), FeltEmbarrassed, FeltMoreEmbarrassed, FeltDimmed)
	}
	return felt
}

func (b *Town) embarrassedStepOf(id string, e SpatialEntity) int {
	return b.unsettledLean(id, b.embarrassedStepFor(e))
}

func (b *Town) irritatedStepOf(id string, e SpatialEntity) int {
	return b.unsettledLean(id, b.irritatedStepFor(e))
}
