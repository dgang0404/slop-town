// SPDX-License-Identifier: GPL-3.0-or-later
package storage_test

import "testing"

// scenario marks a test that plays a town for many turns, or replays a save
// across restarts. go test -short skips these for a quick check while working;
// the full run, go test ./..., keeps every one and is what to run before a
// commit. The rest are quick checks of single rules.
func scenario(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("a long scenario; run without -short")
	}
}
