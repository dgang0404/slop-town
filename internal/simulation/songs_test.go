// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func someSongs(n int) (all []Song) {
	for i := range n {
		all = append(all, Song{ID: fmt.Sprint("piece-", i), Title: fmt.Sprint("Piece ", i), Composer: "Nobody", Minutes: int64(1 + i%9), For: strings.Join(Instruments, " "), Hard: 1 + i%10})
	}
	return all
}

func townWithSongs(t *testing.T, setting string, picked ...string) *Coordinator {
	t.Helper()
	setup := TownSetup{Songs: someSongs(40), Setting: setting}
	if picked != nil {
		setup.Self = &Self{Songs: picked}
	}
	c, err := fullTown(setup).NewCoordinator(Scope{"town", "main"}, 7)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// A song goes on, is heard as far as it carries, and ends by itself; and the
// save has it still playing.
func TestASongPlays(t *testing.T) {
	t.Parallel()
	c := townWithSongs(t, "", "piece-4", "piece-8")
	b := c.town
	atHomeAwake(t, c)
	home := b.Home
	ref := songPlayerID(home.FloorID)
	mine := b.Entities[ref].Songs.Songs
	if len(mine) != SongsOfYourOwn || mine[0].ID != "piece-4" || mine[1].ID != "piece-8" || mine[2].Minutes < seededSong[0] || mine[2].Minutes > seededSong[1] {
		t.Fatal(mine)
	}
	scene, err := c.Scene(player)
	if err != nil || len(scene.Music) != 0 {
		t.Fatal(err, scene.Music)
	}
	options, err := c.AvailableActions(player)
	if err != nil {
		t.Fatal(err)
	}
	offers := func(options []ActionOption, action ActionKind) bool {
		return slices.ContainsFunc(options, func(o ActionOption) bool { return o.Action == action })
	}
	if !offers(options, ActionPlaySong) || offers(options, ActionStopSong) {
		t.Fatal("offered the wrong thing with nothing on")
	}
	r, _ := untilDone(t, c, ActionPlaySong, ActionArgs{Body: "piece-4"})
	if !strings.Contains(r.Message, "Piece 4") || !strings.Contains(r.Message, "Nobody") || strings.ContainsAny(r.Message, "{}") {
		t.Fatal(r.Message)
	}
	b = c.town
	at := c.clock.Tick()
	if heard := b.musicNear(player, at); len(heard) != 1 || heard[0].ID != "piece-4" || heard[0].Near != MusicHere || heard[0].In < 0 || heard[0].In > 1 || heard[0].Over {
		t.Fatal(heard)
	}
	if !restores(t, b, c) {
		t.Fatal("the song doesn't restore")
	}
	near := func(to CellPosition) int {
		moveTo(b, player, Placement{Cell: to})
		if heard := b.musicNear(player, at); len(heard) > 0 {
			return heard[0].Near
		}
		return 0
	}
	far := home.Outside
	for _, step := range []int{musicCarries + 1, -musicCarries - 1} {
		if one := (CellPosition{FloorID: far.FloorID, X: far.X + step, Y: far.Y}); b.isFloorCell(one) && b.outdoors(one) {
			far = one
			break
		}
	}
	if close, off := near(home.Outside), near(far); b.outdoors(home.Outside) && close != MusicFaint || far != home.Outside && off != 0 {
		t.Fatal("heard outside", close, off)
	}
	moveTo(b, player, Placement{Cell: home.Entry})
	if heard := b.musicNear(player, at+mine[0].Minutes+1); len(heard) != 1 || !heard[0].Over {
		t.Fatal("it never ends", heard)
	}
	if r, _ = untilDone(t, c, ActionStopSong, ActionArgs{}); strings.ContainsAny(r.Message, "{}") || len(c.town.musicNear(player, c.clock.Tick())) != 0 {
		t.Fatal("still on", r.Message)
	}
	if r = c.Submit(player, spatialProposal(c, "stop again", ActionStopSong, ActionArgs{})); r.Status == "accepted" {
		t.Fatal("stopped nothing")
	}
}

// What plays them fits the town's time, and goes with what they're on.
func TestWhatSongsArePlayedOn(t *testing.T) {
	t.Parallel()
	for setting, words := range map[string][]string{"twenties": {"gramophone", "record"}, "fifties": {"r", "record"}, "present-day": {"player", ""}, "colony": {"chip player", "chip"}, "after-the-floods": {"gramophone", "record"}, "garden-town": {"player", "record"}} {
		b := townWithSongs(t, setting).town
		e := b.Entities[songPlayerID(b.Home.FloorID)]
		if e.Songs == nil || !strings.Contains(e.Name, words[0]) || !strings.Contains(e.Songs.Holds, words[1]) || strings.Contains(e.Name, ",") || (e.Songs.Holds == "CD") != strings.HasPrefix(e.Name, "CD") {
			t.Error(setting, e.Name, e.Songs)
		}
	}
	for _, level := range []string{Easy, Medium, Hard, SuperHard} { // Every home has room for it, a van too.
		c, err := fullTown(TownSetup{Songs: someSongs(9), Difficulty: level}).NewCoordinator(Scope{"town", "main"}, 3)
		if err != nil {
			t.Fatal(level, err)
		}
		b := c.town
		if _, ok := b.Entities[songPlayerID(b.Home.FloorID)]; !ok || !restores(t, b, c) {
			t.Error(level, "has nothing to play them on in a", b.Home.Kind)
		}
	}
	for _, picked := range [][]string{{"no-such"}, {"piece-1", "piece-1"}, {"piece-1", "piece-2", "piece-3", "piece-4"}} {
		if _, err := fullTown(TownSetup{Songs: someSongs(9), Self: &Self{Songs: picked}}).NewCoordinator(Scope{"town", "main"}, 7); err == nil {
			t.Error("took", picked)
		}
	}
}
