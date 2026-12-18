// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestJobsCounter(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	for i := range b.Businesses {
		z := &b.Businesses[i]
		if b.notShop(z) {
			continue
		}
		id := z.Worker
		e := b.Entities[id]
		e.Asleep = false
		e.Placement.Cell = z.Entry
		b.Entities[id] = e
		if !b.serves(z, id, 1) {
			t.Fatal("no service")
		}
		b.pause(id, &e, ActionToilet, 1)
		b.Entities[id] = e
		if b.serves(z, id, 2) || !b.serves(z, id, 3) {
			t.Fatal("break coverage")
		}
		return
	}
	t.Fatal("no shop")
}
