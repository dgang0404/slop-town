// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// A few pieces come in each week, the shelf doesn't grow for ever, and whoever's been
// in to see them talks of them.
func TestNewMusicEachWeek(t *testing.T) {
	t.Parallel()
	c := townWithSongs(t, "present-day")
	b := c.town
	bz := b.musicShop()
	if bz == nil || len(b.everyPiece()) != 40 || b.everyPiece()[3] != someSongs(40)[3] {
		t.Fatal("no shop, or the pieces aren't as they were", bz, len(b.everyPiece()))
	}
	for week := int64(1); week <= 12; week++ {
		b.newMusicIn(bz, week*weekLength)
		if err := b.validMusicOrders(); err != nil {
			t.Fatal(err)
		}
		if len(b.Scores) > scoresKept || len(b.Records) > recordsKept {
			t.Fatal("too much on the shelf:", len(b.Scores), len(b.Records))
		}
		if week == 1 && len(b.Music.New) < newMusicWeekly.least {
			t.Fatal("new in the first week:", len(b.Music.New))
		}
	}
	for _, s := range b.Scores {
		if b.priceOf(bz, scoreOf+s.Title, 90) <= 0 {
			t.Error(s.Title, "has no price")
		}
	}
	// Somebody who plays has seen one, and says so to somebody.
	b.now = 12*weekLength*minutesPerDay + 60
	b.Music.New = []NewMusic{{Song: b.Scores[0], Day: 12 * weekLength}}
	for _, id := range b.idsOfKind(Actor) {
		if len(b.instrumentsOf(id)) == 0 {
			continue
		}
		b.Music.New[0].Seen = nil
		for n := range 40 {
			if kind, _ := b.musicThread(id, strings.Repeat("x", n)); kind != "" {
				t.Fatal("talks of what they haven't seen")
			}
		}
		b.Music.New[0].Seen = []string{id}
		for n := range 40 {
			key := strings.Repeat("x", n)
			if kind, keep := b.musicThread(id, key); kind != "" {
				line := b.threadLine(kind, "open", key, keep)
				t.Log(line)
				if strings.ContainsAny(line, "{}~") || line == "" {
					t.Fatal(line)
				}
				return
			}
		}
		t.Fatal(id, "never mentions it")
	}
	t.Fatal("nobody plays anything")
}

// Any piece can be ordered: paid for in the shop, it comes in a few days, there's a
// note, and it's handed over at the counter.
func TestOrderingMusic(t *testing.T) {
	t.Parallel()
	c := townWithSongs(t, "present-day")
	b := c.town
	bz, me := b.musicShop(), b.playerID()
	b.now = 11 * 60
	place := func(id string) {
		e := b.Entities[id]
		e.Placement, e.Asleep, e.HeldUntil, e.PausedUntil, e.BusyUntil = Placement{Cell: bz.Entry}, false, 0, 0, 0
		b.Entities[id] = e
	}
	if _, failure := b.planOrder(me, b.Entities[me], "anything", false); failure == nil {
		t.Fatal("ordered from the wrong place")
	} else {
		t.Log(failure.message)
	}
	place(me)
	for _, id := range b.idsOfKind(Actor) {
		if b.employedAt(bz, id) {
			place(id)
		}
	}
	if !b.staffedNow(bz) {
		t.Skip("nobody serves then")
	}
	e := b.Entities[me]
	e.Money = 1000 * b.coin()
	b.Entities[me] = e
	for _, record := range []bool{false, true} {
		var song Song
		for _, s := range b.everyPiece() {
			if _, have := b.pieceIn(me, s.ID, record); !have && s.For != "" && len(b.stockOf(bz)[b.wareFor(s, record)]) == 0 {
				song = s
			}
		}
		had := b.Entities[me].Money
		effect, failure := b.planOrder(me, b.Entities[me], song.Title, record)
		if failure != nil {
			t.Fatal(failure.message)
		}
		t.Log(effect.message)
		b.orderMade(Event{Tick: b.now, Kind: effect.kind, ActorID: me, Payload: effect.payload})
		if b.Entities[me].Money != had-effect.payload.Delta || len(b.Music.Orders) != 1 {
			t.Fatal(b.Entities[me].Money, had, b.Music.Orders)
		}
		b.now = b.now/minutesPerDay*minutesPerDay + 660
		if _, failure := b.planOrder(me, b.Entities[me], song.Title, record); failure == nil {
			t.Fatal("ordered twice")
		}
		b.newMusicRounds(b.now)
		if _, have := b.pieceIn(me, song.ID, record); have {
			t.Fatal("it came at once")
		}
		day := b.Music.Orders[0].Day
		if d := day - townDay(b.now); d < 2 || d > 5 {
			t.Fatal("days:", d)
		}
		b.now = day*minutesPerDay + arrivesAt - b.ClockMinute(0)
		if b.ClockMinute(b.now) != arrivesAt {
			t.Fatal(b.ClockMinute(b.now))
		}
		out := b.Entities[me]
		out.Placement = Placement{Cell: b.Home.Outside}
		b.Entities[me] = out
		b.newMusicRounds(b.now)
		if len(b.Music.Orders) != 1 || !b.Music.Orders[0].Told {
			t.Fatal("no note", b.Music.Orders)
		}
		place(me)
		b.now += 180 // Open by now.
		b.newMusicRounds(b.now)
		if _, have := b.pieceIn(me, song.ID, record); !have || len(b.Music.Orders) != 0 {
			t.Fatal("never handed over")
		}
		for _, verdict := range []string{musicOrderIn, musicOrderGot} {
			payload := effect.payload
			payload.Verdict = verdict
			line := b.musicOrderLine(me, Event{Kind: musicOrdered, ActorID: me, Payload: payload})
			t.Log(line)
			if line == "" || strings.ContainsAny(line, "{}") {
				t.Fatal(line)
			}
		}
	}
	if pieces, _, _ := b.MusicToOrder(Scene{Observation: Observation{ObserverID: me}}); len(pieces) == 0 || slices.ContainsFunc(pieces, func(p PieceToOrder) bool { return p.Price == "" }) {
		t.Error("nothing to order", len(pieces))
	}
}
