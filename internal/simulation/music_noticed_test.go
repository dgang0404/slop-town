// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Somebody beside the player remarks on the music now and then, in their own way,
// and says nothing with none on.
func TestTownsfolkHalfNoticeTheMusic(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{Songs: someSongs(40), Self: &Self{Instrument: "violin", Hobbies: []string{"music"}}}).NewCoordinator(Scope{"town", "main"}, 7)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	out := b.homeOf(player).Outside
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		e.Asleep, e.Seated, e.Placement = false, false, Placement{Cell: out}
		b.Entities[id] = e
	}
	listen := func(minutes int64) (said []string) {
		b.notes = nil
		for tick := int64(300); tick < 300+minutes; tick++ {
			b.now = tick
			b.noticeMusic(tick)
		}
		for _, n := range b.notes {
			line := b.musicNoticedLine(player, Event{ActorID: n.actor, Kind: n.kind, Payload: n.payload})
			if line == "" || strings.ContainsAny(line, "{}") {
				t.Error(n, line)
			}
			said = append(said, line)
		}
		return said
	}
	if said := listen(200); len(said) != 0 {
		t.Error("with no music:", said)
	}
	me := b.Entities[player]
	me.Playing = &Performance{Song: me.Sheets[0].Song, On: "violin", At: out, From: 300, Until: 500}
	me.BusyWith = ActionPlayPiece
	b.Entities[player] = me
	said := listen(200)
	for _, line := range said {
		t.Log(line)
	}
	if len(said) == 0 || len(said) > len(b.sortedActors()) {
		t.Error(len(said), "remarks")
	}
	for _, nature := range musicNatures {
		if b.phrase("music-notice-"+nature, "") == "" {
			t.Error("no words for the", nature)
		}
	}
	if err := b.validMusicNoticed(); err != nil {
		t.Error(err)
	}
}
