// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/view"
	"github.com/mattn/go-isatty"
)

// lineInput reads the player's lines for the whole sitting: the keyboard's
// Up and Down menu, typed or piped lines, and the page's buttons. The new-game
// screen and the game share one, so either can be played from either place and
// nothing typed early is lost between them.
type lineInput struct {
	web       *mapOutput
	keys      readMenuLine // Up and Down in a real terminal, or nil.
	closeKeys func()
	in        io.Reader
	out       io.Writer
	moused    bool // The terminal is reporting the mouse (mouse.go).
	lines     *bufio.Scanner
	typed     <-chan string // Lines on a channel, once a prompt can end another way.
	back      []string      // A line the new-game menu left for the preview.
	echoing   bool          // The terminal draws what's typed itself, beside the page.
}

// errLeft is the player closing the keyboard's prompt, with Ctrl-C or Ctrl-D.
var errLeft = errors.New("the player left")

func newLineInput(in io.Reader, out io.Writer, web *mapOutput) *lineInput {
	l := &lineInput{web: web, in: in, out: out, lines: bufio.NewScanner(in)}
	l.lines.Buffer(nil, 1<<20)
	if l.keys, l.closeKeys = keyboardReader(in, out, web); l.keys != nil {
		hint := out
		if f, ok := terminalFile(out); ok && web != nil {
			hint = f
		}
		fmt.Fprintln(hint, "Up/Down: browse · Enter: choose · Esc: return to typing")
	} else if web != nil {
		input, inOK := in.(*os.File)
		output, outOK := terminalFile(out)
		l.echoing = inOK && outOK && isatty.IsTerminal(input.Fd()) && isatty.IsTerminal(output.Fd())
	}
	return l
}

func (l *lineInput) close() {
	if l.keys != nil {
		l.closeKeys()
	}
	if l.web != nil {
		l.web.flush()
	}
}

// mouseOn has the terminal report its mouse at the prompt, and says whether
// it can.
func (l *lineInput) mouseOn(s townSession) bool {
	if l.keys == nil || l.moused {
		return l.moused
	}
	l.closeKeys()
	keys, stop, err := openTerminal()
	if err != nil {
		l.keys, l.closeKeys = keyboardReader(l.in, l.out, l.web)
		return false
	}
	l.keys, l.closeKeys, l.moused = mouseReader(keys, stop, l.out, l.web, s)
	return l.moused
}

func (l *lineInput) mouseOff() {
	if l.moused {
		l.closeKeys()
		l.keys, l.closeKeys = keyboardReader(l.in, l.out, l.web)
		l.moused = false
	}
}

// putBack leaves a line for whoever reads next.
func (l *lineInput) putBack(line string) { l.back = append(l.back, line) }

// read waits for one line. It gives errTimedOut when the limit runs out,
// io.EOF when there's no more input, and errLeft when the player closes the
// prompt.
func (l *lineInput) read(menu menuSource, repeat bool, limit time.Duration) (string, *simulation.Scene, error) {
	if len(l.back) > 0 {
		line := l.back[0]
		l.back = l.back[1:]
		return line, nil, nil
	}
	var timeout <-chan time.Time
	if limit > 0 {
		timeout = time.After(limit)
	}
	if l.keys != nil {
		line, scene, err := l.keys(menu, repeat, timeout)
		if errors.Is(err, io.EOF) {
			err = errLeft
		}
		return line, scene, err
	}
	if l.typed == nil {
		if limit <= 0 && l.web == nil {
			if !l.lines.Scan() {
				return "", nil, endOf(l.lines)
			}
			return l.lines.Text(), nil, nil
		}
		l.typed = scanLines(l.lines)
	}
	var events <-chan view.TerminalInput
	if l.web != nil {
		events = l.web.Input
		l.web.hold = l.echoing
	}
	for {
		select {
		case event := <-events:
			switch {
			case event.Menu != nil:
				event.Menu <- menuItems(menu) // The page's Up and Down (docs/plans/terminal.md, step 2).
			case event.Serve != nil:
				event.Serve()
			default:
				return event.Command, nil, nil
			}
		case line, ok := <-l.typed:
			if l.echoing {
				l.web.flush()
			}
			if !ok {
				return "", nil, endOf(l.lines)
			}
			return line, nil, nil
		case <-timeout:
			return "", nil, errTimedOut
		}
	}
}

func endOf(lines *bufio.Scanner) error {
	if err := lines.Err(); err != nil {
		return err
	}
	return io.EOF
}
