// SPDX-License-Identifier: GPL-3.0-or-later
package catalog

// Bug is an ordinary creature a town may have (docs/plans/bug-collecting.md).
type Bug struct {
	ID, Kind, Name string
	Place          string // planter, field, wall or wild (beside the trail out of town).
	Time           string // day, dusk or night.
	Seasons        string // The seasons it's about in, by name, space-separated.
	Rarity         int    // 1 common, 2 uncommon, 3 rare.
	Wet            bool   // About in the rain.
}
