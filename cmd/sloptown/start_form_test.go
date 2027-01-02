// SPDX-License-Identifier: GPL-3.0-or-later
//go:build linux || darwin || windows

package main

import (
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/view"
	"github.com/eiannone/keyboard"
)

// formInput is a prompt whose form is worked by these keys.
func formInput(t *testing.T, keys ...any) *lineInput {
	t.Helper()
	ch := make(chan keyboard.KeyEvent, 256)
	for _, k := range keys {
		switch k := k.(type) {
		case keyboard.Key:
			ch <- keyboard.KeyEvent{Key: k}
		case string:
			for _, r := range k {
				ch <- keyboard.KeyEvent{Rune: r}
			}
		}
	}
	close(ch)
	in := newLineInput(strings.NewReader(""), io.Discard, nil)
	s := &formScreen{keys: ch, out: io.Discard, cols: func() (int, int) { return 80, 30 }}
	in.form = s.read
	return in
}

// toFold is the keys that open one of the folded headings.
func toFold(fold string) (keys []any) {
	for _, f := range (&newGamePicks{businesses: -1}).form(newGameChoices()).Fields[1:] {
		if f.Title == fold {
			break
		}
		keys = append(keys, keyboard.KeyArrowDown)
	}
	return append(keys, keyboard.KeyEnter)
}

// The form's boxes, slider and buttons make the same picks as typing them.
func TestStartFormKeys(t *testing.T) {
	down, up, right, left, enter, esc := keyboard.KeyArrowDown, keyboard.KeyArrowUp, keyboard.KeyArrowRight, keyboard.KeyArrowLeft, keyboard.KeyEnter, keyboard.KeyEsc
	for name, tc := range map[string]struct {
		keys  []any
		check func(*newGamePicks) bool
	}{
		"a box":          {[]any{down, enter, down, enter, esc}, func(p *newGamePicks) bool { return p.town == "village" }},
		"the slider":     {[]any{down, right, right, left, left}, func(p *newGamePicks) bool { return p.town == "140" }},
		"a typed number": {[]any{down, "25", enter}, func(p *newGamePicks) bool { return p.town == "25" }},
		"a name": {append(toFold(foldIdentity), "ana", keyboard.KeySpace, "kimm", keyboard.KeyBackspace, enter, down, enter, down, enter, esc, esc), func(p *newGamePicks) bool {
			return p.self.Name == "Ana Kim" && p.self.Pronouns == "she"
		}},
		"shadow sides": {append(toFold(foldNature), up, up, enter, down, down, enter, down, enter, down, enter, enter, esc, up, enter), func(p *newGamePicks) bool {
			return slices.Equal(p.self.Shadow, []string{"admiration", "hardship"})
		}},
		"a typed seed": {[]any{"77", enter}, func(p *newGamePicks) bool { return p.seed == 77 }},
		"back to the seed": {[]any{down, right, enter, down, up, enter, esc}, func(p *newGamePicks) bool {
			return p.town == ""
		}},
		"down and enter alone": {[]any{down, down, enter, down, enter, enter}, func(p *newGamePicks) bool { return p.businesses == 11 }},
	} {
		p := &newGamePicks{seed: 1, businesses: -1}
		if err := p.choose(formInput(t, append([]any{down}, tc.keys...)...), io.Discard, false); err != errLeft || !tc.check(p) {
			t.Errorf("%s: %+v %v", name, p, err)
		}
	}
	p := &newGamePicks{seed: 1, businesses: -1}
	var buttons []any
	for range p.form(newGameChoices()).Fields {
		buttons = append(buttons, down)
	}
	if err := p.choose(formInput(t, append(buttons, enter)...), io.Discard, false); err != nil {
		t.Error("See the town didn't go on:", err)
	}
	var out strings.Builder
	in := formInput(t, esc)
	if err := p.choose(in, &out, false); err != nil || !in.typing || !strings.Contains(out.String(), "A new game") {
		t.Error("Esc didn't go to typing:", err, out.String())
	}
}

// Every box and button on the form is a command the menu takes, exactly one
// box is ticked where only one can be, and a slider covers what it says.
func TestStartFormIsTheMenu(t *testing.T) {
	choices := newGameChoices()
	p := &newGamePicks{seed: 5, businesses: -1}
	var all []view.StartField
	fields := p.form(choices).Fields
	if fields[0].Title != "Surprise me" || len(fields[0].Options) != 3 {
		t.Fatal(fields[0])
	}
	for i, o := range fields[0].Options {
		if !o.Action || o.Value != surprises[i].value {
			t.Fatal(o)
		}
	}
	for _, f := range fields[1:] {
		if all = append(all, f.Fields...); f.Fields == nil {
			all = append(all, f)
		}
	}
	if len(all) != len(choices)+1 && len(all) != len(choices) { // And the packs, where there are any.
		t.Error(len(all), "on the form, of", len(choices))
	}
	for _, f := range all {
		ticked := 0
		for _, o := range f.Options {
			if o.Ticked {
				ticked++
			}
			word, value, _ := strings.Cut(o.Value, " ")
			at := slices.IndexFunc(choices, func(c newGameChoice) bool { return c.word == word })
			if word == "pack" {
				continue
			}
			if at < 0 || value != seedsPick && choices[at].set(&newGamePicks{businesses: -1}, value) != nil {
				t.Error("not a command:", o.Value)
			}
		}
		if !f.Many && f.Title != "The seed" && ticked != 1 {
			t.Error(f.Title, "has", ticked, "ticked")
		}
		if n := f.Number; n != nil && n.Max > 0 {
			for _, v := range []int64{n.Min, n.Now, n.Max} {
				at := slices.IndexFunc(choices, func(c newGameChoice) bool { return c.word == n.Command })
				if err := choices[at].set(&newGamePicks{}, strings.TrimPrefix(slide(&view.StartNumber{Command: n.Command, Min: v, Max: v, Now: v}, true), n.Command+" ")); err != nil {
					t.Error(n.Command, v, err)
				}
			}
		}
	}
}

// Where the game opens is asked by the launcher alone, and remembered.
func TestOpensIn(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	if opensIn() != opensBrowser {
		t.Fatal("the browser isn't the usual")
	}
	in := newLineInput(strings.NewReader("opens in terminal\nsize 12\nsee the town\n"), io.Discard, nil)
	in.launched = true
	p := &newGamePicks{businesses: -1}
	if err := p.choose(in, io.Discard, false); err != nil || p.town != "12" || opensIn() != opensTerminal {
		t.Fatal(err, p.town, opensIn())
	}
	if err := saveStyle(view.Style{Font: "plex", Size: "large"}); err != nil || opensIn() != opensTerminal {
		t.Fatal("choosing a font forgot where the game opens", err)
	}
}

// The settings come first on the new-game screen, change at once, and are kept.
func TestSettingsOnTheNewGameScreen(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	web := &mapOutput{Terminal: view.NewTerminal()}
	in := newLineInput(strings.NewReader("palette night\ntext large\nfont plex\nemojis off\nsize 12\nsee the town\n"), io.Discard, web)
	in.launched = true
	f := in.settingsField()
	if f.Title != "Settings" || !strings.HasPrefix(f.Says, "kawaii, normal text") {
		t.Fatal(f.Says)
	}
	for _, field := range f.Fields {
		ticked := 0
		for _, o := range field.Options {
			if o.Ticked {
				ticked++
			}
		}
		if ticked != 1 {
			t.Error(field.Title, "has", ticked, "ticked")
		}
	}
	p := &newGamePicks{businesses: -1}
	if err := p.choose(in, io.Discard, false); err != nil || p.town != "12" {
		t.Fatal(err, p.town)
	}
	if got := readStyle(); got.Palette != "night" || got.Size != "large" || got.Font != "plex" || web.Style() != got || emojisWanted().on {
		t.Fatal("not kept", got, web.Style())
	}
}
