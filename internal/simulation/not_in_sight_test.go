// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestNamingWhatIsOutOfSight(t *testing.T) {
	b := &Town{ContentVersion: notInSightVersion}
	if got := b.NotInSightMessage(); got != "You can't see that from here." {
		t.Fatalf("out of sight: %q", got)
	}
	b.ContentVersion = notInSightVersion - 1
	if got := b.NotInSightMessage(); got != "You can't reach that target." {
		t.Fatalf("older save changed wording: %q", got)
	}
}
