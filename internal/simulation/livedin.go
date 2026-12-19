// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// A town that hangs together (owner request, 1 December 2026, after reading
// played towns: “make sure it is coherent”). In a sized town:
//   - The workplace's workers keep each station of their routine for an hour on
//     the minute clock, not a quarter of an hour, so they aren't forever
//     walking between the shopfront and the prep area (resident.go).
//   - News of a death wipes the smile from everyone who hears it, even
//     someone it leaves unmoved (react.go).
//   - Someone whose spirits have hit bottom, as at a death at home, stays in
//     that day rather than going out (outings.go).
//
// Seeded: each draws its own (seeded_number.go).
var (
	livedInLeg = seededNumber{"lived in leg", 45, 75} // Minutes at each station of the workers' routine.
)

// grieving reports whether someone is too low to go out today.
func (b *Town) grieving(id string) bool {
	return b.Entities[id].Mood <= -maxMood
}
