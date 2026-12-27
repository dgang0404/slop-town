// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

func TestFuneralOffice(t *testing.T) {
	content, err := ComposeContent([]Pack{mysteryPack()})
	if err != nil {
		t.Fatal(err)
	}
	c, err := fullTown(TownSetup{Town: TownLarge, Content: content}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	z, h := b.publicPlace("undertaker"), b.publicPlace("hospital")
	if z == nil || h == nil || z.Worker == "" || !restores(t, b, c) {
		t.Fatal("missing funeral staff or save")
	}
	m := b.Mystery
	if m == nil {
		t.Fatal("no mystery")
	}
	p := b.playerID()
	e := b.Entities[p]
	e.Placement.Cell = z.Entry
	b.Entities[p] = e
	if len(b.funeralOptions(p)) > 0 {
		t.Fatal("early news")
	}
	m.Done = true
	x := b.Entities[m.Victim]
	x.Dead = true
	x.Placement.Cell = z.Entry
	b.Entities[m.Victim] = x
	b.findBody(tickAt(2, 9*60))
	b.findBody(tickAt(3, 9*60))
	if !b.Mystery.Found {
		t.Fatal("no discovery")
	}
	b.Mystery.LaidOut = tickAt(3, 10*60)
	b.Mystery.FuneralTick = b.funeralTickFor(b.Mystery.Passing, b.Mystery.LaidOut)
	scheduled := b.Mystery.FuneralTick
	for _, worker := range []*Business{h, z} {
		id := worker.Worker
		for day := int64(3); day < 3+weekLength; day++ {
			b.now = tickAt(day, 12*60)
			if !b.offWork(id, day) {
				break
			}
		}
		w := b.Entities[id]
		w.Asleep = false
		w.Placement.Cell = worker.Entry
		b.Entities[id] = w
		cmd := "certify"
		if worker == z {
			cmd = "prepare"
		}
		r, f := b.funeralAction(id, cmd)
		if f != nil {
			t.Fatal(id, cmd, f)
		}
		b.Entities[id] = b.finishFuneralRequest(Event{Kind: r.kind, ActorID: id, Payload: r.payload})
	}
	b.now = b.Mystery.LaidOut
	r, f := b.funeralAction(p, "details")
	if f != nil || !strings.Contains(r.message, hourWords(b.ClockMinute(scheduled)/60)) || b.Mystery.FuneralTick != scheduled {
		t.Fatal(r.message, f)
	}
	r, f = b.funeralAction(p, "sign")
	if f != nil {
		t.Fatal(f)
	}
	b.Entities[p] = b.finishFuneralRequest(Event{Kind: r.kind, ActorID: p, Payload: r.payload})
	if slices.Contains(b.funeralOptions(p), "sign") {
		t.Fatal("signed twice")
	}
	if b.Mystery.PreparedBy != z.Worker || b.Mystery.Certifier != h.Worker {
		t.Fatal("wrong staff")
	}
	if other := townWith(t, 42, TownLarge, 0, -1, nil).town.publicPlace("undertaker"); other != nil {
		t.Fatal("undertaker without funerals")
	}
}
