// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// Anybody can sing anywhere, and goes on with what they're doing: it's heard by whoever's
// near as they walk, and everybody near makes up their mind about it once.
func TestSinging(t *testing.T) {
	t.Parallel()
	c := townWithSongs(t, "present-day")
	b := c.town
	me, other := b.playerID(), ""
	for _, id := range b.idsOfKind(Actor) {
		if id != me && !b.isChild(id) {
			other = id
			break
		}
	}
	b.now = 12 * 60
	put := func(id string, at CellPosition) {
		e := b.Entities[id]
		e.Placement, e.Asleep, e.HeldUntil, e.PausedUntil, e.BusyUntil = Placement{Cell: at}, false, 0, 0, 0
		b.Entities[id] = e
	}
	put(me, b.Home.Outside)
	put(other, b.Home.Outside)
	for _, body := range []string{"", b.tunesOf(me)[0].Title} {
		effect, failure := b.planSing(me, b.Entities[me], ActionArgs{Body: body})
		if failure != nil {
			t.Fatal(failure.message)
		}
		t.Log(effect.message)
		b.Entities[me] = effect.entity
	}
	if err := b.validSinging(me, b.Entities[me]); err != nil {
		t.Fatal(err)
	}
	hears := func(id string) int {
		if i := slices.IndexFunc(b.musicNear(id, b.now), func(h HeardSong) bool { return h.Ref == "singing/"+me && h.Sung() }); i >= 0 {
			return b.musicNear(id, b.now)[i].Near
		}
		return 0
	}
	if hears(me) != MusicHere || hears(other) != MusicHere {
		t.Fatal("heard:", hears(me), hears(other))
	}
	put(me, b.Entities[b.idsOfKind(Actor)[0]].Placement.Cell)
	if hears(me) != MusicHere {
		t.Fatal("walking stops it")
	}
	put(me, b.Home.Outside)
	b.singRounds(b.now + 1)
	if heard := b.Entities[me].Singing.Heard; !slices.Contains(heard, other) {
		t.Fatal("nobody noticed:", heard)
	}
	if ref := b.SongSource(Scene{Observation: Observation{ObserverID: me}}); ref != "" {
		t.Fatal("singing outside offered a machine", ref)
	}
	stopped, why := b.planSong(me, b.Entities[me], "")
	if why != nil || stopped.kind != sangKind || stopped.entity.Singing != nil || hears(me) == 0 {
		t.Fatal("stop the music did not plan to stop singing", why)
	}
	effect, failure := b.planSing(me, b.Entities[me], ActionArgs{Stream: singStop})
	if failure != nil {
		t.Fatal(failure.message)
	}
	b.Entities[me] = effect.entity
	if hears(other) != 0 {
		t.Fatal("still singing")
	}
	// Somebody playing is sung along with, in the one sound, and it counts toward a band.
	song := b.tunesOf(me)[0]
	song.Parts = ""
	e := b.Entities[other]
	e.Playing = &Performance{Song: song, On: "violin", At: e.Placement.Cell, From: b.now, Until: b.now + 9}
	e.BusyWith, e.BusyUntil = ActionPlayPiece, b.now+8
	b.Entities[other] = e
	was := b.Bands.Together[pairOf(me, other)]
	effect, failure = b.planSing(me, b.Entities[me], ActionArgs{Target: other})
	if failure != nil {
		t.Fatal(failure.message)
	}
	t.Log(effect.message)
	b.Entities[me] = effect.entity
	b.sang(Event{Kind: sangKind, ActorID: me, Payload: effect.payload})
	if b.Bands.Together[pairOf(me, other)] != was+1 {
		t.Error("it doesn't count as playing together")
	}
	at := slices.IndexFunc(b.musicNear(me, b.now), func(h HeardSong) bool { return h.Ref == "playing/"+other })
	if at < 0 {
		t.Fatal("not heard")
	}
	if h := b.musicNear(me, b.now)[at]; h.Hands == "" || !h.Yours {
		t.Fatalf("%+v", h)
	} else {
		t.Log(h.Hands, h.With)
	}
	// Townsfolk sing by themselves, some of them more than others.
	songs := map[string]int{}
	for _, id := range b.idsOfKind(Actor) {
		for tick := int64(9 * 60); tick < 40*60; tick++ {
			put(id, b.Home.Outside)
			e := b.Entities[id]
			e.Singing, e.Playing = nil, nil
			b.Entities[id] = e
			b.now = tick
			if id != me && len(songs) < 40 {
				if b.singsAlone(id, tick); b.Entities[id].Singing != nil {
					songs[id]++
				}
			}
		}
		if len(songs) > 6 {
			break
		}
	}
	t.Log("sang by themselves:", songs)
	if len(songs) == 0 {
		t.Error("nobody sings")
	}
}

func TestSingWords(t *testing.T) {
	for said, want := range map[string]ActionArgs{"sing": {}, "hum": {}, "stop singing": {Stream: singStop}, "sing along with bo": {Target: "bo"}, "sing canon in d": {Body: "canon in d"}} {
		if got, ok := SingWords(said); !ok || got != want {
			t.Error(said, got, ok)
		}
	}
	if _, ok := SingWords("sing a song"); ok {
		t.Error("that's the inn's")
	}
}
