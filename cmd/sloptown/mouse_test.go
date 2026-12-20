// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/eiannone/keyboard"
)

// Keys and the mouse come apart from a terminal's bytes, however they're cut
// up, and a key nobody knows does nothing.
func TestReadingTheMouse(t *testing.T) {
	all := "w\x1b[A\x1bOB\x1b[<35;12;7M\x1b[<0;3;4M\x1b[<0;3;4m\x1b[<64;1;1M\x1b[1;2A\x1b[24;80Ré\r\x7f"
	for cut := range len(all) {
		a, left := readKeys([]byte(all[:cut]))
		b, rest := readKeys(append(left, all[cut:]...))
		got := append(a, b...)
		if len(rest) != 0 || len(got) != 9 {
			t.Fatal(cut, len(got), rest)
		}
		if got[0].key.Rune != 'w' || got[1].key.Key != keyboard.KeyArrowUp || got[2].key.Key != keyboard.KeyArrowDown ||
			*got[3].point != (mousePoint{12, 7, false}) || *got[4].point != (mousePoint{3, 4, true}) || got[5].row != 24 ||
			got[6].key.Rune != 'é' || got[7].key.Key != keyboard.KeyEnter || got[8].key.Key != keyboard.KeyBackspace2 {
			t.Fatal(cut, got)
		}
	}
	if got, rest := readKeys([]byte("\x1b\x00")); len(rest) != 0 || len(got) != 2 || got[0].key.Key != keyboard.KeyEsc {
		t.Fatal("Esc on its own", got, rest)
	}
}

// The pointer finds its square of the map last printed, past lines that wrap
// and a prompt that redraws, and finds nothing anywhere else.
func TestThePointerOnTheMap(t *testing.T) {
	var out bytes.Buffer
	s := &screenRows{Writer: &out, cols: func() int { return 10 }}
	grid := "? # #\n# 2 +\n# @ ii"
	io.WriteString(s, "Old map\n"+grid+"\nA line that wraps round\n\x1b[1m"+grid+"\x1b[0m\nAfter it\n\r> look\r\x1b[J> act")
	// The prompt is on row 20; the map's last row is two above it.
	for _, tc := range []struct {
		col, row, x, y int
		ok             bool
	}{{3, 17, 1, 1, true}, {5, 17, 2, 1, true}, {6, 18, 2, 2, true}, {4, 17, 0, 0, false}, {1, 19, 0, 0, false}, {1, 20, 0, 0, false}, {9, 17, 0, 0, false}, {3, 1, 0, 0, false}} {
		x, y, ok := s.onMap(grid, mousePoint{col: tc.col, row: tc.row}, 20)
		if x != tc.x || y != tc.y || ok != tc.ok {
			t.Errorf("%d,%d: %d %d %v, want %d %d %v", tc.col, tc.row, x, y, ok, tc.x, tc.y, tc.ok)
		}
	}
	if _, _, ok := s.onMap("? ? ?", mousePoint{col: 1, row: 17}, 20); ok {
		t.Error("found a map that was never printed")
	}
}

// Resting says what's there without answering the prompt. A click answers it.
// An unknown key leaves the prompt open.
func TestRestingAndClicking(t *testing.T) {
	keys, points := make(chan keyboard.KeyEvent), make(chan mousePoint)
	looked := make(chan mousePoint, 4)
	p := &pointer{points: points, asks: func() {}, look: func(at mousePoint) (string, string) {
		looked <- at
		return "2 porter, sitting", "examine 2"
	}}
	out := &lockedBuffer{}
	type answer struct {
		line string
		err  error
	}
	done := make(chan answer, 1)
	go func() {
		line, _, err := editLine(keys, out, nil, false, nil, nil, new(heldPrompt), p)
		done <- answer{line, err}
	}()
	keys <- keyboard.KeyEvent{Key: keyboard.KeyEsc, Err: errors.New("unknown")}
	points <- mousePoint{col: 1, row: 1}
	points <- mousePoint{col: 2, row: 1} // Passing over the first one.
	select {
	case at := <-looked:
		if at.col != 2 {
			t.Fatal("described somewhere the pointer only passed", at)
		}
	case a := <-done:
		t.Fatal("ended the prompt", a)
	}
	points <- mousePoint{col: 2, row: 1, click: true}
	select {
	case a := <-done:
		if a.line != "examine 2" || a.err != nil {
			t.Fatal(a)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a click did nothing")
	}
	if !bytes.Contains([]byte(out.String()), []byte("You see: 2 porter, sitting")) {
		t.Fatal(out.String())
	}
}
