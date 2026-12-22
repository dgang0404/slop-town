// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestTheTempestFramesAResident(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	b.Difficulty = Easy
	var tempest Play
	for _, p := range b.playList() {
		if p.ID == "the-tempest" {
			tempest = p
		}
	}
	if got := b.playStageTitle(tempest, 0); got != "Home shores" {
		t.Fatal("resident title", got)
	}
}
