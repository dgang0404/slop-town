// SPDX-License-Identifier: GPL-3.0-or-later
package main

import "testing"

// retiredWithTheCorner marks a script that walks through the corner room:
// its painted door, crate, spoon and cupboard. The workplace has its own
// floor now (internal/simulation/workplace_floor.go); these go with the
// corner in part 5 (docs/plans/full-town-cleanup.md, step 3).
func retiredWithTheCorner(t *testing.T) {
	t.Helper()
	t.Skip("the corner room's door, crate and spoon: retired with them in part 5 (full-town-cleanup.md, step 3)")
}
