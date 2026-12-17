// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

func talkOvers(t *testing.T, b *Town, player string, ticks int64) (n int) {
	t.Helper()
	view := mustObserve(t, b, player)
	members := b.tableMembers(view)
	for tick := int64(2); tick <= ticks; tick++ {
		b.now = tick
		if _, ok := b.talkedOverAtTable(view, tableQuestions[0], members); ok {
			n++
		}
	}
	b.now = 0
	return n
}
