// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"testing"
)

// The funeral papers can be played as keeping's game; sloppy papers, by
// game or by roll, put the funeral back (undertaker.go).
func TestFuneralPapers(t *testing.T) {
	for _, play := range []string{"well", "badly"} {
		content, err := ComposeContent([]Pack{mysteryPack()})
		if err != nil {
			t.Fatal(err)
		}
		c, err := fullTown(TownSetup{Town: TownLarge, Content: content}).NewCoordinator(Scope{"town", "main"}, 42)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		z := b.publicPlace("undertaker")
		m := b.Mystery
		m.Done = true
		x := b.Entities[m.Victim]
		x.Dead = true
		x.Placement.Cell = z.Entry
		b.Entities[m.Victim] = x
		b.findBody(tickAt(2, 9*60))
		b.findBody(tickAt(3, 9*60))
		b.Mystery.LaidOut = tickAt(3, 10*60)
		b.Mystery.FuneralTick = b.funeralTickFor(b.Mystery.Passing, b.Mystery.LaidOut)
		b.Mystery.Certifier = b.publicPlace("hospital").Worker
		scheduled := b.Mystery.FuneralTick
		id := z.Worker
		for day := int64(3); day < 3+weekLength; day++ {
			b.now = tickAt(day, 12*60)
			if !b.offWork(id, day) {
				break
			}
		}
		w := b.Entities[id]
		w.Asleep = false
		w.Placement.Cell = z.Entry
		b.Entities[id] = w
		if !slices.Contains(b.funeralOptions(id), "prepare game") {
			t.Fatal("no papers game offered:", b.funeralOptions(id))
		}
		r, f := b.funeralAction(id, "prepare game")
		if f != nil || r.kind != "actor_waited" {
			t.Fatal("the game didn't start", f, r.kind)
		}
		t.Log(r.message)
		b.Entities[id] = r.entity
		for i := 0; i < 20 && r.kind == "actor_waited"; i++ {
			q := b.Entities[id].Choice
			move := "1"
			if play == "well" {
				key := jobGameKey(id, q)
				move = fmt.Sprint(b.jobRightHole(key, *q.Game, b.jobItem(key, q.Game.Step)))
			} else if q.Game.Spots > 1 {
				key := jobGameKey(id, q)
				if b.jobRightHole(key, *q.Game, b.jobItem(key, q.Game.Step)) == 1 {
					move = "2"
				}
			}
			if !slices.Contains(b.funeralOptions(id), move) {
				t.Fatal("move not offered:", move, b.funeralOptions(id))
			}
			r, f = b.funeralAction(id, move)
			if f != nil {
				t.Fatal(f)
			}
			b.Entities[id] = r.entity
		}
		if r.kind != "funeral_prepare" {
			t.Fatal(play, "the game never ended:", r.kind)
		}
		b.Entities[id] = b.finishFuneralRequest(Event{Kind: r.kind, ActorID: id, Payload: r.payload})
		late := b.Mystery.FuneralTick - scheduled
		if play == "well" && (r.payload.Die != 20 || late != 0) || play == "badly" && (r.payload.Verdict != "late" || late < 60 || late > 120) {
			t.Fatal(play, "die", r.payload.Die, "put back", late, r.message)
		}
		if b.Mystery.PreparedBy != id || b.Entities[id].Choice.Game != nil {
			t.Fatal("not prepared, or the game left going")
		}
		t.Log(play, r.payload.Die, late, r.message)
	}
}

// Papers done before the funeral is set put it back once it is.
func TestPapersBeforeTheFuneralIsSet(t *testing.T) {
	content, err := ComposeContent([]Pack{mysteryPack()})
	if err != nil {
		t.Fatal(err)
	}
	c, err := fullTown(TownSetup{Town: TownLarge, Content: content}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	b.Mystery.Done, b.Mystery.Found = true, true
	b.Mystery.FuneralTick = 0
	b.Entities[b.publicPlace("undertaker").Worker] = b.finishFuneralRequest(Event{Kind: "funeral_prepare", ActorID: b.publicPlace("undertaker").Worker, Payload: EventPayload{Target: b.Mystery.Victim, Verdict: "late"}})
	if b.Mystery.PutBack < 60 || b.Mystery.FuneralTick != 0 {
		t.Fatal("not held over:", b.Mystery.PutBack)
	}
}
