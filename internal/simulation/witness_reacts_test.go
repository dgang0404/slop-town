// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

// fondOf gives id a starting affection for toward, as if earned earlier.
func fondOf(c *Coordinator, id, toward string, level int) {
	e := c.town.Entities[id]
	e.Affection = map[string]int{toward: level}
	e.AffectionFade = c.town.renewed(nil, e.Affection, toward, c.town.affectionStep())
	c.town.Entities[id] = e
}

// rumorDayFond is rumorDay with one person already fond of another.
func rumorDayFond(t *testing.T, seed int64, id, toward string, level int) *Coordinator {
	t.Helper()
	c := fullFeelingsTown(t, seed)
	fondOf(c, id, toward, level)
	waitUntilTick(t, c, 660)
	return c
}
