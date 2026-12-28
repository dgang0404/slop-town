// SPDX-License-Identifier: GPL-3.0-or-later
package music

import (
	"bytes"
	"slices"
	"testing"
)

// Everything there is to take up has pieces easy and hard, and somebody who isn't
// sure of one plays it differently, more so the worse they are, but the same each time.
func TestPlayingItYourself(t *testing.T) {
	t.Parallel()
	hard, count := map[string][]int{}, make([]int, 11)
	for i := range Pieces {
		p := &Pieces[i]
		alone := p.Alone()
		if len(alone) == 0 {
			continue
		}
		h := p.Hard()
		count[h]++
		for _, name := range alone {
			hard[name] = append(hard[name], h)
		}
	}
	t.Log(count)
	if slices.Max(count) > 100 || count[1]+count[2] < 10 || count[8]+count[9]+count[10] < 40 {
		t.Error("not much of a spread", count)
	}
	for _, own := range OwnInstruments {
		all := hard[own.Name]
		if len(all) < 15 || slices.Min(all) > 3 {
			t.Error(own.Name, len(all), all)
		}
	}
	p := Find("blue danube")
	notes, _, _, err := p.Notes()
	if err != nil {
		t.Fatal(err)
	}
	changed := func(slips int) (n int) {
		have := map[Note]bool{}
		for _, note := range notes {
			note.Loud = 0
			have[note] = true
		}
		for _, note := range Slips(notes, slips, 7) {
			if note.Loud = 0; !have[note] {
				n++
			}
		}
		return n
	}
	if none, some, most := changed(0), changed(20), changed(100); none != 0 || some == 0 || most <= some || !slices.Equal(Slips(notes, 50, 3), Slips(notes, 50, 3)) {
		t.Fatal(none, some, most)
	}
	usual, err := p.WAV()
	if err != nil {
		t.Fatal(err)
	}
	if other, err := p.Played("trumpet", 0, 0); err != nil || bytes.Equal(usual, other) {
		t.Fatal("the same on a trumpet", err)
	}
}
