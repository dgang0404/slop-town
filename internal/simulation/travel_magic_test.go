// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

func TestEverydayPowers(t *testing.T) {
	pack := brawlPack(t)
	pack.Themes = append(pack.Themes, ThemeMagic)
	counts := map[string]int{}
	for _, seed := range []int64{42, 1, 5} {
		c := townWith(t, seed, TownTown, 0, -1, pack)
		for i := 0; i < 720; i++ {
			start := len(c.events)
			c.Submit(player, spatialProposal(c, fmt.Sprint("morning-", i), ActionWait, ActionArgs{}))
			for _, ev := range c.events[start:] {
				if ev.Kind == "magic_power" && ev.ActorID != player && len(c.town.Fights) == 0 && len(c.town.Reactions) == 0 {
					counts[ev.Payload.Body]++
				}
			}
			if counts[kindFire] > 0 && counts[kindGas] > 0 && counts[kindElectric] > 0 {
				t.Log(seed, i+1, counts)
				return
			}
		}
	}
	t.Fatal(counts)
}
