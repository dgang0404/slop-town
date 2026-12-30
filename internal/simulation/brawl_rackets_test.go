// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// racketTown is a big town with a gang that has a shop to lean on, open, with
// its keeper serving.
func racketTown(t *testing.T) (b *Town, g int, bz *Business) {
	t.Helper()
	b = townWith(t, 7, TownLarge, 0, -1, brawlPack(t)).town
	b.now = tickAt(3, 12*60)
	for g = range b.Gangs {
		for _, floor := range b.patch(g) {
			if bz = b.businessOn(floor); b.openAt(bz, b.now) && bz.Worker != b.playerID() {
				bz.Money = 10000
				withTraits(b, bz.Worker, func(e *SpatialEntity) { e.Placement, e.Asleep, e.Hurt = Placement{Cell: b.counterOf(bz)}, false, 0 })
				if b.atTheCounter(bz) == bz.Worker {
					return b, g, bz
				}
			}
		}
	}
	t.Fatal("no shop to lean on")
	return nil, 0, nil
}

func leans(b *Town, id string, p Proposal) (spatialEffect, *actionFailure) {
	p.Scope = Scope{"town", "main"}
	effect, failure := b.resolveSpatial(id, p)
	if failure == nil {
		b.Entities[effect.entityID] = effect.entity
		b.leaned(Event{Kind: effect.kind, ActorID: id, Tick: b.now, Payload: effect.payload})
	}
	return effect, failure
}

// Each shop pays one gang at most, and never one its own people run with.
func TestAGangsPatch(t *testing.T) {
	t.Parallel()
	b, _, _ := racketTown(t)
	seen := map[string]bool{}
	for g := range b.Gangs {
		for _, floor := range b.patch(g) {
			if seen[floor] || slices.ContainsFunc(staffOf(b.businessOn(floor)), func(id string) bool { return b.gangOf(id) == g }) {
				t.Fatal("wrong shop", floor)
			}
			seen[floor] = true
		}
	}
	if len(seen) == 0 {
		t.Fatal("no shops")
	}
}

// Asked, some pay and some don't, by who's asking; the money's all accounted
// for, once a week; and a no can end in broken stock, once.
func TestLeaningOnAShop(t *testing.T) {
	t.Parallel()
	b, g, bz := racketTown(t)
	id, keeper, floor := b.Gangs[g].Members[0], bz.Worker, bz.FloorID
	withTraits(b, id, func(e *SpatialEntity) { e.Placement, e.Asleep, e.Hurt = Placement{Cell: b.counterOf(bz)}, false, 0 })
	paid := func(strength, fighting int) (n int) {
		withTraits(b, id, func(e *SpatialEntity) { e.Strength, e.Fighting = strength, fighting })
		for i := range 200 {
			b.now = tickAt(3+int64(i/60)*7, 12*60) + int64(i%60) // Always while they're open.
			b.setRacket(floor, Racket{})
			effect, failure := b.planLean(Observation{ObserverID: id}, b.Entities[id], keeper)
			if failure != nil {
				t.Fatal(failure)
			}
			if effect.payload.Body == leanPaid {
				n++
			}
		}
		return n
	}
	hard, soft := paid(10, 10), paid(1, 1)
	t.Log("paid, of 200: hard", hard, "soft", soft)
	if hard <= soft || soft == 0 || hard == 200 {
		t.Fatal(hard, soft)
	}
	if b.putOut(b.businessOn(floor), catalog.Ware{Name: "vase"}, 2); b.canSmash(id) {
		t.Fatal("smashing up a shop nobody asked")
	}
	yes, no := false, false
	for i := int64(0); !yes || !no; i++ {
		b.now = tickAt(3+i/60*7, 12*60) + i%60
		b.setRacket(floor, Racket{})
		till, had, pot := b.businessOn(floor).Money, b.Entities[id].Money, b.Gangs[g].Pot
		effect, failure := leans(b, id, Proposal{Action: ActionLean, Args: ActionArgs{Target: keeper}})
		if failure != nil {
			t.Fatal(failure)
		}
		took := till - b.businessOn(floor).Money
		if got := b.Entities[id].Money - had + b.Gangs[g].Pot - pot; got != took || (took > 0) != (effect.payload.Body == leanPaid) {
			t.Fatal("money astray", took, got)
		}
		if took > 0 {
			yes = true
		} else if !no {
			no = true
			broken := b.breakables(b.businessOn(floor))
			stock := len(b.sortedWares(b.businessOn(floor)))
			if _, failure := leans(b, id, Proposal{Action: ActionSmash}); failure != nil || len(b.sortedWares(b.businessOn(floor))) >= stock || b.businessOn(floor).Racket.Smashed == 0 {
				t.Fatal("not smashed", failure)
			}
			for _, key := range broken {
				if item := b.Entities[key]; !item.Gone || item.ForSale != "" {
					t.Fatal("destroyed stock still for sale", key)
				}
			}
			if b.canSmash(id) {
				t.Fatal("smashed twice")
			}
		}
		if _, failure := leans(b, id, Proposal{Action: ActionLean, Args: ActionArgs{Target: keeper}}); failure == nil {
			t.Fatal("asked twice in a week")
		}
	}
	if err := b.validGangs(); err != nil {
		t.Fatal(err)
	}
	// The rest goes round those at their place that evening.
	pot, total := b.Gangs[g].Pot, int64(0)
	spot := b.businessOn(b.Gangs[g].Turf)
	at := spot.Outside
	if b.turfIndoors(spot.FloorID) {
		at = spot.Entry
	}
	for _, m := range b.Gangs[g].Members {
		withTraits(b, m, func(e *SpatialEntity) { e.Placement, e.Asleep, e.Hurt = Placement{Cell: at}, false, 0 })
		total -= b.Entities[m].Money
	}
	b.shareOut(tickAt(3, tripFrom+30))
	for _, m := range b.Gangs[g].Members {
		total += b.Entities[m].Money
	}
	if pot == 0 || total != pot-b.Gangs[g].Pot || b.Gangs[g].Pot >= int64(len(b.Gangs[g].Members)) {
		t.Fatal("shared", total, "of", pot, "left", b.Gangs[g].Pot)
	}
}

// Serving, the player's asked and answers for themselves; no answer is a no.
func TestThePlayerIsLeanedOn(t *testing.T) {
	t.Parallel()
	b, g, bz := racketTown(t)
	id, player, floor := b.Gangs[g].Members[0], b.playerID(), bz.FloorID
	b.Businesses = slices.Clone(b.Businesses)
	bz = b.businessOn(floor)
	bz.Worker = player
	at := Placement{Cell: b.counterOf(bz)}
	withTraits(b, id, func(e *SpatialEntity) { e.Placement, e.Asleep, e.Hurt = at, false, 0 })
	withTraits(b, player, func(e *SpatialEntity) {
		e.Placement, e.Asleep, e.Hurt, e.Contract = at, false, 0, &Contract{Floor: floor}
	})
	ask := func() {
		b.now++
		b.setRacket(floor, Racket{})
		if _, failure := leans(b, id, Proposal{Action: ActionLean, Args: ActionArgs{Target: player}}); failure != nil {
			t.Fatal(failure)
		}
		if b.Entities[player].Demand == nil || b.racketTold(player, b.now) == "" || b.validRackets() != nil {
			t.Fatal("not asked")
		}
	}
	till := bz.Money
	ask()
	if _, failure := leans(b, player, Proposal{Action: ActionPayUp}); failure != nil || b.businessOn(floor).Money >= till || b.Entities[player].Demand != nil {
		t.Fatal("not paid", failure)
	}
	till = b.businessOn(floor).Money
	ask()
	if _, failure := leans(b, player, Proposal{Action: ActionRefuse}); failure != nil || b.businessOn(floor).Money != till || !b.businessOn(floor).Racket.Refused {
		t.Fatal("not refused", failure)
	}
	ask()
	b.shareOut(b.now + 10)
	if b.Entities[player].Demand != nil || b.businessOn(floor).Money != till || !b.businessOn(floor).Racket.Refused {
		t.Fatal("still waiting")
	}
	if _, failure := leans(b, player, Proposal{Action: ActionPayUp}); failure == nil {
		t.Fatal("paid nobody")
	}
}

// Over a fortnight the gang goes round for itself, a shop at most once a week.
func TestAGangGoesRound(t *testing.T) {
	t.Parallel()
	b, g, bz := racketTown(t)
	floor := bz.FloorID
	b.Gangs = []Gang{b.Gangs[g]}
	b.Gangs[0].Blood = nil
	asked := map[int64]bool{}
	for day := int64(3); day < 17; day++ {
		for _, m := range b.Gangs[0].Members {
			withTraits(b, m, func(e *SpatialEntity) { e.Placement, e.Asleep, e.Hurt = Placement{Cell: b.homeOf(m).Outside}, false, 0 })
		}
		b.now = tickAt(day, 11*60)
		for range 300 {
			b.now++
			for _, m := range b.Gangs[0].Members {
				effect, ok := b.racketTurn(m, b.Entities[m], func(p Proposal) spatialEffect {
					p.Scope = Scope{"town", "main"}
					effect, _ := b.resolveSpatial(m, p)
					return effect
				})
				if !ok || effect.entityID == "" {
					continue
				}
				b.Entities[effect.entityID] = effect.entity
				b.leaned(Event{Kind: effect.kind, ActorID: m, Tick: b.now, Payload: effect.payload})
				if effect.kind == "shop_leaned_on" && effect.payload.Shop == floor {
					if asked[day] {
						t.Fatal("twice in a day")
					}
					asked[day] = true
				}
			}
		}
	}
	t.Log("asked on days", asked)
	if len(asked) == 0 || len(asked) > 2 {
		t.Fatal(asked)
	}
}

func TestRestoreDestroyedShopStock(t *testing.T) {
	c := townWith(t, 7, TownLarge, 0, -1, brawlPack(t))
	b := c.town
	for i := range b.Businesses {
		shop := &b.Businesses[i]
		wares := b.waresOf(shop)
		if len(wares) == 0 {
			continue
		}
		b.putOut(shop, wares[0], 1)
		id := b.sortedWares(shop)[0]
		item := b.Entities[id]
		item.Gone, item.Placement = true, Placement{} // Old attack left ForSale set.
		b.Entities[id] = item
		data, err := b.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		back, err := RestoreTown(data, b.WorldID, c.clock)
		if err != nil {
			t.Fatal(err)
		}
		if got := back.Entities[id]; !got.Gone || got.ForSale != "" {
			t.Fatal("destroyed stock returned", id)
		}
		clean, err := back.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := RestoreTown(clean, b.WorldID, c.clock); err != nil {
			t.Fatal("reopen repaired save", err)
		}
		item.Gone = false
		b.Entities[id] = item
		data, err = b.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		if _, err = RestoreTown(data, b.WorldID, c.clock); err == nil {
			t.Fatal("accepted live stock without a location")
		}
		return
	}
	t.Fatal("no shop")
}
