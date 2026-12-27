// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// The first blow from hiding, at arm's length and by the attack anybody can
// make, catches people out some of the time: more for deft hands, less
// against sharp eyes. Caught out, it lands more often and does more. It gives
// the hiding place away, and it isn't to be had on somebody fighting you.
func TestABlowFromHiding(t *testing.T) {
	t.Parallel()
	town := townWith(t, 42, TownTown, 0, -1, brawlPack(t)).town
	player, foe := town.playerID(), town.TownsfolkID(1)
	at, cover, next := CellPosition{}, CellPosition{}, CellPosition{}
	found := false
	street := town.FloorID
	for y, row := range town.grid(street) { // Three clear squares in a row.
		for x := 1; x+1 < len(row) && !found; x++ {
			at = CellPosition{FloorID: street, X: x, Y: y}
			cover, next = at, at
			cover.X, next.X = x-1, x+1
			found = town.isFloorCell(at) && town.isFloorCell(cover) && town.isFloorCell(next)
		}
		if found {
			break
		}
	}
	if !found {
		t.Fatal("nowhere to try it")
	}
	crate := town.WorldID + "/test-crate"
	town.Entities[crate] = SpatialEntity{Name: "crate", Kind: Item, ProvidesCover: true, Placement: Placement{Cell: cover}}
	for _, pair := range [][2]string{{player, foe}, {town.TownsfolkID(2), foe}, {foe, player}} {
		b := *town
		id, target := pair[0], pair[1]
		b.Fights = nil
		b.now += 100
		put := func(hidden string, deft, eyes int) {
			for who, cell := range map[string]CellPosition{id: at, target: next} {
				e := b.Entities[who]
				e.Placement, e.Seated, e.Asleep, e.WakeAt, e.HiddenBehind, e.Hurt, e.Fighter = Placement{Cell: cell}, false, false, 0, "", 0, nil
				if who == id {
					e.HiddenBehind, e.Coordination = hidden, deft
				} else {
					e.Perception = eyes
				}
				b.Entities[who] = e
			}
		}
		type tally struct{ caught, harm, missed, blows int }
		harm := func(hidden string, deft, eyes int) (seen, unseen tally) {
			put(hidden, deft, eyes)
			view, err := b.Observe(Scope{b.WorldID, "main"}, id) // The same every time: nobody moves.
			if err != nil {
				t.Fatal(err)
			}
			for range 600 {
				b.now++
				put(hidden, deft, eyes)
				effect, no := b.attack(view, b.Entities[id], target, false)
				if no != nil {
					t.Fatal(no)
				}
				if effect.entity.HiddenBehind != "" {
					t.Fatal("still hidden after striking")
				}
				blow, n := *effect.payload.Blow, &seen
				if blow.Unseen {
					n = &unseen
				}
				n.blows++
				n.harm += int(effect.payload.Delta)
				if blow.How == blowMiss {
					n.missed++
				} else if strings.Contains(effect.message, "never see you coming") != blow.Unseen ||
					strings.Contains(b.blowTold(blow, id, "you", 1, Fighter{Health: 20}), "never see it coming") != blow.Unseen {
					t.Fatal(blow.Unseen, effect.message)
				}
			}
			return
		}
		if _, unseen := harm("", 5, 5); unseen.blows > 0 {
			t.Fatal("unseen, standing in the open")
		}
		seen, unseen := harm(crate, 5, 5)
		_, deft := harm(crate, 9, 2)
		_, clumsy := harm(crate, 2, 9)
		t.Log("caught out in 600:", unseen.blows, "deft against dull eyes", deft.blows, "clumsy against sharp", clumsy.blows,
			"| harm a blow, seen", float64(seen.harm)/float64(seen.blows), "unseen", float64(unseen.harm)/float64(unseen.blows))
		if clumsy.blows >= unseen.blows || unseen.blows >= deft.blows || clumsy.blows == 0 || deft.blows == 600 {
			t.Error("hands and eyes don't count")
		}
		if 2*unseen.harm*seen.blows < 3*seen.harm*unseen.blows || unseen.missed*seen.blows >= seen.missed*unseen.blows {
			t.Error("hiding first buys nothing")
		}
		b.Fights = []Fight{{Tick: b.now - 1, Attacker: target, Victim: id}}
		for range 50 {
			if put(crate, 9, 1); b.unseenBy(id, target) {
				t.Fatal("caught out by the one they're fighting")
			}
		}
	}
}
