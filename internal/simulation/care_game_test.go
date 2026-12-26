// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// Treating a patient can be played as tending's game; how it's played is
// the die of the treatment (care.go, job_games.go).
func TestTreatingIsAGame(t *testing.T) {
	for _, play := range []string{"well", "badly"} {
		c, err := fullTown(TownSetup{Town: TownLarge, StartingJob: -1}).NewCoordinator(Scope{"town", "main"}, 42)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		z := b.publicPlace("hospital")
		p := b.TownsfolkID(b.spareGrownUps("treating game")[0])
		for day := int64(1); day <= weekLength; day++ {
			b.now = tickAt(day, 10*60)
			if b.serviceShift(z.Worker) == z {
				break
			}
		}
		for _, who := range []string{p, z.Worker} {
			e := b.Entities[who]
			e.Asleep = false
			e.ToiletBy, e.ToiletWorse = 0, 0
			e.Placement.Cell = z.Entry
			if who == p {
				e.Hungry = true
			}
			b.Entities[who] = e
		}
		b.admit(p, b.now)
		nurse := z.Worker
		var treat string
		for _, o := range b.careOptions(nurse) {
			if slices.Contains(b.careOptions(nurse), o+" game") {
				treat = o
			}
		}
		if treat == "" {
			t.Fatal("no treatment game offered:", b.careOptions(nurse))
		}
		r, f := b.careAction(nurse, treat+" game")
		if f != nil || r.kind != "actor_waited" {
			t.Fatal("the game didn't start", f, r.kind)
		}
		t.Log(r.message)
		b.Entities[nurse] = r.entity
		if got := b.treatGameOptions(nurse); !slices.Contains(got, "hold") {
			t.Fatal("no moves offered:", got)
		}
		for i := 0; i < 20 && r.kind == "actor_waited"; i++ {
			q := b.Entities[nurse].Choice
			move := "up"
			g, key := q.Game, jobGameKey(nurse, q)
			d, best := b.jobDrift(key, g.Step), 99
			if play == "badly" {
				best = -1
			}
			for _, m := range []string{"up", "down", "hold"} {
				v := map[string]int{"up": jobNudge, "down": -jobNudge, "hold": 0}[m]
				off := abs(g.Level + v + d - jobLine/2)
				if play == "well" && off < best || play == "badly" && off > best { // The best move each time, or the worst.
					best, move = off, m
				}
			}
			r, f = b.careAction(nurse, move)
			if f != nil {
				t.Fatal(f)
			}
			b.Entities[nurse] = r.entity
		}
		if r.kind != "ward_treat" {
			t.Fatal(play, "the game never ended:", r.kind, r.message)
		}
		if play == "well" && r.payload.Die != 20 || play == "badly" && r.payload.Die > 10 {
			t.Fatal(play, "gave die", r.payload.Die)
		}
		before := b.Entities[p].WardUntil
		b.finishCare(Event{ActorID: nurse, Tick: b.now, Kind: r.kind, Payload: r.payload})
		if x := b.Entities[p]; !x.WardTended || x.WardUntil >= before {
			t.Fatal(play, "the treatment had no effect")
		}
		if b.Entities[nurse].Choice.Game != nil || len(b.treatGameOptions(nurse)) != 0 {
			t.Fatal("the game was left going")
		}
		t.Log(play, r.payload.Die, r.message)
	}
}
