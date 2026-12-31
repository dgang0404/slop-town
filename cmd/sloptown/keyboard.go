// SPDX-License-Identifier: GPL-3.0-or-later
//go:build linux || darwin || windows

package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/view"
	"github.com/eiannone/keyboard"
	"github.com/mattn/go-isatty"
)

// Redirected input/output keeps the line protocol used by scripts.
func keyboardReader(in io.Reader, out io.Writer, web *mapOutput) (readMenuLine, readStartForm, func()) {
	input, ok := in.(*os.File)
	output, okOut := terminalFile(out)
	if !ok || !okOut || !isatty.IsTerminal(input.Fd()) || !isatty.IsTerminal(output.Fd()) {
		return nil, nil, nil
	}
	keys, err := keyboard.GetKeys(32)
	if err != nil {
		return nil, nil, nil
	}
	var held heldPrompt
	var events <-chan view.TerminalInput
	if web != nil {
		out = output
		events = web.Input
	}
	var form readStartForm
	if supportsBold(output) { // It's drawn in place, so it needs a terminal that can.
		form = formReader(keys, output, events)
	}
	return func(menu menuSource, repeat bool, timeout <-chan time.Time) (string, *simulation.Scene, error) {
		return editLine(keys, out, menu, repeat, timeout, events, &held, nil)
	}, form, func() { keyboard.Close() }
}

// mouseReader is the same prompt, with keys and the mouse read from a terminal
// that reports both (mouse.go).
func mouseReader(from <-chan terminalKey, stop func(), out io.Writer, web *mapOutput, s townSession) (readMenuLine, func(), bool) {
	output, _ := terminalFile(out)
	var events <-chan view.TerminalInput
	if web != nil {
		events = web.Input
	}
	screen := io.Writer(output)
	if s.screen != nil {
		screen = s.screen // So the prompt's own rows are counted.
	}
	keys, points := make(chan keyboard.KeyEvent), make(chan mousePoint, 1)
	var cursor atomic.Int64
	quit := make(chan struct{})
	go func() {
		defer close(keys)
		for k := range from {
			switch {
			case k.row > 0:
				cursor.Store(int64(k.row))
			case k.point != nil && k.point.click:
				select {
				case points <- *k.point:
				case <-time.After(mouseRest): // Nobody's at the prompt.
				case <-quit:
					return
				}
			case k.point != nil:
				select { // Only where the pointer is now matters.
				case points <- *k.point:
				default:
				}
			default:
				select {
				case keys <- k.key:
				case <-quit:
					return
				}
			}
		}
	}()
	p := &pointer{points: points,
		asks: func() { cursor.Store(0); fmt.Fprint(output, "\x1b[6n") },
		look: func(at mousePoint) (string, string) { return s.lookAt(at, int(cursor.Load())) },
	}
	var held heldPrompt
	return func(menu menuSource, repeat bool, timeout <-chan time.Time) (string, *simulation.Scene, error) {
		return editLine(keys, screen, menu, repeat, timeout, events, &held, p)
	}, func() { close(quit); stop() }, true
}

func keyLine(keys <-chan keyboard.KeyEvent, out io.Writer, menu menuSource, repeat bool) (string, *simulation.Scene, error) {
	return keyLineUntil(keys, out, menu, repeat, nil)
}

// keyLineUntil reads one line, or gives up with errTimedOut when timeout fires.
func keyLineUntil(keys <-chan keyboard.KeyEvent, out io.Writer, menu menuSource, repeat bool, timeout <-chan time.Time) (string, *simulation.Scene, error) {
	return editLine(keys, out, menu, repeat, timeout, nil, new(heldPrompt), nil)
}

func editLine(keys <-chan keyboard.KeyEvent, out io.Writer, menu menuSource, repeat bool, timeout <-chan time.Time, events <-chan view.TerminalInput, saved *heldPrompt, mouse *pointer) (string, *simulation.Scene, error) {
	if timeout == justLooking {
		line, err := lookNow(menu, keys, nil, events, saved) // day_blocks.go
		return line, nil, err
	}
	was := *saved
	draft := was.draft
	*saved = heldPrompt{}
	var choices []menuChoice
	var scene *simulation.Scene
	index := -1
	var up []menuLevel                                       // The lists above the open one (action_groups.go).
	if len(was.path) > 0 && menu != nil && len(draft) == 0 { // A setting was changed: the same list again.
		if all, now, err := menu(); err == nil {
			if above, list, ok := reopen(all, was.path); ok {
				up, choices, scene, index = above, list, now, min(was.index, len(list)-1)
			}
		}
	}
	width := 0
	file, sized := terminalFile(out)
	cols := func() int {
		if !sized {
			return 0
		}
		return columns(file)
	}
	var points <-chan mousePoint
	var rested <-chan time.Time
	var resting mousePoint
	hover, asked := "", false // What the pointer rests on, shown in place of the line.
	if mouse != nil {
		points = mouse.points
	}
	wipe := func() { fmt.Fprint(out, wipeLine(width, cols())) }
	for {
		shown := string(draft)
		if index >= 0 {
			shown = choices[index].label
		}
		if hover != "" {
			shown = "You see: " + hover
		}
		size := len([]rune(shown))
		if n := cols(); n > 0 && max(width, size)+2 >= n { // It runs onto another row.
			fmt.Fprintf(out, "%s> %s", wipeLine(width, n), shown)
		} else {
			fmt.Fprintf(out, "\r> %s%s\r> %s", shown, strings.Repeat(" ", max(0, width-size)), shown)
		}
		width = size
		if mouse != nil && !asked {
			mouse.asks()
			asked = true
		}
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
				asked = false // The prompt may have moved down.
				continue      // Redraw the draft or selected menu label after the narration.
			}
			saved.draft = draft
			return event.Command, nil, nil
		case at := <-points:
			if !at.click {
				if at != resting {
					resting, rested = at, time.After(mouseRest)
				}
				goto waitKey
			}
			if _, command := mouse.look(at); command != "" {
				hover = ""
				wipe()
				saved.draft = draft
				return command, nil, nil
			}
			goto waitKey
		case <-rested:
			rested = nil
			text, _ := mouse.look(resting)
			if text == hover {
				goto waitKey
			}
			hover = text
			continue
		case ev, ok = <-keys:
			hover = ""
		case <-timeout:
			fmt.Fprintln(out)
			return "", nil, errTimedOut
		}
		if !ok {
			return "", nil, io.EOF
		}
		if ev.Err != nil && ev.Key == keyboard.KeyEsc {
			continue // A key this prompt doesn't know, such as Shift with an arrow.
		}
		if ev.Err != nil {
			return "", nil, ev.Err
		}
		switch ev.Key {
		case keyboard.KeyEnter, keyboard.KeyCtrlJ:
			if index >= 0 && choices[index].items != nil {
				up = append(up, menuLevel{choices, index})   // Open it.
				if sure := choices[index].sure; sure != "" { // No is one of the answers, and goes back.
					wipe()
					fmt.Fprintln(out, sure)
					width, choices = 0, choices[index].items
				} else {
					choices = insideOf(choices[index])
				}
				index = 0
				continue
			}
			if index >= 0 && (choices[index].value == menuBack || choices[index].label == menuBack && choices[index].value == "") && len(up) > 0 {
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
				if choices[index].stay {
					saved.index = index
					if len(up) > 0 && (strings.HasPrefix(choices[index].value, "plan effort ") || strings.HasPrefix(choices[index].value, "plan game ")) {
						saved.index = up[len(up)-1].index
						up = up[:len(up)-1]
					}
					for _, l := range up {
						saved.path = append(saved.path, withoutTip(l.choices[l.index].label))
					}
				}
				return choices[index].value, scene, nil
			}
			return string(draft), nil, nil
		case keyboard.KeyArrowLeft, keyboard.KeyArrowRight: // A word to flip (careful_talk.go).
			if index < 0 || choices[index].back == "" {
				continue
			}
			for _, l := range up {
				saved.path = append(saved.path, withoutTip(l.choices[l.index].label))
			}
			saved.index = index
			if events != nil {
				wipe()
			} else {
				fmt.Fprintln(out)
			}
			if ev.Key == keyboard.KeyArrowLeft {
				return choices[index].back, scene, nil
			}
			return choices[index].value, scene, nil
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
