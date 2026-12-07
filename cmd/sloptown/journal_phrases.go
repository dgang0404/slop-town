// SPDX-License-Identifier: GPL-3.0-or-later
package main

import "github.com/dgang0404/slop-town/internal/simulation"

func rememberedObservation(sight simulation.JournalObservation, town *simulation.Town) string {
	return simulation.JournalObservationPhrase(town, sight.Kind, sight.Text)
}

func rememberedSighting(sight simulation.Discovery, lastSeen bool, town *simulation.Town) string {
	return simulation.JournalSightingLine(town, sight, lastSeen)
}
