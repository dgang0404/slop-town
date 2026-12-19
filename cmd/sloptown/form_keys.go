// SPDX-License-Identifier: GPL-3.0-or-later
//go:build linux || darwin || windows

package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"

	"github.com/dgang0404/slop-town/internal/view"
	"github.com/eiannone/keyboard"
)

// The start screen's form at the terminal. Up and Down move, Enter opens a
// choice, ticks a box or presses a button, and Left and Right move a slider.
// Down and Enter are enough for all of it. It's drawn over itself in place,
// which suits eyes better than a screen reader, so Esc goes to the one-line
// prompt, where every choice is read out on its own.

const (
	formRows  = 12 // As many boxes as show at once; the rest scroll.
	sliderBar = 24
)

// formScreen is where the player is on the form between one command and the next.
type formScreen struct {
	page  string
	left  *formPlace // Where the player was before the question about age.
	at    int        // The row of the form.
	open  string     // The title of the field that's open, or "".
	box   int        // The row in the open field.
	typed string     // A number being typed.
	drawn int        // Lines on the screen now.
	cols  func() (int, int)
	out   io.Writer
	keys  <-chan keyboard.KeyEvent
	from  <-chan view.TerminalInput
}

type formPlace struct {
	page string
	at   int
	open string
	box  int
}

func formReader(keys <-chan keyboard.KeyEvent, out *os.File, from <-chan view.TerminalInput) readStartForm {
	s := &formScreen{keys: keys, out: out, from: from, cols: func() (int, int) { return columns(out), terminalRows(out) }}
	return s.read
}

// fieldNamed is the field of that title, or nil.
func fieldNamed(f *view.StartForm, title string) *view.StartField {
	for i := range f.Fields {
		if title != "" && f.Fields[i].Title == title {
			return &f.Fields[i]
		}
	}
	return nil
}

func (s *formScreen) read(form func() *view.StartForm, menu menuSource) (string, error) {
	defer s.wipe()
	for {
		f := form()
		if f.Page != s.page {
			was := formPlace{s.page, s.at, s.open, s.box}
			s.page, s.at, s.open, s.box, s.typed = f.Page, 0, "", 0, ""
			if s.left != nil && s.left.page == f.Page {
				s.at, s.open, s.box = s.left.at, s.left.open, s.left.box
			} else if len(f.Fields) == 1 { // A look at the town: Enter begins.
				s.at = 1
			}
			s.left = nil
			if f.Page == "adult" {
				s.left = &was
			}
		}
		field := fieldNamed(f, s.open)
		s.draw(f, field)
		var ev keyboard.KeyEvent
		select {
		case event := <-s.from:
			switch {
			case event.Menu != nil:
				event.Menu <- menuItems(menu)
			case event.Serve != nil:
				event.Serve()
			default:
				return event.Command, nil
			}
			continue
		case key, ok := <-s.keys:
			if !ok {
				return "", errLeft
			}
			ev = key
		}
		if ev.Err != nil {
			if ev.Key == keyboard.KeyEsc {
				continue // A key this form doesn't know.
			}
			return "", ev.Err
		}
		if line, err := s.press(f, field, ev); line != "" || err != nil {
			return line, err
		}
	}
}

// press does what a key means here, and gives the command it comes to, if any.
func (s *formScreen) press(f *view.StartForm, field *view.StartField, ev keyboard.KeyEvent) (string, error) {
	rows := len(f.Fields) + len(f.Buttons)
	row := &s.at
	if field != nil {
		rows, row = len(field.Options)+1, &s.box // The boxes, then Done.
		if field.Number != nil {
			rows++
		}
	}
	// The number under the cursor: the open field's own row, or a closed field's.
	var number *view.StartNumber
	switch {
	case field != nil && s.box == len(field.Options):
		number = field.Number
	case field == nil && s.at < len(f.Fields):
		number = f.Fields[s.at].Number
	}
	switch ev.Key {
	case keyboard.KeyCtrlC, keyboard.KeyCtrlD:
		return "", errLeft
	case keyboard.KeyEsc:
		switch {
		case s.typed != "":
			s.typed = ""
		case field != nil:
			s.open = ""
		case f.Page == "adult":
			return f.Buttons[len(f.Buttons)-1].Value, nil // No.
		default:
			return "", errTyping
		}
	case keyboard.KeyArrowDown, keyboard.KeyTab:
		*row, s.typed = (*row+1)%rows, ""
	case keyboard.KeyArrowUp:
		*row, s.typed = (*row+rows-1)%rows, ""
	case keyboard.KeyArrowLeft, keyboard.KeyArrowRight:
		if number != nil && number.Max > 0 {
			s.typed = ""
			return slide(number, ev.Key == keyboard.KeyArrowRight), nil
		}
	case keyboard.KeyBackspace, keyboard.KeyBackspace2:
		if s.typed != "" {
			s.typed = s.typed[:len(s.typed)-1]
		}
	case keyboard.KeyEnter, keyboard.KeyCtrlJ, keyboard.KeySpace:
		if s.typed != "" && number != nil {
			line := number.Command + " " + s.typed
			s.typed = ""
			return line, nil
		}
		if field == nil {
			if s.at >= len(f.Fields) {
				return f.Buttons[s.at-len(f.Fields)].Value, nil
			}
			s.open, s.box = f.Fields[s.at].Title, 0
			for i, o := range f.Fields[s.at].Options {
				if o.Ticked && !f.Fields[s.at].Many {
					s.box = i // Where the pick is now.
				}
			}
			return "", nil
		}
		switch {
		case s.box < len(field.Options):
			return field.Options[s.box].Value, nil
		case number != nil:
			if number.Max > 0 { // With only Down and Enter, each press slides it on.
				if !number.On {
					return fmt.Sprint(number.Command, " ", number.Now), nil
				}
				return slide(number, true), nil
			}
		default:
			s.open = "" // Done.
		}
	default:
		if number != nil && unicode.IsDigit(ev.Rune) && ev.Rune < 128 && len(s.typed) < 18 {
			s.typed += string(ev.Rune)
		}
	}
	return "", nil
}

// slide moves a slider one step. The end going up wraps to the start, so one
// key reaches every step.
func slide(n *view.StartNumber, up bool) string {
	step := max(1, (n.Max-n.Min)/40)
	now := n.Now
	switch {
	case !n.On: // The first touch only takes hold of it.
	case !up:
		now = max(n.Min, now-step)
	case now >= n.Max:
		now = n.Min
	default:
		now = min(n.Max, now+step)
	}
	return fmt.Sprint(n.Command, " ", now)
}

func slider(n *view.StartNumber, bar int) string {
	at := int((n.Now - n.Min) * int64(bar-1) / max(1, n.Max-n.Min))
	at = min(max(at, 0), bar-1)
	return fmt.Sprintf("%d %s●%s %d", n.Min, strings.Repeat("━", at), strings.Repeat("─", bar-1-at), n.Max)
}

func box(ticked bool) string {
	if ticked {
		return "[x] "
	}
	return "[ ] "
}

// numberRow is a number as it reads on its own row.
func (s *formScreen) numberRow(n *view.StartNumber, here bool, bar int) string {
	now := strconv.FormatInt(n.Now, 10)
	if here && s.typed != "" {
		now = s.typed + "_"
	}
	if n.Max == 0 {
		return now
	}
	return strings.TrimSpace(slider(n, bar) + "   " + now + " " + n.Unit)
}

func (s *formScreen) lines(f *view.StartForm, field *view.StartField, cols, rows int) (out []string) {
	line := func(here bool, text string) {
		mark := "  "
		if here {
			mark = "> "
		}
		r := []rune(mark + text)
		if len(r) >= cols {
			r = append(r[:max(1, cols-2)], '…')
		}
		text = string(r)
		if here {
			text = "\x1b[1m" + text + "\x1b[0m"
		}
		out = append(out, text)
	}
	bar := min(sliderBar, max(6, cols-50))
	if field != nil {
		line(false, field.Title)
		line(false, "")
		var all []string
		for _, o := range field.Options {
			if o.Action {
				all = append(all, o.Label)
				continue
			}
			all = append(all, box(o.Ticked)+o.Label)
		}
		if n := field.Number; n != nil {
			here := s.box == len(field.Options)
			if n.Max > 0 {
				all = append(all, box(n.On)+n.Label+"  "+s.numberRow(n, here, bar))
			} else {
				all = append(all, "Type a number: "+s.numberRow(n, here, bar))
			}
		}
		all = append(all, "Done")
		show := min(formRows, max(3, rows-9))
		from := min(max(0, s.box-show/2), max(0, len(all)-show))
		if from > 0 {
			line(false, fmt.Sprintf("↑ %d more", from))
		}
		for i := from; i < min(len(all), from+show); i++ {
			line(i == s.box, all[i])
		}
		if left := len(all) - from - show; left > 0 {
			line(false, fmt.Sprintf("↓ %d more", left))
		}
		line(false, "")
		help := "Up/Down: move · Enter: tick · Esc: back"
		if n := field.Number; n != nil && s.box == len(field.Options) {
			help = "Type a number, then Enter · Esc: back"
			if n.Max > 0 {
				help = "Left/Right: slide, or type a number · Esc: back"
			}
		}
		line(false, help)
		return out
	}
	line(false, f.Title)
	line(false, "")
	group, headings := "", rows > len(f.Fields)+len(f.Buttons)+9
	for i := range f.Fields {
		c := &f.Fields[i]
		if c.Group != group && headings {
			line(false, c.Group)
		}
		group = c.Group
		says, here := c.Says, s.at == i
		if n := c.Number; n != nil && (n.On || here && s.typed != "") {
			says = s.numberRow(n, here, bar)
		}
		line(here, fmt.Sprintf("  %-18s %s", c.Title, says))
	}
	if len(f.Fields) > 0 {
		line(false, "")
	}
	for i, b := range f.Buttons {
		line(s.at == len(f.Fields)+i, "[ "+b.Label+" ]")
	}
	line(false, "")
	if f.Note != "" {
		line(false, f.Note)
	}
	help := "Up/Down: move · Enter: choose · Esc: type instead"
	if s.at < len(f.Fields) && f.Fields[s.at].Number != nil {
		help = "Enter: open · type a number, then Enter"
		if f.Fields[s.at].Number.Max > 0 {
			help = "Enter: open · Left/Right: slide · Esc: type instead"
		}
	}
	line(false, help)
	return out
}

func (s *formScreen) draw(f *view.StartForm, field *view.StartField) {
	cols, rows := s.cols()
	if cols <= 0 {
		cols = 80
	}
	if rows <= 0 {
		rows = 24
	}
	lines := s.lines(f, field, cols, rows)
	fmt.Fprint(s.out, s.back()+strings.Join(lines, "\r\n")+"\r\n")
	s.drawn = len(lines)
}

// back goes to the start of what's drawn and clears from there.
func (s *formScreen) back() string {
	if s.drawn == 0 {
		return ""
	}
	return fmt.Sprintf("\r\x1b[%dA\x1b[J", s.drawn)
}

func (s *formScreen) wipe() {
	fmt.Fprint(s.out, s.back())
	s.drawn = 0
}
