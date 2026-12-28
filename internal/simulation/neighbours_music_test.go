// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Some homes have music on of an evening, not all and not always the same; it's
// heard inside and faintly outside, stops when nobody's up, and isn't the player's
// to turn off.
func TestNeighboursHaveMusicOn(t *testing.T) {
	t.Parallel()
	c := townWithSongs(t, "")
	b := c.town
	if len(b.Airs) < 30 {
		t.Fatal(len(b.Airs), "pieces in a town with forty to have")
	}
	in := func(h *Home) {
		for _, id := range append([]string{h.Owner}, h.Members...) {
			if e, ok := b.Entities[id]; ok && !e.Dead {
				withTraits(b, id, func(e *SpatialEntity) {
					e.Asleep, e.Placement = false, Placement{Cell: h.Entry}
				})
			}
		}
	}
	for i := range b.Homes {
		in(&b.Homes[i])
	}
	homes, evenings, played, pieces := map[string]bool{}, 0, 0, map[string]bool{}
	var on *Home
	var at int64
	for day := int64(1); day <= 14; day++ {
		for i := range b.Homes {
			h := &b.Homes[i]
			evenings++
			tonight := false
			for minute := int64(17 * 60); minute < 24*60; minute += 2 {
				song := b.householdSong(h, tickAt(day, minute))
				if song == nil || song.Over {
					continue
				}
				if minute < 18*60 || song.In < 0 || song.In >= song.Minutes || !song.Theirs || h == b.Home {
					t.Fatal(minute, song)
				}
				tonight, homes[h.FloorID], pieces[song.ID] = true, true, true
				if on == nil && h.Outside.FloorID == b.FloorID {
					on, at = h, tickAt(day, minute)
				}
			}
			if tonight {
				played++
			}
		}
	}
	t.Logf("music on %d of %d evenings, in %d of %d homes, %d pieces", played, evenings, len(homes), len(b.Homes), len(pieces))
	if played*20 < evenings || played*2 > evenings || len(homes) < 3 || len(pieces) < 10 {
		t.Fatal("too much, too little or always the same")
	}
	near := func(cell CellPosition) int {
		withTraits(b, player, func(e *SpatialEntity) { e.Asleep, e.Placement = false, Placement{Cell: cell} })
		for _, h := range b.musicNear(player, at) {
			if h.Ref == songPlayerID(on.FloorID) {
				return h.Near
			}
		}
		return 0
	}
	if near(on.Outside) != MusicFaint || near(on.Entry) != MusicHere {
		t.Fatal("heard from outside", near(on.Outside), "and in the room", near(on.Entry))
	}
	b.now = at
	if _, failure := b.planSong(player, b.Entities[player], ""); failure == nil {
		t.Fatal("turned off somebody else's music")
	}
	b.now = 0
	for _, id := range append([]string{on.Owner}, on.Members...) {
		if _, ok := b.Entities[id]; ok {
			withTraits(b, id, func(e *SpatialEntity) { e.Asleep = true })
		}
	}
	if near(on.Entry) != 0 {
		t.Fatal("music with everybody asleep")
	}
}
