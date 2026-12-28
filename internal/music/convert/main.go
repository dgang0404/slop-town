// SPDX-License-Identifier: GPL-3.0-or-later

// Convert adds scores to the game's library of music: library.tsv, which says what
// each piece is and who's to be thanked for it, and pieces.bin, their notes.
//
//	go run ./internal/music/convert <list.json> <folder of MIDI files>
//
// The list is what the Mutopia Project's index and pages say of each piece, one for
// each ID.mid in the folder. A piece already in the library is left as it is, so it
// needs running only when there are more. Only scores under a licence the game may
// use are taken (docs/decisions/0004), and only music that's out of copyright.
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/dgang0404/slop-town/internal/music"
)

// told is what the list says of a piece.
type told struct {
	ID                                                     int
	Title, By, Opus, Inst, Year, Style, Arr, Lic, Mid, Who string
	Num                                                    string // The Mutopia Project's own number for it.
}

var licences = map[string]string{
	"Public Domain":                    "Public domain",
	"Creative Commons Attribution 3.0": "CC BY 3.0", "Creative Commons Attribution 4.0": "CC BY 4.0",
	"Creative Commons Attribution-ShareAlike 3.0": "CC BY-SA 3.0", "Creative Commons Attribution-ShareAlike 4.0": "CC BY-SA 4.0",
}

const (
	shortest, longest = 15, 600 // Seconds.
	fewest            = 40      // Notes.
	outOfCopyright    = 1930    // Written or its composer dead by then.
)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 3 {
		log.Fatal("say where the list is, and which folder the scores are in")
	}
	b, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	var list []told
	if err := json.Unmarshal(b, &list); err != nil {
		log.Fatal(err)
	}
	rows, packed := []string{music.Heading}, []byte{}
	have := map[string]bool{}
	for i := range music.Pieces {
		p := &music.Pieces[i]
		notes, phrases, long, err := p.Notes()
		if err != nil {
			log.Fatal(p.ID, err)
		}
		one := music.Pack(notes, phrases, long)
		rows, packed = append(rows, p.Row(long, len(one))), append(packed, one...)
		have[p.ID], have[p.Source] = true, true
	}
	left := map[string]int{}
	for _, t := range list {
		p, notes, phrases, long, err := piece(t)
		if err != nil {
			left[err.Error()]++
			continue
		}
		if have[p.Source] {
			continue
		}
		for n, id := 2, p.ID; have[p.ID]; n++ {
			p.ID = fmt.Sprintf("%s-%d", id, n)
		}
		have[p.ID], have[p.Source] = true, true
		one := music.Pack(notes, phrases, long)
		rows, packed = append(rows, p.Row(long, len(one))), append(packed, one...)
	}
	for _, why := range slices.Sorted(maps.Keys(left)) {
		fmt.Printf("left out %d: %s\n", left[why], why)
	}
	fmt.Printf("%d pieces, %d KB\n", len(rows)-1, len(packed)/1024)
	for name, data := range map[string][]byte{"library.tsv": []byte(strings.Join(rows, "\n") + "\n"), "pieces.bin": packed} {
		if err := os.WriteFile(filepath.Join("internal", "music", name), data, 0o644); err != nil {
			log.Fatal(err)
		}
	}
}

var (
	died  = regexp.MustCompile(`(\d{4})\)$`)
	dates = regexp.MustCompile(`\s*\([^()]*\)$`)
	year  = regexp.MustCompile(`\b1[4-9]\d\d\b`)
	plain = regexp.MustCompile(`[^a-z0-9]+`)
)

func piece(t told) (p music.Piece, notes []music.Note, phrases []int32, long int32, err error) {
	tidy := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	p = music.Piece{Title: tidy(t.Title), Composer: tidy(dates.ReplaceAllString(t.By, "")), Kind: strings.ToLower(tidy(t.Style)), Source: "Mutopia Project, " + t.Num, Licence: licences[t.Lic]}
	switch p.Composer {
	case "ditional":
		p.Composer = "Traditional"
	case "nymous":
		p.Composer = "Anonymous"
	}
	if p.Licence == "" || t.Num == "" || t.Who == "" {
		return p, nil, nil, 0, errors.New("no licence, number or name to thank")
	}
	if opus := tidy(t.Opus); opus != "" && !strings.Contains(p.Title, opus) {
		p.Title += ", " + opus
	}
	if m := year.FindString(t.Year); m != "" {
		p.Since, _ = strconv.Atoi(m)
	} else if m := died.FindStringSubmatch(t.By); m != nil {
		p.Since, _ = strconv.Atoi(m[1])
	}
	if p.Since > outOfCopyright {
		return p, nil, nil, 0, errors.New("perhaps still in copyright")
	}
	who, _, _ := strings.Cut(tidy(t.Who), "@") // Never anybody's address.
	p.Credit = "Score typeset by " + who + " for the Mutopia Project"
	if arr := tidy(t.Arr); arr != "" && arr != "n/a" {
		p.Credit += ", " + arr
	}
	b, err := os.ReadFile(filepath.Join(os.Args[2], strconv.Itoa(t.ID)+".mid"))
	if err != nil {
		return p, nil, nil, 0, errors.New("no MIDI file")
	}
	score, err := read(b)
	if err != nil {
		return p, nil, nil, 0, err
	}
	p.Parts, notes, phrases, long = score.shared(strings.TrimPrefix(tidy(t.Inst), "for "))
	if lasts := float64(long) * music.Tick; lasts < shortest || lasts > longest || len(notes) < fewest {
		return p, nil, nil, 0, errors.New("too short or too long")
	}
	p.Moods = moods(notes, long)
	p.ID = strings.Trim(plain.ReplaceAllString(strings.ToLower(unaccented(p.Title)), "-"), "-")
	if len(p.ID) > 48 {
		p.ID = strings.TrimRight(p.ID[:48], "-")
	}
	if p.ID == "" {
		p.ID = "piece-" + strconv.Itoa(t.ID)
	}
	return p, notes, phrases, long, nil
}

func unaccented(s string) string {
	return strings.Map(func(r rune) rune {
		for _, set := range []string{"aàáâäãåā", "cçč", "eèéêëē", "iìíîïī", "nñ", "oòóôöõøō", "sš", "uùúûüū", "yýÿ", "zžż"} {
			if strings.ContainsRune(set, unicode.ToLower(r)) {
				return rune(set[0])
			}
		}
		return r
	}, s)
}

// made is who plays with each of a MIDI file's 128 sounds: what the part is called
// and what it's played on, for the first so many up to each number.
var made = []struct {
	to   int
	name string
	on   music.Instrument
}{
	{5, "Piano", music.Keys}, {7, "Harpsichord", music.Harpsichord}, {15, "Bells", music.Box}, {23, "Organ", music.Organ}, {31, "Guitar", music.Pluck},
	{39, "Bass", music.Pluck}, {40, "Violin", music.Bow}, {41, "Viola", music.Bow}, {42, "Cello", music.Bow}, {43, "Double bass", music.Bow}, {44, "Strings", music.Bow},
	{46, "Harp", music.Pluck}, {47, "Drums", music.Pluck}, {51, "Strings", music.Bow}, {54, "Voice", music.Voice}, {55, "Strings", music.Bow}, {56, "Trumpet", music.Brass}, {57, "Trombone", music.Brass}, {58, "Tuba", music.Brass},
	{59, "Trumpet", music.Brass}, {60, "Horn", music.Horn}, {63, "Brass", music.Brass}, {67, "Saxophone", music.Reed}, {69, "Oboe", music.Reed}, {70, "Bassoon", music.Reed},
	{71, "Clarinet", music.Reed}, {74, "Flute", music.Pipe}, {79, "Pipe", music.Pipe}, {103, "Strings", music.Bow}, {127, "Koto", music.Pluck},
}

// said is what a score's page calls its instruments, for the files that don't say.
// The first that fits is it.
var said = []struct {
	word, name string
	on         music.Instrument
}{
	{"shamisen", "Shamisen", music.Pluck}, {"koto", "Koto", music.Pluck}, {"guitar", "Guitar", music.Pluck}, {"lute", "Lute", music.Pluck}, {"harp,", "Harp", music.Pluck},
	{"organ", "Organ", music.Organ}, {"harmonium", "Harmonium", music.Organ}, {"harpsichord", "Harpsichord", music.Harpsichord},
	{"viola", "Viola", music.Bow}, {"violin", "Violin", music.Bow}, {"cello", "Cello", music.Bow}, {"clarinet", "Clarinet", music.Reed}, {"oboe", "Oboe", music.Reed},
	{"horn", "Horn", music.Horn}, {"trumpet", "Trumpet", music.Brass}, {"brass", "Brass", music.Brass}, {"flute", "Flute", music.Pipe}, {"recorder", "Recorder", music.Pipe},
	{"piano", "Piano", music.Keys}, {"choir", "Voice", music.Voice}, {"voice", "Voice", music.Voice},
}

// oneHasBoth are played with two hands, or by one person however many staves they're
// written on.
var oneHasBoth = []string{"Piano", "Harpsichord", "Organ", "Harmonium", "Guitar", "Lute", "Koto", "Shamisen", "Harp"}

// named is who plays each of so many staves that don't say, from what the score's
// page calls its instruments: a singer's or a fiddler's lines come first, and a
// piano's or an organ's two last.
func named(inst string, staves int) []music.Part {
	var tune []music.Part
	under := music.Part{}
	for _, w := range said {
		part := music.Part{Name: w.name, On: w.on}
		switch {
		case !strings.Contains(inst+",", w.word) || slices.Contains(tune, part):
		case !slices.Contains(oneHasBoth, w.name):
			tune = append(tune, part)
		case under.Name == "":
			under = part
		}
	}
	slices.SortStableFunc(tune, func(a, b music.Part) int { // In the order the page has them.
		return strings.Index(inst, strings.ToLower(a.Name)) - strings.Index(inst, strings.ToLower(b.Name))
	})
	if under.Name == "" && len(tune) == 0 {
		under = music.Part{Name: "Piano", On: music.Keys}
	}
	first := staves // How many staves are the tune's.
	if len(tune) == 0 {
		first = 0
	} else if under.Name != "" {
		first = max(1, staves-2)
	}
	out := make([]music.Part, staves)
	for i := range out {
		out[i] = under
		if i < first {
			out[i] = tune[min(i*len(tune)/first, len(tune)-1)]
		}
	}
	return out
}

// shared is the score as notes, each belonging to somebody.
func (s *score) shared(inst string) (parts []music.Part, notes []music.Note, phrases []int32, long int32) {
	inst = strings.ToLower(inst)
	var quiet []int // The tracks that don't say what they're for.
	for _, track := range slices.Sorted(maps.Keys(s.tracks)) {
		if s.tracks[track] < 0 {
			quiet = append(quiet, track)
		}
	}
	unsaid := named(inst, len(quiet))
	twoOf := strings.Contains(inst, "duet") || strings.Contains(inst, "2 guitars")
	whose := map[int]int{} // From a track to its part.
	count := map[string]int{}
	for _, track := range slices.Sorted(maps.Keys(s.tracks)) {
		var part music.Part
		if at := slices.Index(quiet, track); at >= 0 {
			part = unsaid[at]
			if twoOf && len(quiet) > 1 { // Half the staves each, though it's the same instrument.
				if part.Name += " 1"; at >= len(quiet)/2 {
					part.Name = strings.TrimSuffix(part.Name, "1") + "2"
				}
				if had := slices.Index(parts, part); had >= 0 {
					whose[track] = had
					continue
				}
			}
		}
		if sound := s.tracks[track]; sound >= 0 {
			for _, m := range made {
				if sound <= m.to {
					part = music.Part{Name: m.name, On: m.on}
					break
				}
			}
		}
		if slices.Contains(oneHasBoth, part.Name) {
			if at := slices.Index(parts, part); at >= 0 {
				whose[track] = at
				continue
			}
		}
		whose[track] = len(parts)
		count[part.Name]++
		parts = append(parts, part)
	}
	nth := map[string]int{}
	for i, p := range parts {
		if count[p.Name] > 1 {
			nth[p.Name]++
			parts[i].Name = fmt.Sprintf("%s %d", p.Name, nth[p.Name])
		}
	}
	ticks := func(at float64) int32 { return int32(math.Round(s.seconds(at) / music.Tick)) }
	long = ticks(s.end)
	loudest := 1
	for _, n := range s.notes {
		loudest = max(loudest, n.loud)
	}
	seen := map[[3]int32]int{}
	for _, n := range s.notes {
		if n.pitch < 24 || n.pitch > 105 {
			continue
		}
		note := music.Note{At: ticks(n.from), Pitch: int32(n.pitch), Loud: int32(max(1, n.loud*127/loudest)), Part: int32(whose[n.track])}
		note.Long = max(1, ticks(n.to)-note.At)
		key := [3]int32{note.At, note.Pitch, note.Part}
		if at, two := seen[key]; two { // Two on the same note at once are played as one.
			notes[at].Long = max(notes[at].Long, note.Long)
			continue
		}
		seen[key] = len(notes)
		if note.At < long {
			notes = append(notes, note)
		}
	}
	slices.SortStableFunc(notes, func(a, b music.Note) int { return int(a.At - b.At) })
	for at := 0.; at < s.end; at += s.bar * 4 { // Four bars to a phrase, near enough.
		phrases = append(phrases, ticks(at))
	}
	return parts, notes, phrases, long
}

// moods goes by how busy a piece is and whether it's in a minor key.
func moods(notes []music.Note, long int32) []string {
	var sounded [12]float64
	at, starts := int32(-1), 0
	for _, n := range notes {
		sounded[n.Pitch%12] += float64(n.Long)
		if n.At != at {
			starts++
			at = n.At
		}
	}
	major := [12]float64{6.35, 2.23, 3.48, 2.33, 4.38, 4.09, 2.52, 5.19, 2.39, 3.66, 2.29, 2.88} // How much each note belongs in a key (Krumhansl and Kessler, 1982).
	minor := [12]float64{6.33, 2.68, 3.52, 5.38, 2.60, 3.53, 2.54, 4.75, 3.98, 2.69, 3.34, 3.17}
	best, sad := math.Inf(-1), false
	for key := range 12 {
		for i, belongs := range [2][12]float64{major, minor} {
			if fit := alike(sounded, belongs, key); fit > best {
				best, sad = fit, i == 1
			}
		}
	}
	quick := float64(starts) / (float64(long) * music.Tick)
	switch {
	case quick >= 6 && sad:
		return []string{"stormy", "lively"}
	case quick >= 6:
		return []string{"lively", "merry"}
	case quick >= 3.5 && sad:
		return []string{"lively"}
	case quick >= 3.5:
		return []string{"merry"}
	case sad:
		return []string{"solemn"}
	}
	return []string{"calm"}
}

// alike is how closely the notes sounded follow a key's, from -1 to 1.
func alike(sounded, belongs [12]float64, key int) float64 {
	var a, b float64
	for i := range 12 {
		a += sounded[i] / 12
		b += belongs[i] / 12
	}
	var both, one, other float64
	for i := range 12 {
		x, y := sounded[(i+key)%12]-a, belongs[i]-b
		both, one, other = both+x*y, one+x*x, other+y*y
	}
	return both / math.Sqrt(one*other+1e-9)
}

type note struct {
	from, to           float64 // In beats.
	pitch, loud, track int
}

type score struct {
	notes    []note
	tracks   map[int]int // Each track with notes in it, and its sound, or -1 if it doesn't say.
	tempos   []tempo
	end, bar float64
}

type tempo struct{ at, seconds float64 } // Seconds a beat, from a beat on.

func (s *score) seconds(at float64) (sum float64) {
	for i, t := range s.tempos {
		to := at
		if i+1 < len(s.tempos) {
			to = min(at, s.tempos[i+1].at)
		}
		sum += max(0, to-t.at) * t.seconds
	}
	return sum
}

var errScore = errors.New("it isn't a whole MIDI file")

// read takes the notes out of a MIDI file.
func read(b []byte) (s *score, err error) {
	defer func() {
		if recover() != nil { // It ran off the end.
			s, err = nil, errScore
		}
	}()
	if !bytes.HasPrefix(b, []byte("MThd")) || b[12]&128 != 0 {
		return nil, errScore
	}
	beat := float64(binary.BigEndian.Uint16(b[12:]))
	s = &score{tracks: map[int]int{}, tempos: []tempo{{0, .5}}, bar: 4}
	b = b[14:]
	for track := 0; len(b) > 0; track++ {
		size := binary.BigEndian.Uint32(b[4:])
		t := b[8 : 8+size]
		b = b[8+size:]
		varied := func() (v int) {
			for {
				c := t[0]
				t = t[1:]
				v = v<<7 | int(c&127)
				if c < 128 {
					return v
				}
			}
		}
		at, was, sound := 0.0, byte(0), -1
		down := map[int][]int{}
		for len(t) > 0 {
			at += float64(varied()) / beat
			kind := t[0]
			if kind < 128 {
				kind = was
			} else {
				t = t[1:]
			}
			switch {
			case kind == 0xff:
				what := t[0]
				t = t[1:]
				n := varied()
				if what == 0x51 {
					s.tempos = append(s.tempos, tempo{at, float64(int(t[0])<<16|int(t[1])<<8|int(t[2])) / 1e6})
				}
				if what == 0x58 && at == 0 {
					s.bar = float64(t[0]) * 4 / math.Pow(2, float64(t[1]))
				}
				t = t[n:]
			case kind >= 0xf0:
				t = t[varied():]
			default:
				was = kind
				if kind&15 == 9 && kind>>4 < 12 { // Drums, by number and not by pitch.
					t = t[2:]
					continue
				}
				switch kind >> 4 {
				case 8, 9:
					key, loud := int(kind&15)<<8|int(t[0]), int(t[1])
					t = t[2:]
					if on := down[key]; len(on) > 0 && (kind>>4 == 8 || loud == 0) {
						s.notes[on[0]].to = at
						down[key] = on[1:]
					} else if kind>>4 == 9 && loud > 0 {
						down[key] = append(on, len(s.notes))
						s.notes = append(s.notes, note{at, at + .25, key & 127, loud, track})
						s.tracks[track] = sound
					}
				case 0xc:
					sound = int(t[0])
					t = t[1:]
				case 0xd:
					t = t[1:]
				default:
					t = t[2:]
				}
			}
		}
	}
	for _, n := range s.notes {
		s.end = max(s.end, n.to)
	}
	s.bar = max(1, s.bar)
	slices.SortStableFunc(s.tempos, func(a, b tempo) int {
		if a.at < b.at {
			return -1
		} else if a.at > b.at {
			return 1
		}
		return 0
	})
	return s, nil
}
