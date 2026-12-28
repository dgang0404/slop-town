// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// With music on, the first thing in a minute is done at once and the next waits its
// turn; a minute goes by with nothing done; and without music nothing waits.
func TestMusicSetsThePace(t *testing.T) {
	clock := time.Unix(1000, 0)
	begun := clock
	r := &realTime{now: func() time.Time { return clock }, rest: func(d time.Duration) { clock = clock.Add(d) }}
	var out strings.Builder
	for range 5 {
		if r.spend(false, &out, nil); clock != begun {
			t.Fatal("waited with no music")
		}
	}
	for n := range 4 {
		if !r.spend(true, &out, nil) || clock.Sub(begun) != time.Duration(n)*realMinute {
			t.Fatal(n, clock.Sub(begun))
		}
	}
	if strings.Count(out.String(), "The music sets the pace: 60 seconds.") != 3 {
		t.Fatal(out.String())
	}
	if left := r.idle(true); left != 2*realMinute { // The one being done, and the one that was let go ahead.
		t.Fatal(left)
	}
	clock = clock.Add(2 * realMinute)
	if left := r.idle(true); left > time.Millisecond || r.left() != 0 {
		t.Fatal("the minute isn't up", left)
	}
	r.spend(true, &out, nil)
	r.spend(true, &out, nil)
	at := clock
	typed := false
	r.look = func() bool { typed = clock.Sub(at) > 10*time.Second; return typed }
	if r.spend(true, nil, func() bool { return typed }) || clock.Sub(at) > 11*time.Second {
		t.Fatal("stopping the music had to wait", clock.Sub(at))
	}
	if r.spend(false, &out, nil); r.idle(false) != 0 || !r.next.IsZero() {
		t.Fatal("it isn't over")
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
