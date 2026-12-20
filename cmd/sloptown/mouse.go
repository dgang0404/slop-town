// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/eiannone/keyboard"

	"github.com/dgang0404/slop-town/internal/view"
)

// The mouse (docs/plans/terminal.md, step 3). Resting the pointer on the map
// says what's plainly there in one line on the prompt, which costs no time and
// leaves nothing in the scrollback. A click examines it, as typing examine
// would. Nothing needs the mouse.
//
// On the page it's on from the start. In a terminal it waits for "mouse on",
// since a terminal that reports the mouse gives up its scroll wheel and
// selecting text while it does, and the scrollback is the player's record.

// mouseRest is how long the pointer rests on something before it's described.
const mouseRest = 500 * time.Millisecond

// mousePoint is where the pointer is, from 1 at the top left.
type mousePoint struct {
	col, row int
	click    bool
}

// pointer is the mouse at a prompt.
type pointer struct {
	points <-chan mousePoint
	asks   func()                            // Finds which row the prompt is on.
	look   func(mousePoint) (string, string) // What's there, and the command that looks closer.
}

// terminalKeys is one thing read from a terminal that reports the mouse.
type terminalKey struct {
	key   keyboard.KeyEvent
	point *mousePoint
	row   int // The cursor's row, when the terminal was asked.
}

var (
	mouseReport  = regexp.MustCompile(`^\x1b\[<(\d+);(\d+);(\d+)([Mm])`)
	cursorReport = regexp.MustCompile(`^\x1b\[(\d+);\d+R`)
	otherEscape  = regexp.MustCompile(`^\x1b(\[[0-?]*[ -/]*[@-~]|O.)`)
	halfEscape   = regexp.MustCompile(`^\x1b(\[[0-?]*[ -/]*|O|)$`)
)

// readKeys takes what it can from the bytes a terminal has sent, and returns
// the rest: part of an escape code or of a letter, still arriving.
func readKeys(in []byte) ([]terminalKey, []byte) {
	var out []terminalKey
	for len(in) > 0 {
		if in[0] == 0x1b {
			if m := mouseReport.FindSubmatch(in); m != nil {
				button, _ := strconv.Atoi(string(m[1]))
				col, _ := strconv.Atoi(string(m[2]))
				row, _ := strconv.Atoi(string(m[3]))
				switch moving := button&32 != 0; {
				case button >= 64: // The wheel.
				case moving || button&3 == 0 && m[4][0] == 'M':
					out = append(out, terminalKey{point: &mousePoint{col, row, !moving}})
				}
				in = in[len(m[0]):]
				continue
			}
			if m := cursorReport.FindSubmatch(in); m != nil {
				row, _ := strconv.Atoi(string(m[1]))
				out = append(out, terminalKey{row: row})
				in = in[len(m[0]):]
				continue
			}
			if halfEscape.Match(in) {
				return out, in
			}
			if code := otherEscape.Find(in); code != nil {
				switch string(code[1:]) {
				case "[A", "OA":
					out = append(out, terminalKey{key: keyboard.KeyEvent{Key: keyboard.KeyArrowUp}})
				case "[B", "OB":
					out = append(out, terminalKey{key: keyboard.KeyEvent{Key: keyboard.KeyArrowDown}})
				}
				in = in[len(code):] // Other keys do nothing.
				continue
			}
			out = append(out, terminalKey{key: keyboard.KeyEvent{Key: keyboard.KeyEsc}})
			in = in[1:]
			continue
		}
		if in[0] <= ' ' || in[0] == 0x7f {
			out = append(out, terminalKey{key: keyboard.KeyEvent{Key: keyboard.Key(in[0])}})
			in = in[1:]
			continue
		}
		if !utf8.FullRune(in) {
			return out, in
		}
		r, n := utf8.DecodeRune(in)
		if r != utf8.RuneError {
			out = append(out, terminalKey{key: keyboard.KeyEvent{Rune: r}})
		}
		in = in[n:]
	}
	return out, nil
}

// screenRows remembers the rows last written to the terminal, so that the
// pointer can be matched to the map standing among them.
type screenRows struct {
	io.Writer
	cols func() int
	mu   sync.Mutex
	rows []string
	line []rune
	at   int
	code []byte // An escape code still arriving.
}

const rowsKept = 400

func (s *screenRows) Write(p []byte) (int, error) {
	s.mu.Lock()
	cols := s.cols()
	for _, r := range string(p) {
		s.put(r, cols)
	}
	s.mu.Unlock()
	return s.Writer.Write(p)
}

func (s *screenRows) put(r rune, cols int) {
	if len(s.code) > 0 {
		s.code = append(s.code, string(r)...)
		if len(s.code) == 2 && r == '[' || r < '@' {
			return
		}
		n := 1
		fmt.Sscanf(string(s.code), "\x1b[%d", &n)
		switch r {
		case 'A':
			for ; n > 0 && len(s.rows) > 0; n-- {
				s.line = []rune(s.rows[len(s.rows)-1])
				s.rows = s.rows[:len(s.rows)-1]
			}
		case 'J':
			if strings.HasPrefix(string(s.code), "\x1b[2") {
				s.rows, s.line, s.at = nil, nil, 0
			} else {
				s.line = s.line[:min(s.at, len(s.line))]
			}
		}
		s.code = nil
		return
	}
	newline := func() {
		s.rows = append(s.rows, string(s.line))
		if len(s.rows) > rowsKept {
			s.rows = append([]string(nil), s.rows[len(s.rows)-rowsKept/2:]...)
		}
		s.line, s.at = nil, 0
	}
	switch r {
	case 0x1b:
		s.code = []byte{0x1b}
	case '\r':
		s.at = 0
	case '\n':
		newline()
	default:
		if cols > 0 && s.at >= cols {
			newline()
		}
		for len(s.line) <= s.at {
			s.line = append(s.line, ' ')
		}
		s.line[s.at] = r
		s.at++
	}
}

// onMap finds which square of the map a point is on. cursor is the row the
// prompt stands on, and grid is the map as it was printed.
func (s *screenRows) onMap(grid string, at mousePoint, cursor int) (x, y int, ok bool) {
	want := strings.Split(strings.Trim(grid, "\n"), "\n")
	if grid == "" || cursor <= 0 {
		return 0, 0, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	under := len(s.rows) - (cursor - at.row)
	if under < 0 || under >= len(s.rows) {
		return 0, 0, false
	}
	for top := under; top >= 0 && under-top < len(want); top-- {
		if top+len(want) > len(s.rows) {
			continue
		}
		same := true
		for i, line := range want {
			if strings.TrimRight(s.rows[top+i], " ") != strings.TrimRight(line, " ") {
				same = false
				break
			}
		}
		if !same {
			continue
		}
		// Each square is a word of the row. The gaps belong to neither.
		square, inside := -1, false
		for i, r := range []rune(want[under-top]) {
			if r == ' ' {
				inside = false
				continue
			}
			if !inside {
				square, inside = square+1, true
			}
			if i == at.col-1 {
				return square, under - top, true
			}
		}
		return 0, 0, false
	}
	return 0, 0, false
}

// mouseSetting is whether the mouse does anything, on the page and here.
type mouseSetting struct{ page, terminal bool }

// lookAt is what the pointer is on, in the scene as it is now.
func (s townSession) lookAt(at mousePoint, cursor int) (text, command string) {
	town := sessionTown(s)
	if town == nil || s.screen == nil || s.observe == nil || s.available == nil {
		return "", ""
	}
	scene, err := s.observe()
	if err != nil {
		return "", ""
	}
	x, y, ok := s.screen.onMap(scene.Grid, at, cursor)
	if !ok {
		return "", ""
	}
	squares, err := town.Squares(s.scope, s.player)
	if err != nil {
		return "", ""
	}
	options, err := town.AvailableActions(s.scope, s.player)
	if err != nil {
		return "", ""
	}
	for _, look := range view.Looks(squares, scene.People, options) {
		if look.X != x || look.Y != y {
			continue
		}
		if len(look.Examine) > 0 {
			c := look.Examine[0]
			if command = "examine the " + c.Label; c.Tag != "" {
				command = "examine " + c.Tag
			}
		}
		return look.Text, command
	}
	return "", ""
}

// setMouse turns the mouse on or off, and says what that does here.
func (s townSession) setMouse(line string, input *lineInput) string {
	m := s.mouse
	if m == nil {
		return "There's no map to point at here."
	}
	was := *m
	switch line {
	case "mouse on":
		m.page = true
		if s.screen != nil && input.mouseOn(s) {
			m.terminal = true
		}
	case "mouse off":
		m.page = false
		input.mouseOff()
		m.terminal = false
	}
	if *m != was && s.refreshMap != nil {
		s.refreshMap()
	}
	switch {
	case m.terminal:
		return "The mouse is on. Rest the pointer on the map to see what's there, or click to examine it, which takes a turn. The scroll wheel and selecting text need Shift held while it's on. Type mouse off to stop."
	case m.page && s.web != nil:
		return "The mouse is on for the page's map, where a click opens what you can do with a thing, and off in this terminal. Type mouse on to use it here too, if the terminal can, or mouse off to stop."
	case line == "mouse on":
		return "This terminal can't report the mouse."
	}
	return "The mouse is off. Type mouse on to use it."
}
