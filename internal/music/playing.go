// SPDX-License-Identifier: GPL-3.0-or-later
package music

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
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
	return p.Parts[0].suits()
}

// suits are the instruments a person can play a part on.
func (part Part) suits() (names []string) {
	for _, own := range OwnInstruments {
		if slices.Contains(own.plays, strings.TrimRight(part.Name, " 0123456789")) {
			names = append(names, own.Name)
		}
	}
	return names
}

// Together are the instruments each part of a piece can be played on, for a piece
// that two people or more can play, and nothing for any other. A part nobody can
// take up has none.
func (p *Piece) Together() [][]string {
	out, can := make([][]string, len(p.Parts)), 0
	for i, part := range p.Parts {
		if out[i] = part.suits(); len(out[i]) > 0 {
			can++
		}
	}
	if can < 2 {
		return nil
	}
	return out
}

// Hand is somebody playing one part of a piece.
type Hand struct {
	Part  int
	On    string // Their instrument.
	Slips int
	Seed  uint64
}

// Hands is who plays what in a piece, written as an address holds it, and Handed
// reads it: "0.violin.12.7~1.piano.5.8".
func Hands(hands []Hand) string {
	out := make([]string, len(hands))
	for i, h := range hands {
		out[i] = fmt.Sprintf("%d.%s.%d.%d", h.Part, h.On, h.Slips, h.Seed)
	}
	return strings.Join(out, "~")
}

func Handed(text string) (hands []Hand, err error) {
	for _, one := range strings.Split(text, "~") {
		f := strings.Split(one, ".")
		if len(f) != 4 {
			return nil, fmt.Errorf("unclear who plays %q", one)
		}
		h := Hand{On: f[1]}
		var errs [3]error
		h.Part, errs[0] = strconv.Atoi(f[0])
		h.Slips, errs[1] = strconv.Atoi(f[2])
		h.Seed, errs[2] = strconv.ParseUint(f[3], 10, 64)
		if err := errors.Join(errs[:]...); err != nil {
			return nil, err
		}
		hands = append(hands, h)
	}
	return hands, nil
}

// PlayedTogether is a piece in parts as those playing it do, each on their own
// instrument and with their own slips. A part nobody has isn't heard.
func (p *Piece) PlayedTogether(hands []Hand) ([]byte, error) {
	notes, _, long, err := p.Notes()
	if err != nil {
		return nil, err
	}
	parts := slices.Clone(p.Parts)
	var all []Note
	for _, h := range hands {
		if h.On == Sung { // singing.go
			parts = append(parts, Part{Name: Sung, On: sungOn(h.Seed)})
			all = append(all, tune(notes, h, int32(len(parts)-1))...)
			continue
		}
		if h.Part < 0 || h.Part >= len(parts) {
			return nil, fmt.Errorf("%s has no part %d", p.ID, h.Part)
		}
		for _, o := range OwnInstruments {
			if o.Name == h.On {
				parts[h.Part].On = o.On
			}
		}
		var theirs []Note
		for _, n := range notes {
			if int(n.Part) == h.Part {
				theirs = append(theirs, n)
			}
		}
		all = append(all, Slips(theirs, h.Slips, h.Seed)...)
	}
	return mixed(all, parts, long), nil
}

// Hard is how hard a piece is to play, from 1 to 10: by how many notes come in a
// second where it's busiest, how many at once, and how far apart they are. A piece in
// parts is as hard as the hardest of them.
func (p *Piece) Hard() int {
	notes, _, _, err := p.Notes()
	if err != nil {
		return 1
	}
	if len(p.Parts) < 2 {
		return hardness(notes)
	}
	hard := 1
	for i := range p.Parts {
		var part []Note
		for _, n := range notes {
			if int(n.Part) == i {
				part = append(part, n)
			}
		}
		hard = max(hard, hardness(part))
	}
	return hard
}

func hardness(notes []Note) int {
	if len(notes) == 0 {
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
