// SPDX-License-Identifier: GPL-3.0-or-later
package music

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// allowed are the licences the game may use (docs/decisions/0004).
var allowed = []string{"Public domain", "CC0", "CC BY 3.0", "CC BY 4.0", "CC BY-SA 3.0", "CC BY-SA 4.0"}

func TestPieces(t *testing.T) {
	b, err := os.ReadFile("SOURCES.txt")
	if err != nil {
		t.Fatal(err)
	}
	if len(Pieces) < 600 {
		t.Fatal("not many pieces:", len(Pieces))
	}
	seen, end := map[string]bool{}, 0
	for i := range Pieces {
		p := &Pieces[i]
		if seen[p.ID] || p.ID == "" || p.Composer == "" || p.Title == "" || p.Source == "" || p.Credit == "" || len(p.Moods) == 0 || len(p.Parts) == 0 || p.Since > 1930 || !slices.Contains(allowed, p.Licence) || !strings.Contains(string(b), p.Licence) || Named(p.ID) != p {
			t.Errorf("%+v", p)
		}
		if strings.Contains(p.Credit, "@") {
			t.Error("somebody's address:", p.Credit)
		}
		seen[p.ID] = true
		notes, phrases, long, err := p.Notes()
		if err != nil || len(notes) < 40 || len(phrases) == 0 || p.lasts != long || p.Lasts() < 15*time.Second || p.Lasts() > 11*time.Minute {
			t.Fatal(p.ID, len(notes), p.Lasts(), err)
		}
		at, plays := int32(0), map[int32]bool{}
		for _, n := range notes {
			if n.At < at || n.At >= long || n.Pitch < 24 || n.Pitch > 105 || n.Loud < 1 || n.Loud > 127 || n.Long < 1 {
				t.Fatalf("%s: %+v", p.ID, n)
			}
			at, plays[n.Part] = n.At, true
		}
		if len(plays) != len(p.Parts) {
			t.Errorf("%s: %d parts, and %d play", p.ID, len(p.Parts), len(plays))
		}
		if one := Pack(notes, phrases, long); !bytes.Equal(one, packed[p.from:p.to]) {
			t.Fatal(p.ID, "packs differently")
		}
		end = p.to
	}
	if end != len(packed) {
		t.Error("notes that are nobody's", end, len(packed))
	}
	if Named("nothing") != nil {
		t.Error("a piece nobody wrote")
	}
}

// Every instrument makes a sound, high and low, and none is far louder than another.
func TestEveryInstrument(t *testing.T) {
	for on := range Instrument(Instruments) {
		for _, pitch := range []int{28, 60, 84, 100} {
			sum := 0.0
			got := strike(on, pitch, 1)
			for _, v := range got {
				sum += float64(v) * float64(v)
			}
			if loud := math.Sqrt(sum / float64(len(got))); loud < .005 || loud > .4 || math.IsNaN(loud) {
				t.Errorf("%d at %d is %.4f loud", on, pitch, loud)
			}
		}
	}
}

func TestPlayingAPiece(t *testing.T) {
	p := Named("danse-macabre")
	began := time.Now()
	one, err := p.WAV()
	if err != nil {
		t.Fatal(err)
	}
	t.Log("made in", time.Since(began), len(one)/1024, "KB")
	if two, _ := p.WAV(); !bytes.Equal(one, two) {
		t.Fatal("it came out different")
	}
	if string(one[:4]) != "RIFF" || binary.LittleEndian.Uint32(one[4:]) != uint32(len(one)-8) || binary.LittleEndian.Uint32(one[24:]) != Rate {
		t.Fatal(one[:44])
	}
	if lasts := time.Duration(len(one)-44) * time.Second / (2 * Rate); lasts < p.Lasts() || lasts > p.Lasts()+2*time.Second {
		t.Fatal(lasts, p.Lasts())
	}
	most := int16(0)
	for i := 44; i+1 < len(one); i += 2 {
		most = max(most, int16(binary.LittleEndian.Uint16(one[i:])))
	}
	if most < 10000 || most > 27000 {
		t.Fatal("too quiet or too loud", most)
	}
}
