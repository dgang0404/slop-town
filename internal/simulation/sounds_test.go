// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"encoding/json"
	"slices"
	"testing"

	noises "github.com/dgang0404/slop-town/internal/sound"
)

func townNow(t *testing.T, b *Town) string {
	t.Helper()
	all, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	return string(all)
}

func soundOf(heard []HeardSound, kind string) int {
	for _, h := range heard {
		if h.Kind == kind {
			return h.Near
		}
	}
	return 0
}

// People are heard walking and talking when they're near and are, and not
// otherwise; and hearing changes nothing.
func TestWhatPeopleSoundLike(t *testing.T) {
	t.Parallel()
	c := townWithSongs(t, "")
	atHomeAwake(t, c)
	b := c.town
	at := b.Entities[player].Placement.Cell
	who := ""
	for id, e := range b.Entities {
		if e.Kind == Actor && id != player && !e.Dead {
			who = id
			break
		}
	}
	move := func(to CellPosition, talkedAt int64, asleep bool) {
		withTraits(b, who, func(e *SpatialEntity) {
			e.Placement.Cell, e.TalkedTo, e.TalkedAt, e.Asleep = to, player, talkedAt, asleep
			e.BusyWith, e.BusyUntil = "", 0
		})
	}
	tick := c.clock.Tick()
	beside := at
	for _, d := range []Direction{North, East, South, West} {
		if next, ok := at.neighbor(d); ok && b.isFloorCell(next) && !b.opaqueCells(at.FloorID)[next.Y][next.X] {
			beside = next
		}
	}
	move(beside, tick-20, false)
	before := townNow(t, b)
	heard, was := b.Sounds(player, tick, nil)
	if soundOf(heard, "steps-stone") != 0 || soundOf(heard, "voices-few") != 0 || was[who] != beside {
		t.Fatal("somebody standing quietly was heard", heard)
	}
	if again, _ := b.Sounds(player, tick, nil); !slices.Equal(heard, again) || townNow(t, b) != before {
		t.Fatal("hearing isn't the same twice, or it changed the town")
	}
	move(at, tick, false)
	if heard, _ = b.Sounds(player, tick, was); soundOf(heard, "steps-stone") != MusicHere || soundOf(heard, "voices-few") != MusicHere {
		t.Fatal(heard)
	}
	move(at, tick, true)
	if heard, _ = b.Sounds(player, tick, was); soundOf(heard, "steps-stone") != 0 || soundOf(heard, "voices-few") != 0 {
		t.Fatal("heard somebody asleep", heard)
	}
	move(CellPosition{FloorID: b.FloorID, X: at.X, Y: at.Y}, tick, false)
	if heard, _ = b.Sounds(player, tick, was); soundOf(heard, "steps-stone") != 0 || soundOf(heard, "voices-few") != 0 {
		t.Fatal("heard somebody on another floor", heard)
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Asleep = true })
	if heard, _ = b.Sounds(player, tick, was); len(heard) != 0 {
		t.Fatal("heard it asleep", heard)
	}
}

// Over a year out of doors the weather's heard when there is some, birds by day and
// crickets on summer nights; indoors the weather's faint and there are no birds. And
// there's a noise for everything heard.
func TestWhatTheTownSoundsLike(t *testing.T) {
	t.Parallel()
	c := townWithSongs(t, "")
	atHomeAwake(t, c)
	b := c.town
	home := b.Entities[player].Placement.Cell
	street := b.Home.Outside
	seen := map[string]bool{}
	for hour := int64(0); hour < 365*24; hour += 5 {
		tick := hour * 60
		withTraits(b, player, func(e *SpatialEntity) { e.Placement.Cell = street })
		heard, _ := b.Sounds(player, tick, nil)
		weather, part, season := b.weatherAt(tick), b.timeOfDay(tick), b.dateAt(tick).Season
		for _, h := range heard {
			seen[h.Kind] = true
			if noises.Named(h.Kind) == nil {
				t.Fatal("no such sound", h)
			}
		}
		if (soundOf(heard, "rain") == MusicHere) != (weather == "rain") || (soundOf(heard, "wind") == MusicHere) != (weather == "wind") {
			t.Fatal(weather, heard)
		}
		if birds := soundOf(heard, "birds") + soundOf(heard, "dawn"); birds > 0 && (weather == "rain" || part == "night") {
			t.Fatal("birds", weather, part)
		}
		if soundOf(heard, "crickets") > 0 && season != "summer" {
			t.Fatal("crickets in", season)
		}
		withTraits(b, player, func(e *SpatialEntity) { e.Placement.Cell = home })
		heard, _ = b.Sounds(player, tick, nil)
		if soundOf(heard, "birds")+soundOf(heard, "dawn")+soundOf(heard, "crickets") != 0 || soundOf(heard, "rain") > MusicFaint {
			t.Fatal("indoors", heard)
		}
	}
	for _, kind := range []string{"rain", "wind", "birds", "dawn", "crickets"} {
		if !seen[kind] {
			t.Error("never heard", kind)
		}
	}
}
