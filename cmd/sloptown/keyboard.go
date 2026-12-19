// SPDX-License-Identifier: GPL-3.0-or-later
//go:build linux || darwin || windows

package main

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/view"
	"github.com/eiannone/keyboard"
	"github.com/mattn/go-isatty"
)

// Redirected input/output keeps the line protocol used by scripts.
func keyboardReader(in io.Reader, out io.Writer, web *mapOutput) (readMenuLine, func()) {
	input, ok := in.(*os.File)
	output, okOut := terminalFile(out)
	if !ok || !okOut || !isatty.IsTerminal(input.Fd()) || !isatty.IsTerminal(output.Fd()) {
		return nil, nil
	}
	keys, err := keyboard.GetKeys(32)
	if err != nil {
		return nil, nil
	}
	var draft []rune
	var events <-chan view.TerminalInput
	if web != nil {
		out = output
		events = web.Input
	}
	return func(menu menuSource, repeat bool, timeout <-chan time.Time) (string, *simulation.Scene, error) {
		return editLine(keys, out, menu, repeat, timeout, events, &draft)
	}, func() { keyboard.Close() }
}

func keyLine(keys <-chan keyboard.KeyEvent, out io.Writer, menu menuSource, repeat bool) (string, *simulation.Scene, error) {
	return keyLineUntil(keys, out, menu, repeat, nil)
}

// keyLineUntil reads one line, or gives up with errTimedOut when timeout fires.
func keyLineUntil(keys <-chan keyboard.KeyEvent, out io.Writer, menu menuSource, repeat bool, timeout <-chan time.Time) (string, *simulation.Scene, error) {
	return editLine(keys, out, menu, repeat, timeout, nil, new([]rune))
}

func editLine(keys <-chan keyboard.KeyEvent, out io.Writer, menu menuSource, repeat bool, timeout <-chan time.Time, events <-chan view.TerminalInput, saved *[]rune) (string, *simulation.Scene, error) {
	draft := *saved
	*saved = nil
	var choices []menuChoice
	var scene *simulation.Scene
	index := -1
	type level struct {
		choices []menuChoice
		index   int
	}
	var up []level // The lists above the open one (action_groups.go).
	width := 0
	file, sized := terminalFile(out)
	cols := func() int {
		if !sized {
			return 0
		}
		return columns(file)
	}
	wipe := func() { fmt.Fprint(out, wipeLine(width, cols())) }
	for {
		shown := string(draft)
		if index >= 0 {
			shown = choices[index].label
		}
		size := len([]rune(shown))
		if n := cols(); n > 0 && max(width, size)+2 >= n { // It runs onto another row.
			fmt.Fprintf(out, "%s> %s", wipeLine(width, n), shown)
		} else {
			fmt.Fprintf(out, "\r> %s%s\r> %s", shown, strings.Repeat(" ", max(0, width-size)), shown)
		}
		width = size
		var ev keyboard.KeyEvent
		var ok bool
	waitKey:
		select {
		case event := <-events:
			if event.Menu != nil {
				event.Menu <- menuItems(menu) // The page's Up and Down browse the same choices.
				goto waitKey
			}
			if event.Serve != nil && !event.DrawsLine {
				event.Serve()
				goto waitKey
			}
			wipe()
			if event.Serve != nil {
				event.Serve()
				continue // Redraw the draft or selected menu label after the narration.
			}
			*saved = draft
			return event.Command, nil, nil
		case ev, ok = <-keys:
		case <-timeout:
			fmt.Fprintln(out)
			return "", nil, errTimedOut
		}
		if !ok {
			return "", nil, io.EOF
		}
		if ev.Err != nil {
			return "", nil, ev.Err
		}
		switch ev.Key {
		case keyboard.KeyEnter, keyboard.KeyCtrlJ:
			if index >= 0 && choices[index].items != nil {
				up = append(up, level{choices, index}) // Open it.
				choices = append(slices.Clip(choices[index].items), menuChoice{label: menuBack})
				index = 0
				continue
			}
			if index >= 0 && choices[index].label == menuBack && choices[index].value == "" && len(up) > 0 {
				last := up[len(up)-1]
				up, choices, index = up[:len(up)-1], last.choices, last.index
				continue
			}
			if index >= 0 && choices[index].ask != "" { // Typed the rest of the way.
				wipe()
				fmt.Fprintf(out, "%s, then Enter:\n", choices[index].ask)
				draft, index, up, width = []rune(choices[index].value), -1, nil, 0
				continue
			}
			if events != nil {
				wipe()
			} else {
				fmt.Fprintln(out)
			}
			if index >= 0 {
				return choices[index].value, scene, nil
			}
			return string(draft), nil, nil
		case keyboard.KeyCtrlC, keyboard.KeyCtrlD:
			fmt.Fprintln(out)
			return "", nil, io.EOF
		case keyboard.KeyArrowUp, keyboard.KeyArrowDown:
			if menu == nil {
				continue
			}
			if index < 0 {
				up = nil
				var err error
				choices, scene, err = menu()
				if err != nil {
					return "", nil, err
				}
				if len(choices) == 0 {
					continue
				}
				index = 0
				if repeat {
					// Offer numbers without disclosing the saved answer. The last
					// number extends the list as the player scrolls.
					choices = append(choices, menuChoice{label: "1", value: "1"})
					index = 1
				}
			} else if repeat && ev.Key == keyboard.KeyArrowDown && index == len(choices)-1 {
				n := strconv.Itoa(len(choices))
				choices = append(choices, menuChoice{label: n, value: n})
				index++
			} else if ev.Key == keyboard.KeyArrowDown {
				index = (index + 1) % len(choices)
			} else {
				index = (index + len(choices) - 1) % len(choices)
			}
		case keyboard.KeyEsc:
			if len(up) > 0 { // Back up a level; at the top, back to typing.
				last := up[len(up)-1]
				up, choices, index = up[:len(up)-1], last.choices, last.index
				continue
			}
			index = -1
		case keyboard.KeyBackspace, keyboard.KeyBackspace2:
			index = -1
			if len(draft) > 0 {
				draft = draft[:len(draft)-1]
			}
		case keyboard.KeySpace:
			index = -1
			draft = append(draft, ' ')
		default:
			if unicode.IsPrint(ev.Rune) {
				index = -1
				draft = append(draft, ev.Rune)
			}
		}
	}
}

// wipeLine clears a prompt and what stands after it, and goes back to its
// start. A label longer than the terminal is wide stands on several rows.
func wipeLine(width, cols int) string {
	if cols <= 0 || width+2 < cols {
		return "\r" + strings.Repeat(" ", width+2) + "\r"
	}
	if rows := (width + 1) / cols; rows > 0 {
		return fmt.Sprintf("\r\x1b[%dA\x1b[J", rows)
	}
	return "\r\x1b[J"
}
