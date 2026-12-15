// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strconv"
)

// The first shock (death_hits.go) and a family's way of mourning (grief.go)
// are separate from what hearing of a death does to someone for a while.
const (
	hardened    = "hardened"
	softened    = "softened"
	closedOff   = "closed"
	minLossStep = 12 * 60
	maxLossStep = 36 * 60
)

type lossResponse struct {
	Kind                 string
	Strength, Left, Step int
}

func (b *Town) hasLoss() bool { return b.sized() && b.allows(ThemeDeath) }

func (l lossResponse) level(kind string) int {
	if l.Kind == kind {
		return l.Strength
	}
	return 0
}

// The lean belongs to the person. Another loss while it lasts deepens it.
// Keep their pace at the time of the news, even if their nature changes.
func (b *Town) afterLoss(id string, e SpatialEntity) lossResponse {
	if l := e.Loss; l.Strength > 0 {
		l.Strength = min(l.Strength+1, maxFeeling)
		l.Left = l.Step
		return l
	}
	trait := func(n int) int {
		if n == 0 {
			return traitMiddle
		}
		return n
	}
	warm, out, nerves := trait(e.Warm), trait(e.Outgoing), trait(e.Nerves)
	hard := 1 + 2*(10-warm) + (10 - nerves)
	soft := 1 + 2*warm + out
	closed := 1 + 2*(10-out) + nerves
	draw := int(seededSample(b.Seed, "loss/way/"+id, 0) % uint64(hard+soft+closed))
	kind, weight := closedOff, closed
	switch {
	case draw < hard:
		kind, weight = hardened, hard
	case draw < hard+soft:
		kind, weight = softened, soft
	}
	// A stronger lean lifts the draw by at most one step.
	strength := 1 + (weight+int(seededSample(b.Seed, "loss/strength/"+id, 0)%60))/31
	step := minLossStep + int(seededSample(b.Seed, "loss/pace/"+id, 0)%(maxLossStep-minLossStep+1))
	step = b.nervesStep(e, step)
	return lossResponse{kind, strength, step, step}
}

func (l *lossResponse) fade() {
	fade(&l.Strength, &l.Left, l.Step)
	if l.Strength == 0 {
		*l = lossResponse{}
	}
}

func (b *Town) validLoss(id string, e SpatialEntity) error {
	l := e.Loss
	if l == (lossResponse{}) {
		return nil
	}
	if !b.hasLoss() || e.Kind != Actor || (l.Kind != hardened && l.Kind != softened && l.Kind != closedOff) ||
		l.Strength < 1 || l.Strength > maxFeeling || l.Step < minLossStep/2 || l.Step > maxLossStep*3/2 || l.Left < 1 || l.Left > l.Step {
		return fmt.Errorf("invalid response to loss for %q", id)
	}
	return nil
}

// LossProfile reports the hidden change to developer tools alone.
func (b *Town) LossProfile(id string) string {
	l := b.Entities[id].Loss
	if l.Strength == 0 {
		return ""
	}
	return b.fillPhrase("profile-loss-"+l.Kind, "", map[string]string{
		"strength": strconv.Itoa(l.Strength), "left": strconv.Itoa(l.Left),
	})
}
