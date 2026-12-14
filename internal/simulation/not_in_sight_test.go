// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestNamingWhatIsOutOfSight(t *testing.T) {
	t.Parallel()
	b := &Town{ContentVersion: latestContentVersion}
	if got := b.NotInSightMessage(); got != "You can't see that from here." {
		t.Fatalf("out of sight: %q", got)
	}

}
