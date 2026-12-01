// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// measureCeiling lets a developer tool make custom towns bigger than the
// players' limit, to measure what bigger towns cost (docs/plans/procedural-towns.md,
// step 4). Zero keeps the limit.
var measureCeiling int

// MeasureBeyondLimit lets developer tools make custom towns of up to n
// residents in this process, for measuring. It returns a function that puts
// the players' limit back. Not for play: towns over the limit are rejected
// by any process that hasn't raised it.
func MeasureBeyondLimit(n int) (restore func()) {
	old := measureCeiling
	measureCeiling = n
	return func() { measureCeiling = old }
}
