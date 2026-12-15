// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestQuietTalkIsVersioned(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	if !b.HoldsSceneDuringTalk() {
		t.Fatal("a new town tells scene notes during talk")
	}

}
