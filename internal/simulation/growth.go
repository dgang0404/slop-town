// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Levels grow by use (group-talk-feelings.md §5, owner decision 11). Speaking
// up for a group while introverted earns experience toward outgoing; gardening
// with nobody else around earns experience toward introverted. Enough moves the
// level one step, and each step further from the middle takes more. Nothing
// announces it.
const (
	answeredUp    = 3  // Speaking up with something to say counts more...
	admittedUp    = 2  // ...than speaking up to say nothing comes to mind.
	aloneInGarden = -2 // Watering or harvesting with nobody else in view.
)

// stepCost is the experience needed to move from level to level+dir.
func stepCost(level, dir int) int {
	to := level + dir
	if to > middleConfidence {
		return 6 * (1 + to - middleConfidence)
	}
	return 6 * (1 + middleConfidence - to)
}

// spokeUp is the experience for replying to a group while introverted.
func (b *Bakery) spokeUp(id string, circle []string, answered bool) int {
	if b.ContentVersion < growthVersion || b.Entities[id].Confidence == 0 || b.readinessIn(id, circle) > introvertedLevel {
		return 0
	}
	if answered {
		return answeredUp
	}
	return admittedUp
}

// breaksSilence is whether the readiest introvert at a quiet table speaks up
// anyway to say nothing comes to mind. The chance is their readiness out of ten.
func (b *Bakery) breaksSilence(id string, circle []string) bool {
	if b.ContentVersion < growthVersion {
		return false
	}
	return int(seededSample(b.Seed, "break-silence/"+id, uint64(b.now))%maxConfidence) < b.readinessIn(id, circle)
}

// lean adds experience and moves the level when it is enough.
func (b *Bakery) lean(id string, points int) {
	e := b.Entities[id]
	if b.ContentVersion < growthVersion || e.Kind != Actor || e.Confidence == 0 || points == 0 {
		return
	}
	e.Leaning += points
	for e.Leaning > 0 && e.Confidence < maxConfidence && e.Leaning >= stepCost(e.Confidence, 1) {
		e.Leaning -= stepCost(e.Confidence, 1)
		e.Confidence, e.Grown = e.Confidence+1, e.Grown+1
	}
	for e.Leaning < 0 && e.Confidence > 1 && -e.Leaning >= stepCost(e.Confidence, -1) {
		e.Leaning += stepCost(e.Confidence, -1)
		e.Confidence, e.Grown = e.Confidence-1, e.Grown-1
	}
	// At either end of the scale, experience toward it stops adding up.
	if e.Confidence == maxConfidence {
		e.Leaning = min(e.Leaning, 0)
	}
	if e.Confidence == 1 {
		e.Leaning = max(e.Leaning, 0)
	}
	b.Entities[id] = e
}

// advanceGrowth applies this turn's experience.
func (b *Bakery) advanceGrowth(events []Event) {
	if b.ContentVersion < growthVersion {
		return
	}
	for _, e := range events {
		switch e.Kind {
		case "actors_conversed":
			b.lean(e.Payload.Target, e.Payload.Dialogue.SpokeUp)
		case "plant_watered", "plant_harvested":
			if b.aloneAt(e.Scope, e.ActorID) {
				b.lean(e.ActorID, aloneInGarden)
			}
		}
	}
}

// aloneAt reports whether nobody else is in the actor's view.
func (b *Bakery) aloneAt(scope Scope, id string) bool {
	view, err := b.Observe(scope, id)
	if err != nil {
		return false
	}
	for other, e := range b.Entities {
		if other != id && e.Kind == Actor && view.hasTarget(other) {
			return false
		}
	}
	return true
}

// validateGrowth checks the experience against the level and where it started.
func (b *Bakery) validateGrowth(id string, e SpatialEntity, start int) error {
	if e.Leaning == 0 && e.Grown == 0 {
		return nil
	}
	if b.ContentVersion < growthVersion || e.Kind != Actor || e.Confidence == 0 || start+e.Grown != e.Confidence {
		return fmt.Errorf("invalid growth for %q", id)
	}
	if (e.Leaning > 0 && (e.Confidence == maxConfidence || e.Leaning >= stepCost(e.Confidence, 1))) ||
		(e.Leaning < 0 && (e.Confidence == 1 || -e.Leaning >= stepCost(e.Confidence, -1))) {
		return fmt.Errorf("invalid growth for %q", id)
	}
	return nil
}
