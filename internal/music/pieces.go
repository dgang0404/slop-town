// SPDX-License-Identifier: GPL-3.0-or-later

// Package music is the music there is to hear in Slop Town: the pieces, as notes
// and nothing else, and the instruments that play them (docs/plans/sound.md). Every
// piece is from a score that's openly licensed or out of copyright, and none from a
// recording: SOURCES.txt says where each is from. It knows nothing of the town.
// Which piece plays, where and who hears it is the simulation's.
package music

import (
	_ "embed"
	"encoding/binary"
	"errors"
	"time"
)

// Piece is one piece of music, with who is to be thanked for it.
type Piece struct {
	ID              string
	Composer, Title string
	Moods           []string // Lively, calm, solemn, merry or stormy.
	Source          string
	Licence, Credit string
	High, Low       Instrument // What the tune is played on, and what's under it.
}

// Pieces are all there are, in the order of the file.
var Pieces = []Piece{
	{ID: "winter", Composer: "Antonio Vivaldi", Title: "Winter, from The Four Seasons, first movement", Moods: []string{"stormy", "solemn"}, Source: "Mutopia Project, piece 351", Licence: "CC BY-SA 3.0", Credit: "Score typeset for the Mutopia Project by someone who asks not to be named", High: Bow, Low: Bow},
	{ID: "blue-danube", Composer: "Johann Strauss II", Title: "The Blue Danube, main theme", Moods: []string{"merry", "calm"}, Source: "Mutopia Project, 2014/03/24-519", Licence: "CC BY-SA 4.0", Credit: "Score typeset by Nikos Kouremenos for the Mutopia Project, from Christian Mondrup's piano version", High: Bow, Low: Pluck},
	{ID: "fantaisie-impromptu", Composer: "Frédéric Chopin", Title: "Fantaisie-Impromptu, Op. 66", Moods: []string{"lively"}, Source: "Mutopia Project, 2009/09/05-1693", Licence: "Public domain", Credit: "Score typeset by Guy D. Lederfein for the Mutopia Project", High: Keys, Low: Keys},
	{ID: "bald-mountain", Composer: "Modest Mussorgsky", Title: "Night on Bald Mountain, the opening", Moods: []string{"stormy"}, Source: "Mutopia Project, 2013/12/08-1892", Licence: "CC BY 3.0", Credit: "Score typeset by Robert Clausecker for the Mutopia Project, from Konstantin Chernov's piano version", High: Horn, Low: Keys},
	{ID: "summer-storm", Composer: "Antonio Vivaldi", Title: "Summer, from The Four Seasons, the storm", Moods: []string{"stormy", "lively"}, Source: "Mutopia Project, 2010/02/08-336", Licence: "CC BY-SA 3.0", Credit: "Score typeset for the Mutopia Project by someone who asks not to be named", High: Bow, Low: Pluck},
	{ID: "danse-macabre", Composer: "Camille Saint-Saëns", Title: "Danse macabre, the two main tunes", Moods: []string{"lively", "merry"}, Source: "Durand, Paris, 1890 (plate 2288), scanned by the University of Toronto", Licence: "Public domain", Credit: "Copied out from the old printed score for this game, from H. Cramer's piano version", High: Bow, Low: Pluck},
}

// Named is the piece with an ID, or nil.
func Named(id string) *Piece {
	for i := range Pieces {
		if Pieces[i].ID == id {
			return &Pieces[i]
		}
	}
	return nil
}

//go:embed pieces.bin
var packed []byte

// Tick is the smallest step of time in a piece, in seconds.
const Tick = .005

// Note is one note of a piece. Times are in ticks from its start.
type Note struct {
	At, Long int32
	Pitch    int32 // 60 is middle C.
	Loud     int32 // Up to 127.
	On       int32 // The instrument.
}

var errPacked = errors.New("pieces.bin isn't whole")

// Notes gives a piece's notes in the order they start, where its phrases begin,
// and how long it is before it goes round again, in ticks.
func (p *Piece) Notes() (notes []Note, phrases []int32, long int32, err error) {
	rest, n := packed, 0
	for i := range Pieces {
		if Pieces[i].ID == p.ID {
			n = i
		}
	}
	next := func() int32 {
		v, size := binary.Uvarint(rest)
		if size <= 0 {
			err = errPacked
			return 0
		}
		rest = rest[size:]
		return int32(v)
	}
	for range n + 1 {
		notes, phrases = notes[:0], phrases[:0]
		long = next()
		at := int32(0)
		for range next() {
			at += next()
			phrases = append(phrases, at)
			if err != nil {
				return nil, nil, 0, err
			}
		}
		at = 0
		for range next() {
			at += next()
			note := Note{At: at, Long: next(), Pitch: next(), Loud: next(), On: int32(p.High)}
			if note.Loud >= 128 { // The lower part.
				note.Loud, note.On = note.Loud-128, int32(p.Low)
			}
			notes = append(notes, note)
			if err != nil {
				return nil, nil, 0, err
			}
		}
	}
	return notes, phrases, long, nil
}

// Lasts is how long it takes to play, once through.
func (p *Piece) Lasts() time.Duration {
	_, _, long, err := p.Notes()
	if err != nil {
		return 0
	}
	return time.Duration(float64(long) * Tick * float64(time.Second))
}
