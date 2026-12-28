// SPDX-License-Identifier: GPL-3.0-or-later
package music

import (
	"bytes"
	"encoding/binary"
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
	sources, seen := strings.ToLower(string(b)), map[string]bool{}
	for i := range Pieces {
		p := &Pieces[i]
		if seen[p.ID] || p.Composer == "" || p.Source == "" || p.Credit == "" || len(p.Moods) == 0 || !slices.Contains(allowed, p.Licence) || Named(p.ID) != p {
			t.Errorf("%+v", p)
		}
		seen[p.ID] = true
		if title, _, _ := strings.Cut(strings.ToLower(p.Title), ","); !strings.Contains(sources, title) || !strings.Contains(sources, strings.ToLower(p.Licence)) {
			t.Errorf("%s isn't in SOURCES.txt", p.Title)
		}
		notes, _, long, err := p.Notes()
		if err != nil || len(notes) < 200 || p.Lasts() < 30*time.Second {
			t.Fatal(p.ID, len(notes), p.Lasts(), err)
		}
		at := int32(0)
		for _, n := range notes {
			if n.At < at || n.At >= long || n.Pitch < 24 || n.Pitch > 105 || n.Loud < 1 || n.Loud > 127 || n.Long < 1 {
				t.Fatalf("%s: %+v", p.ID, n)
			}
			at = n.At
		}
		t.Log(p.ID, len(notes), p.Lasts())
	}
	if Named("nothing") != nil {
		t.Error("a piece nobody wrote")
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
