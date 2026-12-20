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
	in    string     // The folded choices that are open, or "".
	outer int        // The row they were opened from.
	at    int        // The row of the form.
	open  string     // The title of the field that's open, or "".
	box   int        // The row in the open field.
	typed string     // A number or words being typed.
	keep  int        // The option just chosen in the open field, plus one: the cursor stays on it.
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
			s.left, s.in = nil, ""
			if f.Page == "adult" {
				s.left = &was
			}
		}
		if fold := fieldNamed(f, s.in); fold != nil {
			f = &view.StartForm{Page: f.Page, Title: fold.Title, Note: f.Note, Fields: fold.Fields, Buttons: []view.StartOption{{Label: "Back", Value: backWord}}}
		}
		field := fieldNamed(f, s.open)
		if field != nil && s.keep > 0 { // Rows of words may have come or gone above it.
			s.box = rowOf(boxRows(field), s.keep-1)
		}
		s.keep = 0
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
		line, err := s.press(f, field, ev)
		if line == backWord {
			s.in, s.at, s.typed = "", s.outer, ""
			continue
		}
		if line != "" || err != nil {
			return line, err
		}
	}
}

// press does what a key means here, and gives the command it comes to, if any.
func (s *formScreen) press(f *view.StartForm, field *view.StartField, ev keyboard.KeyEvent) (string, error) {
	rows := len(f.Fields) + len(f.Buttons)
	row := &s.at
	var boxes []formRow
	if field != nil {
		boxes = boxRows(field)
		rows, row = len(boxes)+1, &s.box // The boxes and their words, then Done.
		if field.Number != nil || field.Text != nil {
			rows++
		}
	}
	// The number under the cursor: the open field's own row, or a closed field's.
	var number *view.StartNumber
	var text *view.StartText
	switch {
	case field != nil && s.box == len(boxes):
		number, text = field.Number, field.Text
	case field == nil && s.at < len(f.Fields):
		number, text = f.Fields[s.at].Number, f.Fields[s.at].Text
	}
	if text != nil && ev.Key == keyboard.KeySpace && s.typed != "" {
		s.typed += " "
		return "", nil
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
		case s.in != "":
			return backWord, nil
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
		if slot := slotAt(field, boxes, s.box); slot != nil {
			if ev.Key == keyboard.KeyArrowLeft {
				return slot.Back, nil
			}
			return slot.On, nil
		}
		if number != nil && number.Max > 0 {
			s.typed = ""
			return slide(number, ev.Key == keyboard.KeyArrowRight), nil
		}
	case keyboard.KeyBackspace, keyboard.KeyBackspace2:
		if s.typed != "" {
			r := []rune(s.typed)
			s.typed = string(r[:len(r)-1])
		}
	case keyboard.KeyEnter, keyboard.KeyCtrlJ, keyboard.KeySpace:
		if s.typed != "" && number != nil {
			line := number.Command + " " + s.typed
			s.typed = ""
			return line, nil
		}
		if s.typed != "" && text != nil {
			line := text.Command + " " + strings.TrimSpace(s.typed)
			s.typed = ""
			return line, nil
		}
		if field == nil {
			if s.at < len(f.Fields) && f.Fields[s.at].Fields != nil {
				s.in, s.outer, s.at = f.Fields[s.at].Title, s.at, 0
				return "", nil
			}
			if s.at >= len(f.Fields) {
				return f.Buttons[s.at-len(f.Fields)].Value, nil
			}
			s.open, s.box = f.Fields[s.at].Title, 0
			for i, o := range f.Fields[s.at].Options {
				if o.Ticked && !f.Fields[s.at].Many {
					s.box = rowOf(boxRows(&f.Fields[s.at]), i) // Where the pick is now.
				}
			}
			return "", nil
		}
		switch {
		case slotAt(field, boxes, s.box) != nil: // With only Down and Enter, each press flips it on.
			return slotAt(field, boxes, s.box).On, nil
		case s.box < len(boxes):
			s.keep = boxes[s.box].option + 1
			return field.Options[boxes[s.box].option].Value, nil
		case text != nil: // Waiting for the words.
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
		if text != nil && (unicode.IsLetter(ev.Rune) || s.typed != "" && unicode.IsPrint(ev.Rune)) && len([]rune(s.typed)) < 40 {
			s.typed += string(ev.Rune)
		}
	}
	return "", nil
}

// formRow is a row of an open field: an option's box, or one of the words in
// its line that can be flipped.
type formRow struct{ option, slot int } // slot is -1 for the box.

func boxRows(field *view.StartField) []formRow {
	var rows []formRow
	for i, o := range field.Options {
		rows = append(rows, formRow{i, -1})
		for j := range o.Slots {
			rows = append(rows, formRow{i, j})
		}
	}
	return rows
}

// rowOf is the row of an option's box.
func rowOf(rows []formRow, option int) int {
	for r, row := range rows {
		if row.option == option && row.slot < 0 {
			return r
		}
	}
	return 0
}

// slotAt is the word to flip on that row, or nil.
func slotAt(field *view.StartField, rows []formRow, at int) *view.StartSlot {
	if field == nil || at < 0 || at >= len(rows) || rows[at].slot < 0 {
		return nil
	}
	return &field.Options[rows[at].option].Slots[rows[at].slot]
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

// backWord leaves the folded choices. It's never sent to the game.
const backWord = "\x00back"

func (s *formScreen) textNow(t *view.StartText, here bool) string {
	if here && s.typed != "" {
		return s.typed + "_"
	}
	return t.Now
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
		for _, l := range wrapWords(field.Note, cols-4) {
			line(false, l)
		}
		line(false, "")
		var all []string
		boxes := boxRows(field)
		for _, r := range boxes {
			o := field.Options[r.option]
			switch {
			case r.slot >= 0:
				all = append(all, fmt.Sprintf("      ‹ %s ›", o.Slots[r.slot].Word))
			case o.Action:
				all = append(all, o.Label)
			default:
				all = append(all, box(o.Ticked)+o.Label)
			}
		}
		if n := field.Number; n != nil {
			here := s.box == len(boxes)
			if n.Max > 0 {
				all = append(all, box(n.On)+n.Label+"  "+s.numberRow(n, here, bar))
			} else {
				all = append(all, "Type a number: "+s.numberRow(n, here, bar))
			}
		}
		if field.Text != nil {
			all = append(all, field.Text.Label+" "+s.textNow(field.Text, s.box == len(boxes)))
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
		if slot := slotAt(field, boxes, s.box); slot != nil {
			help = fmt.Sprintf("Left/Right: another word (%d to choose from) · Enter: the next · Esc: back", slot.Of)
		}
		if n := field.Number; n != nil && s.box == len(boxes) {
			help = "Type a number, then Enter · Esc: back"
			if n.Max > 0 {
				help = "Left/Right: slide, or type a number · Esc: back"
			}
		}
		if field.Text != nil && s.box == len(boxes) {
			help = "Type it, then Enter · Esc: back"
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
		if c.Text != nil && here && s.typed != "" {
			says = s.typed + "_"
		}
		line(here, fmt.Sprintf("  %-20s %s", c.Title, says))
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
	if s.at < len(f.Fields) && f.Fields[s.at].Note != "" { // What the choice under the cursor means.
		for _, l := range wrapWords(f.Fields[s.at].Note, cols-4) {
			line(false, l)
		}
		line(false, "")
	}
	help := "Up/Down: move · Enter: choose · Esc: type instead"
	if s.in != "" {
		help = "Up/Down: move · Enter: choose · Esc: back"
	}
	if s.at < len(f.Fields) && f.Fields[s.at].Text != nil {
		help = "Enter: open · or type it, then Enter"
	}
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

// wrapWords breaks text into lines no wider than width, at spaces.
func wrapWords(text string, width int) []string {
	width = max(width, 20)
	var lines []string
	line := ""
	for _, w := range strings.Fields(text) {
		if line != "" && len([]rune(line))+1+len([]rune(w)) > width {
			lines = append(lines, line)
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += w
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}
