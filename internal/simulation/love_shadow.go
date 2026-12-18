// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// A trait that draws someone in can still make living together difficult.
// Positive here means more likely for that moment, never permission.
func leanInfluence(lean int, person, other SpatialEntity, strength int, moment string) int {
	draw, friction := false, false
	switch lean {
	case admiration:
		draw = other.Warm >= traitMiddle
		friction = other.Outgoing > person.Outgoing
	case hardship:
		draw = other.Careful >= traitMiddle
		friction = other.Warm <= traitMiddle
	case control:
		draw = other.Outgoing <= traitMiddle
		friction = other.Careful >= traitMiddle
	case fault:
		draw = other.Careful < person.Careful
		friction = other.Careful <= traitMiddle
	case extremes:
		draw = other.Charm >= traitMiddle
		friction = person.Mood < 0 || person.Irritated > 0
	case flare:
		draw = other.Nerves >= traitMiddle
		friction = person.Irritated > 0 || other.Outgoing >= traitMiddle
	case denial:
		draw = other.Warm > person.Warm
		friction = other.Nerves >= traitMiddle
	}
	if moment == "draw" || flirting(moment) {
		if draw {
			return strength
		}
		return -strength
	}
	if !friction {
		strength = max(1, strength/traitMiddle)
	}
	switch moment {
	case "quarrel":
		return strength
	case "split":
		if lean == control || lean == denial {
			return -strength
		}
		return strength
	case "mend":
		if lean == hardship && draw {
			return strength
		}
		return -strength
	case "outing", "date", "casual", "secret", "time", "propose", "wedding", "move":
		if draw && !friction {
			return strength
		}
		return -strength
	}
	return 0
}
func (b *Town) loveShift(a, z, topic string) int {
	delta := 0
	for i, r := range b.ShadowAt(a, z) {
		if r.Shows {
			delta += leanInfluence(i, b.Entities[a], b.Entities[z], r.Strength, topic)
		}
	}
	return min(maxOutgoing, max(-maxOutgoing, delta))
}
func (b *Town) spokenLean(a, z string) (ShadowReading, bool) {
	var showing []ShadowReading
	for _, r := range b.ShadowAt(a, z) {
		if r.Shows {
			showing = append(showing, r)
		}
	}
	if len(showing) == 0 {
		return ShadowReading{}, false
	}
	return showing[seededSample(b.Seed, "speaking/"+a+"/"+z, uint64(b.now))%uint64(len(showing))], true
}
