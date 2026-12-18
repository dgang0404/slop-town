// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestHumourAnswers(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	a, z := b.playerID(), b.TownsfolkID(1)
	got := map[string]bool{}
	for i := int64(1); i <= 100; i++ {
		b.now = i
		x := b.tellJoke(a, z, b.socialChoice(a, z, "tease", "joke")).payload.Dialogue
		if x.Reply == "" || x.Gesture == "" {
			t.Fatal(x)
		}
		got[x.Delivery] = true
	}
	if !got["laugh"] || !got["sting"] {
		t.Fatal(got)
	}
}
