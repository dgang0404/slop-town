// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestCloserPersonInSight(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	const player = "town/player"
	person := workerID(t, b, 1)
	at := b.dutySpot("supplies")
	for _, id := range []string{player, person} {
		moveTo(b, id, Placement{Cell: at})
		withTraits(b, id, func(e *SpatialEntity) { e.Asleep = false; e.Seated = false })
	}
	tick := c.clock.Tick()
	for _, ref := range []string{person, player} {
		near := b.closerAppearance(ref, at, true)
		far := b.closerAppearance(ref, at, false)
		if far == "" || near == far || !strings.HasPrefix(near, far+" ") || strings.ContainsAny(near, "{}") {
			t.Fatal(ref, far, near)
		}
		wear := strings.TrimPrefix(near, far+" ")
		withTraits(b, ref, func(e *SpatialEntity) { e.Seated = true })
		b.now++
		if seated := b.closerAppearance(ref, at, true); strings.HasPrefix(seated, far) || !strings.HasSuffix(seated, wear) {
			t.Fatal(near, seated)
		}
		b.now = tick
		withTraits(b, ref, func(e *SpatialEntity) { e.Seated = false })
	}
	near := b.closerAppearance(person, at, true)
	v := mustObserve(t, b, player)
	if !v.hasTarget(person) || c.clock.Tick() != tick {
		t.Fatal("free look")
	}
	result := c.Submit(player, spatialProposal(c, "closer", ActionExamine, ActionArgs{Target: person}))
	b = c.town
	if result.Status != "accepted" || !strings.Contains(result.Message, near) || c.clock.Tick() != tick+1 {
		t.Fatal(result.Message, near, c.clock.Tick())
	}
	withTraits(b, person, func(e *SpatialEntity) { e.Asleep = true })
	if s := b.closerAppearance(person, at, true); s != "" {
		t.Fatal(s)
	}
}

func TestCloserDoorInSight(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	for id, e := range b.Entities {
		if e.Kind != Door || b.dimAt(e.Placement.Cell) {
			continue
		}
		at := e.Placement.Cell
		far := b.closerAppearance(id, at, false)
		near := b.closerAppearance(id, at, true)
		if far == "" || near == far || !strings.HasPrefix(near, far+" ") {
			t.Fatal(far, near)
		}
		withTraits(b, id, func(d *SpatialEntity) { d.Open = !d.Open })
		if other := b.closerAppearance(id, at, true); other == near || !strings.HasPrefix(other, far+" ") {
			t.Fatal(near, other)
		}
		b.now = tickAt(2, 0)
		if night := b.closerAppearance(id, at, true); night == far || night == "" || night != b.closerAppearance(id, at, false) {
			t.Fatal(far, night)
		}
		return
	}
	t.Fatal("missing door")
}
