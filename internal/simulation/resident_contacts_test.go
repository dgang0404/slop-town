// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

func TestKeepsakeLeavesRoomForAssignedItem(t *testing.T) {
	t.Parallel()
	b := mysteryTown(t, 129).town
	m := b.Mystery
	if b.canCarry(m.Culprit, b.Entities[m.Weapon], false) != nil {
		t.Fatal("the assigned keepsake prevents the resident from fetching their item")
	}
}
