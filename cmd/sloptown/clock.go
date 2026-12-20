// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The 12- or 24-hour clock (docs/plans/terminal.md; owner, 20 December 2026).
// The town keeps its own minutes and tells its times on the 24-hour clock.
// This only changes how they look on their way to the player, so it alters no
// save and no roll, and transcripts and printouts keep the 24-hour clock.
type clockSetting struct{ twelve bool }

func (c *clockSetting) twelveHour() bool { return c != nil && c.twelve }

// clockWanted is the player's saved choice: 24-hour unless they chose 12.
func clockWanted() bool {
	var saved struct{ Clock string }
	if path, err := settingsPath(); err == nil {
		if data, err := os.ReadFile(path); err == nil {
			json.Unmarshal(data, &saved)
		}
	}
	return saved.Clock == "12"
}

// shownTime is a time of day as the game tells it. A time that has its am or
// pm already is left alone.
var shownTime = regexp.MustCompile(`(?:^|[^0-9:.])((?:[01]?[0-9]|2[0-4]):[0-5][0-9])(?:$|[^0-9:]|:$|:[^0-9])`)

// words is the text with its times as the player wants them.
func (c *clockSetting) words(text string) string {
	if !c.twelveHour() || !strings.Contains(text, ":") {
		return text
	}
	var out strings.Builder
	for {
		at := shownTime.FindStringSubmatchIndex(text)
		if at == nil {
			break
		}
		from, to := at[2], at[3]
		out.WriteString(text[:from])
		after := strings.ToLower(strings.TrimLeft(text[to:], "  "))
		if strings.HasPrefix(after, "am") || strings.HasPrefix(after, "pm") {
			out.WriteString(text[from:to])
		} else {
			out.WriteString(twelveHourTime(text[from:to]))
		}
		text = text[to:]
	}
	return out.String() + text
}

// twelveHourTime turns 19:05 into 7:05 pm.
func twelveHourTime(time string) string {
	hour, minute, _ := strings.Cut(time, ":")
	h, _ := strconv.Atoi(hour)
	half := "am"
	if h%24 >= 12 {
		half = "pm"
	}
	if h %= 12; h == 0 {
		h = 12
	}
	return fmt.Sprintf("%d:%s %s", h, minute, half)
}

// clockWriter tells the times as the game's text is written.
type clockWriter struct {
	io.Writer
	clock *clockSetting
}

func withClock(out io.Writer, c *clockSetting) io.Writer {
	if c == nil {
		return out
	}
	return clockWriter{out, c}
}

func (w clockWriter) Write(b []byte) (int, error) {
	if !w.clock.twelveHour() {
		return w.Writer.Write(b)
	}
	lines := strings.Split(string(b), "\n")
	for i, line := range lines {
		if !strings.HasPrefix(line, "> ") { // What was typed is the player's own.
			lines[i] = w.clock.words(line)
		}
	}
	if _, err := io.WriteString(w.Writer, strings.Join(lines, "\n")); err != nil {
		return 0, err
	}
	return len(b), nil
}

// labels are a menu's choices with their times told the same way. Only what's
// read changes, never what's sent.
func (c *clockSetting) labels(choices []menuChoice) {
	if !c.twelveHour() {
		return
	}
	for i := range choices {
		choices[i].label = c.words(choices[i].label)
		c.labels(choices[i].items)
	}
}

// clockCommand reads the ways to ask for either clock: "" only asks which.
func clockCommand(line string) (value string, ok bool) {
	switch strings.NewReplacer("-", " ", "use ", "", "the ", "").Replace(line) {
	case "clock":
		return "", true
	case "clock 12", "12 hour clock", "clock 12 hour", "regular time", "am and pm":
		return "12", true
	case "clock 24", "24 hour clock", "clock 24 hour", "military time":
		return "24", true
	}
	return "", false
}

func (s townSession) setClock(value string) string {
	if s.clock == nil {
		return "Times are told on the 24-hour clock here."
	}
	unsaved := ""
	if value != "" {
		s.clock.twelve = value == "12"
		if err := saveSettings(map[string]any{"clock": value}); err != nil {
			unsaved = fmt.Sprintf(" It couldn't be saved for next time: %v.", err)
		}
		if s.refreshMap != nil {
			s.refreshMap()
		}
	}
	if s.clock.twelve {
		return "Times are told on the 12-hour clock, such as 7:05 pm. Type clock 24 for the 24-hour clock." + unsaved
	}
	return "Times are told on the 24-hour clock, such as 19:05. Type clock 12 for the 12-hour clock." + unsaved
}

var typedTime = regexp.MustCompile(`^([0-9]{1,2})(?::([0-9]{2}))? ?(am|pm|a\.m\.?|p\.m\.?|o'clock|o’clock)?$`)

// clockTime reads a time of day as typed, on either clock, as the simulation
// keeps it: 7pm, 7:30 pm, 19:00. half says whether am or pm was given.
func clockTime(typed string) (at string, half, ok bool) {
	if typed == "midnight" {
		return "0:00", true, true
	}
	m := typedTime.FindStringSubmatch(typed)
	if m == nil {
		return "", false, false
	}
	h, _ := strconv.Atoi(m[1])
	minute := 0
	if m[2] != "" {
		minute, _ = strconv.Atoi(m[2])
	}
	half = strings.HasPrefix(m[3], "a") || strings.HasPrefix(m[3], "p")
	if h > 23 || minute > 59 || half && (h < 1 || h > 12) {
		return "", false, false
	}
	if half {
		h %= 12
		if m[3][0] == 'p' {
			h += 12
		}
	}
	return fmt.Sprintf("%d:%02d", h, minute), half, true
}

// whichHalf asks morning or evening, when someone on the 12-hour clock types
// a time that could be either. Nothing is guessed.
func (c *clockSetting) whichHalf(line string) string {
	_, typed, ok := strings.Cut(line, "wait until ")
	if !ok {
		_, typed, ok = strings.Cut(line, "wait till ")
	}
	if !ok || !c.twelveHour() {
		return ""
	}
	at, half, ok := clockTime(typed)
	if h, _, _ := strings.Cut(at, ":"); !ok || half || strings.HasPrefix(typed, "0") || len(h) == 2 && h > "12" {
		return ""
	}
	typed = strings.TrimSuffix(strings.TrimSuffix(typed, " o'clock"), " o’clock")
	return fmt.Sprintf("Morning or evening? Type wait until %s am or wait until %s pm.", typed, typed)
}

// dialogue is what can be said, with its times told the same way.
func (c *clockSetting) dialogue(choices []simulation.DialogueChoice) []simulation.DialogueChoice {
	if !c.twelveHour() {
		return choices
	}
	out := append([]simulation.DialogueChoice(nil), choices...)
	for i := range out {
		out[i].Words = c.words(out[i].Words)
	}
	return out
}
