// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// Music given is theirs, lent it's yours still, and it comes home: remembered, or
// asked for, or left on the mat.
func TestLendingMusic(t *testing.T) {
	t.Parallel()
	c := townWithDuets(t)
	b := c.town
	atHomeAwake(t, c)
	var friend string
	for _, id := range b.sortedActors() {
		if b.isTownsfolk(id) && !b.isChild(id) && b.homeOf(id) != nil && b.homeOf(id) != b.Home {
			friend = id
			break
		}
	}
	beside := func() {
		withTraits(b, friend, func(e *SpatialEntity) {
			e.Asleep, e.BusyWith, e.BusyUntil, e.PlayDate = false, "", 0, nil
			e.Placement, e.Affection, e.Trust = b.Entities[player].Placement, map[string]int{player: maxAffection}, map[string]int{player: 2}
		})
	}
	n := 0
	say := func(args ActionArgs) Result {
		n++
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("music", n), ActionMusic, args))
		b = c.town
		b.now = c.clock.Tick()
		return r
	}
	beside()
	piece := b.Entities[player].Sheets[0]
	r := say(ActionArgs{Target: friend, Body: piece.ID, Stream: musicLend})
	t.Log(r.Message)
	if r.Status != "accepted" || strings.ContainsAny(r.Message, "{}") {
		t.Fatal(r)
	}
	if _, has := b.pieceIn(player, piece.ID, false); has {
		t.Fatal("still has what was lent")
	}
	if _, has := b.pieceIn(friend, piece.ID, false); !has || b.loanBetween(player, friend, "") < 0 {
		t.Fatal("they never got it")
	}
	beside()
	if r := say(ActionArgs{Target: friend, Body: piece.ID, Stream: musicBorrow}); r.Status == "accepted" {
		t.Fatal("borrowed what's already yours", r)
	}
	// Forgotten, and asked for: they leave it at the door, and it's found.
	r = say(ActionArgs{Target: friend, Body: piece.ID, Stream: musicRemind})
	t.Log(r.Message)
	if r.Status != "accepted" || !b.Music.Lent[0].Bringing {
		t.Fatal(r, b.Music.Lent)
	}
	b.changeLoan(0, func(l *MusicLoan) { l.Asked = -1 })
	beside()
	b.now = c.clock.Tick()
	effect, ok := b.musicTurn(Scope{"town", "main"}, friend, b.now)
	if !ok || effect.payload.Verdict != musicBack {
		t.Fatal("beside you, and kept it", ok, effect.payload)
	}
	b.changeLoan(0, func(l *MusicLoan) { l.OnMat = true })
	b.musicRounds(b.now)
	if got, has := b.pieceIn(player, piece.ID, false); !has || got.ID != piece.ID || len(b.Music.Lent) != 0 {
		t.Fatal("never came home", b.Music.Lent)
	}
	if err := b.validMusicPassed(); err != nil {
		t.Fatal(err)
	}
	// Given, it's theirs, and one present a day.
	beside()
	r = say(ActionArgs{Target: friend, Body: piece.ID, Stream: musicGive})
	t.Log(r.Message)
	if r.Status != "accepted" || len(b.Music.Lent) != 0 {
		t.Fatal(r)
	}
	beside()
	if r := say(ActionArgs{Target: friend, Body: b.Entities[player].Sheets[0].ID, Stream: musicGive}); r.Status == "accepted" {
		t.Fatal("two presents in a day")
	}
	// Borrowed back, which they may not like.
	yes := false
	for day := range int64(30) {
		b.now = c.clock.Tick() + day*minutesPerDay
		yes = yes || b.lendsMusic(friend, player, piece.Song)
	}
	if !yes {
		t.Fatal("a good friend never lends")
	}
}

func TestMusicPassedWords(t *testing.T) {
	t.Parallel()
	for said, want := range map[string]ActionArgs{
		"lend the music for Ode to Joy to Ana Diaz":  {Stream: musicLend, Body: "Ode to Joy", Target: "Ana Diaz"},
		"give the record of Winter to Ana":           {Stream: musicGive, Body: "Winter", Target: "Ana", Place: musicRecord},
		"borrow the music for Winter from Ana":       {Stream: musicBorrow, Body: "Winter", Target: "Ana"},
		"ask for the music for Winter back from Ana": {Stream: musicRemind, Body: "Winter", Target: "Ana"},
		"keep the music":                             {Stream: musicNo},
	} {
		if got, ok := MusicPassedWords(said); !ok || got != want {
			t.Errorf("%q: %+v", said, got)
		}
	}
	if _, ok := MusicPassedWords("give the apple to Ana"); ok {
		t.Error("an apple isn't music")
	}
}
