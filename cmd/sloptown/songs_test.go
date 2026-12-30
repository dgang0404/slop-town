// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// A piece is told of once, again when it's put on again, and at its end; and the
// town getting there first leaves it playing on the page.
func TestMusicIsToldOf(t *testing.T) {
	var out strings.Builder
	s := townSession{songs: newSongsHeard()}
	song := simulation.HeardSong{Song: simulation.Song{ID: "a", Title: "Piece A", Composer: "Nobody", Minutes: 3}, Player: "gramophone", Ref: "home", In: 1, Near: simulation.MusicHere}
	tell := func(all ...simulation.HeardSong) string {
		out.Reset()
		s.tellMusic(&out, all)
		return out.String()
	}
	over, faint := song, song
	over.In, over.Over, faint.Near = 3, true, simulation.MusicFaint
	for i, step := range []struct {
		heard []simulation.HeardSong
		want  string
	}{
		{[]simulation.HeardSong{over}, ""}, // Over before they came in.
		{[]simulation.HeardSong{song}, "The gramophone is playing Piece A, by Nobody.\n"},
		{[]simulation.HeardSong{song}, ""},
		{[]simulation.HeardSong{faint}, "You can just hear music from somewhere near: Piece A.\n"},
		{[]simulation.HeardSong{over}, "Piece A comes to its end.\n"},
		{[]simulation.HeardSong{over}, ""},
		{[]simulation.HeardSong{song}, "The gramophone is playing Piece A, by Nobody.\n"},
		{nil, ""}, // Turned off, or walked away from.
	} {
		if got := tell(step.heard...); got != step.want {
			t.Error(i, got, "want", step.want)
		}
	}
}

func TestAskingForSongs(t *testing.T) {
	for line, want := range map[string]simulation.ActionArgs{"play song the blue danube": {Body: "the blue danube"}, "play the song winter": {Body: "winter"}} {
		if action, args, err := parsePlayAction(line, line); err != nil || action != simulation.ActionPlaySong || args != want {
			t.Error(line, action, args, err)
		}
	}
	for _, line := range []string{"stop the music", "music off", "turn the music off"} {
		if action, args, err := parsePlayAction(line, line); err != nil || action != simulation.ActionStopSong || args != (simulation.ActionArgs{}) {
			t.Error(line, action, args, err)
		}
	}
}

// Three songs at most, from the list or by title, and the list narrows.
func TestPickingSongs(t *testing.T) {
	p := &newGamePicks{businesses: -1, seed: 42}
	choices := selfChoices(nil)
	at := func(word string) newGameChoice {
		return choices[slices.IndexFunc(choices, func(c newGameChoice) bool { return c.word == word })]
	}
	song := at(songWord)
	shown := func() (ids []string) {
		for _, o := range song.field(p).Options {
			if o.Hear != "" {
				ids = append(ids, strings.TrimPrefix(o.Value, songWord+" "))
			}
		}
		return ids
	}
	first := shown()
	if len(first) != songsShown {
		t.Fatal(first)
	}
	if err := song.set(p, otherSongs); err != nil || slices.Equal(first, shown()) {
		t.Fatal("no others", err)
	}
	if err := at(songKindWord).set(p, "jazz"); err != nil {
		t.Fatal(err)
	}
	for _, id := range shown() {
		if !slices.ContainsFunc(townSongs, func(s simulation.Song) bool { return s.ID == id }) {
			t.Fatal(id)
		}
	}
	for _, v := range []string{"blue danube", first[0], first[1]} {
		if err := song.set(p, v); err != nil {
			t.Fatal(v, err)
		}
	}
	if err := song.set(p, first[2]); err == nil || len(p.self.Songs) != simulation.SongsOfYourOwn || p.self.Songs[0] != "blue-danube" {
		t.Fatal("a fourth", p.self.Songs, err)
	}
	if !slices.Contains(shown(), "blue-danube") || foldSays(p, choices, foldSongs) != "all three chosen" {
		t.Fatal(shown(), foldSays(p, choices, foldSongs))
	}
	if err := song.set(p, "blue-danube"); err != nil || len(p.self.Songs) != 2 {
		t.Fatal(p.self.Songs, err)
	}
	if err := song.set(p, "no such piece at all"); err == nil {
		t.Fatal("took a piece there isn't")
	}
}

func TestOnlyOfferToStopTheMachineInReach(t *testing.T) {
	s := newSongsHeard()
	s.since["nearby"] = s.now()
	s.heard = []simulation.HeardSong{{Song: simulation.Song{Minutes: 3}, Ref: "nearby", Near: simulation.MusicHere, Over: true}}
	if s.stillSounding("") || s.stillSounding("other") || !s.stillSounding("nearby") {
		t.Fatal("offered to turn off the wrong source")
	}
}

func TestPortableMusicHintUsesTheTownsPlayers(t *testing.T) {
	town := new(simulation.Town)
	if portableHint(town) != "" {
		t.Fatal("offered unavailable players")
	}
	town.Music.Carried = []simulation.CarriedPlayer{{Name: "pocket player", Small: true}, {Name: "suitcase player"}}
	got := portableHint(town)
	if !strings.Contains(got, "pocket player (only you hear it)") || !strings.Contains(got, "suitcase player (others can hear it)") {
		t.Fatal(got)
	}
}
