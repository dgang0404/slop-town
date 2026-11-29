// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// readiness is how ready someone is to speak in a group right now: their
// confidence moved by how they feel (group-talk-feelings.md §2). Being weighed
// down by a heavy answer lowers it by one step. Relief leaves it as it is.
// Before readinessVersion, and for anyone without a confidence level, it is
// just the confidence.
func (b *Bakery) readiness(id string) int {
	person := b.Entities[id]
	if b.ContentVersion < readinessVersion || person.Confidence == 0 {
		return person.Confidence
	}
	return min(max(person.Confidence+b.feelingShift(person), 1), maxConfidence)
}

// feelingShift sums the person's current feelings, scaled by intensity. Only
// weighed down exists so far, at one step.
func (b *Bakery) feelingShift(person SpatialEntity) int {
	shift := 0
	if person.Occupied {
		shift--
	}
	return shift
}
