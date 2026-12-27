// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "maps"

// Only the keeper's own experience counts. A worker may still attend
// their shift. Refusing a sale never costs anyone their job.
func (b *Town) barred(id string, z *Business, tick int64) bool {
	return z != nil && z.Kind != shelterKind && b.Entities[z.Worker].RefuseUntil[id] > tick
}
func (b *Town) refuseService(event Event) {
	if event.Kind != "actor_attacked" && event.Kind != "item_taken_discreetly" {
		return
	}
	id := event.ActorID
	at := b.Entities[id].Placement.Cell
	z := b.businessAt(at)
	if z == nil || b.notShop(z) || z.Worker == id {
		return
	}
	keeper := b.Entities[z.Worker]
	if !keeper.aware() || keeper.away(event.Tick) || keeper.Placement.Cell.FloorID != z.FloorID {
		return
	}
	if event.Payload.Target != z.Worker {
		view, err := b.sightOf(event.Scope, z.Worker)
		if err != nil || !view.hasTarget(id) {
			return
		}
		if event.Kind == "actor_attacked" {
			if first, _, _ := b.started(at, event.Tick); first != "" && first != id {
				return
			}
		} else if !b.check("counter/notice/"+z.Worker, uint64(event.Tick), b.rangeFor("counter/discretion/"+id, 10, 16), modifier(keeper.Perception), b.BodyModifier(z.Worker, event.Tick)) {
			return
		}
	}
	days := max(1, b.rangeFor("bar/"+z.Worker+"/"+id, 2, weekLength)-modifier(keeper.Warm))
	keeper.RefuseUntil = maps.Clone(keeper.RefuseUntil)
	if keeper.RefuseUntil == nil {
		keeper.RefuseUntil = map[string]int64{}
	}
	keeper.RefuseUntil[id] = event.Tick + int64(days)*minutesPerDay
	b.Entities[z.Worker] = keeper
}
func (b *Town) turnedAway(id string) *actionFailure {
	return &actionFailure{"refused", b.jobLine(id, "refuse", nil)}
}
