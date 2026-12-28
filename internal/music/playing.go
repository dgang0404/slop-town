// SPDX-License-Identifier: GPL-3.0-or-later
package music

import (
	"math"
	"math/rand/v2"
	"slices"
	"strings"
)

// A piece as somebody plays it themselves (docs/plans/sound.md, "Taking up music"):
// on their own instrument, and with the slips they make.

// OwnInstrument is something a person can take up, with the parts it can play.
type OwnInstrument struct {
	Name  string
	On    Instrument
	plays []string // Parts, by name, less any number.
}

// OwnInstruments are all there are to take up. The ones that play one note at a
// time share their tunes.
var OwnInstruments = []OwnInstrument{
	{"piano", Keys, []string{"Piano", "Harpsichord", "Organ"}},
	{"guitar", Pluck, []string{"Guitar", "Lute"}},
	{"koto", Pluck, []string{"Koto"}},
	{"violin", Bow, tunes},
	{"cello", Bow, tunes},
	{"flute", Pipe, tunes},
	{"clarinet", Reed, tunes},
	{"trumpet", Brass, tunes},
}

var tunes = []string{"Violin", "Viola", "Cello", "Flute", "Oboe", "Clarinet", "Bassoon", "Horn", "Trumpet", "Voice"}

// Alone are the instruments one person can play the whole of a piece on.
func (p *Piece) Alone() (names []string) {
	if len(p.Parts) != 1 {
		return nil
	}
	for _, own := range OwnInstruments {
		if slices.Contains(own.plays, strings.TrimRight(p.Parts[0].Name, " 0123456789")) {
			names = append(names, own.Name)
		}
	}
	return names
}

// Hard is how hard a piece is to play, from 1 to 10: by how many notes come in a
// second where it's busiest, how many at once, and how far apart they are.
func (p *Piece) Hard() int {
	notes, _, _, err := p.Notes()
	if err != nil || len(notes) == 0 {
		return 1
	}
	window := int32(4 / Tick) // Four seconds.
	var rates []float64
	first, together, chords := 0, 0, 0
	for i, n := range notes {
		for notes[first].At < n.At-window {
			first++
		}
		rates = append(rates, float64(i-first+1)/4)
		if i > 0 && notes[i-1].At == n.At {
			together++
		} else {
			chords++
		}
	}
	slices.Sort(rates)
	busy := rates[len(rates)*9/10]
	return min(10, max(1, int(math.Round(busy*.5+1.8*float64(together)/float64(chords)))))
}

// Slips changes a piece's notes as somebody would who isn't sure of it: a share of
// them wrong, late or missed, and the time wandering. None, at 0, leaves them alone,
// and at 100 about one in three goes astray. The same seed slips the same way.
func Slips(notes []Note, slips int, seed uint64) []Note {
	if slips <= 0 {
		return notes
	}
	bad := float64(min(slips, 100)) / 100
	r := rand.New(rand.NewPCG(seed, 0))
	out := make([]Note, 0, len(notes))
	var late float64 // Seconds behind, or ahead when it's below zero.
	was := int32(-1)
	for _, n := range notes {
		if n.At != was { // Notes struck together stay together.
			was = n.At
			late = late*.9 + r.NormFloat64()*.03*bad
		}
		if r.Float64() < bad*.33 {
			switch r.IntN(4) {
			case 0:
				continue // Missed.
			case 1:
				n.At += int32(.12 / Tick) // Fumbled.
			default:
				n.Pitch += []int32{-2, -1, 1, 2}[r.IntN(4)]
			}
		}
		n.At = max(0, n.At+int32(math.Round(late/Tick)))
		n.Loud = min(127, max(1, n.Loud+int32(r.NormFloat64()*14*bad)))
		out = append(out, n)
	}
	slices.SortStableFunc(out, func(a, b Note) int { return int(a.At - b.At) })
	return out
}
