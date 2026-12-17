// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

func warmedTo(before, after SpatialEntity, toward string) bool {
	return after.Affection[toward] > before.Affection[toward] || after.HalfWarm[toward] != before.HalfWarm[toward]
}

func slicesHasKindness(notes []NotebookEntry) bool {
	for _, n := range notes {
		if n.Action == SightKindness {
			return true
		}
	}
	return false
}
