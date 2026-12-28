// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// The player's instrument is theirs from the start, a piece takes as long as it
// does and is heard as it was played, and it's known by heart in the end.
func TestPlayingAnInstrument(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{Songs: someSongs(40), Self: &Self{Instrument: "violin", Hobbies: []string{"music"}}}).NewCoordinator(Scope{"town", "main"}, 7)
	if err != nil {
		t.Fatal(err)
	}
	atHomeAwake(t, c)
	b := c.town
	thing, sheets := b.Entities[instrumentID(player)], b.Entities[player].Sheets
	if thing.Name != "violin" || !thing.Portable || len(sheets) < sheetsToStart.least || len(sheets) > sheetsToStart.most {
		t.Fatal(thing, sheets)
	}
	for id, e := range b.Entities {
		if e.Kind == Actor && (len(e.Sheets) > 0) != slices.ContainsFunc(e.Hobbies, func(h Hobby) bool { return h.Kind == "music" }) && !b.isChild(id) && b.homeOf(id) != nil {
			t.Error(id, e.Hobbies, e.Sheets)
		}
	}
	options, err := c.AvailableActions(player)
	if err != nil || !slices.ContainsFunc(options, func(o ActionOption) bool { return o.Action == ActionPlayPiece }) {
		t.Fatal("not offered", err)
	}
	if b.Home.OtherFloorID != "" { // From upstairs as well.
		moveTo(b, player, Placement{Cell: b.Stairs[slices.IndexFunc(b.Stairs, func(s Stair) bool { return s.Head.FloorID == b.Home.OtherFloorID })].Head})
		if _, failure := b.planPiece(player, b.Entities[player], sheets[0].ID); failure != nil {
			t.Fatal("can't go down to it", failure)
		}
		atHomeAwake(t, c)
	}
	song := sheets[0]
	began := c.clock.Tick()
	r, turns := untilDone(t, c, ActionPlayPiece, ActionArgs{Body: song.Title})
	t.Log(r.Message)
	b = c.town
	e := b.Entities[player]
	if e.Playing == nil || e.Playing.ID != song.ID || e.Sheets[0].Plays != 1 || c.clock.Tick()-began < song.Minutes || int64(turns) < song.Minutes {
		t.Fatal(e.Playing, e.Sheets[0], turns)
	}
	if !restores(t, b, c) {
		t.Fatal("it doesn't restore")
	}
	during := b.Entities[player]
	during.BusyWith = ActionPlayPiece
	b.Entities[player] = during
	hear := func(tick int64) *HeardSong {
		for _, h := range b.musicNear(player, tick) {
			if h.Yours {
				return &h
			}
		}
		return nil
	}
	if h := hear(e.Playing.From); h == nil || h.Over || h.Near != MusicHere || h.Player != "violin" || h.Slips != e.Playing.Slips {
		t.Fatal("not heard", h)
	}
	if h := hear(e.Playing.Until); h == nil || !h.Over {
		t.Fatal("the page can't finish it", h)
	}
	moveTo(b, player, Placement{Cell: b.Home.Outside})
	if h := hear(e.Playing.Until); h != nil {
		t.Fatal("it followed them out")
	}
	if _, failure := b.planPiece(player, b.Entities[player], song.ID); failure == nil {
		t.Fatal("played a violin that's at home")
	}
	if thing = b.Entities[instrumentID(player)]; thing.Placement.HolderID == "" {
		thing.Placement = Placement{HolderID: player}
		b.Entities[instrumentID(player)] = thing
	}
	if _, failure := b.planPiece(player, b.Entities[player], song.ID); failure != nil {
		t.Fatal("couldn't play it in the street", failure)
	}
	// Skill, practice and an easier piece each make for fewer slips.
	slips := func(skill, plays, hard int) (n int) {
		e := b.Entities[player]
		e.Hobbies = []Hobby{{Kind: "music", Skill: skill}}
		sheet := song
		sheet.Plays, sheet.Hard = plays, hard
		for b.now = 1; b.now <= 200; b.now++ {
			n += b.pieceSlips(player, e, sheet)
		}
		b.now = 0
		return n / 200
	}
	poor, skilled, learned, easy := slips(2, 0, 7), slips(9, 0, 7), slips(2, 40, 7), slips(2, 0, 1)
	t.Log("slips of a hundred: beginner", poor, "skilled", skilled, "by heart", learned, "an easy piece", easy)
	if poor < 40 || skilled >= poor-15 || learned >= poor-10 || easy >= poor-30 {
		t.Fatal("no difference")
	}
}

// Of an evening somebody at home with an instrument plays something real on it.
func TestTownsfolkPlayOfAnEvening(t *testing.T) {
	t.Parallel()
	b := townWithSongs(t, "").town
	b.now = tickAt(1, 18*60+30)
	n := 0
	for _, id := range b.sortedActors() {
		h := b.homeOf(id)
		if id == player || h == nil || len(b.Entities[id].Sheets) == 0 {
			continue
		}
		withTraits(b, id, func(e *SpatialEntity) {
			e.Asleep, e.Placement = false, Placement{Cell: h.Entry}
			if thing := b.Entities[instrumentID(id)]; thing.Placement.HolderID == "" { // Not one they take about (busking.go).
				e.Placement = thing.Placement
			}
		})
		effect, ok := b.eveningPiece(Scope{"town", "main"}, id, 1)
		if !ok || effect.entity.Playing == nil || strings.ContainsAny(effect.message, "{}") {
			t.Fatal(id, effect)
		}
		n++
	}
	if t.Log(n, "play something"); n == 0 {
		t.Fatal("nobody in town plays")
	}
}
