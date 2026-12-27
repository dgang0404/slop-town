// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"strings"
	"testing"
)

// TestSwapsOverTheFence: two people who know each other, each with something
// home-grown the other hasn't got, swap; not with a stranger, nor with
// someone who distrusts them (plot_swaps.go).
func TestSwapsOverTheFence(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	b, id, other := c.town, c.town.playerID(), ""
	for _, w := range b.townsfolkIDs() {
		if !b.isChild(w) && !b.knowsForTalk(id, w) {
			other = w
			break
		}
	}
	b.now = tickAt(1, 10*60)
	at := Placement{Cell: b.ownPlotPlace(false).Entry}
	moveTo(b, id, at)
	moveTo(b, other, at)
	crops := b.plotCrops()
	mine, theirs := b.worldPrefix()+"plot-"+url.PathEscape(id)+"-1-1", b.worldPrefix()+"garden-"+url.PathEscape(other)+"-1"
	b.Entities[mine] = SpatialEntity{Kind: Item, Portable: true, Food: true, Name: b.plotBag(crops[0]), Placement: Placement{HolderID: id}}
	b.Entities[theirs] = SpatialEntity{Kind: Item, Portable: true, Food: true, Name: b.plotBag(crops[1]), Placement: Placement{HolderID: other}}
	if moves := b.swapOptions(id); len(moves) != 0 {
		t.Error("swaps with a stranger:", moves)
	}
	friend := b.Entities[other]
	friend.Asleep = false
	friend.Affection = map[string]int{id: 1} // They get on now.
	b.Entities[other] = friend
	moves := b.swapOptions(id)
	if len(moves) != 1 {
		t.Fatal("no swap to make", moves)
	}
	o := b.Entities[other]
	o.Trust = map[string]int{id: -trustedLevel}
	b.Entities[other] = o
	if moves := b.swapOptions(id); len(moves) != 0 {
		t.Error("someone who distrusts them swaps:", moves)
	}
	o.Trust = nil
	b.Entities[other] = o
	effect, fail := b.plotAction(id, strings.ToLower(moves[0]))
	if fail != nil || effect.message == "" || strings.ContainsAny(effect.message, "{}") {
		t.Fatal(fail, effect.message)
	}
	t.Log(moves[0], "|", effect.message)
	if err := b.applySpatial(&Event{Scope: Scope{"town", "main"}, Tick: b.now, Kind: effect.kind, ActorID: id, Payload: effect.payload}, effect, c.clock); err != nil {
		t.Fatal(err)
	}
	if b.Entities[mine].Placement.HolderID != other || b.Entities[theirs].Placement.HolderID != id {
		t.Error("not swapped")
	}
	if moves := b.swapOptions(id); len(moves) != 0 {
		t.Error("only their own growing is swapped:", moves)
	}
}
