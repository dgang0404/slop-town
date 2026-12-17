// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

func TestOpeningTheTableFollowsOutgoing(t *testing.T) {
	t.Parallel()
	outgoing, introvert := 0, 0
	for tick := int64(1); tick <= 2000; tick++ {
		if opensTable(42, uint64(tick), 9, 1) {
			outgoing++
		}
		if opensTable(42, uint64(tick), 1, 9) {
			introvert++
		}
	}
	// About nine in ten and one in ten.
	if outgoing < 1700 || introvert > 300 {
		t.Fatal(outgoing, introvert)
	}
}
