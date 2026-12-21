// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Someone who sees a bruise on a person they know remarks on it, and later
// asks whether it's healing, told the truth as it is now (look_back.go).
func TestAChangeSeenIsAskedAboutLater(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	folk := b.townsfolkIDs()
	a, z := folk[0], folk[1]
	makeClose(b, a, z)
	e := b.Entities[z]
	e.Hurt = 2
	b.Entities[z] = e
	now, ok := b.lookNowChoice(a, z)
	if !ok || now.Line.Topic != lookNowTopic+"bruised" {
		t.Fatal("a bruise on someone known went unremarked:", now)
	}
	x := b.lookNow(a, z, now).payload.Dialogue
	t.Log(x.Words, " / ", x.Reply)
	if x.Reply == "" || strings.ContainsAny(x.Words+x.Reply, "{_") {
		t.Fatal("no true answer:", x)
	}
	if _, again := b.lookNowChoice(a, z); again {
		t.Fatal("remarked on twice in a day")
	}
	if _, soon := b.lookBackChoice(a, z); soon {
		t.Fatal("asked about it at once")
	}
	b.now += 2 * 60
	e = b.Entities[z]
	e.Hurt = 0 // Healed.
	b.Entities[z] = e
	back, ok := b.lookBackChoice(a, z)
	if !ok {
		t.Fatal("never asked whether it healed")
	}
	y := b.lookBack(a, z, back).payload.Dialogue
	t.Log(y.Words, " / ", y.Reply, " / ", y.ThreadOn)
	if !strings.Contains(b.Phrases[wordListPrefix+"feel_back_better"], y.Reply) || strings.Contains(y.Words, "{") {
		t.Fatal("healed, but didn't say it was better:", y)
	}
	if _, twice := b.lookBackChoice(a, z); twice {
		t.Fatal("asked about it twice")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}
