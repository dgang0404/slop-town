// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Bought at the shop, a player goes where its owner goes: a small one is theirs alone,
// and a big one is heard by whoever's near.
func TestCarryingMusic(t *testing.T) {
	t.Parallel()
	c := townWithSongs(t, "present-day")
	b := c.town
	at := b.musicSeller()
	bz := &b.Businesses[slices.IndexFunc(b.Businesses, func(z Business) bool { return z.Kind == at })]
	if len(b.Music.Carried) != 2 {
		t.Fatalf("for sale: %+v", b.Music.Carried)
	}
	me, other := b.playerID(), ""
	for _, id := range b.idsOfKind(Actor) {
		if id != me {
			other = id
			break
		}
	}
	street := b.Home.Outside
	tick := 12 * int64(60)
	b.now = tick
	for _, id := range []string{me, other} {
		e := b.Entities[id]
		e.Placement, e.Asleep, e.HeldUntil, e.PausedUntil, e.BusyUntil = Placement{Cell: street}, false, 0, 0, 0
		b.Entities[id] = e
	}
	for _, p := range b.Music.Carried {
		i := slices.IndexFunc(b.waresOf(bz), func(w catalog.Ware) bool { return w.Name == p.Name })
		if i < 0 {
			t.Fatal(p.Name, "isn't sold")
		}
		b.putOut(bz, b.waresOf(bz)[i], 1)
		ref := b.stockOf(bz)[p.Name][0]
		thing := b.Entities[ref]
		thing.ForSale, thing.Placement = "", Placement{HolderID: me}
		b.Entities[ref] = thing
		songs := b.songsFor(ref, thing)
		if len(songs) == 0 {
			t.Fatal("no songs to put on")
		}
		effect, failure := b.planSong(me, b.Entities[me], songs[0].ID)
		if failure != nil {
			t.Fatal(failure)
		}
		t.Log(effect.message)
		b.Entities[effect.entityID] = effect.entity
		if err := b.validSongs(ref, b.Entities[ref]); err != nil {
			t.Fatal(err)
		}
		hears := func(id string) bool {
			return slices.ContainsFunc(b.musicNear(id, tick), func(h HeardSong) bool { return h.Ref == ref && h.Near == MusicHere })
		}
		if !hears(me) || hears(other) == p.Small {
			t.Errorf("%s: I hear it %v, they do %v", p.Name, hears(me), hears(other))
		}
		if got := b.SongSource(Scene{Observation: Observation{ObserverID: me}}); got != ref {
			t.Fatal("wrong player to stop", got)
		}
		stop, err := b.planSong(me, b.Entities[me], "")
		if err != nil || stop.entityID != ref || stop.entity.Songs.On != "" || !hears(me) {
			t.Fatal("could not plan stopping on the move", err)
		}
		b.carriedRounds(tick + 1)
		if slices.Contains(b.Entities[ref].Songs.Heard, other) == p.Small {
			t.Errorf("%s: noticed by %v", p.Name, b.Entities[ref].Songs.Heard)
		}
		b.carriedRounds(tick + 1 + songs[0].Minutes + carriedPut)
		if b.Entities[ref].Songs.On != "" {
			t.Error(p.Name, "is still on")
		}
		thing = b.Entities[ref]
		thing.Placement = Placement{HolderID: other}
		b.Entities[ref] = thing
	}
	// Townsfolk put one on by themselves, out of doors.
	for n := int64(0); n < 600; n++ {
		b.carriedRounds(tick + 100 + n%300 + 1440*(n/300))
		if slices.ContainsFunc(b.Music.Players, func(ref string) bool { return b.Entities[ref].Songs.On != "" }) {
			return
		}
	}
	t.Error("nobody ever puts one on")
}
