// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"testing"
)

// A ward round can be played as carrying's game; a neat round takes a little
// off every stay, a muddled one nothing (ward_round.go). A long way round
// gives a low die, which a skilled nurse may still make neat.
func TestWardRound(t *testing.T) {
	for _, play := range []string{"well", "badly"} {
		c, err := fullTown(TownSetup{Town: TownLarge, StartingJob: -1}).NewCoordinator(Scope{"town", "main"}, 42)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		z := b.publicPlace("hospital")
		for day := int64(1); day <= weekLength; day++ {
			b.now = tickAt(day, 10*60)
			if b.serviceShift(z.Worker) == z {
				break
			}
		}
		spare := b.spareGrownUps("ward round")
		var patients []string
		for _, i := range spare[:2] {
			p := b.TownsfolkID(i)
			e := b.Entities[p]
			e.Asleep, e.Hungry = false, true
			e.Placement.Cell = z.Entry
			b.Entities[p] = e
			b.admit(p, b.now)
			patients = append(patients, p)
		}
		nurse := z.Worker
		w := b.Entities[nurse]
		w.Asleep = false
		w.ToiletBy, w.ToiletWorse = 0, 0
		w.Placement.Cell = z.Entry
		b.Entities[nurse] = w
		if !slices.Contains(b.careOptions(nurse), "round game") {
			t.Fatal("no round offered:", b.careOptions(nurse))
		}
		r, f := b.careAction(nurse, "round game")
		if f != nil || r.kind != "actor_waited" {
			t.Fatal("the round didn't start", f, r.kind)
		}
		t.Log(r.message)
		b.Entities[nurse] = r.entity
		for i := 0; i < 20 && r.kind == "actor_waited"; i++ {
			q := b.Entities[nurse].Choice
			g := q.Game
			move := ""
			if play == "well" {
				best, want := b.jobBestRoute(nurse, q), -1
				var try func(order []int) bool
				try = func(order []int) bool {
					if len(order) == g.Spots {
						if b.jobRoute(nurse, q, order) == best {
							want = order[len(g.Places)]
							return true
						}
						return false
					}
					for i := 0; i < g.Spots; i++ {
						if !slices.Contains(order, i) && try(append(append([]int{}, order...), i)) {
							return true
						}
					}
					return false
				}
				try(append([]int{}, g.Places...))
				move = fmt.Sprint(want + 1)
			} else { // The longest way: the farthest bed each time.
				far, pick := -1, 0
				at := jobPoint{}
				stops := b.jobStops(nurse, q)
				if n := len(g.Places); n > 0 {
					at = stops[g.Places[n-1]]
				}
				for i := 0; i < g.Spots; i++ {
					if d := jobDistance(at, stops[i]); !slices.Contains(g.Places, i) && d > far {
						far, pick = d, i
					}
				}
				move = fmt.Sprint(pick + 1)
			}
			r, f = b.careAction(nurse, move)
			if f != nil {
				t.Fatal(f)
			}
			b.Entities[nurse] = r.entity
		}
		if r.kind != "ward_round" {
			t.Fatal(play, "the round never ended:", r.kind)
		}
		before := b.Entities[patients[0]].WardUntil
		b.finishCare(Event{ActorID: nurse, Tick: b.now, Kind: r.kind, Payload: r.payload})
		after := b.Entities[patients[0]].WardUntil
		neat := r.payload.Verdict == "neat"
		if play == "well" && (r.payload.Die != 20 || !neat) || play == "badly" && r.payload.Die > 12 || neat != (after < before) {
			t.Fatal(play, "die", r.payload.Die, "stay", before, after, r.message)
		}
		if slices.Contains(b.careOptions(nurse), "round") {
			t.Fatal("a second round straight after")
		}
		t.Log(play, r.payload.Die, r.message)
	}
}
