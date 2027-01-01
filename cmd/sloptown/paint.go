// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// Colours in the game's text (owner, 19 December 2026), so the eye finds what
// it wants in a full screen. They go on last, after the words are settled, and
// the page's terminal box shows the same ones (view.js). A colour never says
// anything the words don't: speech keeps its quotes, and what stops the player
// its label. These are the terminal's own colours, so they suit its theme.
const (
	paintWho   = "36" // People's names.
	paintSaid  = "32" // What's said.
	paintWhere = "94" // Where things are: the headings of a look.
	paintType  = "35" // What can be typed, and what was.
	paintStop  = "33" // What stops the player and wants an answer.
)

// paints is whether colours are on, shared by the writer and the setting.
type paints struct{ on bool }

type painter struct {
	io.Writer
	paints *paints
	names  map[string]bool
}

func withPaint(out io.Writer, p *paints, names []string) io.Writer {
	if p == nil {
		return out
	}
	known := map[string]bool{}
	for _, name := range names {
		known[name] = true
	}
	return painter{out, p, known}
}

func (p painter) Write(b []byte) (int, error) {
	if !p.paints.on || drawing.Match(b) {
		return p.Writer.Write(b)
	}
	lines := strings.Split(string(b), "\n")
	for i, line := range lines {
		lines[i] = p.line(line)
	}
	if _, err := io.WriteString(p.Writer, strings.Join(lines, "\n")); err != nil {
		return 0, err
	}
	return len(b), nil
}

func paint(colour, text string) string { return "\x1b[" + colour + "m" + text + "\x1b[39m" }

// stopLabels begin a line about something that stopped the player.
var stopLabels = map[string]string{
	"person": "terminal-stop-person",
	"danger": "terminal-stop-danger",
	"duty":   "terminal-stop-duty",
	"show":   "terminal-stop-show",
	"call":   "terminal-stop-call",
}

var (
	drawing  = regexp.MustCompile("\r|\x1b\\[[0-9;?]*[A-Za-ln-z]")                       // The line editor at work: it counts its own columns.
	painting = regexp.MustCompile(`^  • (?:\x1b\[2m)?[^:“”.\x1b]{1,45}:(?:\x1b\[22m)?` + // 0: a heading, such as “To the north:”.
		`|^ +\d+\. ` + // A numbered choice.
		`|^  “(?:help|how to play) [^”]+”` + // A subject to open, one to a line.
		`|\b(?:[Tt]ype|[Aa]sk) “[^”]+”` + // Something to type.
		`|“[^”]*”?` + // Speech.
		`|You stop waiting\.|You [a-z]+(?: [a-z]+)? your walk\.`) // Pausing a walk, in whichever words.
	nameWord = regexp.MustCompile(`\p{Lu}[\p{L}-]*`)
	labels   = func() *regexp.Regexp {
		var all []string
		for _, id := range stopLabels {
			all = append(all, regexp.QuoteMeta(walkPhrase(id, nil)))
		}
		return regexp.MustCompile("^(?:" + strings.Join(all, "|") + ")")
	}()
)

func (p painter) line(line string) string {
	switch {
	case strings.HasPrefix(line, "> "):
		return paint(paintType, line)
	case mapRow(line):
		return paintMap(line)
	}
	var out strings.Builder
	if label := labels.FindString(line); label != "" {
		out.WriteString("\x1b[1m" + paint(paintStop, label) + "\x1b[22m")
		line = line[len(label):]
	}
	at := 0
	for _, m := range painting.FindAllStringIndex(line, -1) {
		out.WriteString(p.people(line[at:m[0]]))
		piece := line[m[0]:m[1]]
		at = m[1]
		switch {
		case strings.HasPrefix(piece, "  • "):
			out.WriteString("  • " + paint(paintWhere, ansi.ReplaceAllString(piece[len("  • "):], "")))
		case strings.HasPrefix(piece, " "):
			out.WriteString(paint(paintType, piece))
		case strings.HasPrefix(piece, "“"):
			out.WriteString(paint(paintSaid, piece))
		case strings.HasPrefix(piece, "You "):
			out.WriteString(paint(paintStop, piece))
		default:
			verb, words, _ := strings.Cut(piece, " ")
			out.WriteString(verb + " " + paint(paintType, words))
		}
	}
	out.WriteString(p.people(line[at:]))
	return out.String()
}

// people colours the townsfolk's names: two words, told apart from any others
// that begin with a capital by the town's own list.
func (p painter) people(text string) string {
	words := nameWord.FindAllStringIndex(text, -1)
	var out strings.Builder
	at := 0
	for i := 0; i+1 < len(words); i++ {
		from, to := words[i][0], words[i+1][1]
		if from < at || words[i+1][0] != words[i][1]+1 || !p.names[text[from:to]] {
			continue
		}
		out.WriteString(text[at:from] + paint(paintWho, text[from:to]))
		at = to
	}
	return out.String() + text[at:]
}

// mapRow reports a row of the map: short marks, with nothing that reads as a word.
func mapRow(line string) bool {
	marks := strings.Fields(line)
	if len(marks) < 3 || !strings.ContainsAny(line, "@#?~+") {
		return false
	}
	for _, m := range marks {
		if len(m) > 2 && !strings.Contains(m, "***") {
			return false
		}
	}
	return true
}

// paintMap picks out the player and the people on a row of the map.
func paintMap(row string) string {
	var out strings.Builder
	for _, r := range row {
		switch {
		case r == '@':
			out.WriteString(paint(paintStop, "@"))
		case r >= '1' && r <= '9':
			out.WriteString(paint(paintWho, string(r)))
		default:
			out.WriteRune(r)
		}
	}
	return out.String()
}

// coloursWanted is the player's saved choice: on, unless turned off.
func coloursWanted() bool {
	var saved struct{ Colours string }
	json.Unmarshal(settingsData(), &saved) // The save's own, over the last used (save_settings.go).
	return saved.Colours != "off"
}

// setColours answers "colours", "colours on" and "colours off".
func (s townSession) setColours(line string) string {
	p := s.paints
	if p == nil {
		return "This terminal doesn't show colours."
	}
	_, value, _ := strings.Cut(line, " ")
	if value != "" {
		p.on = value == "on"
		if err := saveSettings(map[string]any{"colours": value}); err != nil {
			return fmt.Sprintf("Colours are %s. It couldn't be saved for next time: %v.", value, err)
		}
	}
	if !p.on {
		return "Colours are off. Type “colours on” to turn them on."
	}
	return "Colours are on: " + paint(paintWho, "people's names") + ", " + paint(paintSaid, "what's said") + ", " + paint(paintWhere, "where things are") + ", " +
		paint(paintType, "what you can type") + " and " + paint(paintStop, "what stops you and wants an answer") + "."
}

// tellStops tells what stopped the player, last and on a line of its own,
// apart from what they only noticed.
func tellStops(out io.Writer, stops []string) {
	for _, line := range stops {
		fmt.Fprintln(out, line)
	}
}

// The page uses the terminal palette without inserting escape codes into
// labels. A choice must still match the prompt and the map by plain text.
func paintChoices(items []menuChoice, names map[string]bool, talking bool) {
	for i := range items {
		c := &items[i]
		label := strings.TrimSuffix(withoutTip(c.label), "…")
		_, name, tag := strings.Cut(label, " · ")
		switch {
		case c.sure != "" || c.reminder != "" || strings.HasPrefix(label, "Yes, ") || label == "Fight" || label == "Combat" || label == "Combat and magic":
			c.ink = paintStop
		case names[label] || tag && names[name] || label == "People" || strings.HasPrefix(c.value, "talk to "):
			c.ink = paintWho
		case label == "Go somewhere" || label == "Look around" || label == "What's near me" || strings.HasPrefix(c.value, "go ") || strings.HasPrefix(c.value, "travel to "):
			c.ink = paintWhere
		case talking && c.ends == "" && c.value != "" && c.items == nil:
			c.ink = paintSaid
		case c.value != "" || c.quick:
			c.ink = paintType
		}
		paintChoices(c.items, names, talking)
	}
}
