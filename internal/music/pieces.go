// SPDX-License-Identifier: GPL-3.0-or-later

// Package music is the music there is to hear in Slop Town: the pieces, as notes
// and nothing else, and the instruments that play them (docs/plans/sound.md). Every
// piece is from a score that's openly licensed or out of copyright, and none from a
// recording: library.tsv says where each is from and who's to be thanked for it. It
// knows nothing of the town. Which piece plays, where and who hears it is the
// simulation's.
package music

import (
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Piece is one piece of music, with who is to be thanked for it.
type Piece struct {
	ID              string
	Composer, Title string
	Kind            string   // Classical, folk, jazz and so on.
	Moods           []string // Lively, calm, solemn, merry or stormy.
	Since           int      // The year it was written, or its composer died, or 0 if nobody knows.
	Source          string
	Licence, Credit string
	Parts           []Part // Who it takes to play it.

	lasts    int32 // In ticks.
	from, to int   // Where its notes are in the packed file.
}

// Part is what one person plays of a piece. A pianist's two hands are one part.
type Part struct {
	Name string
	On   Instrument
}

//go:embed library.tsv
var library string

//go:embed pieces.bin
var packed []byte

// Pieces are all there are.
var Pieces = func() []Piece {
	pieces, err := readLibrary(library)
	if err != nil {
		panic(err)
	}
	return pieces
}()

// Heading is the first line of library.tsv.
const Heading = "id\tcomposer\ttitle\tkind\tmoods\tsince\tsource\tlicence\tcredit\tparts\tticks\tbytes"

func readLibrary(text string) ([]Piece, error) {
	head, rows, _ := strings.Cut(text, "\n")
	if head != Heading {
		return nil, errors.New("library.tsv has other columns")
	}
	var out []Piece
	at := 0
	for row := range strings.Lines(rows) {
		f := strings.Split(strings.TrimSuffix(row, "\n"), "\t")
		if len(f) != strings.Count(Heading, "\t")+1 {
			return nil, fmt.Errorf("library.tsv: %q", row)
		}
		p := Piece{ID: f[0], Composer: f[1], Title: f[2], Kind: f[3], Moods: strings.Split(f[4], ","), Source: f[6], Licence: f[7], Credit: f[8]}
		for _, one := range strings.Split(f[9], ",") {
			name, on, _ := strings.Cut(one, ":")
			n, err := strconv.Atoi(on)
			if err != nil || n < 0 || n >= Instruments {
				return nil, fmt.Errorf("library.tsv: %s has a part on %q", p.ID, on)
			}
			p.Parts = append(p.Parts, Part{name, Instrument(n)})
		}
		var numbers [3]int
		for i, text := range []string{f[5], f[10], f[11]} {
			n, err := strconv.Atoi(text)
			if err != nil || n < 0 {
				return nil, fmt.Errorf("library.tsv: %s: %q", p.ID, text)
			}
			numbers[i] = n
		}
		p.Since, p.lasts = numbers[0], int32(numbers[1])
		p.from, p.to = at, at+numbers[2]
		at = p.to
		out = append(out, p)
	}
	return out, nil
}

// Row is a piece's line in library.tsv, with how many bytes its notes take.
func (p Piece) Row(ticks int32, bytes int) string {
	var parts []string
	for _, q := range p.Parts {
		parts = append(parts, q.Name+":"+strconv.Itoa(int(q.On)))
	}
	return strings.Join([]string{p.ID, p.Composer, p.Title, p.Kind, strings.Join(p.Moods, ","), strconv.Itoa(p.Since), p.Source, p.Licence, p.Credit, strings.Join(parts, ","), strconv.Itoa(int(ticks)), strconv.Itoa(bytes)}, "\t")
}

// Named is the piece with an ID, or nil.
func Named(id string) *Piece {
	i := slices.IndexFunc(Pieces, func(p Piece) bool { return p.ID == id })
	if i < 0 {
		return nil
	}
	return &Pieces[i]
}

// Find is a piece by its ID, or by its title or some of it, or nil.
func Find(said string) *Piece {
	if p := Named(said); p != nil {
		return p
	}
	plain := func(s string) string {
		return " " + strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) }), " ")
	}
	want := plain(said)
	if want == " " {
		return nil
	}
	for _, is := range []func(string) bool{func(t string) bool { return t == want }, func(t string) bool { return strings.Contains(t, want) }} {
		if i := slices.IndexFunc(Pieces, func(p Piece) bool { return is(plain(p.Title)) }); i >= 0 {
			return &Pieces[i]
		}
	}
	return nil
}

// Tick is the smallest step of time in a piece, in seconds.
const Tick = .005

// Note is one note of a piece. Times are in ticks from its start.
type Note struct {
	At, Long int32
	Pitch    int32 // 60 is middle C.
	Loud     int32 // Up to 127.
	Part     int32 // Whose it is.
}

var errPacked = errors.New("pieces.bin isn't whole")

// Pack puts a piece's notes, in the order they start, into bytes.
func Pack(notes []Note, phrases []int32, long int32) []byte {
	var out []byte
	put := func(v int32) { out = binary.AppendUvarint(out, uint64(v)) }
	put(long)
	put(int32(len(phrases)))
	was := int32(0)
	for _, p := range phrases {
		put(p - was)
		was = p
	}
	put(int32(len(notes)))
	was = 0
	for _, n := range notes {
		put(n.At - was)
		put(n.Long)
		put(n.Pitch)
		put(n.Part<<7 | n.Loud)
		was = n.At
	}
	return out
}

// Notes gives a piece's notes in the order they start, where its phrases begin,
// and how long it is before it goes round again, in ticks.
func (p *Piece) Notes() (notes []Note, phrases []int32, long int32, err error) {
	if p.to > len(packed) || p.from >= p.to {
		return nil, nil, 0, errPacked
	}
	rest := packed[p.from:p.to]
	next := func() int32 {
		v, size := binary.Uvarint(rest)
		if size <= 0 || v > 1<<30 {
			err, rest = errPacked, nil
			return 0
		}
		rest = rest[size:]
		return int32(v)
	}
	long = next()
	at := int32(0)
	for n := next(); n > 0 && err == nil; n-- {
		at += next()
		phrases = append(phrases, at)
	}
	at = 0
	for n := next(); n > 0 && err == nil; n-- {
		at += next()
		note := Note{At: at, Long: next(), Pitch: next(), Loud: next()}
		if note.Part, note.Loud = note.Loud>>7, note.Loud&127; int(note.Part) >= len(p.Parts) {
			err = errPacked
		}
		notes = append(notes, note)
	}
	if err != nil || len(rest) > 0 {
		return nil, nil, 0, errPacked
	}
	return notes, phrases, long, nil
}

// Lasts is how long it takes to play, once through.
func (p *Piece) Lasts() time.Duration {
	return time.Duration(float64(p.lasts) * Tick * float64(time.Second))
}
